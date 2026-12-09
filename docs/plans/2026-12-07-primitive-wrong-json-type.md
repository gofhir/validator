# Plan: primitivo con el tipo JSON equivocado — v4, aprobado por el usuario (07-12-2026; rondas 1 a 3 en §8–§10)

Rama `fix/primitive-wrong-json-type`, desde `1494228`. Revisión previa:
[evidence/2026-12-07-primitive-wrong-json-type/prior-review.md](evidence/2026-12-07-primitive-wrong-json-type/prior-review.md).
Origen: 22 divergencias de la puerta de mhd (grupos 08, 09, 11 y parte del 03).

Decisiones del usuario (07-12-2026), sobre la revisión previa:

- **Después del error de tipo, se valida el texto del valor**, como HL7: binding, formato del tipo, chequeos por tipo y
  FHIRPath.
- **El error de tipo no cuenta al decidir un slice**, como HL7: es sintaxis, no contenido.

## 1. Alcance

Un primitivo (valor de un elemento cuyo tipo es primitivo, en cualquier posición: elemento, ítem de arreglo, `value[x]`,
extensión, contenido, recurso de un Bundle) cuyo tipo JSON no es el que pide json.html:

| Tipo FHIR | JSON que pide | Escrito | Texto que sigue validándose |
|---|---|---|---|
| `boolean` | `true`/`false` | string `"true"` | `true` (válido) |
| `boolean` | | string `"yes"`, número `1` | `"yes"`, `"1"`: falla el formato («Boolean values must be 'true' or 'false'» en HL7) |
| `integer`, `decimal`, `positiveInt`, `unsignedInt` | número | string `"2"` | `2` (válido) |
| | | string `"dos"`, booleano | `"dos"`, `"true"`: falla el formato del tipo |
| los demás (`string`, `code`, `uri`, `date`, `id`, …, `integer64` de R5) | string | número `42` | `"42"`, tal como lo escribe la fuente (`1.0` sigue siendo `"1.0"`) |
| | | booleano `true` | `"true"` |

**Fuera:** un objeto o un arreglo donde va un primitivo (ya lo maneja Normalize: se quita; el `ele-1` del padre es el
grupo 04, incremento aparte). `null` (ya lo informa la forma). La tabla tipo → JSON de `getExpectedJSONType` ya existe
(`pkg/primitive/primitive.go:558`); ver §6.

## 2. Diseño

### 2.1 Dónde

`Normalize` (`pkg/structural/normalize.go`) es «el recurso como lo deja el parser de HL7»: recorre una vez el recurso
entero, informa lo que está escrito de otra forma y edita la instancia (`edits`) antes de que ninguna fase la lea. HL7
hace la coerción en su parser. Por eso va ahí:

- Un primitivo con el tipo JSON equivocado se informa en `Normalize` con el mismo ID, texto y ruta de hoy
  (`TYPE_WRONG_JSON_TYPE`, «Error parsing JSON: the primitive value must be a {expected}»), y la instancia queda con el
  valor coaccionado (tabla de §1): una edición nueva, `coerce(parent, key[, índice], valor)`, que `apply` escribe en
  `Raw` (con `exactjson`, como las otras).
- El texto de un número es el literal de la fuente (`exactjson`), no `strconv` de un `float64`.
- El slicing decide con `conformer.Conforms`, que revalida subárboles con las fases, no con `Normalize`: el error de
  tipo ya no lo ve, y el valor coaccionado es lo que compara (decisión 2).

### 2.2 La fase de primitivos

`validatePrimitiveValue` (`pkg/primitive/primitive.go:448`) deja de informar el tipo JSON en una posición coaccionada
(la pregunta `Normalized.Coerced(parent, key)`, como `LostResource`) y valida el formato del texto. Un texto que no
parsea al tipo (`"yes"` en un `boolean`, `"dos"` en un `integer`) queda como string en la instancia; la fase de
primitivos lo reconoce por la posición coaccionada y da el error de formato del tipo, no el de tipo JSON.

Sin posición coaccionada (instancia que no pasó por `Normalize`, p. ej. una API que valida un subárbol), la fase sigue
como hoy.

