package validator

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
)

// Plan docs/plans/2026-12-31-string-length.md (#304), ADR-011. "Strings SHALL NOT exceed 1MB (1024*1024 characters)
// in size" (datatypes.html#string), and markdown and code are strings. The expected verdicts are those of the
// standard and of the HL7 validator 7.0.11 (docs/plans/evidence/2026-12-31-string-length/probes.md); each difference
// with HL7 says why.

const slMax = 1024 * 1024

var (
	slShared     = sync.OnceValue(func() string { return strings.Repeat("a", slMax+1) })
	slBoundaries = []int{slMax - 1, slMax, slMax + 1}
)

// slA is a text of n characters, n of at most slMax+1, sharing the memory of the others.
func slA(n int) string { return slShared()[:n] }

const (
	slTooLong = string(issue.DiagTypeStringTooLong)
	slFormat  = string(issue.DiagTypeInvalidFormat)
)

// slErrors validates body and returns its errors as "ID code @ path".
func slErrors(t testing.TB, v *Validator, body string) []string {
	t.Helper()
	res, err := v.Validate(context.Background(), []byte(body))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, is := range res.Issues {
		if is.Severity == issue.SeverityError || is.MessageID == slTooLong {
			got = append(got, fmt.Sprintf("%s %s %s @ %s", is.Severity, is.MessageID, is.Code, strings.Join(is.Expression, ",")))
		}
	}
	slices.Sort(got)
	return got
}

// slAt is the error of a text too long at path.
func slAt(path string) string { return "error " + slTooLong + " invalid @ " + path }

func slFormatAt(path string) string { return "error " + slFormat + " value @ " + path }

func slPatient(rest string) string { return `{"resourceType":"Patient",` + rest + `}` }

func slFamily(jsonText string) string { return slPatient(`"name":[{"family":` + jsonText + `}]`) }

func slQuoted(text string) string { return `"` + text + `"` }

type slCase struct {
	name, body string
	want       []string
}

