package jsonsource

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand"
	"regexp"
	"slices"
	"sort"
	"testing"
	"unicode/utf8"
)

// Plan: docs/plans/2026-12-01-invalid-utf8.md (v3), §2.1 a §2.3 y §5.
//
// Los esperados salen de las reglas del plan, escritas a mano, no de correr Strings:
//   - UTF-8 inválido: RFC 3629 §3 (forma sobrelarga, ED A0..BF, más de U+10FFFF, secuencia truncada, byte suelto);
//   - surrogate suelto: un escape \uD800–\uDFFF que no forma un par alto+bajo, con la paridad de las barras
//     (RFC 8259 §7: «\\» es una barra, y el «u» que sigue es texto);
//   - ruta: la de Duplicates (raíz, «_x» escrito x, [i], identificador delimitado con comillas invertidas).
//
// Un byte cualquiera se escribe %{xx} en las entradas (la fuente de Go no puede llevar bytes inválidos en un
// string crudo). Cada entrada dice dónde empieza el string con un texto que arranca en su comilla de apertura y
// aparece una sola vez: el offset esperado sale de ahí, no de un número escrito a mano.

var tokenRE = regexp.MustCompile(`%\{([0-9a-f]{2})\}`)

// raw reemplaza cada %{xx} por su byte.
func raw(s string) []byte {
	return tokenRE.ReplaceAllFunc([]byte(s), func(m []byte) []byte {
		b, err := hex.DecodeString(string(m[2:4]))
		if err != nil {
			panic(err)
		}
		return b
	})
}

type wantStr struct {
	defect Defect
	name   bool
	at     string // desde la comilla de apertura; aparece una vez en la entrada
	value  string // decodificado como encoding/json
	expr   string
}

func val(d Defect, at, value, expr string) wantStr { return wantStr{d, false, at, value, expr} }
func nam(d Defect, at, value, expr string) wantStr { return wantStr{d, true, at, value, expr} }

type strCase struct {
	name string
	in   string
	want []wantStr
}

func pat(members string) string { return `{"resourceType":"Patient",` + members + `}` }

const famExpr = "Patient.name[0].family"

// famCase prueba el contenido de Patient.name[0].family.
func famCase(name, content, value string, defects ...Defect) strCase {
	c := strCase{name: name, in: pat(`"name":[{"family":"` + content + `"}]`)}
	for _, d := range defects {
		c.want = append(c.want, val(d, `"`+content+`"`, value, famExpr))
	}
	return c
}

const (
	u8 = InvalidUTF8
	ls = LoneSurrogate
)

