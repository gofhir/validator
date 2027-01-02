package validator

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
)

// Plan docs/plans/2027-01-01-code-white-space.md (#325), ADR-013. The expected verdicts are those of
// datatypes.html#code: "a code is restricted to a string which has at least one character and no leading or trailing
// whitespace, and where there is no whitespace other than single spaces in the contents".

// cwsWhiteSpace is the Unicode property White_Space (PropList.txt): 25 characters.
var cwsWhiteSpace = []rune{
	0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x20, 0x85, 0xa0, 0x1680,
	0x2000, 0x2001, 0x2002, 0x2003, 0x2004, 0x2005, 0x2006, 0x2007, 0x2008, 0x2009, 0x200a,
	0x2028, 0x2029, 0x202f, 0x205f, 0x3000,
}

// cwsErrors validates body and returns the issues about the type of a value and every other error, as "severity ID
// code @ path", sorted.
func cwsErrors(t testing.TB, v *Validator, body string) []string {
	t.Helper()
	res, err := v.Validate(context.Background(), []byte(body))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, is := range res.Issues {
		if strings.HasPrefix(is.MessageID, "TYPE_") || is.Severity == issue.SeverityError &&
			!strings.HasPrefix(is.MessageID, "EXTENSION_") {
			got = append(got, fmt.Sprintf("%s %s %s @ %s", is.Severity, is.MessageID, is.Code, strings.Join(is.Expression, ",")))
		}
	}
	slices.Sort(got)
	return got
}

func TestCodeWhiteSpaceOneByOne(t *testing.T) {
	const value = "Patient.extension[0].valueCode"
	for _, version := range ctlVersions {
		t.Run(version, func(t *testing.T) {
			v := crValidator(t, version)
			check := func(text string, want ...string) {
				t.Helper()
				if got := ctlTypeIssues(t, v, ctlExtension("valueCode", text)); !slices.Equal(got, want) {
					t.Errorf("%q: %q, want %q", text, got, want)
				}
			}
			bad := slFormatAt(value)
			for _, c := range cwsWhiteSpace {
				s := string(c)
				if c == ' ' {
					check("a" + s + "b")
				} else {
					check("a"+s+"b", bad)
				}
				check(s+"ab", bad)
				check("ab"+s, bad)
				check(s, bad)
			}
			check("", bad)
			check("a  b", bad)
			check("a \u00a0b", bad)
			check("ab")
			check("a b")
			check("a b c d")
			// Not white space.
			for _, c := range []rune{0x200b, 0xfeff, 0x7f, 0x180e, 0x2060} {
				check("a" + string(c) + "b")
				check(string(c))
			}
			for _, c := range []rune{0x1c, 0x1d, 0x1e, 0x1f, 0x01} {
				check("a"+string(c)+"b", ctlString(value))
			}
			check("a\x1c\u00a0b", bad)
		})
	}
}

