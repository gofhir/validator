package validator

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/registry"
)

// Plan: docs/plans/2026-12-25-primitive-shadow-system-types.md (v4: §8.2 sobre §7, §5 y §2), issue #244.
//
// Los elementos de tipo http://hl7.org/fhirpath/System.* (Resource.id, Element.id, Extension.url) tienen su tipo
// FHIR en la extensión structuredefinition-fhir-type. Su sombra JSON ("_id", "_url") es la de un primitivo
// (json.html#primitive): se valida como cualquier sombra. Si el elemento se representa como atributo XML
// (ElementDefinition.representation = xmlAttr: Element.id y Extension.url), sus extension no se permiten
// (element.html#id; R5 extensibility.html y ElementDefinition.representation) y se informan con un
// diagnóstico propio.
//
// Los valores esperados salen de HL7 7.0.10 (docs/plans/evidence/2026-12-25-shadow/: matrix.txt,
// matrix-round1.txt, round2, round3, y step5/ para las sondas que faltaban) y de la especificación; donde gofhir
// difiere a propósito (§7.2) se afirma lo que gofhir debe dar y el comentario cita la fila.

const (
	pssXMLAttr = "STRUCTURE_EXTENSION_ON_XML_ATTRIBUTE"
	pssDAR     = `{"url":"http://hl7.org/fhir/StructureDefinition/data-absent-reason","valueCode":"unknown"}`
	pssUnk     = `{"url":"http://unknown.test/ext","valueString":"A"}`
)

var pssConstraintKey = regexp.MustCompile(`Constraint failed: ([\w-]+):`)

// pssLabel nombra un issue como «severidad|ID|expresión»; una invariante, por su clave (CONSTRAINT_FAILED[pat-1]).
func pssLabel(is issue.Issue) string {
	id := is.MessageID
	if m := pssConstraintKey.FindStringSubmatch(is.Diagnostics); m != nil {
		id += "[" + m[1] + "]"
	}
	return string(is.Severity) + "|" + id + "|" + strings.Join(is.Expression, ",")
}

// pssRun valida raw y devuelve sus errores y advertencias como «severidad|ID|expresión», ordenados. Se omiten
// los informativos y dom-6 (la recomendación de narrativa, que HL7 también da y no es de esta pieza).
func pssRun(t testing.TB, v *Validator, raw string, opts ...ValidateOption) []string {
	t.Helper()
	return pssRunIssues(t, v, raw, false, opts...)
}

// pssRunWithDom6 es pssRun sin omitir dom-6: un caso cuya cantidad de dom-6 (una por recurso sin narrativa) importa lo
// compara también, para que un cambio de multiplicidad no pase inadvertido.
func pssRunWithDom6(t testing.TB, v *Validator, raw string, opts ...ValidateOption) []string {
	t.Helper()
	return pssRunIssues(t, v, raw, true, opts...)
}

func pssRunIssues(t testing.TB, v *Validator, raw string, keepDom6 bool, opts ...ValidateOption) []string {
	t.Helper()
	res, err := v.Validate(checkedCtx(t), []byte(raw), opts...)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, is := range res.Issues {
		if is.Severity == issue.SeverityInformation || (!keepDom6 && strings.Contains(is.Diagnostics, "dom-6")) {
			continue
		}
		got = append(got, pssLabel(is))
	}
	slices.Sort(got)
	return got
}

func pssWant(want ...string) []string {
	out := slices.Clone(want)
	slices.Sort(out)
	return out
}

func pssCheck(t testing.TB, got, want []string, raw string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("issues\n got: %q\nwant: %q\nfor %s", got, want, raw)
	}
}

// pssRecorder es un testing.TB que anota si se le informó un error, sin fallar la prueba que lo usa.
type pssRecorder struct {
	testing.TB
	failed bool
}

func (r *pssRecorder) Errorf(string, ...any) { r.failed = true }

