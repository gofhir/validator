package structural

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/internal/testfhir"
	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/loader"
)

// Plan docs/plans/2026-12-20-choice-variant-selection.md (v4), paso 5: la elección de la variante en Normalize.
//
// Normalize se queda, por elemento de elección, con la primera variante del orden de ElementDefinition.type de la BASE
// cuya clave está (valueX, o _valueX si X es primitivo), como el parser de HL7 7.0.8: sin pasar a otra si la ganadora
// está mal formada, y sin recorrer a las perdedoras (docs/plans/evidence/2026-12-20-choice-variant-selection/manifest,
// MANIFEST.md y summary-hl7.txt; la especificación, formats.html#choice, no dice cuál se conserva). Las perdedoras salen
// del mapa y del gemelo exacto (Raw) y se informa un STRUCTURE_CHOICE_MUTUAL_EXCLUSION por clave literal descartada.

// csObject es el objeto de root en path (nombres de propiedad y, para un arreglo, el índice), o nil.
func csObject(root map[string]any, path ...any) map[string]any {
	var cur any = root
	for _, p := range path {
		switch k := p.(type) {
		case string:
			m, ok := cur.(map[string]any)
			if !ok {
				return nil
			}
			cur = m[k]
		case int:
			a, ok := cur.([]any)
			if !ok || k >= len(a) {
				return nil
			}
			cur = a[k]
		}
	}
	m, _ := cur.(map[string]any)
	return m
}

func csKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// csTwin es el gemelo exacto que deja Normalize (Raw), decodificado con sus números como la fuente los escribe.
func csTwin(t *testing.T, n *Normalized) map[string]any {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(n.Raw))
	dec.UseNumber()
	var twin map[string]any
	if err := dec.Decode(&twin); err != nil {
		t.Fatalf("Raw is not JSON: %v\n%s", err, n.Raw)
	}
	return twin
}

