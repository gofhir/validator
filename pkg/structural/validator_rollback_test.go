package structural_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/structural"
	"github.com/gofhir/validator/v2/pkg/validator"
)

// Plan docs/plans/2026-12-10-ele1-unknown-only.md (v10, §15.6, §16.4, §17.5): la vuelta atrás sobre la salida COMPLETA del validador.
//
// Con el codificador del gemelo que falla, las ediciones no se aplican: el modelo es el de la fuente y la salida tiene que ser la de
// main sobre los datos como se escribieron, incluido el filtro de ContentJudged de ele-1 (sin ediciones aplicadas, el objeto vacío
// de la fuente sigue sin dar ele-1, como en main). El esperado es la salida de main con el mismo codificador que falla
// (rollback-main-baseline.json, medida en main 130aabf6; es la base del contrato de compatibilidad, no un oráculo de HL7). Los
// casos con LostResource (ADR-005) no están: ahí main publica el reemplazo sin haber editado, y el plan lo cambia (se prueba en
// TestNormalizeLostResourceIsPublishedOnlyWhenTheEditsApply).
//
// Un éxito sin ediciones NO restaura el filtro (§17.5): HL7 da ele-1 sobre el objeto vacío (probes-r2/summary-hl7.txt, js_e1,
// líneas 163-169); lo prueba TestNoEditsDoNotRestoreTheContentJudgedFilter.
//
//	ELE1_ROLLBACK_BASELINE=write go test ./pkg/structural/ -run TestValidatorRollbackBaseline -count=1   (solo contra main)

var rollbackVersions = []string{"4.0.1", "4.3.0", "5.0.0"}

var rollbackSources = map[string]string{
	"unknown-alone":           `{"resourceType":"Patient","name":[{"x":1}]}`,
	"unknown-and-empty":       `{"resourceType":"Patient","x":1,"name":[{}]}`,
	"unknown-and-discard":     `{"resourceType":"Observation","status":"final","code":{"text":"x"},"zz":1,"valueString":"a","valuePeriod":{}}`,
	"unknown-in-contained":    `{"resourceType":"Patient","contained":[{"resourceType":"Organization","id":"o","x":1}],"managingOrganization":{"reference":"#o"}}`,
	"unknown-under-shadow":    `{"resourceType":"Patient","name":[{"given":["A","B"],"_given":[null,{"x":1}]}]}`,
	"coercion-discard":        `{"resourceType":"Patient","active":"true","deceasedBoolean":false,"deceasedDateTime":"2020","x":1}`,
	"unknown-and-misshapen":   `{"resourceType":"Patient","name":[{"x":1,"given":{"a":1}}],"telecom":[5,{"value":"1"}]}`,
	"unknown-and-empty-array": `{"resourceType":"Patient","name":[{"given":[],"x":1}]}`,
}

var constraintKey = regexp.MustCompile(`^Constraint failed: ([\w-]+):`)

// tuples son las tuplas del resultado: severidad, ID (con la clave de la invariante) y expresión.
func tuples(res *issue.Result) []string {
	out := make([]string, 0, len(res.Issues))
	for _, is := range res.Issues {
		id := is.MessageID
		if m := constraintKey.FindStringSubmatch(is.Diagnostics); m != nil && id == string(issue.DiagConstraintFailed) {
			id += ":" + m[1]
		}
		expr := ""
		if len(is.Expression) > 0 {
			expr = is.Expression[0]
		}
		out = append(out, string(is.Severity)+" "+id+" @ "+expr)
	}
	slices.Sort(out)
	return out
}

var (
	validatorsOnce sync.Once
	validators     = map[string]*validator.Validator{}
	errValidators  error
)

// versionValidator es el validador de la versión. Se crean los tres a la vez, una vez por binario de test: crear uno cuesta
// la carga del núcleo de su versión (cerca de 16 s con el detector de carreras; las corridas de los casos casi no cuestan),
// y las tres cargas son independientes. Así el binario espera lo que tarda la más lenta, no la suma.
func versionValidator(t *testing.T, version string) *validator.Validator {
	t.Helper()
	validatorsOnce.Do(func() {
		var mu sync.Mutex
		var wg sync.WaitGroup
		for _, v := range rollbackVersions {
			wg.Add(1)
			go func() {
				defer wg.Done()
				val, err := validator.New(validator.WithVersion(v))
				mu.Lock()
				defer mu.Unlock()
				if err != nil {
					errValidators = errors.Join(errValidators, fmt.Errorf("version %s: %w", v, err))
					return
				}
				validators[v] = val
			}()
		}
		wg.Wait()
	})
	if errValidators != nil {
		t.Fatal(errValidators)
	}
	v, ok := validators[version]
	if !ok {
		t.Fatalf("no validator for version %s", version)
	}
	return v
}

