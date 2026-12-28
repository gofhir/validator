// Package valueformat reads what the definition of a primitive type says of the text of its value.
package valueformat

import (
	"regexp"

	"github.com/gofhir/validator/v2/pkg/registry"
)

// Element returns the value element of the primitive type sd, `<type>.value`, or nil when sd
// is no primitive type or its snapshot is not available yet. It never generates the snapshot, which
// another goroutine may be doing: Tree looks for it under its lock, and an empty tree with no
// issues is one with no snapshot. Once there, a snapshot is not replaced, so it can be read. The
// element is looked for by path, as a definition may lack the ids the tree is built from.
func Element(sd *registry.StructureDefinition) *registry.ElementDefinition {
	if sd == nil || sd.Kind != registry.KindPrimitiveType {
		return nil
	}
	if tree := sd.Tree(); tree.Root() == nil && len(tree.Issues()) == 0 {
		return nil
	}
	elements := sd.Snapshot.Element
	valuePath := elements[0].Path + ".value"
	for i := range elements {
		if elements[i].Path == valuePath {
			return &elements[i]
		}
	}
	return nil
}

// pattern extracts the regex pattern from the value element of a primitive type.
func pattern(value *registry.ElementDefinition) string {
	for _, t := range value.Type {
		for _, ext := range t.Extension {
			if ext.URL == "http://hl7.org/fhir/StructureDefinition/regex" {
				return ext.ValueString
			}
		}
	}
	return ""
}

// Regex compiles, anchored, the regex that value, the value element of a primitive, declares. It is nil when it declares
// none, or one that does not compile.
func Regex(value *registry.ElementDefinition) *regexp.Regexp {
	source := pattern(value)
	if source == "" {
		return nil
	}
	// A group with no capture: the alternatives (|) are anchored whole.
	compiled, err := regexp.Compile("^(?:" + source + ")$")
	if err != nil {
		return nil
	}
	return compiled
}
