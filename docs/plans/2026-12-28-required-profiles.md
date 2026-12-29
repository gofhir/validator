# #255, quinto PR: perfiles que se piden y no se pueden usar

Rama `fix/required-profiles`, desde `44e2c412`. Sigue a [2026-12-28-required-packages-and-profiles.md](2026-12-28-required-packages-and-profiles.md),
donde Roberto decidió: error por defecto, sin opción nueva, y salida 2 del CLI.

## 1. Revisión previa

**Especificación.** Operación `$validate` (`resource-operation-validate.html`, R4, R4B y R5), parámetro `profile`: «If a profile is nominated,
and the server cannot validate against the nominated profile, it SHALL return an error». No dice lo mismo de `meta.profile`, que
el recurso declara. Un canonical con versión se refiere a esa versión (`references.html#canonical`).

**Medido, R4.** gofhir en `44e2c412` con `Validate`; HL7 7.0.10 con `-tx n/a`.

| Caso | gofhir | HL7 |
|---|---|---|
| perfil pedido que no existe | warning, válido | excepción, no valida, salida 1 |
| perfil pedido con otra versión que la cargada | warning, válido | excepción, no valida, salida 1 |
| uno que existe y uno que no | warning más los errores del primero | excepción, no valida, salida 1 |
| pedido sin snapshot posible (su base no está) | issue de error, y valida contra el tipo base | issue de error, salida 1 |
| pedido que no existe y JSON roto | `Invalid JSON` | excepción por el perfil, antes de leer el recurso |
| pedido que no existe, modo delete | válido, sin aviso | no aplica |
| pedido que no existe y también en `meta.profile` | dos warnings | no medido |
| perfil pedido de otro tipo (`HumanName`, o de Patient para un Observation) | `HumanName`: errores engañosos; Observation: no medido | issue de error del recurso, salida 1 |
| IG pedida (`ValidateWithIG`) sin paquete cargado | warning, válido | no existe esa opción |
| IG pedida, con un perfil del tipo sin snapshot | issue de error | no existe esa opción |

**Leído en el código.**
- `ResolveByCanonical` descarta el error del `ProfileResolver`: una base de datos caída se informa como «no definition with its url is loaded».
- `resolveIGProfiles` pasa solo la URL de cada perfil de la IG, y luego se resuelve a la versión más alta cargada: con dos versiones de la
  IG cargadas, pedir la antigua valida contra la nueva.
- `explicitProfiles` guarda la URL sin versión: si se pide `X|1` y el recurso declara `X|2`, el segundo cuenta como pedido.
- El servidor congelado llama a `Validate` y devuelve el error de Go tal cual («Returns error only for unexpected failures»).

## 2. Plan v2 (después de la ronda adversarial, §4)

1. **`Validate` devuelve un error, sin `Result`,** si un perfil pedido (`WithProfile`, `ValidateWithProfile`, `ValidateWithCanonicalProfile`) no
   se puede usar: no existe, no está en la versión que fija o no tiene snapshot posible. Nombra todos los que fallan, con su motivo.
   Se comprueba antes de leer el recurso, en todos los modos: el resultado no depende del recurso. Va antes que un JSON roto, como en HL7.
   Se resuelve con las mismas funciones que la validación: una base fijada (`Base|1`) o ausente no impide usar un perfil con snapshot.
2. **Error reconocible:** `ErrRequestedProfile`, para `errors.Is`. Conserva la causa, también la del `ProfileResolver`.
   El fallo del resolvedor también se propaga al generar un snapshot (la base y los perfiles de los tipos): hoy, durante la caída, un tipo con
   perfil puede quedar con su tipo base, y ese snapshot más débil se guarda para las llamadas siguientes.
3. **IG de la llamada:** si no hay ningún paquete cargado con ese `nombre#versión`, el mismo error. Si está cargado y no trae perfiles
   (uno solo de terminología), sigue el warning. Si trae un perfil del tipo del recurso que no tiene snapshot posible, error, que en este caso
   solo se conoce después de leer el recurso. Si no trae perfiles de ese tipo, se valida contra el tipo base, como hoy.
