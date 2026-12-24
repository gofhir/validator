package validator

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
)

// Plan docs/plans/2026-12-18-unknown-key-resolver.md (v4 = §6), paso 5: pruebas en rojo antes del código.
//
// Una clave JSON es el nombre de un elemento (json.html: «the name of the property is the name of the element»;
// ElementDefinition.path separa los segmentos con `.`, así que un nombre no puede contener un punto). Una clave con
// punto (`contact.gender`), una que nombra un choice con su `[x]` (`value[x]`; formats.html#choice: en JSON el nombre
// lleva el tipo, `valueString`) o el prefijo `_` sobre cualquiera de las dos no es un elemento: es una propiedad
// desconocida. Hoy los tres resolvers (structural, primitive, fixedpattern) resuelven la clave literal contra byPath
// y la tratan como el elemento `Patient.contact.gender`.
//
// Los esperados salen solo de HL7 7.0.8 (probes/summary-hl7.txt, probes/r1/summary-hl7.txt y probes/r2/summary-hl7.txt
// de docs/plans/evidence/2026-12-18-unknown-key-resolver), iguales en R4, R4B y R5. HL7 informa `Unrecognized property
// '<clave>'` en el padre. Traducción de ubicaciones a gofhir: `Patient.contact[0]` queda igual; el comentario
// `/*Organization/o1*/` se omite. La paridad es de expresión, no de coordenadas.
//
// Expresión de la desconocida (plan §6.2). Va en la del padre si la clave no es nombre de elemento (tiene un punto o nombra un `[x]`); padre + "." + clave en las demás (por ejemplo la clave con comillas invertidas).
//
// Los errores residuos de §6.4 (ele-1, las del grupo 15, bdl-5, bdl-3a, pat-1, que-1/que-7, org-1, el tipo del destino)
// son de otros pasos, pero no se ignoran: por cada sonda y versión, el conjunto completo de errores de gofhir
// (error y fatal, ID + expresión) tiene que ser igual a las desconocidas más los residuos de ukResiduals, que salen solo
// de los resúmenes de HL7. Lo que HL7 informa y gofhir no (o al revés, o con otra ubicación) va en `diffs`, con su
// nota: una diferencia conocida de otro paso, nunca silenciosa.

const ukDir = "testdata/unknown_key_resolver"

// ukUnknown es una desconocida esperada: la expresión y la clave literal.
type ukUnknown struct{ expr, key string }

type ukCase struct {
	file string
	// want son las desconocidas esperadas (vacío: un control, sin ninguna).
	want []ukUnknown
	// nature es la cita de la especificación y de la línea de HL7 que fundamenta el caso.
	nature string
}

