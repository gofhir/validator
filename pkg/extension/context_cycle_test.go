package extension

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/gofhir/validator/v2/pkg/loader"
	"github.com/gofhir/validator/v2/pkg/registry"
)

// Bases en ciclo (la especificación no las admite, pero un paquete o un resolvedor las puede entregar): la búsqueda de
// los ancestros termina, y cada tipo sale una vez.
func TestAncestorsOfABaseCycle(t *testing.T) {
	const root = "http://example.org/StructureDefinition/"
	resources := map[string]json.RawMessage{}
	for name, base := range map[string]string{"P": "A", "A": "B", "B": "A"} {
		resources[root+name] = json.RawMessage(`{"resourceType":"StructureDefinition","url":"` + root + name + `","version":"1","name":"` + name + `",` +
			`"status":"active","fhirVersion":"4.0.1","kind":"complex-type","abstract":false,"type":"` + name + `","baseDefinition":"` + root + base + `",` +
			`"derivation":"specialization","snapshot":{"element":[{"id":"` + name + `","path":"` + name + `"}]}}`)
	}
	r := registry.New()
	if err := r.LoadFromPackages([]*loader.Package{{Name: "cycle", Version: "1.0.0", Resources: resources}}); err != nil {
		t.Fatal(err)
	}
	got, _ := (&Validator{registry: r}).definitionAndAncestors(r.GetByType("P"))
	if want := []string{"P", "A", "B"}; !slices.Equal(got, want) {
		t.Errorf("ancestors = %v, want %v", got, want)
	}
}
