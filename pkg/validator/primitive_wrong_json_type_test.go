package validator

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
)

// Plan docs/plans/2026-12-07-primitive-wrong-json-type.md (v4), paso 5: pruebas en rojo antes del código.
//
// Un primitivo escrito con el tipo JSON equivocado (json.html, R4 §2.6.2 y R5 §2.1.6.4: boolean es true/false;
// integer, decimal, positiveInt y unsignedInt son números; todo otro primitivo, integer64 de R5 incluido, es un
// string) se informa UNA vez como TYPE_WRONG_JSON_TYPE, en la ruta como está escrita, y después se sigue validando el
// texto del valor, como HL7 (plan §1, decisión del usuario 1). El error de tipo no cuenta al decidir un slice
// (decisión 2).
//
// Los esperados salen de HL7 7.0.8 (docs/plans/evidence/2026-12-07-primitive-wrong-json-type/probes/summary-hl7.txt y
// probes2/summary-hl7.txt; los casos nuevos, de las corridas de HL7 7.0.8 que describe cada grupo de abajo), nunca de
// correr gofhir. Cada hallazgo de HL7 se traduce al ID de gofhir que representa la misma regla:
//   - «Error parsing JSON: the primitive value must be a ...»  ->  TYPE_WRONG_JSON_TYPE ("type")
//   - «The value provided ('42') was not found in the value set» (y su compañero «The System URI could not be
//     determined...», que gofhir junta en uno)  ->  BINDING_* ("binding"). Se confirmó el ID corriendo gofhir con la
//     variante bien tipada ("gender":"42"): BINDING_REQUIRED.
//   - «Not a valid date format», «Boolean values must be 'true' or 'false'», «The value 'dos' is not a valid
//     integer», «value is less than permitted minimum value of 1/0»  ->  TYPE_INVALID_* ("format"). Se confirmó con
//     los valores bien tipados ("birthDate":"2020.5", "order":0, "size":-1): TYPE_INVALID_FORMAT.
//   - «This property must be a simple value, not an Array/Object» y «_given must be an object»  ->  "shape".
//   - «This element does not match any known slice»  ->  SLICING_NO_MATCH ("not-slice").
//   - «a matching slice is required, but not found»  ->  SLICING_CARDINALITY_MIN ("slice-min", sin comparar la ruta:
//     HL7 da el recurso y gofhir el slice).
//
// DIFERENCIAS CONOCIDAS, fuera de este incremento (no se comparan; una por una):
//   - (Cerrada por el plan ele1-unknown-only) Un objeto o un arreglo donde va un primitivo: HL7 da además `ele-1` en el padre
//     que queda vacío; arr-in-single-string y obj-in-string lo fijan ahora, con la forma y ningún error de tipo.
//   - Reglas de URL de una Extension desconocida o de ejemplo (num-in-ext-valueString): HL7 da «could not be found» y
//     «Example URLs are not allowed»; gofhir da un warning, que no se compara.
//   - Identifier.system «must be an absolute reference» (num-in-uri-relative): la regla es de otro incremento
//     (ADR-007, TestIdentifierSystemAbsolute*, que fija que el "42" coaccionado la da, como HL7); aquí no se compara.
//   - Attachment.size «Stated Attachment Size -1 is not valid» (size-str-neg): gofhir no tiene la regla.
//   - Los casos de Coverage (pos-num-0, pos-str-*) solo en R4 y R4B: Coverage cambió en R5 (payor, kind) y su ruido no
//     es de este incremento.
//   - `1e2` como número JSON en un integer (int-num-exp): HL7 lo rechaza, gofhir no; previo.
//   - size-num-big: HL7 7.0.8 se cae (probes2/crash); sin esperado.
//   - Diferencia deliberada (plan §10): el `regex` de integer de R5 acepta "+2"; gofhir lo coacciona a su forma
//     canónica 2 y no da error de formato, mientras HL7 dice «'+2' is not a valid integer». En R4 y R4B "+2" es
//     inválido en los dos.
//   - `reference: 42` (num-in-reference): HL7 no da nada más que el error de tipo; gofhir da REFERENCE_INVALID_FORMAT
//     para la referencia bien tipada "42" (medido; previo, no tiene que ver con el tipo JSON), y por eso se deja
//     fuera. Lo que importa aquí es que desaparezca el falso `ref-1`.
//   - Solo se comparan errores: los warnings (dom-6, mejores prácticas, extensión desconocida) no.

const pwDir = "testdata/primitive_wrong_json_type"

var pwR4s = []string{"4.0.1", "4.3.0"}

func pwType(e string) irIssue   { return irIssue{"type", e} }
func pwFormat(e string) irIssue { return irIssue{"format", e} }
func pwBind(e string) irIssue   { return irIssue{"binding", e} }
func pwShape(e string) irIssue  { return irIssue{"shape", e} }

// pwNone es «ningún error» (distinto de nil, que en r5 significa «igual que en R4 y R4B»).
var pwNone = []irIssue{}

// pwIssue traduce un issue de gofhir a los términos del encabezado.
func pwIssue(is issue.Issue) irIssue {
	expr := ""
	if len(is.Expression) > 0 {
		expr = is.Expression[0]
	}
	switch {
	case is.MessageID == string(issue.DiagTypeWrongJSONType):
		return irIssue{"type", expr}
	case is.MessageID == string(issue.DiagSlicingCardinalityMin):
		return irIssue{"slice-min", ""}
	case strings.Contains(is.Diagnostics, "is a primitive: it must be a simple value"),
		strings.Contains(is.Diagnostics, "must be a JSON object, not a primitive"):
		return irIssue{"shape", expr}
	}
	return dkIssue(is)
}