var stringsCases = []strCase{
	// Válidos, en cada borde de RFC 3629 §3 (Table 3-7 de Unicode): ningún defecto.
	famCase("valid ASCII", "Doe", "Doe"),
	famCase("valid U+007F", "D%{7f}e", "D\u007fe"),
	famCase("valid U+0080", "D%{c2}%{80}e", "D\u0080e"),
	famCase("valid U+07FF", "D%{df}%{bf}e", "D\u07ffe"),
	famCase("valid U+0800", "D%{e0}%{a0}%{80}e", "D\u0800e"),
	famCase("valid U+D7FF, just below the surrogates", "D%{ed}%{9f}%{bf}e", "D\ud7ffe"),
	famCase("valid U+E000, just above the surrogates", "D%{ee}%{80}%{80}e", "D\ue000e"),
	famCase("valid U+FFFF", "D%{ef}%{bf}%{bf}e", "D\uffffe"),
	famCase("valid U+10000", "D%{f0}%{90}%{80}%{80}e", "D\U00010000e"),
	famCase("valid U+10FFFF", "D%{f4}%{8f}%{bf}%{bf}e", "D\U0010ffffe"),
	famCase("valid raw U+FFFD", "D%{ef}%{bf}%{bd}e", "D\ufffde"),
	famCase("valid Euro sign", "D%{e2}%{82}%{ac}e", "D€e"),
	famCase("valid text with accents and emoji", "Dö😀e", "Dö😀e"),
	famCase("escape of a non-surrogate", `D\u00ffe\ufffe\uffff`, "Dÿe\ufffe\uffff"),

	// UTF-8 inválido. Una entrada por string; cada byte malo se lee como un U+FFFD (encoding/json).
	famCase("F4 90 is above U+10FFFF", "D%{f4}%{90}%{80}%{80}e", "D\ufffd\ufffd\ufffd\ufffde", u8),
	famCase("F5 can not start a sequence", "D%{f5}%{80}%{80}%{80}e", "D\ufffd\ufffd\ufffd\ufffde", u8),
	famCase("F7 can not start a sequence", "D%{f7}%{bf}%{bf}%{bf}e", "D\ufffd\ufffd\ufffd\ufffde", u8),
	famCase("F8 can not start a sequence", "D%{f8}e", "D\ufffde", u8),
	famCase("FF", "D%{ff}e", "D\ufffde", u8),
	famCase("FE", "D%{fe}e", "D\ufffde", u8),
	famCase("C0 is never valid", "D%{c0}%{80}e", "D\ufffd\ufffde", u8),
	famCase("C0 AF, the overlong solidus", "D%{c0}%{af}e", "D\ufffd\ufffde", u8),
	famCase("C1 is never valid", "D%{c1}%{bf}e", "D\ufffd\ufffde", u8),
	famCase("E0 80 80, overlong", "D%{e0}%{80}%{80}e", "D\ufffd\ufffd\ufffde", u8),
	famCase("E0 9F BF, the last overlong", "D%{e0}%{9f}%{bf}e", "D\ufffd\ufffd\ufffde", u8),
	famCase("F0 8F BF BF, overlong", "D%{f0}%{8f}%{bf}%{bf}e", "D\ufffd\ufffd\ufffd\ufffde", u8),
	famCase("ED A0 80, an encoded surrogate", "D%{ed}%{a0}%{80}e", "D\ufffd\ufffd\ufffde", u8),
	famCase("ED BF BF, the last encoded surrogate", "D%{ed}%{bf}%{bf}e", "D\ufffd\ufffd\ufffde", u8),
	famCase("stray continuation 80", "D%{80}e", "D\ufffde", u8),
	famCase("stray continuation BF", "D%{bf}e", "D\ufffde", u8),
	famCase("two bytes of a three-byte sequence", "D%{e2}%{82}e", "D\ufffd\ufffde", u8),
	famCase("truncated at the end of the string, 3 of 3", "D%{e2}%{82}", "D\ufffd\ufffd", u8),
	famCase("truncated at the end of the string, 3 of 4", "D%{f0}%{9f}%{98}", "D\ufffd\ufffd\ufffd", u8),
	famCase("truncated at the end of the string, 1 of 2", "D%{c3}", "D\ufffd", u8),
	famCase("truncated before an ASCII byte", "D%{c3}(", "D\ufffd(", u8),
	famCase("latin-1 text", "Mu%{f1}oz", "Mu\ufffdoz", u8),
	famCase("two bad sequences are one entry", "%{ff}a%{fe}", "\ufffda\ufffd", u8),
	// Las partes de una secuencia no pueden estar a los dos lados de un escape: cada tramo se revisa solo.
	famCase("a sequence split by an escape", `D%{e2}%{82}\n%{ac}e`, "D\ufffd\ufffd\n\ufffde", u8),
	famCase("a sequence split by a \\u escape", `D%{e2}\u0041%{82}%{ac}e`, "D\ufffdA\ufffd\ufffde", u8),

	// Surrogates sueltos.
	famCase("lone high, lower case", `D\ud800e`, "D\ufffde", ls),
	famCase("lone high, upper case", `D\uD800e`, "D\ufffde", ls),
	famCase("lone high, last", `D\udbffe`, "D\ufffde", ls),
	famCase("lone low, lower case", `D\udc00e`, "D\ufffde", ls),
	famCase("lone low, upper case", `D\uDC00e`, "D\ufffde", ls),
	famCase("lone low, last", `D\udfffe`, "D\ufffde", ls),
	famCase("reversed pair", `D\ude00\ud83de`, "D\ufffd\ufffde", ls),
	famCase("two highs", `D\ud800\ud800e`, "D\ufffd\ufffde", ls),
	famCase("two lows", `D\udc00\udc00e`, "D\ufffd\ufffde", ls),
	famCase("high at the end of the string", `D\ud800`, "D\ufffd", ls),
	famCase("high followed by a non-\\u escape", `D\ud800\nE`, "D\ufffd\nE", ls),
	famCase("high followed by an escaped backslash", `D\ud800\\ud800e`, "D\ufffd\\ud800e", ls),
	famCase("high followed by a non-surrogate \\u escape", `D\ud800\u0041e`, "D\ufffdAe", ls),
	// Bordes del par (Unicode §3.9, D91): un alto solo forma par con un bajo DC00–DFFF.
	famCase("high followed by the last high", `D\ud800\udbffe`, "D\ufffd\ufffde", ls),
	famCase("high followed by the first non-surrogate after the lows", `D\ud800\ue000e`, "D\ufffd\ue000e", ls),
	famCase("high followed by uffff", `D\ud800\uffffe`, "D\ufffd\uffffe", ls),
	famCase("valid pair with the last low", `D\udbff\udfffe`, "D\U0010FFFFe"),
	famCase("high and low with a character between", `D\ud800x\udc00`, "D\ufffdx\ufffd", ls),
	famCase("lone high before a valid pair", `\ud800\ud83d\ude00`, "\ufffd😀", ls),
	famCase("valid pair before a lone low", `\ud83d\ude00\ude00`, "😀\ufffd", ls),
	famCase("a lone high and a lone low are one entry", `D\ud800x\udc00y\ud800`, "D\ufffdx\ufffdy\ufffd", ls),
	// Pares válidos y escapes que no son surrogates.
	famCase("valid pair, lower case", `D\ud83d\ude00e`, "D😀e"),
	famCase("valid pair, upper case", `D\uD83D\uDE00e`, "D😀e"),
	famCase("valid pair, mixed case", `D\uD83d\uDe00e`, "D😀e"),
	famCase("valid pair U+10000", `D\ud800\udc00e`, "D\U00010000e"),
	famCase("valid pair U+10FFFF", `D\udbff\udfffe`, "D\U0010ffffe"),
	famCase("escape U+D7FF", `D\ud7ffe`, "D\ud7ffe"),
	famCase("escape U+E000", `D\ue000e`, "D\ue000e"),

	// Paridad de barras (ronda 1, hallazgo 6): «\\» es una barra y el «u» que sigue es texto.
	famCase("escaped backslash before ud800 is text", `D\\ud800e`, `D\ud800e`),
	famCase("three backslashes: one escaped and one escape", `D\\\ud800e`, "D\\\ufffde", ls),
	famCase("four backslashes are text", `D\\\\ud800e`, `D\\ud800e`),
	famCase("five backslashes", `D\\\\\ud800e`, "D\\\\\ufffde", ls),
	famCase("high, then an escaped backslash and udc00 as text", `D\ud800\\udc00e`, "D\ufffd\\udc00e", ls),
	famCase("escaped backslash and ud83d as text, then a lone low", `D\\ud83d\ude00`, "D\\ud83d\ufffd", ls),
	famCase("escaped backslash, then a valid pair", `D\\\ud83d\ude00e`, "D\\😀e"),

	// Las dos fallas en un string: dos entradas, el UTF-8 primero.
	famCase("both defects", `D%{ff}e\ud800`, "D\ufffde\ufffd", u8, ls),
	famCase("both defects, the escape first", `D\ud800e%{ff}`, "D\ufffde\ufffd", u8, ls),
	famCase("bytes between a high and a low", `\ud800%{ff}\udc00`, "\ufffd\ufffd\ufffd", u8, ls),

	// Posiciones.
	{"value of a root element", pat(`"id":"p%{ff}1"`), []wantStr{val(u8, `"p%{ff}1"`, "p\ufffd1", "Patient.id")}},
	{"name of a root property", pat(`"na%{ff}me":1`), []wantStr{nam(u8, `"na%{ff}me"`, "na\ufffdme", "Patient")}},
	{"name with a lone surrogate", pat(`"na\ud800me":1`), []wantStr{nam(ls, `"na\ud800me"`, "na\ufffdme", "Patient")}},
	{"name with both defects", pat(`"n%{ff}\ud800":1`), []wantStr{
		nam(u8, `"n%{ff}\ud800"`, "n\ufffd\ufffd", "Patient"), nam(ls, `"n%{ff}\ud800"`, "n\ufffd\ufffd", "Patient")}},
	{"name inside an array item", pat(`"name":[{"fam%{ff}ily":"x"}]`), []wantStr{nam(u8, `"fam%{ff}ily"`, "fam\ufffdily", "Patient.name[0]")}},
	{"array item", pat(`"name":[{"given":["A","B%{ff}"]}]`), []wantStr{val(u8, `"B%{ff}"`, "B\ufffd", "Patient.name[0].given[1]")}},
	{"item of nested arrays", pat(`"x":[[],["%{ff}"]]`), []wantStr{val(u8, `"%{ff}"`, "\ufffd", "Patient.x[1][0]")}},
	{"item after an object item", pat(`"x":[{"a":1},"%{ff}"]`), []wantStr{val(u8, `"%{ff}"`, "\ufffd", "Patient.x[1]")}},
	{"string with a defect after one without", pat(`"x":["a","b","%{ff}"]`), []wantStr{val(u8, `"%{ff}"`, "\ufffd", "Patient.x[2]")}},
	{"several in source order", pat(`"name":[{"family":"A%{ff}","given":["B\ud800"]}],"id":"%{fe}"`), []wantStr{
		val(u8, `"A%{ff}"`, "A\ufffd", famExpr),
		val(ls, `"B\ud800"`, "B\ufffd", "Patient.name[0].given[0]"),
		val(u8, `"%{fe}"`, "\ufffd", "Patient.id")}},
	{"companion _x is written x", pat(`"_gender":{"id":"i%{ff}d"}`), []wantStr{val(u8, `"i%{ff}d"`, "i\ufffdd", "Patient.gender.id")}},
	{"companion _x with a string value", pat(`"_birthDate":"%{ff}"`), []wantStr{val(u8, `"%{ff}"`, "\ufffd", "Patient.birthDate")}},
	{"name inside a companion", pat(`"_gender":{"i%{ff}d":1}`), []wantStr{nam(u8, `"i%{ff}d"`, "i\ufffdd", "Patient.gender")}},
	{"the companion's own name is in the object that holds it", pat(`"_g%{ff}ender":1`), []wantStr{nam(u8, `"_g%{ff}ender"`, "_g\ufffdender", "Patient")}},
	{"companion _given[1]", pat(`"name":[{"given":["A","B"],"_given":[null,{"id":"i%{ff}d"}]}]`), []wantStr{
		val(u8, `"i%{ff}d"`, "i\ufffdd", "Patient.name[0].given[1].id")}},
	{"a lone underscore is not a companion", pat(`"_":{"a":"%{ff}"}`), []wantStr{val(u8, `"%{ff}"`, "\ufffd", "Patient._.a")}},
	{"only one underscore is removed", pat(`"__a":{"b":"%{ff}"}`), []wantStr{val(u8, `"%{ff}"`, "\ufffd", "Patient._a.b")}},
	{"ancestor with a dot", pat(`"a.b":{"c":"%{ff}"}`), []wantStr{val(u8, `"%{ff}"`, "\ufffd", "Patient.`a.b`.c")}},
	{"ancestor with a hyphen, in an array", pat(`"a-b":[{"c":"%{ff}"}]`), []wantStr{val(u8, `"%{ff}"`, "\ufffd", "Patient.`a-b`[0].c")}},
	{"ancestor with a backtick", pat("\"a`b\":{\"c\":[\"%{ff}\"]}"), []wantStr{val(u8, `"%{ff}"`, "\ufffd", "Patient.`a\\`b`.c[0]")}},
	{"ancestor with a backslash", pat(`"a\\b":{"c":"%{ff}"}`), []wantStr{val(u8, `"%{ff}"`, "\ufffd", "Patient.`a\\\\b`.c")}},
	{"ancestor with an empty name", pat(`"":{"c":"%{ff}"}`), []wantStr{val(u8, `"%{ff}"`, "\ufffd", "Patient.``.c")}},
	{"ancestor that starts with a digit", pat(`"1a":{"c":"%{ff}"}`), []wantStr{val(u8, `"%{ff}"`, "\ufffd", "Patient.`1a`.c")}},
	{"a delimited name holds the value itself", pat(`"a.b":"%{ff}"`), []wantStr{val(u8, `"%{ff}"`, "\ufffd", "Patient.`a.b`")}},
	{"ancestor with an invalid name", pat(`"a%{ff}b":{"c":"%{ff}"}`), []wantStr{
		nam(u8, `"a%{ff}b"`, "a\ufffdb", "Patient"),
		val(u8, `"%{ff}"`, "\ufffd", "Patient.`a\ufffdb`.c")}},
	{"ancestor with an escaped name that is simple", pat(`"n\u0061me":{"c":"%{ff}"}`), []wantStr{val(u8, `"%{ff}"`, "\ufffd", "Patient.name.c")}},
	{"contained resource", pat(`"contained":[{"resourceType":"Organization","name":"O%{ff}"}]`), []wantStr{
		val(u8, `"O%{ff}"`, "O\ufffd", "Patient.contained[0].name")}},
	{"Bundle entry resource", `{"resourceType":"Bundle","entry":[{"resource":{"resourceType":"Patient","name":[{"family":"D\ud800"}]}}]}`, []wantStr{
		val(ls, `"D\ud800"`, "D\ufffd", "Bundle.entry[0].resource.name[0].family")}},
	{"a nested resourceType is an element", pat(`"contained":[{"resourceType":"Org%{ff}"}]`), []wantStr{
		val(u8, `"Org%{ff}"`, "Org\ufffd", "Patient.contained[0].resourceType")}},
	{"numbers, literals and whitespace around", "{ \"resourceType\" : \"Patient\" ,\n\"a\" : [ 1 , -2.5e3 , true , null , \"%{ff}\" ] }", []wantStr{
		val(u8, `"%{ff}"`, "\ufffd", "Patient.a[4]")}},
	{"a string that looks like members", pat(`"a":"\"b\":%{ff}"`), []wantStr{val(u8, `"\"b\":%{ff}"`, "\"b\":\ufffd", "Patient.a")}},

	// Dentro de un miembro repetido (#221): la fuente original, con la ruta vigente (plan §2.3, ronda 2).
	{"nested inside a duplicate member", `{"resourceType":"Patient","x":{},"x":{"a":{"b":"\ud800"}}}`, []wantStr{val(ls, `"\ud800"`, "\ufffd", "Patient.x.a.b")}},
	{"name inside a duplicate member", pat(`"x":1,"x":{"b%{ff}":1}`), []wantStr{nam(u8, `"b%{ff}"`, "b\ufffd", "Patient.x")}},
	{"array inside a duplicate member", pat(`"x":1,"x":[{"k":"%{ff}"}]`), []wantStr{val(u8, `"%{ff}"`, "\ufffd", "Patient.x[0].k")}},
	{"second item of an array inside a duplicate member", pat(`"x":1,"x":[{"a":1},{"b":"%{ff}"}]`), []wantStr{val(u8, `"%{ff}"`, "\ufffd", "Patient.x[1].b")}},
	{"third occurrence", pat(`"x":1,"x":2,"x":{"k":"%{ff}"}`), []wantStr{val(u8, `"%{ff}"`, "\ufffd", "Patient.x.k")}},
	{"the kept member and the repeated one", pat(`"x":{"a":"%{fe}"},"x":{"a":"%{ff}"}`), []wantStr{
		val(u8, `"%{fe}"`, "\ufffd", "Patient.x.a"), val(u8, `"%{ff}"`, "\ufffd", "Patient.x.a")}},
	{"the path comes back after a duplicate member", pat(`"x":{"a":1},"x":{"b":"%{fe}"},"y":{"c":"%{ff}"}`), []wantStr{
		val(u8, `"%{fe}"`, "\ufffd", "Patient.x.b"), val(u8, `"%{ff}"`, "\ufffd", "Patient.y.c")}},
	{"duplicate inside an array item", pat(`"name":[{"family":"A","family":"%{ff}"}]`), []wantStr{val(u8, `"%{ff}"`, "\ufffd", famExpr)}},
	{"the repeated string itself", pat(`"gender":"male","gender":"fe%{ff}male"`), []wantStr{val(u8, `"fe%{ff}male"`, "fe\ufffdmale", "Patient.gender")}},
	{"companion inside a duplicate", pat(`"_gender":{"id":"1"},"_gender":{"id":"%{ff}"}`), []wantStr{val(u8, `"%{ff}"`, "\ufffd", "Patient.gender.id")}},
	{"a repeated name with a defect is reported twice", pat(`"a%{ff}":1,"a%{ff}":2`), []wantStr{
		nam(u8, `"a%{ff}":1`, "a\ufffd", "Patient"), nam(u8, `"a%{ff}":2`, "a\ufffd", "Patient")}},
	{"a deep duplicate", pat(`"a":{"b":[{"c":1,"c":{"d":["x","%{ff}"]}}]}`), []wantStr{val(u8, `"%{ff}"`, "\ufffd", "Patient.a.b[0].c.d[1]")}},
	// Nombres que chocan al decodificar (ronda 1, hallazgo 4): Strings no los junta, cada uno es su string.
	{"escape then raw U+FFFD", pat(`"\ud800":1,"%{ef}%{bf}%{bd}":2`), []wantStr{nam(ls, `"\ud800":1`, "\ufffd", "Patient")}},
	{"raw U+FFFD then escape", pat(`"%{ef}%{bf}%{bd}":1,"\ud800":2`), []wantStr{nam(ls, `"\ud800":2`, "\ufffd", "Patient")}},
	{"byte FF then raw U+FFFD", pat(`"%{ff}":1,"%{ef}%{bf}%{bd}":2`), []wantStr{nam(u8, `"%{ff}":1`, "\ufffd", "Patient")}},
	{"raw U+FFFD then byte FF", pat(`"%{ef}%{bf}%{bd}":1,"%{ff}":2`), []wantStr{nam(u8, `"%{ff}":2`, "\ufffd", "Patient")}},

	// La raíz (plan §2.3, ronda 1, hallazgo 9).
	{"root name with a dot is delimited", `{"resourceType":"Pat.ient","id":"p%{ff}1"}`, []wantStr{val(u8, `"p%{ff}1"`, "p\ufffd1", "`Pat.ient`.id")}},
	{"root name given by an escape", `{"resourceType":"Pat\u0069ent","id":"p%{ff}1"}`, []wantStr{val(u8, `"p%{ff}1"`, "p\ufffd1", "Patient.id")}},
	{"the first resourceType, wherever it is", `{"id":"p%{ff}1","resourceType":"Patient"}`, []wantStr{val(u8, `"p%{ff}1"`, "p\ufffd1", "Patient.id")}},
	{"a defect in the root name is at the root", `{"resourceType":"Pat%{ff}ient"}`, []wantStr{val(u8, `"Pat%{ff}ient"`, "Pat\ufffdient", "`Pat\ufffdient`")}},
	{"a lone surrogate in the root name", `{"resourceType":"Pat\ud800ient"}`, []wantStr{val(ls, `"Pat\ud800ient"`, "Pat\ufffdient", "`Pat\ufffdient`")}},
	{"a defect in the root name and then one in an element", `{"resourceType":"P%{ff}","id":"%{fe}"}`, []wantStr{
		val(u8, `"P%{ff}"`, "P\ufffd", "`P\ufffd`"), val(u8, `"%{fe}"`, "\ufffd", "`P\ufffd`.id")}},
	{"a second resourceType is an element", `{"resourceType":"Patient","resourceType":"%{ff}"}`, []wantStr{val(u8, `"%{ff}"`, "\ufffd", "Patient.resourceType")}},
	{"empty root name reports nothing", `{"resourceType":"","id":"p%{ff}1"}`, nil},
	{"missing root name reports nothing", `{"id":"p%{ff}1"}`, nil},
	{"numeric root name reports nothing", `{"resourceType":5,"id":"p%{ff}1"}`, nil},
	{"null root name reports nothing", `{"resourceType":null,"id":"p%{ff}1"}`, nil},
	{"object root name reports nothing", `{"resourceType":{"a":"%{ff}"},"id":"p%{ff}1"}`, nil},
	{"array root name reports nothing", `{"resourceType":["Patient"],"id":"p%{ff}1"}`, nil},
	{"the first resourceType decides", `{"resourceType":5,"resourceType":"Patient","id":"p%{ff}1"}`, nil},
	{"an empty first resourceType decides", `{"resourceType":"","resourceType":"Patient","id":"p%{ff}1"}`, nil},
	{"resourceType in a nested object is not the root", `{"a":{"resourceType":"Patient"},"id":"p%{ff}1"}`, nil},
	{"resourceType with another case is not the root", `{"ResourceType":"Patient","id":"p%{ff}1"}`, nil},
	{"root that is an array reports nothing", `[{"resourceType":"Patient","id":"p%{ff}1"}]`, nil},
	{"root that is a string reports nothing", `"p%{ff}1"`, nil},
	{"root name as an escaped name", `{"resource\u0054ype":"Patient","id":"p%{ff}1"}`, []wantStr{val(u8, `"p%{ff}1"`, "p\ufffd1", "Patient.id")}},
	{"no defects at all", pat(`"id":"p1","name":[{"family":"Doe","given":["Jane"]}]`), nil},
}

