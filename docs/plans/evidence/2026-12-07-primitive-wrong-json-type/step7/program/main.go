// Programa de paso 7 (#222): volcado de issues, metamorficos de codificacion y medicion de tiempo.
// Uso: prog dump|meta|perf <version> <lista>   (perf: prog perf <lista-r4> <lista-r4b> <lista-r5>)
package main

import (
	"context"
	"fmt"
	"hash/fnv"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gofhir/validator/v2/pkg/logger"
	"github.com/gofhir/validator/v2/pkg/validator"
)

var versions = map[string]string{"r4": "4.0.1", "r4b": "4.3.0", "r5": "5.0.0"}

func issues(v *validator.Validator, data []byte, mode int) []string {
	res, err := v.Validate(context.Background(), data)
	if err != nil {
		return []string{"ERR|" + err.Error()}
	}
	var out []string
	for _, i := range res.Issues {
		l, c := 0, 0
		if i.Location != nil {
			l, c = i.Location.Line, i.Location.Column
		}
		switch mode {
		case 0: // completo
			out = append(out, fmt.Sprintf("%s|%s|%s|%s|%d|%d|%s", i.Severity, i.Code, i.MessageID, strings.Join(i.Expression, ","), l, c, i.Diagnostics))
		case 1: // sin ubicacion, con mensaje
			out = append(out, fmt.Sprintf("%s|%s|%s|%s|%s", i.Severity, i.Code, i.MessageID, strings.Join(i.Expression, ","), i.Diagnostics))
		case 2: // clave: sin ubicacion ni mensaje
			out = append(out, fmt.Sprintf("%s|%s|%s", i.MessageID, strings.Join(i.Expression, ","), i.Severity))
		}
	}
	sort.Strings(out)
	return out
}

func issuesFull(v *validator.Validator, data []byte) []struct {
	Key       string
	Line, Col int
} {
	res, err := v.Validate(context.Background(), data)
	if err != nil {
		return nil
	}
	var out []struct {
		Key       string
		Line, Col int
	}
	for _, i := range res.Issues {
		l, c := 0, 0
		if i.Location != nil {
			l, c = i.Location.Line, i.Location.Column
		}
		out = append(out, struct {
			Key       string
			Line, Col int
		}{fmt.Sprintf("%s|%s|%s", i.MessageID, strings.Join(i.Expression, ","), i.Severity), l, c})
	}
	return out
}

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

func seedOf(s string) int64 { h := fnv.New64a(); io.WriteString(h, s); return int64(h.Sum64() >> 1) }

// ---- lexer de strings con ruta ----

type span struct {
	a, b int    // contenido crudo [a,b)
	path string // ruta del elemento; "" si no es usable
	name string // nombre de la propiedad (valor de objeto) o ""
}

type lex struct {
	d     []byte
	i     int
	spans []span
}

func (l *lex) ws() {
	for l.i < len(l.d) && (l.d[l.i] == ' ' || l.d[l.i] == '\n' || l.d[l.i] == '\r' || l.d[l.i] == '\t') {
		l.i++
	}
}

// str lee un string en l.i y devuelve (a, b) del contenido.
func (l *lex) str() (int, int) {
	l.i++ // comilla
	a := l.i
	for l.d[l.i] != '"' {
		if l.d[l.i] == '\\' {
			l.i++
		}
		l.i++
	}
	b := l.i
	l.i++
	return a, b
}

