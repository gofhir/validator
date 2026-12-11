// Cost gate (plan 2026-12-09 §8.4, §9.4): the four workloads, the same code and configuration on main and the branch.
// Built as a test binary in each tree (zbench/), run interleaved by cost.sh. IDS_IG is the directory with the two profiles.
package zbench

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/logger"
	"github.com/gofhir/validator/v2/pkg/validator"
)

const patient = `{"resourceType":"Patient","id":"p1","identifier":[{"system":"https://review.gofhir.test/ids","value":"12345"}],` +
	`"name":[{"family":"Perez","given":["Ana"]}],"gender":"female","birthDate":"1980-05-17","active":true}`

const observation = `{"resourceType":"Observation","id":"o1","status":"final","code":{"coding":[{"system":"http://loinc.org","code":"8480-6"}]},` +
	`"subject":{"reference":"Patient/p1"},"effectiveDateTime":"2020-01-02","valueQuantity":{"value":120,"unit":"mmHg","system":"http://unitsofmeasure.org","code":"mm[Hg]"}}`

func bundle100() string {
	var b strings.Builder
	b.WriteString(`{"resourceType":"Bundle","type":"collection","entry":[`)
	for i := 0; i < 100; i++ {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, `{"fullUrl":"urn:uuid:00000000-0000-4000-8000-%012d","resource":{"resourceType":"Patient","id":"p%d","contained":[{"resourceType":"Organization","id":"o",`+
			`"identifier":[{"system":"https://review.gofhir.test/org","value":"%d"}]}],"identifier":[{"system":"https://review.gofhir.test/ids","value":"%d",`+
			`"assigner":{"identifier":{"system":"https://review.gofhir.test/assigner","value":"a%d"}}}],"name":[{"family":"F%d"}]}}`, i, i, i, i, i, i)
	}
	b.WriteString(`]}`)
	return b.String()
}

const twoProfiles = `{"resourceType":"Patient","meta":{"profile":["http://example.org/StructureDefinition/review-patient-a",` +
	`"http://example.org/StructureDefinition/review-patient-b"]},"identifier":[{"system":"https://review.gofhir.test/ids","value":"v"}]}`

func BenchmarkValidate(b *testing.B) {
	logger.Disable()
	var defs [][]byte
	for _, f := range []string{"StructureDefinition-review-patient-a.json", "StructureDefinition-review-patient-b.json"} {
		d, err := os.ReadFile(filepath.Join(os.Getenv("IDS_IG"), f))
		if err != nil {
			b.Fatal(err)
		}
		defs = append(defs, d)
	}
	v, err := validator.New(validator.WithVersion("4.0.1"), validator.WithConformanceResources(defs))
	if err != nil {
		b.Fatal(err)
	}
	for _, w := range []struct{ name, body string }{
		{"patient-small", patient}, {"observation-no-identifier", observation},
		{"bundle-100-entries", bundle100()}, {"two-profiles", twoProfiles},
	} {
		body := []byte(w.body)
		for range 5 { // warm-up: lazy definitions
			v.Validate(context.Background(), body)
		}
		b.Run(w.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := v.Validate(context.Background(), body); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