4. **La definición exacta:** los perfiles de la IG se usan tal como los trae ese paquete, y «pedido expresamente» se decide por la
   definición resuelta y no por la URL.
5. **`meta.profile` no cambia:** warning si no existe, issue de error si no tiene snapshot.
6. **Un snapshot sin elementos cuenta como ausente** (`StructureDefinition.snapshot.element` es 1..*): se genera del diferencial, como en HL7. Hoy
   se usa vacío y no aplica ninguna regla.
7. **`CheckProfiles(ctx, opts...) error`,** pública, hace la comprobación del punto 1; `Validate` usa la misma. El CLI la llama después de `New` y
   antes de leer archivos: error en stderr, salida 2 y stdout vacío. Un servidor puede llamarla al arrancar.
8. **`New` no comprueba los perfiles de `WithProfile`:** un `ProfileResolver` puede tenerlos después, y `New` no recibe contexto.
9. Documentación en inglés y español.

**Fuera:**
- El perfil de otro tipo que el recurso, pedido o declarado: es grave y va en el PR siguiente (§5).
- DELETE con id inválido, y la sintaxis de `ValidateWithIG` sin versión.
- La versión parcial de R5 (`X|1.2` por `1.2.3`), que el registro no admite: hoy avisa y no valida; pasa a ser error. Se propone aparte.

**Dependencias nuevas:** ninguna. **Excepciones a la regla 5:** ninguna.

## 3. Tests, en R4, R4B y R5

- Cada fila de la tabla, por cada una de las tres formas de pedir, más: varios que fallan (se nombran todos), el mismo pedido y declarado, JSON
  roto, tipo desconocido, delete, `-strict`.
- `ProfileResolver` que falla (la causa se conserva), que no lo tiene y que lo entrega; contexto cancelado antes y durante la consulta. Después
  de la caída, el mismo validador, también con llamadas concurrentes, aplica todas las reglas: la base y el perfil de un tipo.
- Snapshot vacío; snapshot publicado con la base ausente (se usa) contra diferencial con la base ausente (error); base fijada con versión.
- IG: no cargada, cargada sin perfiles, sin perfiles del tipo, con uno sin snapshot, y dos versiones cargadas pidiendo la antigua.
- `X|1` pedido y `X|2` declarado: solo el primero cuenta como pedido, visto en la fuente que nombra la invariante.
- `meta.profile` en los mismos casos: igual que antes.
- CLI: salida 2, stdout vacío, en texto y JSON, con varios archivos, el primero ilegible.
- Cambian tres tests que esperan el warning: `ig_test.go` y dos filas de `strict_mode_test.go`.

**Criterio de salida:** los tests anteriores, mutaciones todas detectadas, corpus idéntico (no pide perfiles), y costo medido sin perfil pedido
(sin asignaciones nuevas) y con uno.

## 4. Ronda adversarial del plan (Codex, 28-12-2026)

Reproducidos por mi cuenta, salvo donde se dice.

| # | Hallazgo | Resolución |
|---|---|---|
| 1 alta | un perfil de otro tipo reemplaza la definición del tipo del recurso, y uno inválido pasa por válido | confirmado, y también con `meta.profile`; PR propio (§5) |
| 2 alta | un snapshot sin elementos no aplica nada | aceptado (punto 6); HL7 lo genera del diferencial |
| 3 alta | una caída del resolvedor puede dejar guardado un snapshot más débil | aceptado (punto 2); leído en `typeSnapshots`, se probará con un test antes de corregir |
| 4 alta | R5 admite la versión parcial | límite anterior del registro; queda fuera y se propone aparte |
| 5 alta | la definición exacta de una IG hereda de la base más nueva | rechazado: esa base se nombra sin versión, y la especificación pide la más reciente. Reproducido; una base con versión sí se respeta |
| 6 media | la comprobación previa puede rechazar un perfil usable | aceptado (punto 1 y tests) |
| 7 media | «pedido» se ve en la fuente de la invariante, no en el número de errores | aceptado (test) |
| 8 media | el CLI puede imprimir antes de salir con 2 | aceptado: `CheckProfiles` antes de leer archivos (punto 7) |

