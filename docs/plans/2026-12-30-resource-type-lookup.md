# El tipo de un recurso se busca por su nombre (#288)

Rama `fix/resource-type-lookup`, desde `3aed6e3c` (v2.5.1).

## 1. Revisión previa (30-12-2026)

**Especificación** (R4, R4B y R5, mismas frases):
- `json.html`, «JSON representation of Resources»: «A resource is a JSON object with a property resourceType which informs the parser which resource
  type this is».
- `StructureDefinition.abstract`: «whether the structure is not intended to be instantiated. For Resources and Data types, abstract types will never be
  exchanged between systems».

**Código.** En la raíz, `coreDefinition` arma `http://hl7.org/fhir/StructureDefinition/` + `resourceType` y la busca con `GetByURL`. En `contained`, en una
entry y en `Parameters` se busca con `GetByType`, sin mirar `kind` ni `abstract`. `Registry.IsResource`, con el que `Normalize` decide qué objeto
deja como nodo vacío y `bundleref` qué entry está rota, también acepta cualquier nombre de tipo.

**Medido** (gofhir en `3aed6e3c`, HL7 7.0.10 con `-tx n/a` en R4 y R5):

| `resourceType` | gofhir, raíz | gofhir, contenido | HL7, raíz | HL7, contenido |
|---|---|---|---|---|
| nombre de un perfil del core (`actualgroup`) | se valida como `Group` | `Unknown resourceType` | igual que gofhir | error |
| tipo propio con URL propia (`Visit`) | **`Unknown resourceType`** | se valida | se valida (R4) | error (R4) |
| abstracto (`Resource`, `DomainResource`) | se acepta | se acepta | se acepta | se acepta |
| tipo de dato (`HumanName`) | «Unknown element 'resourceType'» | igual | se acepta | se acepta |
| ninguno (`Nope`) | `Unknown resourceType` | `Unknown resourceType` | fatal | fatal |

- Para los 148 tipos de recurso de R4, 143 de R4B y 162 de R5, la búsqueda por nombre da la misma definición que la búsqueda por URL.
- Abstractos: `Resource` y `DomainResource`; en R5, también `CanonicalResource` y `MetadataResource`.
- Entre los packages del caché local, solo R2B core trae tipos de recurso cuya URL no es la de su nombre, porque no declara `type`; no es una versión
  soportada.
- Sin medir: HL7 en R4B, y el tipo con URL propia en R5.

**`gofhir/server` (congelado):** `fhircontext.IsResourceType` acepta solo tipos «known concrete». Se toma esa regla: los abstractos no cuentan.

## 2. Decisiones

- **D1.** Un método del registro, `ResourceDefinition(name)`, devuelve la definición de ese tipo o el motivo por el que no puede ser el de un recurso. Primero
  se mira `kind`: si no es `resource` (o no hay tipo con ese nombre), es desconocido; solo un tipo de recurso puede ser abstracto. Así `Element`, abstracto y
  tipo de dato, es desconocido, y `MetadataResource` es desconocido en R4 (es lógico) y en R4B (no está), y abstracto en R5.
  Es la única regla de «qué tipo puede tener un recurso», y ningún nombre se escribe en el código. La usan:
  - la raíz (`Validate` y el modo `delete`) e `IsResource`, y con él `Normalize` y `bundleref`;
  - los dos puntos de `structural` que validan un recurso contenido;
  - los sitios que buscan con `GetByType` el tipo de un recurso escrito dentro de otro: `walker/discover.go:154`, `extension/context.go:129`,
    `fixedpattern.go:106` y `constraint/tree.go:703`. Lo ven como está escrito si las ediciones de `Normalize` no se pueden aplicar o si se los llama
    directamente. El criterio es el de D4: un abstracto o un tipo de dato se trata donde sea como hoy un nombre desconocido.
  `slicematch.resourceDefinition` no cambia: recibe también el tipo que declara la posición de una entry rota, que es `Resource`.
- **D2.** Un nombre que no es de un tipo de recurso, incluidos el de un perfil y el de un tipo de dato, da `STRUCTURE_UNKNOWN_RESOURCE`, con el texto actual,
  en cualquier posición. La raíz gana ese id de mensaje, que hoy no lleva.
- **D3.** Un tipo abstracto da un error propio, `STRUCTURE_ABSTRACT_RESOURCE`: «Unknown» sería falso.
- **D4.** Dentro de otro recurso, los dos casos se tratan como hoy un nombre desconocido: el objeto queda como nodo vacío y sus hijos no se validan. Cambia la
  sección 2a de ADR-005, que los deja como nombres conocidos.