var ukCases = []ukCase{
	// --- Casos de referencia: sin clave desconocida (HL7: "(no errors)" o solo residuos).
	{"ctrl-pat-valid", nil, "control: Patient with a choice and valid objects; HL7: (no errors)"},
	{"ctrl-valid", nil, "control: Observation with a valid valueString and component; HL7: (no errors)"},
	{"ext-known-valid", nil, "control: valid known extension; HL7 gives only the extension-context residual (patient-birthTime)"},
	{"obs-shadow-valid", nil, "control: valueString with its _valueString shadow (json.html, primitives); HL7: (no errors)"},
	{"pat-shadow-valid", nil, "control: gender with its _gender shadow; HL7 gives only pat-1 (residual)"},
	{"q-recursive-valid", nil, "control: valid nested recursive item (contentReference); HL7: (no errors)"},

	// --- Clave con punto: no es un elemento (ElementDefinition.path). Se informa en el padre.
	{"pat-contact-name", []ukUnknown{{"Patient", "contact.name"}},
		"json.html: a property name is a single element name. HL7: `Patient | Unrecognized property 'contact.name'`"},
	{"pat-contact-gender-badcode", []ukUnknown{{"Patient", "contact.gender"}},
		"ElementDefinition.path: the dot separates segments, it is not part of a name. HL7 (r1): `Patient | Unrecognized property 'contact.gender'`; no code error on the value \"nope\""},
	{"pat-contact-gender-number", []ukUnknown{{"Patient", "contact.gender"}},
		"same; the value 5 gets no type error. HL7 (r1): `Patient | Unrecognized property 'contact.gender'`"},
	{"pat-contact-telecom-dotted", []ukUnknown{{"Patient.contact[0]", "telecom.value"}},
		"dotted key inside a nested object. HL7: `Patient.contact[0] | Unrecognized property 'telecom.value'`"},
	{"pat-full-path", []ukUnknown{{"Patient", "Patient.active"}},
		"the full path is not a name either. HL7: `Patient | Unrecognized property 'Patient.active'`"},
	{"pat-name-given", []ukUnknown{{"Patient.name[0]", "name.given"}},
		"HL7: `Patient.name[0] | Unrecognized property 'name.given'` (the ele-1 that follows is a residual)"},
	{"q-item-item-dotted", []ukUnknown{{"Questionnaire.item[0]", "item.linkId"}},
		"HL7: `Questionnaire.item[0] | Unrecognized property 'item.linkId'` (que-1 is a residual)"},
	{"q-recursive-dotted", []ukUnknown{{"Questionnaire.item[0].item[0]", "item.text"}},
		"recursive contentReference: the dotted key is unknown at the second level. HL7: `Questionnaire.item[0].item[0] | Unrecognized property 'item.text'`"},
	{"ext-known-dotted", []ukUnknown{{"Patient.extension[0]", "extension.url"}},
		"known extension with a dotted key. HL7: `Patient.extension[0] | Unrecognized property 'extension.url'`"},
	{"bundle-entry-dotted", []ukUnknown{{"Bundle.entry[0].resource", "contact.name"}},
		"resource inside an entry. HL7: `Bundle.entry[0].resource | Unrecognized property 'contact.name'` (bdl-5 is a residual)"},
	{"bundle-entry-key-dotted", []ukUnknown{{"Bundle.entry[0]", "resource.id"}},
		"HL7: `Bundle.entry[0] | Unrecognized property 'resource.id'` (bdl-5 and R5's bdl-3a are residuals)"},
	{"contained-dotted", []ukUnknown{{"Patient.contained[0]", "contact.name"}},
		"contained resource. HL7: `Patient.contained[0] | Unrecognized property 'contact.name'` (org-1 is a residual)"},

	// --- Clave que nombra un choice con `[x]`: formats.html#choice, en JSON el nombre lleva el tipo.
	{"obs-value-x", []ukUnknown{{"Observation", "value[x]"}},
		"formats.html#choice: `value[x]` is not a JSON name (it would be `valueString`). HL7: `Observation | Unrecognized property 'value[x]'`"},
	{"obs-value-x-obj", []ukUnknown{{"Observation", "value[x]"}},
		"same with an object value; no type errors on it. HL7: `Observation | Unrecognized property 'value[x]'`"},
	{"obs-component-value-x", []ukUnknown{{"Observation.component[0]", "value[x]"}},
		"HL7: `Observation.component[0] | Unrecognized property 'value[x]'`"},
	{"pat-deceased-x", []ukUnknown{{"Patient", "deceased[x]"}},
		"HL7: `Patient | Unrecognized property 'deceased[x]'`"},
	{"ext-value-x", []ukUnknown{{"Patient.extension[0]", "value[x]"}},
		"HL7: `Patient.extension[0] | Unrecognized property 'value[x]'` (ext-1 and the extension not found are residuals)"},
	{"ext-known-value-x", []ukUnknown{{"Patient.extension[0]", "value[x]"}},
		"HL7: `Patient.extension[0] | Unrecognized property 'value[x]'` (ext-1, the minimum of value[x] and the simple extension are residuals)"},
	{"contained-value-x", []ukUnknown{{"Patient.contained[0]", "value[x]"}},
		"HL7: `Patient.contained[0] | Unrecognized property 'value[x]'` (the target type is a residual)"},
	{"q-recursive-choice-x", []ukUnknown{{"Questionnaire.item[0].item[0].enableWhen[0]", "answer[x]"}},
		"HL7: `Questionnaire.item[0].item[0].enableWhen[0] | Unrecognized property 'answer[x]'` (que-7 and the minimum are residuals)"},

	// --- Clave sombra `_` sobre una clave que no es un nombre: la regla se aplica al nombre sin el `_`.
	{"obs-prim-ext-value-x", []ukUnknown{{"Observation", "_value[x]"}},
		"json.html: `_` is a primitive's shadow; `_value[x]` is not one. HL7: `Observation | Unrecognized property '_value[x]'`"},
	{"pat-prim-ext-dotted", []ukUnknown{{"Patient", "_contact.name"}},
		"HL7: `Patient | Unrecognized property '_contact.name'`"},
	{"pat-shadow-dotted", []ukUnknown{{"Patient", "_contact.gender"}},
		"HL7: `Patient | Unrecognized property '_contact.gender'`"},

	// --- Claves sin punto ni [x]: sin cambio, en padre + clave.
	{"backtick-key", []ukUnknown{{"Patient.`active`", "`active`"}},
		"a backticked key has no dot: an ordinary unknown name, at parent + key (§6.2). HL7: `Patient | Unrecognized property '`active`'`"},
	{"nested-resourcetype", []ukUnknown{{"Patient.contact[0].resourceType", "resourceType"}},
		"nested resourceType: a dotless name, an ordinary unknown (§6.2). HL7: `Patient.contact[0] | Unrecognized property 'resourceType'`"},
	{"contact-singleton-literal-index", []ukUnknown{{"Patient.contact[0]", "contact[0]"}},
		"the key `contact[0]` has no dot and is no [x]: parent + key, literal, though `contact` is normalized to an array (r3/summary-hl7.txt: `Patient | Unrecognized property 'contact[0]'`)"},
}