// Qué claves sobreviven en el mapa y en el gemelo exacto: las de la ganadora y las que no son opciones del choice (formats.html#choice,
// json.html#primitive). Cada caso nombra la sonda del manifiesto que lo mide en HL7.
func TestNormalizeChoiceSurvivors(t *testing.T) {
	const obs = `{"resourceType":"Observation","status":"final","code":{"text":"x"},`
	const dom = `"resourceType":"Observation","status":"final","code":{"text":"x"}`
	for _, tt := range []struct {
		name, src string
		path      []any // el objeto dueño de la elección, desde la raíz
		want      []string
	}{
		// choice-permuted, comp[0] y comp[1] (los dos órdenes del JSON): string antes que Period en la base
		{"string wins over Period, Period first", obs + `"valuePeriod":{"start":"2020"},"valueString":"a"}`, nil, []string{"code", "resourceType", "status", "valueString"}},
		{"string wins over Period, string first", obs + `"valueString":"a","valuePeriod":{"start":"2020"}}`, nil, []string{"code", "resourceType", "status", "valueString"}},
		// choice-permuted, comp[2]: Quantity antes que CodeableConcept
		{"Quantity wins over CodeableConcept", obs + `"valueCodeableConcept":{"text":"c"},"valueQuantity":{"value":1}}`, nil, []string{"code", "resourceType", "status", "valueQuantity"}},
		// three-variants: boolean, integer y string; gana string
		{"three variants", obs + `"valueBoolean":true,"valueInteger":1,"valueString":"a"}`, nil, []string{"code", "resourceType", "status", "valueString"}},
		// choice-permuted, comp[4] y comp[5]: time antes que dateTime, en los dos órdenes
		{"time wins over dateTime, dateTime first", obs + `"valueDateTime":"2020-01-01T10:00:00Z","valueTime":"10:00:00"}`, nil, []string{"code", "resourceType", "status", "valueTime"}},
		{"time wins over dateTime, time first", obs + `"valueTime":"10:00:00","valueDateTime":"2020-01-01T10:00:00Z"}`, nil, []string{"code", "resourceType", "status", "valueTime"}},
		// shadow-winner: la ganadora solo trae su sombra; la perdedora, el valor y la sombra
		{"a shadow alone wins", obs + `"_valueString":{"id":"s"},"valueBoolean":true,"_valueBoolean":{"id":"b"}}`, nil, []string{"_valueString", "code", "resourceType", "status"}},
		// obs [0]: _valueQuantity no es variante (Quantity no es primitivo): es una desconocida, y HL7 la rechaza («Unrecognized property
		// '_valueQuantity'», probes-codex-r3/obs-out.json) y no la lee: sale del mapa y del gemelo (plan ele1-unknown-only §17.4); valueString queda
		{"the shadow of a complex type is not a variant and is removed", obs + `"_valueQuantity":{"id":"q"},"valueString":"a"}`, nil, []string{"code", "resourceType", "status", "valueString"}},
		// obs [7]: gana valueQuantity; _valueQuantity no es de ninguna variante: una desconocida, que HL7 rechaza y no lee (plan §17.4); valueString se va
		{"the shadow of the complex winner is removed", obs + `"valueQuantity":{"value":1},"_valueQuantity":{"id":"q"},"valueString":"a"}`, nil, []string{"code", "resourceType", "status", "valueQuantity"}},
		// obs [3]: gana valueString null, mal formada; HL7 no prueba la siguiente variante (valueBoolean): no queda ninguna
		{"no fallback when the winner is null", obs + `"valueString":null,"valueBoolean":true}`, nil, []string{"code", "resourceType", "status"}},
		// obs [4]: gana valueQuantity [] (un arreglo donde va un objeto); valueBoolean no la reemplaza
		{"no fallback when the winner is an array", obs + `"valueQuantity":[],"valueBoolean":true}`, nil, []string{"code", "resourceType", "status"}},
		// competing-choices [0]: la ganadora vacía queda (se informa el objeto vacío); valueString se va
		{"an empty winner stays", obs + `"valueQuantity":{},"valueString":"a"}`, nil, []string{"code", "resourceType", "status", "valueQuantity"}},
		// competing-choices [2]: una perdedora vacía sale
		{"an empty loser goes", obs + `"valueString":"a","valuePeriod":{}}`, nil, []string{"code", "resourceType", "status", "valueString"}},
		// unknown-suffix, comp[1]: valueFoo no es una variante (no es un tipo de la base): no compite; es una desconocida que HL7
		// rechaza («Unrecognized property 'valueFoo'») y no lee: sale del mapa y del gemelo (plan ele1-unknown-only §17.4)
		{"valueFoo is not a variant and is removed", obs + `"valueFoo":1,"valueString":"a","valuePeriod":{}}`, nil, []string{"code", "resourceType", "status", "valueString"}},
		// extension-order: Extension.value[x], valueCode antes que valueString, en los dos órdenes
		{"Extension valueCode wins over valueString", `{"resourceType":"Patient","extension":[{"url":"http://example.org/a","valueString":"x","valueCode":"y"}]}`,
			[]any{"extension", 0}, []string{"url", "valueCode"}},
		// wrapped: un objeto donde va un arreglo queda como su único ítem y pierde igual
		{"a wrapped component", `{` + dom + `,"component":{"code":{"text":"c"},"valueString":"a","valuePeriod":{"start":"2020"}}}`,
			[]any{"component", 0}, []string{"code", "valueString"}},
		// §9.4: choice dentro de otro choice, bajo la rama ganadora; la perdedora no se visita
		{"inner choice under the winner", obs + `"valueCodeableConcept":{"coding":[{"extension":[{"url":"http://example.org/i","valueBoolean":true,"valueString":"x"}]}]},"valueString":"a"}`,
			[]any{"valueCodeableConcept", "coding", 0, "extension", 0}, []string{"url", "valueBoolean"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			data, n := normalize(t, tt.src)
			owner, twin := csObject(data, tt.path...), csObject(csTwin(t, n), tt.path...)
			if owner == nil || twin == nil {
				t.Fatalf("no object at %v: parsed %v, twin %v", tt.path, owner != nil, twin != nil)
			}
			if got := csKeys(owner); !slices.Equal(got, tt.want) {
				t.Errorf("keys in the parsed map %q, want %q", got, tt.want)
			}
			if got := csKeys(twin); !slices.Equal(got, tt.want) {
				t.Errorf("keys in the exact twin %q, want %q", got, tt.want)
			}
		})
	}
}