func TestCodeWhiteSpaceByPlace(t *testing.T) {
	const nbsp = "a\u00a0b"
	value := ctlJSON(nbsp)
	long := strings.Repeat("a", slMax) + "\u00a0"
	for _, version := range ctlVersions {
		t.Run(version, func(t *testing.T) {
			v := crValidator(t, version)
			for _, c := range []struct {
				name, body string
				want       []string
			}{
				{"an item of an array", slPatient(`"extension":[{"url":"http://example.org/e","valueTiming":{"repeat":{"frequency":1,"period":1,"periodUnit":"d","dayOfWeek":["mon","tue\u00a0","wed"]}}}]`),
					[]string{"error BINDING_REQUIRED code-invalid @ Patient.extension[0].valueTiming.repeat.dayOfWeek[1]",
						slFormatAt("Patient.extension[0].valueTiming.repeat.dayOfWeek[1]")}},
				{"Coding.code", slPatient(`"extension":[{"url":"http://example.org/e","valueCoding":{"code":` + value + `}}]`),
					[]string{slFormatAt("Patient.extension[0].valueCoding.code")}},
				{"contained", slPatient(`"contained":[{"resourceType":"Patient","id":"c","extension":[{"url":"http://example.org/e","valueCode":` +
					value + `}]}],"link":[{"other":{"reference":"#c"},"type":"seealso"}]`),
					[]string{slFormatAt("Patient.contained[0].extension[0].valueCode")}},
				{"a Bundle entry", `{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"urn:uuid:0d4e1c1a-1b7e-4b8e-9d0a-0a1b2c3d4e5f","resource":` +
					slPatient(`"extension":[{"url":"http://example.org/e","valueCode":`+value+`}]`) + `}]}`,
					[]string{slFormatAt("Bundle.entry[0].resource.extension[0].valueCode")}},
				{"gender", slPatient(`"gender":"male\u00a0"`),
					[]string{"error BINDING_REQUIRED code-invalid @ Patient.gender", slFormatAt("Patient.gender")}},
				{"only the extensions of a code", slPatient(`"extension":[{"url":"http://example.org/e","_valueCode":{"extension":[{"url":"http://hl7.org/fhir/StructureDefinition/data-absent-reason","valueCode":"unknown"}]}}]`), nil},
				{"a number", slPatient(`"extension":[{"url":"http://example.org/e","valueCode":1}]`),
					[]string{"error TYPE_WRONG_JSON_TYPE value @ Patient.extension[0].valueCode"}},
				{"too long too", slPatient(`"extension":[{"url":"http://example.org/e","valueCode":` + ctlJSON(long) + `}]`),
					[]string{slFormatAt("Patient.extension[0].valueCode"), slAt("Patient.extension[0].valueCode")}},
				{"a string", slPatient(`"name":[{"text":` + value + `}]`), nil},
				{"a markdown", slPatient(`"extension":[{"url":"http://example.org/e","valueMarkdown":` + value + `}]`), nil},
				{"a uri", slPatient(`"extension":[{"url":"http://example.org/e","valueUri":` + ctlJSON("urn:x:a\u00a0b") + `}]`), nil},
			} {
				t.Run(c.name, func(t *testing.T) {
					slices.Sort(c.want)
					if got := cwsErrors(t, v, c.body); !slices.Equal(got, c.want) {
						t.Errorf("got %.300q, want %q", got, c.want)
					}
				})
			}
		})
	}
}

// A slice chosen by a binding receives the text as written: a code with a no-break space is not in the ValueSet, as
// before this rule, and the format error is its own.
func TestCodeWhiteSpaceInASliceByBinding(t *testing.T) {
	const url = "http://example.org/StructureDefinition/code-white-space-slice"
	profile, err := patientProfile(url, func(e map[string]any) []any {
		if e["id"] != "Patient.maritalStatus" {
			return nil
		}
		// The core snapshot does not expand the CodeableConcept, so the slicing and its slice are added whole.
		coding := func(id string, extra map[string]any) map[string]any {
			el := map[string]any{"id": id, "path": "Patient.maritalStatus.coding", "min": 0, "max": "*",
				"type": []any{map[string]any{"code": "Coding"}}, "base": map[string]any{"path": "CodeableConcept.coding", "min": 0, "max": "*"}}
			maps.Copy(el, extra)
			return el
		}
		return []any{
			coding("Patient.maritalStatus.coding", map[string]any{"slicing": map[string]any{"rules": "closed",
				"discriminator": []any{map[string]any{"type": "value", "path": "$this"}}}}),
			coding("Patient.maritalStatus.coding:a", map[string]any{"sliceName": "a",
				"binding": map[string]any{"strength": "required", "valueSet": "http://hl7.org/fhir/ValueSet/administrative-gender"}}),
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	v, err := New(WithVersion("4.0.1"), WithConformanceResources([][]byte{profile}))
	if err != nil {
		t.Fatal(err)
	}
	const coding = "Patient.maritalStatus.coding[0]"
	for _, tt := range []struct {
		code string
		want []string
	}{
		{"male", nil},
		{"xyz", []string{"error CODE_NOT_IN_CODESYSTEM code-invalid @ " + coding + ".code",
			"error SLICING_NO_MATCH structure @ " + coding}},
		{"male\u00a0", []string{"error CODE_NOT_IN_CODESYSTEM code-invalid @ " + coding + ".code",
			slFormatAt(coding + ".code"), "error SLICING_NO_MATCH structure @ " + coding}},
	} {
		body := slPatient(`"meta":{"profile":["` + url + `"]},"maritalStatus":{"coding":[{"system":"http://hl7.org/fhir/administrative-gender","code":` +
			ctlJSON(tt.code) + `}]}`)
		slices.Sort(tt.want)
		if got := cwsErrors(t, v, body); !slices.Equal(got, tt.want) {
			t.Errorf("%q: %q, want %q", tt.code, got, tt.want)
		}
	}
}