// pwErrors son los errores de res (sin los IDs de drop), como «tipo @ expresión», ordenados.
func pwErrors(res *issue.Result, drop []string) []string {
	var out []irIssue
	for _, is := range res.Issues {
		if is.Severity != issue.SeverityError && is.Severity != issue.SeverityFatal {
			continue
		}
		if slices.Contains(drop, is.MessageID) {
			continue
		}
		out = append(out, pwIssue(is))
	}
	return irKeys(out)
}

func pwRead(t testing.TB, rel ...string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(append([]string{pwDir}, rel...)...))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// pwValidator es el validador de la versión con los perfiles de las sondas (profiles/*-<versión>.json).
func pwValidator(t testing.TB, version string) *Validator {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(pwDir, "profiles", "*-"+version+".json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no profiles for %s in %s: %v", version, pwDir, err)
	}
	slices.Sort(files)
	defs := make([][]byte, 0, len(files))
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		defs = append(defs, b)
	}
	return crValidator(t, version, defs...)
}

func pwValidate(t testing.TB, v *Validator, body []byte) *issue.Result {
	t.Helper()
	res, err := v.Validate(checkedCtx(t), body)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// pwCase es una sonda de HL7: lo que gofhir debe dar (errores) en cada versión.
type pwCase struct {
	file     string    // en testdata/primitive_wrong_json_type/cases
	src      string    // de dónde sale lo esperado
	want     []irIssue // R4, R4B y R5
	r5       []irIssue // si no es nil, lo esperado en R5
	r4b      []irIssue // si no es nil, lo esperado en R4B (HL7 informa ele-1 dos veces: con el texto de R4 y el de R5)
	versions []string  // nil: las tres
	drop     []string  // IDs de issues que se dejan fuera (diferencia previa declarada)
}

func (c pwCase) wantFor(version string) []irIssue {
	if version == "5.0.0" && c.r5 != nil {
		return c.r5
	}
	if version == "4.3.0" && c.r4b != nil {
		return c.r4b
	}
	return c.want
}

func (c pwCase) runs(version string) bool {
	return c.versions == nil || slices.Contains(c.versions, version)
}

var pwCases = []pwCase{
	// Número donde va un string (json.html: «string» para todo primitivo salvo boolean y los numéricos). HL7 sigue
	// con el texto: "42" y "true" como código fallan el binding requerido; como id, family y reference son válidos.
	{file: "num-in-code-bad", src: "probes num-in-code-bad: tipo + valor '42' fuera del value set requerido",
		want: []irIssue{pwType("Patient.gender"), pwBind("Patient.gender")}},
	{file: "bool-in-code-bad", src: "probes bool-in-code-bad: tipo + valor 'true' fuera del value set",
		want: []irIssue{pwType("Patient.gender"), pwBind("Patient.gender")}},
	{file: "num-in-string", src: "probes num-in-string: solo el tipo ('42' es un string válido)",
		want: []irIssue{pwType("Patient.name[0].family")}},
	{file: "bool-in-string", src: "probes bool-in-string",
		want: []irIssue{pwType("Patient.name[0].family")}},
	{file: "num-in-contact-name", src: "probes num-in-contact-name: pat-1 ve el valor coaccionado, sin ele-1 ni pat-1",
		want: []irIssue{pwType("Patient.contact[0].name.family")}},
	{file: "num-in-id-ok", src: "probes num-in-id-ok: '42' es un id válido",
		want: []irIssue{pwType("Patient.id")}},
	{file: "num-in-date", src: "probes num-in-date: '2020' es una fecha válida",
		want: []irIssue{pwType("Patient.birthDate")}},
	{file: "float-in-date", src: "probes float-in-date: «Not a valid date format: '2020.5'»",
		want: []irIssue{pwType("Patient.birthDate"), pwFormat("Patient.birthDate")}},
	{file: "num-in-dateTime-bad", src: "probes num-in-dateTime-bad: «Not a valid date/time format: '12'»",
		want: []irIssue{pwType("Patient.deceasedDateTime"), pwFormat("Patient.deceasedDateTime")}},
	{file: "num-in-uri-relative", src: "probes num-in-uri-relative: solo el tipo (ver diferencias: Identifier.system)",
		want: []irIssue{pwType("Patient.identifier[0].system")},
		drop: []string{string(issue.DiagTypeIdentifierSystemNotAbsolute)}},
	{file: "num-in-reference", src: "probes num-in-reference: solo el tipo, sin el falso ref-1 (ver diferencias)",
		want: []irIssue{pwType("Patient.generalPractitioner[0].reference")},
		drop: []string{string(issue.DiagReferenceInvalidFormat)}},
	{file: "num-in-ext-valueString", src: "probes num-in-ext-valueString (ver diferencias: URL de extensión)",
		want: []irIssue{pwType("Patient.extension[0].valueString")}},
	{file: "pos-ext-known", src: "probes2 pos-ext-known: extensión conocida, valor '42' válido",
		want: []irIssue{pwType("Patient.extension[0].valueString")}},
	{file: "num-negative-in-positiveInt", src: `probes num-negative-in-positiveInt: valueInteger "-1" es un integer válido`,
		want: []irIssue{pwType("Observation.valueInteger")}},

	// String y número donde va un booleano (datatypes.html#boolean: true | false).
	{file: "num-in-boolean", src: "probes num-in-boolean: «Boolean values must be 'true' or 'false'» sobre '1'",
		want: []irIssue{pwType("Patient.active"), pwFormat("Patient.active")}},
	{file: "str-in-boolean-bad", src: `probes str-in-boolean-bad: "yes"`,
		want: []irIssue{pwType("Patient.active"), pwFormat("Patient.active")}},
	{file: "str-in-boolean-ok", src: `probes str-in-boolean-ok: "true" es un booleano válido`,
		want: []irIssue{pwType("Patient.active")}},
	{file: "pos-choice-bool-bad", src: `probes2 pos-choice-bool-bad: value[x] con "no"`,
		want: []irIssue{pwType("Patient.deceasedBoolean"), pwFormat("Patient.deceasedBoolean")}},
	{file: "pos-choice-bool", src: `probes2 pos-choice-bool: value[x] con "false"`,
		want: []irIssue{pwType("Patient.deceasedBoolean")}},
	{file: "pos-ext-bool", src: `probes2 pos-ext-bool: "true" junto a una extensión`,
		want: []irIssue{pwType("Patient.active")}},

	// String donde va un número (datatypes.html#integer, #decimal): el texto debe cumplir el formato del tipo.
	{file: "str-in-integer-ok", src: `probes str-in-integer-ok: "2" es un integer válido`,
		want: []irIssue{pwType("Patient.multipleBirthInteger")}},
	{file: "str-in-integer-bad", src: `probes str-in-integer-bad: «The value 'dos' is not a valid integer»`,
		want: []irIssue{pwType("Patient.multipleBirthInteger"), pwFormat("Patient.multipleBirthInteger")}},
	{file: "num-float-in-integer", src: "probes num-float-in-integer: 2.5 es un número JSON: solo el formato, sin error de tipo",
		want: []irIssue{pwFormat("Patient.multipleBirthInteger")}},
	{file: "int-str-1dot0", src: `probes2 int-str-1dot0: «The value '1.0' is not a valid integer»`,
		want: []irIssue{pwType("Patient.multipleBirthInteger"), pwFormat("Patient.multipleBirthInteger")}},
	{file: "int-str-space", src: `probes2 int-str-space: " 2" no cumple el formato`,
		want: []irIssue{pwType("Patient.multipleBirthInteger"), pwFormat("Patient.multipleBirthInteger")}},
	// "+2": en R4 y R4B no es un integer (regex de la definición); en R5 el regex lo acepta y gofhir lo coacciona a 2
	// (plan §10): diferencia deliberada con HL7, que lo rechaza en las tres.
	{file: "int-str-plus2", src: `probes2 int-str-plus2 (R5: diferencia deliberada, plan §10)`,
		want: []irIssue{pwType("Patient.multipleBirthInteger"), pwFormat("Patient.multipleBirthInteger")},
		r5:   []irIssue{pwType("Patient.multipleBirthInteger")}},
	{file: "dec-num-150", src: "probes2 dec-num-150: control, número bien tipado",
		want: pwNone},
	{file: "dec-str-150", src: `probes2 dec-str-150: "1.50" es un decimal válido`,
		want: []irIssue{pwType("Observation.valueQuantity.value")}},
	{file: "dec-str-exp", src: `probes2 dec-str-exp: "1e2" es un decimal válido (regex de decimal)`,
		want: []irIssue{pwType("Observation.valueQuantity.value")}},
	{file: "dec-str-abc", src: `probes2 dec-str-abc: «The value 'abc' is not a valid decimal»`,
		want: []irIssue{pwType("Observation.valueQuantity.value"), pwFormat("Observation.valueQuantity.value")}},

	// positiveInt (Coverage.order, R4 y R4B) y unsignedInt (Attachment.size, R4 y R4B) son números; en R5 size es
	// integer64: un string (json.html R5 §2.1.6.4).
	{file: "pos-num-0", versions: pwR4s, src: "probes2 pos-num-0: número 0 bien tipado, «less than permitted minimum value of 1»",
		want: []irIssue{pwFormat("Coverage.order")}},
	{file: "pos-str-0", versions: pwR4s, src: `probes2 pos-str-0: tipo + mínimo`,
		want: []irIssue{pwType("Coverage.order"), pwFormat("Coverage.order")}},
	{file: "pos-str-2", versions: pwR4s, src: `probes2 pos-str-2: "2" es un positiveInt válido`,
		want: []irIssue{pwType("Coverage.order")}},
	{file: "pos-str-neg", versions: pwR4s, src: `probes2 pos-str-neg: "-1"`,
		want: []irIssue{pwType("Coverage.order"), pwFormat("Coverage.order")}},
	{file: "size-str-100", src: `probes2 size-str-100: R4/R4B unsignedInt "100" solo el tipo; R5 integer64 "100", nada`,
		want: []irIssue{pwType("Patient.photo[0].size")}, r5: pwNone},
	{file: "size-num-100", src: `probes2 size-num-100: R4/R4B 100 bien tipado; R5 integer64 100 debe ser string`,
		want: pwNone, r5: []irIssue{pwType("Patient.photo[0].size")}},
	{file: "size-str-neg", src: `probes2 size-str-neg: R4/R4B tipo + mínimo 0; R5 "-1" es un integer64 válido (ver diferencias: Attachment.size)`,
		want: []irIssue{pwType("Patient.photo[0].size"), pwFormat("Patient.photo[0].size")}, r5: pwNone},

	// Posiciones: ítem de un arreglo, el primitivo y su _x, un contenido y un recurso de un Bundle.
	{file: "pos-array-item", src: "probes2 pos-array-item: ítem 0 de given",
		want: []irIssue{pwType("Patient.name[0].given[0]")}},
	{file: "pos-array-x", src: "probes2 pos-array-x: given[0] con su _given alineado",
		want: []irIssue{pwType("Patient.name[0].given[0]")}},
	{file: "pos-prim-x", src: "probes2 pos-prim-x: birthDate 2020 con su _birthDate",
		want: []irIssue{pwType("Patient.birthDate")}},
	{file: "pos-bundle", src: "probes2 pos-bundle: recurso de una entry, tipo + binding",
		want: []irIssue{pwType("Bundle.entry[0].resource.gender"), pwBind("Bundle.entry[0].resource.gender")}},
	{file: "pos-contained", src: "probes2 pos-contained: recurso contenido, tipo + binding",
		want: []irIssue{pwType("Patient.contained[0].gender"), pwBind("Patient.contained[0].gender")}},

	// Composición con otras ediciones (plan §9.2): un borrado prevalece sobre la coerción del mismo ítem.
	// given [42,"tail"] con _given [7,null]: el ítem 0 se quita por su _given malformado; HL7 da solo la forma de _given.
	{file: "pos-array-bad-x", src: "probes2 pos-array-bad-x: el ítem 0 se quita; sin error de tipo para él",
		want: []irIssue{pwShape("Patient.name[0].given")}},
	// given ["head",42] con _given [7,null]: se quita el ítem 0; el 42 sigue: un error de tipo, en given[1] (la ruta
	// como está escrita), y se valida como "42".
	{file: "pos-array-bad-x-2", src: "probes2 pos-array-bad-x-2: forma + un solo error de tipo, el del ítem escrito en el índice 1",
		want: []irIssue{pwShape("Patient.name[0].given"), pwType("Patient.name[0].given[1]")}},

	// Literal de un número en un string (plan §8.2): la presencia del error de tipo; el texto, en TestPrimitiveWrongJSONTypeKeepsTheSourceText.
	{file: "str-num-1dot0", src: "probes2 str-num-1dot0", want: []irIssue{pwType("Patient.name[0].family")}},
	{file: "str-num-big", src: "probes2 str-num-big", want: []irIssue{pwType("Patient.name[0].family")}},
	{file: "str-num-negzero", src: "probes2 str-num-negzero", want: []irIssue{pwType("Patient.name[0].family")}},

	// Un objeto o un arreglo donde va un primitivo: la forma, y ele-1 en el padre que queda vacío, como HL7 7.0.8
	// (docs/plans/evidence/2026-12-07-primitive-wrong-json-type/probes/summary-hl7.txt: arr-in-single-string líneas 3-4 (R4), 65-67
	// (R4B, dos veces: el texto de R4 y el de R5) y 129-130 (R5); obj-in-string líneas 51-52, 114-116 y 177-178). Sin error de tipo.
	{file: "arr-in-single-string", src: "probes arr-in-single-string: forma + ele-1 del padre (summary-hl7.txt:3-4,65-67,129-130)",
		want: []irIssue{pwShape("Patient.name[0].family"), {"constraint:ele-1", "Patient.name[0]"}},
		r4b:  []irIssue{pwShape("Patient.name[0].family"), {"constraint:ele-1", "Patient.name[0]"}, {"constraint:ele-1", "Patient.name[0]"}}},
	{file: "obj-in-string", src: "probes obj-in-string: forma + ele-1 del padre (summary-hl7.txt:51-52,114-116,177-178)",
		want: []irIssue{pwShape("Patient.name[0].family"), {"constraint:ele-1", "Patient.name[0]"}},
		r4b:  []irIssue{pwShape("Patient.name[0].family"), {"constraint:ele-1", "Patient.name[0]"}, {"constraint:ele-1", "Patient.name[0]"}}},
	{file: "control", src: "probes control", want: pwNone},
}

// Los 51 casos de las sondas: cada archivo de testdata tiene su fila, salvo los que las diferencias declaran fuera
// (int-num-exp) y los de los tests de más abajo.
var pwNotInTable = []string{"int-num-exp"}

func TestPrimitiveWrongJSONTypeEveryProbeIsCovered(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(pwDir, "cases", "*.json"))
	if err != nil || len(files) != 51 {
		t.Fatalf("%d probe files (%v), want 51", len(files), err)
	}
	have := map[string]bool{}
	for _, c := range pwCases {
		have[c.file] = true
	}
	for _, f := range files {
		name := strings.TrimSuffix(filepath.Base(f), ".json")
		if !have[name] && !slices.Contains(pwNotInTable, name) {
			t.Errorf("probe %s has no row in pwCases (and is not declared out of scope)", name)
		}
	}
	if len(pwCases)+len(pwNotInTable) != len(files) {
		t.Errorf("%d rows + %d out of scope != %d files", len(pwCases), len(pwNotInTable), len(files))
	}
}