### 2.3 Lo que cambia para el resto

Binding, chequeos por tipo (`Identifier.system`, UUID, …), FHIRPath (`ref-1`), patrones y valores fijos leen el valor
coaccionado: dan lo que da HL7 (revisión previa, tabla). El falso `ref-1` con una referencia numérica desaparece.

### 2.4 Ubicación

El issue lleva la línea y columna del valor en la fuente, como hoy (es un issue de `Normalize` con su ruta como está
escrita).

## 3. Criterio de salida

- Las 22 sondas × 3 versiones de la revisión previa dan, en gofhir, los mismos hallazgos que HL7 7.0.8 (salvo los
  mensajes con texto propio de gofhir y el `ele-1` de objeto/arreglo, fuera de alcance).
- Los Bundles de la puerta `mut-type-000`, `-004`, `-013` (en `evidence/…/probes/gate-cases/`): sin `SLICING_NO_MATCH`
  ni `SLICING_CARDINALITY_MIN` donde HL7 no da `NotSlice`; con `DT_Identifier_System` donde HL7 lo da.
- Equivalencia con `main` en los ejemplos oficiales de R4, R4B y R5 (ninguno tiene un primitivo mal tipado: issues
  idénticos).
- `make check` en verde; costo del recorrido sin cambio medible (`Normalize` ya visita cada primitivo).

## 4. Tests y datos (paso 5, en rojo antes del código)

1. Tabla de §1 completa, por tipo FHIR y tipo JSON, × R4, R4B, R5, con los valores esperados de HL7 (sondas nuevas
   donde la revisión previa no tiene el caso: `decimal` con string `"1.50"` conserva la escala; `unsignedInt` con
   `"-1"`; `integer` con `1e2`; `integer64` en R5 con un número).
2. Posiciones: ítem de arreglo (`given: [42]`), `value[x]` (`valueString: 42`, `valueBoolean: "true"`), extensión,
   modificador de extensión, contenido, recurso de un Bundle, el primitivo y su `_x` (`"birthDate": 2020, "_birthDate":
   {…}`).
3. Slicing: un slice por perfil (Bundle de mhd) y un slice por valor (`pattern`/discriminador `value` sobre el campo
   mal tipado: el valor coaccionado decide, `"42"` contra `pattern "42"` calza).
4. Metamórfico: cada caso con el valor bien tipado da los mismos issues menos `TYPE_WRONG_JSON_TYPE`, cuando el texto es
   el mismo.
5. Ubicación: línea y columna del valor.
6. Fuzz: `Normalize` con valores de tipo JSON al azar en posiciones primitivas no pierde ni duplica issues.

## 5. Mutaciones previstas (paso 7)

No coaccionar (deja el error de slicing); coaccionar pero informar dos veces; texto de un número por `float64`
(`1.0` → `"1"`); `"true"` en un `boolean` sin pasar a booleano; error de formato reemplazado por el de tipo JSON; la
pregunta `Coerced` siempre falsa; contar el error en el conformer.

## 6. Regla 5 y dependencias

- **ADR-006 (nuevo), el tipo JSON de cada primitivo.** Las definiciones no lo traen: medido en los 20 primitivos de R4 y
  R4B y los 21 de R5 (`ElementDefinition.type` del `value` solo lleva `structuredefinition-fhir-type` y `regex`; ninguna
  extensión de tipo JSON). El tipo FHIRPath tampoco sirve: `positiveInt` es `System.String` y va como número; `integer64`
  (R5) es `System.Integer` y va como string. La regla sale de json.html (R4 §2.6.2, R4B, R5 §2.1.6.4): `boolean` →
  booleano; `integer`, `decimal`, `positiveInt`, `unsignedInt` → número; todo otro primitivo (`integer64` incluido) →
  string. El ADR cita las tres páginas y lleva un test por versión que recorre los primitivos de cada paquete y falla si
  aparece uno que la tabla no cubre. La tabla ya existe en `getExpectedJSONType`; el ADR la documenta y la deja en un
  solo lugar, que usan `Normalize` y `pkg/primitive`.
