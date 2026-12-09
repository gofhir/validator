package validator

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
	fhirprim "github.com/gofhir/validator/v2/pkg/primitive"
)

// Plan docs/plans/2026-12-07-primitive-wrong-json-type.md (v4), paso 7: fuzz (§4.6) y dos metamórficos más (§4.4).

// Fuzz: valores de tipo JSON al azar en posiciones primitivas de un recurso base.

// pwFuzzPos es una posición primitiva del Patient base: su ruta en el JSON, su expresión como se escribe, su tipo FHIR en
// la versión (de ahí, y solo de primitive.JSONKind, sale el tipo JSON que se espera) y si va en un arreglo.
type pwFuzzPos struct {
	path     []string // claves desde la raíz (el último elemento es la propiedad primitiva)
	expr     string
	typeOf   func(version string) string
	repeats  bool
	extraURL string // si la posición está en una extensión, su url
}

func pwT(name string) func(string) string { return func(string) string { return name } }

var pwFuzzPositions = []pwFuzzPos{
	{path: []string{"id"}, expr: "Patient.id", typeOf: pwT("id")},
	{path: []string{"language"}, expr: "Patient.language", typeOf: pwT("code")},
	{path: []string{"meta", "versionId"}, expr: "Patient.meta.versionId", typeOf: pwT("id")},
	{path: []string{"meta", "lastUpdated"}, expr: "Patient.meta.lastUpdated", typeOf: pwT("instant")},
	{path: []string{"active"}, expr: "Patient.active", typeOf: pwT("boolean")},
	{path: []string{"gender"}, expr: "Patient.gender", typeOf: pwT("code")},
	{path: []string{"birthDate"}, expr: "Patient.birthDate", typeOf: pwT("date")},
	{path: []string{"deceasedBoolean"}, expr: "Patient.deceasedBoolean", typeOf: pwT("boolean")},
	{path: []string{"multipleBirthInteger"}, expr: "Patient.multipleBirthInteger", typeOf: pwT("integer")},
	{path: []string{"name", "family"}, expr: "Patient.name[0].family", typeOf: pwT("string")},
	{path: []string{"name", "given"}, expr: "Patient.name[0].given", typeOf: pwT("string"), repeats: true},
	{path: []string{"identifier", "system"}, expr: "Patient.identifier[0].system", typeOf: pwT("uri")},
	{path: []string{"identifier", "value"}, expr: "Patient.identifier[0].value", typeOf: pwT("string")},
	{path: []string{"generalPractitioner", "display"}, expr: "Patient.generalPractitioner[0].display", typeOf: pwT("string")},
	{path: []string{"photo", "url"}, expr: "Patient.photo[0].url", typeOf: pwT("url")},
	{path: []string{"photo", "creation"}, expr: "Patient.photo[0].creation", typeOf: pwT("dateTime")},
	{path: []string{"photo", "size"}, expr: "Patient.photo[0].size", typeOf: func(version string) string {
		if version == "5.0.0" { // R5: Attachment.size es integer64, un string en JSON (R5 §2.1.6.4)
			return "integer64"
		}
		return "unsignedInt"
	}},
	{path: []string{"extension", "valueDecimal"}, expr: "Patient.extension[0].valueDecimal", typeOf: pwT("decimal"), extraURL: "http://example.org/fuzz-decimal"},
	{path: []string{"extension", "valueCode"}, expr: "Patient.extension[1].valueCode", typeOf: pwT("code"), extraURL: "http://example.org/fuzz-code"},
}

// Los valores con que se llena una posición, por tipo JSON. Son literales de la fuente.
var (
	pwFuzzNumbers = []string{"0", "1", "-1", "2", "1.0", "1.50", "1e2", "1E-2", "-0", "12345678901234567890", "3.14159265358979323846"}
	pwFuzzStrings = []string{`""`, `"true"`, `"false"`, `"yes"`, `"2"`, `"-1"`, `"dos"`, `"1.50"`, `"+2"`, `"1e2"`, `" 2"`,
		`"2020-01-01"`, `"x"`, `"http://a.example/b"`, `"é"`}
)

// pwFuzzReader lee los bytes del fuzzer en círculo; sin bytes da ceros.
type pwFuzzReader struct {
	data []byte
	i    int
}

