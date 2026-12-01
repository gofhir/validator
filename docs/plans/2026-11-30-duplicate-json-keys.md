# #221: claves JSON repetidas (plan v3, 30-11-2026)

Issue: gofhir/validator#221. Revisión previa: [evidence/2026-11-30-duplicate-json-keys/prior-review.md](evidence/2026-11-30-duplicate-json-keys/prior-review.md).

## 1. Alcance

**Problema.** Un objeto JSON con un nombre repetido pasa sin issues, y gofhir valida el último valor
(`encoding/json`).

**Qué dice la especificación.** json.html (R4 §2.6.2, R5 §2.1.6.4) dice: «Property names SHALL be unique».

**Qué hace HL7 7.0.4** (en R4, R4B y R5):
- informa `DUPLICATE_JSON_PROPERTY_KEY`, con severidad error, una vez por nombre, en el objeto que lo contiene;
- valida el primer valor;
- no lee el valor ignorado.

**Decisiones del usuario (30-11):**
- se valida el primer valor;
- el duplicado se informa siempre, también en `resourceType` y en una propiedad desconocida.

**Dentro del alcance:** todo lo que lee la entrada de `Validator.Validate`: los datos decodificados, `Normalized.Raw`
(FHIRPath, extensiones) y la ubicación por línea y columna.

**Fuera del alcance (§9):**
- #222 (UTF-8 inválido);
- los puntos de entrada de bajo nivel que decodifican bytes por su cuenta (`cardinality`, `primitive`, `binding`,
  `extension` y `fixedpattern` con `[]byte`).

## 2. Diseño

### 2.1 Detección: `internal/jsondup`

`Find(src []byte) []Duplicate` recorre la entrada, que ya pasó `json.Unmarshal` y por lo tanto es JSON válido, con
una pila de inicios y un único buffer de rangos de nombres (prototipo en `evidence/…/bench/`).

- **Sin duplicados:** devuelve `nil` y no asigna memoria. Esto se comprueba con un test de asignaciones, como el de
  `internal/objectkeys`.
