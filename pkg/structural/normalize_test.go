package structural

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
)

// normalize parses src and normalizes it as a resource of its type.
func normalize(t *testing.T, src string) (map[string]any, *Normalized) {
	t.Helper()
	reg := setupTestRegistry(t)
	var data map[string]any
	if err := json.Unmarshal([]byte(src), &data); err != nil {
		t.Fatal(err)
	}
	rt, _ := data["resourceType"].(string)
	sd := reg.GetByType(rt)
	if sd == nil {
		t.Fatalf("no definition of %s", rt)
	}
	return data, New(reg).Normalize(data, []byte(src), sd)
}

// The resource is left as HL7's parser leaves it, and a path in it is named as the source writes
// it: the items after the dropped ones renumbered back, the one item of a single value written where
// an array goes without an index, a primitive's "_key" items dropped with their values.
func TestNormalizeWritten(t *testing.T) {
	data, n := normalize(t, `{"resourceType":"Bundle","type":"collection","entry":{"resource":{
		"resourceType":"Patient",
		"telecom":[5,{"value":"a"},"x",{"value":"b"}],
		"name":[{"given":["a",{},"b","c"],"_given":[null,null,7,{"id":"g"}]}]}}}`)
	shapes := make([]string, 0, len(n.Issues.Issues))
	for _, is := range n.Issues.Issues {
		shapes = append(shapes, is.MessageID+" @ "+strings.Join(is.Expression, ","))
	}
	slices.Sort(shapes)
	if want := []string{
		"STRUCTURE_ARRAY_EXPECTED @ Bundle.entry",
		"STRUCTURE_OBJECT_EXPECTED @ Bundle.entry.resource.name[0].given",
		"STRUCTURE_OBJECT_EXPECTED @ Bundle.entry.resource.telecom[0]",
		"STRUCTURE_OBJECT_EXPECTED @ Bundle.entry.resource.telecom[2]",
		"STRUCTURE_VALUE_EXPECTED @ Bundle.entry.resource.name[0].given",
	}; !slices.Equal(shapes, want) {
		t.Errorf("issues %q, want %q", shapes, want)
	}

	patient := data["entry"].([]any)[0].(map[string]any)["resource"].(map[string]any)
	name := patient["name"].([]any)[0].(map[string]any)
	if got := name["given"]; !slices.Equal(got.([]any), []any{"a", "c"}) {
		t.Errorf("given %v, want [a c]", got)
	}
	if got := name["_given"].([]any); len(got) != 2 || got[0] != nil {
		t.Errorf("_given %v, want [null {id:g}]", got)
	}
	if got := patient["telecom"].([]any); len(got) != 2 {
		t.Errorf("telecom %v, want its two objects", got)
	}

	for path, want := range map[string]string{
		"Bundle.entry[0].resource.telecom[0]":        "Bundle.entry.resource.telecom[1]",
		"Bundle.entry[0].resource.telecom[1].value":  "Bundle.entry.resource.telecom[3].value",
		"Bundle.entry[0].resource.name[0].given[1]":  "Bundle.entry.resource.name[0].given[3]",
		"Bundle.entry[0].resource.name[0]._given[1]": "Bundle.entry.resource.name[0]._given[3]",
		"Bundle.type": "Bundle.type",
	} {
		if got := n.Written(path); got != want {
			t.Errorf("Written(%s) = %s, want %s", path, got, want)
		}
	}
}

// The JSON of the resource as left spells its numbers as the source does: a decimal's precision is
// its value's.
func TestNormalizeRawKeepsNumbers(t *testing.T) {
	_, n := normalize(t, `{"resourceType":"Observation","status":"final","code":{"text":"x"},
		"valueQuantity":{"value":1.50,"unit":"mg"},"component":[5]}`)
	if !strings.Contains(string(n.Raw), `"value":1.50`) {
		t.Errorf("raw %s does not keep 1.50", n.Raw)
	}
	if strings.Contains(string(n.Raw), "component") {
		t.Errorf("raw %s keeps the array its only item was dropped from", n.Raw)
	}
}

// coercedAt dice si Normalize marcó como coaccionado el valor de key, en el índice index de su arreglo (-1 si no lo
// es), del objeto que tiene el valor: root["name"][0] si path es "name".
func coercedAt(t *testing.T, data map[string]any, n *Normalized, path, key string, index int) bool {
	t.Helper()
	obj := data
	if path != "" {
		items, ok := data[path].([]any)
		if !ok || len(items) == 0 {
			t.Fatalf("%s is not an array with items: %v", path, data[path])
		}
		obj, _ = items[0].(map[string]any)
	}
	return n.Coerced(obj, key, index)
}