// resolve arma los BadString esperados de un caso, en el orden de la fuente.
func (c strCase) resolve(t testing.TB) ([]byte, []BadString) {
	t.Helper()
	src := raw(c.in)
	out := make([]BadString, 0, len(c.want))
	for _, w := range c.want {
		at := raw(w.at)
		if n := bytes.Count(src, at); n != 1 {
			t.Fatalf("%s: %q appears %d times in the input, want once", c.name, w.at, n)
		}
		out = append(out, BadString{Defect: w.defect, IsName: w.name, Value: w.value, Expression: w.expr, Offset: bytes.Index(src, at)})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Offset != out[j].Offset {
			return out[i].Offset < out[j].Offset
		}
		return out[i].Defect < out[j].Defect
	})
	return src, out
}

func TestStrings(t *testing.T) {
	for _, tt := range stringsCases {
		t.Run(tt.name, func(t *testing.T) {
			src, want := tt.resolve(t)
			if !json.Valid(src) {
				t.Fatalf("the case is not valid JSON: %q", src)
			}
			if got := Strings(src); !slices.Equal(got, want) {
				t.Errorf("Strings\n got: %+v\nwant: %+v", got, want)
			}
			// La pasada completa, sin camino rápido, da lo mismo.
			if got := scanStrings(src); !slices.Equal(got, want) {
				t.Errorf("scanStrings\n got: %+v\nwant: %+v", got, want)
			}
		})
	}
}

