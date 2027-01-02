package primitive

import (
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/registry"
)

// Plan docs/plans/2027-01-01-code-white-space.md (#325), ADR-013: "a code is restricted to a string which has at
// least one character and no leading or trailing whitespace, and where there is no whitespace other than single
// spaces in the contents" (datatypes.html#code). White space is the Unicode property White_Space. The definitions
// here are made for the test.

func cwsFormat(value, typ string) string {
	return "error " + string(issue.DiagTypeInvalidFormat) + ": Value '" + value + "' does not match expected format for type " + typ
}

// cwsType is a primitive type, with a snapshot, that derives from base ("" for none). Its value has the regex, if it
// is not "".
func cwsType(name, base, regex string) map[string]any {
	d := lengthType(name, "1", base, nil)
	value := lengthValue(name, nil)
	if regex != "" {
		value["type"] = []any{map[string]any{"code": systemString, "extension": []any{
			map[string]any{"url": "http://hl7.org/fhir/StructureDefinition/regex", "valueString": regex},
		}}}
	}
	d["snapshot"] = map[string]any{"element": []map[string]any{{"id": name, "path": name}, value}}
	d["differential"] = map[string]any{"element": []map[string]any{{"id": name, "path": name}, value}}
	return d
}

func cwsRegistry(t testing.TB, defs ...map[string]any) *registry.Registry {
	t.Helper()
	reg := registry.New()
	loadDefinitions(t, reg, defs...)
	return reg
}

// cwsIssues are the issues of validating {typ: value} against Host, as "severity ID: message".
func cwsIssues(t testing.TB, v *Validator, typ, value string) []string {
	t.Helper()
	data := map[string]any{"resourceType": "Host", typ: value}
	issues := v.ValidateData(data, v.registry.GetByURL(defBase+"Host")).Issues
	got := make([]string, 0, len(issues))
	for _, is := range issues {
		code := issue.CodeInvalid
		if is.MessageID == string(issue.DiagTypeInvalidFormat) {
			code = issue.CodeValue
		}
		if is.Code != code || !slices.Equal(is.Expression, []string{"Host." + typ}) {
			t.Errorf("issue %+v, want a %s one at Host.%s", is, code, typ)
		}
		got = append(got, string(is.Severity)+" "+is.MessageID+": "+is.Diagnostics)
	}
	return got
}

// A type is a code if it is one, or derives from it.
func TestCodeWhiteSpaceByAncestry(t *testing.T) {
	const value = "a\u00a0b"
	code := func() map[string]any { return cwsType("code", "", "") }
	// logical is a logical model whose type has the name of the primitive.
	logical := func() map[string]any {
		d := cwsType("code", "", "")
		d["kind"], d["url"] = "logical", defBase+"logical"
		return d
	}
	pinned := func(version, base string) map[string]any {
		d := cwsType("mid", base, "")
		d["version"] = version
		return d
	}
	for _, tt := range []struct {
		name, typ string
		judged    bool
		defs      []map[string]any
	}{
		{"code", "code", true, []map[string]any{code()}},
		{"derived", "own", true, []map[string]any{code(), cwsType("own", "code", "")}},
		{"two bases down", "deeper", true, []map[string]any{code(), cwsType("own", "code", ""), cwsType("deeper", "own", "")}},
		{"string", "string", false, []map[string]any{cwsType("string", "", "")}},
		{"code derived from string", "code", true, []map[string]any{cwsType("string", "", ""), cwsType("code", "string", "")}},
		{"markdown", "markdown", false, []map[string]any{cwsType("string", "", ""), cwsType("markdown", "string", "")}},
		{"id", "id", false, []map[string]any{cwsType("string", "", ""), cwsType("id", "string", "")}},
		{"uri", "uri", false, []map[string]any{cwsType("uri", "", "")}},
		{"a logical model called code", "own", false, []map[string]any{logical(), cwsType("own", defBase+"logical", "")}},
		{"its base is not loaded", "own", false, []map[string]any{cwsType("own", "code", "")}},
		{"a cycle", "own", false, []map[string]any{cwsType("own", "other", ""), cwsType("other", "own", "")}},
		{"a cycle through code", "own", true, []map[string]any{cwsType("code", "own", ""), cwsType("own", "code", "")}},
		{"a pinned base that is a code", "own", true, []map[string]any{code(), pinned("1", "code"), pinned("2", ""),
			cwsType("own", defBase+"mid|1", "")}},
		{"a pinned base that is not", "own", false, []map[string]any{code(), pinned("1", ""), pinned("2", "code"),
			cwsType("own", defBase+"mid|1", "")}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			v := New(cwsRegistry(t, append(tt.defs, lengthHost(tt.typ))...))
			var want []string
			if tt.judged {
				want = []string{cwsFormat(value, tt.typ)}
			}
			if got := cwsIssues(t, v, tt.typ, value); !slices.Equal(got, want) {
				t.Errorf("%q, want %q", got, want)
			}
		})
	}
}