- **Nombres:** se comparan desescapados (`gender` repite `gender`). El camino rápido compara bytes y desescapa
  solo los nombres que tienen `\`.
- **`Duplicate`:** guarda el nombre (desescapado) y la ruta del objeto que lo contiene, como la escribe la fuente:
  - la raíz es el primer `resourceType` de la raíz;
  - cada propiedad es `.nombre`, y cada ítem de un arreglo, `[i]` con el índice escrito;
  - un segmento `_x` se escribe `x` (json.html: `_x` lleva el id y las extensiones del primitivo `x`).

  Ejemplos que coinciden con HL7: `Patient.gender` para `_gender`, `Patient.contained[0].name` para `_name` en un
  contenido, `Patient.contained[0]`, `Bundle.entry[0].resource` y `Parameters.parameter[0].resource`.
  `_given[1]` es `Patient.name[0].given[1]`; HL7 informa `Patient.name[0].given` y pierde el índice (diferencia
  declarada, §6).
- **Rutas internas:** `Find` guarda los segmentos y el offset de cada objeto, no una cadena. La expresión se arma al
  final. Un nombre que no es un identificador simple de FHIRPath (`[A-Za-z_][A-Za-z0-9_]*`) se escribe como
  identificador delimitado: entre comillas invertidas, con `` \` ``, `\\` y `\uXXXX` para los caracteres de control
  (FHIRPath, «Identifiers»; ronda 2, hallazgo 1). Se prueba con comillas invertidas, barras, espacios y puntuación.
- **Ubicación por offset:** la línea y la columna de un duplicado se cargan desde el offset del objeto que lo
  contiene, sin pasar por `enrichLocations` ni por el análisis de la expresión (`location.parseFHIRPath` no entiende
  identificadores delimitados). Queda documentado, y `location` no cambia.
- **Objetos anchos:** con hasta 16 nombres se busca en forma lineal; con más, cada objeto pasa a un índice por hash
  (ronda 1, hallazgo 7). El costo es lineal en el tamaño de la entrada.
- **Un issue por nombre y por objeto.**
- **Valor ignorado:** no se informa ningún duplicado que esté dentro de un valor que se va a quitar, porque HL7 no
  lo lee.

### 2.2 Limpieza: `jsondup.Blank(src, dups)`, del mismo largo (ronda 1, hallazgos 1 y 6)

Devuelve una copia de la entrada en la que cada miembro repetido, desde su coma anterior hasta el final de su valor,
queda reemplazado por espacios, salvo los saltos de línea, que se conservan. Lo demás queda byte a byte.

- El resultado mide lo mismo y tiene los mismos offsets, líneas y columnas.
- Es JSON válido, porque el miembro y su coma se vuelven espacio en blanco.
- No tiene duplicados, y la primera aparición queda donde estaba.

Todo lo que lee bytes trabaja sobre esta copia: `json.Unmarshal`, `exactjson`, los `objectSpans` de `constraint`,
`Normalized.Raw` (FHIRPath y el scope de las extensiones) y `location` (línea y columna). Ninguno puede ver ya un valor
descartado, y la ubicación da lo mismo que sobre la fuente. `Stats.ResourceSize` no cambia. Solo se llama si `Find`
encontró algo.

### 2.3 `Validate`

1. Se llama a `jsondup.Find(resource)` **antes** de decodificar, y solo si la entrada es sintácticamente válida.
   - **Camino común:** se decodifica primero. Si `json.Unmarshal` no falla, se llama a `Find`.
   - **Si `Unmarshal` falla:** se llama a `Find` solo si `json.Valid` acepta la entrada. Así, un valor que se va a
     descartar y que `float64` no puede representar (`"active":1e999` repetido) no impide validar (ronda 1,
     hallazgo 2; HL7 en `ignored-huge-number`).
   - Un `1e999` en el valor que se conserva sigue siendo «Invalid JSON», como hoy para cualquier `1e999`; eso va a la
     cola (§9).
2. Si hay duplicados, `resource` pasa a ser `Blank(resource)` para todo lo que sigue, y se decodifica de nuevo.
3. Si el `resourceType` de la raíz falta o no es un string, gofhir se detiene como hoy y no informa duplicados, igual
   que HL7 (`rt-missing-dup`, `rt-number-dup`). Si no, se agrega un issue `STRUCTURE_DUPLICATE_PROPERTY` por cada
   duplicado, con severidad error, código `invalid` y el texto «The JSON property '{name}' is a duplicate and will be
   ignored».

**Rutas escritas (ronda 1, hallazgo 4):** estos issues entran al mismo `writtenIssues` que crea `normalize`. Se le
pasa la lista de duplicados y los registra junto con los de forma, de modo que `Normalize` no los traduce. HL7 usa el
índice escrito (`array-item-removed-then-dup`: `Patient.name[1]`, después de quitar `name[0]`).

**Orden:** los issues de duplicado van antes que los de forma, en el orden en que aparecen en la fuente. Se prueba con
una igualdad de listas, no de multiconjuntos.

**`resourceType` repetido (decisión del usuario):** se informa, y vale el primero. HL7 no lo informa y usa el último;
esa diferencia queda declarada en §6.

### 2.4 Sin hardcoding

La regla sale de la sintaxis JSON y de json.html: la unicidad, y `_x` como compañero de `x`. La clave `resourceType`
ya es parte del formato (ADR-005). No se nombra ningún elemento ni recurso FHIR.

## 3. Criterio de salida

1. Los casos de §4 coinciden con HL7 7.0.4 en R4, R4B y R5, todos medidos en las tres versiones (ronda 1, hallazgo
   5), salvo las diferencias declaradas en §6, que también tienen test.
2. `Find` sin duplicados no asigna memoria. El costo en `BenchmarkValidate` sobre los datos reales es menor al 1 %.
3. Los datos reales no cambian (no tienen duplicados) y las mutaciones de §5 mueren todas.
4. `make check` en verde.

## 4. Tests

- **Contra HL7:** `pkg/validator/duplicate_keys_test.go`, con las sondas de `probes/cases` (29) y `plan-r1/cases` (16,
  que incluyen las 6 de `cases2`) × 3 versiones, todas medidas en las tres.
  Los esperados salen de las salidas de HL7, resumidas en `expected.json`, nunca de gofhir.
  - Se comparan los issues de duplicado (nombre y ruta) y los que dependen del valor elegido: binding, formato,
    cardinalidad, `ref-1`, `dom-3` y la resolución de referencias.
  - El oráculo compara multiconjuntos exactos sobre esos tipos de issue.
- **Unitarios de `jsondup`:**
  - tabla de casos: escapes, anidamiento profundo, arreglos, valores con `{`, `}`, `"` o `,` dentro de strings,
    espacios y saltos de línea, y un nombre repetido tres veces;
  - **fuzz** (`FuzzStrip`), contra una implementación de referencia con `json.Decoder` que se queda con el primer
    valor. Se comprueba que:
    - `Strip(src)` es JSON válido y no tiene duplicados;
    - `json.Unmarshal(Strip(src))` es igual a la referencia;
    - `Strip` es idempotente;
    - sin duplicados, `Find` devuelve `nil` y `Strip` no cambia nada;
  - **metamórficos:** cambiar los espacios o el orden de los objetos sin duplicados no cambia lo que se encuentra;
  - **conservación de bytes (ronda 1, hallazgo 6):** fuera de los rangos borrados, `Blank(src)` es igual a `src` byte a
    byte, y con el mismo largo, así que los números quedan escritos igual;
  - **semillas:** pares surrogados escapados (`\ud83d\ude00`), `\"` dentro de un nombre, quitas seguidas, el
    duplicado primero, en el medio y al final, y comas al borde.
