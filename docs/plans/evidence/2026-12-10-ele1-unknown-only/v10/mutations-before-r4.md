# Batería de mutaciones, ronda 4 (copia mut-r4, commit e16e3347)

Copia verde antes de empezar: `go test ./pkg/structural ./pkg/constraint ./pkg/primitive ./pkg/registry -count=1` → ok los cuatro (structural 8,8 s; constraint 3,4 s; primitive 4,2 s; registry 34,4 s) y los tests de `pkg/validator` de la batería (`TestEle1UnknownOnlyManifest|TestContentReferencePrimitivesProfiles|^TestEmptyArray$`) → ok. Cada test detector se corrió además sin mutación (`mr4/results.json`, claves `base:*`: todas rc=0). Una pasada previa se solapó con una corrida huérfana y dejó M1 aplicada; se descartó entera (`mr4/*-overlapped-discarded*`), se restauró structural.go desde `git archive e16e3347` y se repitió limpia. Al final: `diff -r` contra e16e3347 en `pkg/` e `internal/` sin diferencias, sin `.orig` ni archivos de sonda. Comando por test: `go test <pkg> -run <Test> -count=1 -timeout 600s` (con `-failfast` el orden de la lista corta en el primer fallo). Scripts: `mr4/run.py`, `man.py`, `g6.py`.

**Resultado: 53 mutaciones. 50 detectadas (48 por una corrida normal; R4a solo con `-count=40`, R5 solo con `-race`). 3 sobreviven a los tests del repo: R3b (equivalente), G4a y G4b (huecos reales de tests, con entrada que las detecta).**

Mapeo del código nuevo (ninguna quedó N/A): `parents`/`idx.parents[path]` → `governingNode` (por nodo); `inSlice`/`buildSubtreeIndex` → `elementIndex.subtree(gov)`; `resolveContentTarget` ya no decide el índice, lo decide `validateContentReference` con `fidx.subtree(gov)`; el bucle de saltos vive en `walkContentReference`. N1 = `hops >= 1`; N2 = el primer nodo ignora hijos propios; N3 = un destino sin resolver se juzga con subárbol vacío (`gov=node`); R1 = un nodo sin contentReference ignora sus hijos propios (despacha por tipo); R2a = subárbol solo si `gov.SliceOf != nil` (un destino dentro de un slice usa el índice completo); R2b = siempre el índice completo; R3a/R3b = como antes sobre `target.node`/`target.idx.snapshot`. Detectores renombrados: `TestNormalizeContentReference` → `TestNormalizeContentReferenceJudgesAtTheTarget`; `TestNormalizeIndexCache` → `...IgnoresASnapshotlessIndexOfTheSamePointer` (N4, R4b) y `...IsNotSharedByDifferentDefinitionsWithTheSameURL` (N5).

