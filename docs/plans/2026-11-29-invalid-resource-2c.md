# Plan: el recurso inválido, incremento 2c (los contenidos) — v3, aprobado por el usuario (29-11-2026) con las correcciones de la ronda 3 (§11)

Rama `fix/invalid-resource-2c`, desde `546bd00`. Revisión previa:
[evidence/2026-11-29-invalid-resource-2c/prior-review.md](evidence/2026-11-29-invalid-resource-2c/prior-review.md).

Decisiones del usuario (29-11-2026), sobre la revisión previa:

- **`dom-3`, desde la especificación:** la de R4 se corrige con la de R4B, por el mecanismo de erratas. R5 no tiene una
  publicación posterior que la corrija: se reporta a HL7 y queda como pérdida conocida, con su test.
- **Sin `id` obligatorio en un contenido:** la especificación no lo exige. El caso `#` (`v-noid-to-container`) queda
  como defecto de HL7, con borrador de reporte.

v2 cambia por la ronda 1 (§9) y v3 por la ronda 2 (§10). El cambio grande es el §2.2: **el contenido roto sigue siendo una ocurrencia de
`contained`**. HL7 lo cuenta en la cardinalidad y en el slicing (medido, `plan-r1/`), y gofhir hoy lo quita.

## 1. Lo que dice HL7 7.0.4, y lo que se toma

Igual en R4, R4B y R5 (`prior-review.md`, `probes/`, `plan-r1/`).

| Caso | HL7 | gofhir hoy | gofhir después | Por qué |
|---|---|---|---|---|
| huérfano sin `id` (`v-noid`) | `CONTAINED_ORPHAN_DOM3` y `RES_ID_Missing` | R4 y R5: nada; R4B: `dom-3` | R4 y R4B: `dom-3`; R5: nada (pérdida conocida, §2.4) | texto de `dom-3`; errata R4 ← R4B |
| huérfano con `id` | `CONTAINED_ORPHAN_DOM3` en `contained[i]` | `dom-3` en el contenedor | igual | `dom-3` es una invariante de `DomainResource` (§2.3) |
| sin `id`, refiere al contenedor (`#`) | `RES_ID_Missing` | nada | nada | references.html#contained, ejemplo de R4 y R5 |
| con `id`, refiere al contenedor por un `uri` `'#'` | se mide (§4) | R4 y R5: `dom-3` (la rama del `uri` repite la de `canonical`) | R4: nada; R5: `dom-3` (pérdida conocida) | la expresión de R4B |
| contenido roto, `max` del perfil | `Maximum` («found 1»; con uno válido, «found 2») | no lo cuenta | lo cuenta | §2.2 |
| contenido roto, `min 1` del perfil | nada | `Minimum` («found 0») | nada | §2.2 |
| contenido roto y un slice obligatorio de un tipo concreto (`Organization`) o por perfil | `Minimum_SLICE` | `Minimum` del slice | lo mismo que HL7, con el ID de gofhir | §2.2 |
| contenido roto y slicing cerrado de un tipo concreto o por perfil | `NotSlice` en `contained[i]` | nada | `NotSlice` en `contained[i]` | §2.2 |
| contenido roto y un slice de tipo `Resource` | **calza**: sin `Minimum_SLICE`; con uno válido, «max allowed = 1, but found 2» (`plan-r2/`) | `Minimum` del slice; no cuenta para `max` | calza | el nodo es del tipo declarado (§2.2) |
| contenido roto y FHIRPath | `count()` lo cuenta; `exists()` es falso y `empty()` verdadero (`plan-r2/`) | no lo cuenta | igual que HL7 | §2.2 |
| contenido roto, `dom-3` | `CONTAINED_ORPHAN_DOM3` ('null') | nada | nada (el nodo no tiene valor para FHIRPath, §2.2) | diferencia deliberada (§6) |
| contenido roto, `id` | `RES_ID_Missing` | nada | nada | decisión del usuario |
| referido solo desde la narrativa | nada | `dom-3` | `dom-3` | a la cola (§7) |

## 2. Diseño

### 2.1 Errata de `dom-3` en R4

Una entrada de `expressionErrata` (`pkg/registry/errata.go`), no de `constraintErrata`:

- `published`: la expresión de `dom-3` de R4, exacta.
- `corrected`: la de R4B, exacta.
- `source: "hl7.fhir.r4b.core#4.3.0 StructureDefinition/DomainResource, dom-3"`.
- `fhirVersion: fhirR4`, que con `inRelease` cubre las definiciones 4.0.x.

Por qué por expresión y no por `Constraint.source` (hallazgo 1): los snapshots de R4 publican la fuente de cuatro
maneras.

| Fuente publicada | Ejemplo |
|---|---|
| vacía | `DomainResource` mismo |
| con versión (`…/DomainResource\|4.0.1`) | SDC 4.0.0 |
| abreviada (`DomainResource`) | US Core 3.0.0 |
| la canónica | `Patient` |

Además, US Core 3.0.0 declara `fhirVersion` 4.0.0. La expresión de R4 es única, así que una errata por expresión alcanza
a todas, y deja sin tocar las que ya publican otra (subscriptions-backport, que ya trae la corregida).

En R4 cambian dos cosas, y las dos vienen de R4B:

- un huérfano sin `id` falla (`id.exists() and ...`);
- un `uri` igual a `'#'` cuenta como referencia al contenedor: R4 repite la rama de `canonical`, y R4B la cambia por
  `as(uri)`.

### 2.2 El contenido roto es una ocurrencia vacía de `contained`

En la sonda `plan-r1/` (cinco perfiles × cuatro contenidos × tres versiones), HL7 trata el contenido roto como una
ocurrencia del elemento:

- lo cuenta en `min` y en `max`;
- no calza en ningún slice tipado: deja sin cumplir el slice obligatorio, y con slicing cerrado da `NotSlice`.

Es el mismo nodo vacío del 2b, del tipo que declara su posición (`Resource`). Generaliza ADR-005: **el objeto que no es
un recurso no se lee, pero su posición sigue ocupada**.

Diseño:

- `Normalize` deja, en lugar del objeto roto de un elemento que contiene un recurso (se repita o no), un nodo vacío
  propio (`map[string]any{}`), no lo quita. Los items que siguen conservan su índice: hoy `WrittenResources` traduce
  las rutas, y con el nodo deja de hacer falta. El nodo queda registrado en `edits` con el objeto que reemplaza.
- **Las fases que leen el nodo:**
  - la cardinalidad lo cuenta;
  - el slicing lo evalúa como un recurso vacío del tipo declarado (`Resource`), sin caso especial. Calza en un slice de
    tipo `Resource` y no calza en uno de un tipo concreto ni en uno por perfil, donde con reglas cerradas da `NotSlice`.
    Medido en HL7 (`plan-r2/`, hallazgo 3 de la ronda 2). `slicematch` ya cae al tipo declarado cuando no hay
    `resourceType` (`pkg/slicematch/path.go:521`). La comprobación contra un perfil (`conformer.check`) recibe el tipo
    declarado del nodo por `lostTypeOf`, que reconoce también `Normalized.Placeholder`, y rechaza un perfil de otro
    tipo antes de validar (ronda 3, hallazgo 1);
  - FHIRPath lo ve: `contained.count()` es 1, pero `exists()` y `empty()` no lo cuentan (`holdsAValue` de HL7 y de
    `gofhir/fhirpath`, medido: `contained.where(...).empty()` es verdadero sobre `[{}]`). Por eso `dom-3` no lo marca
    como huérfano en ninguna versión.
- **Las que no lo leen:** la validación de estructura y de hijos (ya lo informó `Normalize`, una vez), los
  `resourceType`, los perfiles del contenido y la resolución de referencias. Como no tiene `id`, `#c1` sigue sin
  resolver.
- **Identidad del nodo** (hallazgo 1 de la ronda 2): `Normalize` registra cada nodo que pone, por dirección, en
  `Normalized.Placeholder(m) bool`. `LostResource` no alcanza, porque se indexa por objeto y clave, y los hermanos
  válidos comparten la clave.
  - La fase estructural (`structural.ValidateData`, que hoy informa «Missing 'resourceType'» en
    `structural.go:493`) y toda fase que valide el recurso de una posición saltan un nodo registrado.
  - Un `{}` escrito en la fuente no está registrado, y conserva sus diagnósticos («empty object», «Missing
    'resourceType'»).