- **Lectores de bytes:** un test por lector sobre una entrada con duplicados y valores distintos: `exactjson` (un
  decimal escrito distinto en cada aparición), FHIRPath (una invariante sobre el valor), el scope de las extensiones y
  `location`. La ubicación tiene casos de varias líneas, con el duplicado en un contenedor y en una hoja.

## 5. Mutaciones (en una copia)

- **M1:** vale el último valor.
- **M2:** un issue por cada aparición repetida, en vez de uno por nombre.
- **M3:** se informan los duplicados dentro de un valor ignorado.
- **M4:** se comparan los nombres sin desescapar.
- **M5:** `_x` no se traduce a `x` en la ruta.
- **M6:** se exime a `resourceType`.
- **M7:** `Strip` deja una coma sobrante.
- **M8:** no se vuelve a decodificar.
- **M9:** los issues no se registran como escritos, y `Normalize` los traduce.
- **M10:** se borra un issue de `expected.json`.
- **M11:** `Blank` borra la línea (cambia los offsets): falla la ubicación.
- **M12:** `exactjson` o `location` leen la entrada original: el test de lectores ve el valor descartado.
- **M13:** `Find` se llama solo después de un `Unmarshal` que no falla: muere `ignored-huge-number`.
- **M14:** un objeto ancho sin índice por hash. Lo detecta un test de escala: el tiempo con 10 000 nombres no puede
  ser más de 20 veces el de 1 000, porque con búsqueda lineal es unas 100 veces.
- **M15:** un nombre con una comilla invertida sin escapar en la expresión: falla el test de rutas.

## 6. Diferencias deliberadas con HL7, y reporte

- **`kept-huge-number` (ronda 2, hallazgo 2):** con `1e999` en el valor que se conserva, gofhir da solo «Invalid JSON»
  en todo el recurso, como hoy con cualquier `1e999`. HL7 da el duplicado y dos errores de tipo booleano. El test
  afirma ese resultado de gofhir, no lo excluye. Está a la cola (§9).

