package primitive

import (
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/registry"
)

// Plan docs/plans/2027-01-01-string-control-characters.md (#323), ADR-012: "Strings SHOULD not contain Unicode
// character points below 32" and "Markdown content SHALL NOT contain" them, except tab, CR and LF (datatypes.html),
// in R4 and R4B; in R5 markdown is subject to the rules of string. The definitions here are made for the test.

const (
	ctlWarning = "warning " + string(issue.DiagTypeStringControlCharacter) + ": String contains control characters, which it should not: "
	ctlError   = "error " + string(issue.DiagTypeMarkdownControlCharacter) + ": Markdown contains control characters, which it SHALL NOT: "
)

// ctlType is a primitive type written for fhirVersion ("" for none) that derives from base.
func ctlType(name, fhirVersion, base string) map[string]any {
	d := lengthType(name, "1", base, nil)
	if fhirVersion != "" {
		d["fhirVersion"] = fhirVersion
	}
	return d
}

// ctlRegistry validates validated ("" for none) and holds defs.
func ctlRegistry(t testing.TB, validated string, defs ...map[string]any) *registry.Registry {
	t.Helper()
	reg := registry.New()
	reg.SetFHIRVersion(validated)
	loadDefinitions(t, reg, defs...)
	return reg
}

// ctlIssues are the issues of validating {typ: value} against Host, as "severity ID: message".
func ctlIssues(t testing.TB, v *Validator, typ, value string) []string {
	t.Helper()
	data := map[string]any{"resourceType": "Host", typ: value}
	issues := v.ValidateData(data, v.registry.GetByURL(defBase+"Host")).Issues
	got := make([]string, 0, len(issues))
	for _, is := range issues {
		if is.Code != issue.CodeInvalid || !slices.Equal(is.Expression, []string{"Host." + typ}) {
			t.Errorf("issue %+v, want an invalid one at Host.%s", is, typ)
		}
		got = append(got, string(is.Severity)+" "+is.MessageID+": "+is.Diagnostics)
	}
	return got
}

// A value is judged by the release the nearest markdown of its type's ancestry was written for.
func TestControlCharactersByAncestry(t *testing.T) {
	const value, named = "a\fb", "U+000C"
	warning, failure := []string{ctlWarning + named}, []string{ctlError + named}
	str := ctlType("string", "4.0.1", "")
	md := func(version string) map[string]any { return ctlType("markdown", version, "string") }
	for _, tt := range []struct {
		name      string
		validated string
		then      string // the version validated after loading, if it changes
		typ       string
		want      []string
		defs      []map[string]any
	}{
		{"string", "", "", "string", warning, []map[string]any{str}},
		{"markdown R4", "", "", "markdown", failure, []map[string]any{str, md("4.0.1")}},
		{"markdown R4B", "", "", "markdown", failure, []map[string]any{str, md("4.3.0")}},
		{"markdown 4.0.0", "", "", "markdown", failure, []map[string]any{str, md("4.0.0")}},
		{"markdown R5", "", "", "markdown", warning, []map[string]any{str, md("5.0.0")}},
		{"markdown STU3", "", "", "markdown", warning, []map[string]any{str, md("3.0.2")}},
		{"derived from markdown", "", "", "own", failure, []map[string]any{str, md("4.0.1"), ctlType("own", "4.0.1", "markdown")}},
		{"two bases down", "", "", "deeper", failure, []map[string]any{str, md("4.0.1"),
			ctlType("own", "4.0.1", "markdown"), ctlType("deeper", "4.0.1", "own")}},
		{"R5 type of R4 markdown", "", "", "own", failure, []map[string]any{str, md("4.0.1"), ctlType("own", "5.0.0", "markdown")}},
		{"R4 type of R5 markdown", "", "", "own", warning, []map[string]any{str, md("5.0.0"), ctlType("own", "4.0.1", "markdown")}},
		{"R4 markdown validating R5", "5.0.0", "", "markdown", failure, []map[string]any{str, md("4.0.1")}},
		{"R5 markdown validating R4", "4.0.1", "", "markdown", warning, []map[string]any{str, md("5.0.0")}},
		{"no fhirVersion, validating R4", "4.0.1", "", "markdown", failure, []map[string]any{str, md("")}},
		{"no fhirVersion, validating R4B", "4.3.0", "", "markdown", failure, []map[string]any{str, md("")}},
		{"no fhirVersion, validating R5", "5.0.0", "", "markdown", warning, []map[string]any{str, md("")}},
		{"no fhirVersion, loaded under R4, then R5", "4.0.1", "5.0.0", "markdown", failure, []map[string]any{str, md("")}},
		{"no version at all", "", "", "markdown", warning, []map[string]any{str, md("")}},
		{"pinned base", "", "", "own", failure, []map[string]any{str, md("4.0.1"),
			func() map[string]any { d := md("5.0.0"); d["version"] = "2"; return d }(),
			ctlType("own", "5.0.0", defBase+"markdown|1")}},
		{"the nearest of two markdowns", "", "", "own", warning, []map[string]any{str, md("4.0.1"),
			func() map[string]any {
				d := ctlType("markdown", "5.0.0", defBase+"markdown|1")
				d["version"] = "2"
				return d
			}(),
			ctlType("own", "4.0.1", defBase+"markdown|2")}},
		{"a cycle through string", "", "", "own", warning, []map[string]any{ctlType("string", "4.0.1", "own"), ctlType("own", "4.0.1", "string")}},
		{"a cycle through markdown", "", "", "own", failure, []map[string]any{ctlType("markdown", "4.0.1", "own"),
			ctlType("own", "4.0.1", "string"), ctlType("string", "4.0.1", "markdown")}},
		{"a cycle with no string", "", "", "own", nil, []map[string]any{ctlType("own", "4.0.1", "other"), ctlType("other", "4.0.1", "own")}},
		{"not derived from string", "", "", "uri", nil, []map[string]any{str, ctlType("uri", "4.0.1", "")}},
		{"its base is not loaded", "", "", "own", nil, []map[string]any{str, ctlType("own", "4.0.1", "absent")}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			reg := ctlRegistry(t, tt.validated, append(tt.defs, lengthHost(tt.typ))...)
			if tt.then != "" {
				reg.SetFHIRVersion(tt.then)
			}
			if got := ctlIssues(t, New(reg), tt.typ, value); !slices.Equal(got, tt.want) {
				t.Errorf("%q, want %q", got, tt.want)
			}
		})
	}
}