- **Reemplazo y borrado** (hallazgo 2 de la ronda 2): en `edits`, poner un nodo es un reemplazo, no un borrado.
  - No desplaza los índices que siguen, así que `WrittenResources` deja de restar por él.
  - Los borrados de valores mal escritos (`dropItem`) siguen traduciéndose como hoy.
  - Las dos clases de edición quedan separadas en `arrayEdit`.
- **Hoy, `{}` escrito ya queda como nodo y se cuenta.** Con el mismo camino, `{}` escrito y el objeto roto se evalúan
  igual en la cardinalidad, el slicing y FHIRPath.
- **Las posiciones que no se repiten** (`Bundle.entry.resource`, `Parameters.parameter.resource`,
  `Bundle.entry.response.outcome`) llevan el mismo nodo. Medido en HL7 (`plan-r1/mk2.py`, `cmp2-<v>.txt`): con `min 1`
  en el perfil y el recurso roto, HL7 no da `Minimum`, y gofhir sí («found 0»). `bdl-5` e `inv-1` siguen fallando en
  los dos, porque el nodo no tiene valor para FHIRPath. Así queda una sola regla para toda posición de recurso. El
  clasificador del 2b ya trata como rota una entry que conserva un mapa que no es un recurso (`bundleref.NewClassifier`).
- **Riesgo:** que una fase que hoy no ve el item roto empiece a leerlo. El test del 2a
  (`invalid_resource_test.go`) y el del 2b tienen que seguir en verde sin cambiar sus esperados.

### 2.3 Ubicación e ID del huérfano

Se mantiene `dom-3` en el contenedor, con su `ElementDefinition.constraint`: es la invariante que publica la
especificación, sobre `DomainResource`. HL7 la reemplaza en código (`checkInvariant`, «we don't allow dom-3 to
execute»), y por eso informa otro ID y otra ubicación. Es el mismo veredicto, y el oráculo los empareja por contenedor
(§4).

### 2.4 R5: pérdida conocida

R5 publica `dom-3` sin `id.exists()`, y con la rama del `uri` repetida. Así quedan dos pérdidas conocidas en R5:

- el huérfano sin `id` pasa;
- un contenido con `id` que refiere al contenedor por un `uri` `'#'` falla.

No hay una publicación posterior de R5 que lo corrija:

- R6 `6.0.0-snapshot1` (local y build.fhir.org) tampoco tiene `id.exists()`.
- PHD 2024Sep vuelve a publicar la corregida, pero se basa en R4B (4.3.0). Es la `dom-3` de R4B, no una de R5, y la de
  R5 usa `ofType()`.

Hallazgo 4, rechazado en ese punto (§9).

## 3. Criterio de salida

1. **`dom-3`:**
   - **R4:** el huérfano sin `id` da `dom-3`, en un recurso suelto, en una entry de un Bundle y en un `Parameters`.
     Además, el `uri` `'#'` con `id` deja de fallar.
   - **R4B:** no cambia.
   - **R5:** las dos pérdidas conocidas de §2.4, fijadas por un test.
2. **El contenido roto cuenta** en la cardinalidad y en el slicing, como HL7 (§1), en las tres versiones.
3. **Los demás issues coinciden con HL7** en todos los casos de §4. Lo que no se compara es solo lo de §6, y cada
   diferencia tiene su test.
4. **Datos reales** (los 11.374 archivos del 2b): ningún issue nuevo ni perdido, salvo los que se expliquen por la errata
   o por el nodo, cada uno revisado a mano.
5. **Mutaciones:** todas muertas (§5).
6. `make check` en verde, con dos borradores de reporte (§6).

## 4. Tests (paso 5)

**`pkg/validator/invalid_resource_2c_test.go`**, sobre `testdata/invalid_resource_2c/`, en tres versiones. Los
esperados salen de las salidas de HL7, en `expected.json`, generado por un `summarize.py` como en el 2b.

Casos:

- **Las sondas:** las 26 de `probes/` y las 20 de `plan-r1/`.
- **Huérfanos sin `id`:**
  - dentro de `Parameters.parameter.resource` y en una entry de transacción;
  - dos sin `id`, y uno sin `id` junto a uno con `id` referido.
- **Referencias al contenedor:**
  - sin `id` y con `id`, por `canonical` `'#'` y por `uri` `'#'`;
  - un ciclo entre hermanos.
