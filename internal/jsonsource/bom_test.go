package jsonsource

import (
	"bytes"
	"testing"
)

// Plan docs/plans/2026-12-02-json-bom.md (v3), §2.1: RFC 8259 §8.1. Solo los tres bytes EF BB BF en el byte 0, una vez.
func TestTrimBOM(t *testing.T) {
	bom := []byte{0xEF, 0xBB, 0xBF}
	cat := func(parts ...[]byte) []byte { return bytes.Join(parts, nil) }
	for _, tt := range []struct {
		name string
		in   []byte
		want []byte
	}{
		{"empty", nil, nil},
		{"only the BOM", bom, []byte{}},
		{"BOM and a value", cat(bom, []byte("x")), []byte("x")},
		{"BOM and an object", cat(bom, []byte(`{"a":1}`)), []byte(`{"a":1}`)},
		{"double BOM removes one", cat(bom, bom, []byte("x")), cat(bom, []byte("x"))},
		{"EF BB only", []byte{0xEF, 0xBB}, []byte{0xEF, 0xBB}},
		{"EF BB and a space", []byte{0xEF, 0xBB, ' ', '{'}, []byte{0xEF, 0xBB, ' ', '{'}},
		{"EF BB BE", []byte{0xEF, 0xBB, 0xBE, '{'}, []byte{0xEF, 0xBB, 0xBE, '{'}},
		{"EF only", []byte{0xEF}, []byte{0xEF}},
		{"space and BOM", cat([]byte(" "), bom, []byte("x")), cat([]byte(" "), bom, []byte("x"))},
		{"BOM in the middle", cat([]byte("a"), bom, []byte("b")), cat([]byte("a"), bom, []byte("b"))},
		{"UTF-16 BE mark", []byte{0xFE, 0xFF, 0, '{'}, []byte{0xFE, 0xFF, 0, '{'}},
		{"UTF-16 LE mark", []byte{0xFF, 0xFE, '{', 0}, []byte{0xFF, 0xFE, '{', 0}},
		{"no BOM", []byte(`{"a":1}`), []byte(`{"a":1}`)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			orig := bytes.Clone(tt.in)
			got := TrimBOM(tt.in)
			if !bytes.Equal(got, tt.want) {
				t.Errorf("TrimBOM(% x) = % x, want % x", orig, got, tt.want)
			}
			if !bytes.Equal(tt.in, orig) {
				t.Errorf("TrimBOM modified its input: % x, was % x", tt.in, orig)
			}
		})
	}
}

// El resultado es un subslice de la entrada: usa el mismo arreglo, y recortar no asigna memoria.
func TestTrimBOMAliasesAndDoesNotAllocate(t *testing.T) {
	src := append([]byte{0xEF, 0xBB, 0xBF}, `{"resourceType":"Patient"}`...)
	got := TrimBOM(src)
	if len(got) != len(src)-3 || &got[0] != &src[3] {
		t.Fatalf("the result does not alias src[3:]: len %d, want %d", len(got), len(src)-3)
	}
	plain := []byte(`{"a":1}`)
	if g := TrimBOM(plain); len(g) != len(plain) || &g[0] != &plain[0] {
		t.Errorf("without a BOM the result must be src itself")
	}
	var sink []byte
	if n := testing.AllocsPerRun(100, func() { sink = TrimBOM(src) }); n != 0 {
		t.Errorf("TrimBOM allocates %v times, want 0", n)
	}
	_ = sink
}
