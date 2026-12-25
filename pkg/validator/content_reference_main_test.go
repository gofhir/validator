package validator

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/registry"
)

// Plan docs/plans/2026-12-10-ele1-unknown-only.md, opción B: lo que cuelga de un elemento con contentReference se comporta
// exactamente como en main 130aabf6. El recorrido estructural bajo la referencia es el de main (un salto, por contentRefPath en la
// misma definición); las desconocidas de ahí no se quitan, ni del mapa ni del gemelo; y ele-1 se evalúa con el filtro ContentJudged
// de main (un objeto escrito vacío, o que perdió un valor mal escrito, no da ele-1 otra vez). Lo demás del recurso conserva la
// conducta nueva: la desconocida se quita y ele-1 se juzga sobre lo que queda.
//
// El oráculo es main: testdata/content_reference_main/golden.json lo generó este mismo archivo corrido en una copia de main:
//
//	CREF_MAIN=write go test ./pkg/validator -run TestContentReferenceIdenticalToMain -count=1
//
// Los modelos lógicos no tienen un resourceType que Validate resuelva, así que se corren con las fases que Validate encadena:
// Normalize, la fase estructural, las de cardinalidad, de primitivos, de uso de extensión y de restricciones.

const crMainDir = "testdata/content_reference_main"

// crMainDefs son las definiciones lógicas: cref-chain (con los elementos que agregan las pruebas de pkg/structural), cref-model, los
// destinos generados y los de la ronda 4 del plan (los dos órdenes de los slices), más las de testdata/content-reference/ que son
// del perfil.
func crMainDefs(t *testing.T) (defs [][]byte, logical []string) {
	t.Helper()
	for _, glob := range []string{
		"testdata/content-reference-diff/*.json", "testdata/content-reference-r4/*.json", "testdata/content-reference/StructureDefinition-cref-model.json",
	} {
		files, err := filepath.Glob(glob)
		if err != nil || len(files) == 0 {
			t.Fatalf("no definitions in %s: %v", glob, err)
		}
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			defs = append(defs, b)
			var sd struct{ URL string }
			if err := json.Unmarshal(b, &sd); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(f, "cref-model") {
				logical = append(logical, sd.URL)
			}
		}
	}
	return defs, logical
}

// crMainRecord es lo que una corrida deja: cada informe en el orden en que sale, y el modelo y su gemelo exacto tal como los dejó
// Normalize.
type crMainRecord struct {
	Issues []string `json:"issues"`
	Model  string   `json:"model,omitempty"`
	Twin   string   `json:"twin,omitempty"`
}

func crMainIssues(res *issue.Result) []string {
	out := make([]string, 0, len(res.Issues))
	for _, is := range res.Issues {
		loc := ""
		if is.Location != nil {
			loc = fmt.Sprintf("%d:%d", is.Location.Line, is.Location.Column)
		}
		out = append(out, strings.Join([]string{string(is.Severity), is.MessageID, strings.Join(is.Expression, ","), is.Diagnostics, loc}, "|"))
	}
	return out
}