- **Otros contenedores:** un `Questionnaire` y un `List`, y un contenido que es un `Bundle` o un `Parameters`.
- **Contenidos mezclados:** válidos y rotos con desplazamiento de índice (roto en 0, 1 y 2; dos rotos), contra cada
  perfil de `plan-r1/` y de `plan-r2/` (`count()`, `exists()` y `empty()` con su control negativo; slices de tipo
  `Resource` y por perfil), y con `ref` a los que siguen.
- **Reemplazo junto a un borrado:** `[null, roto, válido con un valor mal escrito adentro]`. Se comprueban las rutas y las
  líneas de los issues (hallazgo 2 de la ronda 2).
- **Roto numérico, sin `resourceType` y con tipo desconocido, junto a un hermano válido:** cada uno se informa una sola
  vez. Y un `{}` escrito conserva sus dos diagnósticos (hallazgo 1).
- **`id` exigido por un perfil:** `contained.id` con `min 1`, en un contenido válido sin `id`. Tiene que fallar.
- **Posiciones que no se repiten:** un perfil de `Bundle` con `entry.resource` `min 1` y una entry rota; lo mismo con
  `Parameters.parameter.resource`.

**El oráculo** (hallazgo 5) compara multiconjuntos exactos de (tipo, ruta), con estas familias:

- estructura, referencia, cardinalidad del elemento y del slice, `NotSlice` e `id` duplicado;
- las invariantes comunes, como `constraint:<clave>` en su ruta exacta (`bdl-5`, `inv-1`, `count1`, `count2`…;
  ronda 3, hallazgo 2);
- el huérfano: por cada contenedor, HL7 da al menos un `CONTAINED_ORPHAN_DOM3` en `<contenedor>.contained[i]` si y
  solo si gofhir da exactamente un `dom-3` en `<contenedor>`.

Lo único que se deja fuera, solo del lado de HL7 y con su motivo:

- `Resource_RES_ID_Missing`. Aparte, se comprueba que gofhir nunca lo emite y que el `id` que exige un perfil sí falla.
- El `CONTAINED_ORPHAN_DOM3` de un contenido roto, en `contained[i]`. Se reconoce porque el nodo de gofhir está en esa
  ruta.

**`pkg/registry`:** tests de la errata sobre los snapshots publicados (paquetes del caché):

- se corrigen `DomainResource` y `Patient` del core, SDC 4.0.0 (`sdc-task`), US Core 3.0.0 (`us-core-careteam`,
  4.0.0) y ODH 1.0.0;
- no se toca subscriptions-backport 1.1.0, que ya publica la corregida;
- no se toca R4B ni R5.

**R5, pérdida conocida:** un test fija las dos pérdidas de §2.4, con el enlace al reporte.

## 5. Mutaciones (paso 7)

| # | Mutación | Debe matarla |
|---|---|---|
| M1 | sin la errata | `v-noid` en R4 |
| M2 | la errata también en R5 | el test de pérdida conocida de R5 |
| M3 | la errata con el `published` cambiado en un carácter | los tests de registry y `v-noid` en R4 |
| M4 | la errata con la rama del `uri` devuelta a `canonical` | el `uri` `'#'` con `id` en R4 |
| M5 | el oráculo cuenta `RES_ID_Missing` | cualquier caso sin `id` |
| M6 | el oráculo no empareja huérfanos | `v-orphan` |
| M7 | el contenido roto se quita, como en el 2a | `min-num`, `max-num` y `closed-num` |
| M8 | el nodo vacío calza en el slice de un tipo concreto o por perfil | `slice-num`, `closed-num` y `sprof-num` |
| M8b | el nodo vacío no calza en ningún slice | `sres-num` y `sres-num-and-valid` |
| M8c | `conformer.check` sin el tipo declarado del nodo | `sprof-num` y un perfil de `Organization` sin hijos obligatorios |
| M9 | la fase estructural no salta el nodo | `x-num`, `x-missing` y `x-unknown` junto a un válido: dos veces |
| M9b | se salta también un `{}` escrito | `x-emptyobj`: pierde sus diagnósticos |
| M9c | el reemplazo resta como un borrado en `WrittenResources` | `[null, roto, válido]`: la ruta del issue interno |
| M9d | FHIRPath no ve el nodo | `count1-num` y `count2-num-and-valid` |
| M10 | el nodo vacío toma el `id` del objeto roto | `x-ref-num`: `#c1` resolvería |
| M11 | `expected.json` con un issue quitado | el caso correspondiente |

