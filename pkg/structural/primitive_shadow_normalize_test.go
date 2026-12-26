package structural

import (
	"encoding/json"
	"strings"
	"sync"
	"testing"

	"github.com/gofhir/validator/v2/pkg/loader"
	"github.com/gofhir/validator/v2/pkg/registry"
)

// Plan: docs/plans/2026-12-25-primitive-shadow-system-types.md §2.4 y §7.3, issue #244.
//
// «Normalize» conserva lo que la especificación no permite y «Validate» lo informa: la sombra «_id» o «_url» de un
// elemento de tipo System.* (json.html#primitive) sigue en el modelo cuando es válida y cuando es la de un elemento
// representado como atributo XML (element.html#id; ElementDefinition.representation): el valor no se quita.
// «_x: null» sí quita el valor y su sombra, como en toda sombra: HL7 7.0.10 da el mismo error en la misma ruta
// (§6.1.3, evidence/2026-12-25-shadow/round2/r2).

var (
	pssRegMu sync.Mutex
	pssRegs  = map[string]*registry.Registry{}
)

// pssRegistry es el registro de cada versión, cargado una vez.
func pssRegistry(t testing.TB, version string) *registry.Registry {
	t.Helper()
	pssRegMu.Lock()
	defer pssRegMu.Unlock()
	if reg := pssRegs[version]; reg != nil {
		return reg
	}
	packages, err := loader.NewLoader("").LoadVersion(version)
	if err != nil {
		t.Skipf("cannot load FHIR %s packages: %v", version, err)
	}
	reg := registry.New()
	if err := reg.LoadFromPackages(packages); err != nil {
		t.Skipf("cannot load FHIR %s packages: %v", version, err)
	}
	pssRegs[version] = reg
	return reg
}

func pssNormalize(t *testing.T, version, src string) (map[string]any, *Normalized) {
	t.Helper()
	reg := pssRegistry(t, version)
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

func TestNormalizeKeepsTheShadowOfASystemTypedElement(t *testing.T) {
	const dar = `{"extension":[{"url":"http://hl7.org/fhir/StructureDefinition/data-absent-reason","valueCode":"unknown"}]}`
	for _, version := range []string{"4.0.1", "4.3.0", "5.0.0"} {
		for _, tt := range []struct {
			name, src string
			// keeps son los lugares donde la sombra debe quedar: «propiedad.índice.propiedad…» desde la raíz.
			keeps []string
		}{
			// Resource.id: json.html#primitive, sin restricción en ninguna versión.
			{"Resource.id", `{"resourceType":"Patient","id":"p1","_id":` + dar + `}`, []string{"_id"}},
			{"Resource.id without a value", `{"resourceType":"Patient","_id":` + dar + `}`, []string{"_id"}},
			// Elemento representado como atributo XML (element.html#id): se informa y no se quita.
			{"Element.id of a data type", `{"resourceType":"Patient","name":[{"id":"n1","_id":` + dar + `,"family":"F"}]}`, []string{"name.0._id"}},
			{"Element.id of a backbone", `{"resourceType":"Patient","contact":[{"id":"c1","_id":` + dar + `,"gender":"male"}]}`, []string{"contact.0._id"}},
			{"Element.id of an extension", `{"resourceType":"Patient","extension":[{"id":"e1","_id":` + dar +
				`,"url":"http://hl7.org/fhir/StructureDefinition/patient-birthPlace","valueAddress":{"city":"X"}}]}`, []string{"extension.0._id"}},
			{"Extension.url", `{"resourceType":"Patient","extension":[{"url":"http://hl7.org/fhir/StructureDefinition/patient-birthPlace","_url":` + dar +
				`,"valueAddress":{"city":"X"}}]}`, []string{"extension.0._url"}},
			{"Element.id of a shadow", `{"resourceType":"Patient","active":true,"_active":{"id":"a1","_id":` + dar + `}}`, []string{"_active._id"}},
			{"Element.id of an item of an array shadow", `{"resourceType":"Patient","name":[{"given":["a","b"],"_given":[null,{"_id":` + dar + `}]}]}`, []string{"name.0._given.1._id"}},
			// Un «_id» con solo «id» y uno con una propiedad desconocida tampoco se quitan.
			{"_id with only an id", `{"resourceType":"Patient","id":"p1","_id":{"id":"i1"}}`, []string{"_id"}},
			{"Resource.id of a contained resource", `{"resourceType":"Patient","contained":[{"resourceType":"Basic","id":"b1","_id":` + dar +
				`,"code":{"text":"t"}}],"link":[{"other":{"reference":"#b1"},"type":"seealso"}]}`, []string{"contained.0._id"}},
		} {
			t.Run(version+"/"+tt.name, func(t *testing.T) {
				data, n := pssNormalize(t, version, tt.src)
				for _, path := range tt.keeps {
					if !pssHas(data, strings.Split(path, ".")) {
						t.Errorf("%s was dropped from the model: %v", path, data)
					}
				}
				if !strings.Contains(string(n.Raw), `"_`) {
					t.Errorf("the JSON as left lost every shadow: %s", n.Raw)
				}
			})
		}
	}
}

// «_id: null» quita el valor y su sombra, como «_active: null» (§6.1.3: HL7 7.0.10 lo hace igual en las tres
// releases, y deja un huérfano sin id, sin cambiar de ruta): el mapa y el JSON normalizado lo muestran.
func TestNormalizeNullShadowDropsTheValueAndItsShadow(t *testing.T) {
	for _, version := range []string{"4.0.1", "4.3.0", "5.0.0"} {
		t.Run(version+"/_id null", func(t *testing.T) {
			data, n := pssNormalize(t, version, `{"resourceType":"Patient","name":[{"id":"n1","_id":null,"family":"F"}]}`)
			name, _ := data["name"].([]any)[0].(map[string]any)
			if _, ok := name["id"]; ok {
				t.Errorf("the value stays: %v", name)
			}
			if _, ok := name["_id"]; ok {
				t.Errorf("the shadow stays: %v", name)
			}
			if name["family"] != "F" {
				t.Errorf("a sibling was dropped: %v", name)
			}
			if strings.Contains(string(n.Raw), `"id"`) || strings.Contains(string(n.Raw), "_id") {
				t.Errorf("the JSON as left keeps them: %s", n.Raw)
			}
		})
		t.Run(version+"/control _active null", func(t *testing.T) {
			data, _ := pssNormalize(t, version, `{"resourceType":"Patient","active":true,"_active":null}`)
			if _, ok := data["active"]; ok {
				t.Errorf("the value stays: %v", data)
			}
		})
	}
}

// pssHas dice si el recorrido por objetos (clave) y arreglos (índice) llega a un valor.
func pssHas(node any, path []string) bool {
	for _, step := range path {
		switch n := node.(type) {
		case map[string]any:
			v, ok := n[step]
			if !ok {
				return false
			}
			node = v
		case []any:
			i := 0
			for _, c := range step {
				i = i*10 + int(c-'0')
			}
			if i >= len(n) {
				return false
			}
			node = n[i]
		default:
			return false
		}
	}
	return true
}