func slCases(version string) []slCase {
	const (
		family = "Patient.name[0].family"
		narr   = `"text":{"status":"generated","div":"<div xmlns=\"http://www.w3.org/1999/xhtml\">`
		ext    = `"extension":[{"url":"http://example.org/e",`
	)
	long := slA(slMax + 1)
	q := slQuoted(long)
	location := func(id string) string {
		return `{"resourceType":"Location","position":{"id":"` + id + `","longitude":3.24,"latitude":3.24}}`
	}
	cases := make([]slCase, 0, 64)
	for _, n := range slBoundaries {
		var want []string
		if n > slMax {
			want = []string{slAt("Location.position.id")}
		}
		cases = append(cases, slCase{fmt.Sprintf("backbone id of %d", n), location(slA(n)), want})
	}
	emoji := "\U0001F600"
	cases = append(cases,
		slCase{"N-1", slFamily(slQuoted(slA(slMax - 1))), nil},
		slCase{"N", slFamily(slQuoted(slA(slMax))), nil},
		slCase{"N+1", slFamily(q), []string{slAt(family)}},
		slCase{"N two-byte characters", slFamily(slQuoted(strings.Repeat("ñ", slMax))), nil},
		slCase{"N+1 two-byte characters", slFamily(slQuoted(strings.Repeat("ñ", slMax+1))), []string{slAt(family)}},
		// HL7 counts UTF-16 units and rejects the next three; a character is a code point here (ADR-011).
		slCase{"N/2+1 emoji", slFamily(slQuoted(strings.Repeat(emoji, slMax/2+1))), nil},
		slCase{"N emoji", slFamily(slQuoted(strings.Repeat(emoji, slMax))), nil},
		slCase{"N-1 letters and an emoji", slFamily(slQuoted(slA(slMax-1) + emoji)), nil},
		slCase{"N+1 emoji", slFamily(slQuoted(strings.Repeat(emoji, slMax+1))), []string{slAt(family)}},
		slCase{"N+1 with combining marks", slFamily(slQuoted(strings.Repeat("e\u0301", slMax/2) + "a")), []string{slAt(family)}},
		slCase{"N and a trailing space", slFamily(slQuoted(slA(slMax) + " ")), []string{slAt(family)}},
		// A lone surrogate is reported, and is one character, U+FFFD.
		slCase{"N and a lone surrogate", slFamily(slQuoted(slA(slMax) + `\ud800`)),
			[]string{"error STRUCTURE_LONE_SURROGATE invalid @ " + family, slAt(family)}},
		slCase{"N-1 and an escaped pair", slFamily(slQuoted(slA(slMax-1) + `\ud83d\ude00`)), nil},

		// The types. HL7 checks only string; markdown and code are strings (datatypes.html).
		slCase{"markdown of N", slPatient(ext + `"valueMarkdown":` + slQuoted(slA(slMax)) + `}]`), nil},
		slCase{"markdown of N+1", slPatient(ext + `"valueMarkdown":` + q + `}]`), []string{slAt("Patient.extension[0].valueMarkdown")}},
		slCase{"code of N+1", slPatient(ext + `"valueCode":` + q + `}]`), []string{slAt("Patient.extension[0].valueCode")}},
		slCase{"string of N+1", slPatient(ext + `"valueString":` + q + `}]`), []string{slAt("Patient.extension[0].valueString")}},
		slCase{"uri", slPatient(ext + `"valueUri":"urn:x:` + long + `"}]`), nil},
		slCase{"url", slPatient(ext + `"valueUrl":"http://example.net/` + long + `"}]`), nil},
		slCase{"base64", slPatient(ext + `"valueBase64Binary":` + slQuoted(strings.Repeat("A", slMax+4)) + `}]`), nil},
		slCase{"narrative", slPatient(narr + long + `</div>"}`), nil},
		// An id over the limit keeps only its format error, as in HL7.
		slCase{"valueId", slPatient(ext + `"valueId":` + q + `}]`), []string{slFormatAt("Patient.extension[0].valueId")}},
		slCase{"Resource.id", slPatient(`"id":` + q), []string{slFormatAt("Patient.id")}},

		// The positions of the HL7 run.
		slCase{"in an array", slPatient(`"name":[{"given":["x",` + q + `]}]`), []string{slAt("Patient.name[0].given[1]")}},
		slCase{"in a contained resource", slPatient(`"contained":[{"resourceType":"Patient","id":"c","name":[{"family":` + q +
			`}]}],"link":[{"other":{"reference":"#c"},"type":"seealso"}]`), []string{slAt("Patient.contained[0].name[0].family")}},
		slCase{"in a Bundle entry", `{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"urn:uuid:53fefa32-fcbb-4ff8-8a92-55ee120877b7",` +
			`"resource":` + slFamily(q) + `}]}`, []string{slAt("Bundle.entry[0].resource.name[0].family")}},
		slCase{"behind a contentReference", `{"resourceType":"Questionnaire","status":"draft","item":[{"linkId":"1","type":"group",` +
			`"item":[{"linkId":"2","type":"group","text":"x","item":[{"linkId":"3","type":"display","text":` + q + `}]}]}]}`,
			[]string{slAt("Questionnaire.item[0].item[0].item[0].text")}},
		slCase{"in a nested extension", slPatient(ext + `"extension":[{"url":"x","valueString":` + q + `}]}]`),
			[]string{slAt("Patient.extension[0].extension[0].valueString")}},
		slCase{"in Parameters", `{"resourceType":"Parameters","parameter":[{"name":"x","valueString":` + q + `}]}`,
			[]string{slAt("Parameters.parameter[0].valueString")}},
		slCase{"two values", slPatient(`"name":[{"family":` + q + `,"given":[` + q + `]}]`),
			[]string{slAt(family), slAt("Patient.name[0].given[0]")}},
		// HL7 reports these two; the id and the extensions of a primitive are not visited yet (#199, #313).
		slCase{"the id of a primitive", slPatient(`"birthDate":"2000-01-01","_birthDate":{"id":` + q + `}`), nil},
		slCase{"an extension of a primitive", slPatient(`"birthDate":"2000-01-01","_birthDate":{"extension":[{"url":"http://example.org/e","valueString":` + q + `}]}`), nil},
		// A profile cannot allow more than the type does.
		slCase{"under a profile that declares more", slPatient(`"meta":{"profile":["` + slProfile + `"]},"name":[{"family":` + q + `}]`),
			[]string{slAt(family)}},
	)
	// The id of a data type is a string in R4 and an id in R4B and R5, by their definitions.
	for name, at := range map[string][2]string{
		"the id of a data type":  {"Patient.name[0].id", slPatient(`"name":[{"id":` + q + `,"family":"x"}]`)},
		"the id of an extension": {"Patient.extension[0].id", slPatient(`"extension":[{"id":` + q + `,"url":"http://example.org/e","valueString":"x"}]`)},
	} {
		want := []string{slFormatAt(at[0])}
		if version == "4.0.1" {
			want = []string{slAt(at[0])}
		}
		cases = append(cases, slCase{name, at[1], want})
	}
	return cases
}