// Dos ítems de sombra (_given[0] y _given[1]) pierden la misma clave en su extensión interna: la pierden los dos, en el mapa
// y en el gemelo (given-multi.json; HL7 junta los dos issues en uno, pero los dos ítems quedan sin valueString).
func TestNormalizeChoiceSurvivorsUnderShadowItems(t *testing.T) {
	const inner = `{"extension":[{"url":"http://example.org/outer","extension":[{"url":"inner","valueBoolean":true,"valueString":"x"}]}]}`
	data, n := normalize(t, `{"resourceType":"Patient","name":[{"given":["A","B"],"_given":[`+inner+`,`+inner+`]}]}`)
	twin := csTwin(t, n)
	for _, root := range []map[string]any{data, twin} {
		for i := range 2 {
			ext := csObject(root, "name", 0, "_given", i, "extension", 0, "extension", 0)
			if got, want := csKeys(ext), []string{"url", "valueBoolean"}; !slices.Equal(got, want) {
				t.Errorf("_given[%d] inner extension keys %q, want %q", i, got, want)
			}
		}
	}
}

// El hijo de una perdedora no se visita: nada de lo que cuelga de ella (forma, tipos, anidados) se informa (HL7 no lee a las
// perdedoras: «su forma no se informa»; MANIFEST.md, resultado).
func TestNormalizeChoiceLoserIsNotWalked(t *testing.T) {
	_, n := normalize(t, `{"resourceType":"Observation","status":"final","code":{"text":"x"},"valueString":"a",`+
		`"valuePeriod":{"start":{"bad":1},"end":[],"extension":[5],"unknownInside":true},"_valueBoolean":{"id":"b"},"valueBoolean":null}`)
	for _, is := range n.Issues.Issues {
		for _, e := range is.Expression {
			if strings.HasPrefix(e, "Observation.valuePeriod") || strings.HasPrefix(e, "Observation.valueBoolean") || strings.HasPrefix(e, "Observation._valueBoolean") {
				t.Errorf("issue under a discarded key: %s %s: %s", is.MessageID, e, is.Diagnostics)
			}
		}
	}
}

// csDiscard es un STRUCTURE_CHOICE_MUTUAL_EXCLUSION de Normalize: la expresión del dueño, la clave descartada y su ubicación.
type csDiscard struct {
	owner, key string
	line, col  int
}

var csDiscardKey = regexp.MustCompile(`^'(\S+)' is not read: only one variant of choice type '(\w+)\[x\]' is allowed, and '(\w+)' is the one read$`)

func csDiscards(t *testing.T, n *Normalized) []csDiscard {
	t.Helper()
	var out []csDiscard
	for _, is := range n.Issues.Issues {
		if is.MessageID != string(issue.DiagStructureChoiceMutualExclusion) {
			continue
		}
		m := csDiscardKey.FindStringSubmatch(is.Diagnostics)
		if m == nil {
			t.Fatalf("STRUCTURE_CHOICE_MUTUAL_EXCLUSION with the aggregate text: %q", is.Diagnostics)
		}
		if is.Severity != issue.SeverityError {
			t.Errorf("discard of %s has severity %q, want error", m[1], is.Severity)
		}
		if len(is.Expression) != 1 {
			t.Fatalf("discard of %s has expression %v, want the owner's path", m[1], is.Expression)
		}
		d := csDiscard{owner: is.Expression[0], key: m[1]}
		if is.Location != nil {
			d.line, d.col = is.Location.Line, is.Location.Column
		}
		out = append(out, d)
	}
	return out
}

