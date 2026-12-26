package validator

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"flag"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/specs"
)

// Plan: docs/plans/2026-12-25-primitive-shadow-system-types.md §4.1.2, §5.1.3, §6.1.5, §6.1.6, §7.3 y §8.2.
//
// Lo que decide admitir la sombra y aplicar la regla del atributo XML sale de la definición del elemento y no de su
// nombre: el tipo FHIR (structuredefinition-fhir-type) y ElementDefinition.representation, con respaldo en la misma
// definición de la cadena de baseDefinition y, si falta en toda la cadena, en la definición del tipo del elemento
// padre (elementdefinition.html#ElementDefinition.representation; el comentario de «representation»: «profiles must
// reproduce what the base standard does»). Los modelos y perfiles de estas pruebas se arman en el código: su única
// fuente es la especificación, no HL7, salvo donde se cita una sonda (step5/).

const (
	pssSD       = "http://hl7.org/fhir/StructureDefinition/"
	pssEx       = "https://example.org/fhir/StructureDefinition/"
	pssFHIRType = "http://hl7.org/fhir/StructureDefinition/structuredefinition-fhir-type"
	pssSystem   = "http://hl7.org/fhirpath/System."
)

// pssEl es un elemento de un modelo lógico: code es el código del tipo, fhirType el valor de
// structuredefinition-fhir-type («» si no lo declara) y xmlAttr su representation.
type pssEl struct {
	name, code, fhirType string
	xmlAttr              bool
	repeats              bool   // max "*" en vez de "1"
	basePath             string // ElementDefinition.base.path si no es la ruta del propio elemento
}

func pssJSON(m map[string]any) []byte {
	b, err := json.Marshal(m)
	if err != nil {
		panic(err)
	}
	return b
}

func pssTypes(code, fhirType string) []any {
	t := map[string]any{"code": code}
	if fhirType != "" {
		t["extension"] = []any{map[string]any{"url": pssFHIRType, "valueUrl": fhirType}}
	}
	return []any{t}
}

func pssElement(path string, el pssEl) map[string]any {
	card, base := "1", path
	if el.repeats {
		card = "*"
	}
	if el.basePath != "" {
		base = el.basePath
	}
	e := map[string]any{"id": path, "path": path, "min": 0, "max": card, "type": pssTypes(el.code, el.fhirType), "base": map[string]any{"path": base, "min": 0, "max": card}}
	if el.xmlAttr {
		e["representation"] = []string{"xmlAttr"}
	}
	return e
}

// pssModel es un modelo lógico de tipo name, con url dada, cuyo snapshot tiene els. Con la url de HL7
// (pssSD+name) la validación lo toma como el tipo de «resourceType».
func pssModel(version, url, name, base, derivation string, els ...pssEl) []byte {
	snap := make([]any, 1, 1+len(els))
	snap[0] = map[string]any{"id": name, "path": name, "min": 0, "max": "*"}
	for _, el := range els {
		snap = append(snap, pssElement(name+"."+el.name, el))
	}
	return pssJSON(map[string]any{"resourceType": "StructureDefinition", "url": url, "name": name, "status": "active", "fhirVersion": version,
		"kind": "logical", "abstract": false, "type": name, "baseDefinition": base, "derivation": derivation,
		"snapshot": map[string]any{"element": snap}})
}

func pssSys(code string) string { return pssSystem + code }

// pssRunModel es pssRun sin el «Unknown element 'resourceType'» de un modelo lógico, que no es un recurso.
func pssRunModel(t testing.TB, v *Validator, raw string, opts ...ValidateOption) []string {
	t.Helper()
	got := pssRun(t, v, raw, opts...)
	return slices.DeleteFunc(got, func(s string) bool { return strings.HasSuffix(s, ".resourceType") })
}

