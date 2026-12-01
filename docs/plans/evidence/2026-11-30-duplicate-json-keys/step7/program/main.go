// Programa de paso 7 (#221): vuelca issues por archivo y genera variantes metamórficas.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gofhir/validator/v2/pkg/validator"
)

// nodo JSON ordenado.
type node struct {
	kind string // obj, arr, lit
	keys []string
	vals []*node
	lit  string
}

func parse(dec *json.Decoder) (*node, error) {
	t, err := dec.Token()
	if err != nil {
		return nil, err
	}
	return parseTok(dec, t)
}

func parseTok(dec *json.Decoder, t json.Token) (*node, error) {
	switch x := t.(type) {
	case json.Delim:
		if x == '{' {
			n := &node{kind: "obj"}
			for dec.More() {
				kt, _ := dec.Token()
				v, err := parse(dec)
				if err != nil {
					return nil, err
				}
				n.keys = append(n.keys, kt.(string))
				n.vals = append(n.vals, v)
			}
			dec.Token()
			return n, nil
		}
		n := &node{kind: "arr"}
		for dec.More() {
			v, err := parse(dec)
			if err != nil {
				return nil, err
			}
			n.vals = append(n.vals, v)
		}
		dec.Token()
		return n, nil
	case string:
		b, _ := json.Marshal(x)
		return &node{kind: "lit", lit: string(b)}, nil
	case json.Number:
		return &node{kind: "lit", lit: string(x)}, nil
	case bool:
		return &node{kind: "lit", lit: fmt.Sprint(x)}, nil
	case nil:
		return &node{kind: "lit", lit: "null"}, nil
	}
	return nil, fmt.Errorf("token %v", t)
}

type dupSpec struct {
	obj    *node
	member int
	value  *node // nil: mismo valor
}

// write serializa con indent ("" = compacto); eol "\n" o "\r\n".
func write(b *bytes.Buffer, n *node, indent, eol string, depth int, dup *dupSpec) {
	nl := func(d int) {
		if indent != "" {
			b.WriteString(eol)
			b.WriteString(strings.Repeat(indent, d))
		}
	}
	switch n.kind {
	case "lit":
		b.WriteString(n.lit)
	case "arr":
		if len(n.vals) == 0 {
			b.WriteString("[]")
			return
		}
		b.WriteByte('[')
		for i, v := range n.vals {
			if i > 0 {
				b.WriteByte(',')
			}
			nl(depth + 1)
			write(b, v, indent, eol, depth+1, dup)
		}
		nl(depth)
		b.WriteByte(']')
	case "obj":
		extra := dup != nil && dup.obj == n
		if len(n.vals) == 0 {
			b.WriteString("{}")
			return
		}
		b.WriteByte('{')
		for i, v := range n.vals {
			if i > 0 {
				b.WriteByte(',')
			}
			nl(depth + 1)
			k, _ := json.Marshal(n.keys[i])
			b.Write(k)
			b.WriteByte(':')
			if indent != "" {
				b.WriteByte(' ')
			}
			write(b, v, indent, eol, depth+1, dup)
		}
		if extra {
			k, _ := json.Marshal(n.keys[dup.member])
			b.WriteByte(',')
			b.Write(k)
			b.WriteByte(':')
			if dup.value != nil {
				write(b, dup.value, "", eol, 0, nil)
			} else {
				write(b, n.vals[dup.member], "", eol, 0, nil)
			}
		}
		nl(depth)
		b.WriteByte('}')
	}
}

// objetos con su ruta esperada (como la escribe la fuente).
type objRef struct {
	n    *node
	path string
}

func collect(n *node, path string, out *[]objRef) {
	switch n.kind {
	case "obj":
		*out = append(*out, objRef{n, path})
		for i, v := range n.vals {
			k := strings.TrimPrefix(n.keys[i], "_")
			collect(v, path+"."+k, out)
		}
	case "arr":
		for i, v := range n.vals {
			collect(v, fmt.Sprintf("%s[%d]", path, i), out)
		}
	}
}

func issues(v *validator.Validator, data []byte, loc bool) []string {
	res, err := v.Validate(context.Background(), data)
	if err != nil {
		return []string{"ERR|" + err.Error()}
	}
	var out []string
	for _, i := range res.Issues {
		l, c := 0, 0
		if i.Location != nil && loc {
			l, c = i.Location.Line, i.Location.Column
		}
		out = append(out, fmt.Sprintf("%s|%s|%s|%d|%d", i.Severity, i.MessageID, strings.Join(i.Expression, ","), l, c))
	}
	sort.Strings(out)
	return out
}

func seedOf(s string) int64 { h := fnv.New64a(); io.WriteString(h, s); return int64(h.Sum64() >> 1) }

