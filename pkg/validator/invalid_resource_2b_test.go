package validator

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/reference"
)

// Plan: docs/plans/2026-11-29-invalid-resource-2b.md (v3). ADR: docs/adr/ADR-005-resourcetype-json-property.md.
//
// Una entry de un Bundle cuyo recurso no es un recurso (json.html#resources; incremento 2a) sigue siendo un destino de
// referencia (bundle.html#references): un nodo vacío, del tipo que declara su posición (Bundle.entry.resource:
// Resource). HL7 7.0.4, igual en R4, R4B y R5:
// - con targetProfile de tipos restringidos, Reference_REF_BadTargetType («Found Resource»); con Reference(Any) o el
//   Resource del core, nada; contra un perfil derivado de Resource, el nodo vacío se comprueba (CantMatchChoice si no
//   lo cumple);
// - nunca Bundle_BUNDLE_Not_Local, y la agregación bundled se cumple;
// - con fullUrl duplicado, cuenta como una coincidencia más (Bundle_BUNDLE_MultipleMatches), y en un Bundle anidado no
//   se sigue buscando en el externo;
// - resolve() de FHIRPath devuelve el nodo vacío (count() = 1; exists() y empty() no cuentan un ítem sin valor).
//
// Los esperados salen de las salidas de HL7 (testdata/invalid_resource_2b/expected.json, generado por
// docs/plans/evidence/2026-11-29-invalid-resource-2b/tests/summarize.py), no de este validador.

const ir2bDir = "testdata/invalid_resource_2b"

// ir2bCompared dice si un tipo de issue se compara (plan §3).
func ir2bCompared(kind string) bool {
	switch kind {
	case "reference-target", "reference-target-profile", "reference-aggregation", "multiple-matches", "not-local",
		"not-slice", "resource-type":
		return true
	}
	return strings.HasPrefix(kind, "constraint:")
}

// ir2bIgnored son, por caso, los tipos de issue que no se comparan, en ninguno de los dos lados, por divergencias
// previas que este incremento no cambia y que van a la cola (plan §7). Un prefijo vale para todos los tipos que
// empiezan con él.
var ir2bIgnored = map[string][]string{
	// La referencia ambigua: gofhir no la resuelve (bundle.html#references, «it is ambiguous which is correct»), y por
	// eso tampoco cumple la agregación bundled; HL7 toma, para FHIRPath, la primera coincidencia y, para la fase de
	// referencias, la última. Pasa igual con dos entries válidas (dup-valid-valid).
	"dup-broken-valid":  {"constraint:irb-", "reference-target", "reference-aggregation"},
	"dup-valid-broken":  {"constraint:irb-", "reference-target", "reference-aggregation"},
	"dup-broken-broken": {"constraint:irb-", "reference-target", "reference-aggregation"},
	"dup-valid-valid":   {"constraint:irb-", "reference-target", "reference-aggregation"},
	// Una Organization válida contra un perfil derivado de Resource: HL7 da BadTargetType («Found Organization, but
	// expected one of ([Resource])»), gofhir CantMatchChoice.
	"res-meta-valid":  {"reference-target"},
	"inv-id-valid":    {"reference-target"},
	"inv-true-valid":  {"reference-target"},
	"inv-false-valid": {"reference-target"},
}

// ir2bKind es el tipo de un issue de gofhir en los términos de expected.json, y su expresión como la escribe HL7.
func ir2bKind(is issue.Issue) (kind, expr string) {
	if len(is.Expression) > 0 {
		expr = is.Expression[0]
	}
	switch issue.DiagnosticID(is.MessageID) {
	case issue.DiagReferenceInvalidTarget, issue.DiagReferenceTypeMismatch:
		return "reference-target", expr
	case issue.DiagReferenceTargetProfile:
		return "reference-target-profile", expr
	case issue.DiagReferenceAggregationMode:
		// gofhir la informa en .reference; HL7, en la Reference (familia reference-aggregation de hl7diff, «parent»).
		return "reference-aggregation", strings.TrimSuffix(expr, ".reference")
	case issue.DiagReferenceMultipleMatches:
		return "multiple-matches", expr
	case issue.DiagReferenceNotInBundle:
		return "not-local", expr
	}
	return irKind(is), expr
}

// ir2bFoundResource comprueba que un destino que no es de un tipo permitido se informa con el tipo declarado de la
// posición de la entry rota: HL7 dice «Found Resource» (expected.json guarda el tipo de issue, no su texto; las salidas
// de HL7 en docs/plans/evidence/2026-11-29-invalid-resource-2b/tests/hl7-*.json).
func ir2bFoundResource(t *testing.T, name string, issues []issue.Issue) {
	t.Helper()
	if ir2bIsIgnored(name, "reference-target") {
		return
	}
	for _, is := range issues {
		if issue.DiagnosticID(is.MessageID) == issue.DiagReferenceInvalidTarget && !strings.Contains(is.Diagnostics, "'Resource'") {
			t.Errorf("target type of a broken entry reported as other than Resource: %s", is.Diagnostics)
		}
	}
}

