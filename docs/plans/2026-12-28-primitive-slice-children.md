# #276: los hijos de un slice ocultan errores de formato de los demás

## Problema

Un snapshot divide un elemento recursivo (`Questionnaire.item.item`, cuyo contenido es una `contentReference`) y lista solo
algunos hijos del slice. `pkg/primitive` indexa por ruta, y el slice comparte la del elemento que divide:

1. los hijos del slice contaban como hijos de todo ítem, así que no se seguía la `contentReference`;
2. el slice reemplazaba al elemento dividido, así que se perdía la propia `contentReference`. También sin hijos listados.

El issue solo nombra la primera causa; con ese cambio solo, el error sigue sin informarse. Los `value[x]` no se afectan: se
resuelven con los tipos de la definición base. Con un diferencial, el snapshot que se genera trae todos los hijos y no falla.

## Cambio

El índice de `pkg/primitive` sigue las dos reglas que `pkg/structural` ya tenía (#274): el primer elemento de cada ruta es el
suyo, y lo que está bajo un slice no es hijo del elemento dividido. La segunda regla la comparten en `internal/elementid`.

Fuera de alcance: HL7 informa además «not allowed by the profile» en los elementos de un ítem del slice que su snapshot no
lista; gofhir no (fase estructural, anterior a este cambio).

## Comprobación

- **HL7 7.0.10**, R4, R4B y R5, 25 casos por versión ([evidence](evidence/2026-12-28-primitive-slice-children), `gen.py` y
  `show.py`): los errores de formato de los 14 casos de `item.item` coinciden.
- `TestSliceChildrenAreNotItsSiblings` falla en `061edf8c`, y falla también con cada uno de los dos cambios por separado.
- Mutaciones sobre el código final: mueren 11 de 11.

## Code review (Codex, 28-12-2026)

**Ronda 1: converge.** Ningún hallazgo medio o mayor confirmado; dos bajos, corregidos.

1. **Medio, rechazado con HL7.** En un modelo lógico, un `1.5` en una `contentReference` a un entero ya no se informa si el
   elemento tiene un slice. Antes se informaba solo con el slice, porque este reemplazaba al elemento. HL7 7.0.10 no lo
   informa ni con slice ni sin él, en las tres versiones (`model.py`, `hl7-model-*.txt`), y `Validate` no admite modelos
   lógicos («Unknown resourceType»). Queda para cuando se admitan.
2. **Bajo, corregido.** Un `value[x]` sin id seguido de un slice con id (snapshot que incumple `sdf-16`) perdía un error. La
   regla de los `value[x]` queda como estaba en `main`: no hacía falta cambiarla.
3. **Bajo, corregido.** El test usaba un slice que no se repite y sin el valor fijo de su `linkId`, y miraba solo la ruta.
   Ahora coincide con lo medido y comprueba también el tipo de issue. `TestSliceIndexKeepsTheOtherElements` y
   `TestUnderSlice` cubren las mutaciones que sobrevivían.
