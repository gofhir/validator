package validator

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
)

// Plan docs/plans/2026-12-01-invalid-utf8.md (v3), issue gofhir/validator#222.
//
// Dos fallas posibles de un string JSON, sea un valor o un nombre de propiedad (plan §2.1):
//   - bytes que no son UTF-8 (RFC 3629 §3), por json.html (R4 §2.6.2, R5 §2.1.6.4): «The character encoding is
//     always UTF-8»;
//   - un escape \uD800–\uDFFF que no forma un par (inferencia, no regla explícita: plan §2.1, ronda 1, hallazgo 1).
//
// HL7 7.0.4 no informa ninguno de los dos (plan §3), así que los issues de codificación NO salen de HL7: están
// escritos a mano, desde el §2.1, en docs/plans/evidence/2026-12-01-invalid-utf8/tests/encoding-expected.txt (una
// línea por issue, con su regla), y los junta summarize.py en testdata/invalid_utf8/expected.json. La línea y la
// columna salen de los bytes de cada caso, no de este validador.
//
// El resto de los issues se compara con HL7 7.0.4 como multiconjunto, igual que en duplicate_keys_test.go: los
// tipos de dkCompared más resource-type. Las diferencias que se observan están declaradas, una por una, en
// iuDeliberate y iuKnown.

const iuDir = "testdata/invalid_utf8"

// Todavía no son constantes de issue (se agregan en la implementación).
const (
	iuInvalidUTF8ID   = "STRUCTURE_INVALID_UTF8"
	iuLoneSurrogateID = "STRUCTURE_LONE_SURROGATE"
)

func iuIsEncoding(is issue.Issue) bool {
	return is.MessageID == iuInvalidUTF8ID || is.MessageID == iuLoneSurrogateID
}

// iuEncoding es un issue de codificación, escrito a mano. Severidad y código son siempre error e invalid.
type iuEncoding struct {
	ID         string `json:"id"`
	Expression string `json:"expression"`
	Message    string `json:"message"`
	Line       int    `json:"line"`
	Column     int    `json:"column"`
}

type iuExpected struct {
	Issues   []irIssue    `json:"issues"`   // de HL7, sin los de codificación
	Encoding []iuEncoding `json:"encoding"` // a mano, en el orden de la fuente
}

func iuLoad(t *testing.T) map[string]map[string]iuExpected {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(iuDir, "expected.json"))
	if err != nil {
		t.Fatal(err)
	}
	var expected map[string]map[string]iuExpected
	if err := json.Unmarshal(raw, &expected); err != nil {
		t.Fatal(err)
	}
	return expected
}

// iuCompared dice si un tipo de error se compara con HL7.
func iuCompared(kind string) bool { return dkCompared(kind) || kind == "resource-type" }

// iuErrors son los errores de gofhir que no son de codificación, en los términos de expected.json. La expresión
// de resource-type no se compara: HL7 da el nombre y gofhir no da ninguna. «Unknown resourceType» no tiene ID de
// issue todavía: se reconoce por su texto.
func iuErrors(res *issue.Result) []irIssue {
	var out []irIssue
	for _, is := range res.Issues {
		if is.Severity != issue.SeverityError && is.Severity != issue.SeverityFatal {
			continue
		}
		k := dkIssue(is)
		if strings.HasPrefix(is.Diagnostics, "Unknown resourceType") {
			k = irIssue{Kind: "resource-type"}
		}
		if k.Kind == "resource-type" {
			k.Expression = ""
		}
		if iuCompared(k.Kind) {
			out = append(out, k)
		}
	}
	return out
}

