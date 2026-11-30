# Borradores de reporte del incremento 2c

Los publica el usuario, después de buscar duplicados. Evidencia en `../tests/` (casos, salidas de HL7 7.0.4 y
`expected.json`).

## A. Especificación (Jira de HL7): `dom-3` de R5 y R6, y recursos canónicos de R5 sin `dom-*`

**Resumen:** la invariante `dom-3` de R5 (5.0.0) y de R6 (6.0.0-snapshot1) perdió dos correcciones que R4B (4.3.0) le hizo a la de R4.

**Detalle:**
1. Sin `id.exists()`, en un contenido sin `id` la expresión `'#'+id` es vacía, y la prueba entera da vacío en vez de falso. Un contenido huérfano sin `id` pasa.
2. La última rama repite `as(canonical) = '#'` donde va `as(uri) = '#'`, así que un `uri` igual a `'#'` no cuenta como referencia al contenedor.

**Además:** en el snapshot de R5 hay 36 recursos canónicos sin ninguna invariante `dom-*`, entre ellos Questionnaire, ValueSet, CodeSystem, PlanDefinition, StructureDefinition y Library. R6 6.0.0-snapshot1 hace lo mismo. En R4 y R4B no falta ninguna.

**Reproducción:**
- `hl7.fhir.r5.core#5.0.0`, `StructureDefinition-DomainResource.json`, `dom-3`;
- para el segundo punto, `StructureDefinition-Questionnaire.json`, cuyo snapshot no trae ninguna `dom-*`.

**Esperado:** la expresión de R4B, y las `dom-*` en todos los `DomainResource`, como dice references.html#contained.

## B. Validador de HL7 (`hapifhir/org.hl7.fhir.core`): `Resource_RES_ID_Missing` en un contenido

**Resumen:** en 7.0.4, `InstanceValidator` exige `id` a todo contenido (`idstatus` REQUIRED, línea 8850), y da `Resource_RES_ID_Missing`.

**Problema:** el ejemplo de references.html#contained (R4 y R5) es una Provenance contenida sin `id`, que refiere a su contenedor con `#` («no id necessary (though still allowed)»). Según la especificación, no hay error.

**Reproducción:** `tests/cases/v-noid*.json`, `v-sibling-cycle.json` y `v-id-uri-to-container.json`.

**Propuesta:** no exigir `id` a un contenido que refiere al contenedor con `#`.

## C. Validador de HL7: `Validation_VAL_Profile_NotAllowed` sobre los elementos de un contenido

**Resumen:** cuando un perfil de Patient restringe un hijo de `contained`, por ejemplo `Patient.contained.id` con `min 1`, 7.0.4 valida el contenido contra los hijos de `Resource` que despliega el perfil. Entonces declara no permitidos los elementos del tipo concreto: el `name` de una Organization, o el `code`, el `status` y el `subject` de una Observation. Pasa en R4, R4B y R5.

**Esperado:** un contenido se valida contra la definición de su propio tipo, porque el tipo `Resource` admite cualquier recurso (references.html#contained y elementdefinition.html#type). Los elementos de ese tipo están permitidos.

**Reproducción:** `tests/cases/p-idmin-valid.json` y `p-idmin-noid.json`, con el perfil `profiles/ir2c-idmin.json`.