// Strings se puede llamar otra vez con el pool caliente y da lo mismo (nada se queda de la entrada anterior).
func TestStringsReuse(t *testing.T) {
	firstSrc := make([][]byte, 0, len(stringsCases))
	firstWant := make([][]BadString, 0, len(stringsCases))
	for _, tt := range stringsCases {
		src, want := tt.resolve(t)
		firstSrc, firstWant = append(firstSrc, src), append(firstWant, want)
	}
	for round := 0; round < 3; round++ {
		for i, src := range firstSrc {
			if got := Strings(src); !slices.Equal(got, firstWant[i]) {
				t.Fatalf("round %d, %s\n got: %+v\nwant: %+v", round, stringsCases[i].name, got, firstWant[i])
			}
		}
	}
}

// ---------------------------------------------------------------------------------------------------------------
// El oráculo: un lexer propio sobre los bytes crudos y su propio parser de escapes. No usa Strings, ni unquote, ni
// los tokens de json.Decoder, que ya traen U+FFFD (plan §5, ronda 1, hallazgo 7). Solo supone JSON válido.

// oSpan es un string de la fuente: el offset de su comilla de apertura y sus bytes crudos entre comillas.
type oSpan struct {
	off   int
	raw   []byte
	depth int // objetos y arreglos abiertos donde está el string
	name  bool
}