- **D5.** Donde HL7 acepta (perfil en la raíz, abstractos, tipos de dato), se sigue el texto de la especificación y se registra la diferencia.
- **D6.** En la raíz, un tipo **que se encontró por nombre** (D8) y cuya definición no trae snapshot publicado da un solo error que lo dice,
  `PROFILE_SNAPSHOT_FAILED` con la URL de esa definición (sin id nuevo: la regla es transitoria), y no se valida. Hoy, con URL propia, es `Unknown
  resourceType`; sin esta regla, D1 lo cambiaría por ningún issue en `{"resourceType":"Visit"}`. Se mira si el snapshot se publicó, no si hay uno
  (`SnapshotGenerated`): el resultado no depende de lo validado antes. Es transitorio: #287 lo reemplaza por generar el snapshot, y se ocupa también de los
  recursos contenidos.
- **D7.** `STRUCTURE_ABSTRACT_RESOURCE` se agrega a los ids que `Normalize` conserva cuando aplica las ediciones. Un solo error, se apliquen o no.
- **D8.** En la raíz se busca primero por la URL de HL7, como hoy, y esa definición vale solo si su `type` es el nombre pedido: la de un perfil del core
  (`vitalsigns`, de tipo `Observation`) no lo cumple. Si no la hay, se busca por nombre. A la definición encontrada se le aplican D1 a D3; D6, solo si se
  encontró por nombre, que hoy se rechaza entero. Así, un recurso de un tipo no abstracto que hoy encuentra su definición por URL se valida con la misma.
- `IsResourceType` no cambia: responde por el tipo de un elemento (`contained` es de tipo `Resource`), no por el de una instancia.

**Fuera de alcance:** defectos que ya están en `main`, iguales hoy en un recurso contenido. Un tipo con URL propia ahora también los tiene en la raíz, donde antes
se rechazaba entero.
- qué definición representa a un tipo con varias (se usa la primera cargada), incluido un perfil sin `derivation` cargado antes que su tipo;
- un tipo que solo tiene un `ProfileResolver`: el resolver responde por canonical y `resourceType` es un nombre. Es desconocido hasta que algo carga su
  definición. Se documenta: los tipos propios se cargan al crear el validador;
- donde la raíz se encuentra por la URL de HL7 y no trae snapshot, `Normalize` no reemplaza el objeto rechazado. Si además su tipo tiene dos definiciones, una
  abstracta y otra no, un perfil del elemento, un slice o una referencia lo miran con la segunda. Es igual en `main` y lo resuelve #287;
- el modelo de FHIRPath no reconoce un ancestro cuya `baseDefinition` lleva versión (reproducido por Codex, leído);
- el slicing por `resolve()` hacia una entry rota informa que no se puede evaluar (reproducido con un nombre desconocido). Con D4 lo informa también
  para un abstracto y un tipo de dato;
- una referencia `Resource/1`;
- el slicing por `resolve()` llamado directamente con un resolver propio lee el tipo escrito; `Validate` lo reemplaza antes por un nodo vacío.

Los que falten se proponen como issues.

## 3. Tests primero (R4, R4B y R5)

- Raíz, entry de Bundle, `contained`, `Parameters.parameter.resource` y `Bundle.entry.response.outcome`, por: tipo concreto, perfil, tipo propio con URL
  propia, abstracto, tipo de dato complejo y primitivo, desconocido y tipo lógico. Id, severidad, ruta y cantidad exactas.
- Todos los tipos del registro, sin lista escrita: cada `kind: resource` no abstracto se reconoce, y ningún otro nombre ni el de un perfil.
- Modo `delete`, aparte: solo cuenta el tipo de la raíz; lo contenido no se mira, y un perfil o una IG que no se pueden usar siguen siendo error de la llamada.
  Los tests actuales que esperan el id de mensaje vacío para un tipo desconocido cambian (D2).
- `Element` y `MetadataResource` en cada versión (D1), con su id exacto.
- D6: un tipo propio sin snapshot y con URL propia, antes y después de generar su snapshot (el test comprueba `SnapshotGenerated()`): el mismo error, uno solo.
- D8: un tipo con URL de HL7 y sin snapshot, con un perfil pedido que sí lo trae, se valida con el perfil (con y sin el elemento que exige); un perfil sin
  `derivation` cargado antes que su tipo con URL de HL7 no aplica sus reglas en la raíz.
