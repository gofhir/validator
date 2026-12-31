# ADR-005: la propiedad `resourceType` del formato JSON define qué objeto es un recurso

## Estado

Aceptado (27-11-2026), con el plan [docs/plans/2026-11-27-numeric-resource-type.md](../plans/2026-11-27-numeric-resource-type.md)
(grupo 13 de la puerta de adopción de mhd). Lo verifican:
- `TestResourceTypeJSONType` (`pkg/validator/resource_type_json_test.go`): 36 casos de
  `pkg/validator/testdata/resource_type_json/` (número entero y decimal, objeto, arreglo, booleano, `null`, vacío,
  desconocido y ausente, en la raíz, una entry, un contenido y un `Parameters.parameter.resource`) en 4.0.1, 4.3.0 y
  5.0.0, contra los textos de HL7 7.0.4 de `expected.json`;
- `TestBrokenResourceTypeNeverAbortsAScopeQuery`, `TestResolveScopedBrokenTarget` y
  `TestScopeOfNonResourceKeepsTheCallersScope` (`pkg/validator/resource_type_scope_test.go`): ningún camino que pide un
  Scope aborta con «internal error» por un destino roto;
- `TestResolveOfANonResourceIsNotAFailure` (`internal/scopeindex/scopeindex_test.go`);
- la guarda `TestResourceTypeKeyNeverHasAResourceBelow` y su prueba `TestResourceTypeGuardSeesAResourceBelow`
  (`pkg/registry/resource_type_guard_test.go`), sobre los core R4, R4B y R5.

## Contexto

Ni el nombre de la propiedad `resourceType` ni la regla «este objeto JSON es un recurso» están en un
`StructureDefinition`: están en la prosa del formato JSON. R4, R4B y R5, json.html#resources: un recurso se representa
como un objeto JSON con la propiedad `resourceType`, cuyo valor es el nombre del tipo.

El validador tenía dos definiciones de «es un recurso»:
- `internal/scopeindex` indexaba un mapa solo si su `resourceType` era un string;
- `slicematch` (`valueScope`, `walker.within`) pedía el Scope de todo mapa que tuviera la clave, fuera del tipo que
  fuera.

Con `"resourceType": 42`, el segundo pedía un Scope que el primero no tenía, y la validación entera terminaba en
`internal error: the position index holds no scope for resource`. HL7 7.0.4 informa en ese caso «The JSON element
'resourceType' has the wrong JSON type: Number» (`Object`, `Array`, `Boolean`, `Null`), y sigue.

## Decisión

- **Un objeto JSON es un recurso si su `resourceType` es un string** (`slicematch.IsResource`). Es la única definición
  sintáctica; el índice de posiciones y quien le pide un Scope la comparten. Que el nombre sea o no un tipo conocido
  es otra pregunta (`STRUCTURE_UNKNOWN_RESOURCE`).
- **`scopeindex.Resolve` de algo que no es un recurso es `ok=false` sin registrar un fallo.** `MissingError` queda para
  un recurso sintáctico que el índice no tiene, que sí es un defecto del validador. `ScopeOf` devuelve entonces el Scope
  de quien preguntó, y `ResolveScoped` no resuelve: una referencia a algo que no es un recurso no tiene destino
  (`#id`, `urn:uuid` y `fullUrl` absoluto).
- **`resourceType` presente y que no es un string** se informa con `STRUCTURE_RESOURCE_TYPE_WRONG_JSON_TYPE`, con el
  texto de HL7 y el nombre del tipo JSON (`Number`, `Object`, `Array`, `Boolean`, `Null`), en la raíz y en los
  recursos anidados. Ausente, vacío o desconocido conserva su mensaje.
- **La sobre-indexación es inocua, y una guarda la fija.** Con una regla sintáctica el índice también toma por recurso
  un elemento con un hijo `resourceType` que no es un recurso (`ExampleScenario.instance` en R4 y R4B,
  `Subscription.filterBy` y `Consent.provision` en R5). Solo importaría si debajo hubiera un elemento de tipo
  `Resource`, que el índice dejaría sin indexar. La guarda recorre los snapshots core de las tres versiones y falla si
  eso ocurre; hoy no ocurre.

