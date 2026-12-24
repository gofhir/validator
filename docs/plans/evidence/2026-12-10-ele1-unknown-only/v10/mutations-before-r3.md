# Batería de mutaciones, ronda 3 (copia mut-r3)

Copia verde antes de empezar: `go test ./pkg/structural ./pkg/constraint ./pkg/primitive ./pkg/validator -count=1` → ok en los cuatro (structural 26,8 s; constraint 12,8 s; primitive 14,5 s; validator 170 s). Cada test detector se corrió también SIN mutación (todos pasan: `mr3/results.json`, claves `base:*`). Mutaciones con `mr3/run.py` (re-ubicadas por significado: M1, M18, N1, N4 cambiaron de anchor porque `removesUnknown` ahora lee `idx.snapshot` y `getOrBuildIndex` guarda según `idx.snapshot`), cada archivo restaurado desde `.orig`; al final no queda ningún `.orig`, ni archivo de sonda, y los paquetes structural/constraint/primitive vuelven a pasar. Comando: `go test <pkg> -run '<Test>' -count=1 -failfast -timeout 300s`; los fallos se comprobaron como fallos de test, no de compilación.

**Resultado: 40 de 43 mutaciones detectadas de forma firme** (39 por corrida normal + R5 con `-race`), **1 probabilística (R4a)** y **2 sobrevivientes: R2a** (hueco real de tests) **y R3b** (equivalente). Respecto a la ronda 2: M10 y N7a, que sobrevivían, ahora se detectan.