// crMainRunCore valida raw, un recurso del núcleo, con Validate.
func crMainRunCore(t *testing.T, v *Validator, raw string) crMainRecord {
	t.Helper()
	res, err := v.Validate(context.Background(), []byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	return crMainRecord{Issues: crMainIssues(res)}
}

// crMainRunLogical corre las fases de Validate sobre raw, una instancia del modelo lógico sd.
func crMainRunLogical(t *testing.T, v *Validator, sd *registry.StructureDefinition, raw string) crMainRecord {
	t.Helper()
	var data map[string]any
	if err := json.Unmarshal([]byte(raw), &data); err != nil {
		t.Fatal(err)
	}
	result := issue.NewResult()
	result.Stats = &issue.Stats{ResourceSize: len(raw)}
	ctx, left, _, _ := v.normalize(context.Background(), data, []byte(raw), sd, result, nil)
	ctx = withExact(ctx, data, left)
	v.validateAgainstProfile(ctx, data, left, sd, nil, result)
	model, err := json.Marshal(data)
	if err != nil {
		t.Fatal(err)
	}
	return crMainRecord{Issues: crMainIssues(result), Model: string(model), Twin: string(left)}
}

// crMainVariants son los valores que se ponen en cada elemento con contentReference: claves desconocidas, el objeto vacío, el que
// solo trae id y extension, hijos de los destinos, un tipo de datos anidado con una desconocida, y un valor mal escrito que se quita.
var crMainVariants = []string{
	`{"zz":1}`,
	`{}`,
	`[{"zz":1}]`,
	`{"id":"a","extension":[{"url":"http://e"}],"zz":1}`,
	`{"flag":true,"given":["Ada"],"zz":1}`,
	`{"kind":"person","detail":{"given":["Ada"]}}`,
	`{"kind":"thing","detail":{"value":1,"zz":2}}`,
	`{"value":1,"unit":"x","detail":{"zz":1},"zz":1}`,
	`{"flag":{"a":1}}`,
	`{"zz":{"yy":1},"ww":[]}`,
}

type crMainCase struct{ key, sdURL, raw string }

// crMainCases son todos los casos: los recursos del núcleo (sus elementos con contentReference con cada variante) y los modelos
// lógicos (cada elemento con contentReference de nivel uno con cada variante).
func crMainCases(t *testing.T, v *Validator, logical []string) []crMainCase {
	t.Helper()
	var cases []crMainCase
	core := []struct{ name, tmpl string }{
		{"questionnaire.item.item", `{"resourceType":"Questionnaire","status":"draft","item":[{"linkId":"a","type":"group","item":[%s]}]}`},
		{"questionnaire.item.item.item", `{"resourceType":"Questionnaire","status":"draft","item":[{"linkId":"a","type":"group","item":[{"linkId":"b","type":"group","item":[%s]}]}]}`},
		{"valueset.compose.exclude", `{"resourceType":"ValueSet","status":"draft","compose":{"include":[{"system":"http://x"}],"exclude":[%s]}}`},
		{"valueset.expansion.contains.contains", `{"resourceType":"ValueSet","status":"draft","expansion":{"timestamp":"2020-01-01","contains":[{"code":"a","contains":[%s]}]}}`},
		{"parameters.parameter.part", `{"resourceType":"Parameters","parameter":[{"name":"p","part":[%s]}]}`},
		{"observation.component.referenceRange", `{"resourceType":"Observation","status":"final","code":{"text":"x"},"component":[{"code":{"text":"y"},"referenceRange":[%s]}]}`},
		{"bundle.entry.link", `{"resourceType":"Bundle","type":"collection","entry":[{"link":[%s]}]}`},
		{"testscript.setup.action.assert", `{"resourceType":"TestScript","url":"http://example.org/ts","status":"draft","test":[{"action":[{"assert":%s}]}]}`},
	}
	coreVariants := append(slices.Clone(crMainVariants[:5]),
		`{"linkId":"b","type":"string","zz":1}`,
		`{"linkId":"b","type":"string"}`,
		`{"linkId":"b","code":{"coding":[{"system":"http://x","zz":1}],"zz":2},"extension":[{"url":"http://e","valueQuantity":{"value":1,"zz":1}}]}`,
		`{"linkId":"b","item":[{"zz":1}]}`,
		`{"linkId":{"a":1}}`,
		`{"low":{"value":1,"zz":1},"text":"t"}`,
		`{"relation":"self","url":"http://example.org/a","zz":1}`,
		`{"label":"l","zz":1}`,
		`{"name":"n","part":[{"zz":1}]}`,
		`{"system":"http://x","zz":1}`,
		`{"code":"a","display":"b","zz":1}`,
	)
	for _, c := range core {
		for i, val := range coreVariants {
			// Un arreglo es aquí un valor mal escrito que se quita (un arreglo donde va un objeto, o dentro de otro): el dueño del
			// elemento, que no cuelga de la referencia, se juzga ya sobre el modelo, como todo objeto fuera de ella
			if val[0] == '[' {
				continue
			}
			cases = append(cases, crMainCase{key: fmt.Sprintf("core|%s|%d", c.name, i), raw: fmt.Sprintf(c.tmpl, val)})
		}
	}
	for _, url := range logical {
		sd := v.Registry().GetByURL(url)
		if sd == nil || sd.Snapshot == nil {
			t.Fatalf("%s is not loaded with a snapshot", url)
		}
		for i := range sd.Snapshot.Element {
			e := &sd.Snapshot.Element[i]
			if e.ContentReference == nil || strings.Count(e.Path, ".") != 1 {
				continue
			}
			name := e.Path[strings.Index(e.Path, ".")+1:]
			for j, val := range crMainVariants {
				cases = append(cases, crMainCase{
					key: fmt.Sprintf("%s|%s|%d", url[strings.LastIndex(url, "/")+1:], name, j), sdURL: url,
					raw: fmt.Sprintf(`{%q:%s}`, name, val),
				})
			}
		}
	}
	return cases
}

func TestContentReferenceIdenticalToMain(t *testing.T) {
	defs, logical := crMainDefs(t)
	v := crValidator(t, "4.0.1", defs...)
	cases := crMainCases(t, v, logical)
	got := make(map[string]crMainRecord, len(cases))
	for _, c := range cases {
		if c.sdURL == "" {
			got[c.key] = crMainRunCore(t, v, c.raw)
		} else {
			got[c.key] = crMainRunLogical(t, v, v.Registry().GetByURL(c.sdURL), c.raw)
		}
	}
	golden := filepath.Join(crMainDir, "golden.json")
	if os.Getenv("CREF_MAIN") == "write" {
		b, err := json.MarshalIndent(got, "", " ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(crMainDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(golden, b, 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote %d cases", len(got))
		return
	}
	raw, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	var want map[string]crMainRecord
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	if len(want) != len(got) {
		t.Errorf("the golden has %d cases, this run %d", len(want), len(got))
	}
	diffs := 0
	for _, c := range cases {
		w, ok := want[c.key]
		if !ok {
			t.Errorf("%s: not in the golden", c.key)
			continue
		}
		if g := got[c.key]; !slices.Equal(g.Issues, w.Issues) || g.Model != w.Model || g.Twin != w.Twin {
			diffs++
			if diffs <= 15 {
				t.Errorf("%s: %s\n main issues %q\n this  issues %q\n main model %s twin %s\n this model %s twin %s", c.key, c.raw, w.Issues, g.Issues, w.Model, w.Twin, g.Model, g.Twin)
			}
		}
	}
	if diffs > 0 {
		t.Errorf("%d of %d cases differ from main", diffs, len(cases))
	}
	t.Logf("%d cases identical to main: %d under a contentReference of the core, %d of the logical models", len(cases)-diffs, len(crMainCore(cases)), len(cases)-len(crMainCore(cases)))
}

// crMainCore son los casos de recursos del núcleo.
func crMainCore(cases []crMainCase) []crMainCase {
	var out []crMainCase
	for _, c := range cases {
		if c.sdURL == "" {
			out = append(out, c)
		}
	}
	return out
}

// Lo que no cuelga de una contentReference conserva la conducta nueva: la propiedad desconocida se quita y ele-1 se juzga sobre lo
// que queda. En main, `code:{"zz":1}` no daba ele-1 (la desconocida contaba como contenido) y `code:{}` lo daba solo como objeto
// vacío, sin ele-1.
func TestContentReferenceControlOutsideKeepsTheNewBehavior(t *testing.T) {
	v := crValidator(t, "4.0.1")
	const obs = `{"resourceType":"Observation","status":"final","code":%s}`
	for _, tt := range []struct {
		name, code string
		unknown    bool
	}{
		{"an unknown-only object", `{"zz":1}`, true},
		{"an empty object", `{}`, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			res, err := v.Validate(context.Background(), []byte(fmt.Sprintf(obs, tt.code)))
			if err != nil {
				t.Fatal(err)
			}
			var ele1, unknown bool
			for _, is := range res.Issues {
				if is.MessageID == string(issue.DiagStructureUnknownElement) {
					unknown = true
				}
				if strings.Contains(is.Diagnostics, "ele-1") && slices.Contains(is.Expression, "Observation.code") {
					ele1 = true
				}
			}
			if !ele1 {
				t.Errorf("no ele-1 at Observation.code: %q", crMainIssues(res))
			}
			if unknown != tt.unknown {
				t.Errorf("unknown-element reported = %v, want %v: %q", unknown, tt.unknown, crMainIssues(res))
			}
		})
	}
}