- **`resourceType` repetido:** gofhir lo informa y valida el primero. HL7 no lo informa y valida el último, al revés
  de su propia regla para las demás propiedades y en contra de «SHALL be unique».
- **Propiedad desconocida repetida:** gofhir informa el duplicado además de «Unknown element». HL7 da solo
  «Unrecognized».
- **`_x` en un arreglo:** gofhir da `Patient.name[0].given[1]`. HL7 da `Patient.name[0].given`, sin índice.
- **Borrador E para HL7:** los tres puntos anteriores. Lo publica el usuario.

## 7. Costo

Medido en el prototipo, que compara nombres crudos y reusa buffers: 2,9 µs en un Patient de 3,7 KB y 19,5 ms en un
Bundle de 35 MB, sin asignar memoria. Ese prototipo no cuenta todo (ronda 1, hallazgo 7). Se mide de nuevo el `Find`
completo:
- con escapes y con el índice por hash;
- con el buffer en frío y con el pool;
- con llamadas concurrentes;
- con objetos anchos y profundos;
- con entradas leídas con control de error.

Además, `BenchmarkValidate` y los datos reales, en tiempo y RSS.

**Objetivos y cobertura (ronda 2, hallazgo 3):**
- **Cero asignaciones** con el pool ya caliente y sin duplicados. Con el buffer en frío y con llamadas concurrentes se
  informa la cuenta, sin objetivo.
- **Casos medidos:**
  - anchos de 16, 17 y 10 000 nombres (la escala, no un tiempo absoluto);
  - nombres escapados;
  - JSON mal formado (el camino `json.Valid` después de un `Unmarshal` que falla);
  - `1e999` en el valor ignorado y en el que se conserva.

## 8. Dependencias

Ninguna nueva. No se usa `encoding/json/v2` (`GOEXPERIMENT`): es experimental, y además se queda con el último valor
o rechaza la entrada.

## 9. A la cola

- #222.
- Un número que `float64` no representa, en un valor que se conserva: hoy da «Invalid JSON» en todo el recurso. HL7
  lo lee como número y da errores de tipo (`kept-huge-number`).
- Los puntos de entrada de bajo nivel que reciben `[]byte` (§1).
- El aviso a la sesión de mhd para que repita la puerta del 011 cuando se mergeen #221 y #222.

## 10. Ronda 1 (Codex, 30-11-2026)

Codex no pudo correr Go en su sandbox. Verifiqué yo lo que se podía medir, y las sondas nuevas están en `plan-r1/`
(16 × 3 versiones).

| # | Hallazgo | Resolución |
|---|---|---|
| 1 (alta) | `location` sobre la entrada original resuelve rutas dentro de un valor descartado | **Aceptado, confirmado:** `Patient.name[0].family` cae en la línea 3, en el segundo arreglo. `Blank` del mismo largo (§2.2), y todo lee la copia |
| 2 (media) | Un valor descartado que `float64` no representa impide detectar | **Aceptado, confirmado:** `json.Valid` acepta y `Unmarshal` falla. §2.3, punto 1; HL7 en `ignored-huge-number` |
| 3 (media) | Raíz sin `resourceType` y nombres con `.` dejan la ruta mal definida | **Aceptado:** HL7 se detiene sin informar duplicados (`rt-missing-dup`, `rt-number-dup`), y gofhir también. Rutas por segmentos y offset, con nombres entre comillas invertidas (§2.1) |
| 4 (media) | M9 no tiene un caso que la mate, y el orden queda sin definir | **Aceptado:** `array-item-removed-then-dup` (HL7: `Patient.name[1]`). Registro en `writtenIssues` y orden por lista (§2.3) |
| 5 (media) | R4B no está medido en `cases2`, y faltan `_given`, compañeros anidados y `Parameters` | **Aceptado:** las 16 sondas de `plan-r1/`, en las tres versiones. `_given` muestra una diferencia de ruta con HL7 (§6) |
| 6 (media) | La igualdad semántica del fuzz no prueba que se conserven los bytes, y faltan lectores (`exactjson`, `objectSpans`) | **Aceptado:** confirmé que los dos leen bytes y se quedan con el último valor. Se resuelve con `Blank` y los tests de §4 |
| 7 (media) | El costo omite trabajo y peores casos (objetos anchos cuadráticos, buffers reusados) | **Aceptado:** índice por hash desde 16 nombres, mediciones de §7 y M14 |

