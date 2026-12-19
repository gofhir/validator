package structural

import "testing"

// Plan 2026-12-18-unknown-key-resolver §6.2: una clave desconocida se informa en el padre solo si
// tiene un punto o, quitado el "_" inicial, coincide exactamente con la ruta de un elemento choice
// ("value[x]"); cualquier otra, incluidas "" y "_", se informa en padre + "." + clave.
func TestUnknownExpression(t *testing.T) {
	reg := setupTestRegistry(t)
	v := New(reg)

	cases := []struct {
		name, resource, sd, key, want string
	}{
		{"empty key", `{"resourceType":"Patient","":1}`, "Patient", "", "Patient."},
		{"lone underscore", `{"resourceType":"Patient","_":1}`, "Patient", "_", "Patient._"},
		{"dotted", `{"resourceType":"Patient","contact.name":1}`, "Patient", "contact.name", "Patient"},
		{"choice path", `{"resourceType":"Observation","value[x]":1}`, "Observation", "value[x]", "Observation"},
		{"shadow of choice path", `{"resourceType":"Observation","_value[x]":1}`, "Observation", "_value[x]", "Observation"},
		{"plain name", `{"resourceType":"Patient","bogus":1}`, "Patient", "bogus", "Patient.bogus"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sd := reg.GetByURL("http://hl7.org/fhir/StructureDefinition/" + c.sd)
			if sd == nil {
				t.Fatalf("%s StructureDefinition not found", c.sd)
			}
			res := v.Validate([]byte(c.resource), sd)
			for _, is := range res.Issues {
				if is.Diagnostics == "Unknown element '"+c.key+"'" {
					if len(is.Expression) == 0 || is.Expression[0] != c.want {
						t.Errorf("expression %v, want %q", is.Expression, c.want)
					}
					return
				}
			}
			t.Errorf("no unknown-element issue for key %q", c.key)
		})
	}
}
