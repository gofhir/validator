package validator

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

// manyUnknownsPatient arma un Patient con n ítems de name, cada uno con una propiedad desconocida, un _given con otra
// desconocida bajo la sombra, y n desconocidas en la raíz: la carga de muchas desconocidas del plan
// docs/plans/2026-12-10-ele1-unknown-only.md (§8.6, §15.9), que Normalize quita del modelo y del gemelo exacto.
func manyUnknownsPatient(n int) []byte {
	var b strings.Builder
	b.WriteString(`{"resourceType":"Patient","id":"bench","name":[`)
	for i := range n {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"family":"F%d","given":["a","b"],"_given":[null,{"x%d":1}],"u%d":{"k":"v"}}`, i, i, i)
	}
	b.WriteString(`]`)
	for i := range n {
		fmt.Fprintf(&b, `,"root%d":[1,2]`, i)
	}
	b.WriteString(`}`)
	return []byte(b.String())
}

// BenchmarkValidateManyUnknowns mide la validación de un recurso con 3·n propiedades desconocidas.
func BenchmarkValidateManyUnknowns(b *testing.B) {
	v, err := New()
	if err != nil {
		b.Skipf("Cannot create validator: %v", err)
	}
	for _, n := range []int{10, 100} {
		resource := manyUnknownsPatient(n)
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_, _ = v.Validate(context.Background(), resource)
			}
		})
	}
}