## 11. Ronda 2 (Codex, 30-11-2026)

Fue una revisión estática: el sandbox no le dejó escribir. Confirmó que las resoluciones de la ronda 1 son correctas:
- borrar la coma anterior sirve para el duplicado en el medio, al final y seguidos;
- `location` cuenta bytes y reinicia solo en LF, así que CRLF y UTF-8 conservan sus coordenadas;
- el registro de `writtenIssues` resuelve la renumeración;
- no hay hardcoding.

| # | Hallazgo | Resolución |
|---|---|---|
| 1 (media) | El escape de la expresión está incompleto (comillas invertidas, barras, otros caracteres), y `location.parseFHIRPath` no entiende identificadores delimitados | **Aceptado:** identificador delimitado completo de FHIRPath, ubicación por offset sin analizar la expresión, M15 (§2.1) |
| 2 (media) | `kept-huge-number` contradice el criterio de salida | **Aceptado:** es una diferencia declarada y el test la afirma (§6) |
| 3 (baja) | Los objetivos de asignaciones y la cobertura del costo son imprecisos | **Aceptado:** §7 y M14 por escala |

## 12. Ronda 3 (Codex, 30-11-2026): converge

No quedan hallazgos medios ni altos. Codex revisó en modo estático y confirmó tres cosas:
- `enrichLocations` solo ubica los issues que todavía no tienen `Location` (`validator.go:1113`), así que alcanza con
  cargarla de antemano;
- la diferencia de `kept-huge-number` encaja con la excepción del criterio de salida;
- M14 por escala separa una búsqueda lineal de una cuadrática.

Plan v3 listo para la aprobación del usuario (paso 4).

## 13. Tests (paso 5, 30-11-2026)

- **Casos y esperados:** `pkg/validator/testdata/duplicate_keys/`, con 45 casos y `expected.json` (199 issues), que
  sale de las salidas de HL7 7.0.4 vía `tests/summarize.py`.
- **Tests:**
  - `pkg/validator/duplicate_keys_test.go`: comparación con HL7, orden, lectores de bytes y ubicación. La ubicación
    se comprueba con línea y columna exactas, calculadas sobre el texto de entrada.
  - `internal/jsondup/` (stubs): tabla, propiedades de `Blank`, fuzz contra una referencia que se queda con el primer
    valor, cero asignaciones y escala.
- **Diferencias:**
  - las deliberadas del §6 van en `dkDeliberate`;
  - una diferencia previa, ajena a #221, va en `dkKnown`: `choice-two-types`, donde HL7 da «Unrecognized property»
    y gofhir `STRUCTURE_CHOICE_MUTUAL_EXCLUSION`.
- **Rojo** (`tests/red.txt`): `TestDuplicateKeysMatchHL7` falla en 117 subtests y pasa en 18 (los casos sin
  duplicados y los que se detienen en `resourceType`). Los tests de orden, lectores, ubicación y `jsondup` fallan,
  salvo el de cero asignaciones, que pasa con los stubs.

## 14. Implementación (paso 6, 30-11-2026)

