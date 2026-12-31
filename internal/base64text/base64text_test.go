package base64text_test

import (
	"bytes"
	"crypto/sha1" //nolint:gosec // Attachment.hash is a SHA-1 (datatypes.html#Attachment)
	"encoding/base64"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/internal/base64text"
)

// Expected values: RFC 4648 §4 and §10, the RFC that base64Binary cites in R4, R4B and R5 (datatypes.html#base64Binary).
func TestSize(t *testing.T) {
	cases := []struct {
		name, text string
		size       int64
		ok         bool
	}{
		// RFC 4648 §10, test vectors.
		{"rfc-0", "", 0, true},
		{"rfc-1", "Zg==", 1, true},
		{"rfc-2", "Zm8=", 2, true},
		{"rfc-3", "Zm9v", 3, true},
		{"rfc-4", "Zm9vYg==", 4, true},
		{"rfc-5", "Zm9vYmE=", 5, true},
		{"rfc-6", "Zm9vYmFy", 6, true},
		{"alphabet", "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/", 48, true},

		// §4: padding only completes the last group of four, with one or two "=".
		{"pad-in-the-middle", "aGVsbG8=d29ybGQ=", 0, false},
		{"two-texts", "QQ==QQ==", 0, false},
		{"pad-first", "=QQQ", 0, false},
		{"pad-second", "Q===", 0, false},
		{"pad-second-only", "Q=QQ", 0, false},
		{"pad-third-only", "QQ=Q", 0, false},
		{"only-pads", "====", 0, false},
		{"one-pad-alone", "=", 0, false},
		{"group-of-pads-last", "Zm9v====", 0, false},
		{"extra-pad", "Zg===", 0, false},
		{"extra-pad-2", "Zm9v=", 0, false},

		// A length that is not a multiple of four.
		{"one-char", "Q", 0, false},
		{"two-chars", "QQ", 0, false},
		{"three-chars", "QQQ", 0, false},
		{"five-chars", "Zm9vY", 0, false},

		// §3.5: a decoder MAY reject non-zero trailing bits; HL7 7.0.11 accepts them, and so does this.
		{"trailing-bits-1", "QR==", 1, true},
		{"trailing-bits-2", "QUF=", 2, true},

		// Whitespace does not count (R5: "reading applications should ignore whitespace characters").
		{"space", "Zm9v YmFy", 6, true},
		{"space-in-a-group", "Z m9vYmFy", 6, true},
		{"space-between-pads", "Zg= =", 1, true},
		{"space-before-pad", "Zg ==", 1, true},
		{"around", "\t\r\n Zg== \f\n", 1, true},
		{"only-whitespace", " \t\r\n\f", 0, true},

		// Characters outside the alphabet, and spaces that \s does not match.
		{"url-safe", "ab-_", 0, false},
		{"exclamation", "Zm9!", 0, false},
		{"nbsp", "Zm9v\u00a0YmFy", 0, false},
		{"vertical-tab", "Zm9v\vYmFy", 0, false},
		{"nul", "Zm9\x00", 0, false},
		{"not-utf8", "Zm9\xff", 0, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if size, ok := base64text.Size(c.text); size != c.size || ok != c.ok {
				t.Errorf("Size(%q) = %d, %v; want %d, %v", c.text, size, ok, c.size, c.ok)
			}
			if _, err := base64text.SHA1(c.text); (err == nil) != c.ok || (err != nil && !errors.Is(err, base64text.ErrNotBase64)) {
				t.Errorf("SHA1(%q) error = %v, want valid = %v", c.text, err, c.ok)
			}
		})
	}
}

// FIPS 180 examples: the SHA-1 of "abc", of the empty message and of the 448-bit message.
func TestSHA1(t *testing.T) {
	long := base64.StdEncoding.EncodeToString([]byte("abcdbcdecdefdefgefghfghighijhijkijkljklmklmnlmnomnopnopq"))
	for text, want := range map[string]string{
		"YWJj":                       "qZk+NkcGgWq6PiVxeFDCbJzQ2J0=",
		"Y\nW Jj":                    "qZk+NkcGgWq6PiVxeFDCbJzQ2J0=",
		"":                           "2jmj7l5rSw0yVb/vlWAYkK/YBwk=",
		long:                         "hJg+RBw70m66rkqh+VEp5eVGcPE=",
		long[:5] + "\r\n" + long[5:]: "hJg+RBw70m66rkqh+VEp5eVGcPE=",
	} {
		sum, err := base64text.SHA1(text)
		if got := base64.StdEncoding.EncodeToString(sum[:]); err != nil || got != want {
			t.Errorf("SHA1(%q) = %s, %v; want %s", text, got, err, want)
		}
	}
}