// El orden de los diagnósticos de Normalize es el de su recorrido: el padre antes que los hijos y las claves en orden
// lexicográfico (#174). El mismo recurso con las claves permutadas da la misma secuencia, con las coordenadas del nuevo archivo.
//
// Las coordenadas son las de gofhir (pkg/location, location_test.go TestFindUnderPrimitiveSibling): la línea y la columna
// (1-indexada, en bytes) del desplazamiento justo después del cierre de comillas de la CLAVE descartada, no del valor ni del padre (HL7 usa
// otra: informa la línea donde empieza el valor, MANIFEST.md hallazgo 2). Se fijan a mano desde la fuente:
// en la línea 6 de choiceOrderSrc, «  "effectivePeriod"» son 2 + 17 bytes y la columna es la 20.
func TestNormalizeChoiceDiscardOrderAndCoordinates(t *testing.T) {
	const choiceOrderSrc = `{
  "resourceType": "Observation",
  "status": "final",
  "code": {"text": "x"},
  "valuePeriod": {"start": "2020"},
  "effectivePeriod": {"start": "2020"},
  "effectiveDateTime": "2020",
  "component": [
    {"code": {"text": "a"}, "valuePeriod": {"start": "2020"}, "valueString": "a"},
    {"code": {"text": "b"}, "valueBoolean": true, "valueString": "b", "_valueString": {"id": "s"}}
  ],
  "valueString": "a"
}
`
	// las mismas claves en otro orden, y otras coordenadas
	const choicePermutedSrc = `{
  "valueString": "a",
  "component": [
    {"valueString": "a", "code": {"text": "a"}, "valuePeriod": {"start": "2020"}},
    {"_valueString": {"id": "s"}, "valueString": "b", "code": {"text": "b"}, "valueBoolean": true}
  ],
  "effectiveDateTime": "2020",
  "effectivePeriod": {"start": "2020"},
  "valuePeriod": {"start": "2020"},
  "code": {"text": "x"},
  "status": "final",
  "resourceType": "Observation"
}
`
	// el dueño primero, con sus claves descartadas por orden lexicográfico (effectivePeriod < valuePeriod), y después los hijos
	// por orden de clave (component[0] antes que component[1])
	for _, tt := range []struct {
		name, src string
		want      []csDiscard
	}{
		{"source order", choiceOrderSrc, []csDiscard{
			{"Observation", "effectivePeriod", 6, 20},
			{"Observation", "valuePeriod", 5, 16},
			{"Observation.component[0]", "valuePeriod", 9, 42},
			{"Observation.component[1]", "valueBoolean", 10, 43},
		}},
		{"permuted keys", choicePermutedSrc, []csDiscard{
			{"Observation", "effectivePeriod", 8, 20},
			{"Observation", "valuePeriod", 9, 16},
			{"Observation.component[0]", "valuePeriod", 4, 62},
			{"Observation.component[1]", "valueBoolean", 5, 92},
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, n := normalize(t, tt.src)
			if got := csDiscards(t, n); !slices.Equal(got, tt.want) {
				t.Errorf("discards\n got: %v\nwant: %v", got, tt.want)
			}
		})
	}
}

// Valor partido en varias líneas (split-value.json): la ubicación es la de la clave, no la línea donde empieza el valor, que es
// la que da HL7 (10:8 y 14:11 en su sonda; MANIFEST.md hallazgo 2). Aquí la clave de valuePeriod está en la línea 6 («  "valuePeriod"»,
// 2 + 13 bytes, columna 16) y su valor empieza en la 7; la de valueBoolean, en la 10 (2 + 14, columna 17) y su valor, en la 11.
func TestNormalizeChoiceDiscardSplitValue(t *testing.T) {
	_, n := normalize(t, `{
  "resourceType": "Observation",
  "status": "final",
  "code": {"text": "x"},
  "valueString": "a",
  "valuePeriod":
  {
    "start": "2020"
  },
  "valueBoolean":
    true
}
`)
	want := []csDiscard{{"Observation", "valueBoolean", 10, 17}, {"Observation", "valuePeriod", 6, 16}}
	if got := csDiscards(t, n); !slices.Equal(got, want) {
		t.Errorf("discards\n got: %v\nwant: %v", got, want)
	}
}

// Una clave y su sombra son dos descartes (valueString y _valueString), cada uno en su coordenada; los dos nombran la variante que quedó
// (obs [2], summary-hl7.txt: «Unrecognized property 'valueString'» y «'_valueString'»).
func TestNormalizeChoiceDiscardsKeyAndShadowSeparately(t *testing.T) {
	_, n := normalize(t, "{\n"+
		`  "resourceType": "Observation",`+"\n"+
		`  "status": "final",`+"\n"+
		`  "code": {"text": "x"},`+"\n"+
		`  "valueQuantity": {"value": 1},`+"\n"+
		`  "valueString": "a", "_valueString": {"id": "s"}`+"\n}\n")
	// línea 6: «  "valueString"» son 2 + 13 bytes (columna 16); «: "a", "_valueString"» sigue a 2 + 13 + 2 + 3 + 2 + 14 = 36 bytes (columna 37)
	want := []csDiscard{{"Observation", "_valueString", 6, 37}, {"Observation", "valueString", 6, 16}}
	if got := csDiscards(t, n); !slices.Equal(got, want) {
		t.Errorf("discards\n got: %v\nwant: %v", got, want)
	}
	// el mensaje nombra la clave y la variante que quedó
	for _, is := range n.Issues.Issues {
		if is.MessageID == string(issue.DiagStructureChoiceMutualExclusion) && !strings.HasSuffix(is.Diagnostics, "and 'valueQuantity' is the one read") {
			t.Errorf("message %q does not name the variant kept", is.Diagnostics)
		}
	}
}

