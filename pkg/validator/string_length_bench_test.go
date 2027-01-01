package validator

import (
	"context"
	"strings"
	"testing"
)

// BenchmarkStringLength validates an ordinary resource with many codes, whose limit is found two bases up, and one
// with a string of 1 MB, which is counted (#304).
func BenchmarkStringLength(b *testing.B) {
	v := crValidator(b, "4.0.1")
	telecom := strings.Repeat(`{"system":"phone","value":"555-0100","use":"home"},`, 499) +
		`{"system":"email","value":"a@example.org","use":"work"}`
	for _, c := range []struct {
		name, body string
		errors     int
	}{
		{"codes", `{"resourceType":"Patient","telecom":[` + telecom + `]}`, 0},
		{"1MB", `{"resourceType":"Patient","name":[{"family":"` + strings.Repeat("a", 1024*1024+1) + `"}]}`, 1},
	} {
		body := []byte(c.body)
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				res, err := v.Validate(context.Background(), body)
				if err != nil {
					b.Fatal(err)
				}
				if got := res.ErrorCount(); got != c.errors {
					b.Fatal(got, res.Issues)
				}
			}
		})
	}
}
