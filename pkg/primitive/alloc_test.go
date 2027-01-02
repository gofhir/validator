//go:build !race

package primitive

import (
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
)

// Without the race detector: with -race, sync.Pool drops at random part of what is put back (sync/pool.go), and
// regexp can then allocate.

// A clean text, and a text with white space in a type that is no code, cost no allocation.
func TestCodeWhiteSpaceDoesNotAllocate(t *testing.T) {
	v := New(wrongTypeRegistry(t, "4.0.1"))
	long := any(strings.Repeat("ñ\r\n", 1024))
	res := issue.NewResult()
	for typ, value := range map[string]any{"code": any("final"), "string": long, "markdown": long} {
		if n := testing.AllocsPerRun(10, func() { v.ValidateSinglePrimitive(value, typ, "x", res) }); n != 0 {
			t.Errorf("%s: %v allocations", typ, n)
		}
	}
	if len(res.Issues) != 0 {
		t.Errorf("issues: %+v", res.Issues)
	}
}
