package validator

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

// BenchmarkBundleFullURL validates a Bundle of 16000 entries with one profile, their fullUrls all right and all wrong.
func BenchmarkBundleFullURL(b *testing.B) {
	v := crValidator(b, "4.0.1")
	for _, c := range []struct {
		name, id string
		errors   int
	}{{"right", "p", 0}, {"wrong", "x", 16000}} {
		entries := make([]string, 16000)
		for i := range entries {
			entries[i] = fuEntry(fmt.Sprintf("%sPatient/%s%d", fuBase, c.id, i), fmt.Sprintf(`{"resourceType":"Patient","id":"p%d"}`, i), "")
		}
		body := []byte(fuBundle("collection", strings.Join(entries, ",")))
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				res, err := v.Validate(context.Background(), body)
				if err != nil {
					b.Fatal(err)
				}
				if got := isaCount(res, fuMismatch); got != c.errors {
					b.Fatal(got)
				}
			}
		})
	}
}