## Consecuencias

- Divergencias con HL7 que quedan registradas: la propiedad ausente (HL7: «Unable to find resourceType property»), vacía
  y desconocida conservan el texto de gofhir; la severidad es `error` y no `fatal`.
- Fuera de este ADR, para el incremento del recurso inválido: `bdl-5` en una entry rota, que un valor sin recurso no se
  ajuste a un perfil de recurso ni calce en un discriminador `type`, y la decisión por posición en los consumidores
  (plan §2.6).
- Si una versión futura agrega un elemento con un hijo `resourceType` bajo el que haya un recurso, la guarda falla y
  este ADR se revisa.

## Consecuencia: el objeto que no es un recurso se quita (incremento 2a)

> Desde el incremento 2c, el objeto no se quita: lo reemplaza un nodo vacío (ver la última sección). Lo demás de
> esta sección sigue vigente.

Un objeto en una posición de tipo `Resource` (`contained`, `Bundle.entry.resource`, `Parameters.parameter.resource`,
`Bundle.entry.response.outcome`) cuyo `resourceType` falta, no es un string, es `""` o no nombra un tipo que el
registro conozca, se informa una vez, en su ruta escrita, y **se quita** (`structural.Normalize`): ninguna fase lo lee,
no cuenta para FHIRPath, no calza en un slice y no se validan sus hijos (json.html#resources dice que no es un recurso;
que ninguna fase lo lea es la lectura de HL7 7.0.4, medida en R4, R4B y R5).

Desde el 30-12-2026 ([plan](../plans/2026-12-30-resource-type-lookup.md)), «nombra un tipo» quiere decir «nombra un
tipo que un recurso puede tener» (`Registry.ResourceDefinition`): `kind: resource` y no abstracto. `HumanName`,
`Resource` y `DomainResource` ya no son nombres que no se quitan. Las dos frases que lo rigen (R4, R4B y R5):
json.html, «A resource is a JSON object with a property resourceType which informs the parser which resource type this
is»; `StructureDefinition.abstract`, «For Resources and Data types, abstract types will never be exchanged between
systems». Un nombre que no es de un tipo de recurso (el de un perfil o un tipo de dato incluidos) da
`STRUCTURE_UNKNOWN_RESOURCE`; uno abstracto, `STRUCTURE_ABSTRACT_RESOURCE`. HL7 acepta los abstractos y los tipos de
dato: es una diferencia deliberada.

HL7 deja un nodo vacío en su lugar, así que los ítems que siguen **conservan el índice escrito** en las rutas de salida
(`org-1` en `contained[1]`), a diferencia de un valor mal escrito, que se quita y renumera. La edición es distinta
(`edits.dropResource`) y solo ella cambia la ruta de salida (`Normalized.WrittenResources`). Un objeto suelto y roto
donde va el arreglo se quita entero. Si las ediciones no se pueden aplicar, los datos quedan como se escribieron y la
fase estructural lo informa, una sola vez. Pruebas: `pkg/validator/invalid_resource_test.go` y `pkg/structural`
(`TestNormalizeDropsNonResources`).

## Consecuencia: la entry rota sigue siendo un destino de referencia (incremento 2b)

