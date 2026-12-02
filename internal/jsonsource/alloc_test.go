//go:build !race

package jsonsource

import (
	"runtime"
	"strings"
	"testing"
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
// sus ancestros, y con 4 000 niveles Duplicates asignaba 1 065 MiB para 15 MiB de expresiones. Las expresiones son la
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
