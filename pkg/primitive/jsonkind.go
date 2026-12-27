package primitive

import (
	"context"
	"regexp"

	"github.com/gofhir/validator/v2/pkg/registry"
)

// Tipos JSON de un primitivo FHIR (ADR-006).
const (
	KindBoolean = "boolean"
	KindNumber  = "number"
	KindString  = "string"
)

// JSONKind es el tipo JSON que json.html pide para el valor del primitivo typeName (R4 §2.6.2, R4B, R5 §2.1.6.4):
// KindBoolean para boolean; KindNumber para integer, decimal, positiveInt y unsignedInt; KindString para todo otro
// primitivo, integer64 de R5 incluido. Si typeName no es un primitivo, ok es falso. Las definiciones no traen este
// dato ni lo da el tipo FHIRPath (ADR-006): esta es la única tabla, y la usan structural.Normalize y la fase de
// primitivos.
func JSONKind(typeName string) (kind string, ok bool) {
	switch typeName {
	case "boolean":
		return KindBoolean, true
	case typeInteger, typeDecimal, typePositiveInt, typeUnsignedInt:
		return KindNumber, true
	case "base64Binary", "canonical", "code", "date", "dateTime", "id", "instant", "integer64", "markdown", "oid",
		"string", "time", "uri", "url", "uuid", "xhtml":
		return KindString, true
	}
	return "", false
}

// FHIRTypeOf es el tipo FHIR que declara t: el código, o, si es un tipo de FHIRPath (el `id` de un recurso),
// el de la extensión structuredefinition-fhir-type.
func FHIRTypeOf(t *registry.Type) string {
	return registry.FHIRTypeOf(t)
}

// FormatRegex es la expresión regular, anclada, del texto del valor del primitivo typeName, tomada de la extensión
// `regex` de su definición, o nil si no tiene. Compila cada vez: quien la usa mucho la guarda.
func FormatRegex(reg *registry.Registry, typeName string) *regexp.Regexp {
	element := valueElement(reg.GetByType(typeName))
	if element == nil {
		return nil
	}
	return compileFormat(element)
}

// compileFormat compila la regex que declara value, el elemento del valor de un primitivo, o da nil si no hay o no
// compila.
func compileFormat(value *registry.ElementDefinition) *regexp.Regexp {
	pattern := extractRegex(value)
	if pattern == "" {
		return nil
	}
	// Un grupo sin captura: las alternancias (|) quedan completamente ancladas.
	compiled, err := regexp.Compile("^(?:" + pattern + ")$")
	if err != nil {
		return nil
	}
	return compiled
}

// Coercions dice qué posiciones de la instancia validada Normalize dejó coaccionadas al tipo JSON de su primitivo
// (structural.Normalized.Coerced): un valor con el tipo JSON equivocado ya se informó allí, una vez.
type Coercions interface {
	// Coerced dice si el valor de key en parent, un objeto de la instancia ya editada, en el índice index de su
	// arreglo (-1 si el elemento no es un arreglo), es uno que Normalize coaccionó.
	Coerced(parent map[string]any, key string, index int) bool
}

type coercionsKey struct{}

// WithCoercions devuelve un contexto que lleva c a la fase de primitivos (ValidateDataContext).
func WithCoercions(ctx context.Context, c Coercions) context.Context {
	return context.WithValue(ctx, coercionsKey{}, c)
}

func coercionsIn(ctx context.Context) Coercions {
	c, _ := ctx.Value(coercionsKey{}).(Coercions)
	return c
}
