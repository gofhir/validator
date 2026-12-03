package jsonsource

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"testing"
	"unicode/utf8"
)

// Plan: docs/plans/2026-12-02-loader-unreadable.md, §14.1 y §14.3.
//
// Identify devuelve, de un JSON válido cuyo primer valor es un objeto (sin BOM): el primer nombre repetido a
// cualquier profundidad y, de la raíz, resourceType, id y url. Los nombres se comparan exactos, ya desescapados
// (json.html: «Property names are case-sensitive»; «Property names SHALL be unique»). BadMember es el primer
// miembro de identidad de la raíz, en el orden de la fuente, cuyo valor no es un string (json.html: «properties
// never have null values»; id y url son primitivos string).

// identityOracle calcula lo mismo que Identify sobre json.Decoder.Token con UseNumber, sin usar este paquete: un
// número que no cabe en float64 (1e1000) no lo hace fallar y un json.Number es «no string». Un valor repetido
// de un miembro de identidad no se compara (el recurso es ilegible por el repetido): se guarda el primero.
func identityOracle(src []byte) Identity {
	type frame struct {
		obj       bool
		expectKey bool
		names     map[string]bool
	}
	var got Identity
	seen := map[string]bool{}
	dec := json.NewDecoder(bytes.NewReader(src))
	dec.UseNumber()
	var stack []frame
	curKey := ""
	started := false
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			panic(fmt.Sprintf("oracle: %v on %q", err, src))
		}
		if started && len(stack) == 0 {
			break
		}
		started = true
		depth := len(stack)
		// Un objeto que espera un nombre también puede cerrarse: ese '}' va a la rama de los cierres.
		if d, isD := tok.(json.Delim); depth > 0 && stack[depth-1].obj && stack[depth-1].expectKey && (!isD || d != '}') {
			key, ok := tok.(string)
			if !ok {
				panic("oracle: a name that is not a string")
			}
			top := &stack[depth-1]
			if top.names[key] && !got.HasDuplicate {
				got.HasDuplicate, got.Duplicate = true, key
			}
			top.names[key] = true
			top.expectKey = false
			if depth == 1 {
				curKey = key
			}
			continue
		}
		// valor, o cierre de un objeto o arreglo
		rootValue := depth == 1 && stack[0].obj
		identity := rootValue && (curKey == "resourceType" || curKey == "id" || curKey == "url")
		delim, isDelim := tok.(json.Delim)
		if isDelim && (delim == '}' || delim == ']') {
			stack = stack[:depth-1]
			if depth-1 > 0 && stack[depth-2].obj {
				stack[depth-2].expectKey = true
			}
			continue
		}
		if identity {
			s, isString := tok.(string)
			switch {
			case !isString && got.BadMember == "":
				got.BadMember = curKey
			case isString && !seen[curKey]:
				switch curKey {
				case "resourceType":
					got.ResourceType = s
				case "id":
					got.ID = s
				case "url":
					got.URL = s
				}
			}
			seen[curKey] = true
		}
		if isDelim { // '{' o '['
			stack = append(stack, frame{obj: delim == '{', expectKey: delim == '{', names: map[string]bool{}})
			continue
		}
		if depth > 0 && stack[depth-1].obj {
			stack[depth-1].expectKey = true
		}
	}
	return got
}

// sameIdentity compara dos Identity: con un nombre repetido, los strings de identidad no se comparan (el
// recurso es ilegible y no se leen).
func sameIdentity(a, b Identity) bool {
	if a.HasDuplicate != b.HasDuplicate || a.Duplicate != b.Duplicate || a.BadMember != b.BadMember {
		return false
	}
	return a.HasDuplicate || (a.ResourceType == b.ResourceType && a.ID == b.ID && a.URL == b.URL)
}

