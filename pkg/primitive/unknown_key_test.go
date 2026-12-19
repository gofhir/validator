package primitive

import "testing"

// Una clave JSON nombra un solo elemento (json.html; ElementDefinition.path separa nombres con «.») y el [x] de un choice
// nunca aparece literal en una instancia (formats.html#choice). HL7 7.0.8 informa estas claves como propiedades
// desconocidas y no valida su valor (docs/plans/evidence/2026-12-18-unknown-key-resolver/probes/summary-hl7.txt), así que
// la fase de primitivos no debe resolverlas a un elemento.
func TestResolveElementDefinitionRejectsKeysThatAreNotNames(t *testing.T) {
	reg := setupTestRegistry(t)
	v := New(reg)

	cases := []struct {
		sd, parent, key string
		resolves        bool
	}{
		{"Patient", "Patient", "contact.gender", false},
		{"Patient", "Patient", "contact.name", false},
		{"Patient", "Patient", "deceased[x]", false},
		{"Observation", "Observation", "value[x]", false},
		// Casos válidos: un nombre y una variante concreta del choice.
		{"Patient", "Patient", "gender", true},
		{"Observation", "Observation", "valueString", true},
	}
	for _, c := range cases {
		t.Run(c.key, func(t *testing.T) {
			sd := reg.GetByType(c.sd)
			if sd == nil {
				t.Fatalf("%s StructureDefinition not found", c.sd)
			}
			idx := v.getOrBuildIndex(sd)
			got := v.resolveElementDefinition(c.parent+"."+c.key, c.key, idx) != nil
			if got != c.resolves {
				t.Errorf("resolveElementDefinition(%q) resolved = %v, want %v", c.key, got, c.resolves)
			}
		})
	}
}
