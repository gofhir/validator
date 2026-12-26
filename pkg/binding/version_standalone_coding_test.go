package binding

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/loader"
	"github.com/gofhir/validator/v2/pkg/registry"
	"github.com/gofhir/validator/v2/pkg/terminology"
)

// Un Coding suelto (no el de un CodeableConcept) con un binding required llega a la pertenencia local con su
// versión propia (gofhir/validator#248, plan docs/plans/2026-12-26-version-membership.md §8.1): el value set fija
// la edición 1, cargada, de un sistema cuyas dos ediciones traen el código a. Un Coding de versión 2 no es miembro
// (NV); uno de versión 1 sí. Es el camino de validateCodingBinding, distinto del de codingInValueSet.
func TestValidateCodingBindingStandaloneCodingVersion(t *testing.T) {
	const (
		vsURL  = "http://example.org/ValueSet/vs-standalone"
		system = "http://example.org/cs-standalone"
	)
	reg := terminology.NewRegistry()
	pkgs := make([]*loader.Package, 0, 3)
	for _, ed := range []string{"1", "2"} {
		cs := `{"resourceType":"CodeSystem","url":"` + system + `","version":"` + ed + `","status":"active","content":"complete","concept":[{"code":"a"}]}`
		pkgs = append(pkgs, &loader.Package{Name: "standalone-cs", Version: ed, Resources: map[string]json.RawMessage{"CodeSystem/cs" + ed: json.RawMessage(cs)}})
	}
	vs := `{"resourceType":"ValueSet","url":"` + vsURL + `","status":"active","compose":{"include":[{"system":"` + system + `","version":"1","concept":[{"code":"a"}]}]}}`
	pkgs = append(pkgs, &loader.Package{Name: "standalone-vs", Version: "1", Resources: map[string]json.RawMessage{vsURL: json.RawMessage(vs)}})
	if err := reg.LoadFromPackages(pkgs); err != nil {
		t.Fatal(err)
	}
	v := New(nil, reg)
	binding := &registry.Binding{Strength: "required", ValueSet: vsURL}

	for _, tt := range []struct {
		name, version string
		wantNV        bool
	}{
		{"own version 2: the include of 1 does not select it", "2", true},
		{"own version 1: the include of 1 selects it", "1", false},
		{"no own version: unchanged from main", "", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			coding := map[string]any{"system": system, "code": "a"}
			if tt.version != "" {
				coding["version"] = tt.version
			}
			result := issue.NewResult()
			v.validateCodingBinding(context.Background(), coding, "Coding", binding, "Observation.value", result)
			nv := false
			for _, is := range result.Issues {
				if is.MessageID == string(issue.DiagBindingRequired) {
					nv = true
				}
			}
			if nv != tt.wantNV {
				t.Errorf("binding violation = %v, want %v (issues: %v)", nv, tt.wantNV, result.Issues)
			}
		})
	}
}