func simple(n string) bool {
	if n == "" {
		return false
	}
	for i := 0; i < len(n); i++ {
		c := n[i]
		if c != '_' && (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (i == 0 || c < '0' || c > '9') {
			return false
		}
	}
	return true
}

// value recorre un valor; path "" marca ruta inusable.
func (l *lex) value(path, name string) {
	l.ws()
	switch l.d[l.i] {
	case '{':
		l.i++
		l.ws()
		if l.d[l.i] == '}' {
			l.i++
			return
		}
		for {
			l.ws()
			a, b := l.str()
			k := string(l.d[a:b])
			l.ws()
			l.i++ // ':'
			cp := ""
			if path != "" && simple(k) {
				kk := k
				if len(kk) > 1 && kk[0] == '_' {
					kk = kk[1:]
				}
				cp = path + "." + kk
			}
			l.value(cp, k)
			l.ws()
			if l.d[l.i] == ',' {
				l.i++
				continue
			}
			l.i++ // '}'
			return
		}
	case '[':
		l.i++
		l.ws()
		if l.d[l.i] == ']' {
			l.i++
			return
		}
		for n := 0; ; n++ {
			cp := ""
			if path != "" {
				cp = fmt.Sprintf("%s[%d]", path, n)
			}
			l.value(cp, name)
			l.ws()
			if l.d[l.i] == ',' {
				l.i++
				continue
			}
			l.i++
			return
		}
	case '"':
		a, b := l.str()
		l.spans = append(l.spans, span{a, b, path, name})
	default:
		for l.i < len(l.d) && !strings.ContainsRune(",]} \n\r\t", rune(l.d[l.i])) {
			l.i++
		}
	}
}

func rootType(d []byte) string {
	// primer "resourceType": "X" de la raiz (los ejemplos oficiales no lo repiten)
	i := strings.Index(string(d), `"resourceType"`)
	if i < 0 {
		return ""
	}
	j := strings.IndexByte(string(d[i+14:]), '"')
	k := strings.IndexByte(string(d[i+14+j+1:]), '"')
	return string(d[i+14+j+1 : i+14+j+1+k])
}

// boundaries: posiciones de insercion (offset relativo al contenido) que no caen dentro de un escape ni de un rune.
func boundaries(raw []byte) []int {
	out := []int{0}
	for i := 0; i < len(raw); {
		if raw[i] == '\\' {
			if i+1 < len(raw) && raw[i+1] == 'u' {
				i += 6
			} else {
				i += 2
			}
		} else {
			_, n := utf8.DecodeRune(raw[i:])
			i += n
		}
		out = append(out, i)
	}
	return out
}

func splice(d []byte, at int, ins []byte, del int) []byte {
	out := make([]byte, 0, len(d)+len(ins))
	out = append(out, d[:at]...)
	out = append(out, ins...)
	out = append(out, d[at+del:]...)
	return out
}

func lineCol(d []byte, off int) (int, int) {
	line, ls := 1, 0
	for i := 0; i < off; i++ {
		if d[i] == '\n' {
			line, ls = line+1, i+1
		}
	}
	return line, off - ls + 1
}

// escapeNonASCII reescribe cada rune no ASCII como \uXXXX (par de surrogates si > U+FFFF).
func escapeNonASCII(d []byte) ([]byte, int) {
	var out []byte
	n := 0
	for i := 0; i < len(d); {
		if d[i] < 0x80 {
			out = append(out, d[i])
			i++
			continue
		}
		r, sz := utf8.DecodeRune(d[i:])
		i += sz
		n++
		if r > 0xFFFF {
			r -= 0x10000
			out = append(out, fmt.Sprintf(`\u%04x\u%04x`, 0xD800+(r>>10), 0xDC00+(r&0x3FF))...)
		} else {
			out = append(out, fmt.Sprintf(`\u%04x`, r)...)
		}
	}
	return out, n
}

func main() {
	logger.Disable()
	mode := os.Args[1]
	if mode == "perf" {
		perf(os.Args[2:])
		return
	}
	ver, list := os.Args[2], os.Args[3]
	v, err := validator.New(validator.WithVersion(versions[ver]))
	if err != nil {
		panic(err)
	}
	raw, _ := os.ReadFile(list)
	files := strings.Fields(string(raw))
	switch mode {
	case "dump":
		w := &strings.Builder{}
		for _, f := range files {
			data, _ := os.ReadFile(f)
			fmt.Fprintf(w, "## %s\n", filepath.Base(f))
			for _, l := range issues(v, data, 0) {
				fmt.Fprintln(w, l)
			}
			if w.Len() > 1<<20 {
				os.Stdout.WriteString(w.String())
				w.Reset()
			}
		}
		os.Stdout.WriteString(w.String())
	case "meta":
		meta(v, files, os.Args[4])
	case "metaa": // (a) sobre TODOS los archivos con caracteres no ASCII
		n, ok := 0, 0
		for _, f := range files {
			data, _ := os.ReadFile(f)
			if len(data) > 1<<20 {
				continue
			}
			esc, nn := escapeNonASCII(data)
			if nn == 0 {
				continue
			}
			n++
			if x, y := diffSets(issues(v, data, 1), issues(v, esc, 1)); len(x)+len(y) == 0 {
				ok++
			} else {
				fmt.Printf("VIOL a %s onlyOrig=%v onlyEsc=%v\n", filepath.Base(f), x, y)
			}
		}
		fmt.Printf("SUMMARY a-all-nonASCII files=%d ok=%d\n", n, ok)
	}
}

func meta(v *validator.Validator, files []string, prefix string) {
	rng := rand.New(rand.NewSource(222))
	rng.Shuffle(len(files), func(i, j int) { files[i], files[j] = files[j], files[i] })
	var aN, aOK, aNon, filesUsed, noCand, skipped int
	var bN, bOK, cN, cOK [2]int
	var vio []string
	const target = 400
	const maxScan = 2400
	for fi, f := range files {
		if filesUsed >= target || fi >= maxScan {
			break
		}
		data, _ := os.ReadFile(f)
		name := filepath.Base(f)
		if len(data) > 1<<20 {
			skipped++
			continue
		}
		filesUsed++
		base2 := issues(v, data, 2)
		// (a)
		esc, nn := escapeNonASCII(data)
		aN++
		if nn > 0 {
			aNon++
		}
		if x, y := diffSets(issues(v, data, 1), issues(v, esc, 1)); len(x)+len(y) == 0 {
			aOK++
		} else {
			vio = append(vio, fmt.Sprintf("VIOL a %s nonASCII=%d onlyOrig=%v onlyEsc=%v", name, nn, x, y))
		}
		// candidatos de texto libre
		lx := &lex{d: data}
		rt := rootType(data)
		lx.value(rt, "")
		var cands []span
		for _, s := range lx.spans {
			if s.path != "" && s.name != "resourceType" && s.b > s.a {
				cands = append(cands, s)
			}
		}
		rng2 := rand.New(rand.NewSource(seedOf(name)))
		rng2.Shuffle(len(cands), func(i, j int) { cands[i], cands[j] = cands[j], cands[i] })
		got, nonFree := 0, 0
		for tries, s := range cands {
			if (got >= 2 && nonFree >= 1) || tries >= 16 {
				break
			}
			bd := boundaries(data[s.a:s.b])
			at := s.a + bd[rng2.Intn(len(bd))]
			// referencia: el mismo valor con U+FFFD escrito tal cual (UTF-8 valido) en el mismo lugar
			ref := issues(v, splice(data, at, []byte{0xEF, 0xBF, 0xBD}, 0), 2)
			free := false
			if x, y := diffSets(base2, ref); len(x)+len(y) == 0 {
				free = true
			}
			if free && got >= 2 || !free && nonFree >= 1 {
				continue
			}
			if free {
				got++
			} else {
				nonFree++
			}
			for _, c := range []struct {
				tag string
				ins []byte
				id  string
			}{{"b", []byte{0xFF}, "STRUCTURE_INVALID_UTF8"}, {"c", []byte("\\ud800"), "STRUCTURE_LONE_SURROGATE"}} {
				mut := splice(data, at, c.ins, 0)
				got2 := issuesFull(v, mut)
				var rest []string
				var added []string
				l0, c0 := lineCol(mut, s.a-1)
				ok := true
				for _, g := range got2 {
					if strings.HasPrefix(g.Key, c.id+"|") {
						added = append(added, g.Key)
						if g.Line != l0 || g.Col != c0 {
							ok = false
						}
					} else {
						rest = append(rest, g.Key)
					}
				}
				x, y := diffSets(ref, rest)
				want := c.id + "|" + s.path + "|error"
				if len(added) != 1 || added[0] != want || len(x)+len(y) > 0 {
					ok = false
				}
				cat := 0
				if !free {
					cat = 1
				}
				if c.tag == "b" {
					bN[cat]++
				} else {
					cN[cat]++
				}
				if ok {
					if c.tag == "b" {
						bOK[cat]++
					} else {
						cOK[cat]++
					}
				} else {
					vio = append(vio, fmt.Sprintf("VIOL %s free=%v %s path=%s at=%d added=%v want=%s lost=%v extra=%v locwant=%d:%d", c.tag, free, name, s.path, at, added, want, x, y, l0, c0))
				}
			}
		}
		if got == 0 {
			noCand++
		}
	}
	fmt.Printf("SUMMARY files=%d skipped_big=%d | a=%d ok=%d (con no-ASCII: %d) | b=%d ok=%d | c=%d ok=%d | files_sin_texto_libre=%d\n", filesUsed, skipped, aN, aOK, aNon, bN, bOK, cN, cOK, noCand)
	for _, s := range vio {
		fmt.Println(s)
	}
}

func perf(lists []string) {
	type set struct {
		ver  string
		v    *validator.Validator
		data [][]byte
	}
	var sets []set
	for _, lf := range lists {
		ver := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(lf), "list-"), ".txt")
		raw, _ := os.ReadFile(lf)
		var data [][]byte
		for _, f := range strings.Fields(string(raw)) {
			d, _ := os.ReadFile(f)
			data = append(data, d)
		}
		v, err := validator.New(validator.WithVersion(versions[ver]))
		if err != nil {
			panic(err)
		}
		// calentamiento: carga perezosa de definiciones
		for i := 0; i < len(data) && i < 50; i++ {
			v.Validate(context.Background(), data[i])
		}
		sets = append(sets, set{ver, v, data})
	}
	var total time.Duration
	for _, s := range sets {
		t0 := time.Now()
		n := 0
		for _, d := range s.data {
			r, _ := s.v.Validate(context.Background(), d)
			n += len(r.Issues)
		}
		dt := time.Since(t0)
		total += dt
		fmt.Printf("%s files=%d issues=%d ns=%d\n", s.ver, len(s.data), n, dt.Nanoseconds())
	}
	fmt.Printf("total ns=%d\n", total.Nanoseconds())
}