| Mutación | Edición | Test que detecta | Sin mutar pasa | Resultado |
|---|---|---|---|---|
| M1 | removesUnknown siempre false | structural TestNormalizeRemovesUnknownProperties | sí | DETECTADA |
| M2 | apply: lazo del gemelo exacto salta unknown | structural TestNormalizeRemovesUnknownProperties | sí | DETECTADA |
| M3 | apply: lazo del modelo salta unknown | structural TestNormalizeRemovesUnknownProperties | sí | DETECTADA |
| M4 | validateKey: edits.unknown por cada clave conocida | structural TestNormalizeLegacyContentMethods | sí | DETECTADA |
| M5 | publish: unknown nunca se informa | structural TestNormalizeRemovesUnknownProperties | sí | DETECTADA |
| M6 | publish: unknown duplicado | structural TestNormalizeRemovesUnknownProperties | sí | DETECTADA |
| M7 | publish: unknown informado aunque no se aplicó | structural TestNormalizeUnknownRollsBackWhenTheTwinCannotBeEncoded | sí | DETECTADA |
| M8 | normalize: hadContent.add(parent) por unknown | structural TestNormalizeLegacyContentMethodsWithUnknowns | sí | DETECTADA |
| M9 | validator.go RolledBack() → true | structural TestNoEditsDoNotRestoreTheContentJudgedFilter | sí | DETECTADA |
| M10 | constraint/tree.go: objeto sin resourceType en posición de recurso se recorre como elemento | constraint TestEmptyResourcePositionHasNoEle1 | sí | DETECTADA |
| M11 | validateElement: orden de claves invertido | structural TestNormalizeRemovesUnknownProperties | sí | DETECTADA |
| M12 | apply: lazo del modelo antes de encodeTwin | structural TestNormalizeUnknownRollsBackWhenTheTwinCannotBeEncoded | sí | DETECTADA |
| M13 | normalize: n.lost publicado fuera de selecting | structural TestNormalizeLostResourceIsPublishedOnlyWhenTheEditsApply | sí | DETECTADA |
| M14 | reportUnknown: clave → clave hermana menor | structural TestValidateUnknownElement | sí | DETECTADA |
| M15a | apply: unknown bajo ítem de array _key saltado en el gemelo | structural TestNormalizeUnknownUnderRepeatedPrimitiveShadow | sí | DETECTADA |
| M15b | apply: unknown saltado solo en el modelo | structural TestNormalizeUnknownUnderRepeatedPrimitiveShadow | sí | DETECTADA |
| M16 | constraint/tree.go: chequeo contentJudged desactivado | constraint TestValidateOptionsContentJudgedFiltersEle1 | sí | DETECTADA |
| M17 | structural.New: primer registro para todos los Validators | structural TestNormalizeUnknownResolvesWithTheRegistryOfTheRelease | sí | DETECTADA |
| M18 | removesUnknown: idx.sd en vez de c.rootIdx.sd | structural TestNormalizeWithoutSnapshotNestedLevel | sí | DETECTADA |
| M19 | removesUnknown: return `\|\| true` | structural TestNormalizeKeepsResourceTypeInAResourcePosition | sí | DETECTADA |
| M20 | constraint.go: severidad de ele-1 fatal | validator TestEle1UnknownOnlyManifest | sí | DETECTADA |
| M21a | manifiesto: se borra el residual primitive-unknown.json | validator TestEle1UnknownOnlyManifest | sí | DETECTADA |
| M21b | manifiesto: residual falso bundle.json | validator TestEle1UnknownOnlyManifest | sí | DETECTADA |
| M21c | manifiesto: ubicación falsa del déficit en eoIndexResiduals | validator TestEle1UnknownOnlyManifest | sí | DETECTADA |
| N1 | walkContentReference: un solo salto (`hops >= 1` corta) | structural TestNormalizeContentReferenceJudgesAtTheTarget | sí | DETECTADA |
| N2 | walkContentReference: el primer nodo ignora hijos propios | structural TestNormalizeContentReferenceJudgesAtTheTarget | sí | DETECTADA |
| N3 | destino sin resolver se juzga (gov=node, subárbol vacío) | structural TestNormalizeContentReferenceJudgesAtTheTarget | sí | DETECTADA |
| N4 | getOrBuildIndex guarda todo índice (también sin snapshot) | structural TestNormalizeIndexCacheIgnoresASnapshotlessIndexOfTheSamePointer | sí | DETECTADA |
| N5 | getOrBuildIndex ignora idx.sd == sd | structural TestNormalizeIndexCacheIsNotSharedByDifferentDefinitionsWithTheSameURL | sí | DETECTADA |
| N6a | reportUnknown informa key+"x" | validator TestEle1UnknownOnlyManifest | sí | DETECTADA |
| N6b | reportUnknown informa una clave hermana | validator TestEle1UnknownOnlyManifest | sí | DETECTADA |
| N7a | reportUnknown duplica en Observation.chainA | validator TestContentReferencePrimitivesProfiles | sí | DETECTADA |
| N7b | reportUnknown agrega issue extra bajo Observation.chainA | validator TestContentReferencePrimitivesProfiles | sí | DETECTADA |
| N7c | reportUnknown duplica TODO unknown | validator TestContentReferencePrimitivesProfiles | sí | DETECTADA |
| R1 | walkContentReference: nodo sin contentReference ignora sus hijos propios | structural TestNormalizeContentReferenceJudgesAtTheTarget | sí | DETECTADA |
| R2a | validateContentReference: subárbol solo si gov es slice; destino dentro de un slice usa el índice completo | structural TestNormalizeContentReferenceJudgesAtTheTarget (filas `target inside a sibling slice`) | sí | DETECTADA (la fila viaSub, añadida desde la ronda 3, la mata) |
| R2b | validateContentReference: siempre el índice completo | structural TestNormalizeContentReferenceJudgesAtTheTarget | sí | DETECTADA |
| R3a | resolveContentTarget: guarda también los fallos | structural TestNormalizeContentReferenceUnresolvedTargetIsNotCached | sí | DETECTADA |
| R3b | resolveContentTarget: guarda destino cuyo índice no tiene snapshot (solo `node == nil` no se guarda) | structural TestNormalizeContentReferenceUnresolvedTargetIsNotCached | sí | **SOBREVIVE (equivalente)** |
| R4a | removesUnknown lee idx.sd.CurrentSnapshot() en vez de idx.snapshot | structural TestNormalizeConcurrentWithEnsureSnapshotNeverRemovesAKnownKey | sí | **PROBABILÍSTICA**: pasa en corrida única (y en los otros 3 detectores); `-count=40` falla (31 líneas de fallo, `mr4/r4a-count40.txt`) |
| R4b | getOrBuildIndex guarda todo índice sin mirar idx.snapshot | structural TestNormalizeIndexCacheIgnoresASnapshotlessIndexOfTheSamePointer | sí | DETECTADA |
| R5 | buildElementIndex lee sd.Snapshot directo | structural TestNormalizeConcurrentWithEnsureSnapshotNeverRemovesAKnownKey con `-race` | sí (también con -race) | DETECTADA solo con `-race`: sin él pasa; con él, `DATA RACE` en 7 de 9 corridas (6/6 en `r5-race-1..6.txt`; una tanda previa de 3 dio 0,0,1) |
| R6 | constraint tree.go identityOf: ele-1 sin la expresión | validator ^TestEmptyArray$ | sí | DETECTADA |
| G1 | governingNode no recorre SliceOf (`n = nil`) | structural TestContentChildrenAgreeWithChildrenOf y TestNormalizeContentReferenceGeneratedTargets | sí | DETECTADA (**TestNormalizeContentReferenceJudgesAtTheTarget por sí solo NO**: viaBare/viaReslice dan lo mismo porque el destino BackboneElement sin hijos se juzga por tipo con el índice completo, que tiene `flag`) |
| G1b | governingNode devuelve siempre el nodo (aun sin hijos) | los tres | sí | DETECTADA |
| G2 | governingNode prefiere la base más externa con hijos | TestContentChildrenAgreeWithChildrenOf y ...GeneratedTargets (JudgesAtTheTarget no: no hay fila con hijos propios distintos de los de la base) | sí | DETECTADA |
| G3a | subtree: tras los hijos de gov, añade los de los slices hermanos | TestContentChildrenAgreeWithChildrenOf (sola; GeneratedTargets y JudgesAtTheTarget no) | sí | DETECTADA |
| G3b | subtree: hijos de slices hermanos antes que los de gov | los tres | sí | DETECTADA |
| G3c | subtree: se indexa desde el elemento con slicing (raíz de la cadena) incluyendo sus Slices | los tres | sí | DETECTADA |
| G3d | subtree: se indexa desde los hijos del Parent | los tres | sí | DETECTADA |
| G4a | subtree: omite los slices de los descendientes | (ninguno) | sí | **SOBREVIVE a los tests del repo; detectada por sonda** (ver abajo) |
| G4b | subtree: slices de descendientes antes del elemento sin slice | (ninguno) | sí | **SOBREVIVE a los tests del repo; detectada por sonda** |
| G5 | governingNode: hijos propios por cualquier entrada de la ruta (viejo `parents` por ruta) | los tres | sí | DETECTADA |