## 5. El PR siguiente: perfiles de otro tipo

Medido en R4 con `{"resourceType":"Observation"}`, que tiene dos errores contra su tipo (faltan `status` y `code`):

| Caso | gofhir `44e2c412` | HL7 7.0.10 |
|---|---|---|
| pide el perfil Patient | 0 errores | 1 error: el tipo del perfil no es el del recurso |
| declara Patient en `meta.profile` | 0 errores | los 2 errores de su tipo |
| pide DomainResource | 0 errores | 1 error: el tipo no coincide |

Hace falta su propio plan: qué se informa con `meta.profile`, los tipos ancestros y la validación contra el tipo del recurso.

## 6. Implementación (28-12-2026)

- `pkg/validator/requested_profiles.go` (nuevo), `explicit_profiles.go`, `validator.go`; `pkg/registry` (`FetchByCanonical`, `HasPackage`, snapshot
  vacío, fallas del resolvedor en el snapshot); `cmd/gofhir-validator/main.go`; documentación en inglés y español.
- **Un test pasaba sin comprobar su perfil:** `TestReviewR2LayersChildrenAreWalkedBeforeTheOwnChildren` pedía `…/r2/p10b`, que no existe (es `…/hm/p10b`),
  y solo salía el warning. Las instancias lo declaran en `meta.profile`, así que el resultado era el correcto; ahora no pide nada.
- **Mutaciones,** sobre el código final (después de la ronda 3), con un control sin mutación por paquete, todos en verde: 54, caen 53. Sobrevive la que
  quita `vs == nil` de `ExplicitProfile`, que ya estaba antes: no cambia ningún resultado probado. Las cifras de las rondas 1 y 2 no valían en
  `pkg/registry`: dos tests suyos fallaban sin mutar.
- **HL7, recurso contenido** que declara el mismo perfil pedido (R4 y R5): no cuenta como pedido; igual que gofhir.
- **Costo** frente a `44e2c412`, código final: las mismas asignaciones sin perfil pedido, con `meta.profile` y con una extensión; con un perfil pedido,
  337 contra 335. El tiempo no se distingue del ruido.

## 7. Code review (Codex)

**Ronda 1, 28-12-2026:** 3 altos, 3 medios y 2 bajos. Aceptados, cada uno con su test.

| # | Hallazgo | Corrección |
|---|---|---|
| 1 alta | lo que entrega el resolvedor y no es la definición pedida (JSON cortado, sin url, otra url, otro recurso) contaba como «no la tiene», y podía dejar guardado un snapshot más débil | es una falla del resolvedor. Otra versión que la pedida sigue siendo «no encontrada» |
| 2 alta | carrera al leer `sd.Snapshot` mientras se genera (`GetElementDefinition`; también en `fhirpath_model.go`) | se lee con su lock |
| 3 alta | DELETE con una IG cuyo perfil del tipo no tiene snapshot no fallaba | se comprueba antes del modo |
| 4 media | se perdía la causa si la primera consulta de la base fallaba y la segunda no | la cadena de bases se carga después del snapshot (rehecho en la ronda 2) |
| 5 media | una base ausente sin resolvedor quedaba como falla permanente; también una permanente de otro registro | ninguna se guarda. Cambia `TestSnapshotKeepsOnlyPermanentFailures`, que fijaba lo primero |
| 6 media | `EnsureSnapshot` aceptaba un `Snapshot` vacío armado por el llamador | se quita al consultarlo (rehecho en la ronda 2) |
| 7 baja | el test del CLI no veía si se leía stdin | se comprueba su posición |
| 8 baja | los ejemplos de servidor no compilaban (`context` sin usar) | quitado |