// Plan §3 (criterio de salida) y §4.1: las sondas × R4, R4B y R5 dan en gofhir los hallazgos de HL7 7.0.8, con el
// error de tipo exactamente una vez y en la ruta como está escrita, y sin lo que HL7 no da (SLICING_*, ref-1).
func TestPrimitiveWrongJSONTypeMatchesHL7(t *testing.T) {
	for _, version := range crVersions {
		v := pwValidator(t, version)
		for _, c := range pwCases {
			if !c.runs(version) {
				continue
			}
			t.Run(version+"/"+c.file, func(t *testing.T) {
				res := pwValidate(t, v, pwRead(t, "cases", c.file+".json"))
				want := irKeys(slices.Clone(c.wantFor(version)))
				if got := pwErrors(res, c.drop); !slices.Equal(got, want) {
					t.Errorf("%s\n got: %q\nwant: %q\n%s", c.src, got, want, bjDump(res))
				}
			})
		}
	}
}

// pwKeyOf es la última propiedad de una expresión como está escrita (sin índice), o "" si termina en un índice.
func pwKeyOf(expr string) string {
	if strings.HasSuffix(expr, "]") {
		return ""
	}
	return expr[strings.LastIndex(expr, ".")+1:]
}

// Plan §2.4 y §4.5: el error de tipo lleva la línea y la columna de la propiedad en la fuente, como los demás
// issues de un primitivo (primitive_location_test.go: la columna es el offset 0-indexado del final del nombre de la
// propiedad más uno), en el texto de una línea y en el mismo con sangría. Un ítem de un arreglo solo comprueba la línea.
func TestPrimitiveWrongJSONTypeLocation(t *testing.T) {
	for _, version := range crVersions {
		v := pwValidator(t, version)
		for _, c := range pwCases {
			if !c.runs(version) {
				continue
			}
			var typeExpr string
			for _, w := range c.wantFor(version) {
				if w.Kind == "type" {
					typeExpr = w.Expression
				}
			}
			if typeExpr == "" {
				continue
			}
			raw := pwRead(t, "cases", c.file+".json")
			var pretty bytes.Buffer
			if err := json.Indent(&pretty, raw, "", "  "); err != nil {
				t.Fatal(err)
			}
			for form, body := range map[string][]byte{"one line": raw, "indented": pretty.Bytes()} {
				t.Run(version+"/"+c.file+"/"+form, func(t *testing.T) {
					res := pwValidate(t, v, body)
					var got *issue.Issue
					for i := range res.Issues {
						if res.Issues[i].MessageID == string(issue.DiagTypeWrongJSONType) {
							got = &res.Issues[i]
						}
					}
					if got == nil || got.Location == nil {
						t.Fatalf("no type issue with a location: %s", bjDump(res))
					}
					key := pwKeyOf(typeExpr)
					if key == "" { // ítem de un arreglo: la línea del ítem
						if form == "one line" && got.Location.Line != 1 {
							t.Errorf("location %+v, want line 1", got.Location)
						}
						return
					}
					text := string(body)
					end := strings.LastIndex(text, `"`+key+`"`) + len(key) + 2
					wantLine := 1 + strings.Count(text[:end], "\n")
					wantCol := end - (strings.LastIndex(text[:end], "\n") + 1) + 1
					if got.Location.Line != wantLine || got.Location.Column != wantCol {
						t.Errorf("location %d:%d, want %d:%d (just after the name of %s)", got.Location.Line, got.Location.Column, wantLine, wantCol, key)
					}
				})
			}
		}
	}
}

