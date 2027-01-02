// Package uri holds the syntax of URIs (RFC 3986) that more than one phase reads.
package uri

import "strings"

// Scheme splits s at the ":" that ends its scheme (RFC 3986 §3.1: ALPHA *( ALPHA / DIGIT / "+" / "-" / "." )). What
// follows it, rest, may be empty (§3, path-empty). Where s starts with no scheme, a relative reference, ok is false.
func Scheme(s string) (scheme, rest string, ok bool) {
	scheme, rest, ok = strings.Cut(s, ":")
	if !ok || scheme == "" {
		return "", "", false
	}
	for i := range len(scheme) {
		c := scheme[i]
		switch {
		case 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z':
		case i > 0 && ('0' <= c && c <= '9' || c == '+' || c == '-' || c == '.'):
		default:
			return "", "", false
		}
	}
	return scheme, rest, true
}

// HasScheme reports whether s starts with a scheme and ":", as an absolute URI does.
func HasScheme(s string) bool {
	_, _, ok := Scheme(s)
	return ok
}
