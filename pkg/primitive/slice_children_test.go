package primitive

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/internal/testfhir"
)

// Un perfil divide Questionnaire.item.item, cuyo contenido es el de Questionnaire.item (contentReference), y su
// snapshot trae solo algunos hijos del slice: los valores de todo ítem se comprueban igual, dentro y fuera de él.
// Los resultados son los del validador HL7 7.0.10 (docs/plans/evidence/2026-12-28-primitive-slice-children) (#276).
func TestSliceChildrenAreNotItsSiblings(t *testing.T) {
	const badLength = "TYPE_INVALID_FORMAT Questionnaire.item[0].item[0].maxLength"
	for _, version := range []string{"4.0.1", "4.3.0", "5.0.0"} {
		reg := testfhir.Registry(t, version)
		raw, err := json.Marshal(reg.GetByType("Questionnaire"))
		if err != nil {
			t.Fatal(err)
		}
		// profile es Questionnaire con el slice s de item.item y, bajo él, los hijos children.
		profile := func(name string, children ...map[string]any) map[string]any {
			var def map[string]any
			if err := json.Unmarshal(raw, &def); err != nil {
				t.Fatal(err)
			}
			snapshot, ok := def["snapshot"].(map[string]any)
			if !ok {
				t.Fatal("no snapshot")
			}
			elements, ok := snapshot["element"].([]any)
			if !ok {
				t.Fatal("no elements")
			}
			at := slices.IndexFunc(elements, func(e any) bool {
				m, ok := e.(map[string]any)
				return ok && m["id"] == "Questionnaire.item.item"
			})
			slice := elementJSON("Questionnaire.item.item", "BackboneElement")
			slice["id"], slice["sliceName"], slice["max"] = "Questionnaire.item.item:s", "s", "*"
			slice["base"] = map[string]any{"path": "Questionnaire.item.item", "min": 0, "max": "*"}
			added := make([]any, 1, 1+len(children))
			added[0] = slice
			for _, c := range children {
				added = append(added, c)
			}
			snapshot["element"] = slices.Insert(elements, at+1, added...)
			def["url"], def["name"], def["derivation"] = defBase+name, name, "constraint"
			return def
		}
		under := func(name, code string) map[string]any {
			e := elementJSON("Questionnaire.item.item."+name, code)
			e["id"] = "Questionnaire.item.item:s." + name
			if name == "linkId" {
				e["min"], e["fixedString"] = 1, "S"
			}
			return e
		}
		loadDefinitions(t, reg, profile("linkid", under("linkId", "string")),
			profile("nested", under("linkId", "string"), under("item", "BackboneElement")), profile("childless"))
		v := New(reg)
		for _, name := range []string{"linkid", "nested", "childless"} {
			for _, tt := range []struct {
				name, item string
				want       []string
			}{
				{"other", `{"linkId":"9","maxLength":1.5}`, []string{badLength}},
				{"other valid", `{"linkId":"9","maxLength":1}`, nil},
				{"in the slice", `{"linkId":"S","maxLength":1.5}`, []string{badLength}},
				{"below another", `{"linkId":"9","item":[{"linkId":"10","maxLength":1.5}]}`, []string{"TYPE_INVALID_FORMAT Questionnaire.item[0].item[0].item[0].maxLength"}},
			} {
				t.Run(version+"/"+name+"/"+tt.name, func(t *testing.T) {
					var data map[string]any
					if err := json.Unmarshal([]byte(`{"resourceType":"Questionnaire","status":"draft","item":[{"linkId":"1","item":[`+tt.item+`]}]}`), &data); err != nil {
						t.Fatal(err)
					}
					issues := v.ValidateData(data, reg.GetByURL(defBase+name)).Issues
					got := make([]string, 0, len(issues))
					for _, i := range issues {
						got = append(got, i.MessageID+" "+strings.Join(i.Expression, ","))
					}
					if !slices.Equal(got, tt.want) {
						t.Errorf("got %q, want %q", got, tt.want)
					}
				})
			}
		}
	}
}

// Los elementos que siguen a un slice, y los hijos que el snapshot desenrolla bajo una contentReference, se indexan
// igual (elementdefinition.html#ElementDefinition.contentReference; profiling.html#slicing).
func TestSliceIndexKeepsTheOtherElements(t *testing.T) {
	reg := testfhir.Registry(t, "4.0.1")
	under := func(id, path, code string) map[string]any {
		e := elementJSON(path, code)
		e["id"] = id
		return e
	}
	ref := func(path string) map[string]any {
		e := elementJSON(path, "")
		e["contentReference"] = "#Patient.part"
		return e
	}
	slice := under("Patient.part:s", "Patient.part", "BackboneElement")
	slice["sliceName"] = "s"
	loadDefinitions(t, reg, definitionJSON(defBase+"after", "1", "Patient", "constraint", "http://hl7.org/fhir/StructureDefinition/Patient",
		elementJSON("Patient", ""), elementJSON("Patient.part", "BackboneElement"), elementJSON("Patient.part.count", "integer"),
		slice, under("Patient.part:s.count", "Patient.part.count", "integer"),
		ref("Patient.copy"), ref("Patient.unrolled"), elementJSON("Patient.unrolled.own", "integer"), elementJSON("Patient.after", "integer")))
	got := primitiveErrors(t, New(reg), reg.GetByURL(defBase+"after"),
		`{"resourceType":"Patient","part":{"count":1.5},"copy":{"count":1.5},"unrolled":{"own":1.5},"after":1.5}`)
	if want := []string{"Patient.after", "Patient.copy.count", "Patient.part.count", "Patient.unrolled.own"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
