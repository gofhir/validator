package structural

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/registry"
)

// D7 (plan 2026-12-30-resource-type-lookup): un tipo abstract se informa una sola vez, se apliquen las ediciones de
// Normalize o no (entonces lo informa la fase estructural sobre los datos como se escribieron).
func TestAbstractResourceReportedOnce(t *testing.T) {
	const src = `{"resourceType":"Patient","contained":[{"resourceType":"Resource"}]}`
	for name, applied := range map[string]bool{"applied": true, "rolled back": false} {
		t.Run(name, func(t *testing.T) {
			reg := setupTestRegistry(t)
			v := New(reg)
			sd := reg.GetByType("Patient")
			var data map[string]any
			if err := json.Unmarshal([]byte(src), &data); err != nil {
				t.Fatal(err)
			}
			if !applied {
				csFailTwin(t)
			}
			n := v.Normalize(data, []byte(src), sd)
			if replaced := !strings.Contains(string(n.Raw), `"Resource"`); replaced != applied {
				t.Fatalf("edits applied = %v, want %v", replaced, applied)
			}
			structure := v.ValidateDataSkipping(data, sd, n.Placeholder)
			var got []string
			for _, is := range append(n.Issues.Issues, structure.Issues...) {
				if is.Severity == issue.SeverityError {
					got = append(got, is.MessageID)
				}
			}
			if len(got) != 1 || got[0] != "STRUCTURE_ABSTRACT_RESOURCE" {
				t.Errorf("got %q, want one STRUCTURE_ABSTRACT_RESOURCE", got)
			}
		})
	}
}

// Un tipo que un recurso puede tener no se informa.
func TestReportResourceRejectionOfAnAcceptedType(t *testing.T) {
	result := issue.NewResult()
	ReportResourceRejection(result, registry.ResourceOK, "Patient")
	if len(result.Issues) != 0 {
		t.Errorf("got %v, want no issues", result.Issues)
	}
}
