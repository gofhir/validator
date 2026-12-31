package primitive

import (
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
)

// Plan docs/plans/2026-12-31-attachment-base64.md, D1: padding is part of the format of the primitive whose value element
// declares structuredefinition-fhir-type base64Binary, whatever its name, and of no other.
func TestPaddingRuleFollowsTheDeclaredType(t *testing.T) {
	primitiveType := func(name, declared string) map[string]any {
		value := elementJSON(name+".value", "http://hl7.org/fhirpath/System.String")
		value["type"].([]any)[0].(map[string]any)["extension"] = []any{ //nolint:forcetypeassert // built above
			map[string]any{"url": "http://hl7.org/fhir/StructureDefinition/structuredefinition-fhir-type", "valueUrl": declared},
		}
		d := definitionJSON(defBase+name, "1", name, "specialization", "http://hl7.org/fhir/StructureDefinition/Element", elementJSON(name, ""), value)
		d["kind"] = "primitive-type"
		return d
	}
	reg := setupTestRegistry(t).Clone()
	loadDefinitions(t, reg, primitiveType("signedBytes", "base64Binary"), primitiveType("base64Label", "string"))
	v := New(reg)
	for _, c := range []struct {
		typ, text string
		valid     bool
	}{
		{"base64Binary", "aGVsbG8=", true},
		{"base64Binary", "aGVsbG8=d29ybGQ=", false},
		{"signedBytes", "aGVsbG8=", true},
		{"signedBytes", "aGVsbG8=d29ybGQ=", false},
		{"base64Label", "aGVsbG8=d29ybGQ=", true},
		{"string", "aGVsbG8=d29ybGQ=", true},
	} {
		res := issue.NewResult()
		if got := v.ValidateSinglePrimitive(c.text, c.typ, "X", res); got != c.valid {
			t.Errorf("%s %q: valid = %v, want %v", c.typ, c.text, got, c.valid)
		}
		if n := len(res.Issues); (n == 0) != c.valid || n > 1 {
			t.Errorf("%s %q: %d issues", c.typ, c.text, n)
		}
	}
}
