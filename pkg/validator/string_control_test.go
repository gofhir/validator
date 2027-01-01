package validator

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
)

// Plan docs/plans/2027-01-01-string-control-characters.md (#323), ADR-012. The expected verdicts are those of
// datatypes.html: "Strings SHOULD not contain Unicode character points below 32, except for u0009 (horizontal tab),
// u0010 (carriage return) and u0013 (line feed)"; markdown content "SHALL NOT" in R4 and R4B, and in R5 it is
// "subject to the same rules (e.g. length limit, valid characters)" as string.

var ctlVersions = []string{"4.0.1", "4.3.0", "5.0.0"}

// ctlTypeIssues validates body and returns the issues about the type of a value, as "severity ID code @ path", in
// their order.
func ctlTypeIssues(t testing.TB, v *Validator, body string) []string {
	t.Helper()
	res, err := v.Validate(context.Background(), []byte(body))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, is := range res.Issues {
		if strings.HasPrefix(is.MessageID, "TYPE_") {
			got = append(got, fmt.Sprintf("%s %s %s @ %s", is.Severity, is.MessageID, is.Code, strings.Join(is.Expression, ",")))
		}
	}
	return got
}

func ctlString(path string) string {
	return "warning " + string(issue.DiagTypeStringControlCharacter) + " invalid @ " + path
}

// ctlMarkdown is what a markdown with a control character gets in a version.
func ctlMarkdown(version, path string) string {
	if version == "5.0.0" {
		return ctlString(path)
	}
	return "error " + string(issue.DiagTypeMarkdownControlCharacter) + " invalid @ " + path
}