## 6. Documentos y reportes

- **ADR-005, sección nueva:** la posición de un recurso roto que se repite queda ocupada por un nodo vacío (§2.2).
  Generaliza la del 2b. Registra las diferencias deliberadas con HL7: el `CONTAINED_ORPHAN_DOM3` y el `RES_ID_Missing`
  del contenido roto, y el `RES_ID_Missing` de los contenidos válidos.
- **Borrador A, especificación (Jira de HL7):** `dom-3` de R5, y también de R6 `6.0.0-snapshot1`, perdió el
  `id.exists()` y la rama `as(uri)` que agregó R4B. Un huérfano sin `id` pasa, y un `uri` `'#'` no cuenta.
- **Borrador B, validador de HL7 (`hapifhir/org.hl7.fhir.core`):** `Resource_RES_ID_Missing` sobre un contenido sin `id`
  que refiere al contenedor con `#`, que el ejemplo de references.html#contained (R4 y R5) da por válido.
- Antes de publicarlos, se buscan duplicados. Los publica el usuario.

## 7. Fuera de alcance, a la cola

- La narrativa como referencia a un contenido (`v-narrative-*`): HL7 la cuenta, `dom-3` no.
- La resolución de los enlaces de la narrativa (`Type_Specific_Checks_DT_XHTML_Resolve`).
- `#` desde un recurso que no está contenido (`v-in-entry-noid`).
- El texto de `CantResolve` frente a «not found».
- Las heredadas del 2b: la resolución ambigua; una Organization válida contra un perfil derivado de `Resource`;
  `BUNDLE_ENTRY_URL_MATCHES_NO_ID`.

## 8. Sin hardcoding nuevo

La errata es dato con su fuente oficial. El nodo vacío se decide por el `ElementDefinition`:

- que la posición contiene un recurso: `HoldsResource`;
- que se repite: `max`.

No se escribe ninguna clave de invariante, ningún nombre de recurso ni de elemento, ni ninguna regla de `id`.

## 9. Ronda 1 (Codex, 29-11-2026)

La evidencia está en `plan-r1/`: las sondas de HL7 y de gofhir con perfiles y `cmp-<v>.txt`.

| # | Hallazgo | Resolución |
|---|---|---|
| 1 (alta) | La errata por `Constraint.source` no alcanza todos los snapshots publicados: `DomainResource` mismo, la fuente con versión (SDC), abreviada (US Core 3.0.0, `fhirVersion` 4.0.0) y ODH | **Aceptado.** Se pasa a una errata por expresión (§2.1). La expresión de R4 es única, y `inRelease` cubre 4.0.x. Tests sobre los snapshots publicados (§4) |
| 2 (alta) | El §2.2 de la v1 subestima los efectos de quitar el contenido roto: `count()`, `min` y `max` de `contained`, y el slicing | **Aceptado y medido en HL7** (`plan-r1/hl7-summary.txt`). HL7 cuenta el roto en `min` y `max` («found 2» con uno válido), deja sin cumplir el slice obligatorio y da `NotSlice` con slicing cerrado. gofhir da `Minimum` y no cuenta para `max`. El §2.2 pasa a un nodo vacío |
| 3 (media) | El test del `uri` no discrimina la corrección: sin `id` las dos expresiones pasan, y con `id` solo la de R4B | **Aceptado.** Se suma el caso con `id` y la mutación M4 |
| 4 (media) | «Ninguna publicación posterior corrige R5» es demasiado absoluto: PHD 2024Sep vuelve a publicar la corregida | **Rechazado para R5, con evidencia:** PHD 2024Sep se basa en FHIR 4.3.0 (R4B), y su `dom-3` es la de R4B, no una de R5 (la de R5 usa `ofType()`). R6 `6.0.0-snapshot1` sigue sin `id.exists()`. **Aceptado en parte:** la pérdida de R5 suma el `uri` `'#'` con `id` (§2.4) |
| 5 (media) | El oráculo heredado deja fuera el `id` duplicado y la cardinalidad, sin rutas exactas ni multiplicidad | **Aceptado.** Multiconjuntos exactos con esas familias. `RES_ID_Missing` se excluye solo del lado de HL7, con un test de que gofhir no lo da y de que el `id` que exige un perfil sí falla (§4) |
| 6 (media) | M6 (reponer `{}`) sobrevive a `x-num`: con el nodo, `dom-3` no lo marca | **Aceptado y explicado:** `gofhir/fhirpath` (como HL7) no cuenta en `empty()` un ítem sin valor (`contained.where(...).empty()` es verdadero sobre `[{}]`, medido en la copia). Las mutaciones del nodo pasan a matarse por cardinalidad, slicing y resolución (M7 a M10), con casos mezclados y con desplazamiento de índice |