- Sin dependencias nuevas.

## 7. Riesgos

- Editar la instancia cambia lo que leen todas las fases: el metamórfico (§4.4) y la equivalencia en ejemplos lo
  cubren.
- Un número grande (`12345678901234567890`) como texto: se toma el literal, sin pasar por `float64`.
- Un error de tipo y otro de formato en el mismo valor: se informan los dos, como HL7 (`bool-in-code-bad`).

## 8. Ronda 1 (Codex, 07-12-2026): 3 altas y 4 medias, todas aceptadas

| # | Hallazgo | Verificación | Cambio |
|---|---|---|---|
| 1 (alta) | La extensión de tipo JSON no existe en los paquetes; el tipo FHIRPath no alcanza (`positiveInt`, `integer64`) | medido en los snapshots de R4, R4B y R5 | §6: ADR-006 desde json.html, con test por versión |
| 2 (alta) | `Coerced(parent, key)` no distingue ítems de un arreglo ni dice cómo llega a los lectores | `validatePrimitiveValue` solo recibe valor, definición y ruta (`primitive.go:449`) | §8.1 |
| 3 (alta) | Conservar `Raw` no conserva la validación numérica: el lector principal usa `float64`, `getJSONType` no reconoce `json.Number`, `1e400` aborta antes de `Normalize` | `validator.go:867`, `primitive.go:541`, `validator.go:679` | §8.2 |
| 4 (media) | El conformer revalida sin `Normalize` y decide por cualquier error; `ValidateSinglePrimitive` tiene su propio informe | `slicematch.go:433`, `primitive.go:725` | §8.1 y §8.3 |
| 5 (media) | Falta probar la composición con las otras ediciones (ítems quitados, `_x` alineado) y las ubicaciones | `normalize.go:290`, `validator.go:724` | §4.7 |
| 6 (media) | La sonda «positiveInt» es `valueInteger: "-1"`; la extensión de ejemplo mezcla otras diferencias | `mk.py:36`, `summary-hl7.txt:31` | §4.8 y criterio de §3 |
| 7 (media) | El costo no tiene medición definida (`apply` decodifica y serializa el recurso) | `exactjson.go:39`, `normalize.go:373` | §4.9 |

### 8.1 La marca de coerción

- Identidad: padre (dirección), clave e índice (−1 si no es arreglo). Se registra en `Normalize` después de las otras
  ediciones del mismo arreglo, con el índice que queda en la instancia editada (los ítems quitados desplazan; el test lo
  fija).
- Viaja en el contexto, como `Normalized` ya viaja para `LostResource`; `validatePrimitiveValue` la consulta por
  padre/clave/índice. Así la ve también la revalidación del conformer, que lee la misma instancia editada.
- En una posición marcada: el valor ya bien tipado no da nada en la fase de primitivos (el error salió de `Normalize`);
  el que quedó como texto (`"yes"` en un `boolean`) da el error de formato del tipo, que **sí cuenta** en un slice (en
  HL7 también: es contenido).
- Sin marca (subárbol validado por API sin `Normalize`, `ValidateSinglePrimitive`): como hoy, error de tipo JSON y
  retorno. Se documenta en la godoc de las dos.
- Si `apply` falla, no hay coerción ni marca: todo queda como hoy (el test lo fija).

### 8.2 Representación del valor coaccionado

- Tipos string: el texto como string de Go. Un número escrito toma su literal de la fuente (`exactjson`), no de
  `float64`: `1.0` → `"1.0"`, `12345678901234567890` sin pérdida, `-0` → `"-0"`.
- Tipos número: un string cuyo texto cumple el `regex` del tipo (de la definición) pasa a la misma representación que un
  número JSON tiene hoy (`float64` desde `json.Unmarshal`, igual que lo demás); si no lo cumple (`"dos"`, `"1.0"` en
  `integer`, `" 2"`), queda como string y se marca. La escala no se pierde: ver §9.1.
- `boolean`: `"true"`/`"false"` pasan a booleano; cualquier otro texto queda como string marcado.
- Un número que `float64` no representa (`1e400`) hace fallar la lectura antes de `Normalize` («Invalid JSON»), como
  hoy: fuera de alcance, con un test que lo fija.

