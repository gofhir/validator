package jsonsource

import (
	"bytes"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math/rand"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Plan: docs/plans/2026-11-30-duplicate-json-keys.md (v3), §2.1, §2.2 y §4.

// Los rangos que se borran se marcan en la fuente con ⟦ y ⟧: la entrada es la fuente sin las marcas, y el
// resultado esperado de Blank es la entrada con esos rangos en blanco, salvo los saltos de línea.
const (
	lb = "⟦"
	rb = "⟧"
)

func unmark(marked string) (src string, ranges [][2]int, want string) {
	var in, out strings.Builder
	start := -1
	for _, r := range marked {
		switch string(r) {
		case lb:
			start = in.Len()
		case rb:
			ranges = append(ranges, [2]int{start, in.Len()})
			start = -1
		default:
			in.WriteRune(r)
		}
	}
	src = in.String()
	b := []byte(src)
	for _, rg := range ranges {
		for i := rg[0]; i < rg[1]; i++ {
			if b[i] != '\n' {
				b[i] = ' '
			}
		}
	}
	out.Write(b)
	return src, ranges, out.String()
}

type wantDup struct{ name, expr string }

var findCases = []struct {
	name   string
	marked string
	want   []wantDup
}{
	{"second occurrence", `{"resourceType":"Patient","gender":"a"⟦,"gender":"b"⟧}`, []wantDup{{"gender", "Patient"}}},
	{"three occurrences are one duplicate", `{"resourceType":"Patient","gender":"a"⟦,"gender":"b"⟧⟦,"gender":"c"⟧}`, []wantDup{{"gender", "Patient"}}},
	{"repeated right after the first", `{"resourceType":"Patient","a":1⟦,"a":2⟧,"b":3}`, []wantDup{{"a", "Patient"}}},
	{"repeated in the middle", `{"resourceType":"Patient","a":1,"b":2⟦,"a":3⟧,"c":4}`, []wantDup{{"a", "Patient"}}},
	{"repeated last", `{"resourceType":"Patient","a":1,"b":2⟦,"b":3⟧}`, []wantDup{{"b", "Patient"}}},
	{"resourceType repeated", `{"resourceType":"Patient"⟦,"resourceType":"Observation"⟧,"id":"x"}`, []wantDup{{"resourceType", "Patient"}}},
	{"consecutive removals", `{"resourceType":"Patient","a":1⟦,"a":2⟧⟦,"a":3⟧,"b":4⟦,"b":5⟧}`, []wantDup{{"a", "Patient"}, {"b", "Patient"}}},
	{"interleaved names, in the order of the repeat", `{"resourceType":"Patient","a":1,"b":2⟦,"b":3⟧⟦,"a":4⟧}`, []wantDup{{"b", "Patient"}, {"a", "Patient"}}},
	{"escaped letter in the repeat", `{"resourceType":"Patient","gender":"a"⟦,"gender":"b"⟧}`, []wantDup{{"gender", "Patient"}}},
	{"escaped letter in the first", `{"resourceType":"Patient","gender":"a"⟦,"gender":"b"⟧}`, []wantDup{{"gender", "Patient"}}},
	{"escaped d", `{"resourceType":"Patient","d":1⟦,"d":2⟧}`, []wantDup{{"d", "Patient"}}},
	{"surrogate pair against the raw character", "{\"resourceType\":\"Patient\",\"\\ud83d\\ude00\":1⟦,\"😀\":2⟧}", []wantDup{{"😀", "Patient"}}},
	{"surrogate pair in upper and lower case", `{"resourceType":"Patient","\ud83d\ude00":1⟦,"\uD83D\uDE00":2⟧}`, []wantDup{{"😀", "Patient"}}},
	{"escaped quote in the name", `{"resourceType":"Patient","a\"b":1⟦,"a\"b":2⟧}`, []wantDup{{`a"b`, "Patient"}}},
	{"quote as \\u0022", `{"resourceType":"Patient","a\"b":1⟦,"a\u0022b":2⟧}`, []wantDup{{`a"b`, "Patient"}}},
	{"backslash as \\u005c", `{"resourceType":"Patient","a\\b":1⟦,"a\u005cb":2⟧}`, []wantDup{{`a\b`, "Patient"}}},
	{"solidus escaped and raw", `{"resourceType":"Patient","a\/b":1⟦,"a/b":2⟧}`, []wantDup{{"a/b", "Patient"}}},
	{"names that differ are not duplicates", `{"resourceType":"Patient","a":1,"A":2,"a ":3,"a\\u0062":4,"ab":5}`, nil},
	{"a string that looks like members", `{"resourceType":"Patient","a":"\"b\":1,\"b\":2","c":1}`, nil},
	{"braces, quotes and commas inside strings", `{"resourceType":"Patient","t":"x{}\",[]:","u":"}"⟦,"u":"{,\"}"⟧}`, []wantDup{{"u", "Patient"}}},
	{"values of every kind", `{"resourceType":"Patient","a":1.50⟦,"a":1e999⟧,"b":true⟦,"b":null⟧,"c":[1,[2]]⟦,"c":{}⟧,"d":{}⟦,"d":[]⟧}`,
		[]wantDup{{"a", "Patient"}, {"b", "Patient"}, {"c", "Patient"}, {"d", "Patient"}}},
	{"whitespace and newlines around the member", "{\"resourceType\":\"Patient\"\n ,\"a\":1\n ⟦,\n  \"a\"\n  :\n  2⟧ \n}", []wantDup{{"a", "Patient"}}},
	{"carriage returns and tabs", "{\"resourceType\":\"Patient\",\r\n\t\"a\":1⟦,\r\n\t\"a\":2⟧\r\n}", []wantDup{{"a", "Patient"}}},
	{"array item", `{"resourceType":"Patient","name":[{"family":"A"},{"family":"B"⟦,"family":"C"⟧}]}`, []wantDup{{"family", "Patient.name[1]"}}},
	{"nested deeply", `{"resourceType":"Patient","a":{"b":{"c":[{"d":[{"e":1⟦,"e":2⟧}]}]}}}`, []wantDup{{"e", "Patient.a.b.c[0].d[0]"}}},
	// Rutas compartidas (code review, ronda 3): el nodo de un ancestro vale para su miembro actual, no para el siguiente.
	{"duplicates under sibling members", `{"resourceType":"Patient","a":{"b":{"x":1⟦,"x":2⟧},"c":{"y":1⟦,"y":2⟧}},"d":[{"z":1⟦,"z":2⟧},{"w":1⟦,"w":2⟧}]}`,
		[]wantDup{{"x", "Patient.a.b"}, {"y", "Patient.a.c"}, {"z", "Patient.d[0]"}, {"w", "Patient.d[1]"}}},
	{"same name at other levels is not a duplicate", `{"resourceType":"Patient","a":{"a":{"a":1}},"b":[{"a":1},{"a":2}]}`, nil},
	{"no duplicates", `{"resourceType":"Patient","id":"p1","name":[{"family":"A","given":["B"]}],"gender":"male"}`, nil},
	{"duplicate inside a removed value is not reported", `{"resourceType":"Patient","name":[{"family":"A"}]⟦,"name":[{"family":"x","family":"y"}]⟧}`, []wantDup{{"name", "Patient"}}},
	{"duplicate inside the third occurrence is not reported", `{"resourceType":"Patient","a":1⟦,"a":2⟧⟦,"a":{"x":1,"x":2}⟧}`, []wantDup{{"a", "Patient"}}},
	{"duplicate inside the kept value and the outer one", `{"resourceType":"Patient","name":[{"family":"A"⟦,"family":"B"⟧}]⟦,"name":[{"family":"C"}]⟧}`, []wantDup{{"family", "Patient.name[0]"}, {"name", "Patient"}}},
	{"companion _x is written x", `{"resourceType":"Patient","gender":"male","_gender":{"id":"a"⟦,"id":"b"⟧}}`, []wantDup{{"id", "Patient.gender"}}},
	{"companion _given[1] is given[1]", `{"resourceType":"Patient","name":[{"given":["A","B"],"_given":[null,{"id":"a"⟦,"id":"b"⟧}]}]}`, []wantDup{{"id", "Patient.name[0].given[1]"}}},
	{"companion inside a contained resource", `{"resourceType":"Patient","contained":[{"resourceType":"Organization","id":"o","name":"A","_name":{"id":"x"⟦,"id":"y"⟧}}]}`, []wantDup{{"id", "Patient.contained[0].name"}}},
	{"the name _x itself keeps its underscore", `{"resourceType":"Patient","_birthDate":{"id":"a"}⟦,"_birthDate":{"id":"b"}⟧}`, []wantDup{{"_birthDate", "Patient"}}},
	{"contained resource", `{"resourceType":"Patient","contained":[{"resourceType":"Organization","id":"o"⟦,"id":"p"⟧}]}`, []wantDup{{"id", "Patient.contained[0]"}}},
	{"Bundle entry resource", `{"resourceType":"Bundle","type":"collection","entry":[{"resource":{"resourceType":"Patient","gender":"male"⟦,"gender":"female"⟧}}]}`, []wantDup{{"gender", "Bundle.entry[0].resource"}}},
	{"Parameters resource", `{"resourceType":"Parameters","parameter":[{"name":"p","resource":{"resourceType":"Patient","gender":"male"⟦,"gender":"female"⟧}}]}`, []wantDup{{"gender", "Parameters.parameter[0].resource"}}},
	{"root name is the first resourceType, wherever it is", `{"id":"x","resourceType":"Observation"⟦,"id":"y"⟧}`, []wantDup{{"id", "Observation"}}},
	{"root name is the first of two resourceType", `{"resourceType":"Patient"⟦,"resourceType":"Observation"⟧,"id":"a"⟦,"id":"b"⟧}`, []wantDup{{"resourceType", "Patient"}, {"id", "Patient"}}},
	{"two objects, source order", `{"resourceType":"Patient","name":[{"a":1⟦,"a":2⟧},{"b":1⟦,"b":2⟧}],"c":1⟦,"c":2⟧}`, []wantDup{{"a", "Patient.name[0]"}, {"b", "Patient.name[1]"}, {"c", "Patient"}}},
	{"empty containers", `{"resourceType":"Patient","a":{}⟦,"a":[]⟧,"b":[[]]}`, []wantDup{{"a", "Patient"}}},
	// Identificador delimitado de FHIRPath (plan §2.1, ronda 2 hallazgo 1).
	{"dotted name in the path", `{"resourceType":"Patient","a.b":{"x":1⟦,"x":2⟧}}`, []wantDup{{"x", "Patient.`a.b`"}}},
	{"backtick in the path", `{"resourceType":"Patient","a` + "`" + `b":{"x":1⟦,"x":2⟧}}`, []wantDup{{"x", "Patient.`a\\`b`"}}},
	{"backslash in the path", `{"resourceType":"Patient","a\\b":{"x":1⟦,"x":2⟧}}`, []wantDup{{"x", "Patient.`a\\\\b`"}}},
	{"space in the path", `{"resourceType":"Patient","a b":{"x":1⟦,"x":2⟧}}`, []wantDup{{"x", "Patient.`a b`"}}},
	{"leading digit in the path", `{"resourceType":"Patient","1a":{"x":1⟦,"x":2⟧}}`, []wantDup{{"x", "Patient.`1a`"}}},
	{"hyphen in the path, in an array item", `{"resourceType":"Patient","a-b":[{"x":1⟦,"x":2⟧}]}`, []wantDup{{"x", "Patient.`a-b`[0]"}}},
	{"control character in the path", `{"resourceType":"Patient","a\u0001b":{"x":1⟦,"x":2⟧}}`, []wantDup{{"x", "Patient.`a\\u0001b`"}}},
	{"non-ASCII letter in the path", `{"resourceType":"Patient","é":{"x":1⟦,"x":2⟧}}`, []wantDup{{"x", "Patient.`é`"}}},
	{"empty name in the path", `{"resourceType":"Patient","":{"x":1⟦,"x":2⟧}}`, []wantDup{{"x", "Patient.``"}}},
	{"simple name with underscore and digits is not quoted", `{"resourceType":"Patient","a_1":{"x":1⟦,"x":2⟧}}`, []wantDup{{"x", "Patient.a_1"}}},
	// La raíz también va delimitada si no es un identificador simple (plan 2026-12-01-invalid-utf8 §2.3, ronda 1, hallazgo 9).
	{"root name that is not a simple identifier", `{"resourceType":"Pat.ient","a":1⟦,"a":2⟧}`, []wantDup{{"a", "`Pat.ient`"}}},
	{"root name that is not a simple identifier, in a nested object", `{"resourceType":"Pat.ient","b":[{"x":1⟦,"x":2⟧}]}`, []wantDup{{"x", "`Pat.ient`.b[0]"}}},
	{"root name with a hyphen", `{"resourceType":"Pat-ient","a":1⟦,"a":2⟧}`, []wantDup{{"a", "`Pat-ient`"}}},
	{"a dotted name that repeats", `{"resourceType":"Patient","a.b":1⟦,"a.b":2⟧}`, []wantDup{{"a.b", "Patient"}}},
}

func flatten(dups []Duplicate) [][2]int {
	var out [][2]int
	for _, d := range dups {
		out = append(out, d.Members...)
	}
	sort.Slice(out, func(i, j int) bool { return out[i][0] < out[j][0] })
	return out
}

func TestFind(t *testing.T) {
	for _, tt := range findCases {
		t.Run(tt.name, func(t *testing.T) {
			src, ranges, _ := unmark(tt.marked)
			if !json.Valid([]byte(src)) {
				t.Fatalf("the case is not valid JSON: %s", src)
			}
			dups := Duplicates([]byte(src))
			got := make([]wantDup, 0, len(dups))
			for _, d := range dups {
				got = append(got, wantDup{d.Name, d.Expression})
				if d.Object < 0 || d.Object >= len(src) || src[d.Object] != '{' {
					t.Errorf("%s: Object = %d does not point to a '{'", d.Name, d.Object)
				}
				for _, m := range d.Members {
					if m[0] <= d.Object || m[1] <= m[0] || m[1] > len(src) || src[m[0]] != ',' {
						t.Errorf("%s: member %v is not a range from a comma inside the object", d.Name, m)
					}
				}
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("duplicates\n got: %q\nwant: %q", got, tt.want)
			}
			if g := flatten(dups); !reflect.DeepEqual(g, ranges) && (len(g) != 0 || len(ranges) != 0) {
				t.Errorf("ranges\n got: %v\nwant: %v", g, ranges)
			}
		})
	}
}

func TestBlank(t *testing.T) {
	for _, tt := range findCases {
		t.Run(tt.name, func(t *testing.T) {
			src, _, want := unmark(tt.marked)
			in := []byte(src)
			got := Blank(in, Duplicates(in))
			if string(got) != want {
				t.Errorf("Blank\n got: %q\nwant: %q", got, want)
			}
			if string(in) != src {
				t.Error("Blank changed its input")
			}
		})
	}
}

// Propiedades de Blank sobre todos los casos de la tabla (plan §2.2).
func TestBlankProperties(t *testing.T) {
	for _, tt := range findCases {
		t.Run(tt.name, func(t *testing.T) {
			src, _, _ := unmark(tt.marked)
			checkBlankProperties(t, []byte(src))
		})
	}
}

func checkBlankProperties(t *testing.T, src []byte) {
	t.Helper()
	dups := Duplicates(src)
	out := Blank(src, dups)
	if len(out) != len(src) {
		t.Fatalf("length %d, want %d", len(out), len(src))
	}
	inRange := make([]bool, len(src))
	for _, d := range dups {
		for _, m := range d.Members {
			for i := m[0]; i < m[1]; i++ {
				inRange[i] = true
			}
		}
	}
	for i := range src {
		switch {
		case src[i] == '\n' && out[i] != '\n', src[i] != '\n' && out[i] == '\n':
			t.Fatalf("newline at %d not kept", i)
		case !inRange[i] && out[i] != src[i]:
			t.Fatalf("byte %d outside the ranges changed: %q -> %q", i, src[i], out[i])
		case inRange[i] && src[i] != '\n' && out[i] != ' ':
			t.Fatalf("byte %d inside the ranges is %q, want a space", i, out[i])
		}
	}
	if !json.Valid(out) {
		t.Fatalf("the result is not valid JSON: %q", out)
	}
	if again := Duplicates(out); len(again) != 0 {
		t.Fatalf("the result still has duplicates: %v", again)
	}
	if twice := Blank(out, Duplicates(out)); !bytes.Equal(twice, out) {
		t.Fatalf("Blank is not idempotent: %q -> %q", out, twice)
	}
	if len(dups) == 0 && !bytes.Equal(out, src) {
		t.Fatalf("without duplicates the input changes: %q", out)
	}
	var kept any
	if err := decodeNumbers(out, &kept); err != nil {
		t.Fatal(err)
	}
	if want, err := firstWins(src); err != nil || !reflect.DeepEqual(kept, want) {
		t.Fatalf("the decoded result is not the first-wins reading (err %v)\n got: %v\nwant: %v", err, kept, want)
	}
}

func decodeNumbers(b []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	return d.Decode(v)
}

// firstWins es la referencia: lee con json.Decoder y, de un nombre repetido, se queda con el primer valor.
func firstWins(src []byte) (any, error) {
	d := json.NewDecoder(bytes.NewReader(src))
	d.UseNumber()
	return firstWinsValue(d)
}

func firstWinsValue(d *json.Decoder) (any, error) {
	tok, err := d.Token()
	if err != nil {
		return nil, err
	}
	delim, ok := tok.(json.Delim)
	if !ok {
		return tok, nil
	}
	switch delim {
	case '{':
		m := map[string]any{}
		for d.More() {
			k, err := d.Token()
			if err != nil {
				return nil, err
			}
			v, err := firstWinsValue(d)
			if err != nil {
				return nil, err
			}
			if _, seen := m[k.(string)]; !seen {
				m[k.(string)] = v
			}
		}
		_, err := d.Token()
		return m, err
	default:
		a := []any{}
		for d.More() {
			v, err := firstWinsValue(d)
			if err != nil {
				return nil, err
			}
			a = append(a, v)
		}
		_, err := d.Token()
		return a, err
	}
}

var fuzzSeeds = []string{
	`{"a":1,"a":2}`,
	`{"a":1,"b":2,"a":3,"b":4,"a":5}`,
	`{"a":{"x":1,"x":2},"a":{"y":1,"y":2}}`,
	`{"a":[{"x":1,"x":2}],"b":[{"x":1}],"a":[]}`,
	`{"😀":1,"😀":2}`,
	`{"a\"b":1,"a"b":2,"a\\b":3,"a\b":4}`,
	`{"a":1,"a":2,"a":3}`,
	`{ "a" : 1 ,` + "\n" + ` "a" : { "b" : [ 1 , 2 ] } , "a" : null }`,
	`{"a":"{,\"}","a":"}"}`,
	`[{"a":1,"a":2},{"a":1}]`,
	`{"":1,"":2}`,
	`{"a":1e999,"a":true}`,
	`{"a":true,"a":1e999}`,
	// Lo que json.Decoder lee igual (U+FFFD) se compara igual.
	`{"\ud800":1,"\udc00":2}`,
	`{"a":1}`,
	`7`,
	`"x"`,
	`{"resourceType":"Patient","resourceType":"Observation","id":"x","id":"y"}`,
}

func FuzzBlank(f *testing.F) {
	for _, s := range fuzzSeeds {
		f.Add([]byte(s))
	}
	for _, tt := range findCases {
		src, _, _ := unmark(tt.marked)
		f.Add([]byte(src))
	}
	f.Fuzz(func(t *testing.T, src []byte) {
		if !json.Valid(src) {
			t.Skip()
		}
		checkBlankProperties(t, src)
		// Los rangos están ordenados, no se cruzan y caen dentro de la entrada.
		prev := 0
		for _, m := range flatten(Duplicates(src)) {
			if m[0] < prev || m[1] > len(src) || m[1] <= m[0] {
				t.Fatalf("ranges overlap or fall outside: %v", m)
			}
			prev = m[1]
		}
	})
}

// El mismo oráculo, sobre documentos generados con un alfabeto de nombres pequeño, para que se repitan.
func TestBlankRandomDocuments(t *testing.T) {
	r := rand.New(rand.NewSource(221))
	names := []string{`"a"`, `"b"`, `"c"`, `"a"`, `"a\"b"`, `"_a"`, `"😀"`, `"😀"`}
	var gen func(depth int) string
	gen = func(depth int) string {
		switch k := r.Intn(8); {
		case depth > 3 || k < 3:
			return []string{`1`, `1.50`, `"s{,}"`, `true`, `null`, `1e999`}[r.Intn(6)]
		case k < 5:
			n := r.Intn(4)
			parts := make([]string, n)
			for i := range parts {
				parts[i] = gen(depth + 1)
			}
			return "[" + strings.Join(parts, ",\n") + "]"
		default:
			n := r.Intn(7)
			parts := make([]string, n)
			for i := range parts {
				parts[i] = names[r.Intn(len(names))] + " : " + gen(depth+1)
			}
			return "{" + strings.Join(parts, ", ") + "}"
		}
	}
	withDups := 0
	for i := 0; i < 1500; i++ {
		src := []byte(gen(0))
		if len(Duplicates(src)) > 0 {
			withDups++
		}
		checkBlankProperties(t, src)
	}
	if withDups < 100 {
		t.Errorf("only %d of 1500 generated documents have duplicates: the generator is too tame", withDups)
	}
}

// Metamórfico: los espacios entre los símbolos no cambian lo que se encuentra.
func TestFindIgnoresWhitespace(t *testing.T) {
	for _, tt := range findCases {
		t.Run(tt.name, func(t *testing.T) {
			src, _, _ := unmark(tt.marked)
			spaced := respace([]byte(src))
			if !json.Valid(spaced) {
				t.Fatalf("respace broke the JSON: %s", spaced)
			}
			var got []wantDup
			for _, d := range Duplicates(spaced) {
				got = append(got, wantDup{d.Name, d.Expression})
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("duplicates\n got: %q\nwant: %q", got, tt.want)
			}
			checkBlankProperties(t, spaced)
		})
	}
}

func respace(src []byte) []byte {
	var out []byte
	inStr, esc := false, false
	for _, c := range src {
		if inStr {
			out = append(out, c)
			switch {
			case esc:
				esc = false
			case c == '\\':
				esc = true
			case c == '"':
				inStr = false
			}
			continue
		}
		switch c {
		case '"':
			inStr = true
			out = append(out, c)
		case ',', ':', '{', '}', '[', ']':
			out = append(out, ' ', '\n', c, '\t', ' ')
		default:
			out = append(out, c)
		}
	}
	return out
}

// Objetos anchos: el índice por hash (desde 16 nombres, plan §2.1) encuentra lo mismo que la búsqueda lineal.
func TestFindWideObjects(t *testing.T) {
	for _, width := range []int{15, 16, 17, 18, 100, 1000} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			var b strings.Builder
			b.WriteString(`{"resourceType":"Patient"`)
			for i := 0; i < width; i++ {
				fmt.Fprintf(&b, `,"k%d":%d`, i, i)
			}
			// Se repiten el primero, uno del medio (con la k escapada) y el último.
			var want []wantDup
			for n, i := range []int{0, width / 2, width - 1} {
				if n == 1 {
					fmt.Fprintf(&b, `%s,"\u006b%d":0%s`, lb, i, rb)
				} else {
					fmt.Fprintf(&b, `%s,"k%d":0%s`, lb, i, rb)
				}
				want = append(want, wantDup{fmt.Sprintf("k%d", i), "Patient"})
			}
			b.WriteString("}")
			src, ranges, wantBlank := unmark(b.String())
			dups := Duplicates([]byte(src))
			got := make([]wantDup, 0, len(dups))
			for _, d := range dups {
				got = append(got, wantDup{d.Name, d.Expression})
			}
			if !slices.Equal(got, want) {
				t.Fatalf("duplicates\n got: %q\nwant: %q", got, want)
			}
			if g := flatten(dups); !reflect.DeepEqual(g, ranges) {
				t.Errorf("ranges\n got: %v\nwant: %v", g, ranges)
			}
			if string(Blank([]byte(src), dups)) != wantBlank {
				t.Error("Blank differs")
			}
		})
	}
}