// iuDeliberate son las diferencias declaradas con HL7: se aplican al esperado de HL7. Las de este incremento llevan
// la cita del plan; las demás son previas y no tienen que ver con la codificación.
func iuDeliberate(name string, want []irIssue) []irIssue {
	drop := func(kind string, n int) []irIssue {
		var out []irIssue
		for _, w := range want {
			if w.Kind == kind && n > 0 {
				n--
				continue
			}
			out = append(out, w)
		}
		return out
	}
	switch name {
	case "root-with-dot-and-duplicate":
		// Plan §2.3 (ronda 1, hallazgo 9): gofhir informa el duplicado, con la raíz delimitada, antes de saber que el
		// recurso no existe; HL7 da solo el fatal del nombre desconocido.
		return append(want, irIssue{"duplicate:id", "`Pa.tient`"})
	case "colliding-names-escape-first", "colliding-names-raw-first":
		// Plan §2.2 (ronda 1, hallazgo 4): `\ud800` y U+FFFD escrito tal cual son la misma clave para encoding/json y para
		// jsondup, que los toma como un duplicado y se queda con el primero. HL7 los lee como `?` y U+FFFD, dos
		// propiedades desconocidas distintas.
		return append(drop("unknown", 1), irIssue{"duplicate:\ufffd", "Patient"})
	case "colliding-names-ff-first":
		// Plan §2.2: lo mismo con un byte FF y U+FFFD; HL7 da una sola propiedad desconocida y no informa el duplicado.
		return append(want, irIssue{"duplicate:\ufffd", "Patient"})
	case "defect-in-duplicate-nested", "defect-in-duplicate-array", "defect-in-duplicate-name":
		// Previa (como «unknown-dup» de #221): gofhir informa el duplicado de una propiedad desconocida además de
		// «Unknown element»; HL7 da solo «Unrecognized property».
		return append(want, irIssue{"duplicate:x", "Patient"})
	case "aligned-underscore-given":
		// Previa: bajo un compañero, gofhir da la propiedad desconocida en el objeto de _given[1] y HL7 en given.
		out := slices.Clone(want)
		for i := range out {
			if out[i] == (irIssue{"unknown", "Patient.name[0].given"}) {
				out[i].Expression = "Patient.name[0]._given[1]"
			}
		}
		return out
	}
	return want
}

// iuKnown son divergencias previas con HL7 que no tienen que ver con este incremento: se quitan del esperado, una
// por entrada.
var iuKnown = map[string][]struct{ item, reason string }{
	"nested-resource-type": {{"constraint:dom-3 @ Patient",
		"HL7 también da el contenido sin referencias (CONTAINED_ORPHAN_DOM3) de un contained que no pudo leer; gofhir informa el resourceType desconocido y no el huérfano (previa, medida en el árbol sin este incremento)"}},
}

func iuPlacement(t *testing.T, res *issue.Result, want []iuEncoding) {
	t.Helper()
	i := 0
	for i < len(res.Issues) && res.Issues[i].MessageID == dkDuplicateID {
		i++
	}
	// Los issues de codificación van justo después de los de duplicados (plan §2.3, paso 4).
	for k := range want {
		if i+k >= len(res.Issues) || !iuIsEncoding(res.Issues[i+k]) {
			t.Errorf("issue %d should be an encoding issue (after %d duplicate issues): %s", i+k, i, iuDescribe(res))
			return
		}
	}
	for k := i + len(want); k < len(res.Issues); k++ {
		if iuIsEncoding(res.Issues[k]) {
			t.Errorf("encoding issue %d is after other issues: %s", k, iuDescribe(res))
			return
		}
	}
}

func iuDescribe(res *issue.Result) string {
	parts := make([]string, 0, len(res.Issues))
	for _, is := range res.Issues {
		parts = append(parts, is.MessageID)
	}
	return strings.Join(parts, ", ")
}

// iuGot son los issues de codificación de gofhir en los términos de expected.json. Verifica severidad y código.
func iuGot(t *testing.T, res *issue.Result) []iuEncoding {
	t.Helper()
	var out []iuEncoding
	for _, is := range res.Issues {
		if !iuIsEncoding(is) {
			continue
		}
		if is.Severity != issue.SeverityError || is.Code != issue.CodeInvalid {
			t.Errorf("%s: severity %v, code %v, want error and invalid", is.MessageID, is.Severity, is.Code)
		}
		e := iuEncoding{ID: is.MessageID, Message: is.Diagnostics}
		if len(is.Expression) != 1 {
			t.Errorf("%s: %d expressions, want 1", is.MessageID, len(is.Expression))
		} else {
			e.Expression = is.Expression[0]
		}
		if is.Location == nil {
			t.Errorf("%s at %s has no location", is.MessageID, e.Expression)
		} else {
			e.Line, e.Column = is.Location.Line, is.Location.Column
		}
		out = append(out, e)
	}
	return out
}

