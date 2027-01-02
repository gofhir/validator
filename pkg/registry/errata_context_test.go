package registry

import (
	"encoding/json"
	"slices"
	"testing"
)

// A context of use is added only to the definition an erratum names: its release, its url and
// exactly the contexts published, each only a type and an expression (ADR-004).
func TestContextErrataOnlyOnThePublishedDefinition(t *testing.T) {
	const core = "http://hl7.org/fhir/StructureDefinition/"
	element := func(expression string) map[string]any {
		return map[string]any{"type": "element", "expression": expression}
	}
	// version-specific-use limits a context to some releases.
	qualified := func(expression string) map[string]any {
		c := element(expression)
		c["extension"] = []any{map[string]any{"url": core + "version-specific-use", "extension": []any{
			map[string]any{"url": "startFhirVersion", "valueCode": "4.0"}}}}
		return c
	}
	load := func(t *testing.T, version, url string, contexts []any) []string {
		t.Helper()
		sd, err := json.Marshal(map[string]any{"resourceType": "StructureDefinition", "url": url, "fhirVersion": version,
			"kind": "complex-type", "abstract": false, "type": "Extension", "derivation": "constraint",
			"baseDefinition": core + "Extension", "context": contexts})
		if err != nil {
			t.Fatal(err)
		}
		r := New()
		r.SetFHIRVersion(version)
		ecvLoad(t, r, string(sd))
		loaded := r.GetByURL(url).Context
		got := make([]string, 0, len(loaded))
		for _, c := range loaded {
			got = append(got, c.Type+" "+c.Expression)
		}
		return got
	}
	for _, tt := range []struct {
		id        string
		published []string
		added     map[string][]string // by FHIR version
	}{
		{"structuredefinition-fhir-type", []string{"ElementDefinition.type.code"}, map[string][]string{
			"4.0.1": {"ElementDefinition.type"}, "4.3.0": {"ElementDefinition.type"}}},
		{"structuredefinition-normative-version", []string{"StructureDefinition"}, map[string][]string{
			"4.0.1": {"CanonicalResource", "ElementDefinition"}, "4.3.0": {"CanonicalResource", "ElementDefinition"}}},
		{"elementdefinition-bindingName", []string{"ElementDefinition.binding"}, map[string][]string{
			"4.3.0": {"OperationDefinition.parameter.binding"}}},
		{"regex", []string{"Questionnaire.item", "ElementDefinition"}, map[string][]string{
			"4.0.1": {"ElementDefinition.type"}, "4.3.0": {"ElementDefinition.type"}, "5.0.0": {"ElementDefinition.type"}}},
	} {
		url := core + tt.id
		exact := make([]any, len(tt.published))
		var published []string
		for i, e := range tt.published {
			exact[i] = element(e)
			published = append(published, "element "+e)
		}
		for _, version := range []string{"4.0.0", "4.0.1", "4.3.0", "5.0.0", "3.0.2"} {
			want := slices.Clone(published)
			release := version
			if release == "4.0.0" {
				release = "4.0.1"
			}
			for _, e := range tt.added[release] {
				want = append(want, "element "+e)
			}
			if got := load(t, version, url, exact); !slices.Equal(got, want) {
				t.Errorf("%s %s: contexts %q, want %q", version, tt.id, got, want)
			}
		}
		other := func(name, at string, contexts []any) {
			want := make([]string, 0, len(contexts))
			for _, c := range contexts {
				m := c.(map[string]any)
				want = append(want, m["type"].(string)+" "+m["expression"].(string))
			}
			if got := load(t, "4.3.0", at, contexts); !slices.Equal(got, want) {
				t.Errorf("%s, %s: contexts %q, want them as published", tt.id, name, got)
			}
		}
		last := len(exact) - 1
		other("a qualified context", url, append(slices.Clone(exact[:last]), qualified(tt.published[last])))
		other("one context more", url, append(slices.Clone(exact), element("Patient")))
		other("another context", url, append(slices.Clone(exact[:last]), element("Patient")))
		other("another context type", url, append(slices.Clone(exact[:last]),
			map[string]any{"type": "fhirpath", "expression": tt.published[last]}))
		other("another url", url+"-x", exact)
		if last > 0 {
			reversed := slices.Clone(exact)
			slices.Reverse(reversed)
			other("another order", url, reversed)
		}
	}
}
