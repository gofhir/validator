package constraint_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/internal/testfhir"
	"github.com/gofhir/validator/v2/pkg/constraint"
	"github.com/gofhir/validator/v2/pkg/issue"
)

// Plan docs/plans/2026-12-10-ele1-unknown-only.md (v10), §11.2 y §15.8: un objeto sin resourceType en la posición de un
// recurso (contained, Bundle.entry.resource) no se camina como elemento, así que no recibe ele-1. HL7 7.0.8 informa ahí
// el objeto vacío y la falta de resourceType, sin ele-1, en R4, R4B y R5 (probes-r2/js_e3_empty_resource_and_siblings y
// js_e4_empty_entry_resource en testdata/ele1_unknown_only/hl7.json). Se llama a la fase de invariantes directamente, sin
// Normalize: con Normalize, ADR-005 reemplaza el recurso roto antes de que llegue aquí. Con un hijo vacío dentro del objeto
// sin resourceType (`{"meta":{}}`), HL7 7.0.8 tampoco lo lee: no da ele-1 en `meta` (v10/resource-position/hl7-*.json, R4, R4B y
// R5), así que el objeto no se camina como elemento.
func TestEmptyResourcePositionHasNoEle1(t *testing.T) {
	for _, version := range []string{"4.0.1", "4.3.0", "5.0.0"} {
		t.Run(version, func(t *testing.T) {
			reg := testfhir.Registry(t, version)
			cv := constraint.New(reg, testfhir.Terminology(t, version))
			for _, tt := range []struct {
				name, src, at string
			}{
				{"contained", `{"resourceType":"Patient","contained":[{}],"name":[{"given":["a"]}]}`, "Patient.contained[0]"},
				{"bundle entry resource", `{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"urn:uuid:5b0c3c4e-1b7a-4b8e-9b3c-000000000001","resource":{}}]}`, "Bundle.entry[0].resource"},
				{"contained with an empty child", `{"resourceType":"Patient","contained":[{"meta":{}}]}`, "Patient.contained[0]"},
				{"bundle entry resource with an empty child", `{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"urn:uuid:5b0c3c4e-1b7a-4b8e-9b3c-000000000002","resource":{"meta":{}}}]}`, "Bundle.entry[0].resource"},
			} {
				t.Run(tt.name, func(t *testing.T) {
					var root map[string]any
					if err := json.Unmarshal([]byte(tt.src), &root); err != nil {
						t.Fatal(err)
					}
					sd := reg.GetByType(root["resourceType"].(string))
					res := issue.GetPooledResult()
					defer issue.ReleaseResult(res)
					cv.Validate(context.Background(), json.RawMessage(tt.src), sd, &constraint.ValidateOptions{Data: root}, res)
					for _, is := range res.Issues {
						if strings.Contains(is.Diagnostics, "ele-1:") && strings.HasPrefix(strings.Join(is.Expression, ","), tt.at) {
							t.Errorf("ele-1 at %v: HL7 does not evaluate an element invariant on a resource position", is.Expression)
						}
					}
				})
			}
		})
	}
}