func (r *pwFuzzReader) next() int {
	if len(r.data) == 0 {
		return 0
	}
	b := r.data[r.i%len(r.data)]
	r.i++
	return int(b)
}

// scalar escribe un escalar al azar: su literal y su tipo JSON, con los nombres de primitive.JSONKind.
func (r *pwFuzzReader) scalar() (lit, kind string) {
	switch r.next() % 3 {
	case 0:
		return []string{"true", "false"}[r.next()%2], fhirprim.KindBoolean
	case 1:
		return pwFuzzNumbers[r.next()%len(pwFuzzNumbers)], fhirprim.KindNumber
	}
	return pwFuzzStrings[r.next()%len(pwFuzzStrings)], fhirprim.KindString
}

// pwFuzzBuild arma el Patient con un valor al azar en cada posición y devuelve el JSON y, por expresión, los errores de
// tipo que se esperan (cada escalar de tipo JSON distinto del que pide su primitivo da exactamente uno; un objeto, un
// arreglo o un null, ninguno: ya los informa la forma, y no son del alcance del incremento).
func pwFuzzBuild(data []byte, version string) (doc []byte, want map[string]int) {
	r := &pwFuzzReader{data: data}
	want = map[string]int{}
	// Una raíz y, por posición, el objeto que la contiene (un arreglo de un objeto, salvo meta)
	holders := map[string]map[string]string{} // clave del contenedor -> propiedad -> literal
	order := []string{}
	holder := func(p pwFuzzPos) map[string]string {
		key := strings.Join(p.path[:len(p.path)-1], ".")
		if p.extraURL != "" {
			key += "#" + p.extraURL
		}
		if holders[key] == nil {
			holders[key] = map[string]string{}
			order = append(order, key)
		}
		return holders[key]
	}
	for _, p := range pwFuzzPositions {
		prop := p.path[len(p.path)-1]
		expected, ok := fhirprim.JSONKind(p.typeOf(version))
		if !ok {
			panic("the position's type is not a primitive: " + p.typeOf(version))
		}
		if p.extraURL != "" {
			holder(p) // las dos están siempre: su índice no depende de cuál lleva valor
		}
		choice := r.next() % 10
		if choice == 9 { // sin valor
			continue
		}
		if p.repeats {
			n := choice % 4 // 0 a 3 ítems
			items := make([]string, 0, n)
			for i := 0; i < n; i++ {
				switch r.next() % 8 {
				case 6:
					items = append(items, "null")
				case 7:
					items = append(items, "{}")
				default:
					lit, kind := r.scalar()
					items = append(items, lit)
					if kind != expected {
						want[fmt.Sprintf("%s[%d]", p.expr, i)]++
					}
				}
			}
			holder(p)[prop] = "[" + strings.Join(items, ",") + "]"
			continue
		}
		switch choice {
		case 6:
			holder(p)[prop] = `{"x":1}`
		case 7:
			holder(p)[prop] = `["a"]`
		case 8:
			holder(p)[prop] = "null"
		default:
			lit, kind := r.scalar()
			holder(p)[prop] = lit
			if kind != expected {
				want[p.expr]++
			}
		}
	}
	var b strings.Builder
	b.WriteString(`{"resourceType":"Patient"`)
	// Los contenedores: meta es un objeto; name, identifier, generalPractitioner y photo, el ítem 0 de un arreglo;
	// extension, el ítem 0 (decimal) y 1 (code), cada uno con su url.
	members := func(h map[string]string) string {
		keys := make([]string, 0, len(h))
		for k := range h {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			parts = append(parts, strconv.Quote(k)+":"+h[k])
		}
		return strings.Join(parts, ",")
	}
	var extensions []string
	for _, key := range order {
		h := holders[key]
		switch {
		case key == "":
			fmt.Fprintf(&b, ",%s", members(h))
		case key == "meta":
			fmt.Fprintf(&b, `,"meta":{%s}`, members(h))
		case strings.HasPrefix(key, "extension#"):
			ext := fmt.Sprintf(`"url":%q`, strings.TrimPrefix(key, "extension#"))
			if len(h) > 0 {
				ext += "," + members(h)
			}
			extensions = append(extensions, "{"+ext+"}")
		default:
			fmt.Fprintf(&b, `,%q:[{%s}]`, key, members(h))
		}
	}
	if len(extensions) > 0 {
		fmt.Fprintf(&b, `,"extension":[%s]`, strings.Join(extensions, ","))
	}
	b.WriteString("}")
	return []byte(b.String()), want
}