// Una sombra se admite, y la regla del atributo XML se aplica, por lo que dice la definición del elemento, no por su
// nombre (M4): «rep» es xmlAttr y se llama como cualquier otro; «id» no lo es y se llama como el de Element.
// Un código System.* sin structuredefinition-fhir-type no admite sombra (§8.2.3), sea o no un tipo conocido.
func TestPrimitiveShadowFromTheDefinitionOfTheElement(t *testing.T) {
	const (
		e   = "error|"
		url = pssSD + "ShadowModel"
	)
	for _, version := range crVersions {
		model := pssModel(version, url, "ShadowModel", pssSD+"Base", "specialization",
			pssEl{name: "rep", code: pssSys("String"), fhirType: "code", xmlAttr: true},
			pssEl{name: "plain", code: pssSys("String"), fhirType: "string"},
			pssEl{name: "id", code: pssSys("String"), fhirType: "string"},
			pssEl{name: "noType", code: pssSys("String")},
			pssEl{name: "spurious", code: pssSys("bOoLeAn")},
			pssEl{name: "bool", code: pssSys("Boolean")},
		)
		v := crValidator(t, version, model)
		const dar = `{"extension":[` + pssDAR + `]}`
		for _, tt := range []struct {
			name, body string
			want       []string
		}{
			{"a shadow of a plain element", `"plain":"a","_plain":` + dar, nil},
			{"a shadow with no value", `"_plain":` + dar, nil},
			{"an empty shadow", `"plain":"a","_plain":{}`, pssWant(e + "STRUCTURE_EMPTY_OBJECT|ShadowModel.plain")},
			{"an array shadow", `"plain":"a","_plain":[` + dar + `]`, pssWant(e + "STRUCTURE_OBJECT_EXPECTED|ShadowModel.plain")},
			// representation del propio elemento: la regla sale de ahí y se informa en el elemento base.
			{"extensions on an element that is an XML attribute", `"rep":"a","_rep":` + dar, pssWant(e + pssXMLAttr + "|ShadowModel.rep")},
			{"an id on an element that is an XML attribute", `"rep":"a","_rep":{"id":"x"}`, nil},
			{"an id and extensions on an element that is an XML attribute", `"rep":"a","_rep":{"id":"x","extension":[` + pssDAR + `]}`,
				pssWant(e + pssXMLAttr + "|ShadowModel.rep")},
			// El valor no se quita: sigue validándose (un número donde va un string) y la regla también se informa.
			{"the value is kept", `"rep":5,"_rep":` + dar, pssWant(e+pssXMLAttr+"|ShadowModel.rep", e+"TYPE_WRONG_JSON_TYPE|ShadowModel.rep")},
			// Un elemento que se llama «id» y no es xmlAttr admite extension: la regla no sale del nombre.
			{"extensions on an element named id that is not an XML attribute", `"id":"a","_id":` + dar, nil},
			// §8.2.3: sin structuredefinition-fhir-type (ni respaldo) no hay tipo FHIR y no se admite la sombra,
			// aunque el código sea el de un tipo conocido (System.String) o uno inventado (System.bOoLeAn).
			{"a System type with no fhir-type", `"noType":"a","_noType":` + dar, pssWant(e + "STRUCTURE_UNKNOWN_ELEMENT|ShadowModel._noType")},
			{"a spurious System type", `"spurious":true,"_spurious":` + dar, pssWant(e + "STRUCTURE_UNKNOWN_ELEMENT|ShadowModel._spurious")},
			// El contrato de la coerción del valor no cambia: System.X sin fhir-type se lee como «x» (§6.1.2).
			{"the value of a System type with no fhir-type", `"noType":"a","bool":true`, nil},
			// HL7 también lee el texto «yes» como boolean (json.html#primitive; content-reference-primitives q-req-str).
			{"a wrong JSON type for a System.Boolean with no fhir-type", `"bool":"yes"`, pssWant(e+"TYPE_INVALID_FORMAT|ShadowModel.bool", e+"TYPE_WRONG_JSON_TYPE|ShadowModel.bool")},
		} {
			t.Run(version+"/"+tt.name, func(t *testing.T) {
				raw := `{"resourceType":"ShadowModel",` + tt.body + `}`
				pssCheck(t, pssRunModel(t, v, raw), tt.want, raw)
			})
		}
	}
}

// §6.1.5: el respaldo de representation sigue la cadena de baseDefinition (canónica), no el nombre de la ruta
// (M14). Dos modelos comparten «M.code» y difieren en xmlAttr; un perfil de cada uno repite el elemento sin
// representation. «base.path» es M.code en los dos: solo la cadena distingue.
func TestPrimitiveShadowRepresentationFollowsTheBaseDefinitionChain(t *testing.T) {
	const e = "error|"
	for _, version := range crVersions {
		const sys = "String"
		core := pssModel(version, pssSD+"M", "M", pssSD+"Base", "specialization", pssEl{name: "code", code: pssSys(sys), fhirType: "code"})
		withAttr := pssModel(version, pssEx+"m-attr", "M", pssSD+"M", "constraint", pssEl{name: "code", code: pssSys(sys), fhirType: "code", xmlAttr: true})
		without := pssModel(version, pssEx+"m-plain", "M", pssSD+"M", "constraint", pssEl{name: "code", code: pssSys(sys), fhirType: "code"})
		// Los perfiles repiten M.code sin representation (ni, en el segundo, fhir-type).
		profA := pssModel(version, pssEx+"m-attr-profile", "M", pssEx+"m-attr", "constraint", pssEl{name: "code", code: pssSys(sys), fhirType: "code"})
		profB := pssModel(version, pssEx+"m-plain-profile", "M", pssEx+"m-plain", "constraint", pssEl{name: "code", code: pssSys(sys), fhirType: "code"})
		v := crValidator(t, version, core, withAttr, without, profA, profB)
		const raw = `{"resourceType":"M","code":"a","_code":{"extension":[` + pssDAR + `]}}`
		t.Run(version+"/a profile of the model that is an XML attribute", func(t *testing.T) {
			pssCheck(t, pssRunModel(t, v, raw, ValidateWithProfile(pssEx+"m-attr-profile")), pssWant(e+pssXMLAttr+"|M.code"), raw)
		})
		t.Run(version+"/a profile of the model that is not", func(t *testing.T) {
			pssCheck(t, pssRunModel(t, v, raw, ValidateWithProfile(pssEx+"m-plain-profile")), nil, raw)
		})
	}
}