// Escala (M14): con búsqueda lineal, 10 000 nombres tardan unas 100 veces lo que 1 000; con índice por hash,
// unas 10. Se pide a lo más 20 veces, con el mejor de varias corridas.
func TestFindScalesLinearly(t *testing.T) {
	build := func(n int, repeat bool) []byte {
		var b bytes.Buffer
		b.WriteString(`{"resourceType":"Patient"`)
		for i := 0; i < n; i++ {
			fmt.Fprintf(&b, `,"name%d":%d`, i, i)
		}
		if repeat {
			b.WriteString(`,"name0":0`)
		}
		b.WriteString("}")
		return b.Bytes()
	}
	// Con un duplicado al final, la salida es comprobable: un esqueleto que devuelve nil no pasa por rápido.
	for _, n := range []int{1000, 10000} {
		dups := Duplicates(build(n, true))
		if len(dups) != 1 || dups[0].Name != "name0" || dups[0].Expression != "Patient" {
			t.Fatalf("n=%d: Duplicates = %+v, want one duplicate of name0", n, dups)
		}
	}
	best := func(src []byte) time.Duration {
		fastest := time.Duration(1 << 62)
		for i := 0; i < 7; i++ {
			start := time.Now()
			for j := 0; j < 5; j++ {
				Duplicates(src)
			}
			if d := time.Since(start); d < fastest {
				fastest = d
			}
		}
		return fastest
	}
	small, large := best(build(1000, false)), best(build(10000, false))
	if small > 0 && large > 20*small {
		t.Errorf("10 000 names take %v and 1 000 take %v: %.0f times, want at most 20", large, small, float64(large)/float64(small))
	}
	// Y la entrada sin duplicados se lee entera: el costo no puede ser cero.
	if large == 0 {
		t.Error("Duplicates did not take any time on 10 000 names: it does not read its input")
	}
}