// FuzzNormalizeWrongJSONType pone valores de tipo JSON al azar (booleano, número, string, objeto, arreglo, null) en las
// posiciones primitivas de un Patient y comprueba que da exactamente un TYPE_WRONG_JSON_TYPE por posición escalar mal
// tipada, ninguno donde el tipo JSON es el que pide el primitivo o donde el valor no es escalar, y ninguno repetido.
// El tipo JSON esperado sale de primitive.JSONKind (la tabla de ADR-006), no de una tabla propia.
//
// La versión sale de PWFUZZ_VERSION (4.0.1, 4.3.0 o 5.0.0) o, si no está, del primer byte.
func FuzzNormalizeWrongJSONType(f *testing.F) {
	f.Add([]byte{}, uint8(0))
	f.Add([]byte{0, 0, 1, 1, 2, 2, 3, 3}, uint8(1))
	f.Add([]byte{1, 5, 2, 7, 0, 3, 4, 9, 0, 1}, uint8(2))
	f.Add([]byte("a deliberately mixed seed of bytes 0123456789"), uint8(0))
	f.Add(bytes.Repeat([]byte{1, 0, 5, 3}, 40), uint8(1))
	f.Add(bytes.Repeat([]byte{4, 2, 7, 1, 6, 3}, 40), uint8(2))
	f.Fuzz(func(t *testing.T, data []byte, vb uint8) {
		version := crVersions[int(vb)%len(crVersions)]
		if v := os.Getenv("PWFUZZ_VERSION"); v != "" {
			version = v
		}
		body, want := pwFuzzBuild(data, version)
		if !json.Valid(body) {
			t.Fatalf("the generated document is not JSON: %s", body)
		}
		res := pwValidate(t, crValidator(t, version), body)
		got := map[string]int{}
		for _, is := range res.Issues {
			if is.MessageID == string(issue.DiagTypeWrongJSONType) {
				got[strings.Join(is.Expression, ",")]++
			}
		}
		if !pwSameCounts(got, want) {
			t.Fatalf("%s: TYPE_WRONG_JSON_TYPE by position\n got:  %v\n want: %v\n doc: %s", version, got, want, body)
		}
	})
}

func pwSameCounts(a, b map[string]int) bool {
	if len(a) != len(b) {
		return false
	}
	for k, n := range a {
		if b[k] != n {
			return false
		}
	}
	return true
}

// Metamórficos de más: reordenar las claves, y una extensión desconocida.

// pwNode es un valor JSON con el orden de sus claves y los literales de sus números.
type pwNode struct {
	kind    byte // '{', '[' o 0 (escalar)
	keys    []string
	members []*pwNode // de un objeto (con keys) o de un arreglo
	lit     []byte    // del escalar
}

func pwParseNode(dec *json.Decoder) (*pwNode, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch d := tok.(type) {
	case json.Delim:
		n := &pwNode{kind: byte(d)}
		for dec.More() {
			if d == '{' {
				k, err := dec.Token()
				if err != nil {
					return nil, err
				}
				n.keys = append(n.keys, k.(string))
			}
			m, err := pwParseNode(dec)
			if err != nil {
				return nil, err
			}
			n.members = append(n.members, m)
		}
		if _, err := dec.Token(); err != nil {
			return nil, err
		}
		return n, nil
	default:
		lit, err := json.Marshal(tok)
		return &pwNode{lit: lit}, err
	}
}