// Metaprueba del comparador (M6): dos listas son iguales si tienen los mismos elementos las mismas veces; una
// entrada repetida es otro issue, no el mismo. Un caso en que dos issues idénticos se esperan es válido, y el
// comparador no puede darlos por uno solo.
func TestPrimitiveShadowCheckComparesTheIssuesAsAMultiset(t *testing.T) {
	for _, tt := range []struct {
		name      string
		got, want []string
		fails     bool
	}{
		{"equal", []string{"a", "b"}, []string{"a", "b"}, false},
		{"equal with a repeated issue", []string{"a", "a", "b"}, []string{"a", "a", "b"}, false},
		{"one more of a repeated issue", []string{"a", "a", "b"}, []string{"a", "b"}, true},
		{"one less of a repeated issue", []string{"a", "b"}, []string{"a", "a", "b"}, true},
		{"only repeats of one issue, with one expected", []string{"a", "a"}, []string{"a"}, true},
		{"only repeats of one issue, with two expected", []string{"a"}, []string{"a", "a"}, true},
		{"different issues", []string{"a"}, []string{"b"}, true},
		{"nothing against something", nil, []string{"a"}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := &pssRecorder{TB: t}
			pssCheck(r, tt.got, tt.want, "meta")
			if r.failed != tt.fails {
				t.Errorf("pssCheck(%q, %q) failed = %v, want %v", tt.got, tt.want, r.failed, tt.fails)
			}
		})
	}
}

// pssShadow es un "_x" que lleva data-absent-reason.
func pssShadow() string { return `{"extension":[` + pssDAR + `]}` }

// pssCase es un caso de la matriz de HL7: raw es el recurso, want lo que gofhir debe informar (igual en R4,
// R4B y R5, como HL7 en cada una: matrix.txt, matrix-round1.txt).
type pssCase struct {
	name, raw string
	want      []string
}