## 10. Ronda 2 (Codex, 29-11-2026)

Evidencia nueva: `plan-r2/` (35 casos × 3 versiones, HL7 y gofhir), y `plan-r1/mk2.py` para las posiciones que no se
repiten.

| # | Hallazgo | Resolución |
|---|---|---|
| 1 (alta) | Un `{}` en lugar del roto se volvería a informar: `structural.ValidateData` da «Missing 'resourceType'» (`structural.go:493`), y `LostResource` no identifica cada nodo porque se indexa por objeto y clave | **Confirmado** en el código. Se registra la identidad de cada nodo (`Normalized.Placeholder`), y las fases que validan el recurso de una posición la saltan. Un `{}` escrito conserva sus diagnósticos. Tests y mutaciones M9 y M9b (§2.2, §4 y §5) |
| 2 (media) | `WrittenResources` sigue haciendo falta para los borrados de valores mal escritos, y un reemplazo no debe desplazar | **Aceptado.** Reemplazo y borrado se separan en `arrayEdit`. Caso `[null, roto, válido con un valor mal escrito]` y mutación M9c |
| 3 (media) | Los slices sondeados eran todos de `Organization`; `slicematch` cae al tipo declarado, y el nodo podría calzar en un slice de tipo `Resource` | **Aceptado y medido en HL7:** el nodo calza en un slice de tipo `Resource` (sin `Minimum_SLICE`; «found 2» con uno válido), y no calza en uno por perfil (`NotSlice` y `Minimum_SLICE`). El §2.2 pasa de «no calza en ningún slice» a «se evalúa como un recurso vacío del tipo declarado». Mutaciones M8 y M8b. El slice por `exists` da en HL7 `SLICING_CANNOT_BE_EVALUATED` por el perfil mismo (el slice no fija `id`), con o sin roto; queda a la cola como diferencia previa |
| 4 (media) | La sonda de `count()` no corrió en HL7 (`NoSnapshot`) | **Confirmado:** el diferencial repetía el elemento raíz. Corregido en `plan-r2/`: HL7 cuenta el nodo en `count()` (`count1-num` pasa; `count2-num-and-valid` pasa), con `exists()` falso y `empty()` verdadero. Hay controles negativos (`count2-valid`, `count1-two-valid`). Mutación M9d |
| 5 | Respuestas: sin cambio necesario en el clasificador del 2b; la errata por expresión es segura (1.980 coincidencias exactas en 20.831 definiciones del caché, todas `dom-3`) | Registrado |

Además se midieron las posiciones que no se repiten (`plan-r1/cmp2-<v>.txt`): con `min 1` en `Bundle.entry.resource` o en
`Parameters.parameter.resource`, HL7 cuenta el recurso roto y gofhir da `Minimum`. El nodo se extiende a ellas (§2.2).

## 11. Ronda 3 (Codex, 29-11-2026): no converge

Quedan dos hallazgos de severidad media, los dos confirmados en el código. No se abre una cuarta ronda: el usuario
decidió (29-11-2026) aplicar las dos resoluciones y aprobar la v3. Ya están en §2.2, §4 y §5.