// write escribe n; con reverse, las claves de cada objeto en el orden contrario al de la fuente.
func (n *pwNode) write(b *bytes.Buffer, reverse bool) {
	switch n.kind {
	case '{':
		idx := make([]int, len(n.keys))
		for i := range idx {
			idx[i] = i
		}
		if reverse {
			slices.Reverse(idx)
		}
		b.WriteByte('{')
		for j, i := range idx {
			if j > 0 {
				b.WriteByte(',')
			}
			k, _ := json.Marshal(n.keys[i])
			b.Write(k)
			b.WriteByte(':')
			n.members[i].write(b, reverse)
		}
		b.WriteByte('}')
	case '[':
		b.WriteByte('[')
		for i, m := range n.members {
			if i > 0 {
				b.WriteByte(',')
			}
			m.write(b, reverse)
		}
		b.WriteByte(']')
	default:
		b.Write(n.lit)
	}
}

// pwReverseKeys es src con las claves de todo objeto en el orden contrario (los literales, intactos).
func pwReverseKeys(t testing.TB, src []byte) []byte {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(src))
	n, err := pwParseNode(dec)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	n.write(&out, true)
	return out.Bytes()
}

// pwKeys son los issues de res sin su ubicación ni su orden, y sin los de las expresiones que empiezan con skip.
func pwKeys(res *issue.Result, skip string) []string {
	var out []string
	for _, is := range res.Issues {
		expr := strings.Join(is.Expression, ",")
		if skip != "" && strings.HasPrefix(expr, skip) {
			continue
		}
		out = append(out, string(is.Severity)+"|"+is.MessageID+"|"+expr+"|"+is.Diagnostics)
	}
	slices.Sort(out)
	return out
}

// Reordenar las claves de todo objeto no cambia ningún issue, salvo su ubicación: cada caso de las sondas, ×versión.
func TestPrimitiveWrongJSONTypeMetamorphicKeyOrder(t *testing.T) {
	for _, version := range crVersions {
		v := pwValidator(t, version)
		for _, c := range pwCases {
			if !c.runs(version) {
				continue
			}
			t.Run(version+"/"+c.file, func(t *testing.T) {
				src := pwRead(t, "cases", c.file+".json")
				reversed := pwReverseKeys(t, src)
				want := pwKeys(pwValidate(t, v, src), "")
				got := pwKeys(pwValidate(t, v, reversed), "")
				if !slices.Equal(want, got) {
					t.Errorf("reordering the keys changes the issues\n source:   %q\n reversed: %q\n doc: %s", want, got, reversed)
				}
			})
		}
	}
}

// Agregar una extensión desconocida (en meta, que todo recurso tiene) no cambia ningún otro issue: ni el error de tipo,
// ni los que se siguen del texto del valor. Sobre una copia de los datos de cada caso, ×versión.
func TestPrimitiveWrongJSONTypeMetamorphicUnknownExtension(t *testing.T) {
	const url = "http://example.org/StructureDefinition/unknown-wrong-json-type-extension"
	for _, version := range crVersions {
		v := pwValidator(t, version)
		for _, c := range pwCases {
			if !c.runs(version) {
				continue
			}
			t.Run(version+"/"+c.file, func(t *testing.T) {
				src := pwRead(t, "cases", c.file+".json")
				var doc map[string]any
				dec := json.NewDecoder(bytes.NewReader(src))
				dec.UseNumber() // los literales de los números, intactos
				if err := dec.Decode(&doc); err != nil {
					t.Fatal(err)
				}
				meta, _ := doc["meta"].(map[string]any)
				if meta == nil {
					meta = map[string]any{}
				}
				if _, has := meta["extension"]; has {
					t.Skip("the document has a meta.extension already")
				}
				meta["extension"] = []any{map[string]any{"url": url, "valueString": "unknown"}}
				doc["meta"] = meta
				with, err := json.Marshal(doc)
				if err != nil {
					t.Fatal(err)
				}
				root, _ := doc["resourceType"].(string)
				without, err := json.Marshal(func() map[string]any { // la misma copia, sin la extensión
					delete(meta, "extension")
					if len(meta) == 0 {
						delete(doc, "meta")
					}
					return doc
				}())
				if err != nil {
					t.Fatal(err)
				}
				want := pwKeys(pwValidate(t, v, without), "")
				got := pwKeys(pwValidate(t, v, with), root+".meta.extension")
				if !slices.Equal(want, got) {
					t.Errorf("an unknown extension changes the other issues\n without: %q\n with:    %q", want, got)
				}
			})
		}
	}
}
