package registry

import "testing"

// choiceBases no guarda nada de una definición que el registro no devuelve (plan 2026-12-27-caches-by-definition).
func TestChoiceBaseNotKeptForACallersDefinition(t *testing.T) {
	element := ElementDefinition{ID: "Thing.value[x]", Path: "Thing.value[x]", Type: []Type{{Code: "string"}}}
	own := &StructureDefinition{URL: "http://example.org/StructureDefinition/Thing", Type: "Thing", Snapshot: &Snapshot{
		Element: []ElementDefinition{{ID: "Thing", Path: "Thing"}, element},
	}}
	r := New()
	node := own.Tree().ByID(element.ID)
	if got := r.ChoiceType(node, "valueString"); got != "string" {
		t.Errorf("ChoiceType(valueString) = %q, want string", got)
	}
	kept := 0
	r.choiceBases.Range(func(_, _ any) bool { kept++; return true })
	if kept != 0 {
		t.Errorf("choiceBases holds %d entries, want 0", kept)
	}
}