// §4.2 y §7.1.3: un perfil que omite representation y structuredefinition-fhir-type (su snapshot repite Patient.id y
// Patient.contact.id con solo el código System.String) toma ambos del mismo elemento de su baseDefinition: la sombra
// de «Patient.id» y la de «Patient.contact.id» se admiten, y la de la segunda es xmlAttr (la de «name.id» sale del
// tipo HumanName).
func TestPrimitiveShadowProfileThatOmitsRepresentationAndFHIRType(t *testing.T) {
	for _, version := range crVersions {
		profile := pssBareIDsProfile(t, version)
		v := crValidator(t, version, profile)
		raw := `{"resourceType":"Patient","meta":{"profile":["` + pssEx + `patient-bare-ids"]},"id":"p1","_id":` + pssShadow() +
			`,"name":[{"id":"n1","_id":` + pssShadow() + `,"family":"F"}],"contact":[{"id":"c1","_id":` + pssShadow() + `,"name":{"text":"x"}}]}`
		t.Run(version, func(t *testing.T) {
			got := pssRun(t, v, raw)
			want := pssWant("error|"+pssXMLAttr+"|Patient.name[0].id", "error|"+pssXMLAttr+"|Patient.contact[0].id")
			pssCheck(t, got, want, raw)
		})
	}
}

// §8.1.4 y §8.2.2: la url de una extensión anidada es xmlAttr, como la de la extensión (la hereda de Extension.url).
// «Extension.extension.url» no está en el snapshot de Extension (solo Extension, .id, .extension, .url y .value[x]):
// el perfil la escribe sin representation. La fase estructural baja a la definición del tipo Extension para validar
// la extensión anidada y no usa el elemento del perfil, por eso este caso no ejercita el respaldo del tipo del padre
// (lo hace TestPrimitiveShadowOfAnElementWithNothingButItsParentType).
func TestPrimitiveShadowRepresentationFromTheParentType(t *testing.T) {
	for _, version := range crVersions {
		profile := pssNestedExtension(version)
		v := crValidator(t, version, profile)
		raw := `{"resourceType":"Patient","extension":[{"url":"` + pssEx + `nested-ext","extension":[{"url":"inner","_url":` + pssShadow() + `,"valueString":"x"}]}]}`
		t.Run(version, func(t *testing.T) {
			got := pssRun(t, v, raw)
			if !slices.Contains(got, "error|"+pssXMLAttr+"|Patient.extension[0].extension[0].url") {
				t.Errorf("no %s at the nested extension's url among %q\nfor %s", pssXMLAttr, got, raw)
			}
			for _, g := range got {
				if strings.Contains(g, "STRUCTURE_UNKNOWN_ELEMENT") {
					t.Errorf("unknown element %q for %s", g, raw)
				}
			}
		})
	}
}

// §4.1.6 y §8.2.4: la sombra de una variante de choice que el perfil no permite sigue como en main: HL7 7.0.10
// informa un solo error, el tipo no permitido, igual con y sin «_valueString» (step5/hl7sum.txt:
// obs-q-profile-valueString y obs-q-profile-control, en las tres releases), y la sombra no cambia nada.
func TestPrimitiveShadowOfAChoiceTheProfileRestricts(t *testing.T) {
	for _, version := range crVersions {
		profile := pssObsQOnly(version)
		v := crValidator(t, version, profile)
		const head = `{"resourceType":"Observation","meta":{"profile":["` + pssEx + `obs-qonly"]},"status":"final","code":{"text":"x"},"valueString":"a"`
		t.Run(version, func(t *testing.T) {
			// HL7 (hl7sum.txt) da un solo error en las tres releases, con y sin la sombra: «definition allows for the type
			// Quantity but found type string» en el valor.
			want := pssWant("error|STRUCTURE_TYPE_NOT_ALLOWED|Observation.valueString")
			shadowed := head + `,"_valueString":` + pssShadow() + `}`
			control := pssRun(t, v, head+`}`)
			pssCheck(t, control, want, head+`}`)
			withShadow := pssRun(t, v, shadowed)
			pssCheck(t, withShadow, want, shadowed)
		})
	}
}

