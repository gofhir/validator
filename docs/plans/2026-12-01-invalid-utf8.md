# #222: UTF-8 inválido y surrogates sueltos (plan v3, 01-12-2026)

Revisión previa: [evidence/2026-12-01-invalid-utf8/prior-review.md](evidence/2026-12-01-invalid-utf8/prior-review.md).

## 1. Decisiones del usuario (01-12-2026)

- **UTF-8 inválido:** se informa como error.
- **Surrogate suelto escapado:** se informa como error.
- **BOM al inicio:** queda fuera; va como incremento aparte.

## 2. Alcance

### 2.1 Qué se informa

Hay dos defectos posibles en un string JSON, sea un nombre de propiedad o un valor:

| Defecto | Regla | ID | Severidad y código |
|---|---|---|---|
| Bytes que no son UTF-8 (RFC 3629 §3): byte suelto, forma sobrelarga, secuencia truncada, surrogate codificado (ED A0..BF), más de U+10FFFF | json.html (R4 §2.6.2, R5 §2.1.6.4): «The character encoding is always UTF-8» | `STRUCTURE_INVALID_UTF8` | error, `invalid` |
| Escape `\uD800`–`\uDFFF` que no forma un par válido (un alto seguido de un bajo), con el escape contado por paridad de barras | **Inferencia, no regla explícita** (ronda 1, hallazgo 1): datatypes.html, `string`, dice «A sequence of Unicode characters» y un surrogate no es un escalar Unicode (Unicode §3.9, D76). La RFC 8259 §8.2 admite el escape en la gramática y solo advierte que no es interoperable. La severidad es una decisión del usuario (01-12) | `STRUCTURE_LONE_SURROGATE` | error, `invalid` |

**Nombres de propiedad:** son strings JSON como los valores, así que la regla de codificación de json.html los cubre igual (ronda 1, hallazgo 1).

**Granularidad:**
- Un issue por string y por defecto, aunque el string tenga varias secuencias malas.
- Un string con los dos defectos da dos issues.

**Mensajes** (en inglés, como el resto de los diagnósticos):
- `The JSON {kind} {quoted} is not valid UTF-8; its invalid bytes are read as U+FFFD`
- `The JSON {kind} {quoted} contains an unpaired surrogate escape; it is read as U+FFFD`

En ambos, `{kind}` es `property name` o `string value`, y `{quoted}` es el string ya decodificado.

**Ruta (`Expression`):** con las mismas reglas de `jsondup`:
- un valor va en la ruta del elemento que lo contiene (`Patient.name[0].family`, `Patient.name[0].given[1]`);
- un nombre de propiedad va en la ruta del objeto que lo contiene, como un duplicado;
- un `_x` se escribe `x`, y un nombre que no es identificador simple va delimitado.

**Ubicación:** la línea y la columna de la comilla de apertura del string.

### 2.2 Qué valor se sigue validando

