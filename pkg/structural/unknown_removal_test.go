package structural

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/gofhir/validator/v2/internal/testfhir"
	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/loader"
	"github.com/gofhir/validator/v2/pkg/registry"
)

// Plan docs/plans/2026-12-10-ele1-unknown-only.md (v10, §15–§19), paso 5: pruebas antes del código.
//
// Normalize quita las propiedades desconocidas del mapa y del gemelo exacto (Raw), con las mismas ediciones que usa #238 para una
// variante descartada, y las informa una sola vez (STRUCTURE_UNKNOWN_ELEMENT, error), con la expresión de hoy: la del padre si la
// clave no es un nombre de elemento (tiene un punto o nombra un `[x]`), padre + "." + clave en las demás. HL7 7.0.8 rechaza la
// propiedad («Unrecognized property '<clave>'») y no la lee: un objeto que no tiene más que desconocidas no tiene ni valor ni hijos
// y da ele-1 (probes-r1/summary-hl7.txt, probes/summary-hl7.txt; evidencia en docs/plans/evidence/2026-12-10-ele1-unknown-only).
// Las excepciones del plan: nunca `resourceType` en la posición de un recurso (§17.1), nunca en un objeto cuya definición no tiene
// snapshot (§18.1, §19.1, a ningún nivel), y la vuelta atrás con la edición que no se aplicó (§15.6, §16.4, §17.5).

// ukIssues son los STRUCTURE_UNKNOWN_ELEMENT de Normalize, en el orden en que salen, «expresión|clave».
func ukIssues(n *Normalized) []string {
	var out []string
	for _, is := range n.Issues.Issues {
		if is.MessageID == string(issue.DiagStructureUnknownElement) {
			key := strings.TrimSuffix(strings.TrimPrefix(is.Diagnostics, "Unknown element '"), "'")
			if len(is.Expression) != 1 || is.Severity != issue.SeverityError {
				return append(out, "BAD:"+is.Diagnostics)
			}
			out = append(out, is.Expression[0]+"|"+key)
		}
	}
	return out
}