func run(t *testing.T, version, src string) *issue.Result {
	t.Helper()
	v := versionValidator(t, version)
	res, err := v.Validate(context.Background(), []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func failAlways(t *testing.T) {
	t.Helper()
	t.Cleanup(structural.SetEncodeTwinForTest(func(map[string]any) ([]byte, error) { return nil, errors.New("injected twin encoder failure") }))
}

func failOnce(t *testing.T) {
	t.Helper()
	var calls atomic.Int32
	restore := structural.SetEncodeTwinForTest(func(root map[string]any) ([]byte, error) {
		if calls.Add(1) == 1 {
			return nil, errors.New("injected twin encoder failure (once)")
		}
		b, err := json.Marshal(root)
		return b, err
	})
	t.Cleanup(restore)
}

const rollbackBaselinePath = "../validator/testdata/ele1_unknown_only/rollback-main-baseline.json"

func TestValidatorRollbackBaseline(t *testing.T) {
	if os.Getenv("ELE1_ROLLBACK_BASELINE") != "write" {
		t.Skip("generador de la línea base: ELE1_ROLLBACK_BASELINE=write (solo contra main)")
	}
	failAlways(t)
	out := map[string][]string{}
	for _, version := range rollbackVersions {
		for name, src := range rollbackSources {
			out[version+"|"+name] = tuples(run(t, version, src))
		}
	}
	b, err := json.MarshalIndent(out, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.FromSlash(rollbackBaselinePath), append(b, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

func rollbackBaseline(t *testing.T) map[string][]string {
	t.Helper()
	raw, err := os.ReadFile(filepath.FromSlash(rollbackBaselinePath))
	if err != nil {
		t.Fatal(err)
	}
	var m map[string][]string
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// La salida completa del validador con la edición que no se aplica es la de main con el mismo codificador que falla: siempre y una
// sola vez (el segundo recorrido de Normalize solo produce diagnósticos, §17.5).
func TestValidatorOutputIsMainsWhenTheTwinCannotBeEncoded(t *testing.T) {
	base := rollbackBaseline(t)
	for _, mode := range []string{"always", "once"} {
		for _, version := range rollbackVersions {
			for name, src := range rollbackSources {
				t.Run(mode+"/"+version+"/"+name, func(t *testing.T) {
					if mode == "always" {
						failAlways(t)
					} else {
						failOnce(t)
					}
					want, ok := base[version+"|"+name]
					if !ok {
						t.Fatalf("no baseline for %s %s", version, name)
					}
					got := tuples(run(t, version, src))
					if !slices.Equal(got, want) {
						onlyGot, onlyWant := diff(got, want), diff(want, got)
						t.Errorf("the output is not main's\n only now: %q\n only main: %q", onlyGot, onlyWant)
					}
				})
			}
		}
	}
}

func diff(a, b []string) []string {
	rest := slices.Clone(b)
	var out []string
	for _, x := range a {
		if i := slices.Index(rest, x); i >= 0 {
			rest = slices.Delete(rest, i, i+1)
		} else {
			out = append(out, x)
		}
	}
	return out
}

// Un éxito sin ediciones no restaura el filtro de ContentJudged (§17.5): js_e1 (objetos vacíos de la fuente, sin ninguna propiedad
// desconocida) no tiene ediciones; con el codificador que falla ni se llama. HL7 da ele-1 en el Address vacío y en
// Patient.contact[0].name (probes-r2/summary-hl7.txt:163-169), y el validador también: la salida no es la de main.
func TestNoEditsDoNotRestoreTheContentJudgedFilter(t *testing.T) {
	const src = `{"resourceType":"Patient","text":{"status":"generated","div":"<div xmlns=\"http://www.w3.org/1999/xhtml\">x</div>"},"contact":[{"name":{}}],"extension":[{"url":"http://hl7.org/fhir/StructureDefinition/patient-birthPlace","valueAddress":{}}]}`
	for _, mode := range []string{"encoder ok", "always"} {
		for _, version := range rollbackVersions {
			t.Run(mode+"/"+version, func(t *testing.T) {
				if mode == "always" {
					failAlways(t)
				}
				got := tuples(run(t, version, src))
				for _, want := range []string{"error CONSTRAINT_FAILED:ele-1 @ Patient.contact[0].name", "error CONSTRAINT_FAILED:ele-1 @ Patient.extension[0].valueAddress"} {
					if !slices.Contains(got, want) {
						t.Errorf("missing %s: %q", want, got)
					}
				}
			})
		}
	}
}

// Las desconocidas junto a un objeto vacío de la fuente, con la edición que no se aplica (§16.4): el objeto vacío no da ele-1, como
// en main (el filtro de ContentJudged vuelve a conectarse solo porque las ediciones fallaron), y con la codificación en orden sí.
func TestContentJudgedFilterIsRestoredOnlyOnRollback(t *testing.T) {
	const src = `{"resourceType":"Patient","x":1,"name":[{}]}`
	hasEle1 := func(res *issue.Result) bool {
		return slices.Contains(tuples(res), "error CONSTRAINT_FAILED:ele-1 @ Patient.name[0]")
	}
	for _, version := range rollbackVersions {
		t.Run(version+"/encoded", func(t *testing.T) {
			if !hasEle1(run(t, version, src)) {
				t.Error("an empty object of the source has no ele-1 when the edits applied (HL7 gives it: probes-r2 js_e1)")
			}
		})
		t.Run(version+"/rolled back", func(t *testing.T) {
			failAlways(t)
			if hasEle1(run(t, version, src)) {
				t.Error("ele-1 on the empty object though the edits failed: the filter of main is not restored")
			}
		})
		t.Run(version+"/rolled back once", func(t *testing.T) {
			failOnce(t)
			if hasEle1(run(t, version, src)) {
				t.Error("ele-1 on the empty object though the edits failed once: the filter of main is not restored")
			}
		})
	}
}