El que entrega `encoding/json` **después** de quitar los duplicados (#221). `encoding/json` lee cada secuencia
inválida y cada surrogate suelto como U+FFFD (ronda 1, hallazgo 4). Las reglas del tipo siguen corriendo sobre ese
valor: por ejemplo, `ma�le` no está en el value set y `p�1` no es un `id`. No se reemplaza ni se quita nada más.

**Nombres que chocan al decodificar:** un nombre `\ud800`, un byte FF y un U+FFFD escrito tal cual dan la misma
clave. `jsondup` compara los nombres decodificados como `encoding/json`, así que los toma como duplicado y se queda
con el primero. Se mantiene y se prueba en los dos órdenes.

**Frente a HL7** (ronda 1, hallazgo 5): HL7 también reemplaza, pero no siempre igual.
- Un surrogate escapado en un nombre sale como `?` en el texto de HL7.
- Go lee ED A0 80 como tres U+FFFD.

La comparación con HL7 se hace por puntos de código y enumera esas diferencias una por una. No se afirma que haya
paridad literal.

### 2.3 Dónde va (arquitectura)

**Repositorio dueño:** `validator`. `server` no valida la codificación y depende del validador.

**Paquete:** `internal/jsondup` ya recorre todos los strings de la fuente en una pasada, con la pila de rutas, el
árbol de nodos, la escritura de expresiones y el desescape. La propuesta es generalizarlo en vez de duplicar ese
recorrido, en dos commits:
- **Commit 1, solo el renombre** (ronda 1, hallazgo 12): `internal/jsonsource` («lo que `encoding/json` oculta de la
  fuente»). Todos los tests de #221 pasan sin cambios y los dumps son idénticos.
- `Find` pasa a llamarse `Duplicates`; `Blank` queda igual.
- Se agrega `Strings(src) []BadString`, con los campos `Defect` (`InvalidUTF8` o `LoneSurrogate`), `IsName` (si es un
  nombre), `Value` (decodificado), `Expression` y `Offset` (la comilla).

**Camino rápido:** si `utf8.Valid(src)` es verdadero y no aparece ningún `\ud` ni `\uD`, `Strings` devuelve nil
sin recorrer ni asignar memoria. Solo si falla se hace la pasada que arma las rutas.
- El filtro puede dar falsos positivos (`"\\ud800"` es texto literal) pero no puede perder un escape real, porque
  ese escape contiene la subcadena.
- La pasada detallada cuenta la paridad de las barras (ronda 1, hallazgo 6).

**Orden en `Validate`:**
1. `json.Valid`. Si la entrada no es JSON válido, se informa solo «Invalid JSON», como hoy.
2. `Strings` sobre la **fuente original**, aunque `json.Unmarshal` falle por otra causa, como un número que se
   desborda (ronda 1, hallazgo 3).
   - La regla de json.html es sobre los bytes del documento, así que también se informa un string dentro de un
     miembro repetido que se ignora (ronda 1, hallazgo 2).
   - Para eso, el escáner sigue actualizando la ruta (nombres e índices) dentro de un miembro suprimido; solo
     sigue suprimida la detección de duplicados ahí (ronda 2, hallazgo 1). Hoy `jsondup.go:224` sale antes de
     registrar el nombre. Caso: `{"resourceType":"Patient","x":{},"x":{"a":{"b":"\ud800"}}}` da
     `Patient.x.a.b`, en la comilla de `"\ud800"`.
   - Un desborde de número sigue dando solo «Invalid JSON» como hoy (`kept-huge-number` de #221), más los issues
     de codificación.
3. Duplicados (#221) y `json.Unmarshal` de lo que queda, como hoy.
4. Los issues de codificación van después de los de duplicados y antes del resto. Se registran como escritos
   (`writtenIssues`), igual que los duplicados (ronda 1 de #221, hallazgo 2).

**Raíz** (ronda 1, hallazgo 9): se usa la misma regla que en #221. Si el `resourceType` de la raíz falta, no es
un string o es `""`, no se informa nada; hoy `validator.go:682` ya corta en ese caso.
- Si el defecto está en el propio valor de `resourceType`, la expresión es la raíz, con el nombre decodificado.
- Un nombre de raíz que no es identificador simple va delimitado, como cualquier otro tramo. Esto cambia también
  #221, y se prueba en los dos.

### 2.5 Sin hardcoding

La regla es léxica y sale de json.html y de la RFC 3629, iguales en R4, R4B y R5. No se nombra ningún elemento ni
recurso FHIR. La clave `resourceType` ya es parte del formato (ADR-005), así que no hace falta un ADR nuevo.

### 2.4 Fuera de alcance

- **BOM** (incremento aparte, decisión del usuario).
- **Caracteres de control** por debajo de 32 en un string: datatypes.html dice SHOULD NOT. Es otra regla y queda
  a la cola.
- **No caracteres** (U+FFFE, U+FFFF): son Unicode válido.
- **XML:** el validador solo recibe JSON.

## 3. Diferencias deliberadas con HL7

HL7 7.0.4 no informa ninguno de los dos defectos. Cada caso queda en `dkDeliberate`, con su cita, y se redacta un
borrador F para HL7 (`closing/`).

## 4. Criterio de salida

- **Los 37 casos de las sondas, en R4, R4B y R5:**
  - los inválidos dan exactamente los issues del §2.1, con su ruta y su ubicación;
  - los controles no dan ninguno;
  - el resto de los issues coincide con HL7 7.0.4, como hoy.
- **Sin cambios en el resto:** los dumps de los ejemplos oficiales (R4, R4B y R5) son idénticos a `main`, porque
  ninguno tiene UTF-8 inválido (se verifica).
- **Costo** (ronda 1, hallazgo 11; ronda 2, hallazgo 2):
  - cero asignaciones en el camino rápido;
  - **test de proporción**, en el repo: un corpus fijo sin ningún `\u` (los ejemplos oficiales que no lo tienen,
    concatenados en el test desde el caché de packages, más una entrada sintética de 1 MB generada con semilla
    fija). Compara `Strings` contra la pasada completa forzada, con el mejor de 7 corridas intercaladas después de
    un calentamiento. La cota es la mitad del tiempo, y se fija midiendo con margen;
  - las entradas con un par válido o un falso positivo (`"\\ud800"`) van a la pasada completa a propósito, y se
    miden aparte, sin cota: solo se informan;
  - **validación completa contra `main`**, como medición del paso 7 y no como test: los ejemplos oficiales de las
    tres versiones, 10 corridas intercaladas por rama en la misma máquina sin otra carga, mediana e intervalo de
    95 % por bootstrap de la diferencia. Se acepta si el intervalo queda por debajo de +3 %.
- **`make check`** en verde.

## 5. Tests (paso 5)

Los esperados salen de la especificación (§2.1), no de correr el código.
- **`internal/jsonsource`, tabla de `Strings`:** cada clase de RFC 3629 §3, sus bordes y sus controles:
  - U+007F, U+0080, U+07FF, U+0800, U+FFFF, U+10000 y U+10FFFF, válidos;
  - F4 90 y F5, inválidos;
  - C0, C1, E0 80, ED A0 y una secuencia truncada al final del string;
  - surrogates: alto suelto, bajo suelto, par invertido, dos altos, alto al final, alto seguido de un escape que
    no es `\u`, en mayúsculas y minúsculas;
  - el par válido como control;
  - posiciones: un nombre, un valor, un ítem de arreglo, un `_x`, un nombre delimitado, dentro de un miembro
    repetido y fuera de él;
  - paridad de barras (ronda 1, hallazgo 6): `"\\ud800"` no es defecto, `"\\\ud800"` sí, y `"\ud800\\udc00"` es
    un alto suelto;
  - un string con los dos defectos da dos entradas.
- **Fuzz `FuzzStrings`** (ronda 1, hallazgo 7): el oráculo no puede usar los tokens de `json.Decoder`, porque ya
  vienen con U+FFFD.
  - Un oráculo independiente, escrito en el test, ubica los spans crudos de cada string con su propio lexer, que
    tiene tests propios.
  - Clasifica cada span con `utf8.Valid` y su propio parser de escapes.
  - Para JSON válido, el multiconjunto de pares (offset, defecto) de `Strings` tiene que ser igual al del oráculo.
- **Asignaciones:** cero en el camino rápido (`!race`).
- **`pkg/validator`:** los 37 casos × 3 versiones en `testdata/invalid_utf8/`, con `expected.json`. Los issues que
  no son de codificación se toman de HL7 (`probes/hl7-*.json`), y los de codificación se escriben a mano desde el
  §2.1, cada uno con su cita.
- **Integración** (ronda 1, hallazgo 8), cada caso con su índice original, la posición exacta de la comilla (columna
  en bytes, como #221) y el registro completo de los issues de codificación como escritos:
  - `given:[1,"\ud800"]`, donde el primer ítem se quita y se renumera;
  - `_given` alineado;
  - un recurso contenido roto y una entry de `Bundle` rota;
  - ancestros con puntos y comillas invertidas;
  - un `resourceType` anidado inválido;
  - un desborde de número, retenido y quitado (ronda 1, hallazgo 3);
  - nombres que chocan al decodificar, en los dos órdenes (ronda 1, hallazgo 4);
  - una raíz vacía y una raíz con puntos (ronda 1, hallazgo 9).

## 6. Datos variados y mutaciones (paso 7)

- **Datos:** los ejemplos oficiales R4, R4B y R5, con dump idéntico a `main`.
- **Metamórficos:**
  - escribir un carácter válido como escape `\uXXXX` o como par de surrogates no cambia nada;
  - en un texto libre (un `string` o un `markdown` sin binding, que no sea referencia, discriminador ni nombre),
    insertar un byte inválido da exactamente un issue nuevo, en la ruta de ese string (ronda 1, hallazgo 10);
  - en esos mismos textos, partir un par válido (dejar solo el alto) da exactamente un issue nuevo;
  - en un código, un identificador o una referencia, el issue nuevo aparece, y los demás cambios se comparan
    contra el mismo valor escrito con U+FFFD tal cual.
- **Mutaciones previstas:**
  - aceptar las formas sobrelargas;
  - aceptar ED A0..BF;
  - aceptar lo que pasa de U+10FFFF;
  - tratar como par un alto seguido de cualquier `\u`;
  - informar un issue por secuencia en vez de uno por string;
  - no informar dentro de un miembro repetido (ronda 2, hallazgo 3);
  - no actualizar la ruta dentro de un miembro suprimido;
  - quitar el camino rápido (lo detecta el benchmark de proporción, no el test de asignaciones);
  - ignorar la paridad de las barras;
  - revisar solo la copia sin duplicados;
  - ruta del nombre en vez de la del objeto;
  - columna corrida en uno;
  - no registrar los issues como escritos.

## 7. Dependencias

Ninguna nueva: `unicode/utf8` y `unicode/utf16` son de la biblioteca estándar.

## 8. Al cerrar

- Avisarle a la sesión de mhd para que repita la puerta del 011.
- Redactar el borrador F para HL7.
- Abrir el issue del BOM.

## 9. Ronda 1 del plan (Codex, 01-12-2026)

Verifiqué en Go los hallazgos 3, 4 y 6 (sonda en el scratchpad): `1e400` pasa `json.Valid` y falla
`Unmarshal`; `\ud800`, FF y U+FFFD dan la misma clave; `"\\\ud800"` decodifica a U+FFFD, y `"\\ud800"` a texto.

| # | Sev. | Hallazgo | Resolución |
|---|---|---|---|
| 1 | media | El error del surrogate se presenta como regla explícita, y es una inferencia | **Aceptado:** §2.1 lo dice; también se justifica para los nombres |
| 2 | media | Revisar solo `kept` oculta bytes inválidos de un miembro repetido | **Aceptado:** `Strings` corre sobre la fuente original (§2.3) |
| 3 | alta | `Unmarshal` puede fallar con JSON válido (`1e400`) y hoy corta todo | **Aceptado, confirmado:** `Strings` corre si `json.Valid` acepta la entrada; tests con desborde retenido y quitado |
| 4 | media | Nombres que chocan al decodificar | **Aceptado, confirmado:** se define el valor después de quitar los duplicados; tests en los dos órdenes (§2.2) |
| 5 | media | La paridad con HL7 está exagerada (`na?me`, ED A0 80) | **Aceptado:** comparación por puntos de código y diferencias enumeradas (§2.2) |
| 6 | media | Faltan los casos de paridad de barras | **Aceptado, confirmado:** tests y mutación |
| 7 | alta | El oráculo del fuzz borraría su propia evidencia | **Aceptado:** lexer propio sobre los spans crudos y multiconjunto (offset, defecto) |
| 8 | media | Faltan los casos de integración que más fácil se rompen | **Aceptado:** lista del §5 |
| 9 | media | Raíz vacía y raíz que no es identificador simple | **Aceptado:** §2.3; la raíz delimitada también vale para #221 |
| 10 | media | El metamórfico «un issue nuevo» es falso para códigos y referencias | **Aceptado:** se restringe a texto libre (§6) |
| 11 | media | Las asignaciones no detectan que falte el camino rápido; no hay tolerancias | **Aceptado:** benchmark de proporción y tope de +3 % (§4) |
| 12 | baja | El renombre va mezclado con la extensión | **Aceptado:** commit 1 solo con el renombre; sin ADR, porque no se nombra nada de FHIR (§2.5) |

Plan v2.

## 10. Ronda 2 del plan (Codex, 01-12-2026)

| # | Sev. | Hallazgo | Resolución |
|---|---|---|---|
| 1 | media | Dentro de un miembro suprimido, el escáner no registra los nombres, así que la ruta saldría mal | **Aceptado, confirmado en el código** (`jsondup.go:224`): se exige mantener la ruta y se agrega el caso con su expresión y su ubicación (§2.3) |
| 2 | media | El gate de rendimiento no es reproducible; un par válido no pasa por el camino rápido | **Aceptado:** corpus fijo sin `\u` para la proporción, las entradas que van a la pasada completa se miden aparte, y la comparación con `main` se hace por bootstrap (§4) |
| 3 | baja | La lista de mutaciones contradecía la resolución 2 | **Aceptado:** la mutación es no informar dentro del miembro repetido |

Plan v3.

## 11. Ronda 3 del plan (Codex, 01-12-2026): converge

Los tres hallazgos de la ronda 2 quedan resueltos y no aparece nada nuevo de severidad media o mayor. El plan v3
pasa a la aprobación del usuario.

## 12. Paso 5: tests primero (01-12-2026)

Los escribió Sonnet y los revisé. Los esperados salen del §2.1 (`evidence/…/tests/encoding-expected.txt`, una
línea por issue con su regla) y de HL7 7.0.4 para el resto (`tests/hl7-*.json`). Nada sale de correr gofhir.

**Tests:**
- `internal/jsonsource`:
  - 151 casos de tabla (`TestStrings`, `TestStringsReuse`), documentos al azar y `FuzzStrings`;
  - un oráculo independiente con lexer y parser de escapes propios, y sus propios tests (10 + 33 casos);
  - 3 casos de raíz delimitada en `TestFind`;
  - el test de cero asignaciones y el de proporción.
- `pkg/validator`:
  - 67 casos × 3 versiones: las 36 sondas sin `bom` y 31 de integración;
  - 5 tests dedicados: registro como escrito, orden, ubicaciones, nombres que chocan y valor decodificado.

**Rojo por la razón correcta:**
- Faltan los issues de codificación, porque `Strings` es un stub.
- La raíz todavía no se delimita (`TestFind` y `TestFindIgnoresWhitespace`, casos de raíz).
- Los tests previos de #221 siguen en verde.

**HL7, observado:**
- Lee `\ud800` en un nombre como `?`, así que nunca lo cuenta como duplicado de U+FFFD.
- Solo informa duplicados de propiedades conocidas.
- En `nested-resource-type` da además un `dom-3` huérfano que gofhir no da; queda en `iuKnown`.

**Ambigüedades que dejó el paso 5, resueltas:**
1. **`resourceType` anidado con un defecto:** va en la ruta del elemento (`Patient.contained[0].resourceType`),
   con la regla general de los valores. La excepción es solo para la raíz, que no tiene otra ruta que su nombre.
2. **Orden:** los issues de codificación van después de los duplicados y antes de todo lo demás, incluido el
   «Invalid JSON» de un número que se desborda. Lo exige la implementación.
3. **Raíz:** la decide el primer `resourceType` de la raíz aunque no sea un string, como en #221.
4. **Un segundo `resourceType` de la raíz con un defecto:** va en `Patient.resourceType`, porque es un valor como
   cualquier otro.
5. **Cero asignaciones también en la pasada completa sin defectos:** es más estricto que el plan, y se mantiene.
6. **Largo de `Value`:** proporcional a la entrada, como el texto de HL7. Sin tope.

## 13. Paso 7: datos, metamórficos, rendimiento y mutaciones (01-12-2026)

Lo corrió Sonnet en una copia. Evidencia: `evidence/2026-12-01-invalid-utf8/step7/` (programas en `program/`).

- **Dumps de los ejemplos oficiales** (todos los recursos de los tres packages, con mensaje, ubicación y expresión):
  idénticos entre `main` y la rama (`counts.txt`, `dumps.sha256`). Ningún ejemplo tiene UTF-8 inválido ni `\ud`.
- **Metamórficos** (400 archivos por versión, semilla fija; `meta-*.txt`, `metaa-*.txt`): 0 violaciones.
  - Escapar como `\uXXXX` los caracteres no ASCII da los mismos issues.
  - Insertar un `0xFF` o un `\ud800` en un string da exactamente un issue nuevo, en la ruta y la ubicación
    esperadas; el resto coincide con el del mismo valor con U+FFFD escrito tal cual. El primer criterio («reemplazar
    por ASCII») era un defecto del oráculo: los `id` tienen formato. Se cambió por la referencia con U+FFFD.
- **Rendimiento** (`perf/`):
  - proporción (`TestStringsFastPathIsAtLeastTwiceAsFast`, 8 corridas): 0,093 en el corpus oficial y 0,33–0,40 en
    el sintético (cota 0,5);
  - validación completa, 10 corridas intercaladas por rama (`perf/result.txt`): CPU −1,02 %, IC 95 %
    [−1,81 %, +1,41 %]; pared −0,48 %, IC [−1,98 %, +3,16 %]; RSS dentro del ruido.
  - **No cumple del todo §4:** la máquina tenía otra carga (otras sesiones con Java; carga ~12) y R4 quedó fuera.
    El IC de CPU, que la carga ajena afecta menos, queda bajo +3 %; el de pared lo pasa por 0,16 puntos con la
    mediana negativa. Se repite con las tres versiones y la máquina libre antes del cierre (paso 9).
- **Mutaciones** (`mutations/result.txt`): M1–M18 y las 19 de #221. Sobrevivían 2, y los tests se endurecieron:
  - **M13** (no registrar como escritos los issues de codificación): faltaba un nombre delimitado que parece un
    índice. Caso nuevo en `TestInvalidUTF8RegisteredAsWritten`: ``Patient.`a.b[01].c` ``, por las reglas de §2.3.
  - **M14** (codificación después de «Invalid JSON»): `number-overflow-retained` no fijaba el orden, en contra de
    §12, ambigüedad 2. Ahora lo fija.
  - Las dos mueren con los tests nuevos. M8 solo la detecta el test de proporción, como estaba previsto.

## 14. Paso 8, ronda 1 (revisor Opus independiente, 02-12-2026)

Codex llegó a su límite de uso (vuelve el 04-12); el usuario eligió un revisor Opus independiente (02-12). Revisó
el diff en una copia, con 23 sondas a `Strings` y 11 mutantes muertos; no encontró errores de corrección.

| # | Severidad | Hallazgo | Resolución |
|---|---|---|---|
| 1 | media | Memoria O(N·D): N strings malos a profundidad D dan N expresiones de largo D (803 MiB con 205 KiB de entrada) | **Confirmado, fuera de este incremento:** casi todo es la salida misma (715 MiB son bytes de expresión), la misma clase que la ronda 3 de #221 (plan de #221 §18–§19). El usuario decidió (30-11) que el tope de la salida va como issue aparte para todo el validador; este caso se suma a ese issue |
| 2 | baja | Los bordes del par alto+bajo (`lo < 0xE000`, `lo >= 0xDC00`) no tienen test: dos mutantes sobreviven | **Aceptado:** 4 casos nuevos en `stringsCases` (Unicode §3.9, D91): `\ud800\udbff`, `\ud800\ue000`, `\ud800\uffff` y el par `\udbff\udfff`. Los dos mutantes mueren |
| 3 | baja | §2.3 nombra `Kind` y `Name`; el código usa `Defect` e `IsName` | Informativo: se corrige el texto de §2.3 para que use los nombres del código |

Solo cambiaron tests, así que las mutaciones del paso 7 siguen valiendo; `make check` en verde. **Converge:** el
único hallazgo medio queda cubierto por la decisión del usuario del 30-11.

## 15. Paso 9: cierre (02-12-2026)

- **Rendimiento:** usuario (02-12): basta con el resultado de CPU del paso 7 (−1,02 %, IC 95 % [−1,81 %, +1,41 %],
  `step7/perf/result.txt`). No se repite la medición de pared con la máquina libre.
- **`make check`** en verde (`closing/make-check.txt`), después de los tests de las rondas.
- **Borradores** en `closing/report-drafts.md`: F para HL7, el issue del BOM y la suma al issue del tope de la salida.
  Los publica el usuario.
- **Aviso a la sesión de mhd** para que repita la puerta del 011: cuando esté mergeado, porque la puerta corre
  contra `main`.

Incremento cerrado, sin commit.