func TestNormalizeRemovesUnknownProperties(t *testing.T) {
	const obs = `{"resourceType":"Observation","status":"final","code":{"text":"x"},`
	for _, tt := range []struct {
		name, src string
		path      []any
		want      []string // las claves que quedan en el objeto (mapa y gemelo)
		unknown   []string // «expresión|clave» de lo que se informa
	}{
		// probes/obj-unknown.json: HL7 «Patient.maritalStatus.coding[0] | Unrecognized property 'x'» y ele-1
		{"object with only an unknown", `{"resourceType":"Patient","maritalStatus":{"coding":[{"x":1}]}}`, []any{"maritalStatus", "coding", 0}, nil,
			[]string{"Patient.maritalStatus.coding[0].x|x"}},
		// probes-r1/known-and-unknown.json: la conocida queda, la desconocida sale
		{"known and unknown", `{"resourceType":"Patient","name":[{"family":"Smith","x":1}]}`, []any{"name", 0}, []string{"family"},
			[]string{"Patient.name[0].x|x"}},
		// probes-r1/root-unknown.json
		{"root", `{"resourceType":"Patient","x":1,"active":true}`, nil, []string{"active", "resourceType"}, []string{"Patient.x|x"}},
		// probes-r1/unknown-array.json: la desconocida es un arreglo
		{"array value", `{"resourceType":"Patient","name":[{"family":"A","x":[1,2,{"y":3}]}]}`, []any{"name", 0}, []string{"family"},
			[]string{"Patient.name[0].x|x"}},
		// probes-r1/underscore-unknown.json: «_x» no es la sombra de ningún elemento
		{"underscore", `{"resourceType":"Patient","name":[{"family":"A","_x":{"id":"s"}}]}`, []any{"name", 0}, []string{"family"},
			[]string{"Patient.name[0]._x|_x"}},
		// probes-r2/unknown-twins.json: «x» y «_x» juntas
		{"twins", `{"resourceType":"Patient","name":[{"x":1,"_x":{"y":1},"family":"A"}]}`, []any{"name", 0}, []string{"family"},
			[]string{"Patient.name[0]._x|_x", "Patient.name[0].x|x"}},
		// pat-contact-name (unknown_key_resolver): una clave con punto no es un elemento; se informa en el padre (#237)
		{"dotted key", `{"resourceType":"Patient","contact.name":1,"active":true}`, nil, []string{"active", "resourceType"},
			[]string{"Patient|contact.name"}},
		// una clave que nombra un choice con su [x]: se informa en el padre
		{"choice notation key", obs + `"value[x]":1,"valueString":"a"}`, nil, []string{"code", "resourceType", "status", "valueString"},
			[]string{"Observation|value[x]"}},
		// probes-codex-r3/obs-out.json: «_valueQuantity» (Quantity no es primitivo) es una desconocida
		{"shadow of a complex choice variant", obs + `"_valueQuantity":{"id":"q"},"valueString":"a"}`, nil, []string{"code", "resourceType", "status", "valueString"},
			[]string{"Observation._valueQuantity|_valueQuantity"}},
		// una extensión: la desconocida sale y url queda (ext-1 y los diagnósticos de url los da el validador, no Normalize)
		{"extension", `{"resourceType":"Patient","extension":[{"url":"http://example.org/e","x":1}]}`, []any{"extension", 0}, []string{"url"},
			[]string{"Patient.extension[0].x|x"}},
		// probes-r1/extension-no-url.json y modifier-no-url.json: solo la desconocida
		{"extension without url", `{"resourceType":"Patient","extension":[{"x":1}]}`, []any{"extension", 0}, nil, []string{"Patient.extension[0].x|x"}},
		{"modifierExtension without url", `{"resourceType":"Patient","modifierExtension":[{"x":1}]}`, []any{"modifierExtension", 0}, nil,
			[]string{"Patient.modifierExtension[0].x|x"}},
		// probes/bundle (probes-r1/bundle.json): el recurso de una entrada y uno contenido
		{"Bundle.entry.resource", `{"resourceType":"Bundle","type":"collection","entry":[{"resource":{"resourceType":"Patient","name":[{"x":1}]}}]}`,
			[]any{"entry", 0, "resource", "name", 0}, nil, []string{"Bundle.entry[0].resource.name[0].x|x"}},
		{"contained", `{"resourceType":"Patient","contained":[{"resourceType":"Organization","id":"o","x":1}]}`, []any{"contained", 0},
			[]string{"id", "resourceType"}, []string{"Patient.contained[0].x|x"}},
		// resourceType anidado, fuera de la posición de un recurso (unknown_key_resolver nested-resourcetype): se quita
		{"nested resourceType", `{"resourceType":"Patient","contact":[{"resourceType":"Patient","gender":"male"}]}`, []any{"contact", 0}, []string{"gender"},
			[]string{"Patient.contact[0].resourceType|resourceType"}},
		// la desconocida junto a una variante descartada, en el mismo objeto: las dos ediciones juntas
		{"unknown next to a discarded variant", obs + `"zz":1,"valueString":"a","valuePeriod":{"start":"2020"}}`, nil,
			[]string{"code", "resourceType", "status", "valueString"}, []string{"Observation.zz|zz"}},
		// un hijo de la desconocida no se visita: lo que cuelga de ella ni se informa ni se queda
		{"children of an unknown are not walked", `{"resourceType":"Patient","x":{"y":[{"z":1}],"resourceType":"Patient"},"active":true}`, nil,
			[]string{"active", "resourceType"}, []string{"Patient.x|x"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			data, n := normalize(t, tt.src)
			owner, twin := csObject(data, tt.path...), csObject(csTwin(t, n), tt.path...)
			if owner == nil || twin == nil {
				t.Fatalf("no object at %v: parsed %v, twin %v", tt.path, owner != nil, twin != nil)
			}
			if got := csKeys(owner); !slices.Equal(got, tt.want) && (len(got) != 0 || len(tt.want) != 0) {
				t.Errorf("keys in the parsed map %q, want %q", got, tt.want)
			}
			if got := csKeys(twin); !slices.Equal(got, tt.want) && (len(got) != 0 || len(tt.want) != 0) {
				t.Errorf("keys in the exact twin %q, want %q", got, tt.want)
			}
			if got := ukIssues(n); !slices.Equal(got, tt.unknown) {
				t.Errorf("unknown-element issues %q, want %q (each reported once)", got, tt.unknown)
			}
			// Una desconocida que Normalize quitó no la vuelve a informar la fase estructural: no está en los datos
			for _, is := range New(setupTestRegistry(t)).ValidateData(data, setupTestRegistry(t).GetByType(data["resourceType"].(string))).Issues {
				if is.MessageID == string(issue.DiagStructureUnknownElement) {
					for _, k := range tt.unknown {
						if strings.HasSuffix(is.Diagnostics, "'"+strings.SplitN(k, "|", 2)[1]+"'") && !strings.Contains(tt.name, "resourceType") {
							t.Errorf("ValidateData reports %q again: the property was not removed", is.Diagnostics)
						}
					}
				}
			}
		})
	}
}

// resourceType en la posición de un recurso nunca se quita (§17.1, §18.2): en `Bundle.entry.resource` y en `contained` un objeto
// que dice ser de un tipo de dato registrado (HumanName) conserva su discriminador en el mapa y en el gemelo, y su propiedad
// desconocida (`name`) sale. HL7 da `Unrecognized property 'name'` y ele-1 en el objeto
// (testdata/invalid_resource/expected.json, b-ref-HumanName y c-ref-HumanName).
func TestNormalizeKeepsResourceTypeInAResourcePosition(t *testing.T) {
	for _, tt := range []struct {
		name, src string
		path      []any
	}{
		{"Bundle.entry.resource", `{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"urn:uuid:1","resource":{"resourceType":"HumanName","id":"c1","name":"Org"}}]}`,
			[]any{"entry", 0, "resource"}},
		{"contained", `{"resourceType":"Patient","contained":[{"resourceType":"HumanName","id":"c1","name":"Org"}]}`, []any{"contained", 0}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			data, n := normalize(t, tt.src)
			owner, twin := csObject(data, tt.path...), csObject(csTwin(t, n), tt.path...)
			if owner == nil || twin == nil {
				t.Fatalf("no object at %v: parsed %v, twin %v", tt.path, owner != nil, twin != nil)
			}
			want := []string{"id", "resourceType"}
			if got := csKeys(owner); !slices.Equal(got, want) {
				t.Errorf("keys in the parsed map %q, want %q", got, want)
			}
			if got := csKeys(twin); !slices.Equal(got, want) {
				t.Errorf("keys in the exact twin %q, want %q", got, want)
			}
			found := false
			for _, k := range ukIssues(n) {
				found = found || strings.HasSuffix(k, ".name|name")
			}
			if !found {
				t.Errorf("`name` is not reported as unknown: %q", ukIssues(n))
			}
		})
	}
}