### 8.3 Composición y API

- `ValidateSinglePrimitive` no cambia (no hay llamadas internas); su godoc dice que no coacciona.

### Tests que se suman (§4)

7. Composición: coerción en un arreglo con un ítem quitado antes; con `null` y su `_x`; con un objeto quitado; en un
   contenido y en un recurso de Bundle; ubicaciones (línea:columna) de los issues posteriores.
8. Sondas corregidas: `positiveInt` real (`Patient.multipleBirthInteger` no lo es; se usa `Attachment.size` en R4 o
   `Coverage.order`), `unsignedInt` con `"-1"`, y extensiones conocidas (`patient-birthPlace` con `valueAddress`,
   `iso21090-…`) en lugar de `http://example.org/x`. La comparación con HL7 es por severidad, ruta y clase de hallazgo, y
   las diferencias ajenas al incremento se listan aparte.
9. Benchmarks contra `main`: recurso válido (sin coerciones), una coerción, 100 coerciones; tiempo y asignaciones; tope
   +5 % en el válido.

## 9. Ronda 2 (Codex, 07-12-2026): 1 alta y 1 media, aceptadas

| # | Hallazgo | Verificación | Cambio |
|---|---|---|---|
| 1 (alta) | §8.2 decía que la escala de un `decimal` se pierde «como hoy», pero las invariantes y la elección entre perfiles leen el gemelo exacto de los números, de `Raw` | `validator.go:1061` (`constraintOpts.Exact = exactIn(ctx)`), `constraint_exact_test.go:41` (`1.50` pasa, `1.5` falla) | §9.1 |
| 2 (media) | Una coerción cuyo destino otra edición borra (`_x` mal formado: `shape.go:265`, `:294`) podría marcar o sobrescribir un ítem vecino | lectura de `shape.go` y `normalize.go:435` | §9.2 |

### 9.1 El literal en `Raw`

Un string de un tipo numérico cuyo texto cumple el `regex` del tipo se escribe en `Raw` como **número JSON con el mismo
literal** (`"1.50"` → `1.50`), y en el mapa como el `float64` que daría ese número. Así el gemelo exacto (`exactjson`) ve
`1.50`, igual que si la fuente lo hubiera escrito como número. Un número escrito donde va un string se escribe en `Raw`
como string con su literal (`1.0` → `"1.0"`). Test: `"1.50"` en un `decimal` con la invariante de `constraint_exact_test`
da lo mismo que `1.50`, y `"1.5"` lo mismo que `1.5`.

### 9.2 Ediciones que se pisan

Un borrado prevalece sobre una coerción del mismo elemento o ítem: la coerción se descarta (ni valor ni marca). Las
coerciones que sobreviven se registran con el índice final, después de aplicar los borrados del arreglo. Test 7 suma:
`given: [42, "tail"]` con `_given: [7, null]` (el ítem 0 se borra por su `_x`; `"tail"` queda sin marca ni cambio), el
mismo caso con la coerción en el ítem 1 (pasa a índice 0 con su marca), y la revalidación del conformer sobre esa
instancia.

## 10. Ronda 3 (Codex, 07-12-2026): no converge, 1 alta pendiente (decisión del usuario)

§9.1 y §9.2 resuelven los hallazgos de la ronda 2; las ubicaciones y el emparejamiento de `exactjson` no cambian
(`validator.go:724`, `exactjson.go:59`). Hallazgo nuevo, **alta, verificado**: §9.1 escribe en `Raw` como número todo
texto que cumple el `regex` del tipo, pero el `regex` de `integer` en R5 (`[0]|[-+]?[1-9][0-9]*`) acepta `"+2"`, que no
es un número JSON (RFC 8259 §6): `apply` fallaría después de editar los mapas (`normalize.go:389`).

Propuesta: escribir el literal tal cual solo si además es un número JSON válido; si el texto cumple el `regex` pero no
la gramática JSON (`"+2"` en R5), escribir su forma canónica (`2`), y probarlo en R5. **Usuario (07-12-2026): aceptada; aprueba el plan con este cambio** (v4).

