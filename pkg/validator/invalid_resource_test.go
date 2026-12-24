package validator

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
)

// Plan: docs/plans/2026-11-28-invalid-resource.md (v4). ADR: docs/adr/ADR-005-resourcetype-json-property.md.
//
// Según json.html#resources (R4, R4B y R5), un recurso es un objeto JSON cuyo resourceType nombra su tipo. Un objeto en
// una posición de tipo Resource cuyo resourceType falta, no es un string, es "" o no nombra un tipo que la versión
// conoce no es un recurso. HL7 7.0.4 informa el error de estructura y después no lo lee:
// - FHIRPath no lo ve (bdl-5 y, en R5, bdl-3a en un Bundle; inv-1 en Parameters, bundle.html y parameters.html);
// - no calza en ningún slice (Validation_VAL_Profile_NotSlice);
// - sus hijos no se validan.
// Lo que sigue al objeto conserva el índice escrito (org-1 en contained[1]). Lo que sigue a un valor mal escrito
// quitado, en cambio, se renumera (ext-1 en extension[0]; plan §9).
//
// Los esperados salen de las salidas de HL7 (testdata/invalid_resource/expected.json, generado por
// docs/plans/evidence/2026-11-27-invalid-resource/tests/summarize.py), no de este validador. Se comparan los
// errores de tres tipos: constraint:<clave>, not-slice y resource-type. Los demás (other:…) quedan fuera, porque son
// del incremento 2b (BadTargetType, CONTAINED_ORPHAN_DOM3, Resource_RES_ID_Missing), son una divergencia previa
// registrada (Reference_REF_CantResolve en la Reference y no en .reference, plan §2 A7) o no tienen que ver con
// este incremento.

const irDir = "testdata/invalid_resource"

type irIssue struct {
	Kind       string `json:"kind"`
	Expression string `json:"expression"`
}

// irCompared dice si un tipo de error se compara (plan §4).
func irCompared(kind string) bool {
	return kind == "not-slice" || kind == "resource-type" || strings.HasPrefix(kind, "constraint:")
}

// irKnown son los errores de HL7 que gofhir no da por divergencias previas, que este incremento no cambia y que van a
// la cola (plan §10). Se quitan del esperado en R4, R4B y R5, uno por entrada.
var irKnown = map[string][]string{
	// c-ref-HumanName y b-ref-HumanName ya no se excluyen (plan ele1-unknown-only §18.2): HL7 lee el objeto como el tipo de
	// dato HumanName, rechaza `name` (desconocida) y da ele-1 en Bundle.entry[0].resource y en Patient.contained[0]
	// (expected.json; HL7 7.0.8 da lo mismo que 7.0.4 para estos errores: Unrecognized property 'name', ele-1 en el objeto y
	// BadTargetType, grabaciones docs/plans/evidence/2026-12-10-ele1-unknown-only/v10/humanname-708/hl7-{4.0.1,4.3.0,5.0.0}.json).
	// El `resourceType` en la posición de un recurso nunca se quita (§17.1): es metadato del parser y no cuenta como contenido al
	// validar el tipo de dato, y los errores de las familias de irCompared, ele-1 incluido, tienen que ser los de HL7. Solo se
	// comparan esas familias: el `Unknown element 'resourceType'` de gofhir frente al `Unrecognized property 'name'` de HL7 es una
	// diferencia previa, fuera de ellas.
	// Con dos perfiles cerrados, HL7 da un NotSlice por perfil; gofhir los junta porque su texto no nombra el perfil.
	"two-profiles": {"not-slice @ Bundle.entry[0]"},
}

var irConstraintKey = regexp.MustCompile(`^Constraint failed: ([^:]+):`)

// irKind es el tipo de un error de gofhir, en los términos de expected.json.
func irKind(is issue.Issue) string {
	switch issue.DiagnosticID(is.MessageID) {
	case issue.DiagConstraintFailed:
		if m := irConstraintKey.FindStringSubmatch(is.Diagnostics); m != nil {
			return "constraint:" + m[1]
		}
	case issue.DiagSlicingNoMatch:
		return "not-slice"
	case issue.DiagStructureNoResourceType, issue.DiagStructureResourceTypeWrongJSONType, issue.DiagStructureUnknownResource:
		return "resource-type"
	}
	return "other:" + is.MessageID
}

func irProfiles(t *testing.T) [][]byte {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(irDir, "profiles", "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no profiles in %s: %v", irDir, err)
	}
	defs := make([][]byte, 0, len(files))
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		defs = append(defs, b)
	}
	return defs
}

