package primitive

import (
	"github.com/gofhir/validator/v2/internal/base64text"
	"github.com/gofhir/validator/v2/pkg/registry"
)

// A base64Binary is "base64 encoded (RFC 4648)" (datatypes.html), and the regex R4 and R4B publish for it
// admits "=" anywhere, though padding only completes the last group. Which types this binds is read from
// the FHIR type their value element declares (structuredefinition-fhir-type).

// paddingKind is what the declared type of a primitive's value asks of its padding.
type paddingKind int

const (
	noPadding     paddingKind = iota
	base64Padding             // base64Binary: RFC 4648 §4
)

// paddingKindOf reads the kind of a primitive type from its value element.
func paddingKindOf(value *registry.ElementDefinition) paddingKind {
	for i := range value.Type {
		if registry.DeclaredFHIRType(&value.Type[i]) == "base64Binary" {
			return base64Padding
		}
	}
	return noPadding
}

// accepts reports whether value, a text the type's regex does not reject, is valid for its kind.
func (k paddingKind) accepts(value string) bool {
	if k != base64Padding {
		return true
	}
	_, ok := base64text.Size(value)
	return ok
}
