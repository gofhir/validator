package typerules_test

import (
	"context"
	"encoding/json"
	"math"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/typerules"
)

// photoIssues are the issues, as "severity code ID path text", that a Patient with this photo gets from the type rules.
func photoIssues(t testing.TB, version string, photo map[string]any) []string {
	t.Helper()
	e := envOf(t, version)
	res := issue.NewResult()
	body := map[string]any{"resourceType": "Patient", "photo": []any{photo}}
	typerules.New(e.reg).ValidateDataContext(context.Background(), body, e.reg.GetByType("Patient"), res)
	out := make([]string, 0, len(res.Issues))
	for _, is := range res.Issues {
		out = append(out, string(is.Severity)+" "+string(is.Code)+" "+is.MessageID+" "+strings.Join(is.Expression, ",")+" "+is.Diagnostics)
	}
	return out
}

// Who decodes the JSON chooses the type of a number, as the other phases admit: the size is judged the same. "QQ==" is one byte.
func TestAttachmentSizeInAnyNumberType(t *testing.T) {
	const wrong = "error structure TYPE_ATTACHMENT_SIZE_MISMATCH Patient.photo[0] Attachment.size is 7, but its data has 1 bytes"
	for _, version := range versions {
		for _, c := range []struct {
			size any
			want []string
		}{
			{float64(7), []string{wrong}}, {int(7), []string{wrong}}, {int64(7), []string{wrong}}, {json.Number("7"), []string{wrong}},
			{float64(1), nil}, {int(1), nil}, {int64(1), nil}, {json.Number("1"), nil},
			// JSON has one type of number: 1.0 and 1e0 are 1 (plan D3).
			{json.Number("1.0"), nil}, {json.Number("1e0"), nil},
			{json.Number("7.0"), []string{strings.Replace(wrong, "is 7,", "is 7.0,", 1)}},
			{json.Number("0." + strings.Repeat("0", 12000) + "1e120010"), []string{strings.Replace(wrong, "is 7,", "is 0."+strings.Repeat("0", 45)+"...,", 1)}}, // 10^108009
			{json.Number("1" + strings.Repeat("0", 309) + ".5"), nil}, {json.Number("1.5"), nil}, {json.Number("15e-1"), nil}, {json.Number("1e-99999999999999999999"), nil},
			{json.Number("0.1e1"), nil}, {json.Number("10e-1"), nil}, {json.Number("1.0"), nil}, {json.Number("1E+0"), nil},
			{json.Number("1e99999999999999999999"), []string{strings.Replace(wrong, "is 7,", "is 1e99999999999999999999,", 1)}},
			{json.Number("9223372036854775807e0"), []string{strings.Replace(wrong, "is 7,", "is 9223372036854775807e0,", 1)}},
			{json.Number("9223372036854775807e9223372036854775807"), []string{strings.Replace(wrong, "is 7,", "is 9223372036854775807e9223372036854775807,", 1)}},
			{json.Number("0.0"), []string{strings.Replace(wrong, "is 7,", "is 0.0,", 1)}}, {json.Number("-1.0"), []string{strings.Replace(wrong, "is 7,", "is -1.0,", 1)}},
			{math.Inf(1), nil}, {math.Inf(-1), nil}, {math.NaN(), nil}, // no JSON number
			{json.Number("1e309"), []string{strings.Replace(wrong, "is 7,", "is 1e309,", 1)}}, // an integer beyond float64
			{float32(7), []string{wrong}}, {int32(7), []string{wrong}}, {uint(7), []string{wrong}}, {float32(1), nil}, {uint64(1), nil}, {float32(1.5), nil},
			{true, nil}, {nil, nil}, // not numbers: of the structural phase
			{json.Number("1.5"), nil}, // not an integer: a format error, of another phase
		} {
			got := photoIssues(t, version, map[string]any{"data": "QQ==", "size": c.size})
			if !slices.Equal(got, c.want) && len(got)+len(c.want) > 0 {
				t.Errorf("%s: size %T(%v): got %q, want %q", version, c.size, c.size, got, c.want)
			}
		}
	}
}

