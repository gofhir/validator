package validator

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
)

// Plan: docs/plans/2026-11-29-invalid-resource-2c.md (v3). ADR: docs/adr/ADR-005-resourcetype-json-property.md.
//
// Los contenidos (references.html#contained):
//   - un contenido solo va si algo del recurso lo refiere, o si refiere al contenedor con '#' (dom-3, en el contenedor).
//     El de R4 se corrige con el de R4B (id.exists() y la rama as(uri)); el de R5 no tiene una publicación posterior
//     que lo corrija: pérdida conocida (ir2cR5Loss);
//   - ningún contenido necesita id (el ejemplo de R4 y R5: «no id necessary (though still allowed)»); HL7 lo exige
//     (Resource_RES_ID_Missing), y eso no se compara;
//   - un objeto que no es un recurso (json.html#resources; incremento 2a) deja su posición ocupada por un nodo vacío
//     del tipo que la posición declara: la cardinalidad lo cuenta, el slicing lo evalúa como un recurso vacío de ese
//     tipo, FHIRPath lo ve sin valor (count() lo cuenta, exists() no), y ninguna otra fase lo lee. HL7 7.0.4 hace lo
//     mismo en R4, R4B y R5, y además lo informa como contenido huérfano y sin id: eso no se compara (plan §6).
//
// Los esperados salen de las salidas de HL7 (testdata/invalid_resource_2c/expected.json, generado por
// docs/plans/evidence/2026-11-29-invalid-resource-2c/tests/summarize.py), no de este validador.

const ir2cDir = "testdata/invalid_resource_2c"

// ir2cCompared dice si un tipo de issue se compara (plan §4).
func ir2cCompared(kind string) bool {
	switch kind {
	case "resource-type", "empty-object", "not-slice", "slice-min", "duplicate-id", "contained-unresolved", "orphan":
		return true
	}
	return strings.HasPrefix(kind, "constraint:") || strings.HasPrefix(kind, "card-min:") || strings.HasPrefix(kind, "card-max:")
}

// ir2cIgnored son, por caso, los tipos de issue que no se comparan en ninguno de los dos lados, por divergencias
// previas que este incremento no cambia y que van a la cola (plan §7).
var ir2cIgnored = map[string][]string{
	// La narrativa como referencia a un contenido: HL7 la cuenta, dom-3 no.
	"v-narrative-a":   {"orphan"},
	"v-narrative-img": {"orphan"},
	// '#' desde un recurso que no está contenido: HL7 da CantResolve, gofhir ref-1 y su propio mensaje.
	"v-in-entry-noid": {"contained-unresolved", "constraint:ref-1"},
}

// ir2cR5Loss son los casos de la pérdida conocida de R5 (plan §2.4): la dom-3 de R5 no tiene el id.exists() ni la
// rama as(uri) que agrega R4B. Con true, HL7 informa un huérfano y gofhir no (todos los huérfanos válidos del caso son
// sin id). Con false, gofhir informa un huérfano y HL7 no (un uri '#' que refiere al contenedor).
var ir2cR5Loss = map[string]bool{
	"v-noid": true, "v-noid-two": true, "v-noid-and-ref": true, "v-in-entry-noid": true, "v-in-entry-noid-orphan": true,
	"v-in-transaction-noid-orphan": true, "v-in-params-noid-orphan": true, "v-questionnaire-noid-orphan": true,
	"v-id-uri-to-container": false,
}

var (
	ir2cFound = regexp.MustCompile(`but found (\d+)`)
	ir2cIndex = regexp.MustCompile(`\[\d+\]`)
	ir2cStep  = regexp.MustCompile(`^(\w+)(?:\[(\d+)\])?$`)
)

func ir2cIsIgnored(name, kind string) bool {
	return slices.Contains(ir2cIgnored[name], kind)
}