func checkIdentity(t *testing.T, src string, want Identity) {
	t.Helper()
	if !json.Valid([]byte(src)) {
		t.Fatalf("the case is not valid JSON: %q", src)
	}
	if got := identityOracle([]byte(src)); !sameIdentity(got, want) {
		t.Errorf("oracle on %q = %+v, want %+v (the hand-written expectation is wrong)", src, got, want)
	}
	if got := Identify([]byte(src)); !sameIdentity(got, want) {
		t.Errorf("Identify(%q) = %+v, want %+v", src, got, want)
	}
	if got, oracle := Identify([]byte(src)), identityOracle([]byte(src)); !sameIdentity(got, oracle) {
		t.Errorf("Identify(%q) = %+v, oracle %+v", src, got, oracle)
	}
}

func TestIdentifyCases(t *testing.T) {
	sd := Identity{ResourceType: "StructureDefinition", ID: "a", URL: "http://x/a"}
	for _, tt := range []struct {
		name string
		src  string
		want Identity
	}{
		{"plain", `{"resourceType":"StructureDefinition","id":"a","url":"http://x/a"}`, sd},
		{"whitespace around", " \n\t{ \"resourceType\" : \"StructureDefinition\" , \"id\" : \"a\" , \"url\" : \"http://x/a\" }\r\n ", sd},
		{"no id, no url", `{"resourceType":"Patient"}`, Identity{ResourceType: "Patient"}},
		{"no resourceType", `{"id":"a"}`, Identity{ID: "a"}},
		{"empty object", `{}`, Identity{}},
		{"empty strings", `{"resourceType":"","id":"","url":""}`, Identity{}},

		// json.html: «Property names are case-sensitive»: ResourceType, ID y URL no son la identidad.
		{"names are case-sensitive", `{"ResourceType":"X","ID":"a","URL":"u","Id":"b","Url":"c","RESOURCETYPE":"Y"}`, Identity{}},
		{"id and ID are two names", `{"resourceType":"X","id":"a","ID":"b"}`, Identity{ResourceType: "X", ID: "a"}},
		{"url and URL are two names", `{"resourceType":"X","url":"u","URL":"v"}`, Identity{ResourceType: "X", URL: "u"}},

		// Los nombres se comparan ya desescapados.
		{"escaped names", `{"\u0072esourceType":"X","\u0069d":"a","ur\u006c":"u"}`, Identity{ResourceType: "X", ID: "a", URL: "u"}},
		{"escaped names, upper-case hex and short escapes", `{"\u0072esourceTyp\u0065":"X","\u0049\u0044":"b","\u0069\u0064":"a","a\/":1}`, Identity{ResourceType: "X", ID: "a"}},
		{"escaped name equal to a plain one is a repeat", `{"id":"a","\u0069d":"b"}`, Identity{HasDuplicate: true, Duplicate: "id"}},
		{"escaped repeat of url", `{"resourceType":"X","url":"u","\u0075rl":"x"}`, Identity{HasDuplicate: true, Duplicate: "url"}},
		{"slash escaped and plain are a repeat", `{"a/b":1,"a\/b":2}`, Identity{HasDuplicate: true, Duplicate: "a/b"}},
		{"surrogate pair name repeated", `{"\uD83D\uDE00":1,"😀":2}`, Identity{HasDuplicate: true, Duplicate: "😀"}},
		{"names with control escapes are distinct", `{"a\n":1,"a\t":2,"a":3}`, Identity{}},

		// Los valores se desescapan.
		{"escaped values", `{"resourceType":"StructureDefinition","id":"ab\n\"c\\","url":"http://x\/á"}`,
			Identity{ResourceType: "StructureDefinition", ID: "ab\n\"c\\", URL: "http://x/á"}},
		{"surrogate pair value", `{"resourceType":"X","id":"\ud83d\ude00"}`, Identity{ResourceType: "X", ID: "😀"}},
		{"unicode value as is", `{"resourceType":"X","id":"ñandú-😀"}`, Identity{ResourceType: "X", ID: "ñandú-😀"}},

		// Nombre repetido: el vacío, en la raíz y anidado; json.html: «Property names SHALL be unique».
		{"empty name repeated at the root", `{"":1,"":2}`, Identity{HasDuplicate: true, Duplicate: ""}},
		{"empty name repeated nested", `{"resourceType":"X","a":{"":1,"":2}}`, Identity{HasDuplicate: true, Duplicate: ""}},
		{"empty name once is not a repeat", `{"":1,"a":{"":2}}`, Identity{}},
		{"empty name in an array of objects", `{"a":[{"":1},{"":2}]}`, Identity{}},
		{"same name in sibling objects", `{"a":{"x":1},"b":{"x":1}}`, Identity{}},
		{"same name in an object and its child", `{"x":{"x":{"x":1}}}`, Identity{}},
		{"same name in objects of an array", `{"a":[{"x":1},{"x":2}]}`, Identity{}},
		{"repeat in an object of an array", `{"a":[{"x":1},{"y":1,"y":2}]}`, Identity{HasDuplicate: true, Duplicate: "y"}},
		{"repeat in a nested array", `{"a":[[{"z":1,"z":2}]]}`, Identity{HasDuplicate: true, Duplicate: "z"}},
		{"repeat deep in the tree", `{"a":{"b":{"c":{"d":1,"d":2}}}}`, Identity{HasDuplicate: true, Duplicate: "d"}},
		{"repeat in the second sibling", `{"a":{"x":1},"b":{"x":1,"x":2}}`, Identity{HasDuplicate: true, Duplicate: "x"}},
		{"first repeat in source order is reported", `{"a":1,"b":1,"b":2,"a":2}`, Identity{HasDuplicate: true, Duplicate: "b"}},
		{"first repeat, nested before the root's", `{"n":{"z":1,"z":2},"m":1,"m":2}`, Identity{HasDuplicate: true, Duplicate: "z"}},
		{"first repeat, the root's before a nested one", `{"m":1,"m":2,"n":{"z":1,"z":2}}`, Identity{HasDuplicate: true, Duplicate: "m"}},
		{"repeated resourceType", `{"resourceType":"A","resourceType":"B"}`, Identity{HasDuplicate: true, Duplicate: "resourceType"}},
		{"repeated id", `{"resourceType":"A","id":"a","id":"b"}`, Identity{HasDuplicate: true, Duplicate: "id"}},
		{"repeated url", `{"resourceType":"A","url":"u","x":1,"url":"u"}`, Identity{HasDuplicate: true, Duplicate: "url"}},
		{"repeated identity members, the first repeat wins", `{"resourceType":"A","id":"a","url":"u","url":"v","id":"b"}`, Identity{HasDuplicate: true, Duplicate: "url"}},
		{"repeated nested resourceType", `{"resourceType":"A","contained":[{"resourceType":"B","resourceType":"C"}]}`, Identity{HasDuplicate: true, Duplicate: "resourceType"}},

		// Solo cuentan los miembros de identidad de la raíz.
		{"nested id and url do not count", `{"resourceType":"X","a":{"id":"n","url":"n","resourceType":"Y"}}`, Identity{ResourceType: "X"}},
		{"id in an array of objects does not count", `{"resourceType":"X","b":[{"id":"n","url":"n"}]}`, Identity{ResourceType: "X"}},
		{"nested id before the root's", `{"a":{"id":"n"},"id":"a","resourceType":"X"}`, Identity{ResourceType: "X", ID: "a"}},
		{"identity after other members", `{"name":"n","status":"active","kind":"resource","a":[1,2,{"id":"z"}],"differential":{"element":[{"id":"E"}]},"id":"a","url":"u","resourceType":"X"}`,
			Identity{ResourceType: "X", ID: "a", URL: "u"}},
		{"nested non-string id does not make a bad member", `{"resourceType":"X","a":{"id":5,"url":null}}`, Identity{ResourceType: "X"}},
		{"contained resource keeps its own identity", `{"resourceType":"Bundle","id":"b","entry":[{"resource":{"resourceType":"Patient","id":"p"}}]}`, Identity{ResourceType: "Bundle", ID: "b"}},

		// 1e1000 no cabe en float64: como valor de otro miembro no afecta, como id es un número (no string).
		{"1e1000 as an unrelated member", `{"resourceType":"X","n":1e1000,"id":"a","m":[1e1000,-1e1000]}`, Identity{ResourceType: "X", ID: "a"}},
		{"1e1000 as the id", `{"resourceType":"X","id":1e1000}`, Identity{ResourceType: "X", BadMember: "id"}},
		{"1e1000 as the url", `{"resourceType":"X","url":1e1000,"id":"a"}`, Identity{ResourceType: "X", ID: "a", BadMember: "url"}},
		{"1e1000 as the resourceType", `{"resourceType":1e1000}`, Identity{BadMember: "resourceType"}},

		// El primer miembro de identidad que no es string, en el orden de la fuente.
		{"first bad member in source order", `{"url":null,"id":5}`, Identity{BadMember: "url"}},
		{"first bad member in source order, reversed", `{"id":5,"url":null,"resourceType":[]}`, Identity{BadMember: "id"}},
		{"a string member before the bad one", `{"resourceType":"X","id":"a","url":false}`, Identity{ResourceType: "X", ID: "a", BadMember: "url"}},
		{"a bad member does not hide a later string one", `{"id":null,"resourceType":"X","url":"u"}`, Identity{ResourceType: "X", URL: "u", BadMember: "id"}},
	} {
		t.Run(tt.name, func(t *testing.T) { checkIdentity(t, tt.src, tt.want) })
	}
}