- D7: un solo error con las ediciones aplicadas y con las ediciones revertidas.
- `walker`, `fixedpattern` (con un tipo de dato propio que trae un valor fijo), `extension` y `constraint` llamados directamente con un `contained` de tipo `HumanName` y de tipo `Resource`: lo mismo que con `Nope`.
- Un recurso del tipo propio con un error de contenido lo informa en la raíz igual que en una entry; un perfil de ese tipo se aplica en los dos lugares.
- Casos dorados de `invalid_resource` con `Resource` y `DomainResource`: se revisan con D4, no se regeneran a ciegas.
- Regresión: `hl7diff same` contra `3aed6e3c`. Toda diferencia se explica por D2, D3, D4 o D6.
- Mutaciones: volver a la URL, quitar `kind`, quitar `abstract`, cambiar solo la raíz, solo lo contenido, solo `IsResource`, el mismo id para D2 y D3,
  `abstract` antes que `kind`, sin D6, sin D7, D6 con `HasSnapshot`, D6 también a lo encontrado por URL, D8 sin mirar `type`, D8 solo por nombre, y cada uno de los consumidores directos de vuelta a `GetByType`.

## 4. Criterio de salida

Los tests anteriores, `make check` en verde, las mutaciones detectadas y sin costo medible: es una lectura del mismo mapa. ADR-005, la referencia de errores
(en y es) y este plan al día.

## 5. Ronda adversarial del plan (Codex)

**Ronda 1 (30-12-2026):** no converge, 5 altos y 4 medios. Cada uno verificado en el código o con una prueba.

| # | Hallazgo | Resolución |
|---|---|---|
| 1 | El error de un abstracto contenido se pierde: `Normalize` solo conserva una lista de ids | Aceptado: D7 |
| 2 | Un perfil sin `derivation` cargado antes que su tipo lo define | Aceptado y después retirado (ronda 2): fuera de alcance. Reproducido con dos cargas separadas |
| 3 | Un tipo que solo tiene el resolver es desconocido hasta que otra llamada lo carga | Fuera de alcance, documentado: ya ocurre en un recurso contenido |
| 4 | El slicing por `resolve()` no trata igual una entry rota | Fuera de alcance: ya ocurre con un nombre desconocido, y D4 iguala los casos |
| 5 | Un elemento propio llamado `contained` que no es de tipo recurso da error | Fuera de alcance: ya está en `main` |
| 6 | Una base con versión en el modelo de FHIRPath | Fuera de alcance: ya está en `main` |
| 7 | Tres consumidores directos siguen con `GetByType` | Aceptado: D1 |
| 8 | D2 y D3 se superponen en `Element` y `MetadataResource` | Aceptado: D1 mira `kind` primero |
| 9 | `delete` necesita expectativas propias | Aceptado: §3 |

**Ronda 2 (30-12-2026):** no converge, 4 altos y 2 medios.

| # | Hallazgo | Resolución |
|---|---|---|
| 1, 2, 3 | Anteponer `specialization` a una definición sin `derivation` cambia snapshots ya generados, quita reglas de una IG y depende del orden entre versiones | Aceptados: se retira esa decisión. Es un defecto del índice de tipos, ajeno a #288. No se reprodujeron aquí, porque ya no aplican |
| 4 | Un tipo sin snapshot pasaría de «desconocido» a ningún issue en la raíz | Aceptado: D6 nueva. Es el caso medido en #287 |
| 5 | Otros lectores directos (`reference`, `walker`, `constraint`, `slicematch`) | Aceptado en parte: se agrega `walker.go:257`. Los demás tratan a `HumanName` como hoy a un nombre desconocido, o reciben un tipo ya comprobado en la raíz |
| 6 | §2 no decía qué defectos se vuelven alcanzables en la raíz | Aceptado: §2 |

**Ronda 3, la última (30-12-2026):** no converge, 2 altos y 4 medios. Los altos se reprodujeron en `3aed6e3c`; de los medios se leyó el código. No se abre
otra ronda. Roberto aprobó las resoluciones que siguen, sin una cuarta (30-12-2026); están en §2 y §3.

| # | Hallazgo | Resolución |
|---|---|---|
| 1 | D6 rechaza un tipo con URL de HL7 y sin snapshot que hoy se valida bien con un perfil pedido que sí lo trae | D8 |
| 2 | Con un perfil sin `derivation` cargado antes que su tipo, buscar por nombre en la raíz aplica las reglas del perfil a un recurso que hoy es válido | D8 |
| 3 | `extension/context.go:129` y un `Walk` directo miran un tipo rechazado | `context.go:129` se agrega a D1. `Walk` directo no: `Validate` ya comprobó la raíz |
| 4 | `resolve()` del slicing, con un resolver propio llamado directamente, lee el tipo escrito | Queda registrado: `Validate` lo reemplaza antes por un nodo vacío |
| 5 | La mutación «D6 con `HasSnapshot`» puede sobrevivir | El test genera antes el snapshot del tipo y comprueba `SnapshotGenerated()` |
| 6 | `walker.go:257` no es observable, y ningún tipo rechazado del core trae `fixed` o `pattern` | `walker.go:257` sale de D1; el test de `fixedpattern` usa un tipo de dato propio con un valor fijo |

