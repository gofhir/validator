package primitive

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/loader"
	"github.com/gofhir/validator/v2/pkg/registry"
	"github.com/gofhir/validator/v2/pkg/specs"
)

// Plan docs/plans/2026-12-31-string-length.md (#304), ADR-011: the maxLength of <type>.value limits the characters,
// counted as code points, of the values of the type and of the types that derive from it. The definitions here are
// made for the test, with small limits.

const fhirTypeURL = "http://hl7.org/fhir/StructureDefinition/structuredefinition-fhir-type"

// lengthValue is the element typ.value of a primitive type, with maxLength limit if it is not nil.
func lengthValue(typ string, limit any) map[string]any {
	e := map[string]any{"id": typ + ".value", "path": typ + ".value", "min": 0, "max": "1",
		"type": []any{map[string]any{"code": systemString}}}
	if limit != nil {
		e["maxLength"] = limit
	}
	return e
}

// A type of lengthType is primitive and has only a differential. Its base is the name of another, or "".
func lengthType(name, version, base string, limit any) map[string]any {
	d := map[string]any{
		"resourceType": "StructureDefinition", "url": defBase + name, "version": version, "name": name,
		"kind": "primitive-type", "type": name, "derivation": "specialization",
		"differential": map[string]any{"element": []any{map[string]any{"id": name, "path": name}, lengthValue(name, limit)}},
	}
	if base != "" {
		d["baseDefinition"] = base
		if !strings.Contains(base, "/") {
			d["baseDefinition"] = defBase + base
		}
	}
	return d
}

// withSnapshot adds to d the snapshot of a type whose value has that limit.
func withSnapshot(d map[string]any, limit any) map[string]any {
	name, _ := d["type"].(string)
	d["snapshot"] = map[string]any{"element": []any{map[string]any{"id": name, "path": name}, lengthValue(name, limit)}}
	return d
}

// lengthHost is a resource with one element, Host.<t>, for each type t.
func lengthHost(types ...string) map[string]any {
	elements := append(make([]map[string]any, 0, 1+len(types)), elementJSON("Host", ""))
	for _, typ := range types {
		elements = append(elements, elementJSON("Host."+typ, typ))
	}
	return definitionJSON(defBase+"Host", "1", "Host", "specialization", "", elements...)
}

func lengthRegistry(t testing.TB, defs ...map[string]any) *registry.Registry {
	t.Helper()
	reg := registry.New()
	loadDefinitions(t, reg, defs...)
	return reg
}

// lengthIssues are the diagnostics of the issues of validating {typ: value} against Host.
func lengthIssues(t testing.TB, v *Validator, typ string, value any) []string {
	t.Helper()
	data := map[string]any{"resourceType": "Host", typ: value}
	var got []string
	for _, is := range v.ValidateData(data, v.registry.GetByURL(defBase+"Host")).Issues {
		if is.MessageID == string(issue.DiagTypeStringTooLong) {
			if is.Severity != issue.SeverityError || is.Code != issue.CodeInvalid ||
				!slices.Equal(is.Expression, []string{"Host." + typ}) {
				t.Errorf("issue %+v, want an invalid error at Host.%s", is, typ)
			}
			got = append(got, is.Diagnostics)
			continue
		}
		got = append(got, is.MessageID)
	}
	return got
}

func tooLong(count, limit string) []string {
	return []string{"String length " + count + " exceeds maximum " + limit}
}

func TestStringLengthInCharacters(t *testing.T) {
	v := New(lengthRegistry(t, lengthType("short", "1", "", 3), lengthHost("short")))
	for _, c := range []struct{ name, char string }{{"ASCII", "a"}, {"ñ", "ñ"}, {"€", "€"}, {"emoji", "\U0001F600"}, {"space", " "}} {
		for n, want := range map[int][]string{2: nil, 3: nil, 4: tooLong("4", "3")} {
			if got := lengthIssues(t, v, "short", strings.Repeat(c.char, n)); !slices.Equal(got, want) {
				t.Errorf("%d %s: %q, want %q", n, c.name, got, want)
			}
		}
	}
	// A combining mark is a character of its own, and a surrogate pair is one character.
	for _, tt := range []struct {
		json string
		want []string
	}{
		{`"e\u0301a"`, nil},
		{`"e\u0301ab"`, tooLong("4", "3")},
		{`"ab\ud83d\ude00"`, nil},
		{`"abc\ud83d\ude00"`, tooLong("4", "3")},
		{`"abc "`, tooLong("4", "3")},
	} {
		var value string
		if err := json.Unmarshal([]byte(tt.json), &value); err != nil {
			t.Fatal(err)
		}
		if got := lengthIssues(t, v, "short", value); !slices.Equal(got, tt.want) {
			t.Errorf("%s: %q, want %q", tt.json, got, tt.want)
		}
	}
}

