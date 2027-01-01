package primitive

import (
	"fmt"
	"sync"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/loader"
	"github.com/gofhir/validator/v2/pkg/registry"
	"github.com/gofhir/validator/v2/pkg/specs"
)

// Plan docs/plans/2026-12-07-primitive-wrong-json-type.md (v4), §8.1 y §8.3: ValidateSinglePrimitive valida un valor
// que no pasó por Normalize (lo usa el validador de Extension y las APIs que validan un subárbol): no coacciona,
// informa el tipo JSON equivocado (json.html, R4 §2.6.2 y R5 §2.1.6.4) y retorna sin mirar el formato del texto,
// como hoy. Estas pruebas pasan antes y después del incremento.

var (
	wrongTypeMu  sync.Mutex
	wrongTypeReg = map[string]*registry.Registry{}
)

func wrongTypeRegistry(t *testing.T, version string) *registry.Registry {
	t.Helper()
	wrongTypeMu.Lock()
	defer wrongTypeMu.Unlock()
	if reg := wrongTypeReg[version]; reg != nil {
		return reg
	}
	packages, err := loader.NewLoader("").LoadFromEmbeddedData(specs.GetPackages(version))
	if err != nil {
		t.Fatalf("cannot load the embedded FHIR packages of %s: %v", version, err)
	}
	reg := registry.New()
	if err := reg.LoadFromPackages(packages); err != nil {
		t.Fatal(fmt.Errorf("failed to load registry for %s: %w", version, err))
	}
	wrongTypeReg[version] = reg
	return reg
}

func TestValidateSinglePrimitiveKeepsTheWrongJSONTypeError(t *testing.T) {
	const path = "Patient.extension[0].value[x]"
	for _, version := range []string{"4.0.1", "4.3.0", "5.0.0"} {
		v := New(wrongTypeRegistry(t, version))
		for _, tt := range []struct {
			name     string
			value    any
			typeName string
			onlyR5   bool
			valid    bool
		}{
			{"number in a string", float64(42), "string", false, false},
			{"number in a code", float64(7), "code", false, false},
			{"boolean in a string", true, "string", false, false},
			{"string in a boolean", "true", "boolean", false, false},
			{"string in an integer", "2", "integer", false, false},
			{"string in a decimal", "1.50", "decimal", false, false},
			{"string in a positiveInt", "2", "positiveInt", false, false},
			{"string in an unsignedInt", "2", "unsignedInt", false, false},
			{"number in an integer64", float64(100), "integer64", true, false},
			{"string in an integer64", "100", "integer64", true, true},
			{"string in a string", "x", "string", false, true},
			{"boolean in a boolean", true, "boolean", false, true},
			{"number in a decimal", 1.5, "decimal", false, true},
		} {
			if tt.onlyR5 && version != "5.0.0" {
				continue
			}
			t.Run(version+"/"+tt.name, func(t *testing.T) {
				res := issue.NewResult()
				ok := v.ValidateSinglePrimitive(tt.value, tt.typeName, path, res)
				if ok != tt.valid {
					t.Errorf("ValidateSinglePrimitive = %v, want %v: %+v", ok, tt.valid, res.Issues)
				}
				if tt.valid {
					if len(res.Issues) != 0 {
						t.Errorf("unexpected issues: %+v", res.Issues)
					}
					return
				}
				// Exactamente un error de tipo JSON y nada más (retorna sin validar el texto), en la ruta dada.
				if len(res.Issues) != 1 || res.Issues[0].MessageID != string(issue.DiagTypeWrongJSONType) ||
					len(res.Issues[0].Expression) != 1 || res.Issues[0].Expression[0] != path {
					t.Errorf("want one %s at %s, got %+v", issue.DiagTypeWrongJSONType, path, res.Issues)
				}
			})
		}
	}
}