func ir2bIsIgnored(name, kind string) bool {
	for _, p := range ir2bIgnored[name] {
		if strings.HasPrefix(kind, p) {
			return true
		}
	}
	return false
}

func ir2bExpected(t *testing.T) map[string]map[string][]irIssue {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(ir2bDir, "expected.json"))
	if err != nil {
		t.Fatal(err)
	}
	var expected map[string]map[string][]irIssue
	if err := json.Unmarshal(raw, &expected); err != nil {
		t.Fatal(err)
	}
	return expected
}

func ir2bProfiles(t *testing.T) [][]byte {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(ir2bDir, "profiles", "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no profiles in %s: %v", ir2bDir, err)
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

// ir2bWanted son los issues de HL7 que se comparan en name, para kinds (todos los comparados si es nil).
func ir2bWanted(name string, want []irIssue, kinds []string) []string {
	var w []irIssue
	for _, is := range want {
		if !ir2bCompared(is.Kind) || ir2bIsIgnored(name, is.Kind) {
			continue
		}
		if kinds != nil && !slices.Contains(kinds, is.Kind) {
			continue
		}
		w = append(w, is)
	}
	return irKeys(w)
}

func TestInvalidResourceTargetMatchesHL7(t *testing.T) {
	expected := ir2bExpected(t)
	files, err := filepath.Glob(filepath.Join(ir2bDir, "cases", "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no cases in %s: %v", ir2bDir, err)
	}
	if len(files) != len(expected) {
		t.Fatalf("%d cases but %d expected entries", len(files), len(expected))
	}
	defs := ir2bProfiles(t)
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
				var got []irIssue
				for _, is := range res.Issues {
					kind, expr := ir2bKind(is)
					warning := is.Severity == issue.SeverityWarning && kind == "not-local"
					if !warning && is.Severity != issue.SeverityError && is.Severity != issue.SeverityFatal {
						continue
					}
					if ir2bCompared(kind) && !ir2bIsIgnored(name, kind) {
						got = append(got, irIssue{kind, expr})
					}
				}
				// Multiconjuntos: un issue informado dos veces se ve (type-num da dos reference-target).
				if g, w := irKeys(got), ir2bWanted(name, want, nil); !slices.Equal(g, w) {
					t.Errorf("issues differ from HL7 7.0.4\n got: %q\nwant: %q", g, w)
				}
				if !strings.HasSuffix(name, "-valid") {
					ir2bFoundResource(t, name, res.Issues)
				}
			})
		}
	}
}

// La API directa de pkg/reference, sobre el mapa tal como se escribió (sin Normalize), da sobre los destinos rotos el
// mismo resultado que la validación completa (plan §2.1, hallazgo 3 de la ronda 1).
func TestInvalidResourceTargetDirectAPI(t *testing.T) {
	expected := ir2bExpected(t)
	forms := []string{"missing", "num", "obj", "empty", "unknown", "emptyobj"}
	prefixes := []string{"f-urn-", "f-rel-", "f-any-"}
	cases := make([]string, 0, 7+len(prefixes)*len(forms))
	cases = append(cases, "gp-num", "type-num", "dup-broken-broken", "c-none-plain", "ver-broken", "from-params", "from-contained")
	for _, prefix := range prefixes {
		for _, form := range forms {
			cases = append(cases, prefix+form)
		}
	}
	kinds := []string{"reference-target", "not-local", "multiple-matches"}
	for _, version := range crVersions {
		v := crValidator(t, version)
		rv := reference.New(v.registry)
		sd := v.registry.GetByType("Bundle")
		for _, name := range cases {
			want, ok := expected[name][version]
			if !ok {
				t.Fatalf("%s: no expected value for %s", name, version)
			}
			t.Run(version+"/"+name, func(t *testing.T) {
				body, err := os.ReadFile(filepath.Join(ir2bDir, "cases", name+".json"))
				if err != nil {
					t.Fatal(err)
				}
				var data map[string]any
				if err := json.Unmarshal(body, &data); err != nil {
					t.Fatal(err)
				}
				result := issue.GetPooledResult()
				defer issue.ReleaseResult(result)
				rv.ValidateDataWithBundle(data, sd, nil, result)
				var got []irIssue
				for _, is := range result.Issues {
					if kind, expr := ir2bKind(is); slices.Contains(kinds, kind) && !ir2bIsIgnored(name, kind) {
						got = append(got, irIssue{kind, expr})
					}
				}
				if g, w := irKeys(got), ir2bWanted(name, want, kinds); !slices.Equal(g, w) {
					t.Errorf("issues differ from HL7 7.0.4\n got: %q\nwant: %q", g, w)
				}
				ir2bFoundResource(t, name, result.Issues)
			})
		}
	}
}
