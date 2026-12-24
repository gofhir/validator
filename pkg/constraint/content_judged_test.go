package constraint_test

import (
	"context"
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/internal/testfhir"
	"github.com/gofhir/validator/v2/pkg/constraint"
	"github.com/gofhir/validator/v2/pkg/issue"
)

// Plan docs/plans/2026-12-10-ele1-unknown-only.md (v10), §16.8 y §19: ValidateOptions.ContentJudged se marca Deprecated y
// conserva su semántica. Es un contrato de compatibilidad: el esperado es lo que main mide (la API vieja, con un llamador
// externo), no HL7. Un objeto que el llamador declara juzgado no se juzga otra vez con la invariante de contenido del
// elemento (ele-1); uno que no declara, sí. Quitar el filtro de tree.go (evaluate) hace fallar el caso marcado; dejar de
// consultarlo, el no marcado.
func TestValidateOptionsContentJudgedFiltersEle1(t *testing.T) {
	for _, version := range []string{"4.0.1", "4.3.0", "5.0.0"} {
		t.Run(version, func(t *testing.T) {
			reg := testfhir.Registry(t, version)
			cv := constraint.New(reg, testfhir.Terminology(t, version))
			sd := reg.GetByType("Patient")
			src := `{"resourceType":"Patient","name":[{}],"contact":[{"name":{}}]}`
			for _, tt := range []struct {
				name string
				// judged dice qué objetos (por su clave desde la raíz) el llamador declara juzgados
				judged func(root, m map[string]any) bool
				want   []string // los ele-1 que quedan, ordenados
			}{
				{"none judged", nil, []string{"Patient.contact[0].name", "Patient.name[0]"}},
				{"callback says no", func(_, _ map[string]any) bool { return false }, []string{"Patient.contact[0].name", "Patient.name[0]"}},
				{"name[0] judged", func(root, m map[string]any) bool {
					return same(m, root["name"].([]any)[0].(map[string]any))
				}, []string{"Patient.contact[0].name"}},
				{"contact[0].name judged", func(root, m map[string]any) bool {
					c := root["contact"].([]any)[0].(map[string]any)
					return same(m, c["name"].(map[string]any))
				}, []string{"Patient.name[0]"}},
				{"all judged", func(_, _ map[string]any) bool { return true }, nil},
			} {
				t.Run(tt.name, func(t *testing.T) {
					var root map[string]any
					if err := json.Unmarshal([]byte(src), &root); err != nil {
						t.Fatal(err)
					}
					opts := &constraint.ValidateOptions{Data: root}
					if tt.judged != nil {
						opts.ContentJudged = func(m map[string]any) bool { return tt.judged(root, m) }
					}
					res := issue.GetPooledResult()
					defer issue.ReleaseResult(res)
					cv.Validate(context.Background(), json.RawMessage(src), sd, opts, res)
					var got []string
					for _, is := range res.Issues {
						if strings.Contains(is.Diagnostics, "ele-1:") {
							got = append(got, strings.Join(is.Expression, ","))
						}
					}
					// R4B da un ele-1 por texto de la invariante (dos): se cuentan las ubicaciones, no los textos
					slices.Sort(got)
					got = slices.Compact(got)
					if strings.Join(got, "|") != strings.Join(tt.want, "|") {
						t.Errorf("ele-1 at %q, want %q (main's behavior, measured 2026-12-24)", got, tt.want)
					}
				})
			}
		})
	}
}

// same dice si a y b son el mismo objeto (la identidad que usa Normalized.ContentJudged).
func same(a, b map[string]any) bool {
	return a != nil && b != nil && reflect.ValueOf(a).Pointer() == reflect.ValueOf(b).Pointer()
}