// Cada miembro de identidad con un valor que no es string: booleano, número, null («properties never have null
// values»), arreglo, objeto vacío y objeto con un id string adentro (que no cuenta ni rescata al miembro).
func TestIdentifyNonStringIdentityMembers(t *testing.T) {
	values := []string{
		`true`, `false`, `0`, `5`, `-1.5e3`, `1e1000`, `null`, `[]`, `["a"]`, `[{"id":"a"}]`, `{}`, `{"id":"a"}`,
		`{"id":"a","url":"u","resourceType":"X"}`,
	}
	for _, member := range []string{"resourceType", "id", "url"} {
		for _, v := range values {
			t.Run(member+"="+v, func(t *testing.T) {
				// miembro solo, antes de los otros dos y después de ellos
				srcs := map[string]string{
					"alone": `{"` + member + `":` + v + `}`,
					"first": `{"` + member + `":` + v + `,"x":1}`,
					"last":  `{"x":[{"id":"n"}],"` + member + `":` + v + `}`,
				}
				for where, src := range srcs {
					want := Identity{BadMember: member}
					checkIdentity(t, src, want)
					_ = where
				}
				// con los otros dos miembros bien escritos: siguen leyéndose
				strs := map[string]string{"resourceType": `"X"`, "id": `"a"`, "url": `"u"`}
				var parts []string
				want := Identity{BadMember: member}
				for _, other := range []string{"resourceType", "id", "url"} {
					if other == member {
						parts = append(parts, `"`+member+`":`+v)
						continue
					}
					parts = append(parts, `"`+other+`":`+strs[other])
					switch other {
					case "resourceType":
						want.ResourceType = "X"
					case "id":
						want.ID = "a"
					case "url":
						want.URL = "u"
					}
				}
				checkIdentity(t, "{"+strings.Join(parts, ",")+"}", want)
			})
		}
	}
}