// slByVersion names the cases whose definitions can differ between versions. The others, which take the same path
// in the three, run at real size in R4 only: each is a text of megabytes.
func slByVersion(name string) bool {
	for _, prefix := range []string{"backbone id", "N+1", "markdown of N+1", "code of N+1", "the id of", "valueId", "Resource.id"} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

const slProfile = "http://example.org/StructureDefinition/long-family"

// slDefinitions are a profile of Patient that allows a longer family name, and one of string with its own maxLength,
// which no element names: neither changes the limit of an ordinary string.
func slDefinitions(t testing.TB, version string) [][]byte {
	t.Helper()
	profile := func(url, kind, typ string, element map[string]any) []byte {
		raw, err := json.Marshal(map[string]any{
			"resourceType": "StructureDefinition", "url": url, "name": "X", "status": "active", "fhirVersion": version,
			"kind": kind, "abstract": false, "type": typ, "derivation": "constraint",
			"baseDefinition": "http://hl7.org/fhir/StructureDefinition/" + typ,
			"differential":   map[string]any{"element": []any{element}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	return [][]byte{
		profile(slProfile, "resource", "Patient", map[string]any{"id": "Patient.name.family", "path": "Patient.name.family", "maxLength": 2 * slMax}),
		profile("http://example.org/StructureDefinition/short-string", "primitive-type", "string",
			map[string]any{"id": "string.value", "path": "string.value", "maxLength": 3}),
	}
}

func TestStringLength(t *testing.T) {
	for _, version := range []string{"4.0.1", "4.3.0", "5.0.0"} {
		t.Run(version, func(t *testing.T) {
			// R4B and R5 use the validator the other tests share; the profiles are loaded in R4 only.
			var defs [][]byte
			if version == "4.0.1" {
				defs = slDefinitions(t, version)
			}
			v := crValidator(t, version, defs...)
			for _, c := range slCases(version) {
				if version != "4.0.1" && !slByVersion(c.name) {
					continue
				}
				t.Run(c.name, func(t *testing.T) {
					want := slices.Sorted(slices.Values(c.want))
					if got := slErrors(t, v, c.body); !slices.Equal(got, want) {
						t.Errorf("got %.300q, want %q", got, want)
					}
				})
			}
		})
	}
}

func TestStringLengthMessage(t *testing.T) {
	v := crValidator(t, "4.0.1")
	res, err := v.Validate(context.Background(), []byte(slFamily(slQuoted(slA(slMax+1)))))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, is := range res.Issues {
		if is.MessageID == slTooLong {
			got = append(got, is.Diagnostics)
		}
	}
	if want := []string{"String length 1048577 exceeds maximum 1048576"}; !slices.Equal(got, want) {
		t.Errorf("%q, want %q", got, want)
	}
}

// A code with a tab is wrong in the three versions. In R4 and R4B the regex of code admits the tab, so its
// length is judged too, and both errors come out; R5's regex rejects it, and that is the only error (ADR-013).
func TestStringLengthOfACodeWithATab(t *testing.T) {
	const path = "Patient.extension[0].valueCode"
	body := slPatient(`"extension":[{"url":"http://example.org/e","valueCode":"a\t` + slA(slMax-1) + `"}]`)
	both := []string{slFormatAt(path), slAt(path)}
	for version, want := range map[string][]string{"4.0.1": both, "4.3.0": both, "5.0.0": {slFormatAt(path)}} {
		if got := slErrors(t, crValidator(t, version), body); !slices.Equal(got, want) {
			t.Errorf("%s: %.300q, want %q", version, got, want)
		}
	}
}

// The same text written with \u escapes, or with the keys in another order, gets the same result.
func TestStringLengthMetamorphic(t *testing.T) {
	v := crValidator(t, "4.0.1")
	for _, n := range []int{slMax, slMax + 1} {
		var want []string
		if n > slMax {
			want = []string{slAt("Patient.name[0].family")}
		}
		for name, body := range map[string]string{
			"escaped":   slFamily(slQuoted(strings.Repeat(`\u0061`, n))),
			"reordered": `{"name":[{"family":` + slQuoted(slA(n)) + `}],"resourceType":"Patient"}`,
		} {
			if got := slErrors(t, v, body); !slices.Equal(got, want) {
				t.Errorf("%s, %d characters: %.300q, want %q", name, n, got, want)
			}
		}
	}
}