// Nothing of the ancestry is kept: a base loaded later, or loaded again, changes the verdict of a type already judged.
func TestCodeWhiteSpaceFollowsTheBase(t *testing.T) {
	reg := cwsRegistry(t, cwsType("code", "", ""), cwsType("own", "mid", ""), lengthHost("own"))
	v := New(reg)
	check := func(step string, judged bool) {
		t.Helper()
		var want []string
		if judged {
			want = []string{cwsFormat("a\u00a0b", "own")}
		}
		if got := cwsIssues(t, v, "own", "a\u00a0b"); !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", step, got, want)
		}
	}
	load := func(version, base string) {
		d := cwsType("mid", base, "")
		d["version"] = version
		loadDefinitions(t, reg, d)
	}
	check("no base loaded", false)
	load("1", "code")
	check("the base is a code", true)
	load("2", "")
	check("the base replaced, no longer a code", false)
	load("3", "code")
	check("the base replaced, a code again", true)
}

// The published regex, or that of a derived type, is still applied, and a value gets one format error.
func TestCodeWhiteSpaceAndTheRegex(t *testing.T) {
	for _, tt := range []struct {
		name, regex, value string
		valid              bool
	}{
		{"no regex, empty", "", "", false},
		{"no regex, two spaces", "", "a  b", false},
		{"no regex, one space", "", "a b", true},
		{"no regex, a space at the start", "", " ab", false},
		{"no regex, a space at the end", "", "ab ", false},
		{"a laxer regex, a space at the start", `[\s\S]*`, " ab", false},
		{"a laxer regex, a space at the end", `[\s\S]*`, "ab ", false},
		{"a laxer regex, two spaces", `[\s\S]*`, "a  b", false},
		{"a laxer regex, empty", `[\s\S]*`, "", false},
		{"a stricter regex, one space", `[a-z]+`, "a b", false},
		{"a stricter regex, both fail", `[a-z]+`, "a  b", false},
		{"a stricter regex, valid", `[a-z]+`, "ab", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			v := New(cwsRegistry(t, cwsType("code", "", ""), cwsType("own", "code", tt.regex), lengthHost("own")))
			var want []string
			if !tt.valid {
				want = []string{cwsFormat(tt.value, "own")}
			}
			if got := cwsIssues(t, v, "own", tt.value); !slices.Equal(got, want) {
				t.Errorf("%q, want %q", got, want)
			}
		})
	}
}

func TestCodeWhiteSpaceOfASinglePrimitive(t *testing.T) {
	long := strings.Repeat("a", 1024*1024) + "\u00a0"
	const tooLongError = "error TYPE_STRING_TOO_LONG: String length 1048577 exceeds maximum 1048576"
	for _, version := range []string{"4.0.1", "4.3.0", "5.0.0"} {
		v := New(wrongTypeRegistry(t, version))
		for _, tt := range []struct {
			name, typ, value string
			want             []string
		}{
			{"no-break space", "code", "a\u00a0b", []string{cwsFormat("a\u00a0b", "code")}},
			{"vertical tab", "code", "a\vb", []string{cwsFormat("a\vb", "code")}},
			{"one space", "code", "a b", nil},
			{"with an information separator", "code", "a\x1cb",
				[]string{"warning TYPE_STRING_CONTROL_CHARACTER: String contains control characters, which it should not: U+001C"}},
			{"both", "code", "a\x1c\u00a0b", []string{cwsFormat("a\x1c\u00a0b", "code")}},
			{"too long too", "code", long, []string{cwsFormat(long[:47]+"...", "code"), tooLongError}},
			{"a string", "string", "a\u00a0b", nil},
		} {
			t.Run(version+" "+tt.name, func(t *testing.T) {
				res := issue.NewResult()
				valid := v.ValidateSinglePrimitive(tt.value, tt.typ, "x", res)
				got := make([]string, 0, len(res.Issues))
				want := true
				for _, is := range res.Issues {
					if !slices.Equal(is.Expression, []string{"x"}) {
						t.Errorf("issue %+v, want it at x", is)
					}
					want = want && is.Severity != issue.SeverityError
					got = append(got, string(is.Severity)+" "+is.MessageID+": "+is.Diagnostics)
				}
				if valid != want {
					t.Errorf("returned %v, want %v", valid, want)
				}
				if !slices.Equal(got, tt.want) {
					t.Errorf("%.300q, want %.300q", got, tt.want)
				}
			})
		}
	}
}

// Normalize already reported a coerced value, whose text the instance wrote otherwise.
func TestCodeWhiteSpaceOfACoercedValue(t *testing.T) {
	v := New(cwsRegistry(t, cwsType("code", "", "")))
	res := issue.NewResult()
	// The text has a white space a code may not have: only the coercion keeps it from being judged.
	v.validatePrimitiveValue("1\u00a02", &resolvedElement{resolvedType: "code"}, "Host.code", true, res)
	if len(res.Issues) != 0 {
		t.Errorf("a coerced value: %+v", res.Issues)
	}
}

func TestCodeWhiteSpaceConcurrently(t *testing.T) {
	v := New(cwsRegistry(t, cwsType("code", "", ""), cwsType("own", "code", ""), cwsType("string", "", ""),
		lengthHost("own", "string")))
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 20 {
				if got := cwsIssues(t, v, "own", "a\u00a0b"); !slices.Equal(got, []string{cwsFormat("a\u00a0b", "own")}) {
					t.Errorf("own: %q", got)
				}
				if got := cwsIssues(t, v, "string", "a\u00a0b"); len(got) != 0 {
					t.Errorf("string: %q", got)
				}
			}
		}()
	}
	wg.Wait()
}