- **Archivos:**
  - `internal/jsondup/jsondup.go`: `Find` y `Blank`;
  - `pkg/issue/diagnostics.go`: `DiagStructureDuplicateProperty`;
  - `pkg/validator/validator.go`: `readResource` y `reportDuplicates`; `normalize` registra los duplicados en
    `writtenIssues`;
  - `internal/tools/hl7diff/families.json`: la familia `duplicate-json-property`, con el sí del usuario.
- **Correcciones de los tests del paso 5,** sin tocar ningún esperado de HL7:
  - en tres casos de `jsondup_test.go`, el escape se había decodificado al escribirlos (`"`, `\` y el par
    surrogado en mayúsculas y minúsculas); ahora prueban lo que dicen sus nombres;
  - lint de los tests.
- **Verificación:**
  - `go test ./pkg/validator/ -run Duplicate` en verde, incluida la comparación con HL7;
  - `jsondup` en verde, también con `-race`;
  - `FuzzBlank` 60 s (3,2 M ejecuciones) sin fallas;
  - `make check` en verde.
- **Costo del `Find` real**, sin asignaciones con el pool caliente:
  - Bundle de 35 MB: 27–30 ms (`json.Unmarshal`: 97 ms);
  - Patient de 3,7 KB: 3,7–3,9 µs;
  - con 1 000 y 10 000 nombres: 27 µs y 280–306 µs, que es lineal.
  
  El prototipo daba 19,5 ms en el Bundle; la diferencia está en el desescape y el índice por hash.

Próximo: paso 7 (datos variados, metamórficos y mutaciones M1–M15 en una copia).

## 15. Datos variados y mutaciones (paso 7, 30-11-2026)

Evidencia en `evidence/2026-11-30-duplicate-json-keys/step7/`: el programa, las listas de archivos, los resultados
metamórficos, los hashes de los dumps y las mutaciones con su resultado.

- **Equivalencia:** 339 (R4), 363 (R4B) y 360 (R5) ejemplos oficiales, con los 8 Bundles más grandes. La rama y
  `main` dan dumps idénticos byte a byte, ubicaciones incluidas: 37 485, 16 561 y 11 019 issues (`dumps.sha256`).
- **Metamórficos:** en la rama, sin violaciones (`meta-*.txt`), salvo los archivos de más de 3 MB, que quedaron fuera
  (8, 4 y 3):
  - cambiar los espacios: 993, 1 077 y 1 071 variantes;
  - repetir un miembro con el mismo valor: 331, 359 y 357;
  - repetirlo con otro valor: las mismas cantidades.
- **Tiempo y RSS:** R4 corrido dos veces, `main` 14,46 y 14,28 s, la rama 14,51 y 14,44 s; RSS de 446 a 477 MB en las
  dos. El costo de `Find` no se nota.
- **Mutaciones:**
  - **M9 sobrevivió y se quitó el código:** registrar los duplicados en `writtenIssues` no cambiaba ninguna salida.
    - Llevan `Location` desde el offset, así que `locate` no se consulta.
    - `WrittenResources` (`edits.written` con `resourcesOnly`) deja siempre el índice escrito.
    - Probado con ítems quitados antes y después del duplicado, en `name`, `given`, `identifier`, `telecom`,
      `contained` y `entry`.
    - `normalize` vuelve a su firma de `main`.
  - **M11 sobrevivía en el validador:** solo la mataba el test de `jsondup`. `TestDuplicateKeysLocations` ahora
    tiene un error (`birthDate`) después de un miembro borrado que ocupa dos líneas; la mutación lo deja en la línea
    4 y no en la 5.
  - **Las 14 restantes** se volvieron a correr sobre el árbol final con sus parches (`mutations/`), y mueren todas
    (`mutations/result.txt`).
  - **M14 se mide por tiempo:** se toma el mínimo de 7 corridas, y el margen es el doble de lo esperado (límite 20
    veces, esperado 10, lineal 100).
- `make check` en verde.

## 16. Code review, ronda 1 (Codex, 30-11-2026)

Codex no pudo correr Go: el sandbox no le dejó crear el caché. Los dos hallazgos los confirmé con Go, en una copia.

| # | Hallazgo | Resolución |
|---|---|---|
| 1 (media) | Con un hash fijo (FNV-1a), nombres elegidos para chocar vuelven cuadrático `Find` en una entrada sin duplicados | **Confirmado:** con 1 000 nombres que chocan, 0,88 ms; con 4 000, 13,4 ms (15 veces). Se usa `hash/maphash` con una semilla aleatoria por proceso, de la biblioteca estándar. Test: `TestFindCollidingNamesScaleLinearly`, con nombres que chocan en FNV-1a (M16, volver a FNV, muere) |
| 2 (baja) | Si se quita un ítem en otra parte, `express` reescribe la ruta de un duplicado con nombre delimitado: ``Patient.`a.b[01].c` `` sale como ``Patient.`a.b[1].c` `` | **Confirmado:** en el §15 concluí que el registro en `writtenIssues` era código muerto, y era incorrecto, porque `edits.written` reformatea el índice y parte por puntos. Vuelve el registro. Test: `TestDuplicateKeysDelimitedNameAfterRemovedItem`, que mata M9 |

Las 16 mutaciones (M1–M16, sin M9 en el §15) mueren en el árbol corregido, y `make check` queda en verde.

## 17. Code review, ronda 2 (Codex, 30-11-2026)

Codex confirmó las dos correcciones de la ronda 1:
- la semilla aleatoria resuelve las colisiones precalculadas, y el crecimiento de la tabla deja posiciones vacías;
- el registro en `writtenIssues` conserva las rutas de los duplicados.

| # | Hallazgo | Resolución |
|---|---|---|
| 1 (media) | En un objeto de hasta 16 nombres, cada repetición de un nombre corto vuelve a desescapar un nombre largo anterior: el costo es su largo por cada repetición, y el hash no entra | **Confirmado en Go:** con un nombre de 20 000 `a`, 1 000 repeticiones hacen 1 002 decodificaciones (69 ms) y 4 000 hacen 4 002 (276 ms), en 144 KB. Cada nombre con escapes se desescapa una sola vez, en `scanner.names`, y `bytes.Equal` compara primero los largos. Test: `TestFindRepeatedNameAfterLongEscapedName`, contra el mismo nombre sin escapes, mata M17 (decodificar en cada comparación): 3 381 veces, límite 30 |

**Ajustes de la verificación:**
- Mi primera versión del test comparaba repeticiones con el nombre largo fijo, y M17 sobrevivía, porque su costo también es lineal en las repeticiones. Ahora compara contra el nombre sin escapes.
- Mi primer M17 asignaba memoria, y lo mataba el test de asignaciones; se rehízo sin asignar.
- M4 se rehízo sobre el código nuevo (`canon` devuelve los bytes crudos) y muere.

**Resultado:** las 17 mutaciones (M1–M17) mueren y `make check` queda en verde.

## 18. Code review, ronda 3 (Codex, 30-11-2026): no converge

Codex confirmó la corrección de la ronda 2: no hay aliasing de `names`, y la memoria es lineal en la entrada.
Encontró un hallazgo nuevo de severidad media.

**Hallazgo:** con duplicados anidados a gran profundidad, la memoria y el tiempo son cuadráticos.
- Entrada: `{"a":PREV,"x":0,"x":1}` envuelto n veces, bajo un Patient.
- Causa: cada duplicado copia todos los segmentos de sus ancestros en `segs` (`jsondup.go:321`), y `finish` arma
  cada ruta entera (`:360`). Además, `release` retiene `segs` y `paths` aunque hayan crecido mucho (`:105`).
- Lo confirmé en Go con la sonda `evidence/2026-11-30-duplicate-json-keys/review-r3/deep_probe_test.go.txt`:

| n | Entrada | Tiempo | Memoria asignada | Expresiones |
|---|---|---|---|---|
| 1 000 | 18 KB | 13,5 ms | 71 MiB | < 1 MiB |
| 2 000 | 36 KB | 40 ms | 275 MiB | 3 MiB |
| 4 000 | 72 KB | 167 ms | 1 065 MiB | 15 MiB |

**Dos partes:**
- **Lo evitable:** la memoria asignada es unas 70 veces el tamaño de las expresiones. Se corrige compartiendo la
  ruta de los ancestros (un segmento por objeto, con un puntero al padre), armando cada expresión una sola vez y
  soltando del pool los buffers grandes.
- **Lo propio de la salida:** n duplicados a profundidad n tienen rutas que suman n² caracteres (15 MiB con
  n = 4 000). Le pasa a cualquier issue repetido por nivel, y no solo a #221. Acotarlo requiere un tope de issues o
  de bytes de rutas, que es una decisión de diseño.

**Estado:** se llegó al tope de 3 rondas sin converger, así que el incremento se detiene y queda para que el usuario
decida.

## 19. Decisión del usuario después de la ronda 3 (30-11-2026)

El usuario pidió corregir («corrije»). Se aplica la opción recomendada:
- **Se corrige lo evitable.** Cada objeto ancestro tiene un solo nodo de ruta, con un puntero a su padre, que
  se crea al primer duplicado que lo necesita. Cada expresión se arma una sola vez, en un buffer reusado, y
  `release` suelta los buffers que crecieron mucho.
- **No se corrige aquí lo propio de la salida.** n duplicados a profundidad n producen n² caracteres de rutas.
  Queda como issue aparte para todo el validador: un tope de issues o de bytes de rutas.

**Test primero:** `TestFindDeepDuplicatesAllocateLikeTheirOutput` (`internal/jsondup/alloc_test.go`). Usa 2 000
niveles y exige que la memoria asignada sea a lo más 4 veces la suma de las expresiones y la entrada. Con el
código de la ronda 3 falla: 282 MiB para 4 MiB de expresiones.

**Implementación** (Sonnet): `seg` y `paths [][2]int` se reemplazan por un árbol de `node`, cada uno con su
`parent`. Cada `frame` guarda el nodo de su miembro actual y lo invalida al leer un nombre nuevo o en la coma de
un arreglo. Los frames que tienen nodo forman un prefijo de la pila, así que `repeated` crea solo los nodos que
faltan. `finish` recorre los padres y escribe en un buffer reusado. `release` suelta `nodes`, `paths`, `ord`,
`sc1` y `sc2` cuando crecen mucho.

**Medición** con la sonda de la ronda 3, salida en `evidence/2026-11-30-duplicate-json-keys/review-r3/after-fix.txt`:

| n | Antes | Después | Expresiones |
|---|---|---|---|
| 1 000 | 71 MiB, 13,5 ms | 1 MiB, 3,9 ms | < 1 MiB |
| 2 000 | 275 MiB, 40 ms | 5 MiB, 17 ms | 3 MiB |
| 4 000 | 1 065 MiB, 167 ms | 20 MiB, 70 ms | 15 MiB |

Lo que queda es la salida en sí, que suma n² caracteres. Queda como issue aparte.

**Mutaciones**, todas corridas sobre el código nuevo (`step7/mutations/result.txt`):
- **M18** (no invalidar el nodo en la coma de un arreglo) muere en `TestFind`.
- **M19** (no invalidarlo al leer un nombre nuevo) sobrevivía: ningún caso tenía duplicados bajo dos miembros
  hermanos. Se agregó el caso «duplicates under sibling members» a `TestFind` y ahora muere.
- **M4, M9, M16 y M17** se rehicieron sobre el código actual y sus parches quedaron guardados: el de M4 era de
  antes de la ronda 2, y los otros tres no se habían guardado.
- **Resultado:** las 19 mutaciones (M1–M19) mueren.
