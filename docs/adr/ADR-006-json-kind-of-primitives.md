# ADR-006: el tipo JSON de cada primitivo sale de json.html, en una sola tabla

## Estado

Aceptado (07-12-2026), con el plan [docs/plans/2026-12-07-primitive-wrong-json-type.md](../plans/2026-12-07-primitive-wrong-json-type.md)
(grupos 08, 09, 11 y parte del 03 de la puerta de adopción de mhd). Lo verifican:
- `TestADR006JSONKindCoversEveryPrimitiveOfTheCorePackage` (`pkg/validator/primitive_json_kind_adr006_test.go`): recorre
  los primitivos de los paquetes core de R4 (20), R4B (20) y R5 (21, con `integer64`) y falla si uno no está en la
  tabla o tiene otro tipo que el de json.html, o si un tipo que no es primitivo tiene tipo JSON;
- `TestPrimitiveWrongJSONType*` (`pkg/validator/primitive_wrong_json_type_test.go`) y
  `TestValidateSinglePrimitiveKeepsTheWrongJSONTypeError` (`pkg/primitive/single_primitive_wrong_type_test.go`).

## Contexto

Las definiciones no dicen con qué tipo JSON se escribe un primitivo. Medido en los 20 primitivos de R4 y R4B y los 21 de R5:
el `ElementDefinition.type` del `value` solo lleva `structuredefinition-fhir-type` y `regex`; ninguna extensión de tipo
JSON. El tipo FHIRPath tampoco sirve: `positiveInt` es `System.String` y va como número; `integer64` (R5) es
`System.Integer` y va como string. La regla está en la prosa del formato JSON: R4 json.html §2.6.2, R4B (igual) y R5
json.html §2.1.6.4: `boolean` es un booleano; `integer`, `decimal`, `positiveInt` y `unsignedInt` son números; todo otro
primitivo, `integer64` incluido, es un string.

## Decisión

- **`primitive.JSONKind(typeName)` es la única tabla** (`"boolean"`, `"number"`, `"string"`; `ok` falso para lo que no
  es un primitivo). La usan `structural.Normalize` y la fase de primitivos (`getExpectedJSONType`).
- **`Normalize` informa `TYPE_WRONG_JSON_TYPE` y coacciona** el valor al tipo que pide su primitivo, y lo marca
  (`Normalized.Coerced`, por padre, clave e índice): un número escrito donde va un string toma su literal de la fuente
  (`1.0` es `"1.0"`); un string de un tipo numérico cuyo texto cumple el `regex` del tipo y es un número JSON es ese
  número (`"1.50"` conserva su escala); si el `regex` lo acepta y no es JSON (`"+2"` en `integer` de R5) se escribe su
  forma canónica (`2`); `"true"`/`"false"` son booleanos; cualquier otro texto queda como string. La fase de primitivos
  no repite el error de tipo en una posición marcada y valida el formato del texto.
- Un borrado del mismo valor (su `_x` mal formado) prevalece sobre la coerción.
- `ValidateSinglePrimitive` no coacciona.

## Consecuencias

- Si una versión futura agrega un primitivo, la prueba de arriba falla y se agrega a la tabla.