// ir2cKind es el tipo de un issue de gofhir en los términos de expected.json, y su expresión como la compara el test.
func ir2cKind(is issue.Issue) (kind, expr string) {
	if len(is.Expression) > 0 {
		expr = is.Expression[0]
	}
	found := ""
	if m := ir2cFound.FindStringSubmatch(is.Diagnostics); m != nil {
		found = m[1]
	}
	switch issue.DiagnosticID(is.MessageID) {
	case issue.DiagStructureEmptyObject:
		return "empty-object", expr
	case issue.DiagCardinalityMin:
		return "card-min:" + found, ir2cIndex.ReplaceAllString(expr, "")
	case issue.DiagCardinalityMax, issue.DiagSlicingCardinalityMax:
		return "card-max:" + found, ir2cIndex.ReplaceAllString(expr, "")
	case issue.DiagSlicingCardinalityMin:
		return "slice-min", ir2cIndex.ReplaceAllString(expr, "")
	case issue.DiagContainedDuplicateID:
		return "duplicate-id", expr
	case issue.DiagReferenceContainedNotFound:
		// gofhir la informa en .reference; HL7 (Reference_REF_CantResolve), en la Reference.
		return "contained-unresolved", strings.TrimSuffix(expr, ".reference")
	}
	kind = irKind(is)
	if kind == "constraint:dom-3" {
		// dom-3 es la invariante del contenedor; HL7 la reemplaza por CONTAINED_ORPHAN_DOM3 en cada contenido (plan §2.3).
		return "orphan", expr
	}
	return kind, expr
}

// ir2cAt es el valor de doc en path, una expresión de HL7 como "Bundle.entry[0].resource.contained[1]".
func ir2cAt(doc any, path string) any {
	x := doc
	for _, step := range strings.Split(path, ".")[1:] {
		m := ir2cStep.FindStringSubmatch(step)
		obj, ok := x.(map[string]any)
		if m == nil || !ok {
			return nil
		}
		x = obj[m[1]]
		if m[2] != "" {
			i, _ := strconv.Atoi(m[2])
			arr, ok := x.([]any)
			if !ok || i >= len(arr) {
				return nil
			}
			x = arr[i]
		}
	}
	return x
}

// ir2cWanted son los issues de HL7 que se comparan en name: los huérfanos se agrupan por contenedor y solo cuentan los
// de un contenido que es un recurso (el del nodo vacío es la diferencia deliberada, plan §6); RES_ID_Missing no se
// compara (decisión del usuario); y en R5 se aplica la pérdida conocida.
func ir2cWanted(t *testing.T, v *Validator, name, version string, doc any, want []irIssue) []string {
	t.Helper()
	var w []irIssue
	orphans := map[string]bool{}
	for _, is := range want {
		if !ir2cCompared(is.Kind) || ir2cIsIgnored(name, is.Kind) {
			continue
		}
		if is.Kind != "orphan" {
			w = append(w, is)
			continue
		}
		item, _ := ir2cAt(doc, is.Expression).(map[string]any)
		if rt, _ := item["resourceType"].(string); rt == "" || v.registry.GetByType(rt) == nil {
			continue
		}
		container := is.Expression[:strings.LastIndex(is.Expression, ".contained[")]
		orphans[container] = true
	}
	if loss, ok := ir2cR5Loss[name]; ok && version == "5.0.0" {
		if loss {
			clear(orphans)
		} else {
			orphans[ir2cRoot(doc)] = true
		}
	}
	for c := range orphans {
		w = append(w, irIssue{"orphan", c})
	}
	return irKeys(w)
}

func ir2cRoot(doc any) string {
	m, _ := doc.(map[string]any)
	rt, _ := m["resourceType"].(string)
	return rt
}

func ir2cExpected(t *testing.T) map[string]map[string][]irIssue {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(ir2cDir, "expected.json"))
	if err != nil {
		t.Fatal(err)
	}
	var expected map[string]map[string][]irIssue
	if err := json.Unmarshal(raw, &expected); err != nil {
		t.Fatal(err)
	}
	return expected
}