func pssMatrix() []pssCase {
	unk := pssUnk
	const (
		e = "error|"
		w = "warning|"
	)
	return []pssCase{
		// json.html#primitive: «_id» es la sombra del «id» y se valida como la de cualquier primitivo.
		// D1 (§1.5): HL7 da FHIR_RESOURCE_ID_CANT_BE_EXTENDED, que la especificación no escribe; gofhir no.
		{"res-root", `{"resourceType":"Patient","id":"p1","_id":` + pssShadow() + `,"active":true}`, nil},
		// §7.2 fila 2: HL7 agrega «Invalid Resource id ('null')»; json.html#primitive permite un primitivo solo con extension.
		{"res-root-noval", `{"resourceType":"Patient","_id":` + pssShadow() + `,"active":true}`, nil},
		// HL7: «Object must have some content», en Patient.id.
		{"res-root-empty", `{"resourceType":"Patient","id":"p1","_id":{},"active":true}`,
			pssWant(e + "STRUCTURE_EMPTY_OBJECT|Patient.id")},
		// HL7: «must be an object, not an Array», en Patient.id.
		{"res-root-array", `{"resourceType":"Patient","id":"p1","_id":[` + pssShadow() + `],"active":true}`,
			pssWant(e + "STRUCTURE_OBJECT_EXPECTED|Patient.id")},
		// §7.2 fila 5: HL7 informa «Unrecognized property 'zz'» en Patient.id; gofhir, como en toda sombra
		// (control _active.zz más abajo), en la propiedad.
		{"res-root-unk", `{"resourceType":"Patient","id":"p1","_id":{"zz":1},"active":true}`,
			pssWant(e + "STRUCTURE_UNKNOWN_ELEMENT|Patient._id.zz")},
		// Un «_id» con solo «id» no tiene extension: HL7 no da nada.
		{"res-root-idonly", `{"resourceType":"Patient","id":"p1","_id":{"id":"i1"},"active":true}`, nil},
		// §7.2 fila 6: HL7 da error, gofhir advertencia (igual que el control _active: ctl-unk2).
		{"res-root-unk2", `{"resourceType":"Patient","id":"p1","_id":{"extension":[` + unk + `]},"active":true}`,
			pssWant(w + "EXTENSION_UNKNOWN|Patient.id.extension[0]")},
		// D1; el otro error es el de la referencia (HL7: «Invalid Resource target type»).
		{"res-contained", `{"resourceType":"Patient","contained":[{"resourceType":"Basic","id":"b1","_id":` + pssShadow() +
			`,"code":{"text":"t"}}],"link":[{"other":{"reference":"#b1"},"type":"seealso"}]}`,
			pssWant(e + "REFERENCE_INVALID_TARGET|Patient.link[0].other")},
		// D1, en Bundle.entry.resource.
		{"res-bundle", `{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"urn:uuid:9b1e3f4a-0000-4000-8000-000000000001","resource":` +
			`{"resourceType":"Patient","id":"p1","_id":` + pssShadow() + `}}]}`, nil},
		// §7.2 fila 3: HL7 no da nada (defecto de HL7: element.html#id «The id element does not have extensions itself»,
		// R5 extensibility.html y ElementDefinition.representation); gofhir da el diagnóstico propio en el elemento base.
		// pat-1 es de HL7 también.
		{"bb-id", `{"resourceType":"Patient","contact":[{"id":"c1","_id":` + pssShadow() + `,"gender":"male"}]}`,
			pssWant(e+"CONSTRAINT_FAILED[pat-1]|Patient.contact[0]", e+pssXMLAttr+"|Patient.contact[0].id")},
		{"dt-id", `{"resourceType":"Patient","name":[{"id":"n1","_id":` + pssShadow() + `,"family":"F"}]}`,
			pssWant(e + pssXMLAttr + "|Patient.name[0].id")},
		{"dt-id-noval", `{"resourceType":"Patient","name":[{"_id":` + pssShadow() + `,"family":"F"}]}`,
			pssWant(e + pssXMLAttr + "|Patient.name[0].id")},
		{"ext-id", `{"resourceType":"Patient","extension":[{"id":"e1","_id":` + pssShadow() +
			`,"url":"http://hl7.org/fhir/StructureDefinition/patient-birthPlace","valueAddress":{"city":"X"}}]}`,
			pssWant(e + pssXMLAttr + "|Patient.extension[0].id")},
		// §7.2 fila 4: HL7 da solo el error del valor fijo (R5 escribe la regla; R4 y R4B, por inferencia declarada,
		// §4.1.2); gofhir da ese error y el diagnóstico propio, en el elemento base.
		{"ext-url", `{"resourceType":"Patient","extension":[{"url":"http://hl7.org/fhir/StructureDefinition/patient-birthPlace","_url":` +
			pssShadow() + `,"valueAddress":{"city":"X"}}]}`,
			pssWant(e+"FIXED_VALUE_EXTRA|Patient.extension[0].url", e+pssXMLAttr+"|Patient.extension[0].url")},
		// Testigos: la sombra de un primitivo de siempre, y un recurso con id.
		{"ctl-active", `{"resourceType":"Patient","active":true,"_active":` + pssShadow() + `}`, nil},
		{"ctl-root", `{"resourceType":"Patient","id":"p1","active":true}`, nil},
		{"ctl-unk2", `{"resourceType":"Patient","active":true,"_active":{"extension":[` + unk + `]}}`,
			pssWant(w + "EXTENSION_UNKNOWN|Patient.active.extension[0]")},
		// Previa y común a toda sombra (§7.2 fila 5): la propiedad desconocida se informa en el «_x».
		{"ctl-active-unkprop", `{"resourceType":"Patient","active":true,"_active":{"zz":1}}`,
			pssWant(e + "STRUCTURE_UNKNOWN_ELEMENT|Patient._active.zz")},
		// round1 (matrix-round1.txt): «_id» nulo. HL7: «must be an object, not a Null», en Patient.name[0].id.
		{"dt-id-null", `{"resourceType":"Patient","name":[{"id":"n1","_id":null,"family":"F"}]}`,
			pssWant(e + "STRUCTURE_OBJECT_EXPECTED|Patient.name[0].id")},
		// Una extensión desconocida en «_id» se informa como en el control (ctl-unk2), en la ruta de HL7
		// (Patient.name[0].id.extension[0]), y además la regla del atributo XML.
		{"dt-id-unk2", `{"resourceType":"Patient","name":[{"id":"n1","_id":{"extension":[` + unk + `]},"family":"F"}]}`,
			pssWant(w+"EXTENSION_UNKNOWN|Patient.name[0].id.extension[0]", e+pssXMLAttr+"|Patient.name[0].id")},
		{"dt-id-unkprop", `{"resourceType":"Patient","name":[{"id":"n1","_id":{"zz":1},"family":"F"}]}`,
			pssWant(e + "STRUCTURE_UNKNOWN_ELEMENT|Patient.name[0]._id.zz")},
		// «_id» con solo «id»: sin extension, no se aplica la regla del atributo XML (§4.1.2).
		{"dt-id-idonly", `{"resourceType":"Patient","name":[{"id":"n1","_id":{"id":"i1"},"family":"F"}]}`, nil},
		// Un ítem nulo antes en la sombra de un arreglo (HL7: Patient.name[0].given[1].id.extension[0]).
		{"given-null", `{"resourceType":"Patient","name":[{"family":"F","given":["a","b"],"_given":[null,{"_id":{"extension":[` + unk + `]}}]}]}`,
			pssWant(w+"EXTENSION_UNKNOWN|Patient.name[0].given[1].id.extension[0]", e+pssXMLAttr+"|Patient.name[0].given[1].id")},
		// Questionnaire.item.item es una contentReference a item: sus «id» y «linkId» llevan sombra
		// (HL7: item[0].item[0].id.extension[0] y .linkId.extension[0]).
		{"q-nested", `{"resourceType":"Questionnaire","status":"draft","item":[{"linkId":"1","type":"group","item":[{"linkId":"1.1","_linkId":{"extension":[` + unk +
			`]},"type":"string","id":"i","_id":{"extension":[` + unk + `]}}]}]}`,
			pssWant(w+"EXTENSION_UNKNOWN|Questionnaire.item[0].item[0].id.extension[0]",
				w+"EXTENSION_UNKNOWN|Questionnaire.item[0].item[0].linkId.extension[0]",
				e+pssXMLAttr+"|Questionnaire.item[0].item[0].id")},
		// §2.4: «_id» dentro de una sombra (la de un primitivo es un Element y tiene su «id»).
		// Sonda HL7 step5/: ver pssShadowInShadow.
		{"shadow-in-shadow", `{"resourceType":"Patient","active":true,"_active":{"id":"a1","_id":` + pssShadow() + `}}`,
			pssWant(e + pssXMLAttr + "|Patient.active.id")},
		// El recurso de un Parameters (HL7 7.0.10, step5/): «_id» vacío se informa en la ruta completa.
		{"parameters-resource-empty", `{"resourceType":"Parameters","parameter":[{"name":"p","resource":{"resourceType":"Patient","id":"p1","_id":{}}}]}`,
			pssWant(e + "STRUCTURE_EMPTY_OBJECT|Parameters.parameter[0].resource.id")},
		{"parameters-resource-ok", `{"resourceType":"Parameters","parameter":[{"name":"p","resource":{"resourceType":"Patient","id":"p1","_id":` + pssShadow() + `}}]}`, nil},
		// §4.1.6: la sombra de una variante de choice. «_valueString» (positivo) es la de un primitivo;
		// «_valueQuantity» (negativo) no existe: un tipo complejo no tiene sombra (json.html#primitive).
		{"obs-valueString-shadow", `{"resourceType":"Observation","status":"final","code":{"text":"x"},"valueString":"a","_valueString":` + pssShadow() + `}`, nil},
		{"obs-valueQuantity-shadow", `{"resourceType":"Observation","status":"final","code":{"text":"x"},"valueQuantity":{"value":1},"_valueQuantity":{"id":"x"}}`,
			pssWant(e + "STRUCTURE_UNKNOWN_ELEMENT|Observation._valueQuantity")},
	}
}