## 11. Paso 6: errata de la `regex` de `decimal` en R5 (decisión del usuario, 07-12-2026)

Al validar el texto de un `decimal` con el tipo JSON equivocado, `"1e2"` falla en R5 y HL7 lo acepta (sonda
`dec-str-exp`). La causa es la definición publicada: `hl7.fhir.r5.core#5.0.0` StructureDefinition/decimal,
`decimal.value`, extensión `regex` = `-?(0|[1-9][0-9]{0,17})(\.[0-9]{1,17})?([eE][+-]?[0-9]{1,9}})?`. Tiene una `}` de
más, que en RE2 es un literal, así que ningún exponente la cumple. `hl7.fhir.r6.core#6.0.0-snapshot1` publica la
corregida: `-?(0|[1-9][0-9]{0,17})(\.[0-9]{1,17})?([eE][+-]?[0-9]{1,9})?`. R4 y R4B no tienen el defecto.

Antes de este incremento no se notaba, porque un número JSON no pasa por la `regex`.

El usuario eligió corregirla como errata en `pkg/registry/errata.go`. Es un tipo nuevo de errata dentro del
mecanismo de ADR-004: corrige el struct y el `raw` y solo se aplica si lo publicado es exactamente la `regex`
defectuosa. La fuente que se cita es 6.0.0-snapshot1, igual que la errata de `ElementDefinition.id`. No hay nada que
reportar a HL7, porque la siguiente release ya trae la corrección.

## 12. Paso 8, ronda 1 (Codex, 07-12-2026): 2 medias, confirmadas con HL7 7.0.8

Evidencia: `evidence/2026-12-07-primitive-wrong-json-type/review-r1/` (sondas en `in/`, salidas y `hl7-summary.txt`, tests de Codex).

- **R1-1 (media). Una coerción sobrevive al borrado de un ancestro.**
  - Caso: `{"birthDate":{},"_birthDate":{"extension":[{"valueString":42}]}}`.
  - Normalize borra `birthDate` y `_birthDate`, pero gofhir igual informa `TYPE_WRONG_JSON_TYPE` en `Patient._birthDate.extension[0].valueString`.
  - HL7 da solo el error del objeto en `Patient.birthDate`, en las tres versiones.
  - Causa: `settle` mira solo el elemento propio.
  - Corrección: descartar las coerciones cuyo padre deja de ser alcanzable desde la raíz por los borrados y reemplazos. Se recorre solo si hay coerciones pendientes.
- **R1-2 (media). Un decimal que la `regex` acepta y desborda `float64` queda como string.**
  - Caso: `"1e400"`.
  - En gofhir, FHIRPath falla con `expected String`.
  - HL7 da solo el error de tipo: lee el valor como un decimal de precisión arbitraria. `value > 0` se cumple con `1e400` y falla con `-1e400`; `"1e300"` es el control.
  - Corrección: el gemelo exacto guarda el literal como número. El mapa guarda un `float64` con la misma semántica de signo. No debe aparecer ningún error que HL7 no da.
  - Fuera de alcance, sin cambio: el número JSON `1e400` sigue siendo JSON inválido en gofhir (§2), y HL7 lo acepta.

**Resolución de la ronda 1.**

- **R1-1: corregido.** `settle(data)` recorre la instancia con `reachable`, saltando lo borrado y lo reemplazado, y solo cuando hay coerciones pendientes. Tests: `TestNormalizeWrongJSONTypeDroppedAncestor` y `TestPrimitiveWrongJSONTypeDroppedCompanionHasNoTypeError`. La mutación M15 muere.
- **R1-2: pérdida conocida.** Guardar `±Inf` en el mapa no sirve:
  - la fase de primitivos formatea `"+Inf"`, y aparece un error de formato que HL7 no da;
  - `json.Marshal` falla en `constraint.go`, `tree.go` y `fixedpattern.go`.
  
  La causa es la misma por la que el número JSON `1e400` es JSON inválido en gofhir: el mapa representa los decimales con `float64`. Usuario (07-12-2026): incremento aparte, «decimales fuera del rango de `float64` en todo el validador». `TestPrimitiveWrongJSONTypeOverflowingDecimal` fija la divergencia y falla cuando se corrija. `"1e300"` coincide con HL7.