// Plan §4.4: con el texto del valor válido para su tipo, el recurso mal tipado da los mismos issues (ID, severidad,
// ruta y texto) que el bien tipado, más exactamente un TYPE_WRONG_JSON_TYPE. Los campos old y new son el texto exacto del valor
// en el archivo de la sonda.
//
// La última columna (dropped) marca los casos en que el valor mal tipado se quita por otra edición antes de coaccionarse (su _x
// malformado, plan §9.2): HL7 no da error de tipo para él, así que el mal tipado da 0 y no 1.
var pwMetamorphic = []struct {
	file, old, new string
	versions       []string
	dropped        bool
}{
	{"bool-in-code-bad", `"gender": true`, `"gender": "true"`, nil, false},
	{"num-in-code-bad", `"gender": 42`, `"gender": "42"`, nil, false},
	{"bool-in-string", `"family": true`, `"family": "true"`, nil, false},
	{"num-in-string", `"family": 42`, `"family": "42"`, nil, false},
	{"num-in-contact-name", `"family": 42`, `"family": "42"`, nil, false},
	{"num-in-date", `"birthDate": 2020`, `"birthDate": "2020"`, nil, false},
	{"float-in-date", `"birthDate": 2020.5`, `"birthDate": "2020.5"`, nil, false},
	{"num-in-dateTime-bad", `"deceasedDateTime": 12`, `"deceasedDateTime": "12"`, nil, false},
	{"num-in-ext-valueString", `"valueString": 42`, `"valueString": "42"`, nil, false},
	{"num-in-id-ok", `"id": 42`, `"id": "42"`, nil, false},
	{"num-in-reference", `"reference": 42`, `"reference": "42"`, nil, false},
	{"num-in-uri-relative", `"system": 42`, `"system": "42"`, nil, false},
	{"str-in-boolean-ok", `"active": "true"`, `"active": true`, nil, false},
	{"str-in-integer-ok", `"multipleBirthInteger": "2"`, `"multipleBirthInteger": 2`, nil, false},
	{"num-negative-in-positiveInt", `"valueInteger": "-1"`, `"valueInteger": -1`, nil, false},
	{"dec-str-150", `"value":"1.50"`, `"value":1.50`, nil, false},
	{"dec-str-exp", `"value":"1e2"`, `"value":1e2`, nil, false},
	{"pos-array-item", `[42,"tail"]`, `["42","tail"]`, nil, false},
	{"pos-array-x", `[42,"tail"],"_given"`, `["42","tail"],"_given"`, nil, false},
	{"pos-array-bad-x", `[42,"tail"]`, `["42","tail"]`, nil, true},
	{"pos-array-bad-x-2", `["head",42]`, `["head","42"]`, nil, false},
	{"pos-bundle", `"gender":42`, `"gender":"42"`, nil, false},
	{"pos-contained", `"gender":42`, `"gender":"42"`, nil, false},
	{"pos-choice-bool", `"deceasedBoolean":"false"`, `"deceasedBoolean":false`, nil, false},
	{"pos-ext-bool", `"active":"true"`, `"active":true`, nil, false},
	{"pos-ext-known", `"valueString":42`, `"valueString":"42"`, nil, false},
	{"pos-prim-x", `"birthDate":2020,`, `"birthDate":"2020",`, nil, false},
	{"pos-str-2", `"order":"2"`, `"order":2`, nil, false},
	{"size-str-100", `"size":"100"`, `"size":100`, pwR4s, false},
	{"size-num-100", `"size":100`, `"size":"100"`, []string{"5.0.0"}, false},
	{"str-num-1dot0", `"family":1.0`, `"family":"1.0"`, nil, false},
	{"str-num-big", `"family":12345678901234567890`, `"family":"12345678901234567890"`, nil, false},
	{"str-num-negzero", `"family":-0`, `"family":"-0"`, nil, false},
}