// Plan §8.1 y §9.2: la marca de coerción es el índice que el valor tiene en la instancia ya editada, no el escrito: los
// ítems quitados antes lo desplazan, y la coerción de un ítem que otra propiedad quita no deja valor ni marca. Esperados
// del plan (HL7 7.0.8 da el mismo recorrido en probes2 pos-array-bad-x y pos-array-bad-x-2, a nivel de issues).
func TestNormalizeWrongJSONTypeMarksTheFinalIndex(t *testing.T) {
	for _, tt := range []struct {
		name, src string
		given     []string // los valores que quedan en given, ya editados
		marked    []int    // los índices de given marcados como coaccionados
	}{
		{"no removed item", `{"resourceType":"Patient","name":[{"given":[42,"b",7]}]}`, []string{"42", "b", "7"}, []int{0, 2}},
		{"an item removed before", `{"resourceType":"Patient","name":[{"given":["head",42],"_given":[7,null]}]}`, []string{"42"}, []int{0}},
		{"the item removed is the one coerced", `{"resourceType":"Patient","name":[{"given":[42,"tail"],"_given":[7,null]}]}`, []string{"tail"}, nil},
		{"an item removed after", `{"resourceType":"Patient","name":[{"given":[42,"b"],"_given":[null,7]}]}`, []string{"42"}, []int{0}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			data, n := normalize(t, tt.src)
			given, _ := data["name"].([]any)[0].(map[string]any)["given"].([]any)
			got := make([]string, len(given))
			for i, g := range given {
				got[i], _ = g.(string)
			}
			if !slices.Equal(got, tt.given) {
				t.Fatalf("given is %q, want %q", got, tt.given)
			}
			for i := -1; i < 4; i++ {
				if want, got := slices.Contains(tt.marked, i), coercedAt(t, data, n, "name", "given", i); got != want {
					t.Errorf("Coerced(given, %d) = %v, want %v", i, got, want)
				}
			}
		})
	}
	// Un valor que no es un arreglo: el índice -1, y ninguno más
	data, n := normalize(t, `{"resourceType":"Patient","active":"true"}`)
	if !coercedAt(t, data, n, "", "active", -1) || coercedAt(t, data, n, "", "active", 0) {
		t.Errorf("the single value is not marked at index -1 only")
	}
}

// Plan §8.1: si apply falla (la fuente no es la de los datos), no hay coerción, ni marca, ni error de tipo: los datos
// quedan como se escribieron y la fase de primitivos informa el tipo, como sin Normalize.
func TestNormalizeWrongJSONTypeWhenEditsFail(t *testing.T) {
	reg := setupTestRegistry(t)
	data := parse(t, `{"resourceType":"Patient","active":"true","name":[{"family":42}]}`)
	n := New(reg).Normalize(data, []byte(`not json`), reg.GetByType("Patient"))
	if len(n.Issues.Issues) != 0 {
		t.Errorf("Normalize reported %v", n.Issues.Issues)
	}
	name, _ := data["name"].([]any)[0].(map[string]any)
	if data["active"] != "true" || name["family"] != float64(42) {
		t.Errorf("data was edited: active %v, family %v", data["active"], name["family"])
	}
	if n.Coerced(data, "active", -1) || n.Coerced(name, "family", -1) {
		t.Error("a position is marked as coerced")
	}
}

// Plan §12 (R1-1) y §9.2: un borrado prevalece también sobre lo que cuelga del valor borrado. El objeto donde va un
// valor simple se quita con su "_x", y un valor de otro tipo JSON dentro de ese "_x" no deja ni error de tipo ni marca.
// Esperado de HL7 7.0.8 (review-r1/hl7-summary.txt, dropped-companion, R4, R4B y R5): solo el error de forma de
// Patient.birthDate. La variante en arreglo no tiene corrida de HL7: se apoya en la misma regla.
func TestNormalizeWrongJSONTypeDroppedAncestor(t *testing.T) {
	for _, tt := range []struct {
		name, src string
		wantGiven int // los ítems que quedan en given
	}{
		{"single value", `{"resourceType":"Patient","birthDate":{},"_birthDate":{"extension":[{"url":"http://example.org/x","valueString":42}]}}`, -1},
		// HL7 7.0.8, R4, R4B y R5 (evidence/…/review-r2/hl7-summary.txt): solo el objeto en given, sin error de tipo
		// en el descendiente borrado.
		{"array item", `{"resourceType":"Patient","name":[{"given":[{}],"_given":[{"extension":[{"url":"http://example.org/x","valueString":42}]}]}]}`, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			data, n := normalize(t, tt.src)
			if len(n.coerced) != 0 {
				t.Errorf("a coercion mark survives: %v", n.coerced)
			}
			for _, is := range n.Issues.Issues {
				if is.MessageID == string(issue.DiagTypeWrongJSONType) {
					t.Errorf("the dropped descendant is reported: %+v", is)
				}
			}
			if tt.wantGiven >= 0 {
				name := data["name"].([]any)[0].(map[string]any)
				if given, _ := name["given"].([]any); len(given) != tt.wantGiven {
					t.Errorf("given has %d items, want %d: %v", len(given), tt.wantGiven, given)
				}
			}
		})
	}
}

// BenchmarkNormalizeWrongJSONTypeManyDrops mide Normalize en un Bundle con un primitivo de otro tipo JSON y muchos
// ítems borrados: el recorrido de alcanzabilidad y el índice final de las coerciones deben ser lineales.
func BenchmarkNormalizeWrongJSONTypeManyDrops(b *testing.B) {
	reg := setupTestRegistry(b)
	v := New(reg)
	sd := reg.GetByType("Bundle")
	for _, n := range []int{10000, 50000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			entries := make([]any, n)
			for i := range entries {
				if i%2 == 0 {
					entries[i] = float64(42) // un escalar donde va un objeto: se borra
				} else {
					entries[i] = map[string]any{"resource": map[string]any{"resourceType": "Patient", "id": "x"}}
				}
			}
			src, err := json.Marshal(map[string]any{"resourceType": "Bundle", "type": float64(42), "entry": entries})
			if err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				var data map[string]any
				if err := json.Unmarshal(src, &data); err != nil {
					b.Fatal(err)
				}
				b.StartTimer()
				v.Normalize(data, src, sd)
			}
		})
	}
}