func TestInvalidUTF8(t *testing.T) {
	expected := iuLoad(t)
	files, err := filepath.Glob(filepath.Join(iuDir, "cases", "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no cases in %s: %v", iuDir, err)
	}
	// Cada caso tiene su esperado, y cada esperado su caso, en R4, R4B y R5: 36 de las sondas (37 menos `bom`) y
	// 31 de integración.
	if len(files) != 67 || len(expected) != 67 {
		t.Fatalf("%d cases, %d expected entries, want 67 and 67", len(files), len(expected))
	}
	for _, version := range crVersions {
		v := crValidator(t, version)
		for _, f := range files {
			name := strings.TrimSuffix(filepath.Base(f), ".json")
			want, ok := expected[name][version]
			if !ok {
				t.Fatalf("%s: no expected value for %s", name, version)
			}
			t.Run(version+"/"+name, func(t *testing.T) {
				body, err := os.ReadFile(f)
				if err != nil {
					t.Fatal(err)
				}
				res, err := v.Validate(context.Background(), body)
				if err != nil {
					t.Fatal(err)
				}
				// Los issues de codificación: exactos, y primero después de los duplicados.
				if got := iuGot(t, res); !slices.Equal(got, want.Encoding) {
					t.Errorf("encoding issues\n got: %+v\nwant: %+v", got, want.Encoding)
				}
				if name == "number-overflow-retained" {
					// Un desborde en el valor que se conserva deja solo «Invalid JSON» (como hoy, kept-huge-number de
					// #221): los issues de codificación van además, y antes que él (plan §12, ambigüedad 2).
					if got := iuErrors(res); len(got) != 1 || got[0].Kind != "invalid-json" {
						t.Errorf("want exactly one invalid-json issue besides the encoding ones, got %v", got)
					}
					other := false
					for _, is := range res.Issues {
						switch {
						case iuIsEncoding(is) && other:
							t.Errorf("encoding issue %s comes after another issue: %s", is.MessageID, iuDescribe(res))
						case !iuIsEncoding(is) && is.MessageID != dkDuplicateID:
							other = true
						}
					}
					return
				}
				iuPlacement(t, res, want.Encoding)
				// El resto, contra HL7 como multiconjunto.
				w := iuDeliberate(name, slices.Clone(want.Issues))
				keys := irKeys(iuComparedOnly(w))
				for _, k := range iuKnown[name] {
					i := slices.Index(keys, k.item)
					if i < 0 {
						t.Fatalf("known divergence %q is not in HL7's output any more: drop it from iuKnown", k.item)
					}
					keys = slices.Delete(keys, i, i+1)
				}
				if g := irKeys(iuErrors(res)); !slices.Equal(g, keys) {
					t.Errorf("errors differ from HL7 7.0.4\n got: %q\nwant: %q", g, keys)
				}
			})
		}
	}
}

func iuComparedOnly(in []irIssue) []irIssue {
	var out []irIssue
	for _, is := range in {
		if iuCompared(is.Kind) {
			out = append(out, is)
		}
	}
	return out
}