## 6. Implementación y verificación (30-12-2026)

- Los tests nuevos fallaban antes de implementar, salvo los de regresión de D8 y los casos de `Nope`.
- **Fixture corregida:** cinco `TestPrimitiveShadow…` validaban como recurso un modelo de `kind: logical` con URL de HL7 y filtraban el «Unknown element
  'resourceType'» que siempre daba. La fixture es ahora un tipo de recurso, sin el filtro y con los mismos esperados.
- **`invalid_resource`:** los casos con `HumanName`, `Resource` y `DomainResource` esperan lo que HL7 da con un nombre desconocido (D4, D5); `expected.json` no cambia.
- **Mutaciones:** todas detectadas, con el control en verde: 20 antes del code review, 24 después de la ronda 1, 28 después de la ronda 2 y 30 con
  las correcciones de la ronda 3.
- Con el código final (31-12-2026): `make check` en verde y `make compare-baseline BASE=3aed6e3c` idéntico en todos los corpus del manifiesto.

## 7. Code review (Codex)

**Ronda 1 (30-12-2026):** no converge, 1 alto, 3 medios y 2 bajos.

| # | Hallazgo | Resolución |
|---|---|---|
| Alto | Si el índice de tipos tiene una definición abstracta cargada antes que la de la URL de HL7, la fase de extensiones deja de comprobar la raíz | Aceptado, regresión del diff: la regla de D1 se aplica en esa fase solo a los recursos contenidos; la raíz queda como en `main` |
| Medio | Donde `Normalize` no reemplaza el objeto, `constraint` aplica los perfiles que declara uno rechazado | Aceptado (D4): no se comprueba contra ninguna definición. También deja de informar `PROFILE_WRONG_TYPE` para un nombre desconocido |
| Medio | En `delete` sin `id`, un tipo sin snapshot da dos errores | Rechazado: son dos defectos distintos. D6 habla del error del tipo, y hoy un tipo desconocido sin `id` también da los dos |
| Medio | La matriz de posiciones aceptaba errores de más en los tipos concretos contenidos | Aceptado: errores exactos en todas las posiciones |
| Bajo | `ReportResourceRejection` con `ResourceOK` informa un tipo desconocido | Aceptado: no informa nada |
| Bajo | Comentario en inglés en `Discover` | Rechazado: el bloque ya está en inglés |

**Ronda 2 (30-12-2026):** no converge, 1 alto, 3 medios y 3 bajos.

| # | Hallazgo | Resolución |
|---|---|---|
| Alto | Un elemento propio llamado `contained` que no es de tipo recurso, con un hijo `resourceType` de valor `Resource`, da error | Aceptado. El defecto estaba declarado fuera de alcance, pero el diff lo extendía a los tipos abstractos: `structural` mira ahora el tipo del elemento, y el defecto queda corregido para cualquier nombre |
| 3 medios | Un perfil del elemento, un slice y una referencia evalúan un objeto rechazado | Fuera de alcance (§2): iguales en `main`. Reproducidos en R4 solo con la raíz sin snapshot y el tipo con dos definiciones; con snapshot en la raíz, los tres dan lo mismo que un nombre desconocido |
| 3 bajos | Tests: ediciones aplicadas de D7, una advertencia de más en la matriz, `ResourceOK` | Aceptados |

**Ronda 3, la última (30-12-2026):** no converge, 1 alto, 1 medio y 1 bajo. Roberto aprobó las
resoluciones sin una cuarta ronda (31-12-2026): Codex no revisó estas últimas correcciones; las cubren los tests y las mutaciones.

| # | Hallazgo | Resolución |
|---|---|---|
| Alto | La corrección del alto de la ronda 2 no mira la `contentReference`: un `contained` definido con ella pierde `CONTAINED_DUPLICATE_ID` | Aceptado. Un elemento con `contentReference` se trata como en `main`; test en las tres versiones, que fallaba antes de corregir |
| Medio | Los tres medios de la ronda 2 ocurren también con la raíz con snapshot, si la posición del recurso se define con una `contentReference`; el de la referencia, además, sin dos definiciones | Fuera de alcance: igual en `main`, porque `Normalize` no sigue la `contentReference` en una posición de recurso. Corrige la frase de la ronda 2. Se propone como issue |
| Bajo | La matriz no cuenta un issue de más con otro id | Aceptado: el test cuenta todo issue `STRUCTURE_…` |

Ninguna de las 3.117 `contentReference` de los 170 packages del caché local apunta a un elemento que contiene recursos.
