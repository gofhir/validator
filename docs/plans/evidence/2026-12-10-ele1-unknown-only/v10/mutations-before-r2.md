# Batería de mutaciones, ronda 2 (copia mut-r2)

Copia verde antes de empezar: `go test ./pkg/structural ./pkg/constraint ./pkg/primitive ./pkg/validator -count=1` → ok en los cuatro (≈57 s). Cada test que detecta se corrió también SIN mutación (todos pasan; resultado en `mr2/results.json`, claves `base:*`). Cada mutación se aplicó con un script (`mr2/run.py`), se restauró desde `.orig` y no queda ningún `.orig` ni archivo temporal en la copia. Comando por test: `go test <pkg> -run '<Test>' -count=1 -failfast -timeout 300s`; los fallos se verificaron como fallos de test (no de compilación).

**Resultado: 31 de 33 mutaciones detectadas** (M1–M21c + N1–N7b = 33 filas con N7a/N7b, más N7c extra). Sobreviven **M10** (detectable con una entrada distinta, ver abajo) y **N7a** (equivalente en la ruta pública; detectable en la ruta de vuelta atrás). Las ediciones se re-ubicaron por significado (las líneas se movieron).

| Mutación | Edición (archivo:línea actual, antes → después) | Test que detecta | Sin mutación pasa | Resultado |
|---|---|---|---|---|
| M1 | structural.go:126 `if !c.selecting \|\|` → `if true \|\| !c.selecting \|\|` | TestNormalizeRemovesUnknownProperties | sí | DETECTADA |
| M2 | normalize.go apply (~L768): bucle del gemelo exacto salta `on(exact)` si (parent,key) es desconocida anotada (helper `isUnk`) | TestNormalizeRemovesUnknownProperties | sí | DETECTADA |
| M3 | normalize.go apply (~L777): bucle del modelo salta `on(parsed)` si es desconocida anotada | TestNormalizeRemovesUnknownProperties | sí | DETECTADA |
| M4 | structural.go validateKey (~L368), clave conocida: añade `ctx.edits.unknown(data,key,len(result.Issues))` | TestNormalizeLegacyContentMethods | sí | DETECTADA |
| M5 | normalize.go:286 `removed {` → `removed && false {` | TestNormalizeRemovesUnknownProperties | sí | DETECTADA |
| M6 | normalize.go:286-287 `AddIssue(is)` duplicado | TestNormalizeRemovesUnknownProperties | sí | DETECTADA |
| M7 | normalize.go:286 `removed {` → `removed \|\| !applied {` | TestNormalizeUnknownRollsBackWhenTheTwinCannotBeEncoded | sí | DETECTADA |
| M8 | normalize.go:~258 tras `n.lost = ...`: `n.hadContent.add(u.parent)` por cada desconocida | TestNormalizeLegacyContentMethodsWithUnknowns | sí | DETECTADA |
| M9 | validator.go:1104 `if normalizedIn(ctx).RolledBack() {` → `if true {` | TestNoEditsDoNotRestoreTheContentJudgedFilter | sí | DETECTADA |
| M10 | tree.go:488-491 `if _, isResource := m[resourceTypeKey]; isResource {validateNested}; continue` → añade `else { v.walk(sd,node,cv.TypeCode,cv.Value,registry.PrimitiveValue{},valueRaw,extRaw,path,opts,result) }` | NINGUNO de los pedidos: TestEmptyResourcePositionHasNoEle1 pasa mutado; TestIdentifierSystemAbsoluteIsInAFamilyWithHL7 (el que la detectó antes) pasa mutado; los cuatro paquetes completos pasan mutados (`mr2/pk-M10.txt`) | sí | **SOBREVIVE** |
| M11 | structural.go:~320 tras `defer keys.Release()`: `slices.Reverse(keys.List)` | TestNormalizeRemovesUnknownProperties | sí | DETECTADA |
| M12 | normalize.go apply: bucle del modelo antes de `encodeTwin(root)` | TestNormalizeUnknownRollsBackWhenTheTwinCannotBeEncoded | sí | DETECTADA |
| M13 | normalize.go:~256: `n.lost = ctx.edits.lost` fuera de `if selecting {` | TestNormalizeLostResourceIsPublishedOnlyWhenTheEditsApply | sí | DETECTADA |
| M14 | structural.go:~135 reportUnknown `"element": key` → menor clave hermana | TestValidateUnknownElement | sí | DETECTADA |
| M15a | normalize.go apply: desconocida bajo ítem de arreglo `_x` omitida en el gemelo exacto | TestNormalizeUnknownUnderRepeatedPrimitiveShadow | sí | DETECTADA |
| M15b | ídem, omitida en el modelo | TestNormalizeUnknownUnderRepeatedPrimitiveShadow | sí | DETECTADA |
| M16 | tree.go:810 `opts.contentJudged != nil &&` → `false && opts.contentJudged != nil &&` | TestValidateOptionsContentJudgedFiltersEle1 | sí | DETECTADA |
| M17 | structural.go:60 `New()`: el primer registro recibido se usa para todo Validator posterior (var global) | TestNormalizeUnknownResolvesWithTheRegistryOfTheRelease | sí | DETECTADA |
| M18 | structural.go:126 `idx.sd == nil \|\| idx.sd.Snapshot == nil` → `c.rootIdx.sd == nil \|\| c.rootIdx.sd.Snapshot == nil` | TestNormalizeWithoutSnapshotNestedLevel | sí | DETECTADA |
| M19 | structural.go:129 retorno de removesUnknown `… .Pointer()` → `… .Pointer() \|\| true` | TestNormalizeKeepsResourceTypeInAResourcePosition | sí | DETECTADA |
| M20 | constraint.go:676 tras `AddErrorWithID`: si `c.Key=="ele-1"` severidad = Fatal | TestEle1UnknownOnlyManifest | sí | DETECTADA |
| M21a | ele1_unknown_only_manifest_test.go:~53 borra `probes-r1/primitive-unknown.json` de eoValueExtResiduals | TestEle1UnknownOnlyManifest | sí | DETECTADA |
| M21b | mismo archivo: añade residuo falso `probes-r1/bundle.json: Bundle.entry[1]` | TestEle1UnknownOnlyManifest | sí | DETECTADA |
| M21c | mismo archivo:~41 eoIndexResiduals deficit `given[0]` → `given[7]` | TestEle1UnknownOnlyManifest | sí | DETECTADA |
| N1 | structural.go validateContentReference: tras `elemDef, idx = target.def, target.idx` → `if elemDef.ContentReference != nil { return }` (un solo salto) | TestNormalizeContentReference* (content_reference_unknown_test.go) | sí | DETECTADA |
| N2 | structural.go validateContentReference: `if idx.parents[elemDef.Path] {` → `if false && idx.parents[…] {` | TestNormalizeContentReference* | sí | DETECTADA |
| N3 | structural.go validateContentReference: `if target.def == nil { return }` → recorre `validateElement(data, elemDef.Path, …, idx, …)` y luego return | TestNormalizeContentReference* | sí | DETECTADA |
| N4 | structural.go getOrBuildIndex: `if sd.Snapshot != nil { LoadOrStore }` → siempre guarda | TestNormalizeIndexCache* (index_cache_test.go) | sí | DETECTADA |
| N5 | structural.go getOrBuildIndex: `ok && idx.sd == sd {` → `ok {` | TestNormalizeIndexCache* | sí | DETECTADA |
| N6a | structural.go reportUnknown: `"element": key` → `key + "x"` | TestEle1UnknownOnlyManifest | sí | DETECTADA |
| N6b | structural.go reportUnknown: `"element": key` → menor clave hermana distinta | TestEle1UnknownOnlyManifest | sí | DETECTADA |
| N7a | structural.go reportUnknown: si `expression == "Observation.chainA"`, segundo `AddErrorWithID` idéntico | TestContentReferencePrimitivesProfiles pasa mutado; paquetes completos pasan mutados (`mr2/pk-N7a.txt`) | sí | **SOBREVIVE** |
| N7b | structural.go reportUnknown: si `expression == "Observation.chainA"`, issue extra en `Observation.chainA.flag` | TestContentReferencePrimitivesProfiles | sí | DETECTADA |
| N7c (extra) | reportUnknown duplica TODA desconocida (generaliza N7a) | paquetes: TestNormalizeUnknownRollsBackWhenTheTwinCannotBeEncoded, TestValidatorOutputIsMainsWhenTheTwinCannotBeEncoded, TestNullItemOfAComplexType, TestResourceElementsByDefinition (`mr2/pk-N7c.txt`); no la detectan TestContentReferencePrimitivesProfiles ni TestValidateUnknownElement | sí (paquetes verdes sin mutar: `mr2/pk-none.txt`) | DETECTADA |