func pwFull(res *issue.Result) (all []string, wrong int) {
	for _, is := range res.Issues {
		if is.MessageID == string(issue.DiagTypeWrongJSONType) {
			wrong++
			continue
		}
		all = append(all, string(is.Severity)+" | "+is.MessageID+" | "+strings.Join(is.Expression, ",")+" | "+is.Diagnostics)
	}
	slices.Sort(all)
	return all, wrong
}

func TestPrimitiveWrongJSONTypeMetamorphic(t *testing.T) {
	for _, version := range crVersions {
		v := pwValidator(t, version)
		for _, m := range pwMetamorphic {
			if m.versions != nil && !slices.Contains(m.versions, version) {
				continue
			}
			t.Run(version+"/"+m.file, func(t *testing.T) {
				wrong := pwRead(t, "cases", m.file+".json")
				if bytes.Count(wrong, []byte(m.old)) != 1 {
					t.Fatalf("%q must occur once in %s", m.old, m.file)
				}
				right := bytes.Replace(wrong, []byte(m.old), []byte(m.new), 1)
				gotWrong, nWrong := pwFull(pwValidate(t, v, wrong))
				gotRight, nRight := pwFull(pwValidate(t, v, right))
				wantWrong := 1
				if m.dropped {
					wantWrong = 0
				}
				if nRight != 0 || nWrong != wantWrong {
					t.Errorf("TYPE_WRONG_JSON_TYPE: %d in the wrongly typed, %d in the right one; want %d and 0", nWrong, nRight, wantWrong)
				}
				if !slices.Equal(gotWrong, gotRight) {
					t.Errorf("the other issues differ\n wrong: %q\n right: %q", gotWrong, gotRight)
				}
			})
		}
	}
}

