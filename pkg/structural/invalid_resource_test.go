package structural

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
)

func countOf(n *Normalized, id issue.DiagnosticID, path string) int {
	c := 0
	for _, is := range n.Issues.Issues {
		if is.MessageID == string(id) && strings.Join(is.Expression, ",") == path {
			c++
		}
	}
	return c
}

// Un objeto sin recurso en una posición de recurso se quita de los datos y de Raw, se informa una
// vez en su ruta escrita, y los ítems que siguen conservan el índice escrito en la salida.
func TestNormalizeDropsNonResources(t *testing.T) {
	src := `{"resourceType":"Patient","contained":[
		{"resourceType":"Organization","id":"a"},
		{"id":"x"},
		{"resourceType":7},
		{"resourceType":""},
		{"resourceType":"Foo"},
		{"resourceType":"HumanName"},
		{"resourceType":"Organization","id":"b"}],
		"name":[5,{"family":"f"}]}`
	data, n := normalize(t, src)
	contained := data["contained"].([]any)
	if len(contained) != 3 {
		t.Fatalf("contained has %d items, want 3 (Organization, HumanName, Organization)", len(contained))
	}
	var raw map[string]any
	if err := json.Unmarshal(n.Raw, &raw); err != nil {
		t.Fatal(err)
	}
	if got := len(raw["contained"].([]any)); got != 3 {
		t.Errorf("Raw holds %d contained, want 3: %s", got, n.Raw)
	}
	for _, bad := range []string{`"id":"x"`, `"resourceType":7`, `"resourceType":""`, `"Foo"`} {
		if strings.Contains(string(n.Raw), bad) {
			t.Errorf("Raw still holds %s", bad)
		}
	}
	for path, id := range map[string]issue.DiagnosticID{
		"Patient.contained[1]": issue.DiagStructureNoResourceType,
		"Patient.contained[2]": issue.DiagStructureResourceTypeWrongJSONType,
		"Patient.contained[3]": issue.DiagStructureNoResourceType, // "" no es un nombre
		"Patient.contained[4]": issue.DiagStructureUnknownResource,
	} {
		if c := countOf(n, id, path); c != 1 {
			t.Errorf("%s at %s reported %d times, want 1 (issues %v)", id, path, c, n.Issues.Issues)
		}
	}
	if countOf(n, issue.DiagStructureUnknownResource, "Patient.contained[5]") != 0 {
		t.Error("HumanName is a known name: it is not dropped")
	}

	// los ítems que siguen a los recursos quitados conservan su índice escrito; un valor mal escrito renumera
	for path, want := range map[string]string{
		"Patient.contained[0]":     "Patient.contained[0]",
		"Patient.contained[1].id":  "Patient.contained[5].id",
		"Patient.contained[2].id":  "Patient.contained[6].id",
		"Patient.name[0].family":   "Patient.name[0].family",
		"Patient.name[0]":          "Patient.name[0]",
		"Patient.contained[2]":     "Patient.contained[6]",
		"Patient.name[0].given[1]": "Patient.name[0].given[1]",
		// el prefijo de instancia de un fragmento de FHIRPath se traduce, y el resto queda igual (code review R2)
		"Patient.contained[1].where(id='a')": "Patient.contained[5].where(id='a')",
	} {
		if got := n.WrittenResources(path); got != want {
			t.Errorf("WrittenResources(%s) = %s, want %s", path, got, want)
		}
	}
	// la ubicación usa la ruta escrita completa: ahí también cuenta la eliminación común
	if got := n.Written("Patient.name[0].family"); got != "Patient.name[1].family" {
		t.Errorf("Written(name) = %s", got)
	}
	// una ruta que no es de la instancia vuelve sin cambios
	for _, p := range []string{"Patient.contained.where(id='a')", "Patient.name.ofType(x)", "Bundle.entry:x", "", "Patient.contained[x]"} {
		if got := n.WrittenResources(p); got != p {
			t.Errorf("WrittenResources(%q) = %q, want it unchanged", p, got)
		}
	}
}

// El objeto roto de un elemento simple se quita sin dejar nada, y el suelto donde va el arreglo
// también; el informe de «must be a JSON array» se conserva.
func TestNormalizeDropsSingletonNonResource(t *testing.T) {
	data, n := normalize(t, `{"resourceType":"Bundle","type":"collection",
		"entry":[{"resource":{"id":"x"}},{"resource":{"resourceType":"Patient"}}]}`)
	entries := data["entry"].([]any)
	if _, has := entries[0].(map[string]any)["resource"]; has {
		t.Error("the broken resource was not dropped")
	}
	if _, has := entries[1].(map[string]any)["resource"]; !has {
		t.Error("the valid resource was dropped")
	}
	if countOf(n, issue.DiagStructureNoResourceType, "Bundle.entry[0].resource") != 1 {
		t.Errorf("issues %v", n.Issues.Issues)
	}

	data, n = normalize(t, `{"resourceType":"Patient","contained":{"id":"x"}}`)
	if _, has := data["contained"]; has {
		t.Error("the singleton broken contained was left")
	}
	if countOf(n, issue.DiagStructureArrayExpected, "Patient.contained") != 1 ||
		countOf(n, issue.DiagStructureNoResourceType, "Patient.contained") != 1 {
		t.Errorf("issues %v", n.Issues.Issues)
	}
	if strings.Contains(string(n.Raw), `"contained"`) {
		t.Errorf("Raw holds it: %s", n.Raw)
	}
}

// Si las ediciones no se pueden aplicar (la fuente no es la de los datos), los datos quedan como se
// escribieron, Normalize no informa el recurso roto y la fase estructural lo informa, una vez.
func TestNormalizeNonResourceWhenEditsFail(t *testing.T) {
	reg := setupTestRegistry(t)
	data := parse(t, `{"resourceType":"Patient","contained":[{"id":"x"}]}`)
	v := New(reg)
	n := v.Normalize(data, []byte(`not json`), reg.GetByType("Patient"))
	if got := len(data["contained"].([]any)); got != 1 {
		t.Errorf("data was edited: %d contained", got)
	}
	if len(n.Issues.Issues) != 0 {
		t.Errorf("Normalize reported %v", n.Issues.Issues)
	}
	res := v.ValidateData(data, reg.GetByType("Patient"))
	c := 0
	for _, is := range res.Issues {
		if is.MessageID == string(issue.DiagStructureNoResourceType) && slices.Equal(is.Expression, []string{"Patient.contained[0]"}) {
			c++
		}
	}
	if c != 1 {
		t.Errorf("structural phase reported it %d times: %v", c, res.Issues)
	}
}
