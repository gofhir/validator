# El recurso inválido, incremento 2b: la referencia a una entry rota (v3)

Rama `fix/invalid-resource-2b`, desde `1c075a5` (#227). Viene del incremento 2a
([2026-11-28-invalid-resource.md](2026-11-28-invalid-resource.md) §13). El usuario partió el resto en dos (29-11-2026):

- **2b, este plan:** la referencia que se resuelve a una entry de un Bundle cuyo recurso no es un recurso.
- **2c, después:** los contenidos, válidos y rotos (`Resource_RES_ID_Missing`, `CONTAINED_ORPHAN_DOM3`).

Revisión previa: [evidence/2026-11-29-invalid-resource-2b/prior-review.md](evidence/2026-11-29-invalid-resource-2b/prior-review.md).
Sondas en `probes/` (14 casos), `probes/resolve/` (6) y `plan-r1/` (18 y el control `dup-valid-valid`), en R4,
R4B y R5, y `plan-r2/` (7). v1 → v2: la ronda 1 (§8); v2 → v3: la ronda 2 (§9).

## 1. El comportamiento de referencia (HL7 7.0.4)

Es igual en R4, R4B y R5 y en las formas de recurso roto probadas (sin `resourceType`, numérico, `"Foo"`, solo `id`, y `{}`).
Las únicas diferencias entre versiones son constraints de R5 (`bdl-3a`, `bdl-3c`), que gofhir ya da.

Una entry cuyo recurso no es un recurso **sigue existiendo como destino**: un nodo del tipo que declara su posición
(`Bundle.entry.resource`: `Resource`), sin hijos.

| Referencia a la entry rota | HL7 | gofhir `1c075a5` |
|---|---|---|
| URN, `Reference(Organization)` (`t-org-*`, `q-num`, `r-num`) | `Reference_REF_BadTargetType` en la Reference: «Found Resource, but expected one of ([Organization])» | `Bundle_BUNDLE_Not_Local` (warning) |
| URN, varios tipos (`q-gp-num`) | `BadTargetType`, «expected one of ([Practitioner, Organization, PractitionerRole])» | `Not_Local` |
| URN, `Reference(Any)` (`t-any-num`) | nada | `Not_Local`, **que HL7 no da** |
| `targetProfile` = `Resource` del core (`res-core-broken`) | nada | `Not_Local` |
| `targetProfile` = un perfil derivado de `Resource` con `meta` 1..1 (`res-profile-broken`) | `Reference_REF_CantMatchChoice`: el nodo vacío no se ajusta al perfil | `Not_Local` |
| `targetProfile` = un perfil derivado de `Resource` con una sola invariante (`plan-r2`, `inv-*-broken`) | `id.exists()` o `false`: `CantMatchChoice`; `true`: nada. La invariante se evalúa sobre el nodo vacío | `Not_Local` |
| entry con `"resource": {}` (`plan-r2`, `e-empty`, `e-empty-any`) | como cualquier entry rota: `BadTargetType`; con `Any`, nada | nada |
| relativa desde un `fullUrl` REST (`t-rel-num`, `tx-put-rel`) | `BadTargetType` | nada (el tipo sale de la URL) |
| `Reference.type` = `Organization` (`q-type-num`) | dos `BadTargetType`: «Found Resource…» y «Found Organization, but expected one of (Resource)» | `Not_Local` |
| agregación `bundled` (`q-num`) | se cumple: nada | `REFERENCE_AGGREGATION_MODE` (`NotFound_Bundle` para hl7diff) |
| la referencia sale de un Parameters o de un contenido de otra entry (`from-params`, `from-contained`) | `BadTargetType` | `Not_Local` |
| transacción con `request` POST (`tx-post`) | `BadTargetType` | `Not_Local` |
| con versión, `/_history/1` (`ver-broken`) | `Not_Local`: la entry rota no tiene `meta.versionId` | lo mismo (coincide) |
| controles: entry sin `resource` (`t-noresource`, `r-none`) o sin `fullUrl` (`tx-nofullurl`) | `Not_Local`; con `bundled`, `NotFound_Bundle` | lo mismo (coincide) |

**`fullUrl` duplicado** (`dup-*`): HL7 cuenta la entry rota como una coincidencia más.
`Bundle_BUNDLE_MultipleMatches` sale en `dup-broken-valid`, `dup-valid-broken` y `dup-broken-broken`. gofhir no
lo da, porque la entry rota no está en su índice.

**Bundle anidado** (`nest-inner-broken`): la entry rota del Bundle interno es el destino. HL7 da `BadTargetType` y no
sigue buscando en el Bundle externo, donde hay una Organization válida con el mismo `fullUrl`.

**FHIRPath `resolve()`** (`r-num`, constraints `irb-1` a `irb-5` del perfil `ir3-pat`): para HL7, `resolve()` devuelve
**un** nodo, el vacío.

- `count() = 0` es falso, `all(false)` es falso y `all($this is Organization)` es falso.
- `exists()` es falso y `empty()` es verdadero, pero eso no contradice lo anterior. El `exists()` y el `empty()` de HL7
  no cuentan un ítem que no tiene valor (`FHIRPathEngine.java:6319`, `!f.isEmpty()`; `:7261`, `ElementUtil.isEmpty`).
- La librería que usa gofhir, `gofhir/fhirpath` v1.16.6, hace lo mismo (`funcs/existence.go:103` y `:113`,
  `holdsAValue`). Con un nodo vacío da los cinco resultados de HL7 (sonda de la ronda 2, §9). No hay divergencia.

Además, en mhd 11 y 13 HL7 da `BadTargetType` en el `item` de la List SubmissionSet que apunta a la entry rota, y de ahí
la cascada: la List no se ajusta al perfil, `NotSlice` en `entry[0]` y `Minimum_SLICE`.

**Especificación.** bundle.html#references: una referencia dentro de un Bundle se resuelve contra los `fullUrl` de sus
entries, y si hay varias coincidencias «it is ambiguous which is correct». ElementDefinition.type.targetProfile
limita el tipo del destino. json.html#resources: el objeto sin `resourceType` válido no es un recurso (incremento 2a).
Que la entry siga siendo un destino, un nodo del tipo de su posición, es la lectura de HL7. La especificación no dice
otra cosa, y es la única lectura coherente con `bdl-5`: la entry está escrita, con su `fullUrl`.

**gofhir/server (congelado):** no valida, delega en `validator/v2` v2.1.0. Se descarta.

## 2. Diseño

Un solo modelo para todos los consumidores: **la entry rota es una entry con un destino vacío, del tipo de su
posición**. Todos los consumidores la ven igual: la fase de referencias, FHIRPath `resolve()` y el resolvedor del
slicing.

### 2.1 Qué es una entry rota: un solo predicado

La entry es rota si su recurso es un objeto que no es un recurso según el registro: el mismo predicado que usa
`Normalize` (`isResource`: `resourceType` es un string que el registro conoce). El predicado pasa al registro
(`registry.IsResource(m)`), y lo usan `structural`, el clasificador del índice (§2.2) y `slicematch.IsResource`, que
hoy solo exige un string no vacío.

Hay dos caminos de entrada, con un mismo resultado (hallazgo 3):

- **Validación completa** (`validator.Validate`): `Normalize` ya quitó el objeto. Para que no se pierda, registra cada
  objeto roto que quita: el objeto que lo tenía, la clave y el tipo declarado de la posición
  (`ElementDefinition.type.code`, que `Normalize` ya tiene resuelto en `holdsNoResource`). Lo registra en los sitios
  donde quita un objeto roto:
  - el ítem de un arreglo (`dropResource`);
  - el elemento que se repite escrito como objeto (`shape.go:105`);
  - el elemento que no se repite (`shape.go:127`).

  El arreglo escrito para un elemento que no se repite (`shape.go:90`) es un error de forma, no un recurso roto, y
  no se registra (hallazgo 4).

  El objeto vacío (`"resource": {}`) no se quita: `Normalize` lo deja, con su error (`shape.go:118-121`,
  `edits.empty`), y no pasa por la línea 127 (ronda 2, hallazgo 3). Por eso el clasificador de la validación completa
  mira dos cosas: lo que `Normalize` registró como quitado, y los objetos que siguen en la posición pero no son un
  recurso según `registry.IsResource`. Para los dos, el tipo es el declarado de la posición. Se expone `Normalized.LostResource(holder map[string]any, key string) (typeName
  string, ok bool)`. El registro es genérico, por objeto y clave, y 2c lo usará para los contenidos.
- **API directa de `pkg/reference`** (`ValidateData*`, `WithContainer`, sin `Normalize`): el objeto roto sigue en el
  mapa. El clasificador lo reconoce con `registry.IsResource`, y toma el tipo declarado del `ElementDefinition` de la
  posición en el snapshot del Bundle.

### 2.2 El índice del Bundle

`bundleref.Index` indexa cada entry por `fullUrl`. Una entry rota se indexa también, con **un destino vacío propio**:
un `map[string]any{}` nuevo por entry. El índice guarda además el tipo declarado de ese destino
(`Index.LostType(target) (string, bool)`, por dirección).

Como el destino vacío está en `byFullURL`, `Matches` y `Find` lo cuentan:

- **Ambigüedad:** una entry válida y una rota con el mismo `fullUrl` son dos coincidencias, y dan
  `MultipleMatches`, como en HL7 (`dup-*`).
- **Sin pasar al Bundle externo:** la entry rota es una coincidencia, así que `ResolveFrom`
  (`constraint/resolver_adapter.go:92`) y el resolvedor del slicing (`validator/slicematch.go:515`) se detienen en el
  Bundle interno (`nest-inner-broken`).
- **Versión:** el destino vacío no tiene `meta.versionId`, así que `OfVersion` lo descarta (`ver-broken`).
- **Sin `fullUrl`:** no se indexa, como hoy (`tx-nofullurl`).

El clasificador llega por el contexto (`bundleref.WithClassifier(ctx, …)`): `validator.go` lo pone después de
`Normalize`, a partir de `n.LostResource`. Sin él, en la API directa, `pkg/reference` arma el suyo desde el registro
(§2.1).

### 2.3 Los consumidores

**Fase de referencias** (`pkg/reference/reference.go`). Cuando el destino es un destino vacío (`LostType`):

1. **Tipo del destino** = el tipo declarado (`Resource`), y no el de la URL ni el de `Reference.type`.
   `validateTargetProfile` lo compara con `targetProfile`:
   - con tipos restringidos, `REFERENCE_INVALID_TARGET` («Found Resource») en la Reference;
   - sin `targetProfile` (`Any`) o con el `Resource` del core, nada.
2. **Perfil derivado de `Resource`** (hallazgo 6 de la ronda 1): el destino vacío se comprueba contra los perfiles
   de restricción de su tipo como cualquier destino (`checkTargetConformance`). Se comprueban la cardinalidad y las
   invariantes. Un nodo vacío no cumple `meta` 1..1 ni `id.exists()`, y da `CantMatchChoice`, como HL7
   (`res-profile-broken`, `inv-*-broken`). Contra el `Resource` del core no se comprueba nada, como hoy con cualquier
   destino cuyo perfil es la definición base (`reference.go:860`). Hoy hay dos cosas que lo impiden, y el plan las
   cambia (ronda 2):
   - **El Scope.** `checkTargetConformance` sale si `scopeindex.Resolve` no da Scope (`reference.go:878-881`), y
     `Resolve` rechaza un mapa sin `resourceType` (`scopeindex.go:271`). El destino vacío se registra en el índice de
     Scopes al armar el índice del Bundle, con su identidad de mapa: `Resource` y `RootResource` son él mismo, y
     `Container` y `Outer`, los de su entry. Así, `Resolve` lo encuentra por su dirección, como a cualquier recurso.
   - **El tipo.** `constraint.Validate` salta un recurso cuyo `RootName` es vacío (`constraint.go:276`,
     `registry.go:91-98`). El tipo declarado llega a la evaluación de conformidad explícito, desde `LostType`, sin
     agregar un hijo `resourceType` visible: FHIRPath sigue viendo un nodo sin hijos.
3. **`Not_Local`:** la URN se encontró en el Bundle, así que no se informa.
4. **Agregación `bundled`:** la entry está en el Bundle, así que se cumple.
5. **`Reference.type`** = `Organization` con destino `Resource`: `REFERENCE_TYPE_MISMATCH`. HL7 da un segundo
   `BadTargetType`, y hl7diff junta los dos en la familia `reference-target`. Se valida que gofhir dé dos errores de
   esa familia en la Reference, como HL7.

**FHIRPath `resolve()`** (`constraint/resolver_adapter.go`) devuelve el destino vacío: un nodo sin tipo ni hijos.
Con él, `irb-1` a `irb-5` dan lo mismo que en HL7 (§1), y el test lo exige sin excepciones.

**Slicing** (`validator/slicematch.go:515`): ya trata un destino que no es un recurso como sin destino
(`!slicematch.IsResource(res)`). Así sigue, y ahora además detiene la búsqueda en el Bundle externo.

### 2.4 Lo que no cambia

- Contenidos (`#id`): son el 2c.
- La resolución ambigua no tiene destino, como hoy (bundle.html#references). HL7 toma una de las coincidencias, y no
  la misma en las dos fases: FHIRPath toma la primera y la fase de referencias, la última (`dup-valid-broken`,
  `dup-broken-valid`). Pasa igual con dos entries válidas (`plan-r1/dup-valid-valid`), así que la divergencia es
  previa y va a la cola (§7).

## 3. Criterio de salida

1. Los casos de §4 coinciden con HL7 7.0.4 en R4, R4B y R5, comparados como multiconjuntos por ruta. Se comparan:
   - los errores de las familias `reference-target`, `reference-aggregation` y `Bundle_BUNDLE_MultipleMatches`;
   - `Not_Local` (warning);
   - las constraints, salvo una sola excepción listada en el test con su motivo: la resolución ambigua de HL7 (§2.4),
     que es previa.
2. mhd 11 y 13 (`ihe.iti.mhd#4.2.5`): aparece `BadTargetType` en el `item`. Se mide si la cascada (`NotSlice` en
   `entry[0]`, `Minimum_SLICE`) sale sola. Si no sale, se analiza antes de seguir; no se fuerza.
3. Datos reales (los mismos 11.374 archivos del 2a): ningún issue nuevo ni perdido.
4. Mutaciones de los oráculos, todas detectadas (§5).
5. `make check` en verde.

## 4. Tests (paso 5)

Esperados desde las salidas de HL7, generados por un script del repo (como en 2a), nunca desde gofhir.

- `pkg/validator/testdata/invalid_resource_2b/`: los casos de las sondas (`t-*`, `q-*`, `r-*`, `dup-*`, `nest-*`,
  `tx-*`, `from-*`, `res-*`, `ver-*`) y además:
  - las seis formas de recurso roto (sin tipo, numérico, objeto, `""`, `"Foo"`, `{}`) × URN y relativa;
  - los perfiles derivados de `Resource` de `plan-r2` (`inv-id`, `inv-true`, `inv-false`) con destino roto;
  - batch, además de transacción;
  - un Bundle anidado dentro de un Parameters;
  - control negativo: `"resource": [{…}]` en una entry (error de forma, no recurso roto: se espera `Not_Local`, a
    confirmar con HL7).
- Test de `pkg/structural`: `LostResource` en los tres sitios de §2.1, no en el arreglo para un elemento que no se
  repite, y no con un recurso válido.
- Test de `internal/bundleref`: el destino vacío con URN, relativa, versión, `fullUrl` duplicado y Bundle anidado;
  sin clasificador, el índice como hoy.
- Test de `pkg/reference` por la API directa (`ValidateDataWithBundle` sobre el mapa sin normalizar): el mismo
  resultado que la validación completa en `t-org-*`, `t-any-num`, `q-num` y `e-empty`.
- Test de que la conformidad del destino vacío **se evalúa**: con un perfil derivado de `Resource` cuya invariante es
  `false`, el conformador corre (sonda del validador) y la referencia da `CantMatchChoice`. Con `true`, no da nada.

## 5. Validación con datos variados (paso 7)

- Datos reales: IPS, mCODE, US Core 6.1.0 y los ejemplos de core R4, R4B y R5, contra `1c075a5`.
- mhd: los 13 grupos de la evidencia de 2a.
- Mutaciones (en una copia), al menos:
  - `LostResource` siempre falso;
  - el clasificador de la API directa siempre falso;
  - el tipo declarado cambiado por el de la URL;
  - `OfVersion` aceptando el destino vacío;
  - `Not_Local` informado aunque el destino sea vacío;
  - la agregación sin el destino vacío;
  - el destino vacío fuera de `Matches` (ambigüedad y Bundle externo);
  - entries sin `resource` clasificadas como rotas;
  - el arreglo de `shape.go:90` registrado como recurso roto;
  - `checkTargetConformance` sin correr para el destino vacío;
  - el destino vacío sin registrar en el índice de Scopes;
  - el tipo declarado sin llegar a `constraint.Validate` (las invariantes saltadas);
  - el objeto vacío `{}` fuera del clasificador.

## 6. Excepciones, ADR y dependencias

- Ningún nombre hardcodeado nuevo: el tipo sale del `ElementDefinition` de la posición. Las claves del Bundle
  (`entry`, `resource`, `fullUrl`) ya están en `bundleref`, y el `"Resource"` de `typeMatchesProfiles`
  (`reference.go:914`) ya existe; ninguno de los dos se toca.
- ADR-005 suma un párrafo: el objeto roto sigue siendo un destino de referencia, vacío y del tipo de su posición,
  para todos los consumidores.
- Sin dependencias nuevas.

## 7. Cola (fuera de este incremento)

- **Resolución ambigua en HL7:** FHIRPath toma la primera coincidencia y la fase de referencias, la última. gofhir
  no resuelve ninguna (`dup-*`, `dup-valid-valid`). Es previo.
- `res-profile-valid`, `inv-id-valid`, `inv-false-valid`: una Organization válida contra un perfil derivado de
  `Resource`. HL7 da `BadTargetType` («Found Organization, but expected one of ([Resource])»); gofhir,
  `CantMatchChoice`. Es previo.
- `BUNDLE_ENTRY_URL_MATCHES_NO_ID` (`t-rel-num`, `tx-put-rel`): ver si gofhir lo da para recursos válidos.
- 2c: los contenidos.

## 8. Ronda adversarial 1 (Codex, 29-11-2026)

| # | Hallazgo | Resolución |
|---|---|---|
| 1 (alta) | El criterio de salida exige las constraints, pero v1 dejaba `irb-2` en la cola sin explicarlo | **Aceptado.** Las sondas `irb-1` a `irb-5` (`plan-r1`, `r-num`) muestran que HL7 devuelve un nodo vacío. `resolve()` pasa a devolverlo (§2.3). La excepción por `exists()` y `empty()` que v2 preveía cayó en la ronda 2 |
| 2 (alta) | Un índice aparte pierde la ambigüedad y deja pasar al Bundle externo | **Aceptado.** Confirmado: `dup-*` dan `MultipleMatches` en HL7, y en `nest-inner-broken` HL7 no pasa al externo. El destino vacío va en `byFullURL` (§2.2) |
| 3 (media) | La API directa y los contenedores externos quedan con otro contrato | **Aceptado.** Un predicado en el registro y un clasificador para la API directa, con un test que compara los dos caminos (§2.1, §4) |
| 4 (media) | El caso «singleton envuelto» de v1 ejercía otra rama | **Aceptado.** Confirmado en `shape.go:90` frente a `:105`. Se registra la rama del elemento que se repite escrito como objeto; el arreglo queda como control negativo (§2.1, §4) |
| 5 (media) | Las versiones y los contextos estaban poco muestreados | **Aceptado.** Se sondearon transacciones, la falta de `fullUrl`, Parameters, contenidos y un Bundle anidado en las tres versiones. Solo difieren `bdl-3a` y `bdl-3c` de R5 (§1). Batch y un Bundle dentro de Parameters van a los tests (§4) |
| 6 (media) | El atajo de `Resource` deja sin comprobar un perfil derivado de `Resource` | **Aceptado.** HL7 comprueba el nodo vacío contra el perfil (`res-profile-broken`: `CantMatchChoice`), y nada contra el `Resource` del core (`res-core-broken`). Pasa a §2.3, punto 2 |

## 9. Ronda adversarial 2 (Codex, 29-11-2026)

| # | Hallazgo | Resolución |
|---|---|---|
| 1 (alta) | El destino vacío no llega a la conformidad: `checkTargetConformance` sale sin Scope (`reference.go:878-881`), y `scopeindex.Resolve` rechaza un mapa sin `resourceType` (`scopeindex.go:271`) | **Aceptado**, confirmado en el código. El destino vacío se registra en el índice de Scopes (§2.3, punto 2), y un test exige que el conformador corra |
| 2 (media) | Aun con Scope, las invariantes no corren: `constraint.Validate` salta con `RootName` vacío (`constraint.go:276`) | **Aceptado**, confirmado en el código y con HL7 (`plan-r2`): `inv-id-broken` y `inv-false-broken` dan `CantMatchChoice`, e `inv-true-broken`, nada. El tipo declarado llega explícito, sin un hijo visible (§2.3, punto 2) |
| 3 (media) | `"resource": {}` no se quita y escapa al registro de `Normalize` (`shape.go:118-121`) | **Aceptado**, confirmado: HL7 da `BadTargetType` en `e-empty` (`plan-r2`). El clasificador mira también los objetos que quedan y no son un recurso (§2.1) |
| 4 (media) | `gofhir/fhirpath` v1.16.6 ya da `exists()` = falso y `empty()` = verdadero con un nodo vacío, como HL7: la excepción de v2 no tiene motivo | **Aceptado**, confirmado en `funcs/existence.go:103` y `:113`. Se quitan la excepción, la observación a HL7 de §7 y la frase de §1 que atribuía la diferencia a la especificación. El test exige `irb-1` a `irb-5` sin excepciones |

## 10. Ronda adversarial 3 (Codex, 29-11-2026): converge

Sin hallazgos de severidad media o mayor. Codex confirmó que las resoluciones de la ronda 2 son factibles, y precisó
tres puntos de implementación que entran en §2.3:

- **Scope del destino vacío.** El índice de Scopes se arma antes que los índices de Bundle (`validator.go:779` y
  `:783`), y estos se crean bajo demanda (`bundleref.go:182`). Hace falta una vía nueva para insertar el destino
  vacío. Además, `Resolve` tiene que buscar primero por identidad, porque hoy el predicado de recurso va antes de la
  búsqueda (`scopeindex.go:271`). Un mapa nuevo por entry, guardado por identidad, respeta el invariante «un map, un
  Scope» (`scopeindex.go:34`, `:82`).
- **Tipo declarado.** `identify()` acepta mapas sin `resourceType` (`slicematch.go:328`, `:339`). El tipo viaja por
  `valueScope` y las opciones de `constraint` (`slicematch.go:427`, `:477`) y reemplaza a `RootName` en la guarda y en
  el recorrido (`constraint.go:276`, `:309`).
- **Objeto vacío retenido.** El clasificador cubre la rama que deja `{}` (`shape.go:118-121`).

## 11. Tests (paso 5, 29-11-2026)

El usuario aprobó v3 (29-11-2026).

- Casos y perfiles: `pkg/validator/testdata/invalid_resource_2b/`, 52 casos y 10 perfiles, generados por
  [`tests/mk_cases.py`](evidence/2026-11-29-invalid-resource-2b/tests/mk_cases.py). HL7 7.0.4 corrió con
  [`tests/run_hl7.sh`](evidence/2026-11-29-invalid-resource-2b/tests/run_hl7.sh) (salidas en `tests/hl7-<v>.json`), y
  [`tests/summarize.py`](evidence/2026-11-29-invalid-resource-2b/tests/summarize.py) los resume en `expected.json`.
  Entre R4 y R5 solo difieren `bdl-3a` y `bdl-3c`.
- `pkg/validator/invalid_resource_2b_test.go`:
  - `TestInvalidResourceTargetMatchesHL7`: la validación completa, como multiconjuntos de los tipos de §3, en las
    tres versiones. Ignora, en los dos lados, las divergencias previas de §7 (`ir2bIgnored`): la referencia ambigua
    en `dup-*` y una Organization válida contra un perfil derivado de `Resource`. Exige además que el destino roto
    se informe como `'Resource'` («Found Resource» de HL7).
  - `TestInvalidResourceTargetDirectAPI`: la API directa de `pkg/reference` sobre el mapa sin normalizar, en los
    tipos `reference-target`, `not-local` y `multiple-matches`.
- Línea base en rojo ([`tests/red.txt`](evidence/2026-11-29-invalid-resource-2b/tests/red.txt)):
  - `MatchesHL7`: fallan 120 subtests y pasan 36, que son 12 controles en las tres versiones.
  - `DirectAPI`: fallan 48 y pasan 27. Pasan los controles y los casos donde el objeto roto sigue en el mapa y ya
    coincide: `f-any-*` y `dup-broken-broken`.
- Los tests unitarios de §4 (`structural`, `bundleref`, el conformador invocado) dependen de API nueva y los escribe
  la implementación, con los valores de este plan.

## 12. Implementación y validación (pasos 6 y 7, 29-11-2026)

**Implementación** (Sonnet, sobre el plan v3). Dos desvíos, revisados:

1. `slicematch.IsResource` sigue siendo sintáctico (un `resourceType` string no vacío). `slicematch` y `scopeindex`
   no tienen el registro a mano. El predicado del registro (`registry.IsResource`) lo usan `structural` y el
   clasificador. Como en el slicing el objeto roto ya llega quitado por `Normalize` (2a) o clasificado, no cambia
   ningún resultado de §4.
2. El destino vacío se registra en el índice de Scopes cuando se arma el índice del Bundle (`bundleref.WithAdopter`,
   instalado por `scopeindex.With`), no al comprobar la conformidad. Así lo ven todos los consumidores.

Nota para 2c: `checkItems` registra el ítem roto de un arreglo por objeto y clave, no por índice (`shape.go:165`). Con
`Bundle.entry.resource`, que no se repite, da igual; para `contained` habrá que registrar el índice.

**Tests:** `TestInvalidResource*` en verde (485 subtests, [`tests/green.txt`](evidence/2026-11-29-invalid-resource-2b/tests/green.txt));
`GOTOOLCHAIN=go1.25.13 make check` en verde.

**Datos reales** (`step7/real/*.rep`, `real.sh` de `2026-11-18-definition-layers-descent/step7/`, base `1c075a5`):
11.374 archivos, ningún issue nuevo ni perdido, ningún veredicto cambiado. La corrida tardó 140 s, con un RSS máximo de
609 MB (`step7/real/time.txt`).

**mhd** (`step7/mhd/`, los 19 grupos, base frente a la rama, `-package ihe.iti.mhd#4.2.5`): solo cambian los grupos 11
y 13. Aparecen `BadTargetType` («'Resource'»), el `NotSlice` de `entry[0]` y `Minimum_SLICE` de SubmissionSet, y
desaparece el `Not_Local`. La cascada sale sola, y los errores de los dos grupos coinciden uno a uno con los de HL7
(`cmp-head.txt`).

**Mutaciones** ([`step7/mutations.py`](evidence/2026-11-29-invalid-resource-2b/step7/mutations.py), resultado en
`step7/mut.txt`): mueren 18 de 18, con `-failfast` y el paquete más barato primero. La corrida entera tarda unos 75 s.

## 13. Code review (paso 8)

### Ronda 1 (Codex, 29-11-2026)

| # | Hallazgo | Resolución |
|---|---|---|
| 1 (alta) | El índice cacheado conserva el clasificador de quien lo armó primero. Si `constraint.ResolveFrom` arma el índice sin clasificador en un store compartido, la fase de referencias lo reutiliza y no informa `REFERENCE_INVALID_TARGET` | **Confirmado** con la reproducción de Codex (falla en la copia). La clave del store suma la identidad del clasificador (`classifierBox`): sin clasificador, el índice es el de siempre. Test: `TestInvalidResourceIndexCacheOrder`, con los dos órdenes en R4, R4B y R5, y `TestIndexOfKeyedByClassifier` |
| 2 (media) | Los destinos vacíos solo se adoptan en el índice de Scopes al armar el índice. En un acierto del caché, otra llamada directa con su propio índice de Scopes no resuelve el Scope, y se salta la conformidad | **Confirmado** con la reproducción. `IndexOf` ofrece los destinos vacíos al adoptante también en un acierto, y `AdoptEntry` es idempotente. El clasificador por defecto de la API directa se arma una vez por `reference.Validator` (`ShareClassifier`), así que dos llamadas comparten el índice. Tests: `TestInvalidResourceAdopterAcrossCalls` (con un conformador que cuenta y con el real) y `TestIndexOfAdoptsOnCacheHit`. Con la adopción en el acierto desactivada, los dos tests del validador fallan |

Codex escribió sus pruebas en `/tmp/ir2b-review`, fuera de la copia que se le dio. No tocó el repo.

**Mutaciones antes de la ronda 2** (`step7/mut-r1.txt`): mueren 20 de 20.

- Son las 18 anteriores, más M19 (la clave del caché sin el clasificador) y M20 (sin adoptar en un acierto).
- M3 cambió de fragmento con el arreglo, y se corrió aparte después de actualizarlo.
- No hay mutación para el clasificador armado en cada llamada ni para quitar la idempotencia de `AdoptEntry`: los dos
  cambios solo cuestan tiempo, no cambian ningún resultado.

### Ronda 2 (Codex, 29-11-2026)

| # | Hallazgo | Resolución |
|---|---|---|
| 1 (media) | En cada acierto del caché, `IndexOf` vuelve a ofrecer todos los destinos vacíos con `store.mu` tomado: cada consulta cuesta O(entries rotas) | **Confirmado** con el benchmark de Codex: 138 ns con 1 entry rota y 457 µs con 10.000. El adoptante pasa a ser una interfaz (`bundleref.Adopter`, que implementa `scopeindex.Index`), y cada índice guarda a cuáles ya les entregó sus destinos vacíos (`served`). La entrega se hace una vez por adoptante y fuera de `store.mu`. `BenchmarkIndexOfCacheHitBrokenEntries` da 30 ns, sin asignaciones, con 1, 100, 1.000 y 10.000 entries rotas. Test: `TestIndexOfOffersTargetsOncePerAdopter` |

Lo demás que se le pidió revisar salió sin hallazgos: compartir el clasificador, el crecimiento del store durante una
validación, los Bundles anidados, los contextos del conformador y el orden de los locks. Las pruebas con `-race` y la
adopción concurrente pasaron.

**Mutaciones antes de la ronda 3** (`step7/mut-r2.txt`): mueren 21 de 21. Se suma M21 (entregar en cada consulta), y M20
se reescribió para el código nuevo.

### Ronda 3 (Codex, 29-11-2026): converge

Sin hallazgos de severidad media o mayor. Codex revisó cuatro cosas:

- **Orden de los locks:** `offer` toma `Index.mu` después de soltar `store.mu`, y ningún camino de `scopeindex` con su
  mutex tomado llama a `bundleref`.
- **Memoria:** `served` vive lo que vive el store, una validación.
- **Camino sin store:** se adopta antes de devolver el índice.
- **Concurrencia:** una prueba temporal con `-race`, 64 llamadas concurrentes y dos adoptantes, con store y sin él.

## 14. Cierre (paso 9, 29-11-2026)

Corrido con el código final, después de la ronda 2:

- `GOTOOLCHAIN=go1.25.13 make check` en verde
  ([`closing/make-check.txt`](evidence/2026-11-29-invalid-resource-2b/closing/make-check.txt)).
- Datos reales (`closing/real/*.rep`): 11.374 archivos, ningún issue nuevo ni perdido, ningún veredicto cambiado.
- mhd: el mismo resultado que en el paso 7 (§12). Los grupos 11 y 13 coinciden con HL7, cascada incluida.
- Mutaciones: mueren 21 de 21 (`step7/mut-r2.txt`).
- ADR-005 suma la sección «la entry rota sigue siendo un destino de referencia».

Criterio de salida (§3): se cumplen los cinco puntos.

Pendiente, en la cola (§7): la resolución ambigua de HL7; una Organization válida contra un perfil derivado de
`Resource`; `BUNDLE_ENTRY_URL_MATCHES_NO_ID`. Sigue el **2c**, los contenidos (`id` obligatorio, `CONTAINED_ORPHAN_DOM3`),
y para él queda la nota de §12: `checkItems` registra el ítem roto por objeto y clave, no por índice.
