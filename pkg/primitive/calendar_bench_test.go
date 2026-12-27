package primitive

import (
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
)

func BenchmarkValidateStringFormat(b *testing.B) {
	reg, err := loadSharedRegistry()
	if err != nil {
		b.Skip(err)
	}
	v := New(reg)
	for _, c := range []struct{ name, typeName, value string }{
		{"partial date", "date", "2021-02"},
		{"full timestamp", "dateTime", "2021-02-28T10:00:00.123+02:00"},
		{"string", "string", "an ordinary string"},
	} {
		b.Run(c.name, func(b *testing.B) {
			result := issue.GetPooledResult()
			b.ReportAllocs()
			for b.Loop() {
				v.validateStringFormat(c.value, c.typeName, "x", result)
			}
			if len(result.Issues) != 0 {
				b.Fatal("unexpected issues")
			}
		})
	}
}