func TestPrimitiveShadowSystemTypes(t *testing.T) {
	for _, version := range crVersions {
		v := crValidator(t, version)
		for _, c := range pssMatrix() {
			t.Run(version+"/"+c.name, func(t *testing.T) {
				pssCheck(t, pssRun(t, v, c.raw), c.want, c.raw)
			})
		}
	}
}

// Metamórfico (§2.4): una extensión de URL desconocida en «_id» o «_url» se informa igual que la del control
// «_active» (mismo ID y severidad), en la ruta del elemento base seguida de .extension[0], como HL7.
func TestPrimitiveShadowUnknownExtensionLikeTheControl(t *testing.T) {
	for _, version := range crVersions {
		v := crValidator(t, version)
		control := pssRun(t, v, `{"resourceType":"Patient","active":true,"_active":{"extension":[`+pssUnk+`]}}`)
		if len(control) != 1 || !strings.HasPrefix(control[0], "warning|EXTENSION_UNKNOWN|Patient.active.extension[0]") {
			t.Fatalf("%s: control %q", version, control)
		}
		prefix := strings.TrimSuffix(control[0], "Patient.active.extension[0]")
		for _, tt := range []struct{ name, raw, path string }{
			{"Resource.id", `{"resourceType":"Patient","id":"p1","_id":{"extension":[` + pssUnk + `]}}`, "Patient.id"},
			{"contained Resource.id", `{"resourceType":"Patient","contained":[{"resourceType":"Basic","id":"b1","_id":{"extension":[` + pssUnk + `]},"code":{"text":"t"}}],"link":[{"other":{"reference":"#b1"},"type":"seealso"}]}`, "Patient.contained[0].id"},
			{"bundle entry Resource.id", `{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"urn:uuid:9b1e3f4a-0000-4000-8000-000000000001","resource":{"resourceType":"Patient","id":"p1","_id":{"extension":[` + pssUnk + `]}}}]}`, "Bundle.entry[0].resource.id"},
			{"Parameters.parameter.resource", `{"resourceType":"Parameters","parameter":[{"name":"p","resource":{"resourceType":"Patient","id":"p1","_id":{"extension":[` + pssUnk + `]}}}]}`, "Parameters.parameter[0].resource.id"},
			{"Element.id of a data type", `{"resourceType":"Patient","name":[{"id":"n1","_id":{"extension":[` + pssUnk + `]}}]}`, "Patient.name[0].id"},
			{"Element.id of a backbone", `{"resourceType":"Patient","contact":[{"id":"c1","_id":{"extension":[` + pssUnk + `]},"name":{"text":"x"}}]}`, "Patient.contact[0].id"},
			{"Element.id of an item of an array shadow", `{"resourceType":"Patient","name":[{"family":"F","given":["a","b"],"_given":[null,{"_id":{"extension":[` + pssUnk + `]}}]}]}`, "Patient.name[0].given[1].id"},
			{"Element.id of a contentReference", `{"resourceType":"Questionnaire","status":"draft","item":[{"linkId":"1","type":"group","item":[{"linkId":"1.1","type":"string","id":"i","_id":{"extension":[` + pssUnk + `]}}]}]}`, "Questionnaire.item[0].item[0].id"},
			{"Element.id of an extension", `{"resourceType":"Patient","extension":[{"id":"e1","_id":{"extension":[` + pssUnk + `]},"url":"http://hl7.org/fhir/StructureDefinition/patient-birthPlace","valueAddress":{"city":"X"}}]}`, "Patient.extension[0].id"},
			{"Extension.url", `{"resourceType":"Patient","extension":[{"url":"http://hl7.org/fhir/StructureDefinition/patient-birthPlace","_url":{"extension":[` + pssUnk + `]},"valueAddress":{"city":"X"}}]}`, "Patient.extension[0].url"},
		} {
			t.Run(version+"/"+tt.name, func(t *testing.T) {
				got := pssRun(t, v, tt.raw)
				if !slices.Contains(got, prefix+tt.path+".extension[0]") {
					t.Errorf("no %q among %q", prefix+tt.path+".extension[0]", got)
				}
			})
		}
	}
}

