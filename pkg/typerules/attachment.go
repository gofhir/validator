package typerules

import (
	"bytes"
	"crypto/sha1" //nolint:gosec // Attachment.hash is defined as a SHA-1 (datatypes.html#Attachment)
	"encoding/base64"
	"encoding/json"
	"math"
	"reflect"
	"strconv"
	"strings"

	"github.com/gofhir/validator/v2/internal/base64text"
	"github.com/gofhir/validator/v2/internal/elementvalues"
	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/registry"
)

// The rules of Attachment relate its elements, so they judge the whole value and do not fit Rule, which
// judges one text (ADR-009). The names come from the text of the specification.
const (
	attachmentType = "Attachment"
	attachmentData = "data"
	attachmentSize = "size"
	attachmentHash = "hash"
)

// attachment reports a size and a hash of m, an Attachment, that are not those of its inline data. Without
// data, or with data that is not base64 (a format error), there is nothing to compare them with; the url is
// never fetched. Each of the two is judged apart.
func (r *run) attachment(m map[string]any, cv elementvalues.Value, child *registry.ElementNode) {
	data, ok := m[attachmentData].(string)
	if !ok {
		return
	}
	n, ok := base64text.Size(data)
	if !ok {
		return
	}
	report := func(id issue.DiagnosticID, stated string, actual any) {
		r.result.AddErrorWithID(id, map[string]any{"stated": truncate(stated), "actual": actual},
			elementvalues.ItemPath(child, cv, r.path()))
	}
	if stated, differs := sizeDiffers(m[attachmentSize], n); differs {
		report(issue.DiagTypeAttachmentSizeMismatch, stated, n)
	}
	hash, ok := m[attachmentHash].(string)
	if !ok {
		return
	}
	length, ok := base64text.Size(hash)
	if !ok {
		return
	}
	sum, err := base64text.SHA1(data)
	if err != nil && length != sha1.Size {
		report(issue.DiagTypeAttachmentHashMismatch, hash, strconv.Itoa(sha1.Size)+" bytes long")
		return
	}
	if err != nil {
		// The data is valid base64, so this platform refuses SHA-1 (FIPS 140-only mode).
		r.result.AddWarningWithID(issue.DiagTypeAttachmentHashNotChecked, map[string]any{"reason": err.Error()},
			elementvalues.ItemPath(child, cv, r.path()))
		return
	}
	if length == sha1.Size && sameBytes(hash, sum[:]) {
		return
	}
	report(issue.DiagTypeAttachmentHashMismatch, hash, "'"+base64.StdEncoding.EncodeToString(sum[:])+"'")
}

// sizeDiffers reports whether size, the stated number of bytes, is an integer other than n, and its text. It
// is a JSON number in R4 and R4B (unsignedInt), in the Go type its decoder chose, and a string in R5
// (integer64). Anything that is not an integer is left to the format and JSON type errors.
func sizeDiffers(size any, n int64) (string, bool) {
	switch v := size.(type) {
	case float64:
		return floatDiffers(v, n)
	case string:
		return v, isInteger(v) && !integerIs(v, n)
	case json.Number:
		text := v.String()
		if isInteger(text) {
			return text, !integerIs(text, n)
		}
		return text, decimalDiffers(text, n)
	}
	switch v := reflect.ValueOf(size); {
	case v.CanInt():
		return strconv.FormatInt(v.Int(), 10), v.Int() != n
	case v.CanUint():
		return strconv.FormatUint(v.Uint(), 10), v.Uint() != uint64(n) //nolint:gosec // n is a number of bytes
	case v.CanFloat():
		return floatDiffers(v.Float(), n)
	}
	return "", false
}

// floatDiffers reports whether f is an integer other than n, and its text. They are compared as floats:
// converting one beyond int64 is not defined, and n is far below 2^53.
func floatDiffers(f float64, n int64) (string, bool) {
	if f != math.Trunc(f) || math.IsInf(f, 0) || f == float64(n) {
		return "", false
	}
	return strconv.FormatFloat(f, 'f', -1, 64), true
}

// decimalDiffers reports whether s, a JSON number with a fraction or an exponent, is an integer other than n:
// 1.0 and 1e0 are 1, and 1e309 is an integer. It is read exactly, as a float64 may round it to another
// number or to infinity.
func decimalDiffers(s string, n int64) bool {
	mantissa, exponent := s, ""
	if i := strings.IndexAny(s, "eE"); i >= 0 {
		mantissa, exponent = s[:i], s[i+1:]
	}
	whole, fraction, _ := strings.Cut(strings.TrimLeft(mantissa, "+-"), ".")
	digits := whole + fraction
	if !isInteger(digits) || exponent != "" && !isInteger(exponent) {
		return false // not a number: a type error
	}
	significant := strings.TrimRight(digits, "0")
	zeros := len(digits) - len(significant) - len(fraction) // the zeros after them, once the exponent is added
	significant = strings.TrimLeft(significant, "0")
	if significant == "" {
		return n != 0
	}
	if exponent != "" {
		e, err := strconv.Atoi(exponent)
		if err != nil { // beyond any text's length: its sign decides
			return exponent[0] != '-'
		}
		if e > math.MaxInt-len(s) {
			return true
		}
		zeros += e
	}
	if zeros < 0 {
		return false // it has a fraction
	}
	if s[0] == '-' || len(significant)+zeros > len("9223372036854775807") {
		return true
	}
	return !integerIs(significant+strings.Repeat("0", zeros), n)
}

// isInteger reports whether s is an optional sign followed by decimal digits.
func isInteger(s string) bool {
	if s != "" && (s[0] == '+' || s[0] == '-') {
		s = s[1:]
	}
	return s != "" && strings.Trim(s, "0123456789") == ""
}

// integerIs reports whether s, an integer of any length, is n, which is not negative. It does not copy s.
func integerIs(s string, n int64) bool {
	digits := strings.TrimLeft(strings.TrimLeft(s, "+-"), "0")
	if digits == "" {
		return n == 0
	}
	if s[0] == '-' || len(digits) > len("9223372036854775807") {
		return false
	}
	stated, err := strconv.ParseUint(digits, 10, 64) // 19 digits always fit
	return err == nil && stated == uint64(n)         //nolint:gosec // n is a number of bytes
}

// sameBytes reports whether text, valid base64, stands for want. Bytes are compared, not texts: two texts
// that differ in whitespace or in trailing bits stand for the same digest.
func sameBytes(text string, want []byte) bool {
	// The only spaces a valid text has are those Fields splits on.
	got, err := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(text), ""))
	return err == nil && bytes.Equal(got, want)
}

// truncate shortens a stated text for a message, as the format errors of primitives do.
func truncate(s string) string {
	if len(s) > 50 {
		return s[:47] + "..."
	}
	return s
}