// Con un hash fijo, una entrada puede elegir nombres que caen todos en la misma posición de la tabla (code review,
// ronda 1, hallazgo 1). Estos chocan en FNV-1a, el hash que usaba la primera versión: con la semilla aleatoria, 8
// veces más nombres cuestan unas 8 veces más; con FNV, unas 64.
func TestFindCollidingNamesScaleLinearly(t *testing.T) {
	build := func(n int) []byte {
		var b bytes.Buffer
		b.WriteString(`{"resourceType":"Patient"`)
		for i, s := 0, 0; i < n; s++ {
			h := fnv.New32a()
			name := "k" + strconv.Itoa(s)
			h.Write([]byte(name))
			if h.Sum32()&0x1fff == 0 { // la tabla de 4 000 nombres tiene 8 192 posiciones
				fmt.Fprintf(&b, `,%q:0`, name)
				i++
			}
		}
		b.WriteString("}")
		return b.Bytes()
	}
	best := func(src []byte) time.Duration {
		fastest := time.Duration(1 << 62)
		for i := 0; i < 7; i++ {
			start := time.Now()
			Duplicates(src)
			if d := time.Since(start); d < fastest {
				fastest = d
			}
		}
		return fastest
	}
	small, large := best(build(500)), best(build(4000))
	if small > 0 && large > 24*small {
		t.Errorf("4 000 colliding names take %v and 500 take %v: %.0f times, want at most 24", large, small, float64(large)/float64(small))
	}
}