// json.html#primitive: la sombra de un primitivo es un Element y sus extension, Extension; lo que ahí no está definido
// se informa aunque el elemento sea un atributo XML (que además no admite extension: element.html#id). Una
// propiedad que Extension no define («zz») es desconocida en la sombra de «_active», en la de «_id» y en la de «_url»
// (M3): se informa igual que en el control, con la regla del atributo XML encima, y la extensión desconocida
// también (la otra fase la camina por separado).
func TestPrimitiveShadowOfAnXMLAttributeValidatesItsContent(t *testing.T) {
	const (
		e = "error|"
		w = "warning|"
	)
	zz := `{"extension":[{"url":"http://unknown.test/ext","zz":1,"valueString":"a"}]}`
	for _, version := range crVersions {
		v := crValidator(t, version)
		control := pssRun(t, v, `{"resourceType":"Patient","active":true,"_active":`+zz+`}`)
		wantControl := pssWant(e+"STRUCTURE_UNKNOWN_ELEMENT|Patient._active.extension[0].zz", w+"EXTENSION_UNKNOWN|Patient.active.extension[0]")
		if !slices.Equal(control, wantControl) {
			t.Fatalf("%s: control %q, want %q", version, control, wantControl)
		}
		for _, tt := range []struct {
			name, raw string
			want      []string
		}{
			{"Element.id", `{"resourceType":"Patient","name":[{"id":"n1","_id":` + zz + `,"family":"F"}]}`,
				pssWant(e+"STRUCTURE_UNKNOWN_ELEMENT|Patient.name[0]._id.extension[0].zz", w+"EXTENSION_UNKNOWN|Patient.name[0].id.extension[0]",
					e+pssXMLAttr+"|Patient.name[0].id")},
			{"Element.id of an item of an array shadow", `{"resourceType":"Patient","name":[{"family":"F","given":["a","b"],"_given":[null,{"_id":` + zz + `}]}]}`,
				pssWant(e+"STRUCTURE_UNKNOWN_ELEMENT|Patient.name[0]._given[1]._id.extension[0].zz", w+"EXTENSION_UNKNOWN|Patient.name[0].given[1].id.extension[0]",
					e+pssXMLAttr+"|Patient.name[0].given[1].id")},
		} {
			t.Run(version+"/"+tt.name, func(t *testing.T) {
				pssCheck(t, pssRun(t, v, tt.raw), tt.want, tt.raw)
			})
		}
		t.Run(version+"/Extension.url", func(t *testing.T) {
			raw := `{"resourceType":"Patient","extension":[{"url":"http://hl7.org/fhir/StructureDefinition/patient-birthPlace","_url":` + zz + `,"valueAddress":{"city":"X"}}]}`
			got := pssRun(t, v, raw)
			for _, want := range []string{e + "STRUCTURE_UNKNOWN_ELEMENT|Patient.extension[0]._url.extension[0].zz", e + pssXMLAttr + "|Patient.extension[0].url"} {
				if !slices.Contains(got, want) {
					t.Errorf("no %q among %q\nfor %s", want, got, raw)
				}
			}
		})
	}
}