// A type has the smallest limit of those its definition and the ones it derives from declare.
func TestStringLengthInherited(t *testing.T) {
	v := New(lengthRegistry(t,
		lengthType("base", "1", "", 3),
		lengthType("none", "1", "base", nil),
		lengthType("tighter", "1", "base", 2),
		lengthType("looser", "1", "base", 5),
		lengthType("third", "1", "none", nil),
		// It is a "base" to FHIRPath and derives from no limited type.
		map[string]any{
			"resourceType": "StructureDefinition", "url": defBase + "alike", "version": "1", "name": "alike",
			"kind": "primitive-type", "type": "alike", "derivation": "specialization",
			"differential": map[string]any{"element": []any{map[string]any{"id": "alike.value", "path": "alike.value",
				"type": []any{map[string]any{"code": systemString, "extension": []any{map[string]any{"url": fhirTypeURL, "valueUrl": "base"}}}}}}},
		},
		lengthHost("base", "none", "tighter", "looser", "third", "alike")))
	for typ, limit := range map[string]int{"base": 3, "none": 3, "tighter": 2, "looser": 3, "third": 3} {
		if got := lengthIssues(t, v, typ, strings.Repeat("a", limit)); got != nil {
			t.Errorf("%s, %d characters: %q", typ, limit, got)
		}
		if got := lengthIssues(t, v, typ, strings.Repeat("a", limit+1)); len(got) != 1 {
			t.Errorf("%s, %d characters: %q, want too long", typ, limit+1, got)
		}
	}
	if got := lengthIssues(t, v, "alike", "abcdef"); got != nil {
		t.Errorf("alike: %q", got)
	}
}

// What is inherited is read from the bases in use: one loaded, or loaded again, after the derived type was used
// changes its limit, and the limit a snapshot of the derived type copied does not.
func TestStringLengthFollowsTheBase(t *testing.T) {
	for _, tt := range []struct {
		name          string
		first, second any // limits of the versions 1 and 2 of the base
		generated     bool
		before, after int
	}{
		{"looser", 3, 5, false, 3, 5},
		{"tighter", 3, 2, false, 3, 2},
		{"looser, snapshot generated", 3, 5, true, 3, 5},
		{"tighter, snapshot generated", 3, 2, true, 3, 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			derived := lengthType("derived", "1", "base", nil)
			if !tt.generated {
				derived = withSnapshot(derived, tt.first)
			}
			reg := registry.New()
			if tt.generated {
				// Generating a snapshot needs the published definition of ElementDefinition.
				reg = wrongTypeRegistry(t, "4.0.1").Clone()
			}
			loadDefinitions(t, reg, withSnapshot(lengthType("base", "1", "", tt.first), tt.first), derived, lengthHost("derived"))
			v := New(reg)
			check := func(step string, limit int) {
				t.Helper()
				if got := lengthIssues(t, v, "derived", strings.Repeat("a", limit)); got != nil {
					t.Errorf("%s, %d characters: %q", step, limit, got)
				}
				if got := lengthIssues(t, v, "derived", strings.Repeat("a", limit+1)); len(got) != 1 {
					t.Errorf("%s, %d characters: %q, want too long", step, limit+1, got)
				}
			}
			if tt.generated {
				if err := reg.EnsureSnapshot(context.Background(), reg.GetByURL(defBase+"derived")); err != nil {
					t.Fatal(err)
				}
			}
			check("first base", tt.before)
			loadDefinitions(t, reg, lengthType("base", "2", "", tt.second))
			check("second base", tt.after)
		})
	}
}