## 13. Paso 8, ronda 2 (Codex, 07-12-2026): 1 media, confirmada

- **R2-1 (media). El recorrido de `reachable` es cuadrático.**
  - Por cada ítem, `slices.Contains` recorre `drop` y `replace`.
  - Caso: un Bundle con `"type":42` y 50 000 entries que alternan escalares mal formados y Patients.
  - El recorrido tarda 268 ms, y con conjuntos de índices 3,7 ms. Medido por Codex: benchmark en `scratchpad/codex-r2/`.
  - Corrección: un conjunto de índices por arreglo editado, armado una vez.
- **Además:** la variante en arreglo de R1-1 tenía el esperado inferido. HL7 7.0.8 lo confirma en las tres versiones: no da error de tipo en el descendiente borrado (`evidence/…/review-r2/`). Su `ele-1` en `name[0]` es del grupo «objeto en lugar de arreglo», que es un incremento aparte.

**Resolución de la ronda 2.** R2-1 quedó corregido:
- `edit` lleva `dropSet` y `replaceSet`, consultados en O(1);
- `settle` ordena los borrados una vez por elemento y busca por bisección;
- `removeSorted` quita en una pasada y deja la cola en cero, como `slices.Delete`.

`BenchmarkNormalizeWrongJSONTypeManyDrops` pasa de 458,7 ms a 66,3 ms con 50 000 entries, y de 29,7 ms a 13,4 ms con 10 000. La mutación M9 se actualizó al ancla nueva. 18/18 mutaciones mueren y `make check` queda en verde.

## 14. Paso 8, ronda 3 (Codex, 07-12-2026): converge

Codex no encontró nada de severidad media o mayor. Verificó:
- que los conjuntos y las listas estén sincronizados en cada escritura;
- borrados repetidos y desordenados, y un borrado y un reemplazo sobre el mismo índice;
- el índice final y el aliasing de los slices.

Cuatro mutaciones suyas mueren. Con el doble de entrada, el tiempo crece proporcional: muchos borrados, de 12 a 60 ms; muchas coerciones, de 4,4 a 23 ms. Evidencia en `scratchpad/codex-r3/branch/.review-r3/`.

## 15. Paso 9: cierre (07-12-2026)

- `GOTOOLCHAIN=go1.25.13 make check` en verde sobre el árbol final.
- Las 18 mutaciones de `step7/run.py` mueren.
- `step7/equiv.sh` y `step7/gate.sh` se volvieron a correr sobre el árbol final, porque `removeSorted` cambia todo borrado de `Normalize`:
  - los ejemplos oficiales dan lo mismo que en el paso 7 (`step7/counts.txt`). La única diferencia con `main` es R5 `Observation-decimal.json`, donde la errata de §11 quita dos `TYPE_INVALID_FORMAT` falsos;
  - en la puerta, la rama da lo mismo que en el paso 7 (`step7/gate-branch.txt`), sin errores de slicing; `main` los sigue dando (`step7/gate-main.txt`).
- Criterio de §3:
  - las sondas coinciden con HL7, con las excepciones declaradas;
  - en `mut-type-000` y `mut-type-004` no hay `SLICING_*` falso;
  - en `mut-type-013` falta `DT_Identifier_System`, una regla que gofhir no tiene: incremento aparte;
  - los ejemplos oficiales son iguales a `main`, salvo la corrección de §11;
  - costo de CPU +0,3 % en R4.
- **Pendiente, en incrementos aparte:**
  - decimales fuera de `float64` en todo el validador (R1-2 y el número JSON `1e400`);
  - la regla «Identifier.system must be an absolute reference»;
  - `1e2` como número JSON en un `integer`;
  - el mensaje de un número grande en notación de `float64`;
  - `ele-1` de objeto en lugar de arreglo.
- **Borrador para HL7:** la caída con `size: 12345678901234567890` (`probes2/crash/`).