// Dos llamadas seguidas (el escáner viene de un pool): la segunda no hereda nada de la primera.
func TestIdentifyDoesNotInheritFromThePreviousCall(t *testing.T) {
	rich := `{"resourceType":"StructureDefinition","id":"a","url":"u","n":{"x":1,"x":2},"":1,"":2}`
	bad := `{"id":5,"url":null,"resourceType":[]}`
	for _, second := range []struct {
		src  string
		want Identity
	}{
		{`{"foo":1}`, Identity{}},
		{`{}`, Identity{}},
		{`{"resourceType":"B"}`, Identity{ResourceType: "B"}},
		{`{"x":1,"y":1}`, Identity{}},
		{`{"":1}`, Identity{}},
		{`{"id":"z"}`, Identity{ID: "z"}},
	} {
		for _, first := range []string{rich, bad} {
			for i := 0; i < 20; i++ {
				Identify([]byte(first))
				if got := Identify([]byte(second.src)); !sameIdentity(got, second.want) || got.HasDuplicate || got.BadMember != second.want.BadMember {
					t.Fatalf("Identify(%q) after %q = %+v, want %+v", second.src, first, got, second.want)
				}
			}
		}
	}
	// y al revés: la primera tiene fallas que la segunda también debe ver, solos
	for i := 0; i < 20; i++ {
		Identify([]byte(`{"resourceType":"A","id":"a","url":"u"}`))
		got := Identify([]byte(bad))
		if got.BadMember != "id" || got.ResourceType != "" || got.ID != "" || got.URL != "" || got.HasDuplicate {
			t.Fatalf("Identify(bad) after a clean call = %+v", got)
		}
	}
}

