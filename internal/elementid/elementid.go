// Package elementid reads the ids of ElementDefinitions (elementdefinition.html#id).
package elementid

import "strings"

// UnderSlice reports whether id, an element's, is under a slice (":name"): the element is a child of the slice, not
// of the element the slice divides, which shares its path. A slice itself is not under it.
func UnderSlice(id string) bool {
	dot := strings.LastIndexByte(id, '.')
	return dot >= 0 && strings.Contains(id[:dot], ":")
}