| Mutación | Edición (re-ubicada por significado; archivo, antes → después) | Test que detecta | Sin mutación pasa | Resultado |
|---|---|---|---|---|
| M1 | removesUnknown always false | structural TestNormalizeRemovesUnknownProperties | sí | DETECTADA |
| M2 | apply: twin loop skips unknown (exact twin keeps it) | structural TestNormalizeRemovesUnknownProperties | sí | DETECTADA |
| M3 | apply: model loop skips unknown | structural TestNormalizeRemovesUnknownProperties | sí | DETECTADA |
| M4 | validateKey known key: edits.unknown for every known key | structural TestNormalizeLegacyContentMethods | sí | DETECTADA |
| M5 | publish: unknown never reported | structural TestNormalizeRemovesUnknownProperties | sí | DETECTADA |
| M6 | publish: unknown AddIssue duplicated | structural TestNormalizeRemovesUnknownProperties | sí | DETECTADA |
| M7 | publish: unknown reported also when not applied | structural TestNormalizeUnknownRollsBackWhenTheTwinCannotBeEncoded | sí | DETECTADA |
| M8 | normalize: hadContent.add(parent) for each kept unknown | structural TestNormalizeLegacyContentMethodsWithUnknowns | sí | DETECTADA |
| M9 | validator.go RolledBack() -> true | structural TestNoEditsDoNotRestoreTheContentJudgedFilter | sí | DETECTADA |
| M10 | tree.go: object w/o resourceType at resource position walked as element | constraint TestEmptyResourcePositionHasNoEle1 | sí | DETECTADA (antes sobrevivía; ahora por los dos casos `meta:{}`) |
| M11 | validateElement: reverse key order | structural TestNormalizeRemovesUnknownProperties | sí | DETECTADA |
| M12 | apply: model loop before encodeTwin | structural TestNormalizeUnknownRollsBackWhenTheTwinCannotBeEncoded | sí | DETECTADA |
| M13 | normalize: n.lost published outside selecting (also on retry/rolled back) | structural TestNormalizeLostResourceIsPublishedOnlyWhenTheEditsApply | sí | DETECTADA |
| M14 | reportUnknown: element key -> smallest sibling key | structural TestValidateUnknownElement | sí | DETECTADA |
| M15a | apply: unknown under item of _key array skipped on exact twin (model only) | structural TestNormalizeUnknownUnderRepeatedPrimitiveShadow | sí | DETECTADA |
| M15b | apply: unknown skipped on the model only (twin only removal), same scope as 15a | structural TestNormalizeUnknownUnderRepeatedPrimitiveShadow | sí | DETECTADA |
| M16 | tree.go contentJudged check disabled | constraint TestValidateOptionsContentJudgedFiltersEle1 | sí | DETECTADA |
| M17 | structural.New: first registry used for all later Validators | structural TestNormalizeUnknownResolvesWithTheRegistryOfTheRelease | sí | DETECTADA |
| M18 | removesUnknown: idx.sd checks replaced by c.rootIdx.sd | structural TestNormalizeWithoutSnapshotNestedLevel | sí | DETECTADA |
| M19 | removesUnknown: return expression \|\| true | structural TestNormalizeKeepsResourceTypeInAResourcePosition | sí | DETECTADA |
| M20 | constraint.go: ele-1 severity forced to fatal | validator TestEle1UnknownOnlyManifest | sí | DETECTADA |
| M21a | manifest: delete probes-r1/primitive-unknown.json residual | validator TestEle1UnknownOnlyManifest | sí | DETECTADA |
| M21b | manifest: fake residual probes-r1/bundle.json | validator TestEle1UnknownOnlyManifest | sí | DETECTADA |
| M21c | manifest: eoIndexResiduals deficit fake location | validator TestEle1UnknownOnlyManifest | sí | DETECTADA |
| N1 | validateContentReference: one hop only | structural TestNormalizeContentReference | sí | DETECTADA |
| N2 | validateContentReference: skip own unrolled children (always go to target) | structural TestNormalizeContentReference | sí | DETECTADA |
| N3 | unresolved reference walks the children anyway in the current index | structural TestNormalizeContentReference | sí | DETECTADA |
| N4 | getOrBuildIndex caches every index (also snapshotless) | structural TestNormalizeIndexCache | sí | DETECTADA |
| N5 | getOrBuildIndex ignores idx.sd == sd | structural TestNormalizeIndexCache | sí | DETECTADA |
| N6a | reportUnknown reports key+"x" in diagnostics | validator TestEle1UnknownOnlyManifest | sí | DETECTADA |
| N6b | reportUnknown reports a sibling key in diagnostics | validator TestEle1UnknownOnlyManifest | sí | DETECTADA |
| N7a | reportUnknown duplicates the unknown at Observation.chainA | validator TestContentReferencePrimitivesProfiles | sí | DETECTADA (antes sobrevivía; ahora TestContentReferencePrimitivesProfiles falla) |
| N7b | reportUnknown adds an extra issue under Observation.chainA | validator TestContentReferencePrimitivesProfiles | sí | DETECTADA |
| N7c | reportUnknown duplicates EVERY unknown (generalised N7a; structural ValidateData path) | validator TestContentReferencePrimitivesProfiles | sí | DETECTADA |
| R1 | validateContentReference: own-children check skipped on the final target (old shortcut) | structural TestNormalizeContentReferenceJudgesAtTheTarget | sí | DETECTADA |
| R2a | resolveContentTarget: subtree index only for the slice node itself, not nodes inside one | structural TestNormalizeContentReference | sí | **SOBREVIVE** (ver abajo) |
| R2b | resolveContentTarget: always the full SD index | structural TestNormalizeContentReference | sí | DETECTADA |
| R3a | resolveContentTarget: caches misses (guard removed, everything stored) | structural TestNormalizeContentReferenceUnresolvedTargetIsNotCached | sí | DETECTADA |
| R3b | resolveContentTarget: caches a target whose index has no snapshot (only def==nil is not cached) | structural TestNormalizeContentReferenceUnresolvedTargetIsNotCached | sí | **SOBREVIVE** (equivalente, ver abajo) |
| R4a | removesUnknown reads idx.sd.CurrentSnapshot() instead of idx.snapshot | structural TestNormalizeConcurrentWithEnsureSnapshotNeverRemovesAKnownKey; structural TestNormalizeWithoutSnapshotNestedLevel; structural TestNormalizeContentReference; structural TestNormalizeIndexCache | sí | **PROBABILÍSTICA**: la corrida única pasó; falla en 11 de 20 corridas únicas y en `-count=40` |
| R4b | getOrBuildIndex caches every index regardless of idx.snapshot | structural TestNormalizeIndexCache | sí | DETECTADA |
| R5 | buildElementIndex reads sd.Snapshot directly (see race runs separately) | structural TestNormalizeConcurrentWithEnsureSnapshotNeverRemovesAKnownKey | sí | DETECTADA solo con `-race`: sin `-race` pasa; con `-race` 5/5 |
| R6 | constraint: ele-1 identity ignores the expression (R4B second text collapsed) | validator ^TestEmptyArray$ | sí | DETECTADA |

Ediciones concretas de las mutaciones nuevas (structural.go, líneas de la copia mut-r3):

- **R1** (`validateContentReference`, ~L860): `if idx.parents[elemDef.Path] {` → `if elemDef.ContentReference != nil && idx.parents[elemDef.Path] {` (el destino final despacha directo por tipo). Detecta TestNormalizeContentReferenceJudgesAtTheTarget, fila `final_hop_own_children_with_an_unknown`. Es la primera fila que falla con `-failfast`; no se comprobó por separado si las filas `viaRoot` la detectan.
- **R2a** (`resolveContentTarget`, ~L899): `if inSlice(tnode) {` → `if tnode.SliceOf != nil {`. **R2b**: `if inSlice(tnode) {` → `if false && inSlice(tnode) {` (siempre el índice completo); detecta la fila `sibling_slice_target`.
- **R3a** (~L905): `if target.def == nil || target.idx.snapshot == nil {` → `if false {` (guarda también los fallos). **R3b**: → `if target.def == nil {`.
- **R4a** (`removesUnknown`, L130): `idx.snapshot == nil` → `idx.sd == nil || idx.sd.CurrentSnapshot() == nil`. **R4b** (`getOrBuildIndex`, ~L247): `if idx.snapshot != nil { LoadOrStore }` → `LoadOrStore` siempre (= N4 re-ubicada); detecta TestNormalizeIndexCacheIgnoresASnapshotlessIndexOfTheSamePointer.
- **R5** (`buildElementIndex`, L160): `snap := sd.CurrentSnapshot()` → `snap := sd.Snapshot`.
- **R6** (`pkg/constraint/tree.go`, `identityOf`, L1018): el segundo texto de ele-1 en R4B nace de que `identityOf` distingue por (clave, expresión) y la `ele-1` de Element (en el dueño) y la de la raíz del tipo difieren en R4B (ver `declaredByAnother`). Mutación: `return constraintID{{key: c.Key, expr: c.Expression}}` → si `c.Key == "ele-1"` devuelve `constraintID{{key: c.Key}}`. TestEmptyArray (pkg/validator, `^TestEmptyArray$`) falla en 10 subtests, entre ellos **f07-pat1-omit y f08-type-omit** (y e07, e18, e25, e35) (`mr3/r6-full.txt`).