func oWS(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' }

func oSpans(src []byte) []oSpan {
	var out []oSpan
	depth := 0
	for i := 0; i < len(src); {
		switch src[i] {
		case '{', '[':
			depth++
			i++
		case '}', ']':
			depth--
			i++
		case '"':
			j := i + 1
			for src[j] != '"' {
				if src[j] == '\\' {
					j++ // lo que sigue a una barra no cierra el string ni empieza un escape
				}
				j++
			}
			k := j + 1
			for k < len(src) && oWS(src[k]) {
				k++
			}
			out = append(out, oSpan{off: i, raw: src[i+1 : j], depth: depth, name: k < len(src) && src[k] == ':'})
			i = j + 1
		default:
			i++
		}
	}
	return out
}

func oHex(b []byte) int {
	n := 0
	for _, c := range b {
		switch {
		case c >= '0' && c <= '9':
			n = n*16 + int(c-'0')
		case c >= 'a' && c <= 'f':
			n = n*16 + int(c-'a') + 10
		default: // A-F
			n = n*16 + int(c-'A') + 10
		}
	}
	return n
}

// oClassify dice si los bytes crudos de un string tienen UTF-8 inválido y si tienen un surrogate suelto. Los
// bytes se revisan por tramos entre escapes, y los escapes se leen en una lista de unidades: -1 es un tramo de
// texto o un escape que no es \u.
func oClassify(rawStr []byte) (badUTF8, lone bool) {
	var units []int
	runStart := 0
	flush := func(end int) {
		if end > runStart {
			if !utf8.Valid(rawStr[runStart:end]) {
				badUTF8 = true
			}
			units = append(units, -1)
		}
	}
	for i := 0; i < len(rawStr); {
		if rawStr[i] != '\\' {
			i++
			continue
		}
		flush(i)
		if rawStr[i+1] == 'u' {
			units = append(units, oHex(rawStr[i+2:i+6]))
			i += 6
		} else {
			units = append(units, -1)
			i += 2
		}
		runStart = i
	}
	flush(len(rawStr))
	for k := 0; k < len(units); k++ {
		switch u := units[k]; {
		case u >= 0xd800 && u <= 0xdbff:
			if k+1 < len(units) && units[k+1] >= 0xdc00 && units[k+1] <= 0xdfff {
				k++ // un par
			} else {
				lone = true
			}
		case u >= 0xdc00 && u <= 0xdfff:
			lone = true
		}
	}
	return badUTF8, lone
}

// oDecode es el valor que entrega encoding/json para el string de la fuente.
func oDecode(src []byte, s oSpan) string {
	var out string
	if err := json.Unmarshal(src[s.off:s.off+len(s.raw)+2], &out); err != nil {
		panic(err)
	}
	return out
}

// oRootOK dice si la raíz tiene nombre: un objeto cuyo primer resourceType es un string no vacío.
func oRootOK(src []byte, spans []oSpan) bool {
	i := 0
	for i < len(src) && oWS(src[i]) {
		i++
	}
	if i >= len(src) || src[i] != '{' {
		return false
	}
	for _, s := range spans {
		if s.depth != 1 || !s.name || oDecode(src, s) != "resourceType" {
			continue
		}
		k := s.off + len(s.raw) + 2
		for oWS(src[k]) {
			k++
		}
		k++ // los dos puntos
		for oWS(src[k]) {
			k++
		}
		if src[k] != '"' {
			return false
		}
		for _, v := range spans {
			if v.off == k {
				return oDecode(src, v) != ""
			}
		}
		return false
	}
	return false
}

type oFinding struct {
	off    int
	defect Defect
	name   bool
}

// oFindings son los (offset, defecto) de src según el oráculo, en el orden de la fuente.
func oFindings(src []byte) []oFinding {
	spans := oSpans(src)
	if !oRootOK(src, spans) {
		return nil
	}
	var out []oFinding
	for _, s := range spans {
		bad, lone := oClassify(s.raw)
		if bad {
			out = append(out, oFinding{s.off, InvalidUTF8, s.name})
		}
		if lone {
			out = append(out, oFinding{s.off, LoneSurrogate, s.name})
		}
	}
	return out
}

// Los tests del oráculo: si el oráculo falla, el fuzz no prueba nada.
func TestOracleLexer(t *testing.T) {
	for _, tt := range []struct {
		in   string
		want []oSpan
	}{
		{`{"a":"b"}`, []oSpan{{1, []byte("a"), 1, true}, {5, []byte("b"), 1, false}}},
		{`"x"`, []oSpan{{0, []byte("x"), 0, false}}},
		{`{"a" : "b"}`, []oSpan{{1, []byte("a"), 1, true}, {7, []byte("b"), 1, false}}},
		{`["a",["b"]]`, []oSpan{{1, []byte("a"), 1, false}, {6, []byte("b"), 2, false}}},
		// Una barra protege la comilla; dos barras no.
		{`["a\"b","c"]`, []oSpan{{1, []byte(`a\"b`), 1, false}, {8, []byte("c"), 1, false}}},
		{`["a\\","c"]`, []oSpan{{1, []byte(`a\\`), 1, false}, {7, []byte("c"), 1, false}}},
		{`["a\\\"","c"]`, []oSpan{{1, []byte(`a\\\"`), 1, false}, {9, []byte("c"), 1, false}}},
		// Lo que parece estructura dentro de un string no lo es.
		{`{"a":"{[,:]}"}`, []oSpan{{1, []byte("a"), 1, true}, {5, []byte("{[,:]}"), 1, false}}},
		{"{\"a\"\n:\n\"b\"}", []oSpan{{1, []byte("a"), 1, true}, {7, []byte("b"), 1, false}}},
		{`{"a":1,"b":[true,null,-2.5e3]}`, []oSpan{{1, []byte("a"), 1, true}, {7, []byte("b"), 1, true}}},
	} {
		got := oSpans([]byte(tt.in))
		if len(got) != len(tt.want) {
			t.Errorf("%s: %d spans, want %d", tt.in, len(got), len(tt.want))
			continue
		}
		for i := range got {
			if got[i].off != tt.want[i].off || !bytes.Equal(got[i].raw, tt.want[i].raw) || got[i].depth != tt.want[i].depth || got[i].name != tt.want[i].name {
				t.Errorf("%s: span %d is %+v, want %+v", tt.in, i, got[i], tt.want[i])
			}
		}
	}
}

func TestOracleClassify(t *testing.T) {
	for _, tt := range []struct {
		in        string
		bad, lone bool
	}{
		{``, false, false},
		{`abc`, false, false},
		{`a%{ff}b`, true, false},
		{`%{c3}%{a9}`, false, false},
		{`%{c3}`, true, false},
		{`%{e2}%{82}`, true, false},
		{`%{e2}%{82}%{ac}`, false, false},
		{`%{c0}%{af}`, true, false},
		{`%{ed}%{a0}%{80}`, true, false},
		{`%{f4}%{90}%{80}%{80}`, true, false},
		{`%{f4}%{8f}%{bf}%{bf}`, false, false},
		// Los tramos se revisan solos: un escape entre dos mitades no las junta.
		{`%{e2}%{82}\n%{ac}`, true, false},
		{`%{e2}\n%{82}%{ac}`, true, false},
		{`\ud800`, false, true},
		{`\udc00`, false, true},
		{`\ud800\udc00`, false, false},
		{`\udc00\ud800`, false, true},
		{`\ud800\ud800`, false, true},
		{`\ud800\ud800\udc00`, false, true},
		{`\ud800\udc00\udc00`, false, true},
		{`\uD83D\uDE00`, false, false},
		{`\ud800a`, false, true},
		{`\ud800\n\udc00`, false, true},
		{`\ud800\u0041`, false, true},
		{`\ud800\\udc00`, false, true},
		{`\\ud800`, false, false},
		{`\\\ud800`, false, true},
		{`\\\\\ud800`, false, true},
		{`\\\\ud800`, false, false},
		{`\\ud83d\ude00`, false, true},
		{`\\\ud83d\ude00`, false, false},
		{`\ud7ff\ue000`, false, false},
		{`\ud800%{ff}`, true, true},
	} {
		bad, lone := oClassify(raw(tt.in))
		if bad != tt.bad || lone != tt.lone {
			t.Errorf("%q: bad=%v lone=%v, want bad=%v lone=%v", tt.in, bad, lone, tt.bad, tt.lone)
		}
	}
}

// El oráculo coincide con las tablas escritas a mano: sus esperados y sus valores decodificados son los que
// entrega encoding/json (no corre Strings).
func TestOracleAgreesWithTheTable(t *testing.T) {
	for _, tt := range stringsCases {
		t.Run(tt.name, func(t *testing.T) {
			src, want := tt.resolve(t)
			var wantF []oFinding
			for _, w := range want {
				wantF = append(wantF, oFinding{w.Offset, w.Defect, w.IsName})
				s, found := oSpan{}, false
				for _, sp := range oSpans(src) {
					if sp.off == w.Offset {
						s, found = sp, true
					}
				}
				if !found {
					t.Fatalf("offset %d is not the opening quote of a string", w.Offset)
				}
				if v := oDecode(src, s); v != w.Value {
					t.Errorf("value at %d: encoding/json reads %q, the table says %q", w.Offset, v, w.Value)
				}
			}
			if got := oFindings(src); !slices.Equal(got, wantF) {
				t.Errorf("oracle\n got: %+v\nwant: %+v", got, wantF)
			}
		})
	}
}

// compareToOracle compara Strings con el oráculo en una entrada de JSON válido: el multiconjunto de
// (offset, defecto, nombre), el orden de la fuente y el valor decodificado.
func compareToOracle(t testing.TB, src []byte) {
	t.Helper()
	got := Strings(src)
	if full := scanStrings(src); !slices.Equal(got, full) {
		t.Fatalf("Strings and scanStrings differ on %q\n got: %+v\nfull: %+v", src, got, full)
	}
	want := oFindings(src)
	gotF := make([]oFinding, 0, len(got))
	for i, g := range got {
		gotF = append(gotF, oFinding{g.Offset, g.Defect, g.IsName})
		if i > 0 && (g.Offset < got[i-1].Offset || (g.Offset == got[i-1].Offset && g.Defect <= got[i-1].Defect)) {
			t.Fatalf("%q: entries out of order at %d: %+v then %+v", src, i, got[i-1], g)
		}
		if g.Expression == "" {
			t.Fatalf("%q: entry %d has no expression: %+v", src, i, g)
		}
	}
	less := func(a, b oFinding) int {
		if a.off != b.off {
			return a.off - b.off
		}
		return int(a.defect) - int(b.defect)
	}
	slices.SortFunc(gotF, less)
	slices.SortFunc(want, less)
	if !slices.Equal(gotF, want) {
		t.Fatalf("%q\n got: %+v\nwant: %+v", src, gotF, want)
	}
	spans := map[int]oSpan{}
	for _, s := range oSpans(src) {
		spans[s.off] = s
	}
	for _, g := range got {
		if v := oDecode(src, spans[g.Offset]); v != g.Value {
			t.Fatalf("%q: value at %d is %q, encoding/json reads %q", src, g.Offset, g.Value, v)
		}
	}
}

func FuzzStrings(f *testing.F) {
	for _, tt := range stringsCases {
		f.Add(raw(tt.in))
	}
	f.Add([]byte(`{"resourceType":"Patient","a":[1,{"b":"x\\\ud800y"}]}`))
	f.Fuzz(func(t *testing.T, src []byte) {
		if !json.Valid(src) {
			return
		}
		compareToOracle(t, src)
	})
}

// ---------------------------------------------------------------------------------------------------------------
// Documentos al azar, con la ruta que arma el generador mientras los escribe: un oráculo de rutas independiente de
// Strings. Con una semilla fija, así que es determinista.

type genAtom struct {
	raw     string // lo que va entre comillas (con %{xx})
	seg     string // cómo aparece en una ruta (ya sin el «_» de un compañero, y delimitado si hace falta)
	defects []Defect
}

var genNames = []genAtom{
	{`a`, "a", nil}, {`name`, "name", nil}, {`_name`, "name", nil}, {`_`, "_", nil}, {`a.b`, "`a.b`", nil},
	{`a-b`, "`a-b`", nil}, {`q\u0041`, "qA", nil}, {`x1`, "x1", nil}, {`1x`, "`1x`", nil},
	{`na%{ff}me`, "`na\ufffdme`", []Defect{u8}}, {`x\ud800y`, "`x\ufffdy`", []Defect{ls}},
	{`_z%{fe}`, "`z\ufffd`", []Defect{u8}},
}

var genValues = []genAtom{
	{`plain`, "", nil}, {`caf%{c3}%{a9}`, "", nil}, {`\ud83d\ude00`, "", nil}, {`\\ud800`, "", nil}, {``, "", nil},
	{`x%{ff}y`, "", []Defect{u8}}, {`x\udc00`, "", []Defect{ls}}, {`%{ff}\ud800`, "", []Defect{u8, ls}},
	{`%{e2}%{82}`, "", []Defect{u8}}, {`\ud800\ud800`, "", []Defect{ls}},
}

type gen struct {
	rng  *rand.Rand
	buf  []byte
	want []BadString
}

func (g *gen) ws() {
	switch g.rng.Intn(6) {
	case 0:
		g.buf = append(g.buf, ' ')
	case 1:
		g.buf = append(g.buf, '\n')
	}
}

// str escribe un string y registra sus fallas; path es la ruta que se informa.
func (g *gen) str(a genAtom, isName bool, path string) {
	off := len(g.buf)
	g.buf = append(g.buf, '"')
	g.buf = append(g.buf, raw(a.raw)...)
	g.buf = append(g.buf, '"')
	for _, d := range a.defects {
		g.want = append(g.want, BadString{Defect: d, IsName: isName, Expression: path, Offset: off})
	}
}

func (g *gen) value(path string, depth int) {
	g.ws()
	switch k := g.rng.Intn(10); {
	case k < 4 || depth >= 4:
		g.str(genValues[g.rng.Intn(len(genValues))], false, path)
	case k == 4:
		g.buf = append(g.buf, "1e400"...)
	case k == 5:
		g.buf = append(g.buf, "null"...)
	case k < 8:
		g.object(path, depth+1)
	default:
		g.array(path, depth+1)
	}
}

func (g *gen) object(path string, depth int) {
	g.buf = append(g.buf, '{')
	for i, n := 0, g.rng.Intn(5); i < n; i++ {
		if i > 0 {
			g.buf = append(g.buf, ',')
		}
		g.ws()
		a := genNames[g.rng.Intn(len(genNames))] // los nombres se repiten: hay miembros duplicados
		g.str(a, true, path)
		g.ws()
		g.buf = append(g.buf, ':')
		g.value(path+"."+a.seg, depth)
	}
	g.ws()
	g.buf = append(g.buf, '}')
}

func (g *gen) array(path string, depth int) {
	g.buf = append(g.buf, '[')
	for i, n := 0, g.rng.Intn(4); i < n; i++ {
		if i > 0 {
			g.buf = append(g.buf, ',')
		}
		g.value(fmt.Sprintf("%s[%d]", path, i), depth)
	}
	g.buf = append(g.buf, ']')
}

func TestStringsRandomDocuments(t *testing.T) {
	rng := rand.New(rand.NewSource(222))
	withDefects := 0
	for n := 0; n < 600; n++ {
		g := &gen{rng: rng}
		g.buf = append(g.buf, `{"resourceType":"Patient"`...)
		for i, m := 0, 1+rng.Intn(5); i < m; i++ {
			g.buf = append(g.buf, ',')
			g.ws()
			a := genNames[rng.Intn(len(genNames))]
			g.str(a, true, "Patient")
			g.buf = append(g.buf, ':')
			g.value("Patient."+a.seg, 0)
		}
		g.buf = append(g.buf, '}')
		if !json.Valid(g.buf) {
			t.Fatalf("the generator wrote invalid JSON: %q", g.buf)
		}
		// Los generados con el mismo desplazamiento (nombre y defecto) salen en el orden de la fuente.
		sort.SliceStable(g.want, func(i, j int) bool {
			if g.want[i].Offset != g.want[j].Offset {
				return g.want[i].Offset < g.want[j].Offset
			}
			return g.want[i].Defect < g.want[j].Defect
		})
		// El generador y el oráculo coinciden entre sí antes de comparar con Strings.
		genF := make([]oFinding, 0, len(g.want))
		for _, w := range g.want {
			genF = append(genF, oFinding{w.Offset, w.Defect, w.IsName})
		}
		if !slices.Equal(genF, oFindings(g.buf)) {
			t.Fatalf("doc %d %q: the generator and the oracle disagree\n gen: %+v\n oracle: %+v", n, g.buf, genF, oFindings(g.buf))
		}
		got := Strings(g.buf)
		if len(got) != len(g.want) {
			t.Fatalf("doc %d %q: %d entries, want %d\n got: %+v\nwant: %+v", n, g.buf, len(got), len(g.want), got, g.want)
		}
		for i := range got {
			w := g.want[i]
			if got[i].Offset != w.Offset || got[i].Defect != w.Defect || got[i].IsName != w.IsName || got[i].Expression != w.Expression {
				t.Fatalf("doc %d %q: entry %d\n got: %+v\nwant: %+v", n, g.buf, i, got[i], w)
			}
		}
		if len(got) > 0 {
			withDefects++
		}
		compareToOracle(t, g.buf)
	}
	if withDefects < 300 {
		t.Fatalf("only %d of 600 documents have defects: the generator is too tame", withDefects)
	}
}

func TestStringsNoRootReportsNothingEvenWithManyDefects(t *testing.T) {
	src := raw(`{"a":"%{ff}","b":["\ud800"],"c":{"%{fe}":1}}`)
	if got := Strings(src); len(got) != 0 {
		t.Errorf("Strings = %+v, want nothing: there is no resourceType", got)
	}
	if got := scanStrings(src); len(got) != 0 {
		t.Errorf("scanStrings = %+v, want nothing", got)
	}
	// Y la entrada vacía o sin strings.
	for _, in := range []string{`{}`, `[]`, `1`, `null`, `{"resourceType":"Patient"}`} {
		if got := Strings([]byte(in)); len(got) != 0 {
			t.Errorf("Strings(%s) = %+v", in, got)
		}
	}
}