// ukIssue es un error que no es una desconocida: un ID estable (el ID del diagnóstico; para una constraint,
// "CONSTRAINT_FAILED:<clave>") y la expresión de gofhir.
type ukIssue struct{ id, expr string }

// ukDiff es una diferencia conocida entre HL7 y gofhir fuera de esta pieza (§1, §6.4), por versión ("" = las tres).
// El lado "hl7": HL7 lo informa y gofhir no. El lado "gofhir": gofhir lo informa y HL7 no lo informa igual (otra ubicación u
// otro texto). Los de gofhir entran en el conjunto esperado; los de HL7 se documentan.
type ukDiff struct {
	version, side string
	ukIssue
	note string
}

// ukExpect son los errores esperados de una sonda además de sus desconocidas.
type ukExpect struct {
	// residual: errores que HL7 y gofhir informan los dos, en todas las ediciones de FHIR (ubicación de HL7 traducida).
	residual []ukIssue
	// residualIn: igual, solo en esas ediciones.
	residualIn map[string][]ukIssue
	// diffs: diferencias conocidas.
	diffs []ukDiff
}

const (
	ukEle1       = "CONSTRAINT_FAILED:ele-1"
	ukEleMissing = "extension not found (group 15)"
)

// ukResiduals sale solo de los resúmenes de HL7 7.0.8 (summary-hl7.txt, r1/ y r2/ de las pruebas). Las ubicaciones de
// HL7 se traducen a la expresión de gofhir: `Patient.contained[0]/*Organization/o1*/` queda `Patient.contained[0]`.
var ukResiduals = map[string]ukExpect{
	// r3/summary-hl7.txt, contact-singleton-literal-index: "Patient.contact | The property contact must be a JSON Array, not an Object".
	"contact-singleton-literal-index": {residual: []ukIssue{{"STRUCTURE_ARRAY_EXPECTED", "Patient.contact"}}},
	// r2/summary-hl7.txt, ext-known-valid: "Patient | The extension .../patient-birthTime ... is not allowed to be used at this point".
	"ext-known-valid": {residual: []ukIssue{{"EXTENSION_INVALID_CONTEXT", "Patient"}}},
	// r2/summary-hl7.txt, pat-shadow-valid: "Patient.contact[0] | Constraint failed: pat-1".
	"pat-shadow-valid": {residual: []ukIssue{{"CONSTRAINT_FAILED:pat-1", "Patient.contact[0]"}}},

	// summary-hl7.txt, pat-name-given: "Patient.name[0] | Constraint failed: ele-1" (R4B lo informa dos veces, con el texto
	// de R4 y el de R5). El objeto no tiene más que la desconocida, así que HL7 no lo lee y no tiene ni valor ni hijos: gofhir
	// lo informa igual (plan ele1-unknown-only §17.4, §19). Los dos textos de R4B se afirman una vez cada uno en
	// TestUnknownKeyResolverEle1Texts.
	"pat-name-given": {
		residual:   []ukIssue{{ukEle1, "Patient.name[0]"}},
		residualIn: map[string][]ukIssue{"4.3.0": {{ukEle1, "Patient.name[0]"}}},
	},
	// summary-hl7.txt, q-item-item-dotted: "Questionnaire.item[0] | Constraint failed: que-1" solo en 4.0.1 (4.3.0 y
	// 5.0.0 no lo informan).
	"q-item-item-dotted": {residualIn: map[string][]ukIssue{"4.0.1": {{"CONSTRAINT_FAILED:que-1", "Questionnaire.item[0]"}}}},
	// r2/summary-hl7.txt, ext-known-dotted: "Patient | The extension ... patient-birthTime ... is not allowed".
	"ext-known-dotted": {residual: []ukIssue{{"EXTENSION_INVALID_CONTEXT", "Patient"}}},
	// r2/summary-hl7.txt, bundle-entry-dotted (líneas 3-6 en R4, 44-47 en R4B, 85-89 en R5): "Bundle.entry[0] | Constraint failed:
	// bdl-5" (y bdl-3a en "Bundle" en 5.0.0). Con la desconocida quitada, el recurso de la entrada queda sin contenido y gofhir
	// los informa también (plan ele1-unknown-only).
	"bundle-entry-dotted": {
		residual:   []ukIssue{{"CONSTRAINT_FAILED:bdl-5", "Bundle.entry[0]"}},
		residualIn: map[string][]ukIssue{"5.0.0": {{"CONSTRAINT_FAILED:bdl-3a", "Bundle"}}},
	},
	// r2/summary-hl7.txt, bundle-entry-key-dotted: bdl-5 en Bundle.entry[0], y bdl-3a en Bundle en 5.0.0; gofhir los
	// informa los dos.
	"bundle-entry-key-dotted": {
		residual:   []ukIssue{{"CONSTRAINT_FAILED:bdl-5", "Bundle.entry[0]"}},
		residualIn: map[string][]ukIssue{"5.0.0": {{"CONSTRAINT_FAILED:bdl-3a", "Bundle"}}},
	},
	// r2/summary-hl7.txt, contained-dotted: "Patient.contained[0]/*Organization/o1*/ | Constraint failed: org-1".
	"contained-dotted": {residual: []ukIssue{{"CONSTRAINT_FAILED:org-1", "Patient.contained[0]"}}},
	// summary-hl7.txt, ext-value-x: ext-1 en Patient.extension[0], y "The extension http://e.test/x could not be found
	// so is not allowed here", que gofhir no informa (grupo 15, las de extensión).
	"ext-value-x": {
		residual: []ukIssue{{"CONSTRAINT_FAILED:ext-1", "Patient.extension[0]"}},
		diffs:    []ukDiff{{"", "hl7", ukIssue{ukEleMissing, "Patient.extension[0]"}, "extension not found: group 15, out of scope"}},
	},
	// r2/summary-hl7.txt, ext-known-value-x: contexto de la extensión en Patient, y en Patient.extension[0] ext-1 y
	// "Extension.value[x]: minimum required = 1" (HL7 lo ubica en el padre y nombra value[x]; gofhir, en el elemento que
	// falta: Patient.extension[0].value[x]). Es el mismo error, un residuo compartido. "...definition is for a simple
	// extension" lo informa gofhir con otro ID y texto (EXTENSION_VALUE_REQUIRED), en la misma expresión.
	"ext-known-value-x": {
		residual: []ukIssue{
			{"EXTENSION_INVALID_CONTEXT", "Patient"},
			{"CONSTRAINT_FAILED:ext-1", "Patient.extension[0]"},
			{"CARDINALITY_MIN", "Patient.extension[0].value[x]"},
		},
		diffs: []ukDiff{
			{"", "hl7", ukIssue{"simple extension needs a value", "Patient.extension[0]"}, "HL7 words it as a simple-extension definition"},
			{"", "gofhir", ukIssue{"EXTENSION_VALUE_REQUIRED", "Patient.extension[0]"}, "same fact, another ID and text"},
		},
	},
	// r2/summary-hl7.txt, contained-value-x: "Patient.generalPractitioner[0] | Invalid Resource target type. Found Observation".
	"contained-value-x": {residual: []ukIssue{{"REFERENCE_INVALID_TARGET", "Patient.generalPractitioner[0]"}}},
	// r2/summary-hl7.txt, q-recursive-choice-x: que-7 en ...enableWhen[0] los dos, y "Questionnaire.item.enableWhen.answer[x]:
	// minimum required = 1" que HL7 ubica en enableWhen[0] y gofhir en el elemento que falta, enableWhen[0].answer[x].
	"q-recursive-choice-x": {
		residual: []ukIssue{
			{"CONSTRAINT_FAILED:que-7", "Questionnaire.item[0].item[0].enableWhen[0]"},
			{"CARDINALITY_MIN", "Questionnaire.item[0].item[0].enableWhen[0].answer[x]"},
		},
	},
}