**Ronda 2, 28-12-2026:** 2 altos y 3 medios, más huecos de tests. Los dos altos los introdujeron las correcciones de la ronda 1.

| Hallazgo | Resolución |
|---|---|
| alta: quitar el snapshot vacío al consultarlo escribe un campo que otras fases leen sin lock | se quita al leer la definición (`StructureDefinition.read`); consultarlo no escribe |
| alta: con la cadena de bases cargada después, un perfil sobre otro con snapshot publicado pierde la regla sobre un tipo que solo entrega el resolvedor | la cadena se carga al generar, y su falla impide generar. Cada base se busca en la versión que nombra; antes `Base\|1` se buscaba como url |
| media: una cancelación durante la carga de las bases daba éxito | se informa |
| media: un canonical vacío aceptaba una definición sin url | es una falla del resolvedor |
| media: el snapshot que se generó sin el perfil de un tipo no se rehace si ese perfil se carga después | rechazado: nadie lo tenía al generar, que no es una caída; es lo que ya pasaba, y el validador carga sus paquetes antes de validar |
| huecos: `TestResolverWithoutTypeProfile` no veía los hijos; `TestReadElementsWhileGenerating` no mira el valor leído | el primero, corregido; el segundo solo busca la carrera, y la mutación que la repone cae |

El reintento de una base ausente cuesta 9 asignaciones, 88 con 16 niveles (medido por Codex): no se guarda.

**Ronda 3 y última, 28-12-2026: no converge.** Se para sin cuarta ronda; decide Roberto. Todo viene de cargar la cadena de bases dentro de
la generación del snapshot (`fetchBaseChain` en `generateSnapshot`), la corrección de la ronda 2:

| Hallazgo | Estado |
|---|---|
| alta: bloqueo si el resolvedor genera otro snapshot con un contexto nuevo: la cadena se consulta con `snapshotGen` tomado | nuevo |
| alta: carrera si el resolvedor reparte la consulta en goroutines con el mismo contexto | nuevo |
| alta: bases en ciclo entregadas por el resolvedor desbordan la pila en `inheritsFromUnlocked` | ya existía: reproducido en `44e2c412` con bases sin versión; ahora también se llega con versión |
| media: `meta.profile` da `PROFILE_SNAPSHOT_FAILED` si falla la consulta de una base que no hacía falta | nuevo |
| parcial: con `Recursive\|1` fijada y la 2 cargada, la regla se pierde porque el tipo se busca sin versión (`GetByType`) | igual en `44e2c412` (medido); queda fuera, se propone aparte |

**Corrección, aprobada por Roberto el 28-12-2026, sin cuarta ronda.** Cada punto con un test que fallaba antes:

- las bases se cargan antes de generar y fuera del lock (`FetchBaseChain`), como en `44e2c412`, cada una en la versión que nombra;
- un perfil pedido sin snapshot no se genera si falla esa carga, y el error lleva la causa. No se puede saber antes de generar si la base hacía falta,
  así que también falla cuando no la hacía; uno con snapshot publicado, o declarado en `meta.profile`, se usa;
- los ciclos de bases terminan en `inheritsFromUnlocked` y en `typeAndAncestors` (`pkg/extension/context.go`), que tampoco los cortaba.

**Queda igual que en `44e2c412`** (medido), para proponer aparte: un perfil declarado que se genera durante una caída queda guardado sin la regla sobre
un tipo que solo define la base ausente, con el warning `PROFILE_DIFFERENTIAL_IGNORED`, y pedirlo después usa ese snapshot. Y los perfiles
de los tipos, o una base que no se encontró, se consultan al generar, con el lock tomado: un resolvedor no debe usar el mismo validador (documentado).

## 8. Cierre (28-12-2026)

Sobre `44e2c412`: `make check` en verde (`GOTOOLCHAIN=go1.25.13`) y `make compare-baseline BASE=44e2c412` idéntico. Después de `make check` solo
cambió documentación. La corrección de la ronda 3 no la revisó Codex: se llegó al tope de 3 rondas.