// Nothing of the ancestry is kept: a base loaded again changes the verdict of a type already judged.
func TestControlCharactersFollowTheBase(t *testing.T) {
	reg := ctlRegistry(t, "", ctlType("string", "4.0.1", ""), ctlType("markdown", "4.0.1", "string"),
		ctlType("own", "4.0.1", "markdown"), lengthHost("own"))
	v := New(reg)
	check := func(step string, want ...string) {
		t.Helper()
		if got := ctlIssues(t, v, "own", "a\x01b"); !slices.Equal(got, want) {
			t.Errorf("%s: %q, want %q", step, got, want)
		}
	}
	check("the first markdown", ctlError+"U+0001")
	second := ctlType("markdown", "5.0.0", "string")
	second["version"] = "2"
	loadDefinitions(t, reg, second)
	check("markdown loaded again", ctlWarning+"U+0001")
	third := ctlType("markdown", "5.0.0", "")
	third["version"] = "3"
	loadDefinitions(t, reg, third)
	// own still derives from markdown, which no longer derives from string.
	check("markdown no longer a string")
}

// A profile of markdown that an element names (type.profile) is not in the ancestry of the element's type.
func TestControlCharactersUnderATypeProfile(t *testing.T) {
	profile := ctlType("markdown", "5.0.0", "markdown")
	profile["url"], profile["derivation"] = defBase+"markdown-profile", "constraint"
	host := lengthHost("markdown")
	element := host["snapshot"].(map[string]any)["element"].([]map[string]any)[1]
	element["type"] = []any{map[string]any{"code": "markdown", "profile": []any{defBase + "markdown-profile"}}}
	v := New(ctlRegistry(t, "", ctlType("string", "4.0.1", ""), ctlType("markdown", "4.0.1", "string"), profile, host))
	if got := ctlIssues(t, v, "markdown", "a\x01b"); !slices.Equal(got, []string{ctlError + "U+0001"}) {
		t.Errorf("%q", got)
	}
}

func TestControlCharactersNamed(t *testing.T) {
	v := New(ctlRegistry(t, "", ctlType("string", "4.0.1", ""), lengthHost("string")))
	for value, want := range map[string]string{
		"\f":                   "U+000C",
		"\x00":                 "U+0000",
		"a\x1f\x0bb":           "U+000B, U+001F",
		"\f\x01\f":             "U+0001, U+000C",
		"\x01\x01\x01":         "U+0001",
		"\x1f\x00\t\r\n é\x0e": "U+0000, U+000E, U+001F",
	} {
		if got := ctlIssues(t, v, "string", value); !slices.Equal(got, []string{ctlWarning + want}) {
			t.Errorf("%q: %q, want %q", value, got, want)
		}
	}
	for _, value := range []string{"a", " ", "a\tb\r\nc", "\u007f\u0085\u2028é\U0001F600"} {
		if got := ctlIssues(t, v, "string", value); len(got) != 0 {
			t.Errorf("%q: %q", value, got)
		}
	}
}

