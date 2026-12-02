//go:build !race

package jsonsource

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Sin el detector de carreras: con -race, sync.Pool descarta al azar parte de lo que se le devuelve
// (sync/pool.go), y la cuenta de asignaciones deja de ser exacta (como en internal/objectkeys).
// Plan §3.2: cero asignaciones sin duplicados, con el pool caliente.
func TestFindDoesNotAllocateWithoutDuplicates(t *testing.T) {
	inputs := map[string]string{
		"small": `{"resourceType":"Patient","id":"p1","name":[{"family":"A","given":["B","C"]}],"gender":"male","birthDate":"2000-01-01"}`,
		"nested": `{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"urn:uuid:1","resource":{"resourceType":"Patient","id":"a","name":[{"family":"A"}],"_gender":{"id":"x"},"gender":"male"}},` +
			`{"fullUrl":"urn:uuid:2","resource":{"resourceType":"Patient","id":"b","name":[{"family":"B"}]}}]}`,
		"escaped": `{"resourceType":"Patient","gender":"male","na\"me":[{"a":1},{"a":2}],"😀":1}`,
		"wide": func() string {
			s := `{"resourceType":"Patient"`
			for i := 0; i < 40; i++ {
				s += `,"k` + string(rune('a'+i%26)) + string(rune('a'+i/26)) + `":1`
			}
			return s + "}"
		}(),
	}
	for name, in := range inputs {
		t.Run(name, func(t *testing.T) {
			src := []byte(in)
			if Duplicates(src) != nil {
				t.Fatal("the input has duplicates")
			}
			if n := testing.AllocsPerRun(100, func() { Duplicates(src) }); n != 0 {
				t.Errorf("Duplicates allocates %v times per call", n)
			}
		})
	}
}

// Duplicados anidados a gran profundidad (code review, ronda 3): cada duplicado copiaba los tramos de ruta de todos
// sus ancestros, y con 4 000 niveles Find (hoy Duplicates) asignaba 1 065 MiB para 15 MiB de expresiones. Las expresiones son la
// salida y suman n² caracteres; lo demás tiene que ser a lo más proporcional a ellas más la entrada.
func TestFindDeepDuplicatesAllocateLikeTheirOutput(t *testing.T) {
	const n = 2000
	src := "{}"
	for i := 0; i < n; i++ {
		src = `{"a":` + src + `,"x":0,"x":1}`
	}
	in := []byte(`{"resourceType":"Patient","a":` + src + `}`)
	Duplicates(in) // pool caliente
	var m0, m1 runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m0)
	dups := Duplicates(in)
	runtime.ReadMemStats(&m1)
	if len(dups) != n {
		t.Fatalf("Duplicates = %d duplicates, want %d", len(dups), n)
	}
	out := 0
	for i, d := range dups {
		// En el orden de la fuente: el más profundo se cierra primero (n veces «.a»), el más externo al final.
		if want := "Patient" + strings.Repeat(".a", n-i); d.Name != "x" || d.Expression != want {
			t.Fatalf("duplicate %d is %s at %.40s..., want x at %.40s...", i, d.Name, d.Expression, want)
		}
		out += len(d.Expression)
	}
	if alloc := m1.TotalAlloc - m0.TotalAlloc; alloc > uint64(4*(out+len(in))) {
		t.Errorf("Duplicates allocates %d KiB for %d KiB of expressions and a %d KiB input, want at most 4 times their sum",
			alloc>>10, out>>10, len(in)>>10)
	}
}

// Plan 2026-12-01-invalid-utf8 §4: cero asignaciones en las entradas sin ninguna falla, con el pool caliente. Las dos
// primeras familias van por el camino rápido (UTF-8 válido y sin «\ud»); las de «full pass» tienen un par válido o
// un falso positivo («\\ud800» es texto) y van a la pasada completa: tampoco asignan, porque no hay nada que
// devolver.
func TestStringsDoesNotAllocateWithoutDefects(t *testing.T) {
	inputs := map[string]string{
		"small": `{"resourceType":"Patient","id":"p1","name":[{"family":"A","given":["B","C"]}],"gender":"male","birthDate":"2000-01-01"}`,
		"nested": `{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"urn:uuid:1","resource":{"resourceType":"Patient","id":"a","name":[{"family":"A"}],"_gender":{"id":"x"},"gender":"male"}},` +
			`{"fullUrl":"urn:uuid:2","resource":{"resourceType":"Patient","id":"b","name":[{"family":"B"}]}}]}`,
		"valid non-ASCII":        `{"resourceType":"Patient","name":[{"family":"Muñoz 😀 ￿","given":["Zoë"]}],"Ünï":1}`,
		"escapes, no surrogates": `{"resourceType":"Patient","text":{"div":"<p class=\"a\">x\ny\\z\u0041\/</p>"},"na\"me":[{"a":1}]}`,
		"duplicates":             `{"resourceType":"Patient","a":1,"a":2,"b":{"c":"d"}}`,
		"wide": func() string {
			s := `{"resourceType":"Patient"`
			for i := 0; i < 40; i++ {
				s += `,"k` + string(rune('a'+i%26)) + string(rune('a'+i/26)) + `":"v"`
			}
			return s + "}"
		}(),
		"full pass, valid pair":         `{"resourceType":"Patient","name":[{"family":"D\ud83d\ude00e"}]}`,
		"full pass, escaped backslash":  `{"resourceType":"Patient","name":[{"family":"D\\ud800e"}]}`,
		"full pass, valid pair as name": `{"resourceType":"Patient","\ud83d\ude00":{"a":["x"]}}`,
	}
	for name, in := range inputs {
		t.Run(name, func(t *testing.T) {
			src := []byte(in)
			if !json.Valid(src) {
				t.Fatal("the input is not valid JSON")
			}
			if got := Strings(src); got != nil {
				t.Fatalf("the input has defects: %+v", got)
			}
			if n := testing.AllocsPerRun(100, func() { Strings(src) }); n != 0 {
				t.Errorf("Strings allocates %v times per call", n)
			}
		})
	}
}