// Una entrada con muchos miembros y mucha hondura: lo que el oráculo y Identify dicen es igual.
func TestIdentifyWideAndDeep(t *testing.T) {
	var wide strings.Builder
	wide.WriteString(`{"resourceType":"X"`)
	for i := 0; i < 500; i++ {
		fmt.Fprintf(&wide, `,"k%d":%d`, i, i)
	}
	wide.WriteString(`,"id":"a"}`)
	checkIdentity(t, wide.String(), Identity{ResourceType: "X", ID: "a"})

	wide.Reset()
	wide.WriteString(`{"resourceType":"X"`)
	for i := 0; i < 500; i++ {
		fmt.Fprintf(&wide, `,"k%d":%d`, i, i)
	}
	wide.WriteString(`,"k499":1}`)
	checkIdentity(t, wide.String(), Identity{HasDuplicate: true, Duplicate: "k499"})

	deep := strings.Repeat(`{"a":`, 200) + `{"id":5,"x":1,"x":2}` + strings.Repeat(`}`, 200)
	checkIdentity(t, deep, Identity{HasDuplicate: true, Duplicate: "x"})
}

func FuzzIdentify(f *testing.F) {
	seeds := []string{
		`{}`, `{"":1,"":2}`, `{"resourceType":"X","id":"a","url":"u"}`, `{"id":null}`, `{"id":5,"id":"a"}`,
		`{"id":"a","id":"b"}`, `{"a":{"b":[{"c":1,"c":2}]}}`, `{"resourceType":"X","n":1e1000,"id":1e1000}`,
		`{"ID":"a","URL":"u","ResourceType":"X"}`, `{"a":[{"id":"n"}],"id":"a"}`, `{"id":{"id":"a"},"url":[]}`,
		`{"resourceType":"X","id":"😀","url":"a\/b"}`, ` {"a":1} `, `{"x":{"x":{"x":1}},"y":[[],{}]}`,
	}
	for _, s := range seeds {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, src []byte) {
		// El contrato: JSON válido cuyo primer valor es un objeto. Con UTF-8 inválido en un string el
		// decodificador lo reemplaza por U+FFFD y dos nombres distintos se igualan: eso no se compara aquí.
		if !json.Valid(src) || !utf8.Valid(src) || !bytes.HasPrefix(bytes.TrimLeft(src, " \t\r\n"), []byte("{")) {
			t.Skip()
		}
		got, want := Identify(src), identityOracle(src)
		if !sameIdentity(got, want) {
			t.Fatalf("Identify(%q) = %+v, oracle %+v", src, got, want)
		}
	})
}

// Con un miembro de identidad repetido el recurso es ilegible, pero Identify conserva el primer valor string de
// cada uno, como documenta (code review de v6, ronda 1, hallazgo 2).
func TestIdentifyKeepsTheFirstValueOfARepeatedMember(t *testing.T) {
	got := Identify([]byte(`{"resourceType":"Patient","id":"first","id":"second","url":"u1","url":"u2"}`))
	want := Identity{ResourceType: "Patient", ID: "first", URL: "u1", HasDuplicate: true, Duplicate: "id"}
	if got != want {
		t.Errorf("Identify = %+v, want %+v", got, want)
	}
}