func ctlJSON(text string) string {
	b, err := json.Marshal(text)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func ctlExtension(valueName, text string) string {
	return slPatient(`"extension":[{"url":"http://example.org/e","` + valueName + `":` + ctlJSON(text) + `}]`)
}

func TestControlCharactersOneByOne(t *testing.T) {
	chars := make([]rune, 0, 36)
	for c := range rune(32) {
		chars = append(chars, c)
	}
	chars = append(chars, ' ', 0x7f, 0x85, 0x2028)
	const value = "Patient.extension[0].value"
	for _, version := range ctlVersions {
		t.Run(version, func(t *testing.T) {
			v := crValidator(t, version)
			check := func(c rune, body string, want ...string) {
				t.Helper()
				if got := ctlTypeIssues(t, v, body); !slices.Equal(got, want) {
					t.Errorf("U+%04X: %q, want %q in %s", c, got, want, body)
				}
			}
			for _, c := range chars {
				text := "a" + string(c) + "b"
				reported := c < 32 && c != '\t' && c != '\n' && c != '\r'
				var str, md []string
				if reported {
					str = []string{ctlString("Patient.name[0].text")}
					md = []string{ctlMarkdown(version, value+"Markdown")}
				}
				check(c, slPatient(`"name":[{"text":`+ctlJSON(text)+`}]`), str...)
				check(c, ctlExtension("valueMarkdown", text), md...)
				// An id admits none of these (datatypes.html#id): only its format error.
				check(c, ctlExtension("valueId", text), slFormatAt(value+"Id"))

				// The format of code admits some of them. Accepting them is the known false acceptance of the plan
				// (#325), not conformance: R4 and R4B admit tab, LF, FF and CR by their regex, and the three
				// U+000B, because RE2's \s has no U+000B.
				var code []string
				switch {
				case version == "5.0.0" && (c == '\t' || c == '\n' || c == '\f' || c == '\r'):
					code = []string{slFormatAt(value + "Code")}
				case reported:
					code = []string{ctlString(value + "Code")}
				}
				check(c, ctlExtension("valueCode", text), code...)
			}
		})
	}
}

func TestControlCharactersByPlace(t *testing.T) {
	const ff = `"a\fb"`
	long := strings.Repeat("a", slMax) + "\\f"
	for _, version := range ctlVersions {
		t.Run(version, func(t *testing.T) {
			v := crValidator(t, version)
			const value = "Patient.extension[0].value"
			humanNameID := slFormatAt("Patient.name[0].id")
			if version == "4.0.1" {
				humanNameID = ctlString("Patient.name[0].id")
			}
			for _, c := range []struct {
				name, body string
				want       []string
			}{
				{"two characters", slPatient(`"name":[{"text":"a\f\u0001b"}]`), []string{ctlString("Patient.name[0].text")}},
				{"only a form feed", slPatient(`"name":[{"text":"\f"}]`), []string{ctlString("Patient.name[0].text")}},
				{"items of an array", slPatient(`"name":[{"given":["ok",` + ff + `,"a\u0001b"]}]`),
					[]string{ctlString("Patient.name[0].given[1]"), ctlString("Patient.name[0].given[2]")}},
				{"contained", slPatient(`"contained":[{"resourceType":"Patient","id":"c","name":[{"text":` + ff +
					`}]}],"link":[{"other":{"reference":"#c"},"type":"seealso"}]`), []string{ctlString("Patient.contained[0].name[0].text")}},
				{"valueString", ctlExtension("valueString", "a\fb"), []string{ctlString(value + "String")}},
				{"valueMarkdown", ctlExtension("valueMarkdown", "a\fb"), []string{ctlMarkdown(version, value+"Markdown")}},
				{"Annotation.text", `{"resourceType":"Basic","code":{"text":"x"},"extension":[{"url":"http://example.org/e","valueAnnotation":{"text":` + ff + `}}]}`,
					[]string{ctlMarkdown(version, "Basic.extension[0].valueAnnotation.text")}},
				{"HumanName.id", slPatient(`"name":[{"id":"a\u0001b","text":"x"}]`), []string{humanNameID}},
				{"Resource.id", slPatient(`"id":"a\u0001b"`), []string{slFormatAt("Patient.id")}},
				{"ElementDefinition.id", `{"resourceType":"StructureDefinition","url":"http://example.org/StructureDefinition/x","name":"X",` +
					`"status":"draft","kind":"complex-type","abstract":false,"type":"Extension","differential":{"element":[{"id":"a\u0001b","path":"Extension"}]}}`,
					[]string{ctlString("StructureDefinition.differential.element[0].id")}},
				{"a uri", ctlExtension("valueUri", "urn:x:a\x01b"), nil},
				{"a narrative", slPatient(`"text":{"status":"generated","div":"<div xmlns=\"http://www.w3.org/1999/xhtml\">a\u0001b</div>"}`), nil},
				{"a wrong JSON type", slPatient(`"name":[{"text":1}]`),
					[]string{"error TYPE_WRONG_JSON_TYPE value @ Patient.name[0].text"}},
				{"too long too", slFamily(`"` + long + `"`), []string{ctlString("Patient.name[0].family"), slAt("Patient.name[0].family")}},
				{"markdown too long too", slPatient(`"extension":[{"url":"http://example.org/e","valueMarkdown":"` + long + `"}]`),
					[]string{ctlMarkdown(version, value+"Markdown"), slAt(value + "Markdown")}},
				{"an empty string", slPatient(`"name":[{"text":""}]`), []string{slFormatAt("Patient.name[0].text")}},
				{"an empty markdown", slPatient(`"extension":[{"url":"http://example.org/e","valueMarkdown":""}]`),
					[]string{slFormatAt(value + "Markdown")}},
			} {
				t.Run(c.name, func(t *testing.T) {
					if got := ctlTypeIssues(t, v, c.body); !slices.Equal(got, c.want) {
						t.Errorf("got %.300q, want %q", got, c.want)
					}
				})
			}
		})
	}
}

func TestControlCharactersInStrictMode(t *testing.T) {
	strict, err := New(WithVersion("4.0.1"), WithStrictMode(true))
	if err != nil {
		t.Fatal(err)
	}
	body := func(text string) []byte {
		return []byte(slPatient(`"text":{"status":"generated","div":"<div xmlns=\"http://www.w3.org/1999/xhtml\">x</div>"},"name":[{"text":"` + text + `"}]`))
	}
	for _, tt := range []struct {
		name  string
		v     *Validator
		text  string
		valid bool
	}{
		{"strict, clean", strict, "ab", true},
		{"strict", strict, `a\fb`, false},
		{"not strict", crValidator(t, "4.0.1"), `a\fb`, true},
	} {
		res, err := tt.v.Validate(context.Background(), body(tt.text))
		if err != nil {
			t.Fatal(err)
		}
		if got := !res.HasErrors(); got != tt.valid {
			t.Errorf("%s: valid %v, want %v: %+v", tt.name, got, tt.valid, res.Issues)
		}
	}
}