// Un nombre largo con escapes, seguido de muchas repeticiones de un nombre corto, en un objeto que no llega a
// usar el índice por hash: cada repetición se comparaba con el nombre largo desescapándolo de nuevo, y el costo era
// su largo por cada repetición (code review, ronda 2). Desescapado una sola vez, cuesta como el mismo nombre
// escrito sin escapes, salvo leer una entrada unas 6 veces más grande; antes, unas 1 000 veces más.
func TestFindRepeatedNameAfterLongEscapedName(t *testing.T) {
	build := func(long string, n int) []byte {
		var b bytes.Buffer
		b.WriteString(`{"resourceType":"Patient","` + long + `":0,"x":0`)
		for i := 0; i < n; i++ {
			b.WriteString(`,"x":1`)
		}
		b.WriteString("}")
		return b.Bytes()
	}
	escaped, raw := strings.Repeat(`\u0061`, 20000), strings.Repeat("a", 20000)
	for _, n := range []int{1, 50} {
		if d := Duplicates(build(escaped, n)); len(d) != 1 || d[0].Name != "x" || len(d[0].Members) != n {
			t.Fatalf("n=%d: Duplicates = %d duplicates, want x repeated %d times", n, len(d), n)
		}
	}
	best := func(src []byte) time.Duration {
		fastest := time.Duration(1 << 62)
		for i := 0; i < 7; i++ {
			start := time.Now()
			Duplicates(src)
			if d := time.Since(start); d < fastest {
				fastest = d
			}
		}
		return fastest
	}
	plain, withEscapes := best(build(raw, 4000)), best(build(escaped, 4000))
	if plain > 0 && withEscapes > 30*plain {
		t.Errorf("the escaped name takes %v and the plain one %v: %.0f times, want at most 30", withEscapes, plain, float64(withEscapes)/float64(plain))
	}
}