// §8.2.4 (verificado con HL7 7.0.10, step5/hl7sum.txt: ctxid-contact y ctxid-name): una extensión cuyo contexto es
// exactamente «id» tiene su contexto en un elemento de tipo FHIR «id», no «string». En R4B y R5, HumanName.id es
// «id» y Patient.contact.id es «string»; en R4 los dos son «string». Por eso, en «_id», EXTENSION_INVALID_CONTEXT
// sale en Patient.contact[0].id (las tres releases) y en Patient.name[0].id solo en R4 (M12).
func TestPrimitiveShadowContextUsesTheFHIRType(t *testing.T) {
	for _, version := range crVersions {
		v := crValidator(t, version, pssContextIDExtension(version))
		ext := `{"url":"` + contextExtBase + `id","valueString":"v"}`
		for _, tt := range []struct {
			name, raw, path string
			invalid         bool
		}{
			{"Patient.contact.id", `{"resourceType":"Patient","contact":[{"id":"c1","_id":{"extension":[` + ext + `]},"name":{"text":"x"}}]}`, "Patient.contact[0].id", true},
			{"HumanName.id", `{"resourceType":"Patient","name":[{"id":"n1","_id":{"extension":[` + ext + `]},"family":"F"}]}`, "Patient.name[0].id", version == "4.0.1"},
		} {
			t.Run(version+"/"+tt.name, func(t *testing.T) {
				got := pssRun(t, v, tt.raw)
				has := slices.ContainsFunc(got, func(s string) bool { return strings.HasSuffix(s, "|EXTENSION_INVALID_CONTEXT|"+tt.path) })
				if has != tt.invalid {
					t.Errorf("EXTENSION_INVALID_CONTEXT at %s = %v, want %v among %q\nfor %s", tt.path, has, tt.invalid, got, tt.raw)
				}
			})
		}
	}
}

// §8.2.4 con el perfil patient-bare-ids (sus Patient.id y Patient.contact.id declaran solo System.String): el contexto
// «id» de una extensión se decide con el tipo FHIR que declara la base del elemento, el mismo que usa la admisión de
// la sombra, no con el de la coerción del código. Patient.id es «id» en las tres releases (R5 y R4B lo declaran; el
// de R4 publica «string» y la errata de pkg/registry/errata.go lo corrige a «id», resource.html: «id : id»);
// HumanName.id es «string» en R4 e «id» en R4B y R5, y Patient.contact.id es «string» en las tres (snapshots
// embebidos del núcleo). El perfil debe dar lo mismo que el núcleo en cada posición.
func TestPrimitiveShadowContextOfAProfileThatOmitsTheFHIRType(t *testing.T) {
	for _, version := range crVersions {
		v := crValidator(t, version, pssContextIDExtension(version), pssBareIDsProfile(t, version))
		ext := `{"url":"` + contextExtBase + `id","valueString":"v"}`
		shadow := `{"extension":[` + ext + `]}`
		r4 := version == "4.0.1"
		for _, tt := range []struct {
			name, body, path string
			invalid          bool
		}{
			{"Patient.id", `"id":"p1","_id":` + shadow, "Patient.id", false},
			{"Patient.name.id", `"name":[{"id":"n1","_id":` + shadow + `,"family":"F"}]`, "Patient.name[0].id", r4},
			{"Patient.contact.id", `"contact":[{"id":"c1","_id":` + shadow + `,"name":{"text":"x"}}]`, "Patient.contact[0].id", true},
		} {
			for _, profile := range []string{"", `"meta":{"profile":["` + pssEx + `patient-bare-ids"]},`} {
				label := "core"
				if profile != "" {
					label = "bare profile"
				}
				t.Run(version+"/"+tt.name+"/"+label, func(t *testing.T) {
					raw := `{"resourceType":"Patient",` + profile + tt.body + `}`
					got := pssRun(t, v, raw)
					has := slices.ContainsFunc(got, func(s string) bool { return strings.HasSuffix(s, "|EXTENSION_INVALID_CONTEXT|"+tt.path) })
					if has != tt.invalid {
						t.Errorf("EXTENSION_INVALID_CONTEXT at %s = %v, want %v among %q\nfor %s", tt.path, has, tt.invalid, got, raw)
					}
				})
			}
		}
	}
}

