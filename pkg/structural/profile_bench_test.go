package structural

import (
	"encoding/json"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/loader"
	"github.com/gofhir/validator/v2/pkg/registry"
)

// BenchmarkValidateDataProfile mide la fase estructural contra un perfil, en caliente.
func BenchmarkValidateDataProfile(b *testing.B) {
	packages, err := loader.NewLoader("").LoadVersion("4.0.1")
	if err != nil {
		b.Skipf("Cannot load FHIR packages: %v", err)
	}
	var profile map[string]any
	for _, p := range packages {
		for _, raw := range p.Resources {
			var peek struct{ URL string }
			if json.Unmarshal(raw, &peek) == nil && peek.URL == "http://hl7.org/fhir/StructureDefinition/Patient" {
				if err := json.Unmarshal(raw, &profile); err != nil {
					b.Fatal(err)
				}
			}
		}
	}
	const url = "http://example.org/StructureDefinition/bench"
	profile["url"], profile["derivation"] = url, "constraint"
	profile["baseDefinition"] = "http://hl7.org/fhir/StructureDefinition/Patient"
	raw, err := json.Marshal(profile)
	if err != nil {
		b.Fatal(err)
	}
	reg := registry.New()
	packages = append(packages, &loader.Package{Name: "bench", Version: "1", Resources: map[string]json.RawMessage{url: raw}})
	if err := reg.LoadFromPackages(packages); err != nil {
		b.Fatal(err)
	}
	var data map[string]any
	if err := json.Unmarshal([]byte(`{"resourceType":"Patient","id":"1","meta":{"versionId":"1"},"active":true,
		"identifier":[{"system":"urn:x","value":"1","type":{"coding":[{"system":"urn:y","code":"z"}]}}],
		"name":[{"family":"a","given":["b","c"],"period":{"start":"2020"}}],"gender":"male","birthDate":"2020-01-01",
		"_birthDate":{"id":"x"},"deceasedBoolean":false,"multipleBirthInteger":2,
		"contact":[{"name":{"family":"d"},"telecom":[{"system":"phone","value":"1"}],"gender":"female"}],
		"communication":[{"language":{"text":"es"},"preferred":true}],
		"link":[{"other":{"reference":"Patient/2"},"type":"refer"}]}`), &data); err != nil {
		b.Fatal(err)
	}
	v, sd := New(reg), reg.GetByURL(url)
	if res := v.ValidateData(data, sd); len(res.Issues) != 0 {
		b.Fatal(res.Issues)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		issue.ReleaseResult(v.ValidateData(data, sd))
	}
}