| # | Hallazgo | Resolución propuesta |
|---|---|---|
| 1 (media) | `conformer.check` (`pkg/validator/slicematch.go:401`) rechaza un tipo distinto solo si hay `resourceType`, y `lostTypeOf` (`:434`) reconoce solo el destino del 2b. El nodo nuevo podría cumplir un perfil de `Organization`, y se perderían `Minimum_SLICE` y `NotSlice` | `lostTypeOf` reconoce también los nodos de `Normalize` (`Normalized.Placeholder`) y entrega el tipo que declara la posición. `check` compara ese tipo con `profile.Type` antes de validar: `Resource` no es `Organization`. Contra un perfil de `Resource`, el nodo se valida como el destino del 2b. Mutación M8c, que quita esa guarda, con un perfil de `Organization` sin hijos obligatorios |
| 2 (media) | El oráculo de §4 no compara las invariantes comunes, así que no detecta `count1` ni `count2` (M9d) ni la conservación de `bdl-5` e `inv-1` | El multiconjunto suma las invariantes (`constraint:<clave>`, en la ruta exacta), con el emparejamiento propio del huérfano. Se comprueban explícitamente los controles negativos y las invariantes de las posiciones que no se repiten |

## 12. Tests (paso 5, 29-11-2026)

- **Casos:** `pkg/validator/testdata/invalid_resource_2c/`, con 128 casos y 13 perfiles, generados por
  `tests/mk_cases.py`. Los esperados salen de HL7 7.0.4 en las tres versiones (`tests/run_hl7.sh`, `tests/summarize.py`
  → `expected.json`; salidas en `tests/hl7-<v>.json`).
- **Tests:**
  - `pkg/validator/invalid_resource_2c_test.go`: `TestInvalidResourceContainedMatchesHL7` y
    `TestInvalidResourceContainedR5KnownLoss`;
  - `pkg/registry/errata_dom3_test.go`: `TestDom3ErratumCoversPublishedForms` y `TestDom3ErratumOnLoadedCore`.
- **Rojo sobre `546bd00`** (`tests/red.txt`, `tests/red-diff.txt` y `tests/red-registry.txt`): 108 de 384 casos por
  versión. Todos vienen de lo que falta implementar:
  - el nodo vacío: `NotSlice`, `card-max` con «found 2», `card-min` de más, `count1` y `count2`, `slice-min`,
    `contained.id`, y las posiciones que no se repiten;
  - la errata de R4: 8 huérfanos sin `id` y el `uri` `'#'` con `id`.
  
  La pérdida conocida de R5 ya pasa. La errata falla en las cuatro formas publicadas y en el core cargado de R4.
- **Medidos en HL7 al armar los casos:**
  - una referencia `canonical` o `uri` `'#'` al contenedor no lo hace huérfano;
  - un ciclo entre hermanos no da huérfano (tampoco `dom-3`, porque `%resource.descendants()` incluye a los contenidos);
  - con `contained.id min 1`, el nodo vacío da «found 0».

## 13. Implementación y datos variados (pasos 6 y 7, 29-11-2026)

- **Implementación (Sonnet):** `errata.go` (la errata), `normalize.go` y `shape.go` (el nodo vacío por identidad;
  un reemplazo no es un borrado), `structural.go` (`ValidateDataSkipping`), `validator.go`, `slicematch.go`
  (`conformer.check` y `lostTypeOf` con el tipo declarado), `slicematch/path.go` (`typeAt`: el nodo toma el tipo de la
  definición base de la posición, no el de la rebanada que lo restringe) y `cardinality.go`.
- **Desvíos del plan, aceptados:**
  - `cardinality.go` cuenta lo que el perfil declara bajo un elemento que contiene recursos (`contained.id min 1`),
    porque `p-idmin-noid` lo exige (HL7: «found 0»);
  - `PositionType` también registra el tipo declarado de un `{}` escrito en la fuente (`p-sprof-emptyobj`);
  - dos tests del 2a (`pkg/structural/invalid_resource_test.go`) afirmaban el borrado y ahora afirman el reemplazo.
- **Corregido en mis tests:**
  - el `godot` de un comentario;
  - `TestDom3ErratumOnLoadedCore` usaba `Questionnaire` en R5. R5 (y R6 6.0.0-snapshot1) publica 36 recursos
    canónicos (Questionnaire, ValueSet, CodeSystem, PlanDefinition…) sin ninguna `dom-*` en el snapshot, mientras
    que en R4 y R4B no falta ninguno. Va a la cola y al borrador A para HL7.
- **Caso agregado por M8c:** el perfil `sparams`, una rebanada cerrada de `Parameters`, que no tiene hijos obligatorios
  ni invariantes que fallen en vacío, así que solo el tipo puede rechazar el nodo. HL7 da `NotSlice` y `slice-min`.
  Quedan 135 casos, 14 perfiles y 1093 issues.