func TestStringLengthPinnedBase(t *testing.T) {
	reg := lengthRegistry(t,
		lengthType("base", "1", "", 3), lengthType("base", "2", "", 5),
		lengthType("pinned", "1", defBase+"base|1", nil),
		lengthType("missing", "1", defBase+"base|9", 4),
		lengthType("unlimited", "1", defBase+"base|9", nil),
		lengthType("late", "1", "absent", nil),
		lengthHost("pinned", "missing", "unlimited", "late"))
	v := New(reg)
	for _, tt := range []struct {
		typ  string
		n    int
		want []string
	}{
		{"pinned", 3, nil},
		{"pinned", 4, tooLong("4", "3")},
		{"missing", 4, nil}, // a pinned version that is not loaded: only its own limit
		{"missing", 5, tooLong("5", "4")},
		{"unlimited", 9, nil},
		{"late", 9, nil}, // its base is not loaded yet
	} {
		if got := lengthIssues(t, v, tt.typ, strings.Repeat("a", tt.n)); !slices.Equal(got, tt.want) {
			t.Errorf("%s, %d characters: %q, want %q", tt.typ, tt.n, got, tt.want)
		}
	}
	loadDefinitions(t, reg, lengthType("absent", "1", "", 3))
	if got := lengthIssues(t, v, "late", "abcd"); !slices.Equal(got, tooLong("4", "3")) {
		t.Errorf("late, once its base is loaded: %q", got)
	}
}

// What a type declares by itself is in its differential; a definition without one is read by its snapshot.
func TestStringLengthWhereItIsDeclared(t *testing.T) {
	snapshotOnly := withSnapshot(lengthType("snapshotonly", "1", "", nil), 3)
	delete(snapshotOnly, "differential")
	v := New(lengthRegistry(t, snapshotOnly,
		withSnapshot(lengthType("copied", "1", "", nil), 3),
		lengthHost("snapshotonly", "copied")))
	if got := lengthIssues(t, v, "snapshotonly", "abcd"); !slices.Equal(got, tooLong("4", "3")) {
		t.Errorf("only a snapshot: %q", got)
	}
	if got := lengthIssues(t, v, "copied", "abcd"); got != nil {
		t.Errorf("a limit only in the snapshot of a definition with a differential: %q", got)
	}
}

func TestStringLengthCycleOfBases(t *testing.T) {
	v := New(lengthRegistry(t, lengthType("one", "1", "two", 3), lengthType("two", "1", "one", nil),
		lengthType("self", "1", "self", nil), lengthHost("one", "two", "self")))
	for _, typ := range []string{"one", "two"} {
		if got := lengthIssues(t, v, typ, "abcd"); !slices.Equal(got, tooLong("4", "3")) {
			t.Errorf("%s: %q", typ, got)
		}
	}
	if got := lengthIssues(t, v, "self", "abcd"); got != nil {
		t.Errorf("self: %q", got)
	}
}

func TestStringLengthUnreadableLimit(t *testing.T) {
	for name, limit := range map[string]any{"absent": nil, "a string": "3", "a fraction": 3.5, "zero": 0, "negative": -1} {
		v := New(lengthRegistry(t, lengthType("odd", "1", "", limit), lengthHost("odd")))
		if got := lengthIssues(t, v, "odd", "abcdef"); got != nil {
			t.Errorf("%s: %q", name, got)
		}
	}
}

// A profile of a primitive type does not change the limit of the type itself.
func TestStringLengthOfAProfileOfTheType(t *testing.T) {
	profile := lengthType("text", "1", "text", 1)
	profile["url"], profile["derivation"] = defBase+"text-profile", "constraint"
	v := New(lengthRegistry(t, lengthType("text", "1", "", 3), profile, lengthHost("text")))
	if got := lengthIssues(t, v, "text", "abc"); got != nil {
		t.Errorf("3 characters: %q", got)
	}
}