// §6.1.6: dos oráculos independientes de que FHIRPath y las extension caminan la sombra de un elemento System.*
// (M7 y M8): una invariante «id.extension.exists()» sobre el elemento que tiene el «id», con y sin «_id»; y una
// invariante dentro de la extensión que falla solo si se camina la extensión de «_id», igual que la de «_active».
func TestPrimitiveShadowIsWalkedByInvariantsAndExtensions(t *testing.T) {
	const (
		bad   = pssEx + "bad-ext"
		e     = "error|"
		fails = e + "CONSTRAINT_FAILED[bad-1]|"
	)
	for _, version := range crVersions {
		v := crValidator(t, version, pssInvariantProfile(version, "name-id-ext", "Patient", "Patient.name"), pssInvariantProfile(version, "patient-id-ext", "Patient", "Patient"), pssBadExtension(version))
		invariant := func(profile, raw string) []string {
			return slices.DeleteFunc(pssRun(t, v, `{"resourceType":"Patient","meta":{"profile":["`+pssEx+profile+`"]},`+raw+`}`),
				func(s string) bool { return !strings.Contains(s, "pssn-1") })
		}
		t.Run(version+"/invariant on an element with an id, with the shadow", func(t *testing.T) {
			if got := invariant("name-id-ext", `"name":[{"id":"n1","_id":`+pssShadow()+`,"family":"F"}]`); len(got) != 0 {
				t.Errorf("the invariant fails with an extension on the id: %q", got)
			}
		})
		t.Run(version+"/invariant on an element with an id, without the shadow", func(t *testing.T) {
			got := invariant("name-id-ext", `"name":[{"id":"n1","family":"F"}]`)
			if want := pssWant(e + "CONSTRAINT_FAILED[pssn-1]|Patient.name[0]"); !slices.Equal(got, want) {
				t.Errorf("invariant issues %q, want %q", got, want)
			}
		})
		t.Run(version+"/invariant on a resource, with the shadow", func(t *testing.T) {
			if got := invariant("patient-id-ext", `"id":"p1","_id":`+pssShadow()); len(got) != 0 {
				t.Errorf("the invariant fails with an extension on the id: %q", got)
			}
		})
		t.Run(version+"/invariant on a resource, without the shadow", func(t *testing.T) {
			got := invariant("patient-id-ext", `"id":"p1"`)
			if want := pssWant(e + "CONSTRAINT_FAILED[pssn-1]|Patient"); !slices.Equal(got, want) {
				t.Errorf("invariant issues %q, want %q", got, want)
			}
		})
		badShadow := `{"extension":[{"url":"` + bad + `","valueString":"v"}]}`
		controlRaw := `{"resourceType":"Patient","active":true,"_active":` + badShadow + `}`
		t.Run(version+"/an extension's own invariant", func(t *testing.T) {
			if control := pssRun(t, v, controlRaw); !slices.Contains(control, fails+"Patient.active.extension[0]") {
				t.Fatalf("the control does not walk the extension: %q", control)
			}
			for _, tt := range []struct{ name, raw, path string }{
				{"Resource.id", `{"resourceType":"Patient","id":"p1","_id":` + badShadow + `}`, "Patient.id.extension[0]"},
				{"Element.id", `{"resourceType":"Patient","name":[{"id":"n1","_id":` + badShadow + `,"family":"F"}]}`, "Patient.name[0].id.extension[0]"},
				{"Extension.url", `{"resourceType":"Patient","extension":[{"url":"http://hl7.org/fhir/StructureDefinition/patient-birthPlace","_url":` + badShadow + `,"valueAddress":{"city":"X"}}]}`,
					"Patient.extension[0].url.extension[0]"},
			} {
				if got := pssRun(t, v, tt.raw); !slices.Contains(got, fails+tt.path) {
					t.Errorf("%s: no %s among %q\nfor %s", tt.name, fails+tt.path, got, tt.raw)
				}
			}
		})
	}
}

// §7.2 fila 7 y §6.1.3: «_id: null» en un recurso contenido quita el «id» y el «_id», como en HL7 (que informa el
// mismo error de forma en la misma ruta, round3/). Lo que sigue es lo previo del recurso huérfano (el control
// «contained-noid» da exactamente lo mismo en main): dom-3 en R4 y R4B y nada en R5, la referencia que no
// resuelve, ref-1 y dom-6 en el recurso y en el contenido (r3-main.jsonl, r3-proto.jsonl). Se compara con el
// control, dom-6 incluida, y el error de forma es lo único que se agrega.
func TestPrimitiveShadowNullIdInAContainedResource(t *testing.T) {
	const (
		e       = "error|"
		control = `{"resourceType":"Patient","contained":[{"resourceType":"Basic","code":{"text":"t"}}],"generalPractitioner":[{"reference":"#b1"}]}`
		idNull  = `{"resourceType":"Patient","contained":[{"resourceType":"Basic","id":"b1","_id":null,"code":{"text":"t"}}],"generalPractitioner":[{"reference":"#b1"}]}`
	)
	for _, version := range crVersions {
		v := crValidator(t, version)
		want := pssWant(e+"CONSTRAINT_FAILED[ref-1]|Patient.generalPractitioner[0]", e+"REFERENCE_CONTAINED_NOT_FOUND|Patient.generalPractitioner[0].reference",
			"warning|CONSTRAINT_FAILED[dom-6]|Patient", "warning|CONSTRAINT_FAILED[dom-6]|Patient.contained[0]")
		if version != "5.0.0" {
			want = pssWant(append(want, e+"CONSTRAINT_FAILED[dom-3]|Patient")...)
		}
		t.Run(version+"/control", func(t *testing.T) { pssCheck(t, pssRunWithDom6(t, v, control), want, control) })
		t.Run(version+"/_id null", func(t *testing.T) {
			pssCheck(t, pssRunWithDom6(t, v, idNull), pssWant(append(slices.Clone(want), e+"STRUCTURE_OBJECT_EXPECTED|Patient.contained[0].id")...), idNull)
		})
	}
}

