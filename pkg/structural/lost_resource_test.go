package structural

import "testing"

// Plan docs/plans/2026-11-29-invalid-resource-2b.md §2.1: Normalize registra de dónde quita un objeto que no es un
// recurso, con el tipo que declara la posición (ElementDefinition.type.code), para que siga siendo un destino de
// referencia. Lo registra en los tres sitios donde lo quita, no en el arreglo escrito para un elemento que no se
// repite (un error de forma) ni con un recurso válido.
func TestLostResource(t *testing.T) {
	entry := func(data map[string]any) map[string]any {
		return data["entry"].([]any)[0].(map[string]any)
	}
	tests := []struct {
		name   string
		src    string
		holder func(data map[string]any) map[string]any
		key    string
		want   bool
	}{
		// El ítem de un arreglo (dropResource)
		{"array item", `{"resourceType":"Patient","contained":[{"id":"x"}]}`,
			func(d map[string]any) map[string]any { return d }, "contained", true},
		{"array item of a resource written with a wrong type", `{"resourceType":"Patient","contained":[{"resourceType":7}]}`,
			func(d map[string]any) map[string]any { return d }, "contained", true},
		{"array item of an unknown resource type", `{"resourceType":"Patient","contained":[{"resourceType":"Foo"}]}`,
			func(d map[string]any) map[string]any { return d }, "contained", true},
		// El elemento que se repite, escrito como objeto (shape.go:105)
		{"repeating element written as an object", `{"resourceType":"Patient","contained":{"id":"x"}}`,
			func(d map[string]any) map[string]any { return d }, "contained", true},
		// El elemento que no se repite (shape.go:127)
		{"non-repeating element", `{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"urn:uuid:1d7b8a2e-0000-4000-8000-000000000001","resource":{"id":"x"}}]}`,
			entry, "resource", true},
		{"non-repeating element, numeric resourceType", `{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"urn:uuid:1d7b8a2e-0000-4000-8000-000000000001","resource":{"resourceType":5}}]}`,
			entry, "resource", true},
		// No es un recurso roto quitado
		{"array for a non-repeating element", `{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"urn:uuid:1d7b8a2e-0000-4000-8000-000000000001","resource":[{"id":"x"}]}]}`,
			entry, "resource", false},
		{"valid resource", `{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"urn:uuid:1d7b8a2e-0000-4000-8000-000000000001","resource":{"resourceType":"Organization","id":"o"}}]}`,
			entry, "resource", false},
		{"valid contained resource", `{"resourceType":"Patient","contained":[{"resourceType":"Organization","id":"o"}]}`,
			func(d map[string]any) map[string]any { return d }, "contained", false},
		// El objeto vacío no se quita: sigue en la instancia, y lo reconoce el clasificador
		{"empty object is kept, not lost", `{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"urn:uuid:1d7b8a2e-0000-4000-8000-000000000001","resource":{}}]}`,
			entry, "resource", false},
		{"entry without a resource", `{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"urn:uuid:1d7b8a2e-0000-4000-8000-000000000001"}]}`,
			entry, "resource", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := parse(t, tt.src)
			holder := tt.holder(data) // antes de normalizar: la identidad del objeto que la tiene
			n := New(setupTestRegistry(t)).Normalize(data, []byte(tt.src), setupTestRegistry(t).GetByType(data["resourceType"].(string)))
			typeName, ok := n.LostResource(holder, tt.key)
			if ok != tt.want {
				t.Fatalf("LostResource = %q, %v; want ok %v", typeName, ok, tt.want)
			}
			if ok && typeName != "Resource" {
				t.Errorf("declared type %q, want the type the position declares (Resource)", typeName)
			}
		})
	}
}

// Otra posición, otro objeto, otra clave: nada se confunde.
func TestLostResourceByHolderAndKey(t *testing.T) {
	src := `{"resourceType":"Bundle","type":"collection","entry":[
		{"fullUrl":"urn:uuid:1d7b8a2e-0000-4000-8000-000000000001","resource":{"id":"x"}},
		{"fullUrl":"urn:uuid:1d7b8a2e-0000-4000-8000-000000000002","resource":{"resourceType":"Organization","id":"o"}}]}`
	data := parse(t, src)
	entries := data["entry"].([]any)
	reg := setupTestRegistry(t)
	n := New(reg).Normalize(data, []byte(src), reg.GetByType("Bundle"))
	if _, ok := n.LostResource(entries[0].(map[string]any), "resource"); !ok {
		t.Error("the first entry's resource was lost")
	}
	if _, ok := n.LostResource(entries[1].(map[string]any), "resource"); ok {
		t.Error("the second entry's resource is valid")
	}
	if _, ok := n.LostResource(entries[0].(map[string]any), "request"); ok {
		t.Error("another key of the same holder")
	}
	if _, ok := n.LostResource(nil, "resource"); ok {
		t.Error("nil holder")
	}
	var none *Normalized
	if _, ok := none.LostResource(entries[0].(map[string]any), "resource"); ok {
		t.Error("nil Normalized")
	}
}