func ir2cProfiles(t *testing.T) [][]byte {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(ir2cDir, "profiles", "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no profiles in %s: %v", ir2cDir, err)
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

func TestInvalidResourceContainedMatchesHL7(t *testing.T) {
	expected := ir2cExpected(t)
	files, err := filepath.Glob(filepath.Join(ir2cDir, "cases", "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no cases in %s: %v", ir2cDir, err)
	}
	if len(files) != len(expected) {
		t.Fatalf("%d cases but %d expected entries", len(files), len(expected))
	}
	defs := ir2cProfiles(t)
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
				var doc any
				if err := json.Unmarshal(body, &doc); err != nil {
					t.Fatal(err)
				}
				res, err := v.Validate(context.Background(), body)
				if err != nil {
					t.Fatal(err)
				}
				var got []irIssue
				for _, is := range res.Issues {
					if strings.Contains(is.MessageID, "RES_ID") {
						t.Errorf("gofhir requires an id (%s): no section of the specification does", is.Diagnostics)
					}
					if is.Severity != issue.SeverityError && is.Severity != issue.SeverityFatal {
						continue
					}
					kind, expr := ir2cKind(is)
					if ir2cCompared(kind) && !ir2cIsIgnored(name, kind) {
						got = append(got, irIssue{kind, expr})
					}
				}
				// Multiconjuntos: un issue informado dos veces se ve (ronda 2, hallazgo 1).
				if g, w := irKeys(got), ir2cWanted(t, v, name, version, doc, want); !slices.Equal(g, w) {
					t.Errorf("issues differ from HL7 7.0.4\n got: %q\nwant: %q", g, w)
				}
			})
		}
	}
}

// La pérdida conocida de R5 (plan §2.4) es lo que HL7 dice que es: en los casos true, todos los huérfanos válidos de
// HL7 son contenidos sin id; en el caso false, HL7 no da huérfano. Así la lista no puede esconder otra diferencia.
func TestInvalidResourceContainedR5KnownLoss(t *testing.T) {
	expected := ir2cExpected(t)
	v := crValidator(t, "5.0.0", ir2cProfiles(t)...)
	for name, loss := range ir2cR5Loss {
		body, err := os.ReadFile(filepath.Join(ir2cDir, "cases", name+".json"))
		if err != nil {
			t.Fatal(err)
		}
		var doc any
		if err := json.Unmarshal(body, &doc); err != nil {
			t.Fatal(err)
		}
		valid := 0
		for _, is := range expected[name]["5.0.0"] {
			if is.Kind != "orphan" {
				continue
			}
			item, _ := ir2cAt(doc, is.Expression).(map[string]any)
			if rt, _ := item["resourceType"].(string); rt == "" || v.registry.GetByType(rt) == nil {
				continue
			}
			valid++
			if _, hasID := item["id"]; hasID {
				t.Errorf("%s: HL7's orphan %s has an id: not the known loss", name, is.Expression)
			}
		}
		if loss && valid == 0 {
			t.Errorf("%s: HL7 reports no orphan: not the known loss", name)
		}
		if !loss && valid != 0 {
			t.Errorf("%s: HL7 reports an orphan: not the known loss", name)
		}
	}
}

// Diferencia con HL7 (code review R1, hallazgo 1; plan §14): con un perfil que despliega hijos bajo contained (tipo
// Resource), HL7 7.0.4 declara no permitidos (Validation_VAL_Profile_NotAllowed) los elementos del contenido que
// Resource no tiene, como el name de una Organization. Un contenido se valida contra la definición de su propio tipo
// (references.html#contained; elementdefinition.html#type: Resource admite cualquier recurso), así que gofhir no los
// informa. El test fija las dos mitades: lo que HL7 dice, y que gofhir no dice nada en esas rutas.
func TestInvalidResourceContainedProfiledChildrenNotAllowed(t *testing.T) {
	expected := ir2cExpected(t)
	defs := ir2cProfiles(t)
	for _, version := range crVersions {
		v := crValidator(t, version, defs...)
		for _, name := range []string{"p-idmin-noid", "p-idmin-valid"} {
			var paths []string
			for _, is := range expected[name][version] {
				if strings.Contains(is.Kind, "NotAllowed") {
					paths = append(paths, is.Expression)
				}
			}
			if len(paths) == 0 {
				t.Fatalf("%s %s: HL7 reports no NotAllowed: the difference is gone", version, name)
			}
			body, err := os.ReadFile(filepath.Join(ir2cDir, "cases", name+".json"))
			if err != nil {
				t.Fatal(err)
			}
			res, err := v.Validate(context.Background(), body)
			if err != nil {
				t.Fatal(err)
			}
			for _, is := range res.Issues {
				for _, e := range is.Expression {
					if slices.Contains(paths, e) {
						t.Errorf("%s %s: gofhir reports %s at %s, an element of the contained resource's own type", version, name, is.Diagnostics, e)
					}
				}
			}
		}
	}
}
