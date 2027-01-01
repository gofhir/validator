package bundleref

import (
	"regexp"
	"strings"
	"testing"
	"unicode"
)

// The published pattern of a RESTful URL (references.html#literal) and the rows of the plan's §3
// (docs/plans/2026-12-31-bundle-fullurl.md).
func TestRESTful(t *testing.T) {
	long := strings.Repeat("a", 64)
	for in, want := range map[string]string{ // "" when not RESTful
		"http://example.org/fhir/Patient/p1":               "Patient p1",
		"https://example.org/Patient/p1":                   "Patient p1",
		"HTTP://example.org/fhir/Patient/p1":               "Patient p1",
		"hTtPs://example.org/fhir/Patient/p1":              "Patient p1",
		"http://Patient/Observation/p1":                    "Observation p1",
		"http://[::1]/fhir/Patient/p1":                     "Patient p1",
		"http://me@example.org:8080/~me/Patient/p1":        "Patient p1",
		"http://example.org//Patient/A-b.9":                "Patient A-b.9",
		"http://example.org/fhir/Patient/p1/Observation/o": "Observation o",
		"http://example.org/fhir/Patient/" + long:          "Patient " + long,
		"http://example.org/fhir/Patient/p1/_history/1":    "Patient p1",
		"http://example.org/_history/Patient/p9":           "Patient p9",
		"http://example.org/fhir/_history/Patient/p9":      "Patient p9",
		"http://example.org/fhir/Patient/p1?x=1":           "Patient p1",
		"http://example.org/fhir/Patient/p1?u=a/b":         "Patient p1",
		"http://example.org/fhir/Patient/p%39":             "Patient p9",
		"http://example.org/fhir/%4Fbservation/p1":         "Observation p1",
		"http://example.org/fhir/Widget/p9":                "Widget p9", // the registry's to say
		"http://example.org/fhir/Patient/" + long + "a":    "",
		"http://example.org/fhir/Patient/p1%2Fx":           "",
		"http://example.org/fhir/Patient%2Fp1":             "",
		"http://example.org/fhir/Patient/p_1":              "",
		"http://example.org/fhir/Patient/p%5F1":            "",
		"http://example.org/fhir/Patient/p%":               "",
		"http://example.org/fhir/patient/p1":               "",
		"http://example.org/fhir/Patient/p1/":              "",
		"http://example.org/fhir/Patient/":                 "",
		"http://:80/fhir/Patient/p1":                       "",
		"http://example.org/fhir/Patient/p%39%2":           "",
		"http://example.org/fhir/Patient/p1/_history":      "",
		"http://example.org/fhir/Patient/p9/_history/":     "", // no version
		"http://example.org/a b/Patient/p9":                "",
		"http://example.org/a\tb/Patient/p9":               "",
		"http://example.org/fhir/Patient/p~1":              "",
		"http://example.org/a\vb/Patient/p9":               "",
		"http://example.org/a\u00a0b/Patient/p9":           "",
		"http://example.org/fhir/Patient/p1/_history/%31":  "Patient p1",
		"http://example.org/fhir/Patient/p1/_history/1~":   "",
		"http://example.org/fhir/Patient/p9/%5Fhistory/1":  "Patient p9",
		"http://example.org/fhir/Patient/p9/%5fhistory/1":  "Patient p9",
		"http://example.org/fhir/Patient/p1%3Fx=1":         "", // an encoded ? is no query
		"http://example.org/fhir/Patient?identifier=p1":    "",
		"http://example.org/fhir/Patient/p1/$everything":   "",
		"http://example.org/fhir/Patient/p1#x":             "",
		"http://example.org/fhir/Patient/p1?x#y":           "",
		"http://Patient/p9":                                "",
		"http:///fhir/Patient/p1":                          "",
		"http://me@/fhir/Patient/p1":                       "",
		"http:/example.org/fhir/Patient/p1":                "",
		"http:Patient/p1":                                  "",
		"ftp://example.org/Patient/p1":                     "",
		"http\u017f://example.org/Patient/p1":              "",
		"\x20http://example.org/Patient/p1":                "",
		"urn:example:Patient/p9":                           "",
		"Patient/p1":                                       "",
		"":                                                 "",
	} {
		typeName, id, ok := RESTful(in)
		got := ""
		if ok {
			got = typeName + " " + id
		}
		if got != want || !ok && typeName+id != "" {
			t.Errorf("RESTful(%q) = %q %q %v, want %q", in, typeName, id, ok, want)
		}
	}
}

func FuzzRESTful(f *testing.F) {
	f.Add("http://example.org/fhir/", "Patient", "p1")
	f.Add("%", "?#", "%2")
	f.Fuzz(func(t *testing.T, base, typeName, id string) {
		RESTful(base)
		RESTful(base + typeName + "/" + id)
		if !regexp.MustCompile(`^[A-Z][A-Za-z]+/[A-Za-z0-9\-.]{1,64}$`).MatchString(typeName+"/"+id) || strings.ContainsAny(base, "?#") || strings.ContainsFunc(base, unicode.IsSpace) {
			return
		}
		u := "http://h/" + base + "/" + typeName + "/" + id
		gotType, gotID, ok := RESTful(u)
		if !ok || gotType != typeName || gotID != id {
			t.Errorf("RESTful(%q) = %q %q %v", u, gotType, gotID, ok)
		}
	})
}