- **Datos reales** (`step7/real.sh` del 2b; ips, mcode, usc610 y core R4, R4B y R5, 11 374 archivos): 0 issues nuevos,
  0 perdidos y 0 veredictos cambiados; 160 s y 556 MB de RSS.
- **mhd:** idéntico al cierre del 2b.
- **Mutaciones** (`step7/mutations.py`, `step7/mut.txt`): mueren las 14 (M1–M11 con M8b, M8c y M9b), en unos 70 s.
  La primera corrida dejó viva a M8c; la mató el caso `sparams`.

## 14. Code review, ronda 1 (29-11-2026)

Codex llegó a su límite de uso dos veces sin completar la ronda (la primera, porque su sandbox no podía crear el
directorio de trabajo de Go). Con el sí del usuario, la hizo un revisor Opus independiente, sin mi razonamiento,
sobre una copia. Dejó un hallazgo medio y tres bajos.

| # | Sev. | Hallazgo | Resolución |
|---|------|----------|------------|
| 1 | media | Con `contained.id min 1`, HL7 declara `NotAllowed` los elementos del contenido que `Resource` no tiene (el `name` de una Organization). El oráculo lo descartaba como `other:` sin registrarlo. | **Aceptado.** Es un defecto de HL7: un contenido se valida contra su propio tipo (references.html#contained). `TestInvalidResourceContainedProfiledChildrenNotAllowed` fija las dos mitades. Va al borrador C para HL7. |
| 2 | baja | Ningún caso rebanaba una posición que no se repite, y la mutación «Ma» (el `{}` suelto sin tipo declarado) sobrevivía. | **Aceptado.** Se agregaron los perfiles `psl` y `bsl` (rebanadas cerradas por perfil `Parameters` en `Parameters.parameter` y `Bundle.entry`) con 5 cuerpos cada uno, medidos en HL7. Quedan 145 casos, 16 perfiles y 1186 issues. Ma muere. |
| 3 | baja | La recursión nueva de `cardinality.go` pasa como `owner` al contenedor y no al contenido. | **Aceptado sin test.** No se puede observar: los hijos de `Resource` no tienen elecciones, que es para lo único que se usa `Owner`. Se corrigió igual (`registry.ResourceOwner(m)`), por definición de `Instance.Owner`. |
| 4 | baja | Comentarios que todavía decían «se quita». | **Aceptado.** Corregidos en `shape.go` y `normalize.go`. |

Descartado antes de la ronda, con medición: un `{}` escrito en la fuente conserva sus diagnósticos, dentro de un
arreglo o como valor único, igual que en `546bd00`.

Mutaciones antes de la ronda 2 (`step7/mut-r1.txt`): mueren las 16, sumando Ma y Mb (el test de `NotAllowed` sin
buscar). `make check` en verde.

## 15. Code review, ronda 2 (29-11-2026): converge

Revisor Opus independiente, por el límite de Codex. No quedan hallazgos de severidad media o mayor, ni bajos nuevos.

Verificó:
- que el test de `NotAllowed` no puede pasar en vacío: con una sonda que escribe un valor mal tipado en esas rutas, gofhir informa ahí;
- que `ResourceOwner(m)` nil en el nodo vacío cae al scope raíz, sin panic;
- 7 mutaciones propias sobre el diff completo, que mueren todas (de 6 a 209 subtests cada una);
- que `contained` escrito como objeto equivale al arreglo, salvo `ARRAY_EXPECTED`, que coincide con HL7.

## 16. Cierre (29-11-2026)

- **ADR-005:** sección nueva, «la posición del recurso roto queda ocupada por un nodo vacío (incremento 2c)», y una
  nota en la del 2a.
- **Borradores A, B y C para HL7:** `closing/report-drafts.md`. Los publica el usuario.
- **Datos reales con el binario final** (`closing/real-summary.txt`, `closing/real/`): 0 issues nuevos, 0 perdidos y
  0 veredictos cambiados en 11 374 archivos; 186 s y 569 MB de RSS.
- **Mutaciones:** 16 de 16 muertas (`step7/mut-r1.txt`).
- **`make check`:** `closing/make-check.txt`.
- **A la cola (además del §7):**
  - los 36 recursos canónicos de R5 sin `dom-*` (borrador A);
  - el `NotAllowed` de HL7 (borrador C).