// Los issues de codificación se registran como escritos (plan §2.3, paso 4; ronda 1 de #221, hallazgo 2): la
// expresión conserva el índice de la fuente aunque normalize quite un ítem y renumere los que siguen.
func TestInvalidUTF8RegisteredAsWritten(t *testing.T) {
	for _, tt := range []struct {
		name, body, want string
	}{
		// El número no es un string: se quita y given[1] pasa a ser given[0]. El defecto es del ítem 1 de la fuente.
		{"item after a removed one", `{"resourceType":"Patient","name":[{"given":[1,"` + `\` + `ud800"]}]}`, "Patient.name[0].given[1]"},
		// El primer name es un número: se quita y el segundo pasa a ser name[0].
		{"element after a removed one", `{"resourceType":"Patient","name":[5,{"family":"A` + "\xff" + `"}]}`, "Patient.name[1].family"},
		// Dos quitados antes.
		{"two removed before", `{"resourceType":"Patient","name":[5,6,{"family":"A` + "\xff" + `"}]}`, "Patient.name[2].family"},
		// Un nombre delimitado que parece un índice, después de un ítem quitado: la expresión es la del objeto que
		// contiene el nombre (plan §2.3), tal como se escribió, sin que la renumeración la toque.
		{"delimited name that looks like an index", `{"resourceType":"Patient","name":[5,{"family":"A"}],"a.b[01].c":{"d` + `\` + `ud800":1}}`, "Patient.`a.b[01].c`"},
	} {
		for _, version := range crVersions {
			res, err := crValidator(t, version).Validate(context.Background(), []byte(tt.body))
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, is := range res.Issues {
				if iuIsEncoding(is) {
					got = append(got, is.Expression...)
				}
			}
			if !slices.Equal(got, []string{tt.want}) {
				t.Errorf("%s, %s: encoding expressions %q, want [%q]", tt.name, version, got, tt.want)
			}
		}
	}
}

// Los issues de duplicados van primero, luego los de codificación, luego el resto (plan §2.3, paso 4).
func TestInvalidUTF8Order(t *testing.T) {
	body := []byte(`{"resourceType":"Patient","id":"1","id":"2","name":[5,{"family":"A` + "\xff" + `","given":["B\ud800"]}],"gender":"male","gender":"x"}`)
	want := []string{
		dkDuplicateID, // id
		dkDuplicateID, // gender
		iuInvalidUTF8ID,
		iuLoneSurrogateID,
	}
	for _, version := range crVersions {
		res, err := crValidator(t, version).Validate(context.Background(), body)
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Issues) < len(want)+1 {
			t.Fatalf("%s: %d issues, want at least %d: %s", version, len(res.Issues), len(want)+1, iuDescribe(res))
		}
		var got []string
		for _, is := range res.Issues[:len(want)] {
			got = append(got, is.MessageID)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: the first issues are %q, want %q", version, got, want)
		}
		for _, is := range res.Issues[len(want):] {
			if is.MessageID == dkDuplicateID || iuIsEncoding(is) {
				t.Errorf("%s: %s is after the others", version, is.MessageID)
			}
		}
	}
}

// La columna es en bytes, y la línea cuenta los saltos de la fuente (plan §2.1, como #221): con caracteres de
// varios bytes antes de la comilla, una columna en caracteres daría otra cifra.
func TestInvalidUTF8Locations(t *testing.T) {
	// Línea 3: dos espacios, «"a":» (4 bytes), «"é😀"» (1+2+4+1 = 8 bytes), «,» y «"b":» (4 bytes): la comilla del
	// string malo es el byte 2+4+8+1+4 = 19 desde 0, la columna 20. En la línea 4, un nombre malo, en la columna 3.
	lines := []string{
		`{"resourceType":"Patient",`,
		` "gender":"male",`,
		"  \"a\":\"é😀\",\"b\":\"\\ud800\",",
		"  \"n\xffm\":1}",
	}
	body := []byte(strings.Join(lines, "\n"))
	// Una entrada con CRLF: la línea cuenta los \n, y la columna, los bytes desde el último.
	crlf := []byte(strings.Join(lines, "\r\n"))
	for _, version := range crVersions {
		for _, in := range []struct {
			name string
			body []byte
			col2 int // columna de la comilla de "\ud800" en la línea 3
		}{{"LF", body, 20}, {"CRLF", crlf, 20}} {
			res, err := crValidator(t, version).Validate(context.Background(), in.body)
			if err != nil {
				t.Fatal(err)
			}
			got := iuGot(t, res)
			want := []iuEncoding{
				{ID: iuLoneSurrogateID, Expression: "Patient.b", Message: "The JSON string value '\ufffd' contains an unpaired surrogate escape; it is read as U+FFFD", Line: 3, Column: in.col2},
				{ID: iuInvalidUTF8ID, Expression: "Patient", Message: "The JSON property name 'n\ufffdm' is not valid UTF-8; its invalid bytes are read as U+FFFD", Line: 4, Column: 3},
			}
			if !slices.Equal(got, want) {
				t.Errorf("%s %s\n got: %+v\nwant: %+v", version, in.name, got, want)
			}
		}
	}
}

// Los nombres que chocan al decodificar (plan §2.2, ronda 1, hallazgo 4): un `\ud800`, un byte FF y un U+FFFD
// escrito tal cual dan la misma clave. Es un duplicado: se queda el primero. Cada nombre malo se informa igual, sea
// el que se queda o el que se quita (la regla es sobre los bytes de la fuente), y el nombre válido (U+FFFD) no.
func TestInvalidUTF8CollidingNames(t *testing.T) {
	fffd := "\xef\xbf\xbd"
	for _, tt := range []struct {
		name, body string
		wantID     string // el defecto, en el nombre malo
		badAt      string // desde la comilla de apertura del nombre malo
	}{
		{"escape first", `{"resourceType":"Patient","\ud800":1,"` + fffd + `":2}`, iuLoneSurrogateID, `"\ud800":1`},
		{"raw first", `{"resourceType":"Patient","` + fffd + `":1,"\ud800":2}`, iuLoneSurrogateID, `"\ud800":2`},
		{"byte first", `{"resourceType":"Patient","\xff":1,"` + fffd + `":2}`, iuInvalidUTF8ID, "\"\xff\":1"},
		{"byte last", `{"resourceType":"Patient","` + fffd + `":1,"\xff":2}`, iuInvalidUTF8ID, "\"\xff\":2"},
	} {
		tt.body = strings.ReplaceAll(tt.body, `\xff`, "\xff")
		at := strings.Index(tt.body, tt.badAt)
		if at < 0 {
			t.Fatalf("%s: %q is not in the input", tt.name, tt.badAt)
		}
		for _, version := range crVersions {
			res, err := crValidator(t, version).Validate(context.Background(), []byte(tt.body))
			if err != nil {
				t.Fatal(err)
			}
			enc := iuGot(t, res)
			if len(enc) != 1 || enc[0].ID != tt.wantID || enc[0].Expression != "Patient" || enc[0].Line != 1 || enc[0].Column != at+1 {
				t.Errorf("%s, %s: encoding issues %+v, want one %s at Patient, 1:%d", tt.name, version, enc, tt.wantID, at+1)
			}
			dups := 0
			for _, is := range res.Issues {
				if is.MessageID == dkDuplicateID {
					dups++
					if is.Diagnostics != "The JSON property '\ufffd' is a duplicate and will be ignored" || len(is.Expression) != 1 || is.Expression[0] != "Patient" {
						t.Errorf("%s, %s: duplicate issue %q at %q", tt.name, version, is.Diagnostics, is.Expression)
					}
				}
			}
			if dups != 1 {
				t.Errorf("%s, %s: %d duplicate issues, want 1", tt.name, version, dups)
			}
		}
	}
}

// Qué valor se sigue validando (plan §2.2): el que entrega encoding/json, con U+FFFD en cada secuencia mala. Las
// reglas del tipo corren sobre él, y los mensajes lo citan.
func TestInvalidUTF8StillValidatesTheDecodedValue(t *testing.T) {
	for _, tt := range []struct {
		name, body, expr, text string
	}{
		{"code outside its value set", `{"resourceType":"Patient","gender":"ma` + "\xff" + `le"}`, "Patient.gender", "ma\ufffdle"},
		{"malformed id", `{"resourceType":"Patient","id":"p` + "\xff" + `1"}`, "Patient.id", "p\ufffd1"},
		{"code with an escaped lone surrogate", `{"resourceType":"Patient","gender":"ma\ud800le"}`, "Patient.gender", "ma\ufffdle"},
	} {
		for _, version := range crVersions {
			res, err := crValidator(t, version).Validate(context.Background(), []byte(tt.body))
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, is := range res.Issues {
				if is.Severity == issue.SeverityError && !iuIsEncoding(is) && len(is.Expression) == 1 && is.Expression[0] == tt.expr && strings.Contains(is.Diagnostics, tt.text) {
					found = true
				}
			}
			if !found {
				t.Errorf("%s, %s: no error at %s that cites %q (the decoded value)", tt.name, version, tt.expr, tt.text)
			}
			if len(iuGot(t, res)) != 1 {
				t.Errorf("%s, %s: want exactly one encoding issue", tt.name, version)
			}
		}
	}
}

// Una entrada sin fallas no da ninguno, ni siquiera con texto que lo parece (paridad de barras), y una entrada
// que no es JSON da solo «Invalid JSON» (plan §2.3, paso 1).
func TestInvalidUTF8NoFalsePositives(t *testing.T) {
	for _, body := range []string{
		`{"resourceType":"Patient","name":[{"family":"D\\ud800e"}]}`,
		`{"resourceType":"Patient","name":[{"family":"D\ud83d\ude00e"}]}`,
		`{"resourceType":"Patient","name":[{"family":"Dö😀e"}]}`,
		"{\"resourceType\":\"Patient\",\"name\":[{\"family\":\"D\xef\xbf\xbde\"}]}",
	} {
		for _, version := range crVersions {
			res, err := crValidator(t, version).Validate(context.Background(), []byte(body))
			if err != nil {
				t.Fatal(err)
			}
			if enc := iuGot(t, res); len(enc) != 0 {
				t.Errorf("%s: %q gave %+v", version, body, enc)
			}
		}
	}
	res, err := crValidator(t, "4.0.1").Validate(context.Background(), []byte("{\"resourceType\":\"Patient\",\xff\"id\":\"p1\"}"))
	if err != nil {
		t.Fatal(err)
	}
	if enc := iuGot(t, res); len(enc) != 0 {
		t.Errorf("not JSON: %+v", enc)
	}
	var invalid int
	for _, is := range dkErrors(res) {
		if is.Kind == "invalid-json" {
			invalid++
		}
	}
	if invalid != 1 {
		t.Errorf("not JSON: %d invalid-json issues, want 1", invalid)
	}
}
