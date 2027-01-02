package uri

import "testing"

func TestScheme(t *testing.T) {
	// RFC 3986 §3.1: scheme = ALPHA *( ALPHA / DIGIT / "+" / "-" / "." ), and §3: what follows ":" may be empty.
	for _, c := range []struct {
		in, scheme, rest string
		ok               bool
	}{
		{"http://a", "http", "//a", true},
		{"HTTP://a", "HTTP", "//a", true},
		{"ms-app:x", "ms-app", "x", true},
		{"a+b.c-1:x", "a+b.c-1", "x", true},
		{"C:/x", "C", "/x", true},
		{"mailto:", "mailto", "", true},
		{"urn:uuid:x", "urn", "uuid:x", true},
		{"", "", "", false},
		{":x", "", "", false},
		{"1x:y", "", "", false},
		{"+x:y", "", "", false},
		{"my_app:x", "", "", false},
		{"x y:z", "", "", false},
		{"é:x", "", "", false},
		{"#c1", "", "", false},
		{"c1", "", "", false},
		{"/c1", "", "", false},
		{"//h/c1", "", "", false},
		{"CodeSystem/a:b", "", "", false},
		{"?x=http://a", "", "", false},
	} {
		scheme, rest, ok := Scheme(c.in)
		if scheme != c.scheme || rest != c.rest || ok != c.ok {
			t.Errorf("Scheme(%q) = %q, %q, %v; want %q, %q, %v", c.in, scheme, rest, ok, c.scheme, c.rest, c.ok)
		}
		if got := HasScheme(c.in); got != c.ok {
			t.Errorf("HasScheme(%q) = %v, want %v", c.in, got, c.ok)
		}
	}
}
