package dupbench

import (
	"encoding/json"
	"os"
	"testing"
)

var src = func() []byte { b, _ := os.ReadFile(os.Getenv("SRC")); return b }()

func BenchmarkUnmarshal(b *testing.B) {
	b.SetBytes(int64(len(src)))
	for range b.N {
		var m map[string]any
		_ = json.Unmarshal(src, &m)
	}
}
func BenchmarkDupKeys(b *testing.B) {
	b.SetBytes(int64(len(src)))
	for range b.N {
		if dupKeys(src) {
			b.Fatal("dup")
		}
	}
}
func TestDup(t *testing.T) {
	if !dupKeys([]byte(`{"a":{"b":1,"c":[{"x":1},{"x":2}]},"a":2}`)) || dupKeys([]byte(`{"a":{"a":{"a":1}},"b":[{"a":1,"b":"a"}]}`)) {
		t.Fatal("wrong")
	}
}

func BenchmarkDupKeys2(b *testing.B) {
	var s scanner2
	b.SetBytes(int64(len(src)))
	for range b.N {
		if s.dupKeys(src) {
			b.Fatal("dup")
		}
	}
}
func TestDup2(t *testing.T) {
	var s scanner2
	if !s.dupKeys([]byte(`{"a":{"b":1,"c":[{"x":1},{"x":2}]},"a":2}`)) || s.dupKeys([]byte(`{"a":{"a":{"a":1}},"b":[{"a":1,"b":"a"}]}`)) {
		t.Fatal("wrong")
	}
}