// element.html#id y ElementDefinition.representation: la regla del atributo XML es de la definición del elemento y
// vale para cada ítem de la sombra de un elemento que se repite (json.html#primitive: la sombra de un arreglo es un
// arreglo de objetos y nulos, uno por valor). El modelo tiene un elemento «rep» repetido, xmlAttr, de un tipo
// primitivo de FHIRPath (O2 y O5: cada ítem con extension se informa, en su índice, y uno que solo trae «id» o es
// nulo no).
func TestPrimitiveShadowOfARepeatingXMLAttribute(t *testing.T) {
	const (
		e   = "error|"
		url = pssSD + "ShadowRepeating"
	)
	ext := `{"extension":[` + pssDAR + `]}`
	for _, version := range crVersions {
		v := crValidator(t, version, pssModel(version, url, "ShadowRepeating", pssSD+"Base", "specialization",
			pssEl{name: "rep", code: pssSys("String"), fhirType: "code", xmlAttr: true, repeats: true}))
		for _, tt := range []struct {
			name, body string
			want       []string
		}{
			{"every item with extensions", `"rep":["a","b"],"_rep":[` + ext + `,` + ext + `]`,
				pssWant(e+pssXMLAttr+"|ShadowRepeating.rep[0]", e+pssXMLAttr+"|ShadowRepeating.rep[1]")},
			{"three items, the last two", `"rep":["a","b","c"],"_rep":[null,` + ext + `,` + ext + `]`,
				pssWant(e+pssXMLAttr+"|ShadowRepeating.rep[1]", e+pssXMLAttr+"|ShadowRepeating.rep[2]")},
			{"only the second item", `"rep":["a","b"],"_rep":[null,` + ext + `]`, pssWant(e + pssXMLAttr + "|ShadowRepeating.rep[1]")},
			{"only the first item", `"rep":["a","b"],"_rep":[` + ext + `,null]`, pssWant(e + pssXMLAttr + "|ShadowRepeating.rep[0]")},
			{"an item with only an id", `"rep":["a","b"],"_rep":[{"id":"x"},` + ext + `]`, pssWant(e + pssXMLAttr + "|ShadowRepeating.rep[1]")},
			{"no item with extensions", `"rep":["a","b"],"_rep":[{"id":"x"},null]`, nil},
		} {
			t.Run(version+"/"+tt.name, func(t *testing.T) {
				raw := `{"resourceType":"ShadowRepeating",` + tt.body + `}`
				pssCheck(t, pssRunModel(t, v, raw), tt.want, raw)
			})
		}
	}
}

// §6.1.5 (elementdefinition.html#ElementDefinition.base): ElementDefinition.base.path es el mismo elemento en la
// definición de la que se deriva. Un modelo B derivado de A (especialización) cuyo elemento «B.code» declara
// «A.code» como su base y no trae representation toma la de A (O3); la raíz de B no tiene tipo, de modo que solo
// base.path lo encuentra (el id «B.code» no está en A). Con una A que no es xmlAttr, no hay regla.
func TestPrimitiveShadowRepresentationFollowsTheBasePath(t *testing.T) {
	for _, version := range crVersions {
		a := pssModel(version, pssSD+"A", "A", pssSD+"Base", "specialization", pssEl{name: "code", code: pssSys("String"), fhirType: "code", xmlAttr: true})
		b := pssModel(version, pssSD+"B", "B", pssSD+"A", "specialization", pssEl{name: "code", code: pssSys("String"), fhirType: "code", basePath: "A.code"})
		plainA := pssModel(version, pssSD+"PlainA", "PlainA", pssSD+"Base", "specialization", pssEl{name: "code", code: pssSys("String"), fhirType: "code"})
		plainB := pssModel(version, pssSD+"PlainB", "PlainB", pssSD+"PlainA", "specialization", pssEl{name: "code", code: pssSys("String"), fhirType: "code", basePath: "PlainA.code"})
		v := crValidator(t, version, a, b, plainA, plainB)
		const ext = `"_code":{"extension":[` + pssDAR + `]}`
		t.Run(version+"/a base that is an XML attribute", func(t *testing.T) {
			raw := `{"resourceType":"B","code":"a",` + ext + `}`
			pssCheck(t, pssRunModel(t, v, raw), pssWant("error|"+pssXMLAttr+"|B.code"), raw)
		})
		t.Run(version+"/a base that is not", func(t *testing.T) {
			raw := `{"resourceType":"PlainB","code":"a",` + ext + `}`
			pssCheck(t, pssRunModel(t, v, raw), nil, raw)
		})
	}
}