// Every length around the size of a block decoded at a time, with and without line breaks, against the standard library.
func TestSHA1AcrossBlocks(t *testing.T) {
	content := make([]byte, 3*4096+7)
	for i := range content {
		content[i] = byte(i * 31)
	}
	for _, n := range []int{1023, 1024, 1025, 3071, 3072, 3073, 4095, 4096, 4097, 6144, 12287, 12288, 12289, len(content)} {
		text := base64.StdEncoding.EncodeToString(content[:n])
		var wrapped strings.Builder
		for i := 0; i < len(text); i += 75 { // 75: the breaks fall at every place of a group
			wrapped.WriteString(text[i:min(i+75, len(text))] + "\r\n")
		}
		for _, s := range []string{text, wrapped.String()} {
			sum, err := base64text.SHA1(s)
			if want := sha1.Sum(content[:n]); err != nil || sum != want { //nolint:gosec // as above
				t.Errorf("SHA1 of %d bytes = %x, %v; want %x", n, sum, err, want)
			}
			if size, ok := base64text.Size(s); !ok || size != int64(n) {
				t.Errorf("Size of %d bytes = %d, %v", n, size, ok)
			}
		}
	}
}

// The memory used does not grow with the content (plan D4).
func TestDoesNotAllocateByContent(t *testing.T) {
	allocated := func(n int) int64 {
		text := base64.StdEncoding.EncodeToString(make([]byte, n))
		return testing.Benchmark(func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				base64text.Size(text)
				_, _ = base64text.SHA1(text)
			}
		}).AllocedBytesPerOp()
	}
	small, large := allocated(1<<10), allocated(1<<20)
	if large > small+1024 {
		t.Errorf("1 MB of content allocates %d bytes, 1 kB allocates %d", large, small)
	}
}

func FuzzAgainstStandardLibrary(f *testing.F) {
	for _, s := range []string{"", "Zg==", "Zm9v YmFy", "aGVsbG8=d29ybGQ=", "QR==", "Q===", "\t Zg= =\n", "ab-_", "Zm9v\v", "Zm9\xff"} {
		f.Add(s)
	}
	strip := strings.NewReplacer(" ", "", "\t", "", "\n", "", "\f", "", "\r", "")
	f.Fuzz(func(t *testing.T, s string) {
		content, err := base64.StdEncoding.DecodeString(strip.Replace(s))
		size, ok := base64text.Size(s)
		if ok != (err == nil) {
			t.Fatalf("Size(%q) ok = %v, the standard library: %v", s, ok, err)
		}
		sum, err := base64text.SHA1(s)
		sumOK := err == nil
		if sumOK != ok {
			t.Fatalf("SHA1(%q) ok = %v, Size ok = %v", s, sumOK, ok)
		}
		if !ok {
			return
		}
		if size != int64(len(content)) {
			t.Fatalf("Size(%q) = %d, want %d", s, size, len(content))
		}
		if want := sha1.Sum(content); !bytes.Equal(sum[:], want[:]) { //nolint:gosec // as above
			t.Fatalf("SHA1(%q) = %x, want %x", s, sum, want)
		}
	})
}

func Benchmark10MB(b *testing.B) {
	text := base64.StdEncoding.EncodeToString(make([]byte, 10<<20))
	b.Run("Size", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			base64text.Size(text)
		}
	})
	b.Run("SHA1", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			_, _ = base64text.SHA1(text)
		}
	})
}

// In FIPS 140-only mode the standard library refuses SHA-1, and panics if its sum is asked for: that is an error, not a panic
// and not a text that is wrong. The mode is read when a program starts, so this runs the test binary again.
func TestSHA1Unavailable(t *testing.T) {
	const inner = "BASE64TEXT_FIPS_INNER"
	if os.Getenv(inner) == "" {
		cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestSHA1Unavailable$", "-test.v") //nolint:gosec // this same binary
		cmd.Env = append(os.Environ(), "GODEBUG=fips140=only", inner+"=1")
		if out, err := cmd.CombinedOutput(); err != nil || !strings.Contains(string(out), "--- PASS: TestSHA1Unavailable") {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}
	for _, text := range []string{"", "YWJj", strings.Repeat("YWJj", 5000)} {
		if _, err := base64text.SHA1(text); err == nil || errors.Is(err, base64text.ErrNotBase64) {
			t.Errorf("SHA1 of %d characters: error = %v, want one that says SHA-1 is not available", len(text), err)
		}
	}
	if _, err := base64text.SHA1("QQ"); !errors.Is(err, base64text.ErrNotBase64) {
		t.Errorf("SHA1(QQ) error = %v, want ErrNotBase64", err)
	}
}