// syntheticCorpus es un Bundle de ~1 MB sin ningún «\u» ni defecto, con una semilla fija: texto ASCII, UTF-8
// válido de 2, 3 y 4 bytes, escapes que no son \u y nombres de todo tipo.
func syntheticCorpus() []byte {
	rng := rand.New(rand.NewSource(222))
	words := []string{"alpha", "beta", "gamma", "Muñoz", "Zoë", "日本語", "😀", "a\\nb", "q\\\"r", "c\\\\d", "x/y", "0123456789", "lorem ipsum dolor sit amet"}
	word := func() string {
		n := 1 + rng.Intn(6)
		var sb strings.Builder
		for i := 0; i < n; i++ {
			if i > 0 {
				sb.WriteByte(' ')
			}
			sb.WriteString(words[rng.Intn(len(words))])
		}
		return sb.String()
	}
	var b bytes.Buffer
	b.WriteString(`{"resourceType":"Bundle","type":"collection","entry":[`)
	for i := 0; b.Len() < 1<<20; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"fullUrl":"urn:uuid:%08d","resource":{"resourceType":"Patient","id":"p%d","active":true,"name":[{"family":%q,"given":[%q,%q]}],`+
			`"telecom":[{"system":"phone","value":"%d"}],"address":[{"line":[%q],"city":%q}],"_gender":{"id":"g%d"},"gender":"male","count":%d.5}}`,
			i, i, word(), word(), word(), rng.Intn(1e9), word(), word(), i, rng.Intn(1000))
	}
	b.WriteString(`]}`)
	return b.Bytes()
}

// officialCorpus concatena, en un Bundle, los ejemplos oficiales de R4 que no tienen ningún «\u». Vacío si el
// caché de packages no está.
func officialCorpus(t *testing.T) []byte {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	files, _ := filepath.Glob(filepath.Join(home, ".fhir", "packages", "hl7.fhir.r4.examples#4.0.1", "package", "*.json"))
	var b bytes.Buffer
	b.WriteString(`{"resourceType":"Bundle","type":"collection","entry":[`)
	n := 0
	for _, f := range files {
		base := filepath.Base(f)
		if base == "package.json" || strings.HasPrefix(base, ".") {
			continue
		}
		body, err := os.ReadFile(f)
		if err != nil || bytes.Contains(body, []byte(`\u`)) || !json.Valid(body) || b.Len()+len(body) > 16<<20 {
			continue
		}
		if n > 0 {
			b.WriteByte(',')
		}
		b.WriteString(`{"resource":`)
		b.Write(body)
		b.WriteByte('}')
		n++
	}
	if n == 0 {
		return nil
	}
	b.WriteString(`]}`)
	t.Logf("official corpus: %d examples, %d KiB", n, b.Len()>>10)
	return b.Bytes()
}

// Plan §4 (ronda 1, hallazgo 11; ronda 2, hallazgo 2): las asignaciones no detectan que falte el camino rápido,
// así que se mide el tiempo contra la pasada completa forzada, con el mejor de 7 corridas intercaladas después de
// un calentamiento. La cota es la mitad. Con el esqueleto del paso 5 (las dos funciones devuelven nil al
// instante) la medición no significa nada y el test se salta.
func TestStringsFastPathIsAtLeastTwiceAsFast(t *testing.T) {
	corpora := map[string][]byte{"synthetic": syntheticCorpus()}
	if official := officialCorpus(t); official != nil {
		corpora["official examples"] = official
	}
	for name, src := range corpora {
		t.Run(name, func(t *testing.T) {
			if bytes.Contains(src, []byte(`\u`)) || !json.Valid(src) {
				t.Fatal("the corpus has a \\u or is not valid JSON")
			}
			if Strings(src) != nil || scanStrings(src) != nil {
				t.Fatal("the corpus has defects")
			}
			fns := [2]func(){func() { Strings(src) }, func() { scanStrings(src) }}
			for _, f := range fns { // calentamiento
				f()
				f()
			}
			best := [2]time.Duration{1 << 62, 1 << 62}
			for run := 0; run < 7; run++ {
				for k, f := range fns {
					start := time.Now()
					f()
					if d := time.Since(start); d < best[k] {
						best[k] = d
					}
				}
			}
			t.Logf("%d KiB: Strings %v, scanStrings %v, ratio %.3f", len(src)>>10, best[0], best[1], float64(best[0])/float64(best[1]))
			if best[1] < 50*time.Microsecond {
				t.Skipf("scanStrings took %v for %d KiB: it is a stub, there is nothing to compare", best[1], len(src)>>10)
			}
			if best[0]*2 > best[1] {
				t.Errorf("Strings took %v and scanStrings %v for %d KiB: the fast path must take at most half the time", best[0], best[1], len(src)>>10)
			}
		})
	}
}
