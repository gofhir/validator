package validator

import (
	"context"
	"crypto/sha1" //nolint:gosec // Attachment.hash is a SHA-1
	"encoding/base64"
	"fmt"
	"testing"
)

// BenchmarkAttachment validates a Patient without attachments, and one whose photo has 10 MB with their size and hash.
func BenchmarkAttachment(b *testing.B) {
	content := make([]byte, 10<<20)
	for i := range content {
		content[i] = byte(i * 31)
	}
	sum := sha1.Sum(content) //nolint:gosec // as above
	enc := base64.StdEncoding.EncodeToString
	v := crValidator(b, "4.0.1")
	for _, c := range []struct{ name, photo string }{
		{"none", ""},
		{"10MB", fmt.Sprintf(`,"photo":[{"contentType":"image/png","data":%q,"size":%d,"hash":%q}]`, enc(content), len(content), enc(sum[:]))},
	} {
		body := []byte(`{"resourceType":"Patient","name":[{"family":"A","given":["B"]}],"birthDate":"2020-01-01"` + c.photo + `}`)
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				res, err := v.Validate(context.Background(), body)
				if err != nil {
					b.Fatal(err)
				}
				if res.HasErrors() {
					b.Fatal(res.Issues)
				}
			}
		})
	}
}