// Plan §9.1: un string de un tipo numérico cuyo texto cumple el formato se escribe como el mismo literal: "1.50" en un
// decimal se comporta como 1.50 y "1.5" como 1.5 bajo la invariante de constraint_exact_test.go (la escala cuenta,
// json.html#primitive). HL7 7.0.8 (corrida de profiles/prof-dec-*, instances/c-dec-*): "1.50" cumple `toString() =
// '1.50'` y "1.5" no, con un solo error de tipo en cada uno. La invariante exige además que el valor exista: sin la
// coerción el valor se descarta y falla.
func TestPrimitiveWrongJSONTypeKeepsTheDecimalScale(t *testing.T) {
	for _, version := range crVersions {
		v := pwValidator(t, version)
		for _, tt := range []struct {
			name, instance, old, new string
			fails, typed             bool
		}{
			{"string 1.50", "c-dec-150", "", "", false, false},
			{"string 1.5", "c-dec-15", "", "", true, false},
			{"number 1.50", "c-dec-150", `"value": "1.50"`, `"value": 1.50`, false, true},
			{"number 1.5", "c-dec-15", `"value": "1.5"`, `"value": 1.5`, true, true},
		} {
			t.Run(version+"/"+tt.name, func(t *testing.T) {
				body := pwRead(t, "instances", tt.instance+".json")
				if tt.old != "" {
					if !bytes.Contains(body, []byte(tt.old)) {
						t.Fatalf("%q not in %s", tt.old, tt.instance)
					}
					body = bytes.Replace(body, []byte(tt.old), []byte(tt.new), 1)
				}
				res := pwValidate(t, v, body)
				if got := failed(res, "x-150"); got != tt.fails {
					t.Errorf("x-150 failed: %v, want %v\n%s", got, tt.fails, bjDump(res))
				}
				_, n := pwFull(res)
				if want := map[bool]int{false: 1, true: 0}[tt.typed]; n != want {
					t.Errorf("%d TYPE_WRONG_JSON_TYPE, want %d", n, want)
				}
			})
		}
	}
}