## G6 (mutación del oráculo de la parte (a))
Parche temporal a `content_reference_generated_test.go` (restaurado), corrida de `TestContentChildrenAgreeWithChildrenOf`:
- **G6a, lista fija con los nombres correctos** (tabla por clase de destino, valores tomados de ChildrenOf sin mutar): sin mutar pasa; con G1, G1b, G2, G3a, G3b, G3c, G3d, G5 **falla (8/8)**. Una lista fija correcta es un oráculo equivalente, pero congelado: no sigue a ChildrenOf si la spec o el registry cambian.
- **G6b, oráculo circular** (`want` = lo que da ContentChildNamesForTest): sin mutar pasa; **no detecta G1, G2, G3a, G3b, G3c, G3d, G5** (rc=0 en los 7); solo G1b, y por la otra aserción de la parte (a) (`loopB: judged, want not judged`), no por los nombres. Es decir: el test depende por completo de que el oráculo sea ChildrenOf; con un oráculo que no lo sea, la parte (a) pierde G1 y G3. Las partes (b) y JudgesAtTheTarget detectan G1/G2/G3b-d/G5 por su cuenta, pero **G3a solo lo ve (a)**.

## Sobrevivientes
- **R3b: equivalente.** `target.node != nil` sale de `tsd.Tree().ByID`, y `Tree()` lee `sd.Snapshot` y devuelve un árbol vacío si es nil (registry/tree.go), así que un nodo no nil implica snapshot publicado; luego `getOrBuildIndex(tsd)` lo lee con `CurrentSnapshot()`, que no vuelve a nil tras `EnsureSnapshot`, y un índice sin snapshot no entra al caché. `idx.snapshot == nil` con `node != nil` es inalcanzable; queda defensa en profundidad. La mitad `node == nil` de la guarda la cubre R3a.
- **G4a / G4b: huecos reales.** Ningún destino de los tests tiene un descendiente con slices cuyo hijo difiera del elemento. Sonda (archivo temporal `pkg/structural/zz_probe_g4_test.go`, ya borrado; registro lógico `CrefProbe`): `deep` (BackboneElement) → `deep.s` (BackboneElement, slicing abierto) con hijo sin slice `deep.s.k : Quantity`, y slice `deep.s:a` con hijos `deep.s.k : HumanName` y `deep.s.j : boolean`; `viaDeep` con contentReference `#CrefProbe.deep`. Instancias: `{"viaDeep":{"s":[{"j":true}]}}` espera conservar `j` (G4a lo pierde: el hijo existe solo en el slice; G4b también); `{"viaDeep":{"s":[{"k":{"value":1}}]}}` espera conservar `value` (G4b lo pierde: gana el `k` del slice, HumanName, antes que el del elemento). Sin mutar la sonda pasa; con G4a falla en la primera fila, con G4b en las dos. Falta esa fila en TestNormalizeContentReferenceJudgesAtTheTarget o un `deep` con slices en el generador.
- Hueco menor, G3a: un `subtree` que filtra de más (añade claves de slices hermanos) no se ve en las aserciones de Normalize, que solo comprueban que lo válido se conserva y `zz` se quita; solo lo detecta la comparación de nombres de la parte (a). Entrada que lo detectaría en Normalize: `{"hop1_bbS_own":{"z1":true,"zz":1}}`, con `z1` (hijo de `S:sib`, no de `S:own`) esperado como desconocido y quitado.
