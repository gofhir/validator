package validator

import (
	"context"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
)

// Plan docs/plans/2026-11-29-invalid-resource-2b.md §2.3, punto 2 y §4: el destino vacío de una entry cuyo recurso no
// es un recurso se comprueba contra un perfil derivado de Resource como cualquier destino: el conformador corre sobre
// él (con su Scope en el índice y el tipo declarado de su posición, sin un hijo resourceType), y la invariante del
// perfil se evalúa sobre el nodo vacío. HL7 7.0.4 (inv-*-broken en expected.json): con una invariante falsa,
// Reference_REF_CantMatchChoice; con una verdadera, nada.
func TestInvalidResourceTargetConformanceRuns(t *testing.T) {
	defs := ir2bProfiles(t)
	for _, tt := range []struct {
		name      string
		wantError bool
	}{
		{"inv-false-broken", true},
		{"inv-id-broken", true}, // id.exists() es falso en el nodo vacío
		{"inv-true-broken", false},
	} {
		for _, version := range crVersions {
			t.Run(version+"/"+tt.name, func(t *testing.T) {
				body, err := os.ReadFile(filepath.Join(ir2bDir, "cases", tt.name+".json"))
				if err != nil {
					t.Fatal(err)
				}
				var checks atomic.Int64
				ctx := context.WithValue(context.Background(), probeKey{}, conformProbe(func(event string) {
					if event == "check" {
						checks.Add(1)
					}
				}))
				res, err := crValidator(t, version, defs...).Validate(ctx, body)
				if err != nil {
					t.Fatal(err)
				}
				got := 0
				for _, is := range res.Issues {
					if issue.DiagnosticID(is.MessageID) == issue.DiagReferenceTargetProfile && is.Severity == issue.SeverityError {
						got++
					}
				}
				if checks.Load() == 0 {
					t.Fatal("the conformer never ran on the empty target")
				}
				if tt.wantError && got != 1 {
					t.Errorf("%d target profile errors, want 1: %v", got, res.Issues)
				}
				if !tt.wantError && got != 0 {
					t.Errorf("%d target profile errors, want none: %v", got, res.Issues)
				}
			})
		}
	}
}