// An integer of any length is compared (plan D3), without a copy of its text: it may be as long as the sender likes.
func TestAttachmentSizeOfAnyLength(t *testing.T) {
	zeros := strings.Repeat("0", 1000)
	for size, differs := range map[string]bool{
		"1": false, "+1": false, "-1": true, zeros + "1": false, "+" + zeros + "1": false, "-" + zeros + "1": true, zeros: true, "2": true,
		"9223372036854775807": true, "9223372036854775808": true, "18446744073709551617": true, strings.Repeat("9", 1000): true,
	} {
		if got := photoIssues(t, "5.0.0", map[string]any{"data": "QQ==", "size": size}); (len(got) == 1) != differs {
			t.Errorf("size %.30q: got %q, want a mismatch: %v", size, got, differs)
		}
	}
	if got := photoIssues(t, "5.0.0", map[string]any{"data": "", "size": "-0"}); len(got) != 0 {
		t.Errorf("-0 is 0, the size of no bytes: got %q", got)
	}
	allocated := func(digits int) int64 {
		body := map[string]any{"resourceType": "Patient", "photo": []any{map[string]any{"data": "QQ==", "size": strings.Repeat("9", digits)}}}
		e := envOf(t, "5.0.0")
		v, sd := typerules.New(e.reg), e.reg.GetByType("Patient")
		return testing.Benchmark(func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				v.ValidateDataContext(context.Background(), body, sd, issue.NewResult())
			}
		}).AllocedBytesPerOp()
	}
	if small, large := allocated(100), allocated(1<<18); large > small+4096 {
		t.Errorf("%d bytes for 100 digits, %d for 2^18: the memory grows with the size's text", small, large)
	}
}

// Where the platform refuses SHA-1 (FIPS 140-only mode) the hash cannot be judged: a warning says so. It is not an error of the
// resource, and not silence. The size is judged as always. The mode is read when a program starts, so the test binary runs again.
func TestAttachmentHashWithoutSHA1(t *testing.T) {
	const inner = "TYPERULES_FIPS_INNER"
	if os.Getenv(inner) == "" {
		cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestAttachmentHashWithoutSHA1$", "-test.v") //nolint:gosec // this same binary
		cmd.Env = append(os.Environ(), "GODEBUG=fips140=only", inner+"=1")
		if out, err := cmd.CombinedOutput(); err != nil || !strings.Contains(string(out), "--- PASS: TestAttachmentHashWithoutSHA1") {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}
	const digest = "Kq5sNclPz7QV2+lfQIuc6R7oRu0=" // 20 bytes, not those of "QQ=="
	got := photoIssues(t, "4.0.1", map[string]any{"data": "QQ==", "size": float64(7), "hash": digest})
	if len(got) != 2 || !strings.HasPrefix(got[0], "error structure TYPE_ATTACHMENT_SIZE_MISMATCH Patient.photo[0] ") ||
		!strings.HasPrefix(got[1], "warning not-supported TYPE_ATTACHMENT_HASH_NOT_CHECKED Patient.photo[0] Attachment.hash cannot be checked") {
		t.Errorf("got %q", got)
	}
	// A SHA-1 has 20 bytes: one of another length is wrong whatever the data is.
	short := "error structure TYPE_ATTACHMENT_HASH_MISMATCH Patient.photo[0] Attachment.hash is 'QUJD', but the SHA-1 of its data is 20 bytes long"
	if got := photoIssues(t, "4.0.1", map[string]any{"data": "QQ==", "hash": "QUJD"}); !slices.Equal(got, []string{short}) {
		t.Errorf("got %q, want %q", got, short)
	}
	if got := photoIssues(t, "4.0.1", map[string]any{"data": "QQ=="}); len(got) != 0 {
		t.Errorf("without a hash there is nothing to check: got %q", got)
	}
}