// Only a text the instance wrote as a JSON string has a length, and the format goes first.
func TestStringLengthOnlyOfStringsOfTheRightFormat(t *testing.T) {
	formatted := withSnapshot(lengthType("letters", "1", "", 3), 3)
	formatted["snapshot"].(map[string]any)["element"].([]any)[1].(map[string]any)["type"] = []any{map[string]any{
		"code": systemString, "extension": []any{map[string]any{"url": "http://hl7.org/fhir/StructureDefinition/regex", "valueString": "[a-z]+"}}}}
	reg := lengthRegistry(t, formatted, lengthType("integer", "1", "", 1), lengthType("short", "1", "", 3),
		lengthHost("letters", "integer", "short"))
	v := New(reg)
	if got := lengthIssues(t, v, "letters", "ab1d"); !slices.Equal(got, []string{string(issue.DiagTypeInvalidFormat)}) {
		t.Errorf("wrong format and too long: %q, want only the format", got)
	}
	if got := lengthIssues(t, v, "letters", "abcd"); !slices.Equal(got, tooLong("4", "3")) {
		t.Errorf("right format and too long: %q", got)
	}
	if got := lengthIssues(t, v, "integer", float64(12345)); got != nil {
		t.Errorf("a JSON number: %q", got)
	}
	if got := lengthIssues(t, v, "short", float64(12345)); !slices.Equal(got, []string{string(issue.DiagTypeWrongJSONType)}) {
		t.Errorf("a number where a string goes: %q", got)
	}
	// Normalize already reported the JSON type of a coerced value, whose text the instance wrote otherwise.
	res := issue.NewResult()
	v.validatePrimitiveValue("12345", &resolvedElement{resolvedType: "short"}, "Host.short", true, res)
	if len(res.Issues) != 0 {
		t.Errorf("a coerced value: %+v", res.Issues)
	}
}

func TestStringLengthOfASinglePrimitive(t *testing.T) {
	v := New(lengthRegistry(t, lengthType("short", "1", "", 3)))
	for value, valid := range map[string]bool{"abc": true, "abcd": false} {
		res := issue.NewResult()
		ok := v.ValidateSinglePrimitive(value, "short", "x", res)
		want := 1
		if valid {
			want = 0
		}
		if ok != valid || len(res.Issues) != want {
			t.Errorf("%s: %v, %+v", value, ok, res.Issues)
		}
	}
}

// Of the published definitions only string declares a limit, of 1024*1024 characters (datatypes.html#string), and
// markdown (datatypes.html#markdown), code and id, which derive from it, have it.
func TestStringLengthOfThePublishedTypes(t *testing.T) {
	limited := map[string]bool{"string": true, "markdown": true, "code": true, "id": true}
	for _, version := range []string{"4.0.1", "4.3.0", "5.0.0"} {
		reg := wrongTypeRegistry(t, version)
		v := New(reg)
		found := 0
		for _, typ := range reg.AllTypes() {
			if !reg.IsPrimitiveType(typ) {
				continue
			}
			want := 0
			if limited[typ] {
				want, found = 1024*1024, found+1
			}
			if got := v.maxLengthOf(typ); got != want {
				t.Errorf("%s, %s: limit %d, want %d", version, typ, got, want)
			}
		}
		if found != len(limited) {
			t.Errorf("%s: %d limited types found, want %d", version, found, len(limited))
		}
	}
}

// The walk and the count run for every text: on the path that passes they allocate nothing.
func TestStringLengthDoesNotAllocate(t *testing.T) {
	v := New(wrongTypeRegistry(t, "4.0.1"))
	long := strings.Repeat("ñ", 1024*1024) // more bytes than the limit, so it is counted
	res := issue.NewResult()
	for _, typ := range []string{"string", "code", "uri"} {
		for _, text := range []string{"final", long} {
			if n := testing.AllocsPerRun(10, func() { v.validateLength(text, typ, "x", res) }); n != 0 {
				t.Errorf("%s, %d bytes: %v allocations", typ, len(text), n)
			}
		}
	}
	if len(res.Issues) != 0 {
		t.Errorf("issues: %+v", res.Issues)
	}
}

// BenchmarkStringLength is the check alone: the walk of a type two bases down, and the count of a text over the
// limit in bytes.
func BenchmarkStringLength(b *testing.B) {
	packages, err := loader.NewLoader("").LoadFromEmbeddedData(specs.GetPackages("4.0.1"))
	if err != nil {
		b.Fatal(err)
	}
	reg := registry.New()
	if err := reg.LoadFromPackages(packages); err != nil {
		b.Fatal(err)
	}
	v := New(reg)
	res := issue.NewResult()
	for _, c := range []struct{ name, typ, text string }{
		{"string", "string", "final"},
		{"code", "code", "final"},
		{"1MB", "string", strings.Repeat("a", 1024*1024+1)},
		{"4MB of emoji", "string", strings.Repeat("\U0001F600", 1024*1024)},
	} {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				v.validateLength(c.text, c.typ, "x", res)
				res.Issues = res.Issues[:0]
			}
		})
	}
}