// §5.1.3: el diagnóstico del atributo XML es un error de estructura, con el texto del plan en el elemento base.
// «{element}» es el nombre del elemento base («id», «url»), no el de la propiedad «_id» (decisión del paso 5, §9).
func TestPrimitiveShadowXMLAttributeDiagnostic(t *testing.T) {
	for _, version := range crVersions {
		v := crValidator(t, version)
		for _, tt := range []struct{ name, raw, path, element string }{
			{"Element.id", `{"resourceType":"Patient","name":[{"id":"n1","_id":` + pssShadow() + `,"family":"F"}]}`, "Patient.name[0].id", "id"},
			{"Extension.url", `{"resourceType":"Patient","extension":[{"url":"http://hl7.org/fhir/StructureDefinition/patient-birthPlace","_url":` + pssShadow() + `,"valueAddress":{"city":"X"}}]}`, "Patient.extension[0].url", "url"},
		} {
			t.Run(version+"/"+tt.name, func(t *testing.T) {
				res, err := v.Validate(checkedCtx(t), []byte(tt.raw))
				if err != nil {
					t.Fatal(err)
				}
				n := 0
				for _, is := range res.Issues {
					if is.MessageID != pssXMLAttr {
						continue
					}
					n++
					if is.Severity != issue.SeverityError || is.Code != issue.CodeStructure || is.Diagnostics != "Extensions are not allowed on '"+tt.element+"', which is represented as an XML attribute" ||
						!slices.Equal(is.Expression, []string{tt.path}) {
						t.Errorf("issue %+v, want an error of code structure at %s with the plan's text", is, tt.path)
					}
				}
				if n != 1 {
					t.Errorf("%d %s issues, want 1: %v", n, pssXMLAttr, res.Issues)
				}
			})
		}
	}
}

