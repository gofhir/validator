package validator

import (
	"testing"

	"github.com/gofhir/validator/v2/pkg/registry"
	"github.com/gofhir/validator/v2/pkg/typerules"
)

// ADR-007, la tabla frente a los paquetes: cada tipo de la tabla de reglas existe en el paquete core de R4, R4B y R5 y tiene el elemento
// que la regla juzga.
func TestTypeRulesTableIsInTheCorePackages(t *testing.T) {
	table := typerules.Rules()
	if len(table) == 0 {
		t.Fatal("the table of rules is empty")
	}
	for _, version := range isaVersions {
		reg := crValidator(t, version).Registry()
		for _, rule := range table {
			t.Run(version+"/"+rule.Type, func(t *testing.T) {
				sd := reg.GetByType(rule.Type)
				if sd == nil {
					t.Fatalf("type %s is not in the core package of %s", rule.Type, version)
				}
				if sd.Kind != registry.KindComplexType {
					t.Errorf("type %s has kind %q, want a complex type", rule.Type, sd.Kind)
				}
				root := sd.Tree().Root()
				found := false
				for _, c := range root.Children {
					if c.Name() == rule.Property {
						found = true
					}
				}
				if !found {
					t.Errorf("type %s has no element %s in %s", rule.Type, rule.Property, version)
				}
				if rule.ID == "" || rule.Violated == nil {
					t.Errorf("rule on %s is incomplete", rule.Type)
				}
			})
		}
	}
}
