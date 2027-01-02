package primitive

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// A value shown in a diagnostic is cut at a character boundary: valid UTF-8 in, valid UTF-8 out.
func TestTruncateValue(t *testing.T) {
	a := strings.Repeat("a", 60)
	for _, tt := range []struct{ name, value, want string }{
		{"short", "a b", "a b"},
		{"50 bytes", a[:50], a[:50]},
		{"ASCII", a, a[:47] + "..."},
		{"two bytes across the cut", strings.Repeat("é", 25) + "\u00a0", strings.Repeat("é", 23) + "..."},
		{"two bytes ending at the cut", "a" + strings.Repeat("é", 25), "a" + strings.Repeat("é", 23) + "..."},
		{"four bytes across the cut", a[:45] + strings.Repeat("\U0001F600", 3), a[:45] + "..."},
	} {
		got := truncateValue(tt.value)
		if got != tt.want || !utf8.ValidString(got) {
			t.Errorf("%s: %q, want %q", tt.name, got, tt.want)
		}
	}
}