func irKeys(issues []irIssue) []string {
	keys := make([]string, 0, len(issues))
	for _, is := range issues {
		keys = append(keys, is.Kind+" @ "+is.Expression)
	}
	sort.Strings(keys)
	return keys
}

func TestInvalidResourceMatchesHL7(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(irDir, "expected.json"))
	if err != nil {
		t.Fatal(err)
	}
	var expected map[string]map[string][]irIssue
	if err := json.Unmarshal(raw, &expected); err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(irDir, "cases", "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no cases in %s: %v", irDir, err)
	}
	// Cada caso tiene su esperado, y cada esperado su caso, en R4, R4B y R5 (plan §2 A6).
	if len(files) != len(expected) {
		t.Fatalf("%d cases but %d expected entries", len(files), len(expected))
	}
	defs := irProfiles(t)
	for _, version := range crVersions {
		v := crValidator(t, version, defs...)
		for _, f := range files {
			name := strings.TrimSuffix(filepath.Base(f), ".json")
			want, ok := expected[name][version]
			if !ok {
				t.Fatalf("%s: no expected value for %s", name, version)
			}
			t.Run(version+"/"+name, func(t *testing.T) {
				body, err := os.ReadFile(f)
				if err != nil {
					t.Fatal(err)
				}
				res, err := v.Validate(context.Background(), body)
				if err != nil {
					t.Fatal(err)
				}
				var got, wanted []irIssue
				for _, is := range res.Issues {
					if is.Severity != issue.SeverityError && is.Severity != issue.SeverityFatal {
						continue
					}
					expr := ""
					if len(is.Expression) > 0 {
						expr = is.Expression[0]
					}
					if k := irKind(is); irCompared(k) {
						got = append(got, irIssue{k, expr})
					}
				}
				var brokenAt []string
				for _, w := range want {
					if irCompared(w.Kind) {
						wanted = append(wanted, w)
					}
					if w.Kind == "resource-type" {
						brokenAt = append(brokenAt, w.Expression)
					}
				}
				w := irKeys(wanted)
				for _, k := range irKnown[name] {
					i := slices.Index(w, k)
					if i < 0 {
						t.Fatalf("known divergence %q is not in HL7's output any more: drop it from irKnown", k)
					}
					w = slices.Delete(w, i, i+1)
				}
				// Multiconjuntos: un error informado dos veces se ve (plan §2 A6).
				if g := irKeys(got); !slices.Equal(g, w) {
					t.Errorf("errors differ from HL7 7.0.4\n got: %q\nwant: %q", g, w)
				}
				// Los hijos de un objeto que no es un recurso no se validan.
				for _, is := range res.Issues {
					for _, e := range is.Expression {
						for _, b := range brokenAt {
							if strings.HasPrefix(e, b+".") {
								t.Errorf("issue inside the object that is not a resource %s: %s (%s)", b, e, is.Diagnostics)
							}
						}
					}
				}
			})
		}
	}
}

// Lo que sigue a un recurso quitado se informa en su ruta escrita, y su línea es la del objeto escrito (plan §2.1b,
// A3, B2). HL7 7.0.4 informa org-1 en Patient.contained[1] (evidence/2026-11-27-invalid-resource/plan-r2/renum).
func TestInvalidResourceLaterItemKeepsItsWrittenPath(t *testing.T) {
	lines := []string{
		`{"resourceType":"Patient","id":"p1",`,
		`"contained":[`,
		`{"resourceType":5,"id":"c1"},`,
		`{"resourceType":"Organization","id":"c2","active":true}],`,
		`"managingOrganization":{"reference":"#c2"}}`,
	}
	const orgLine = 4
	body := []byte(strings.Join(lines, "\n"))
	for _, version := range crVersions {
		v := crValidator(t, version)
		res, err := v.Validate(context.Background(), body)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, is := range res.Issues {
			if irKind(is) != "constraint:org-1" {
				continue
			}
			found = true
			if len(is.Expression) == 0 || is.Expression[0] != "Patient.contained[1]" {
				t.Errorf("%s: org-1 at %v, want Patient.contained[1]", version, is.Expression)
			}
			if is.Location == nil || is.Location.Line != orgLine {
				t.Errorf("%s: org-1 located at %+v, want line %d", version, is.Location, orgLine)
			}
		}
		if !found {
			t.Errorf("%s: org-1 not reported", version)
		}
	}
}