## R5: corridas con carrera

`go test -race ./pkg/structural -run TestNormalizeConcurrentWithEnsureSnapshotNeverRemovesAKnownKey -count=1`:
- Sin mutación, con `-race`: ok (`mr3/r5-unmut-race.txt`).
- Con R5, 5 corridas: **el detector de carreras la marcó 5 de 5 veces** (1 `WARNING: DATA RACE` por corrida; `mr3/r5-race-1..5.txt`). Sin `-race` la mutación pasa (rc=0 en la batería), así que depende de `-race`.

## Sobrevivientes y casos especiales

### R2a: SOBREVIVE a los tests del repo; NO es equivalente
`tnode.SliceOf != nil` solo arma el índice de subárbol para el slice mismo; un destino que NO es un slice pero está dentro de uno usa el índice completo, donde la primera definición de cada ruta gana y puede ser la de un slice hermano. Los tests del repo solo tienen destinos que son el slice (`viaSlice`, `viaSecond`) y por eso no la ven. Entrada que la detecta (sonda temporal, ya borrada; `mr3/probe_r2a.py`, `probe_r2a_mut.py`): añadir a cref-chain `two:one.sub` (path `CrefChain.two.sub`) con hijo `two:one.sub.c` (Quantity), `two:second.sub` con hijo `two:second.sub.c` (HumanName) y `viaSub` con contentReference `#CrefChain.two:second.sub`; instancia `{{"viaSub":{{"c":{{"given":["Ada"]}}}}}}`. Esperado: `c` se conserva y no hay desconocidas. Sin mutar pasa (`mr3/r2a-probe-unmut.txt`); con R2a falla en las dos filas añadidas, porque `given` se juzga contra Quantity y se quita (`mr3/r2a-probe-mut.txt`). Falta esa fila en TestNormalizeContentReferenceJudgesAtTheTarget.

### R3b: equivalente
`target.idx.snapshot == nil` con `target.def != nil` es inalcanzable. `def` sale de `tsd.Tree().ByID(...)`, y `Tree()` lee `sd.Snapshot` bajo `snapshotMu` y devuelve un árbol vacío si es nil (registry/tree.go:106-124), así que un nodo no nil implica snapshot publicado. Después `getOrBuildIndex(tsd)` lo lee con `CurrentSnapshot()`: el único escritor del campo es `EnsureSnapshot` (registry/snapshot.go:167, publica un snapshot generado) y nunca lo vuelve a nil; un índice sin snapshot tampoco se guarda en el caché, así que no puede devolver uno vacío. La mitad `target.def == nil` de la guarda, que es la que el test cubre, la conserva R3a (que sí se detecta). La parte restante es defensa en profundidad.

### R4a: probabilística
El test pasó en la corrida única de la batería (rc=0), pero la ventana existe: un índice construido sin snapshot (vacío) y `EnsureSnapshot` que publica antes de que `removesUnknown` consulte `idx.sd.CurrentSnapshot()` hace que se quite `gender`. Medido: con la mutación, el test compilado falla en **11 de 20 corridas únicas** y `-count=40` falla (35 mensajes "gender was removed"; `mr3/r4a-count40.txt`). Sin mutar no falla. Con `-race` no la marca (la lectura está bajo cerrojo). Una prueba determinista requeriría un gancho entre la construcción del índice y la consulta.

### N7a y M10
Ya no sobreviven: N7a hoy la detecta TestContentReferencePrimitivesProfiles; M10 la detecta TestEmptyResourcePositionHasNoEle1 (`meta:{}`).

Archivos auxiliares en `/Volumes/dev/tmp/claude/claude-501/-Users-robertoaraneda-projects-personal-opensource-go-validator/11d0cc65-98da-4af5-bcc8-65c4743d06bd/scratchpad/mr3/`: `run.py` (batería), `man.py` (una mutación + comando), `results.json`, `log.txt`, `base.txt`.
