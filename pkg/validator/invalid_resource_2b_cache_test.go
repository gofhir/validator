package validator

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/gofhir/validator/v2/pkg/constraint"
	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/reference"
	"github.com/gofhir/validator/v2/pkg/registry"
	"github.com/gofhir/validator/v2/pkg/slicematch"
)

// Plan docs/plans/2026-11-29-invalid-resource-2b.md §2 y §12: los índices de entries de un Bundle se comparten en un
// almacén por validación (reference.WithIndexes). Su resultado no puede depender de qué comprobación los pide primero
// (una sin Classifier, como constraint.ResolveFrom por la API pública), ni de que el índice de Scopes de la llamada
// no haya visto los destinos vacíos porque el índice ya estaba armado.

// ir2bRejecter es un Conformer que rechaza todo destino y cuenta cuántas veces lo consultan.
type ir2bRejecter struct{ calls int }

func (c *ir2bRejecter) Conforms(context.Context, any, *registry.StructureDefinition, slicematch.Scope) bool {
	c.calls++
	return false
}

// ir2bCase lee y decodifica un caso de testdata.
func ir2bCase(t *testing.T, name string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(ir2bDir, "cases", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var data map[string]any
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	return data
}

// ir2bCount cuenta los issues de result con ese mensaje y lo libera.
func ir2bCount(result *issue.Result, id issue.DiagnosticID) int {
	count := 0
	for _, is := range result.Issues {
		if is.MessageID == string(id) {
			count++
		}
	}
	issue.ReleaseResult(result)
	return count
}

// Con el índice armado antes por una comprobación sin Classifier (constraint.ResolveFrom), la validación de
// referencias sigue viendo la entry rota y reporta su destino inválido una vez.
func TestInvalidResourceIndexCacheOrder(t *testing.T) {
	for _, version := range crVersions {
		for _, prewarm := range []bool{false, true} {
			name := version + "/first-reference"
			if prewarm {
				name = version + "/first-constraint"
			}
			t.Run(name, func(t *testing.T) {
				v := crValidator(t, version)
				data := ir2bCase(t, "f-urn-num")
				ctx := reference.WithIndexes(context.Background())
				if prewarm {
					entries, _ := data["entry"].([]any)
					first, _ := entries[0].(map[string]any)
					urn, _ := first["fullUrl"].(string)
					constraint.ResolveFrom(ctx, []map[string]any{data}, urn, "")
				}
				result := issue.GetPooledResult()
				reference.New(v.registry).ValidateDataWithBundleContext(ctx, data, v.registry.GetByType("Bundle"), nil, result)
				if got := ir2bCount(result, issue.DiagReferenceInvalidTarget); got != 1 {
					t.Errorf("target errors = %d, want 1", got)
				}
			})
		}
	}
}

// Dos llamadas directas que comparten el almacén de índices: cada una crea su índice de Scopes, y el destino vacío de
// la entry rota debe tenerlo en las dos para que el conformador corra.
func TestInvalidResourceAdopterAcrossCalls(t *testing.T) {
	for _, version := range crVersions {
		t.Run(version, func(t *testing.T) {
			v := crValidator(t, version, ir2bProfiles(t)...)
			data := ir2bCase(t, "inv-false-broken")
			ctx := reference.WithIndexes(context.Background())
			conformer := &ir2bRejecter{}
			rv := reference.New(v.registry, reference.WithTargets(conformer))
			for i := 1; i <= 2; i++ {
				before := conformer.calls
				result := issue.GetPooledResult()
				rv.ValidateDataWithBundleContext(ctx, data, v.registry.GetByType("Bundle"), nil, result)
				issue.ReleaseResult(result)
				if conformer.calls == before {
					t.Errorf("call %d: the conformer did not run on the broken entry's target", i)
				}
			}
		})
	}
}

// Lo mismo con el conformador real: la invariante falsa del perfil se reporta en cada llamada.
func TestInvalidResourceAdopterAcrossCallsRealConformance(t *testing.T) {
	for _, version := range crVersions {
		t.Run(version, func(t *testing.T) {
			v := crValidator(t, version, ir2bProfiles(t)...)
			data := ir2bCase(t, "inv-false-broken")
			ctx := reference.WithIndexes(context.Background())
			for i := 1; i <= 2; i++ {
				result := issue.GetPooledResult()
				v.refValidator.ValidateDataWithBundleContext(ctx, data, v.registry.GetByType("Bundle"), nil, result)
				if got := ir2bCount(result, issue.DiagReferenceTargetProfile); got != 1 {
					t.Errorf("call %d: target-profile errors = %d, want 1", i, got)
				}
			}
		})
	}
}