// Plan §8.2, §9.1 y §10: el texto que se sigue validando es el literal de la fuente. Una invariante lee el valor
// después de la coerción (HL7 7.0.8, corridas de profiles/prof-fam-*, prof-mb-*, instances/c-fam-*, c-mb-*):
//   - family 1.0 es el texto "1.0" (con "1" la invariante falla), -0 es "-0", 12345678901234567890 conserva sus
//     20 cifras (un float64 daría 12345678901234567000) y true es "true";
//   - multipleBirthInteger "2" es el entero 2;
//   - active "true" es el booleano true (plan §1: «"true" -> true (válido)»; en HL7 el parser lo lee como un Boolean, y
//     b-active-true de instances/ fija que la entry del Bundle calza), así que `active = true` se cumple. Este esperado
//     sale del plan y de ese caso, no de una corrida de HL7 de la invariante (no se corre Java en el paso 7): el mutante
//     M4 («"true" sin pasar a booleano») sobrevivía a los tests dirigidos sin él;
//   - "+2": en R4 y R4B falla el formato (HL7: «'+2' is not a valid integer») y la invariante falla; en R5 el regex lo
//     acepta y gofhir lo coacciona a su forma canónica 2: sin error de formato y la invariante pasa. Es la diferencia
//     deliberada del plan §10 (HL7 da el error de formato también en R5).
func TestPrimitiveWrongJSONTypeKeepsTheSourceText(t *testing.T) {
	for _, version := range crVersions {
		v := pwValidator(t, version)
		for _, tt := range []struct {
			instance, key string
			fails         bool
			format        string // expresión del error de formato esperado, "" si ninguno
		}{
			{"c-fam-1dot0", "x-fam", false, ""},
			{"c-fam-1dot0-bad", "x-fam", true, ""},
			{"c-fam-negzero", "x-fam", false, ""},
			{"c-fam-big", "x-fam", false, ""},
			{"c-fam-true", "x-fam", false, ""},
			{"c-mb-str2", "x-mb", false, ""},
			// HL7 7.0.8: solo el error de tipo, x-bool se cumple (evidence/…/step7/c-bool-true/).
			{"c-bool-true", "x-bool", false, ""},
			{"c-mb-plus2", "x-mb", version != "5.0.0", map[bool]string{true: "Patient.multipleBirthInteger", false: ""}[version != "5.0.0"]},
		} {
			t.Run(version+"/"+tt.instance, func(t *testing.T) {
				res := pwValidate(t, v, pwRead(t, "instances", tt.instance+".json"))
				if got := failed(res, tt.key); got != tt.fails {
					t.Errorf("%s failed: %v, want %v\n%s", tt.key, got, tt.fails, bjDump(res))
				}
				_, n := pwFull(res)
				if n != 1 {
					t.Errorf("%d TYPE_WRONG_JSON_TYPE, want 1", n)
				}
				var formats []string
				for _, is := range res.Issues {
					if slices.Contains(dkTypeInvalid, issue.DiagnosticID(is.MessageID)) {
						formats = append(formats, strings.Join(is.Expression, ","))
					}
				}
				want := []string(nil)
				if tt.format != "" {
					want = []string{tt.format}
				}
				if !slices.Equal(formats, want) {
					t.Errorf("format errors %q, want %q", formats, want)
				}
			})
		}
	}
}

// Plan §4.7 y §9.2, con HL7 7.0.8 (corrida de instances/c-g-*): la coerción compone con el ítem quitado por su _x.
// La invariante `given.exists() and given = '...'` ve lo que queda de given:
//   - [42,"tail"] con _given [7,null]: se quita el ítem 0 y queda "tail" intacto, sin error de tipo para el 42;
//   - ["head",42] con _given [7,null]: se quita "head" y queda el 42, un solo error de tipo, en given[1] (la ruta como
//     está escrita), validado como "42";
//   - [42] con _given [{"id":"a"}]: un error de tipo en given[0], validado como "42".
func TestPrimitiveWrongJSONTypeComposesWithRemovedItems(t *testing.T) {
	for _, version := range crVersions {
		v := pwValidator(t, version)
		for _, tt := range []struct {
			instance string
			want     []irIssue
		}{
			{"c-g-tail", []irIssue{pwShape("Patient.name[0].given")}},
			{"c-g-42", []irIssue{pwShape("Patient.name[0].given"), pwType("Patient.name[0].given[1]")}},
			{"c-g-42-b", []irIssue{pwType("Patient.name[0].given[0]")}},
		} {
			t.Run(version+"/"+tt.instance, func(t *testing.T) {
				res := pwValidate(t, v, pwRead(t, "instances", tt.instance+".json"))
				if got, want := pwErrors(res, nil), irKeys(slices.Clone(tt.want)); !slices.Equal(got, want) {
					t.Errorf("errors\n got: %q\nwant: %q\n%s", got, want, bjDump(res))
				}
			})
		}
	}
}

// Plan §4.3, decisión 2 y §4.8: slicing. El error de tipo es sintaxis y no cuenta al decidir un slice; el texto
// coaccionado sí decide (HL7 7.0.8, corridas de profiles/pw-slice-*, pw-patient-*, pw-bundle-* e instances/sl-*, b-*,
// iguales en R4, R4B y R5).
//   - Slice por valor de `system` (patternUri) con `value` obligatorio en el slice: un identifier con "value": 42 sigue
//     calzando su slice, solo el error de tipo. Con otro system, NotSlice y el slice obligatorio falta.
//   - Slice por `pattern` en `value` ("42"): el número 42 calza ("42"), el 43 no.
//   - Un slice por perfil en un Bundle (como los de mhd): lo que rompe una regla cuenta: el texto "yes" de un boolean y
//     el 42 como código con binding requerido hacen que la entry no calce; el error de tipo y un texto válido, no.
//   - Identifier.system relativo (el caso mut-type-013 de la puerta) no se prueba: gofhir no tiene esa regla (ver
//     diferencias conocidas).
func TestPrimitiveWrongJSONTypeDecidesTheSliceByTheText(t *testing.T) {
	notSlice := func(e string) irIssue { return irIssue{"not-slice", e} }
	sliceMin := irIssue{"slice-min", ""}
	for _, version := range crVersions {
		v := pwValidator(t, version)
		for _, tt := range []struct {
			instance string
			want     []irIssue
		}{
			{"sl-sys-ok", nil},
			{"sl-sys-num", []irIssue{pwType("Patient.identifier[0].value")}},
			{"sl-sys-nomatch", []irIssue{pwType("Patient.identifier[0].value"), notSlice("Patient.identifier[0]"), sliceMin}},
			{"sl-val-ok", nil},
			{"sl-val-num", []irIssue{pwType("Patient.identifier[0].value")}},
			{"sl-val-num-other", []irIssue{pwType("Patient.identifier[0].value"), notSlice("Patient.identifier[0]"), sliceMin}},
			{"b-active-ok", nil},
			{"b-active-true", []irIssue{pwType("Bundle.entry[0].resource.active")}},
			{"b-family42", []irIssue{pwType("Bundle.entry[0].resource.name[0].family")}},
			{"b-active-yes", []irIssue{pwType("Bundle.entry[0].resource.active"), pwFormat("Bundle.entry[0].resource.active"),
				notSlice("Bundle.entry[0]"), sliceMin}},
			{"b-gender42", []irIssue{pwType("Bundle.entry[0].resource.gender"), pwBind("Bundle.entry[0].resource.gender"),
				notSlice("Bundle.entry[0]"), sliceMin}},
		} {
			t.Run(version+"/"+tt.instance, func(t *testing.T) {
				res := pwValidate(t, v, pwRead(t, "instances", tt.instance+".json"))
				if got, want := pwErrors(res, nil), irKeys(slices.Clone(tt.want)); !slices.Equal(got, want) {
					t.Errorf("errors\n got: %q\nwant: %q\n%s", got, want, bjDump(res))
				}
			})
		}
	}
}