// §8.1.4 y §8.2.2: el «id» de un elemento hijo de un backbone de un modelo lógico, escrito con solo el código System.String
// (sin base, sin representation y sin structuredefinition-fhir-type), toma ambos del hijo del mismo nombre en la
// definición del tipo de su padre (BackboneElement.id: string, xmlAttr) (M16 y M17). Ninguna definición de la que el
// modelo se deriva (Base, que no existe) tiene el elemento, ni por id ni por base.path: solo el tipo del padre lo dice.
// (Un perfil de Patient que escribe «Patient.name.id» no llega a este camino: la fase estructural baja a la
// definición de HumanName para validar name[0], y no usa el elemento del perfil.)
func TestPrimitiveShadowOfAnElementWithNothingButItsParentType(t *testing.T) {
	const url = pssSD + "ShadowHop"
	for _, version := range crVersions {
		v := crValidator(t, version, pssModel(version, url, "ShadowHop", pssSD+"Base", "specialization",
			pssEl{name: "sub", code: "BackboneElement"},
			pssEl{name: "sub.id", code: pssSys("String")},
			pssEl{name: "sub.val", code: "string"}))
		// El valor «val» evita ele-1 (un elemento con solo su id no tiene contenido).
		raw := `{"resourceType":"ShadowHop","sub":{"id":"n1","val":"x","_id":` + pssShadow() + `}}`
		t.Run(version, func(t *testing.T) {
			pssCheck(t, pssRunModel(t, v, raw), pssWant("error|"+pssXMLAttr+"|ShadowHop.sub.id"), raw)
		})
	}
}

// Las definiciones de las pruebas, una función cada una para que -shadow-dump las escriba para HL7.

// pssCoreDefinition es la StructureDefinition name del núcleo embebido de la versión.
func pssCoreDefinition(t testing.TB, version, name string) map[string]any {
	t.Helper()
	for _, data := range specs.GetPackages(version)[:1] {
		gz, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		tr := tar.NewReader(gz)
		for {
			h, err := tr.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatal(err)
			}
			if h.Name != "package/StructureDefinition-"+name+".json" {
				continue
			}
			var sd map[string]any
			if err := json.NewDecoder(tr).Decode(&sd); err != nil {
				t.Fatal(err)
			}
			return sd
		}
	}
	t.Fatalf("no definition of %s in the core of %s", name, version)
	return nil
}

// pssBareIDsProfile es un perfil de Patient con snapshot propio, como el de una herramienta que no copia lo que
// la base ya dice: sus elementos Patient.id y Patient.contact.id no traen structuredefinition-fhir-type ni
// representation. (El validador de HL7 no genera el snapshot de un differential que repite el código System.String:
// «invalid constrained type», step5/hl7sum2.txt, por eso el snapshot es explícito.)
func pssBareIDsProfile(t testing.TB, version string) []byte {
	sd := pssCoreDefinition(t, version, "Patient")
	sd["url"], sd["id"], sd["name"] = pssEx+"patient-bare-ids", "patient-bare-ids", "PatientBareIds"
	sd["derivation"], sd["baseDefinition"] = "constraint", pssSD+"Patient"
	delete(sd, "differential")
	delete(sd, "text")
	stripped := 0
	for _, e := range sd["snapshot"].(map[string]any)["element"].([]any) {
		el := e.(map[string]any)
		if el["path"] != "Patient.id" && el["path"] != "Patient.contact.id" {
			continue
		}
		delete(el, "representation")
		for _, ty := range el["type"].([]any) {
			delete(ty.(map[string]any), "extension")
		}
		stripped++
	}
	if stripped != 2 {
		t.Fatalf("%d elements stripped in the snapshot of Patient, want 2", stripped)
	}
	return pssJSON(sd)
}

// pssNestedExtension es un perfil de Extension con una extensión anidada cuya url no trae representation: la
// cadena de baseDefinition (Extension) no tiene «Extension.extension.url».
func pssNestedExtension(version string) []byte {
	el := func(path string, extra map[string]any) map[string]any {
		e := map[string]any{"id": path, "path": path, "min": 0, "max": "1", "base": map[string]any{"path": path, "min": 0, "max": "1"}}
		for k, x := range extra {
			e[k] = x
		}
		return e
	}
	return pssJSON(map[string]any{"resourceType": "StructureDefinition", "url": pssEx + "nested-ext", "name": "NestedExt", "status": "active",
		"fhirVersion": version, "kind": "complex-type", "abstract": false, "type": "Extension", "baseDefinition": pssSD + "Extension", "derivation": "constraint",
		"context": []any{map[string]any{"type": "element", "expression": "Patient"}},
		"snapshot": map[string]any{"element": []any{
			el("Extension", map[string]any{"max": "*", "type": []any{map[string]any{"code": "Extension"}}}),
			el("Extension.id", map[string]any{"representation": []string{"xmlAttr"}, "type": pssTypes(pssSys("String"), "string")}),
			el("Extension.extension", map[string]any{"max": "*", "type": []any{map[string]any{"code": "Extension"}}}),
			el("Extension.extension.url", map[string]any{"min": 1, "type": pssTypes(pssSys("String"), "uri")}),
			el("Extension.url", map[string]any{"min": 1, "type": pssTypes(pssSys("String"), "uri"), "fixedUri": pssEx + "nested-ext", "representation": []string{"xmlAttr"}}),
			el("Extension.value[x]", map[string]any{"max": "0", "type": []any{map[string]any{"code": "string"}}}),
		}}})
}