// El dueño de un descarte bajo la sombra de un primitivo lleva el índice escrito de su ítem (plan §10.2): given[1], no given;
// el objeto envuelto, sin índice (como #237).
func TestNormalizeChoiceDiscardOwnerPaths(t *testing.T) {
	for _, tt := range []struct {
		name, src string
		want      []string
	}{
		{"under the shadow item", `{"resourceType":"Patient","name":[{"given":["A","B"],"_given":[null,{"extension":[{"url":"http://example.org/e","valueBoolean":true,"valueString":"x"}]}]}]}`,
			[]string{"Patient.name[0].given[1].extension[0]"}},
		{"under two shadow items", `{"resourceType":"Patient","name":[{"given":["A","B"],"_given":[{"extension":[{"url":"http://example.org/e","valueBoolean":true,"valueString":"x"}]},{"extension":[{"url":"http://example.org/e","valueBoolean":true,"valueString":"x"}]}]}]}`,
			[]string{"Patient.name[0].given[0].extension[0]", "Patient.name[0].given[1].extension[0]"}},
		{"wrapped component has no index", `{"resourceType":"Observation","status":"final","code":{"text":"x"},"component":{"code":{"text":"c"},"valueString":"a","valuePeriod":{"start":"2020"}}}`,
			[]string{"Observation.component"}},
		{"array item has its index", `{"resourceType":"Observation","status":"final","code":{"text":"x"},"component":[{"code":{"text":"c"},"valueString":"a"},{"code":{"text":"c"},"valueString":"a","valuePeriod":{"start":"2020"}}]}`,
			[]string{"Observation.component[1]"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, n := normalize(t, tt.src)
			var got []string
			for _, d := range csDiscards(t, n) {
				got = append(got, d.owner)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("owners %q, want %q", got, tt.want)
			}
		})
	}
}

// ValidateData sin Normalize no descarta nada: conserva el diagnóstico agregado de hoy, en el objeto, con las opciones del choice en
// orden de nombre (plan §4, §9.2).
func TestValidateDataKeepsAggregateChoiceDiagnostic(t *testing.T) {
	reg := setupTestRegistry(t)
	v := New(reg)
	sd := reg.GetByType("Observation")
	res := v.Validate([]byte(`{"resourceType":"Observation","status":"final","code":{"text":"x"},"valueString":"a","valuePeriod":{"start":"2020"}}`), sd)
	var got []string
	for _, is := range res.Issues {
		if is.MessageID == string(issue.DiagStructureChoiceMutualExclusion) {
			got = append(got, strings.Join(is.Expression, ",")+": "+is.Diagnostics)
		}
	}
	want := []string{"Observation: Only one variant of choice type 'value[x]' is allowed, but found: valuePeriod, valueString"}
	if !slices.Equal(got, want) {
		t.Errorf("aggregate diagnostic %q, want %q", got, want)
	}
}

