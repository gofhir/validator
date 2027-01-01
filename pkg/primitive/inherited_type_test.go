package primitive

import (
	"slices"
	"strings"
	"testing"
)

const systemString = "http://hl7.org/fhirpath/System.String"

// bareID is the element path, a FHIRPath string without its structuredefinition-fhir-type, whose base is basePath.
func bareID(path, basePath string) map[string]any {
	e := elementJSON(path, systemString)
	e["base"] = map[string]any{"path": basePath, "min": 0, "max": "1"}
	return e
}

// The type of an element is the one its base declares when a profile repeats it without the extension that says it:
// Resource.id is an id ([A-Za-z0-9\-\.]{1,64}, datatypes.html#id), and the id of a backbone element a string, in the
// three versions. So the same resource gets the same errors under the profile and under the core definition.
func TestTypeThatAProfileLeavesToItsBase(t *testing.T) {
	for _, version := range []string{"4.0.1", "4.3.0", "5.0.0"} {
		t.Run(version, func(t *testing.T) {
			reg := wrongTypeRegistry(t, version).Clone()
			contact := elementJSON("Patient.contact", "BackboneElement")
			contact["max"] = "*"
			contact["base"] = map[string]any{"path": "Patient.contact", "min": 0, "max": "*"}
			bare := func(name, base string) map[string]any {
				return definitionJSON(defBase+name, "1", "Patient", "constraint", base, elementJSON("Patient", ""),
					bareID("Patient.id", "Resource.id"), contact, bareID("Patient.contact.id", "Element.id"))
			}
			loadDefinitions(t, reg, bare("bare", patientURL), bare("bare-of-bare", defBase+"bare"))
			v := New(reg)
			for _, tt := range []struct {
				resource string
				want     []string
			}{
				{`{"resourceType":"Patient","id":"a_b"}`, []string{"Patient.id"}},
				{`{"resourceType":"Patient","id":"a b"}`, []string{"Patient.id"}},
				{`{"resourceType":"Patient","id":"` + strings.Repeat("a", 65) + `"}`, []string{"Patient.id"}},
				{`{"resourceType":"Patient","id":"` + strings.Repeat("a", 64) + `"}`, []string{}},
				{`{"resourceType":"Patient","id":"A-1.b","contact":[{"id":"a_b"}]}`, []string{}},
			} {
				for _, url := range []string{patientURL, defBase + "bare", defBase + "bare-of-bare"} {
					if got := primitiveErrors(t, v, reg.GetByURL(url), tt.resource); !slices.Equal(got, tt.want) {
						t.Errorf("%s, %.60s: errors at %v, want %v", url, tt.resource, got, tt.want)
					}
				}
			}
		})
	}
}

// The type is read from the base in use, not kept from the first validation: a base loaded again with another
// type changes it.
func TestTypeFollowsABaseLoadedAgain(t *testing.T) {
	reg := setupTestRegistry(t).Clone()
	const base, profile = defBase + "typed-base", defBase + "untyped"
	typed := func(version, fhirType string) map[string]any {
		id := bareID("Patient.id", "Resource.id")
		id["type"] = []any{map[string]any{"code": systemString, "extension": []any{map[string]any{
			"url": "http://hl7.org/fhir/StructureDefinition/structuredefinition-fhir-type", "valueUrl": fhirType}}}}
		return definitionJSON(base, version, "Patient", "constraint", patientURL, elementJSON("Patient", ""), id)
	}
	loadDefinitions(t, reg, typed("1", "string"),
		definitionJSON(profile, "1", "Patient", "constraint", base, elementJSON("Patient", ""), bareID("Patient.id", "Resource.id")))
	v := New(reg)
	check := func(step string, want ...string) {
		t.Helper()
		if got := primitiveErrors(t, v, reg.GetByURL(profile), `{"resourceType":"Patient","id":"a_b"}`); !slices.Equal(got, want) {
			t.Errorf("%s: errors at %v, want %v", step, got, want)
		}
	}
	check("the base says string")
	loadDefinitions(t, reg, typed("2", "id"))
	check("the base loaded again says id", "Patient.id")
}
