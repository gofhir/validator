// Package base64text reads a base64 text (RFC 4648 §4), which base64Binary cites in every release
// (datatypes.html#base64Binary): how many bytes it stands for and their SHA-1, without holding them.
//
// A text is valid when, ignoring whitespace, it uses the standard alphabet, has "=" only as its last one
// or two characters and has a length that is a multiple of four. The empty text is valid. Non-zero
// trailing bits are accepted (§3.5 lets a decoder reject them, it does not ask to).
package base64text

import (
	"crypto/sha1" //nolint:gosec // Attachment.hash is defined as a SHA-1 (datatypes.html#Attachment)
	"encoding/base64"
	"errors"
	"fmt"
)

// ErrNotBase64 is the error of SHA1 for a text that is not valid base64.
var ErrNotBase64 = errors.New("the text is not valid base64")

// The class of a byte. Those of the alphabet are zero, so a run of them is told by OR-ing their classes.
const (
	letter uint8 = iota
	space
	pad
	other
)

// classes holds the class of every byte. Whitespace is what \s matches in the published regex, as this
// library compiles it.
var classes = func() (t [256]uint8) {
	for i := range t {
		t[i] = other
	}
	for _, c := range []byte("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/") {
		t[c] = letter
	}
	for _, c := range []byte("\t\n\f\r ") {
		t[c] = space
	}
	t['='] = pad
	return t
}()

// Size returns the number of bytes s stands for, and whether s is valid base64. It does not decode s.
func Size(s string) (int64, bool) {
	var letters, pads int64
	for i := 0; i < len(s); i++ {
		// Eight letters at a time: these texts run to megabytes.
		for pads == 0 && i+8 <= len(s) {
			b := s[i : i+8]
			if classes[b[0]]|classes[b[1]]|classes[b[2]]|classes[b[3]]|
				classes[b[4]]|classes[b[5]]|classes[b[6]]|classes[b[7]] != letter {
				break
			}
			letters += 8
			i += 8
		}
		if i == len(s) {
			break
		}
		switch classes[s[i]] {
		case letter:
			if pads > 0 {
				return 0, false
			}
			letters++
		case pad:
			pads++
		case other:
			return 0, false
		}
	}
	if pads > 2 || (letters+pads)%4 != 0 {
		return 0, false
	}
	return (letters+pads)/4*3 - pads, true
}

// SHA1 returns the SHA-1 of the bytes s stands for. It decodes s by blocks into a fixed buffer, so the
// memory it uses does not grow with s. The error is ErrNotBase64, or that of the standard library where it
// refuses SHA-1 (GODEBUG=fips140=only).
func SHA1(s string) ([sha1.Size]byte, error) {
	var sum [sha1.Size]byte
	if _, ok := Size(s); !ok {
		return sum, ErrNotBase64
	}
	var text [4096]byte // a multiple of four: a block never splits a group
	var content [len(text) / 4 * 3]byte
	h := sha1.New() //nolint:gosec // as above
	n := 0
	decode := func() error {
		m, err := base64.StdEncoding.Decode(content[:], text[:n])
		if err != nil {
			return fmt.Errorf("%w: %w", ErrNotBase64, err)
		}
		n = 0
		// Written even when empty: where SHA-1 is refused, Write says so and Sum panics.
		_, err = h.Write(content[:m])
		return err
	}
	for i := 0; i < len(s); i++ {
		if classes[s[i]] == space {
			continue
		}
		text[n] = s[i]
		n++
		if n == len(text) {
			if err := decode(); err != nil {
				return sum, err
			}
		}
	}
	if err := decode(); err != nil {
		return sum, err
	}
	copy(sum[:], h.Sum(nil))
	return sum, nil
}