// Barrido (criterio 2 de §2.3; ele-1 §24.7): por cada elemento con hijos de cada recurso del núcleo, un objeto con
// todos los hijos (cada variante de una elección, por índice), la sombra «_x» de cada primitivo y valores con la
// forma JSON del tipo. Los tipos salen del snapshot, sin nombres. Ninguna propiedad es desconocida: la única que
// main informaba de más era «_id».
func TestPrimitiveShadowSweepHasNoUnknownElement(t *testing.T) {
	for _, version := range crVersions {
		t.Run(version, func(t *testing.T) {
			v := crValidator(t, version)
			reg := v.Registry()
			isPrimitive := func(code string) bool {
				if strings.HasPrefix(code, "http://hl7.org/fhirpath/System.") {
					return true
				}
				sd := reg.GetByType(code)
				return sd != nil && sd.Kind == "primitive-type"
			}
			value := func(code string) any {
				switch {
				case strings.HasPrefix(code, "http://hl7.org/fhirpath/System."):
					return "x"
				case code == "boolean":
					return true
				case slices.Contains([]string{"integer", "decimal", "positiveInt", "unsignedInt", "integer64"}, code):
					return 1
				}
				return "x"
			}
			var urls []string
			for _, u := range reg.AllURLs() {
				sd := reg.GetByURL(u)
				if sd != nil && sd.Kind == "resource" && !sd.Abstract && sd.Derivation == "specialization" && sd.Snapshot != nil {
					urls = append(urls, u)
				}
			}
			slices.Sort(urls)
			if len(urls) < 100 {
				t.Fatalf("only %d resource definitions", len(urls))
			}
			shadow := map[string]any{"extension": []any{map[string]any{"url": "http://e", "valueString": "x"}}}
			objects, unknown := 0, []string{}
			for _, u := range urls {
				els := reg.GetByURL(u).Snapshot.Element
				byPath := map[string]*registry.ElementDefinition{}
				parents := map[string]bool{}
				for i := range els {
					if _, ok := byPath[els[i].Path]; !ok {
						byPath[els[i].Path] = &els[i]
					}
					if dot := strings.LastIndex(els[i].Path, "."); dot > 0 {
						parents[els[i].Path[:dot]] = true
					}
				}
				parentList := make([]string, 0, len(parents))
				for p := range parents {
					parentList = append(parentList, p)
				}
				slices.Sort(parentList)
				for _, par := range parentList {
					if byPath[par] == nil {
						continue
					}
					var kids []*registry.ElementDefinition
					maxv := 1
					for i := range els {
						e := &els[i]
						if k := strings.LastIndex(e.Path, "."); k > 0 && e.Path[:k] == par && e.ContentReference == nil {
							kids = append(kids, e)
							if strings.HasSuffix(e.Path, "[x]") {
								maxv = max(maxv, len(e.Type))
							}
						}
					}
					for k := 0; k < maxv; k++ {
						obj := map[string]any{}
						for _, e := range kids {
							name := e.Path[strings.LastIndex(e.Path, ".")+1:]
							if len(e.Type) == 0 {
								continue
							}
							code := e.Type[k%len(e.Type)].Code
							if base, ok := strings.CutSuffix(name, "[x]"); ok {
								name = base + strings.ToUpper(code[:1]) + code[1:]
							}
							if code == "Resource" || code == "BackboneElement" || code == "Element" {
								continue
							}
							rep := e.Max != "1"
							wrap := func(x any) any {
								if rep {
									return []any{x}
								}
								return x
							}
							if !isPrimitive(code) {
								obj[name] = wrap(map[string]any{"extension": shadow["extension"]})
								continue
							}
							obj[name] = wrap(value(code))
							obj["_"+name] = wrap(shadow)
						}
						segs := strings.Split(par, ".")
						top := map[string]any{"resourceType": segs[0]}
						cur := top
						for i := 1; i < len(segs); i++ {
							ed := byPath[strings.Join(segs[:i+1], ".")]
							node := map[string]any{}
							if i == len(segs)-1 {
								node = obj
							}
							if ed != nil && ed.Max != "1" {
								cur[segs[i]] = []any{node}
							} else {
								cur[segs[i]] = node
							}
							cur = node
						}
						if len(segs) == 1 {
							for k, x := range obj {
								top[k] = x
							}
						}
						raw, err := json.Marshal(top)
						if err != nil {
							t.Fatal(err)
						}
						objects++
						res, err := v.Validate(checkedCtx(t), raw)
						if err != nil {
							t.Fatal(err)
						}
						for _, is := range res.Issues {
							if is.MessageID == string(issue.DiagStructureUnknownElement) {
								unknown = append(unknown, fmt.Sprintf("%s: %s", is.Expression, is.Diagnostics))
							}
						}
					}
				}
			}
			if objects < 1000 {
				t.Fatalf("only %d objects swept", objects)
			}
			if len(unknown) > 0 {
				slices.Sort(unknown)
				if len(unknown) > 10 {
					unknown = append(unknown[:10], "...")
				}
				t.Errorf("%d objects swept; unknown elements: %q", objects, unknown)
			}
		})
	}
}