// Plan §8.2: un número que float64 no representa (1e400) hace fallar la lectura antes de Normalize («Invalid JSON»),
// aunque vaya en un elemento de tipo string; no hay error de tipo. Pasa hoy y debe seguir pasando.
func TestPrimitiveWrongJSONTypeHugeNumberIsStillInvalidJSON(t *testing.T) {
	body := []byte(`{"resourceType":"Patient","name":[{"family":1e400}]}`)
	for _, version := range crVersions {
		t.Run(version, func(t *testing.T) {
			res, err := crValidator(t, version).Validate(context.Background(), body)
			if err != nil {
				t.Fatal(err)
			}
			invalid := 0
			for _, is := range res.Issues {
				if strings.HasPrefix(is.Diagnostics, "Invalid JSON") {
					invalid++
				}
				if is.MessageID == string(issue.DiagTypeWrongJSONType) {
					t.Errorf("unexpected type error: %+v", is)
				}
			}
			if invalid != 1 {
				t.Errorf("%d \"Invalid JSON\" issues, want 1\n%s", invalid, bjDump(res))
			}
		})
	}
}

// Plan §12 (R1-1): el error de forma de un valor simple escrito como objeto, y ninguno por lo que cuelga de su "_x"
// borrado. HL7 7.0.8 (review-r1/hl7-summary.txt, dropped-companion, R4, R4B y R5): solo Patient.birthDate.
func TestPrimitiveWrongJSONTypeDroppedCompanionHasNoTypeError(t *testing.T) {
	for _, version := range crVersions {
		v := pwValidator(t, version)
		t.Run(version, func(t *testing.T) {
			res := pwValidate(t, v, pwRead(t, "instances", "r1-dropped-companion.json"))
			if got, want := pwErrors(res, nil), irKeys([]irIssue{pwShape("Patient.birthDate")}); !slices.Equal(got, want) {
				t.Errorf("errors\n got: %q\nwant: %q\n%s", got, want, bjDump(res))
			}
		})
	}
}

// Plan §12 (R1-2): un decimal en un string que la regex acepta. HL7 7.0.8 (evidence/…/review-r1/hl7-summary.txt,
// ovf-str-*, R4, R4B y R5) da solo el error de tipo y lo lee como decimal de precisión arbitraria: el invariante
// `value > 0` se cumple con 1e300 y 1e400 y falla con -1e400.
//
// Pérdida conocida, decidida por el usuario (07-12-2026) para un incremento aparte: gofhir representa un decimal del
// mapa con float64, así que 1e400 y -1e400 no caben (es la misma causa por la que el número JSON 1e400 es JSON inválido
// en gofhir, §2). El valor queda como string y el invariante falla por un error de tipo de FHIRPath, en los dos signos.
// Este test fija esa divergencia: al corregirla, falla y pasa a esperar lo de HL7.
func TestPrimitiveWrongJSONTypeOverflowingDecimal(t *testing.T) {
	for _, version := range crVersions {
		v := pwValidator(t, version)
		for _, tt := range []struct {
			instance string
			hl7Fails bool // lo que da HL7
			knownBad bool // gofhir hace fallar el invariante por el string (pérdida conocida)
		}{{"r1-ovf-str-1e300", false, false}, {"r1-ovf-str-1e400", false, true}, {"r1-ovf-str-neg1e400", true, true}} {
			t.Run(version+"/"+tt.instance, func(t *testing.T) {
				res := pwValidate(t, v, pwRead(t, "instances", tt.instance+".json"))
				if tt.knownBad {
					if !failed(res, "review-positive") {
						t.Fatalf("the known loss is gone: expect HL7's result (review-positive fails: %v) and drop it from the plan §12\n%s", tt.hl7Fails, bjDump(res))
					}
					return
				}
				want := irKeys([]irIssue{pwType("Observation.valueQuantity.value")})
				if got := pwErrors(res, nil); !slices.Equal(got, want) {
					t.Errorf("errors\n got: %q\nwant: %q\n%s", got, want, bjDump(res))
				}
				if f := failed(res, "review-positive"); f != tt.hl7Fails {
					t.Errorf("review-positive failed: %v, HL7: %v\n%s", f, tt.hl7Fails, bjDump(res))
				}
			})
		}
	}
}
