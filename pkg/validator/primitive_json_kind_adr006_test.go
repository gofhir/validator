package validator

import (
	"slices"
	"testing"

	"github.com/gofhir/validator/v2/pkg/primitive"
	"github.com/gofhir/validator/v2/pkg/registry"
)

// NOTA: la etiqueta de compilación `adr006` existe solo hasta el paso 6 del plan: este archivo referencia
// primitive.JSONKind, que todavía no existe, y por eso no compila sin ella (así el resto del paquete compila y
// corre). El paso 6 implementa JSONKind y QUITA la etiqueta. Hasta entonces: go test -tags adr006 ./pkg/validator/
// -run ADR006 falla al compilar (rojo).
//
// ADR-006 (plan 2026-12-07-primitive-wrong-json-type §6): el tipo JSON de cada primitivo no está en las definiciones
// (ElementDefinition.type del `value` solo lleva structuredefinition-fhir-type y regex) ni lo da el tipo FHIRPath
// (positiveInt es System.String y va como número; integer64 de R5 es System.Integer y va como string). La regla sale
// de json.html (R4 §2.6.2, R4B y R5 §2.1.6.4): boolean es un booleano; integer, decimal, positiveInt y unsignedInt
// son números; todo otro primitivo, integer64 incluido, es un string.
//
// La firma que la implementación debe dar: primitive.JSONKind(typeName string) (kind string, ok bool), con kind uno de
// "boolean", "number", "string", y ok falso para un nombre que no es un primitivo.

// adr006Kind es la tabla de json.html, escrita aquí y no tomada del código.
func adr006Kind(typeName string) string {
	switch typeName {
	case "boolean":
		return "boolean"
	case "integer", "decimal", "positiveInt", "unsignedInt":
		return "number"
	default:
		return "string"
	}
}

// Los primitivos que cada versión define (plan §6: 20 en R4 y R4B, 21 en R5 con integer64).
var adr006Primitives = map[string]int{"4.0.1": 20, "4.3.0": 20, "5.0.0": 21}

func TestADR006JSONKindCoversEveryPrimitiveOfTheCorePackage(t *testing.T) {
	for _, version := range crVersions {
		t.Run(version, func(t *testing.T) {
			reg := crValidator(t, version).Registry()
			var found []string
			for _, name := range reg.AllTypes() {
				sd := reg.GetByType(name)
				if sd == nil || sd.Kind != registry.KindPrimitiveType {
					continue
				}
				found = append(found, sd.Type)
				kind, ok := primitive.JSONKind(sd.Type)
				if !ok {
					t.Errorf("primitive %s: JSONKind does not cover it", sd.Type)
					continue
				}
				if want := adr006Kind(sd.Type); kind != want {
					t.Errorf("primitive %s: JSONKind = %q, want %q (json.html)", sd.Type, kind, want)
				}
			}
			slices.Sort(found)
			if len(found) != adr006Primitives[version] {
				t.Errorf("%d primitive types in %s (%q), want %d", len(found), version, found, adr006Primitives[version])
			}
			if version == "5.0.0" && !slices.Contains(found, "integer64") {
				t.Errorf("R5 must define integer64: %q", found)
			}
			// Lo que no es un primitivo no tiene tipo JSON de primitivo.
			for _, name := range []string{"HumanName", "Patient", "Extension", ""} {
				if kind, ok := primitive.JSONKind(name); ok {
					t.Errorf("JSONKind(%q) = %q, true; want false", name, kind)
				}
			}
		})
	}
}