// API deprecada (plan §4): HadContent y ContentJudged dan lo mismo que en main, medido ahí
// (docs/plans/evidence/2026-12-10-ele1-unknown-only/v4/probes-codex-r3/legacy.log y legacy_test.go.txt). Una perdedora vacía
// marca a su dueño aunque se quite; el reemplazo de ADR-005 en un arreglo lo marca; el singleton envuelto, no.
func TestNormalizeLegacyContentMethods(t *testing.T) {
	for _, tt := range []struct {
		src                string
		hadContent, judged bool
	}{
		// legacy.log: «{"resourceType":"Observation","valueString":"ok","valuePeriod":{}} -> owner HadContent=true, ContentJudged=true»
		{`{"resourceType":"Observation","valueString":"ok","valuePeriod":{}}`, true, true},
		// legacy.log: contained [ {"id":"bad"} ] -> HadContent=true, ContentJudged=true
		{`{"resourceType":"Patient","contained":[{"id":"bad"}]}`, true, true},
		// legacy.log: contained {"id":"bad"} (singleton envuelto) -> HadContent=false, ContentJudged=false
		{`{"resourceType":"Patient","contained":{"id":"bad"}}`, false, false},
		// Perdedoras bien formadas: en main no hay edición ni objeto vacío, así que el dueño no queda marcado (medido en main,
		// d3a6530f, evidence/2026-12-20-choice-variant-selection/step7/legacy-wellformed-main.txt). Descartarlas no lo marca.
		{`{"resourceType":"Observation","valueString":"ok","valueBoolean":true}`, false, false},
		{`{"resourceType":"Observation","valueString":"ok","valuePeriod":{"start":"2020"}}`, false, false},
	} {
		t.Run(tt.src, func(t *testing.T) {
			data, n := normalize(t, tt.src)
			if got := n.HadContent(data); got != tt.hadContent {
				t.Errorf("HadContent(owner) = %v, want %v", got, tt.hadContent)
			}
			if got := n.ContentJudged(data); got != tt.judged {
				t.Errorf("ContentJudged(owner) = %v, want %v", got, tt.judged)
			}
		})
	}
}

// pReorder es p-reorder de docs/plans/evidence/2026-12-20-choice-variant-selection/manifest/pkg-*: un perfil que reordena los
// tipos de Observation.component.value[x] (Period antes que string). HL7 7.0.8 elige por los tipos de la base y descarta
// valuePeriod en los dos órdenes del JSON (summary-hl7.txt, in-profiled/reorder.json, R4, R4B y R5).
const pReorder = `{
  "resourceType": "StructureDefinition",
  "id": "p-reorder",
  "url": "http://example.org/fhir/StructureDefinition/p-reorder",
  "name": "Preorder",
  "status": "active",
  "fhirVersion": "%s",
  "kind": "resource",
  "abstract": false,
  "type": "Observation",
  "baseDefinition": "http://hl7.org/fhir/StructureDefinition/Observation",
  "derivation": "constraint",
  "differential": {"element": [
    {"id": "Observation", "path": "Observation"},
    {"id": "Observation.component.value[x]", "path": "Observation.component.value[x]",
     "type": [{"code": "Period"}, {"code": "string"}]}
  ]}
}`

// Normalize llamado directo con el perfil (API exportada) elige por los tipos de la base y no por los del perfil: el nodo
// del perfil de component.value[x] lista Period antes que string, y aun así sobrevive valueString, en el mapa y en los bytes.
func TestNormalizeChoiceUsesBaseTypesWithAProfile(t *testing.T) {
	for _, version := range []string{"4.0.1", "4.3.0", "5.0.0"} {
		t.Run(version, func(t *testing.T) {
			reg := testfhir.Registry(t, version)
			pkg, err := loader.NewLoader("").LoadFromResources([][]byte{[]byte(fmt.Sprintf(pReorder, version))})
			if err != nil {
				t.Fatal(err)
			}
			if err := reg.LoadFromPackages([]*loader.Package{pkg}); err != nil {
				t.Fatal(err)
			}
			sd := reg.GetByURL("http://example.org/fhir/StructureDefinition/p-reorder")
			if err := reg.EnsureSnapshot(context.Background(), sd); err != nil {
				t.Fatal(err)
			}
			const src = `{"resourceType":"Observation","status":"final","code":{"text":"t"},"component":[` +
				`{"code":{"text":"t"},"valueString":"a","valuePeriod":{"start":"2020-01-01"}},` +
				`{"code":{"text":"t"},"valuePeriod":{"start":"2020-01-01"},"valueString":"a"}]}`
			var data map[string]any
			if err := json.Unmarshal([]byte(src), &data); err != nil {
				t.Fatal(err)
			}
			n := New(reg).Normalize(data, []byte(src), sd)
			twin := csTwin(t, n)
			for i := range 2 {
				want := []string{"code", "valueString"}
				if got := csKeys(csObject(data, "component", i)); !slices.Equal(got, want) {
					t.Errorf("component[%d] keys in the parsed map %q, want %q", i, got, want)
				}
				if got := csKeys(csObject(twin, "component", i)); !slices.Equal(got, want) {
					t.Errorf("component[%d] keys in the returned bytes %q, want %q", i, got, want)
				}
			}
		})
	}
}