## Sobrevivientes

### M10: NO es equivalente; la entrada que la detecta existe
El supuesto «equivalente para ele-1» solo vale para la raíz: Resource no declara ele-1 en su raíz, pero un objeto sin `resourceType` caminado como Resource sí baja a sus hijos, y un hijo vacío recibe ele-1. Comprobado con un test temporal (ya borrado) que llama a `constraint.Validate` directamente, mutado vs sin mutar (`mr2/probe-unmut.txt`, `mr2/probe-M10.txt`):

- `{"resourceType":"Patient","contained":[{"meta":{}}]}` → sin mutar: ele-1 en `[]`; mutado: ele-1 en `Patient.contained[0].meta`.
- `{"resourceType":"Bundle","type":"collection","entry":[{"resource":{"meta":{}}}]}` → sin mutar `[]`; mutado `Bundle.entry[0].resource.meta`.
- Sin diferencia con `{"extension":[{}]}`, `{"id":"x"}`, `{"text":{}}`.

`TestEmptyResourcePositionHasNoEle1` solo prueba `{}` en esos puestos, por eso no la ve. Hueco de cobertura: falta un caso con un hijo vacío bajo un recurso sin resourceType (`meta:{}`). No se pudo medir qué hace HL7 (sin Java); si HL7 tampoco informa ele-1 ahí, la guardia es necesaria y debería tener ese caso. Además, la detección anterior (TestIdentifierSystemAbsoluteIsInAFamilyWithHL7) NO se reproduce: hoy pasa con la mutación puesta, y sin mutar también pasa.

### N7a: equivalente en la ruta pública, detectable en la de vuelta atrás
En `Validate` (ruta de Normalize con edición aplicada), `reportUnknown` anota `len(result.Issues)-1`, o sea el ÚLTIMO issue agregado, y `publish` copia solo el issue de índice `kept`. De dos issues idénticos solo se publica el anotado, y la propiedad se quita de los datos, así que la fase estructural no la vuelve a informar: salida idéntica (`mr2/probe-n7-unmut.txt` = `mr2/probe-n7-mut.txt`). Se detecta cuando no se quita la propiedad (vuelta atrás: `encodeTwin` falla, o objeto sin snapshot): ahí se informan ambos. Entrada que la detecta: el caso de `TestNormalizeUnknownRollsBackWhenTheTwinCannotBeEncoded` (inyección de `encodeTwin`) con el perfil `cref-profile` y `chainA`, o `ValidateData` sin selección sobre ese perfil. N7c, la misma duplicación en toda desconocida, SÍ la detectan esos tests de vuelta atrás.

Archivos auxiliares: `mr2/run.py` (mutaciones), `mr2/pk.py` (corrida por paquetes), `mr2/results.json`, `mr2/log.txt`.