func diffSets(a, b []string) (onlyA, onlyB []string) {
	m := map[string]int{}
	for _, x := range a {
		m[x]++
	}
	for _, x := range b {
		m[x]--
	}
	for k, c := range m {
		for ; c > 0; c-- {
			onlyA = append(onlyA, k)
		}
		for ; c < 0; c++ {
			onlyB = append(onlyB, k)
		}
	}
	sort.Strings(onlyA)
	sort.Strings(onlyB)
	return
}

func main() {
	mode, version, list := os.Args[1], os.Args[2], os.Args[3]
	v, err := validator.New(validator.WithVersion(version))
	if err != nil {
		panic(err)
	}
	raw, _ := os.ReadFile(list)
	files := strings.Fields(string(raw))
	switch mode {
	case "dump":
		w := bufio(os.Stdout)
		defer w.Flush()
		for _, f := range files {
			data, _ := os.ReadFile(f)
			fmt.Fprintf(w, "## %s\n", filepath.Base(f))
			for _, l := range issues(v, data, true) {
				fmt.Fprintln(w, l)
			}
		}
	case "meta":
		var na, nb, nc, nbOK, ncOK, naOK, skipped int
		for _, f := range files {
			data, _ := os.ReadFile(f)
			name := filepath.Base(f)
			if len(data) > 3<<20 {
				skipped++
				continue
			}
			dec := json.NewDecoder(bytes.NewReader(data))
			dec.UseNumber()
			root, err := parse(dec)
			if err != nil || root.kind != "obj" {
				skipped++
				continue
			}
			var rt string
			for i, k := range root.keys {
				if k == "resourceType" {
					rt = strings.Trim(root.vals[i].lit, `"`)
				}
			}
			var objs []objRef
			collect(root, rt, &objs)
			// (a) espacios
			var base bytes.Buffer
			write(&base, root, "  ", "\n", 0, nil)
			baseNoLoc := issues(v, base.Bytes(), false)
			ref := issues(v, data, false)
			for _, v2 := range [][2]string{{"", "\n"}, {"\t", "\n"}, {"    ", "\r\n"}} {
				var b bytes.Buffer
				write(&b, root, v2[0], v2[1], 0, nil)
				got := issues(v, b.Bytes(), false)
				na++
				if x, y := diffSets(ref, got); len(x)+len(y) > 0 {
					fmt.Printf("VIOL a %s indent=%q: onlyOrig=%v onlyReser=%v\n", name, v2[0], x, y)
				} else {
					naOK++
				}
			}
			// (b)/(c)
			rng := rand.New(rand.NewSource(seedOf(name)))
			baseLoc := issues(v, base.Bytes(), true)
			for pass := 0; pass < 2; pass++ {
				var cands []objRef
				for _, o := range objs {
					if len(o.n.keys) > 0 {
						cands = append(cands, o)
					}
				}
				o := cands[rng.Intn(len(cands))]
				m := rng.Intn(len(o.n.keys))
				var alt *node
				tag := "b"
				if pass == 1 {
					tag = "c"
					alt = &node{kind: "lit", lit: `{"zz":[null]}`}
					if o.n.vals[m].kind == "obj" || o.n.vals[m].kind == "arr" {
						alt = &node{kind: "lit", lit: `"zz"`}
					}
				}
				var b bytes.Buffer
				write(&b, root, "  ", "\n", 0, &dupSpec{o.n, m, alt})
				got := issues(v, b.Bytes(), true)
				var dups, rest []string
				for _, g := range got {
					if strings.Contains(g, "|STRUCTURE_DUPLICATE_PROPERTY|") {
						dups = append(dups, g)
					} else {
						rest = append(rest, g)
					}
				}
				if tag == "b" {
					nb++
				} else {
					nc++
				}
				x, y := diffSets(baseLoc, rest)
				ok := len(x)+len(y) == 0 && len(dups) == 1 && strings.Contains(dups[0], "|"+o.path+"|")
				// objeto dentro de un valor que se quita: sin issue de duplicado es lo esperado por diseño
				if ok {
					if tag == "b" {
						nbOK++
					} else {
						ncOK++
					}
				} else {
					fmt.Printf("VIOL %s %s obj=%s key=%s dups=%v lost=%v extra=%v\n", tag, name, o.path, o.n.keys[m], dups, x, y)
				}
			}
			_ = baseNoLoc
		}
		fmt.Printf("SUMMARY a=%d ok=%d | b=%d ok=%d | c=%d ok=%d | skipped=%d\n", na, naOK, nb, nbOK, nc, ncOK, skipped)
	}
}

type bw struct {
	*os.File
	buf bytes.Buffer
}

func bufio(f *os.File) *bw                { return &bw{File: f} }
func (b *bw) Write(p []byte) (int, error) { return b.buf.Write(p) }
func (b *bw) Flush()                      { b.File.Write(b.buf.Bytes()) }