// pssObsQOnly es un perfil de Observation que limita value[x] a Quantity.
func pssObsQOnly(version string) []byte {
	return pssJSON(map[string]any{"resourceType": "StructureDefinition", "url": pssEx + "obs-qonly", "name": "ObsQOnly", "status": "active",
		"fhirVersion": version, "kind": "resource", "abstract": false, "type": "Observation", "baseDefinition": pssSD + "Observation", "derivation": "constraint",
		"differential": map[string]any{"element": []any{
			map[string]any{"id": "Observation", "path": "Observation"},
			map[string]any{"id": "Observation.value[x]", "path": "Observation.value[x]", "type": []any{map[string]any{"code": "Quantity"}}},
		}}})
}

// pssContextIDExtension es una extensión cuyo contexto es exactamente «id».
func pssContextIDExtension(version string) []byte {
	def := contextExtension("id", elementContext("id"))
	return []byte(strings.Replace(string(def), `"fhirVersion":"4.0.1"`, `"fhirVersion":"`+version+`"`, 1))
}

// pssInvariantProfile es un perfil de typ con la invariante «id.extension.exists()» en path.
func pssInvariantProfile(version, name, typ, path string) []byte { //nolint:unparam // typ names the profiled type; every case profiles Patient
	els := []any{map[string]any{"id": typ, "path": typ}}
	constrained := map[string]any{"id": path, "path": path, "constraint": []any{map[string]any{"key": "pssn-1", "severity": "error",
		"human": "the id has an extension", "expression": "id.extension.exists()"}}}
	if path == typ {
		els = []any{constrained}
	} else {
		els = append(els, constrained)
	}
	return pssJSON(map[string]any{"resourceType": "StructureDefinition", "url": pssEx + name, "name": name, "status": "active",
		"fhirVersion": version, "kind": "resource", "abstract": false, "type": typ, "baseDefinition": pssSD + typ, "derivation": "constraint",
		"differential": map[string]any{"element": els}})
}

// pssBadExtension es una extensión cuya invariante falla siempre que se la camina.
func pssBadExtension(version string) []byte {
	const bad = pssEx + "bad-ext"
	return pssJSON(map[string]any{"resourceType": "StructureDefinition", "url": bad, "name": "BadExt", "status": "active", "fhirVersion": version,
		"kind": "complex-type", "abstract": false, "type": "Extension", "baseDefinition": pssSD + "Extension", "derivation": "constraint",
		"context": []any{map[string]any{"type": "element", "expression": "Element"}},
		"differential": map[string]any{"element": []any{
			map[string]any{"id": "Extension", "path": "Extension", "constraint": []any{map[string]any{"key": "bad-1", "severity": "error",
				"human": "fails whenever it is walked", "expression": "value.empty()"}}},
			map[string]any{"id": "Extension.url", "path": "Extension.url", "fixedUri": bad},
		}}})
}

var shadowDump = flag.String("shadow-dump", "", "write the definitions of TestPrimitiveShadow* to <dir>/ig-<name>-<version>.json, for HL7's validator")

// TestPrimitiveShadowDumpDefinitions escribe las definiciones de estas pruebas, para repetir los casos con HL7
// (java -jar validator_cli.jar <casos> -ig <definición>...). Solo corre con -shadow-dump.
func TestPrimitiveShadowDumpDefinitions(t *testing.T) {
	if *shadowDump == "" {
		t.Skip("run with -shadow-dump=<dir>")
	}
	for _, version := range crVersions {
		for name, def := range map[string][]byte{
			"bare-ids": pssBareIDsProfile(t, version), "nested-ext": pssNestedExtension(version), "obs-qonly": pssObsQOnly(version),
			"ctx-id": pssContextIDExtension(version), "bad-ext": pssBadExtension(version),
			"name-id-ext":    pssInvariantProfile(version, "name-id-ext", "Patient", "Patient.name"),
			"patient-id-ext": pssInvariantProfile(version, "patient-id-ext", "Patient", "Patient"),
		} {
			if err := os.WriteFile(filepath.Join(*shadowDump, "ig-"+name+"-"+version+".json"), def, 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
}