// Normalize already reported a coerced value, whose text the instance wrote otherwise.
func TestControlCharactersOfACoercedValue(t *testing.T) {
	v := New(ctlRegistry(t, "", ctlType("string", "4.0.1", "")))
	res := issue.NewResult()
	v.validatePrimitiveValue("1\x01", &resolvedElement{resolvedType: "string"}, "Host.string", true, res)
	if len(res.Issues) != 0 {
		t.Errorf("a coerced value: %+v", res.Issues)
	}
}

func TestControlCharactersOfASinglePrimitive(t *testing.T) {
	long := strings.Repeat("a", 1024*1024) + "\f"
	const tooLongError = "error TYPE_STRING_TOO_LONG: String length 1048577 exceeds maximum 1048576"
	for _, tt := range []struct {
		name, version, typ, value string
		earlier                   bool // the result already has an error
		valid                     bool
		want                      []string
	}{
		{"a warning", "4.0.1", "string", "a\fb", false, true, []string{ctlWarning + "U+000C"}},
		{"a warning after an error", "4.0.1", "string", "a\fb", true, true, []string{ctlWarning + "U+000C"}},
		{"clean after an error", "4.0.1", "string", "ab", true, true, nil},
		{"markdown R4", "4.0.1", "markdown", "a\fb", false, false, []string{ctlError + "U+000C"}},
		{"markdown R4B", "4.3.0", "markdown", "a\x01b", false, false, []string{ctlError + "U+0001"}},
		{"markdown R5", "5.0.0", "markdown", "a\x01b", false, true, []string{ctlWarning + "U+0001"}},
		{"markdown too long", "4.0.1", "markdown", long, false, false, []string{ctlError + "U+000C", tooLongError}},
		{"string too long", "4.0.1", "string", long, false, false, []string{ctlWarning + "U+000C", tooLongError}},
		{"wrong format", "5.0.0", "code", "a\fb", false, false,
			[]string{"error TYPE_INVALID_FORMAT: Value 'a\fb' does not match expected format for type code"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			v := New(wrongTypeRegistry(t, tt.version))
			res := issue.NewResult()
			if tt.earlier {
				res.AddError(issue.CodeStructure, "unrelated")
			}
			before := len(res.Issues)
			if ok := v.ValidateSinglePrimitive(tt.value, tt.typ, "x", res); ok != tt.valid {
				t.Errorf("returned %v, want %v", ok, tt.valid)
			}
			got := make([]string, 0, len(res.Issues)-before)
			for _, is := range res.Issues[before:] {
				got = append(got, string(is.Severity)+" "+is.MessageID+": "+is.Diagnostics)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("%.300q, want %q", got, tt.want)
			}
		})
	}
}

func TestControlCharactersConcurrently(t *testing.T) {
	v := New(ctlRegistry(t, "", ctlType("string", "4.0.1", ""), ctlType("markdown", "4.0.1", "string"),
		ctlType("own", "4.0.1", "markdown"), lengthHost("own", "string")))
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 20 {
				if got := ctlIssues(t, v, "own", "a\x01b"); !slices.Equal(got, []string{ctlError + "U+0001"}) {
					t.Errorf("own: %q", got)
				}
				if got := ctlIssues(t, v, "string", "a\x01b"); !slices.Equal(got, []string{ctlWarning + "U+0001"}) {
					t.Errorf("string: %q", got)
				}
			}
		}()
	}
	wg.Wait()
}

// A clean text costs a pass over its bytes, and nothing more.
func TestControlCharactersDoNotAllocate(t *testing.T) {
	v := New(wrongTypeRegistry(t, "4.0.1"))
	long := strings.Repeat("ñ\t\r\n", 1024)
	res := issue.NewResult()
	for _, typ := range []string{"string", "markdown", "code", "uri"} {
		for _, text := range []string{"final", long} {
			if n := testing.AllocsPerRun(10, func() { v.validateCharacters(text, typ, "x", res) }); n != 0 {
				t.Errorf("%s, %d bytes: %v allocations", typ, len(text), n)
			}
		}
	}
	if len(res.Issues) != 0 {
		t.Errorf("issues: %+v", res.Issues)
	}
}