Quitar el objeto no quita la entry. Una entry de un Bundle cuyo recurso no es un recurso (quitado por `Normalize`, o
que sigue escrito y no lo es, como `{}`) **sigue siendo un destino de referencia** (bundle.html#references), y lo ven
igual todos los consumidores: la fase de referencias, `resolve()` de FHIRPath, el slicing y la conformidad del
destino.

- **El destino.** Es un nodo vacío, propio de cada entry, del tipo que declara su posición (el `type.code` del
  `ElementDefinition`, `Resource` para `Bundle.entry.resource`).
- **Con un `targetProfile` de tipos restringidos,** el destino no calza: `REFERENCE_INVALID_TARGET` («'Resource'»,
  `Reference_REF_BadTargetType` en HL7). Con `Reference(Any)` o el `Resource` del core, no se informa nada.
- **Contra un perfil derivado de `Resource`,** el nodo vacío se comprueba (cardinalidad e invariantes).
- **`Not_Local` no se informa,** porque la entry está. Por lo mismo, la agregación `bundled` se cumple.
- **Con un `fullUrl` duplicado,** cuenta como una coincidencia más.
- **En un Bundle anidado,** la búsqueda no sigue en el externo.

Para HL7 7.0.4 es lo mismo en R4, R4B y R5. Qué entry es rota lo decide `bundleref.Classifier`, con el registro de lo
quitado (`Normalized.LostResource`) y el predicado `registry.IsResource`. La API directa de `pkg/reference` usa el
mismo predicado. Pruebas: `pkg/validator/invalid_resource_2b_test.go`, `invalid_resource_2b_cache_test.go` e
`invalid_resource_2b_conformance_test.go`, e `internal/bundleref`.

## Consecuencia: la posición del recurso roto queda ocupada por un nodo vacío (incremento 2c)

Plan: [docs/plans/2026-11-29-invalid-resource-2c.md](../plans/2026-11-29-invalid-resource-2c.md). `structural.Normalize`
ya no quita el objeto que no es un recurso: lo reemplaza, en cualquier posición de recurso (se repita o no), por un
**nodo vacío propio**, registrado por identidad (`Normalized.Placeholder`). Es lo que hace HL7 7.0.4 en R4, R4B y R5,
medido en `docs/plans/evidence/2026-11-29-invalid-resource-2c/`:

- **La cardinalidad lo cuenta** («found 2» con un válido al lado; `Bundle.entry.resource min 1` se cumple). Lo que el
  perfil declara bajo la posición (`contained.id min 1`) se cuenta en cada recurso que tiene, el nodo incluido («found 0»).
- **El slicing lo evalúa** como un recurso vacío del tipo que declara la posición en la definición base (no el de la
  rebanada que la restringe): calza en una rebanada de tipo `Resource` y no en una de un tipo concreto ni de un perfil
  de otro tipo (`conformer.check`).
- **FHIRPath lo ve sin valor:** `count()` lo cuenta, y `exists()` y `empty()` no (como `holdsAValue` de HL7).
- **Ninguna otra fase lo lee:** la fase estructural lo salta (`ValidateDataSkipping`), porque ya se informó al
  normalizar. Un `{}` escrito en la fuente no es un nodo de `Normalize` y conserva sus diagnósticos.
- Un reemplazo no es un borrado: los ítems que siguen no cambian de índice, y `WrittenResources` ya no resta nada por él.

**Contenidos huérfanos (`dom-3`).** La `dom-3` de R4 se corrige con la de R4B (errata por expresión, `pkg/registry/errata.go`):
un contenido sin `id` que nada refiere es huérfano, y un `uri` `'#'` refiere al contenedor. La de R5 (y la de R6
`6.0.0-snapshot1`) repite la forma de R4 y no tiene una publicación posterior que la corrija: pérdida conocida,
reportada a HL7 (borrador A). El huérfano se informa como `dom-3` en el contenedor, donde la especificación pone la
invariante; HL7 lo informa en cada contenido.

**Diferencias deliberadas con HL7 7.0.4:**
- `Resource_RES_ID_Missing` en los contenidos: ninguna sección exige un `id`, y el ejemplo de references.html#contained
  (R4 y R5) tiene un contenido sin `id` que refiere al contenedor con `#` (borrador B).
- `CONTAINED_ORPHAN_DOM3` y `RES_ID_Missing` del nodo vacío: no es un recurso.
- `Validation_VAL_Profile_NotAllowed` sobre los elementos del contenido que `Resource` no tiene, cuando el perfil
  despliega hijos bajo `contained`: un contenido se valida contra su propio tipo (borrador C).

Pruebas: `pkg/validator/invalid_resource_2c_test.go` (145 casos por versión contra HL7, la pérdida de R5 y la
diferencia de `NotAllowed`), `pkg/registry/errata_dom3_test.go` y `pkg/structural/invalid_resource_test.go`.