// El orden de los diagnósticos de Normalize (§16.7): primero las coerciones, después los descartes de una variante del objeto y
// después las demás claves en orden lexicográfico, el padre antes que sus hijos y con sus desconocidas, con la clave literal en la
// expresión. Con las claves permutadas en la fuente, la misma secuencia.
func TestNormalizeIssueOrderCoercionsDiscardsThenKeys(t *testing.T) {
	want := []string{
		"TYPE_WRONG_JSON_TYPE Patient.active",
		"STRUCTURE_CHOICE_MUTUAL_EXCLUSION Patient",
		"STRUCTURE_UNKNOWN_ELEMENT Patient.alpha",
		"STRUCTURE_UNKNOWN_ELEMENT Patient.contact[0].beta",
		"STRUCTURE_UNKNOWN_ELEMENT Patient.zeta",
	}
	for _, tt := range []struct{ name, src string }{
		{"as written", `{"resourceType":"Patient","zeta":1,"deceasedDateTime":"2020","deceasedBoolean":false,"active":"true","contact":[{"beta":2}],"alpha":3}`},
		{"permuted", `{"alpha":3,"contact":[{"beta":2}],"active":"true","deceasedBoolean":false,"deceasedDateTime":"2020","zeta":1,"resourceType":"Patient"}`},
		{"reversed", `{"zeta":1,"alpha":3,"deceasedDateTime":"2020","contact":[{"beta":2}],"active":"true","deceasedBoolean":false,"resourceType":"Patient"}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, n := normalize(t, tt.src)
			var got []string
			for _, is := range n.Issues.Issues {
				got = append(got, is.MessageID+" "+strings.Join(is.Expression, ","))
			}
			if !slices.Equal(got, want) {
				t.Errorf("issues\n got: %q\nwant: %q", got, want)
			}
		})
	}
}

// El orden dentro de un objeto: las desconocidas por clave literal, no por orden de inserción (§15.8 mutación «ordenar por
// inserción»), y dos desconocidas que no son nombres van las dos al padre, cada una con su clave (§16.5).
func TestNormalizeUnknownOrderByLiteralKey(t *testing.T) {
	for _, src := range []string{
		`{"resourceType":"Patient","other.dot":1,"charlie":3,"_bravo":{"id":"s"},"alpha":1,"contact.name":2}`,
		`{"contact.name":2,"alpha":1,"_bravo":{"id":"s"},"charlie":3,"other.dot":1,"resourceType":"Patient"}`,
	} {
		_, n := normalize(t, src)
		want := []string{"Patient._bravo|_bravo", "Patient.alpha|alpha", "Patient.charlie|charlie", "Patient|contact.name", "Patient|other.dot"}
		if got := ukIssues(n); !slices.Equal(got, want) {
			t.Errorf("unknown issues\n got: %q\nwant: %q", got, want)
		}
	}
}

// Una desconocida bajo la sombra de un primitivo repetido (§15.7, §16.6, §17.6): la expresión cruda de gofhir lleva el índice
// del ítem de la sombra (Patient.name[0]._given[1].x), las coordenadas son las de la clave literal en la fuente, y el mapa y el
// gemelo conservan el ítem alineado: given sigue con sus dos valores, y _given[1] pierde la desconocida. (La ubicación con la
// que se compara con HL7 es Patient.name[0].given: se prueba en TestUnknownShadowCoordinates del validador.)
func TestNormalizeUnknownUnderRepeatedPrimitiveShadow(t *testing.T) {
	data, n := normalize(t, `{"resourceType":"Patient","name":[{"given":["A","B"],"_given":[null,{"id":"s","x":1}]}]}`)
	if got, want := ukIssues(n), []string{"Patient.name[0]._given[1].x|x"}; !slices.Equal(got, want) {
		t.Errorf("unknown issues %q, want %q", got, want)
	}
	for name, root := range map[string]map[string]any{"model": data, "twin": csTwin(t, n)} {
		name0 := csObject(root, "name", 0)
		if g, _ := name0["given"].([]any); len(g) != 2 || g[0] != "A" || g[1] != "B" {
			t.Errorf("%s: given is %v, want [A B]", name, name0["given"])
		}
		sh, _ := name0["_given"].([]any)
		if len(sh) != 2 || sh[0] != nil {
			t.Fatalf("%s: _given is %v, want [null {...}] aligned with given", name, name0["_given"])
		}
		if got, want := csKeys(csObject(root, "name", 0, "_given", 1)), []string{"id"}; !slices.Equal(got, want) {
			t.Errorf("%s: _given[1] keys %q, want %q", name, got, want)
		}
	}
}

// Los números del gemelo exacto no cambian al quitar una desconocida (json.html#primitive: 1.500e+2 y 0.0100 son los que escribe la
// fuente; probes-r2/unknown-exact-numbers).
func TestNormalizeUnknownRemovalKeepsExactNumbers(t *testing.T) {
	_, n := normalize(t, `{"resourceType":"Observation","status":"final","code":{"text":"x"},"valueQuantity":{"value":1.500e+2,"x":9},"component":[{"code":{"text":"c"},"valueQuantity":{"value":0.0100,"y":1}}],"zz":2}`)
	raw := string(n.Raw)
	for _, lit := range []string{"1.500e+2", "0.0100"} {
		if !strings.Contains(raw, lit) {
			t.Errorf("the twin lost the literal %s: %s", lit, raw)
		}
	}
	// Se busca la clave (`"x":`), no el valor: la fuente trae `"text":"x"`, que no es la propiedad quitada
	for _, gone := range []string{`"x":`, `"y":`, `"zz":`} {
		if strings.Contains(raw, gone) {
			t.Errorf("the twin still has %s: %s", gone, raw)
		}
	}
}

// Una desconocida en una posición que no se alcanza (bajo un valor mal formado) no se informa dos veces ni se quita (§15.7, §16.6):
// `name` es un primitivo donde va un arreglo de objetos con un dato mal escrito; lo que cuelga de un valor que Normalize quita no
// se visita. La que sí se alcanza sale en el mismo recurso.
func TestNormalizeUnknownBelowADroppedValueIsNotReportedTwice(t *testing.T) {
	// probes-r2/unknown-shadow-dropped-array-item: el ítem 0 de `given` es un objeto (mal formado: se quita con su sombra); la
	// desconocida de su sombra no se alcanza
	data, n := normalize(t, `{"resourceType":"Patient","name":[{"given":[{"bad":1},"B"],"_given":[{"x":1},{"id":"s"}]}]}`)
	count := map[string]int{}
	for _, k := range ukIssues(n) {
		count[k]++
	}
	for k, c := range count {
		if c != 1 {
			t.Errorf("%s reported %d times, want once", k, c)
		}
	}
	for _, k := range ukIssues(n) {
		if strings.Contains(k, "_given[0].x") || strings.Contains(k, "given[0].x") {
			t.Errorf("an unknown under a dropped item is reported: %s", k)
		}
	}
	if given, _ := csObject(data, "name", 0)["given"].([]any); len(given) != 1 || given[0] != "B" {
		t.Errorf("given is %v, want [B] (the misshapen item dropped, the rest renumbered)", given)
	}
}

// Marcas viejas (§15.3, §16.8, §13.5): quitar una desconocida no marca a su dueño en Normalized.ContentJudged ni en
// Normalized.HadContent, igual que una variante descartada. Los esperados son los de main: con una desconocida presente el dueño
// no queda marcado (medido en main 130aabf6, 24-12-2026), y lo que ya marcaba sigue marcando. Es un contrato de compatibilidad.
func TestNormalizeLegacyContentMethodsWithUnknowns(t *testing.T) {
	for _, tt := range []struct {
		src                string
		path               []any
		hadContent, judged bool
	}{
		{`{"resourceType":"Patient","name":[{"x":1}]}`, nil, false, false},
		{`{"resourceType":"Patient","name":[{"x":1}]}`, []any{"name", 0}, false, false},
		{`{"resourceType":"Patient","x":1}`, nil, false, false},
		{`{"resourceType":"Patient","name":[{"given":["A","B"],"_given":[null,{"x":1}]}]}`, []any{"name", 0}, false, false},
		{`{"resourceType":"Patient","contained":[{"resourceType":"Organization","x":1}]}`, []any{"contained", 0}, false, false},
		// lo que ya marcaba en main sigue marcando, con la desconocida al lado
		{`{"resourceType":"Observation","valueString":"ok","valuePeriod":{},"x":1}`, nil, true, true},
		{`{"resourceType":"Patient","contained":[{"id":"bad"}],"x":1}`, nil, true, true},
	} {
		t.Run(tt.src, func(t *testing.T) {
			data, n := normalize(t, tt.src)
			owner := csObject(data, tt.path...)
			if owner == nil {
				t.Fatalf("no object at %v", tt.path)
			}
			if got := n.HadContent(owner); got != tt.hadContent {
				t.Errorf("HadContent(owner) = %v, want %v", got, tt.hadContent)
			}
			if got := n.ContentJudged(owner); got != tt.judged {
				t.Errorf("ContentJudged(owner) = %v, want %v", got, tt.judged)
			}
		})
	}
}

// La clave que queda depende de la release (§16.8, §17.7): el registro de cada versión decide qué es una desconocida. Resolver con el
// de R4 en todas las releases falla.
func TestNormalizeUnknownResolvesWithTheRegistryOfTheRelease(t *testing.T) {
	// Encounter.admission existe en R5 y no en R4 ni R4B (probes-r1/summary-hl7.txt:70,210,357; later-version.json): en R4 y R4B HL7 rechaza el
	// elemento; en R5, su hijo `x`.
	// La entrada es probes-r1/in/later-version.json (sin `class`: en R5 es un CodeableConcept y su `code` también sería desconocido)
	const admission = `{"resourceType":"Encounter","status":"finished","admission":{"x":1}}`
	for _, tt := range []struct {
		version string
		admits  bool
		unknown string
	}{
		{"4.0.1", false, "Encounter.admission|admission"},
		{"4.3.0", false, "Encounter.admission|admission"},
		{"5.0.0", true, "Encounter.admission.x|x"},
	} {
		t.Run("admission "+tt.version, func(t *testing.T) {
			data, n := normalizeWith(t, tt.version, admission)
			_, inModel := data["admission"]
			twin := csTwin(t, n)
			_, inTwin := twin["admission"]
			if inModel != tt.admits || inTwin != tt.admits {
				t.Errorf("admission in the model %v and in the twin %v, want %v", inModel, inTwin, tt.admits)
			}
			if tt.admits {
				for name, root := range map[string]map[string]any{"model": data, "twin": twin} {
					if got := csKeys(csObject(root, "admission")); len(got) != 0 {
						t.Errorf("%s: admission keys %q, want none (x removed)", name, got)
					}
				}
			}
			if got := ukIssues(n); !slices.Equal(got, []string{tt.unknown}) {
				t.Errorf("unknown issues %q, want %q", got, []string{tt.unknown})
			}
		})
	}
	// Extension.value[x]: Reference y CodeableReference (probes: choice_selection/in/refcr-ext.json). R4 no tiene
	// CodeableReference en la base de Extension: valueCodeableReference es una desconocida, y queda valueReference. R4B y R5 sí: gana
	// valueCodeableReference y valueReference es la variante descartada.
	const refcr = `{"resourceType":"Patient","extension":[{"url":"http://example.org/ext","valueReference":{"reference":"Patient/p1"},"valueCodeableReference":{"reference":{"reference":"Patient/p1"}}}]}`
	for _, tt := range []struct {
		version string
		keys    []string
	}{
		{"4.0.1", []string{"url", "valueReference"}},
		{"4.3.0", []string{"url", "valueCodeableReference"}},
		{"5.0.0", []string{"url", "valueCodeableReference"}},
	} {
		t.Run("refcr-ext "+tt.version, func(t *testing.T) {
			data, n := normalizeWith(t, tt.version, refcr)
			for name, root := range map[string]map[string]any{"model": data, "twin": csTwin(t, n)} {
				if got := csKeys(csObject(root, "extension", 0)); !slices.Equal(got, tt.keys) {
					t.Errorf("%s: keys %q, want %q", name, got, tt.keys)
				}
			}
		})
	}
}

// normalizeWith es normalize con el registro de una versión de FHIR.
func normalizeWith(t *testing.T, version, src string) (map[string]any, *Normalized) {
	t.Helper()
	reg := testfhir.Registry(t, version)
	var data map[string]any
	if err := json.Unmarshal([]byte(src), &data); err != nil {
		t.Fatal(err)
	}
	rt, _ := data["resourceType"].(string)
	sd := reg.GetByType(rt)
	if sd == nil {
		t.Fatalf("no definition of %s in %s", rt, version)
	}
	return data, New(reg).Normalize(data, []byte(src), sd)
}

// Sin snapshot no se quita nada, en ningún nivel (§18.1, §19.1): con el SD diferencial de probes-r1/ig-4.0.1/fixed-r4.json, que no
// trae snapshot, el índice de elementos queda vacío y todo hijo parecería desconocido. Normalize es exportado: lo que no puede
// juzgar, lo deja. `identifier`, `system` y `value` sobreviven en el mapa y en el gemelo.
func TestNormalizeWithoutSnapshotRemovesNothing(t *testing.T) {
	const differential = `{
  "resourceType": "StructureDefinition", "id": "probe-fixed-r4", "url": "http://example.org/StructureDefinition/probe-fixed-r4",
  "name": "ProbeFixedR4", "status": "draft", "fhirVersion": "4.0.1", "kind": "resource", "abstract": false, "type": "Patient",
  "baseDefinition": "http://hl7.org/fhir/StructureDefinition/Patient", "derivation": "constraint",
  "differential": {"element": [{"id": "Patient", "path": "Patient"},
    {"id": "Patient.identifier", "path": "Patient.identifier", "fixedIdentifier": {"system": "urn:test", "value": "a"}}]}
}`
	var sd registry.StructureDefinition
	if err := json.Unmarshal([]byte(differential), &sd); err != nil {
		t.Fatal(err)
	}
	if sd.Snapshot != nil {
		t.Fatal("the differential definition must have no snapshot")
	}
	src := `{"resourceType":"Patient","identifier":[{"system":"urn:test","value":"a","x":1}],"zz":2}`
	var data, input map[string]any
	for _, dst := range []*map[string]any{&data, &input} {
		if err := json.Unmarshal([]byte(src), dst); err != nil {
			t.Fatal(err)
		}
	}
	n := New(setupTestRegistry(t)).Normalize(data, []byte(src), &sd)
	if !reflect.DeepEqual(data, input) {
		got, _ := json.Marshal(data)
		t.Errorf("the model changed: %s", got)
	}
	if !bytes.Equal(n.Raw, []byte(src)) {
		t.Errorf("the twin changed: %s", n.Raw)
	}
	if g := csKeys(csObject(data, "identifier", 0)); !slices.Equal(g, []string{"system", "value", "x"}) {
		t.Errorf("identifier keys in the model %q", g)
	}
	if g := csKeys(csObject(csTwin(t, n), "identifier", 0)); !slices.Equal(g, []string{"system", "value", "x"}) {
		t.Errorf("identifier keys in the twin %q", g)
	}
	// y su dueño no cambia para ele-1: sin marca
	if n.ContentJudged(data) || n.HadContent(data) || n.ContentJudged(csObject(data, "identifier", 0)) {
		t.Error("an object of a definition without a snapshot is marked")
	}
}

// El mismo recorte a cualquier nivel (§19.1): un tipo anidado cuya definición no tiene snapshot (registro sintético) conserva sus
// claves en el mapa y en el gemelo, y su hermano con snapshot, en la misma entrada, pierde las desconocidas. Mutación: aplicar la
// protección solo en la raíz.
func TestNormalizeWithoutSnapshotNestedLevel(t *testing.T) {
	reg := registry.New()
	reg.SetFHIRVersion("4.0.1")
	if err := reg.LoadFromPackages(testfhir.Packages(t, "4.0.1")); err != nil {
		t.Fatal(err)
	}
	synthetic := [][]byte{
		[]byte(`{"resourceType":"StructureDefinition","id":"NoSnap","url":"http://example.org/StructureDefinition/NoSnap","name":"NoSnap","status":"draft","fhirVersion":"4.0.1","kind":"complex-type","abstract":false,"type":"NoSnap","baseDefinition":"http://hl7.org/fhir/StructureDefinition/Element","derivation":"specialization"}`),
		[]byte(`{"resourceType":"StructureDefinition","id":"WithSnap","url":"http://example.org/StructureDefinition/WithSnap","name":"WithSnap","status":"draft","fhirVersion":"4.0.1","kind":"complex-type","abstract":false,"type":"WithSnap","baseDefinition":"http://hl7.org/fhir/StructureDefinition/Element","derivation":"specialization",
          "snapshot":{"element":[{"id":"WithSnap","path":"WithSnap","min":0,"max":"*"},{"id":"WithSnap.id","path":"WithSnap.id","min":0,"max":"1","type":[{"code":"string"}]},{"id":"WithSnap.a","path":"WithSnap.a","min":0,"max":"1","type":[{"code":"string"}]}]}}`),
		[]byte(`{"resourceType":"StructureDefinition","id":"Holder","url":"http://example.org/StructureDefinition/Holder","name":"Holder","status":"draft","fhirVersion":"4.0.1","kind":"resource","abstract":false,"type":"Holder","baseDefinition":"http://hl7.org/fhir/StructureDefinition/DomainResource","derivation":"specialization",
          "snapshot":{"element":[{"id":"Holder","path":"Holder","min":0,"max":"*"},
            {"id":"Holder.id","path":"Holder.id","min":0,"max":"1","type":[{"code":"id"}]},
            {"id":"Holder.snap","path":"Holder.snap","min":0,"max":"1","type":[{"code":"NoSnap"}]},
            {"id":"Holder.ok","path":"Holder.ok","min":0,"max":"1","type":[{"code":"WithSnap"}]}]}}`),
	}
	pkg, err := loader.NewLoader("").LoadFromResources(synthetic)
	if err != nil {
		t.Fatal(err)
	}
	if err := reg.LoadFromPackages([]*loader.Package{pkg}); err != nil {
		t.Fatal(err)
	}
	holder := reg.GetByURL("http://example.org/StructureDefinition/Holder")
	noSnap := reg.GetByURL("http://example.org/StructureDefinition/NoSnap")
	if holder == nil || holder.Snapshot == nil || noSnap == nil || noSnap.Snapshot != nil {
		t.Skipf("the synthetic registry does not give a root with a snapshot and a nested type without one (holder %v, nested %v)", holder, noSnap)
	}
	src := `{"resourceType":"Holder","snap":{"u":1,"v":{"w":2}},"ok":{"a":"x","u":1}}`
	var data map[string]any
	if err := json.Unmarshal([]byte(src), &data); err != nil {
		t.Fatal(err)
	}
	n := New(reg).Normalize(data, []byte(src), holder)
	for name, root := range map[string]map[string]any{"model": data, "twin": csTwin(t, n)} {
		if got, want := csKeys(csObject(root, "snap")), []string{"u", "v"}; !slices.Equal(got, want) {
			t.Errorf("%s: the nested type without a snapshot has keys %q, want %q", name, got, want)
		}
		if got, want := csKeys(csObject(root, "ok")), []string{"a"}; !slices.Equal(got, want) {
			t.Errorf("%s: the sibling with a snapshot has keys %q, want %q", name, got, want)
		}
	}
	// las de sus objetos se informan como hoy, y el dueño sin snapshot no se marca
	if n.ContentJudged(csObject(data, "snap")) || n.HadContent(csObject(data, "snap")) {
		t.Error("an object of a type without a snapshot is marked")
	}
}

// Vuelta atrás (§15.6, §16.4, §17.5).

// failTwinOnce hace que la codificación del gemelo falle solo la primera vez que se la llama, mientras dura el test.
func failTwinOnce(t *testing.T) *atomic.Int32 {
	t.Helper()
	old := encodeTwin
	var calls atomic.Int32
	encodeTwin = func(root map[string]any) ([]byte, error) {
		if calls.Add(1) == 1 {
			return nil, errors.New("injected twin encoder failure (once)")
		}
		return old(root)
	}
	t.Cleanup(func() { encodeTwin = old })
	return &calls
}

// rollbackCases son las entradas de la vuelta atrás con lo que main mide con el codificador del gemelo que falla (medido en
// main 130aabf6, 24-12-2026, con csFailTwin): los diagnósticos de Normalize y las marcas viejas del dueño y de un hijo.
var rollbackCases = []struct {
	name, src string
	// legacy son los issues de Normalize en main, «ID expresión»
	legacy []string
	// judged y had son ContentJudged y HadContent de la raíz en main
	judged, had bool
	// unknown son las desconocidas que informa la fase estructural después (ValidateData sobre los datos como se escribieron)
	unknown []string
}{
	{"unknown alone", `{"resourceType":"Patient","name":[{"x":1}]}`, nil, false, false, []string{"Patient.name[0].x"}},
	{"unknown next to an empty source object", `{"resourceType":"Patient","x":1,"name":[{}]}`,
		[]string{"STRUCTURE_EMPTY_OBJECT Patient.name[0]"}, true, true, []string{"Patient.x"}},
	{"unknown next to a discarded variant", `{"resourceType":"Observation","status":"final","code":{"text":"x"},"zz":1,"valueString":"a","valuePeriod":{}}`,
		[]string{"STRUCTURE_EMPTY_OBJECT Observation.valuePeriod"}, true, true, []string{"Observation.zz"}},
	{"unknown in contained", `{"resourceType":"Patient","contained":[{"resourceType":"Organization","x":1}]}`, nil, false, false, []string{"Patient.contained[0].x"}},
	{"unknown under a shadow", `{"resourceType":"Patient","name":[{"given":["A","B"],"_given":[null,{"x":1}]}]}`, nil, false, false, []string{"Patient.name[0]._given[1].x"}},
	// con una coerción y un descarte: el segundo recorrido no aplica nada (§17.5)
	{"coercion, discard and unknown", `{"resourceType":"Patient","active":"true","deceasedBoolean":false,"deceasedDateTime":"2020","x":1}`, nil, false, false, []string{"Patient.x"}},
}

// Con el codificador del gemelo que falla, Normalize deja la entrada intacta y la salida es la de main sobre los datos como se
// escribieron: las desconocidas se informan una vez, por la fase estructural, `data` no cambia (reflect.DeepEqual contra una copia
// profunda), el JSON crudo es el de la fuente byte a byte, no hay placeholders ni LostResource, y las marcas viejas son las de main.
func TestNormalizeUnknownRollsBackWhenTheTwinCannotBeEncoded(t *testing.T) {
	for _, mode := range []string{"always", "once"} {
		for _, tt := range rollbackCases {
			t.Run(mode+"/"+tt.name, func(t *testing.T) {
				reg := setupTestRegistry(t)
				raw := []byte(tt.src)
				var data, input map[string]any
				for _, dst := range []*map[string]any{&data, &input} {
					if err := json.Unmarshal(raw, dst); err != nil {
						t.Fatal(err)
					}
				}
				if mode == "always" {
					csFailTwin(t)
				} else {
					failTwinOnce(t)
				}
				rt, _ := data["resourceType"].(string)
				v := New(reg)
				n := v.Normalize(data, raw, reg.GetByType(rt))

				if !reflect.DeepEqual(data, input) {
					got, _ := json.Marshal(data)
					want, _ := json.Marshal(input)
					t.Errorf("the map changed\n got: %s\nwant: %s", got, want)
				}
				if !bytes.Equal(n.Raw, raw) {
					t.Errorf("Raw changed\n got: %s\nwant: %s", n.Raw, raw)
				}
				var got []string
				for _, is := range n.Issues.Issues {
					if is.MessageID == string(issue.DiagStructureUnknownElement) || is.MessageID == string(issue.DiagStructureChoiceMutualExclusion) {
						t.Errorf("%s reported by Normalize though no edit was applied: %s", is.MessageID, is.Diagnostics)
					}
					got = append(got, is.MessageID+" "+strings.Join(is.Expression, ","))
				}
				if !slices.Equal(got, tt.legacy) {
					t.Errorf("issues %q, want main's %q", got, tt.legacy)
				}
				if g := n.ContentJudged(data); g != tt.judged {
					t.Errorf("ContentJudged(root) = %v, want main's %v", g, tt.judged)
				}
				if g := n.HadContent(data); g != tt.had {
					t.Errorf("HadContent(root) = %v, want main's %v", g, tt.had)
				}
				if data["active"] != nil && data["active"] != "true" {
					t.Errorf("the coercion was applied: active is %v", data["active"])
				}
				if n.Placeholder(data) {
					t.Error("the root is a placeholder")
				}
				// La fase estructural informa las desconocidas, una vez cada una, sobre los datos como se escribieron
				var unknown []string
				for _, is := range v.ValidateData(data, reg.GetByType(rt)).Issues {
					if is.MessageID == string(issue.DiagStructureUnknownElement) {
						unknown = append(unknown, strings.Join(is.Expression, ","))
					}
				}
				if !slices.Equal(unknown, tt.unknown) {
					t.Errorf("the structural phase reports %q, want %q (once each)", unknown, tt.unknown)
				}
			})
		}
	}
}

// LostResource se publica solo si las ediciones se aplicaron (§16.4): en main, un recurso roto (ADR-005) de un Bundle registra su
// reemplazo y lo publica aunque la codificación del gemelo falle y los datos queden como se escribieron; sin ediciones, el
// modelo es el escrito y no hay nada que reemplazar. Con la codificación en orden se publica.
func TestNormalizeLostResourceIsPublishedOnlyWhenTheEditsApply(t *testing.T) {
	const src = `{"resourceType":"Bundle","type":"collection","entry":[{"resource":{"resourceType":"NoSuchResource","a":1}},{"resource":{"resourceType":"Patient","x":1}}]}`
	t.Run("encoded", func(t *testing.T) {
		data, n := normalize(t, src)
		if typ, ok := n.LostResource(csObject(data, "entry", 0), "resource"); !ok || typ != "Resource" {
			t.Errorf("LostResource = %q, %v; want Resource, true", typ, ok)
		}
	})
	for _, mode := range []string{"always", "once"} {
		t.Run(mode, func(t *testing.T) {
			if mode == "always" {
				csFailTwin(t)
			} else {
				failTwinOnce(t)
			}
			data, n := normalize(t, src)
			if typ, ok := n.LostResource(csObject(data, "entry", 0), "resource"); ok {
				t.Errorf("LostResource(entry, resource) = %q, true; the edit was not applied and data holds the resource as written", typ)
			}
			if got := csObject(data, "entry", 0, "resource"); got == nil || got["resourceType"] != "NoSuchResource" {
				t.Errorf("the broken resource is not as written: %v", got)
			}
		})
	}
}

// El reintento de Normalize (una falla que no se repite) no aplica ediciones en el segundo recorrido (§17.5): solo produce
// diagnósticos. Se prueba el recurso con coerción y descarte: la coerción de `active` no se aplica, el gemelo no cambia, y el
// resultado completo es el de la vuelta atrás con el codificador que siempre falla.
func TestNormalizeRetryDoesNotApplyEdits(t *testing.T) {
	const src = `{"resourceType":"Patient","active":"true","deceasedBoolean":false,"deceasedDateTime":"2020","x":1,"name":[{"given":[42,"b"]}]}`
	calls := failTwinOnce(t)
	data, n := normalize(t, src)
	if calls.Load() != 1 {
		t.Errorf("the twin was encoded %d times, want once (the failed attempt): the second walk must not apply edits", calls.Load())
	}
	if !bytes.Equal(n.Raw, []byte(src)) {
		t.Errorf("Raw changed: %s", n.Raw)
	}
	if data["active"] != "true" || data["deceasedDateTime"] != "2020" || data["x"] != float64(1) {
		t.Errorf("edits were applied by the second walk: %v", data)
	}
	if given := csObject(data, "name", 0)["given"].([]any); len(given) != 2 || given[0] != float64(42) {
		t.Errorf("the coercion of given[0] was applied: %v", given)
	}
	if n.Coerced(csObject(data, "name", 0), "given", 0) || n.Coerced(data, "active", -1) {
		t.Error("a position is marked as coerced without an applied edit")
	}
}

// Con la codificación en orden la misma entrada sí se edita: la contraprueba de la vuelta atrás (sin ella, un encodeTwin que
// siempre fallara también pasaría las pruebas de arriba).
func TestNormalizeAppliesUnknownRemovalWhenTheTwinIsEncoded(t *testing.T) {
	data, n := normalize(t, `{"resourceType":"Patient","name":[{"family":"A","x":1}],"zz":2}`)
	if _, ok := data["zz"]; ok {
		t.Error("the unknown is still in the map")
	}
	if bytes.Contains(n.Raw, []byte("zz")) || bytes.Contains(n.Raw, []byte(`"x"`)) {
		t.Errorf("the unknown is still in the twin: %s", n.Raw)
	}
	if got := ukIssues(n); !slices.Equal(got, []string{"Patient.name[0].x|x", "Patient.zz|zz"}) {
		t.Errorf("unknown issues %q", got)
	}
}

// Una desconocida dentro de un recurso roto que ADR-005 reemplaza (§15.7): el recurso se reemplaza por su nodo vacío, y lo que traía
// (la desconocida incluida) no se informa; el marcador no cuenta como un valor quitado de la desconocida. La del recurso vecino, que
// sí es válido, se informa una vez y se quita. Las marcas viejas del dueño son las de main (medidas el 24-12-2026): el reemplazo
// marca a la entrada, como siempre.
func TestNormalizeUnknownInsideAReplacedBrokenResource(t *testing.T) {
	data, n := normalize(t, `{"resourceType":"Bundle","type":"collection","entry":[{"resource":{"resourceType":"NoSuchResource","a":1,"x":2}},{"resource":{"resourceType":"Patient","x":1}}]}`)
	ids := make([]string, 0, len(n.Issues.Issues))
	for _, is := range n.Issues.Issues {
		ids = append(ids, is.MessageID+" "+strings.Join(is.Expression, ","))
	}
	want := []string{"STRUCTURE_UNKNOWN_RESOURCE Bundle.entry[0].resource", "STRUCTURE_UNKNOWN_ELEMENT Bundle.entry[1].resource.x"}
	slices.Sort(ids)
	slices.Sort(want)
	if !slices.Equal(ids, want) {
		t.Errorf("issues %q, want %q", ids, want)
	}
	if r0 := csObject(data, "entry", 0, "resource"); len(r0) != 0 || !n.Placeholder(r0) {
		t.Errorf("the broken resource is %v (placeholder %v), want the empty node", r0, n.Placeholder(r0))
	}
	if r1 := csObject(data, "entry", 1, "resource"); !slices.Equal(csKeys(r1), []string{"resourceType"}) {
		t.Errorf("the valid sibling has keys %q, want [resourceType]", csKeys(r1))
	}
	if e0 := csObject(data, "entry", 0); !n.ContentJudged(e0) || !n.HadContent(e0) {
		t.Errorf("the marks of the entry that held the broken resource are not main's (judged %v, had %v)", n.ContentJudged(e0), n.HadContent(e0))
	}
	if e1 := csObject(data, "entry", 1); n.ContentJudged(e1) || n.HadContent(e1) {
		t.Error("the entry of the valid sibling is marked by its unknown")
	}
}