var ukConstraintKey = regexp.MustCompile(`^Constraint failed: ([\w-]+):`)

// ukID es el ID estable de un error de gofhir: el del diagnóstico, y para una constraint también su clave.
func ukID(messageID, diagnostics string) string {
	if m := ukConstraintKey.FindStringSubmatch(diagnostics); m != nil {
		return messageID + ":" + m[1]
	}
	return messageID
}

func ukSorted(xs []ukIssue) []ukIssue {
	out := slices.Clone(xs)
	slices.SortFunc(out, func(a, b ukIssue) int { return strings.Compare(a.expr+"\x00"+a.id, b.expr+"\x00"+b.id) })
	return out
}

func TestUnknownKeyResolver(t *testing.T) {
	for _, version := range isaVersions {
		v := crValidator(t, version)
		for _, c := range ukCases {
			t.Run(version+"/"+c.file, func(t *testing.T) {
				body, err := os.ReadFile(filepath.Join(ukDir, c.file+".json"))
				if err != nil {
					t.Fatal(err)
				}
				res, err := v.Validate(checkedCtx(t), body)
				if err != nil {
					t.Fatal(err)
				}
				t.Log(c.nature)

				var got []ukUnknown
				var gotAll []ukIssue
				for _, is := range res.Issues {
					// Toda desconocida es un error, antes de cualquier filtro (también en las sondas de referencia).
					if is.MessageID == string(issue.DiagStructureUnknownElement) && is.Severity != issue.SeverityError {
						t.Errorf("unknown element %q has severity %q, want error", is.Diagnostics, is.Severity)
					}
					if is.Severity != issue.SeverityError && is.Severity != issue.SeverityFatal {
						continue
					}
					expr := ""
					if len(is.Expression) > 0 {
						expr = is.Expression[0]
					}
					gotAll = append(gotAll, ukIssue{ukID(is.MessageID, is.Diagnostics), expr})
					if is.MessageID != string(issue.DiagStructureUnknownElement) {
						continue
					}
					key := strings.TrimSuffix(strings.TrimPrefix(is.Diagnostics, "Unknown element '"), "'")
					if want := fmt.Sprintf("Unknown element '%s'", key); is.Diagnostics != want {
						t.Errorf("diagnostic %q, want %q", is.Diagnostics, want)
					}
					got = append(got, ukUnknown{expr, key})
				}
				less := func(a, b ukUnknown) int { return strings.Compare(a.expr+"\x00"+a.key, b.expr+"\x00"+b.key) }
				slices.SortFunc(got, less)
				want := slices.Clone(c.want)
				slices.SortFunc(want, less)
				if !slices.Equal(got, want) {
					t.Errorf("unknown element issues = %v, want %v", got, want)
				}

				// El conjunto completo de errores: las desconocidas, los residuos que HL7 y gofhir informan los dos y
				// las diferencias conocidas de gofhir. Un error de tipo, de código o de cardinalidad bajo la clave
				// desconocida no está en la lista y falla aquí.
				exp := []ukIssue{}
				for _, w := range c.want {
					exp = append(exp, ukIssue{string(issue.DiagStructureUnknownElement), w.expr})
				}
				r := ukResiduals[c.file]
				exp = append(exp, r.residual...)
				exp = append(exp, r.residualIn[version]...)
				for _, d := range r.diffs {
					if d.side == "gofhir" && (d.version == "" || d.version == version) {
						exp = append(exp, d.ukIssue)
					}
				}
				if g, w := ukSorted(gotAll), ukSorted(exp); !slices.Equal(g, w) {
					t.Errorf("error issues = %v, want %v", g, w)
				}
			})
		}
	}
}

// TestUnknownKeyResolverResidualsAreProbes dice que cada sonda de ukResiduals está en la tabla.
func TestUnknownKeyResolverResidualsAreProbes(t *testing.T) {
	in := map[string]bool{}
	for _, c := range ukCases {
		in[c.file] = true
	}
	for f := range ukResiduals {
		if !in[f] {
			t.Errorf("residuals for %s, which is not a probe", f)
		}
	}
}

// TestUnknownKeyResolverProbes dice que las 32 sondas copiadas están todas en la tabla.
func TestUnknownKeyResolverProbes(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(ukDir, "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 32 {
		t.Errorf("%d probe files, want 32", len(files))
	}
	in := map[string]bool{}
	for _, c := range ukCases {
		in[c.file] = true
	}
	for _, f := range files {
		name := strings.TrimSuffix(filepath.Base(f), ".json")
		if !in[name] {
			t.Errorf("probe %s is not in the table", name)
		}
	}
	if len(ukCases) != len(files) {
		t.Errorf("%d cases, %d files", len(ukCases), len(files))
	}
}
