# Una clave JSON nombra un solo elemento: `"value[x]"` y `"contact.name"` son desconocidas

Pieza previa del incremento de `ele-1` ([2026-12-10-ele1-unknown-only.md](2026-12-10-ele1-unknown-only.md) §10, hallazgo 1 de
la ronda 3). Decisión del usuario del 18-12-2026.

## 1. Revisión previa

**Defecto (en `main`).** gofhir acepta como conocida una clave JSON que no es el nombre de un elemento cuando coincide con una
ruta completa del snapshot:
- un nombre con punto que alcanza a un nieto (`"contact.name"` en Patient → `Patient.contact.name`);
- el nombre de un choice con su `[x]` (`"value[x]"` → `Observation.value[x]`).

Causa: `resolveElementDefinition` busca primero `idx.byPath[parentPath + "." + key]`, y `byPath` indexa todas las rutas del
snapshot (`pkg/structural/structural.go:127`, `:392`). El resolver de la fase de primitivos repite la búsqueda
(`pkg/primitive/primitive.go:264`), así que valida el valor como si fuera el elemento: `"contact.gender": 5` da «the primitive
value must be a string @ Patient.contact.gender» en vez de la desconocida.

**Especificación.**
- json.html (R4, R4B, R5): las propiedades de un objeto JSON son los nombres de los elementos; los hijos van anidados como
  objetos, no con rutas.
- formats.html#choice: en una instancia, el `[x]` de un choice se reemplaza siempre por el nombre del tipo con la inicial en
  mayúscula. `value[x]` nunca aparece literal.
- elementdefinition.html (`ElementDefinition.path`): la ruta separa con `.` los nombres de los elementos, así que un nombre no
  tiene punto.

**HL7 7.0.8** (`evidence/2026-12-18-unknown-key-resolver/probes/`, 16 sondas, R4, R4B y R5):
- informa `Unrecognized property '<clave>'` en el padre para todas: `value[x]` (texto, objeto, en `component`, en una
  extensión), `_value[x]`, `deceased[x]`, `contact.name`, `_contact.name`, `contact.gender` (con número o con un código
  inválido), `name.given`, `telecom.value`, `item.linkId` y `Patient.active`;
- no valida el valor de esas claves: no hay error de tipo ni de código;
- los controles válidos no dan errores;
- entre versiones solo cambia `que-1` (constraint propia de R4).

**gofhir hoy** (`summary-gofhir.txt`):
- no da la desconocida en `value[x]` (×3), `deceased[x]`, `contact.name` ni `contact.gender`;
- en `contact.gender: 5` da además el error de tipo;
- el resto ya lo da, porque la ruta compuesta no existe en el índice.

**`gofhir/server` (congelado):** no informa elementos desconocidos. **Descartar**: no hay nada que tomar.

**Fuera de alcance** (dados por HL7 en estas sondas, pero de otras piezas):
- el `ele-1` de `pat-name-given`: es el incremento de `ele-1`;
- «extension could not be found» en `ext-value-x`: es el grupo 15.

## 2. Plan

**Cambio:** una clave resuelve por coincidencia exacta solo si es el nombre de un elemento, es decir:
- no tiene `.`;
- el elemento encontrado no es un choice (su ruta no termina en `[x]`), porque esos se resuelven solo por el paso del choice.

La regla vive en un helper de `pkg/registry` que usan los dos resolvers (estructural y primitivos), así no pueden divergir.
No hay nombres FHIR en el código: el `.` y el `[x]` son la sintaxis de `ElementDefinition.path`.

**Criterio de salida:** en las 16 sondas, gofhir da los mismos errores que HL7 en R4, R4B y R5, salvo las dos exclusiones de
§1:
- la misma desconocida en la misma expresión;
- ningún error de tipo ni de código en esas claves.

Además, `make check` en verde y ninguna regresión en las baterías existentes (gate de hl7diff y ejemplos oficiales).

**Tests (primero, con los esperados de `summary-hl7.txt`):**
- un test de tabla en `pkg/validator` con las 16 sondas copiadas a `testdata/unknown_key_resolver/`, en las tres versiones;
- un test unitario del helper con nombres válidos, con punto, con `[x]` y con `_` delante.

**Mutaciones (en una copia):**
- quitar la condición del punto;
- quitar la condición del `[x]`;
- aplicar el helper solo en el resolver estructural;
- invertir el orden: probar el choice antes de la coincidencia exacta.

Cada una tiene que hacer fallar al menos un test.

**Costo:** dos comparaciones de cadena por clave. Se mide con el benchmark existente de validación.

**Dependencias nuevas:** ninguna. **ADR:** ninguno, porque la regla sale de la sintaxis de la ruta.

## 3. Ronda 1 (Codex, 18-12-2026): 1 alta y 3 medias, aceptadas. Plan v2

1. **Alta: la ubicación de la desconocida con punto.**
   - gofhir arma la expresión de una desconocida como padre + `.` + clave (`structural.go:307,327`). Con
     `"contact.gender"`, eso da `Patient.contact.gender`: una expresión que nombra un elemento real que no está en la
     instancia.
   - `hl7diff` la parte por los puntos (`location.go:64`), así que no la empareja con la de HL7, que va en `Patient`.
   - **Cambio:** cuando la clave no es un nombre de elemento, la expresión la escribe como identificador delimitado de
     FHIRPath (FHIRPath N1 §Identifiers: un identificador con caracteres especiales va entre comillas invertidas):
     ``Patient.`contact.gender` ``, ``Observation.`value[x]` ``. Las claves que son nombres siguen como hoy, sin cambiar el
     contrato de `structural_test.go:98`.
   - `Located` de `hl7diff` parte las rutas respetando las comillas invertidas. Se prueba con un test propio.
2. **Media: un tercer resolver.** `pkg/fixedpattern/fixedpattern.go:178` (API deprecada) también acepta rutas completas: con
   el arreglo en los otros dos, sigue dando errores de valor fijo falsos en `value[x]`.
   - **Cambio:** usa el mismo helper y tiene un test directo.
   - Codex verificó que el resto de las fases no necesita el arreglo, porque leen los hijos declarados con
     `elementvalues.Of`: binding (`walk.go:35`), constraint (`tree.go:475`), slicing (`slicing.go:167`), cardinality
     (`cardinality.go:184`), `discover.go:106` y Normalize (hereda el resolver estructural).
3. **Media: completitud de la resolución del padre.**
   - **Cambio:** sondas pareadas para:
     - los hijos de un elemento recursivo (`Questionnaire.item.item`);
     - `_contact.gender` y `_valueString` válido;
     - recursos en Bundle y `contained` frente a un `resourceType` anidado fuera de lugar;
     - una extensión con perfil conocido.
   - La paridad se afirma solo para las codificaciones probadas; los modelos lógicos quedan fuera.
   - **Rechazado del alcance:** el resolver estructural descarta el canónico de un `contentReference` (`structural.go:403,596`),
     mientras que el de primitivos usa `ContentReferenceTarget`. Es un defecto aparte (#189, contentReference), anterior a esta
     pieza; queda registrado allí y no se mezcla.
4. **Media: el oráculo y las mutaciones.**
   - **Cambio:** los esperados de `contact.gender` salen de `r1/summary-hl7.txt`, y el `ele-1` doble de R4B se acepta.
   - La mutación «invertir el orden» se reemplaza por «saltarse la resolución de la clave sombra (`_`)», porque Codex no
     encontró colisiones en los snapshots del core y esa mutación no cambiaba nada.
   - Se mantiene la mutación «solo el resolver estructural», que deja el error de tipo de `contact.gender: 5`.

**Sondas del hallazgo 3** (`probes/r2/`: 15 sondas en R4, R4B y R5, con `summary-hl7.txt` y `summary-gofhir.txt`).

HL7 informa la desconocida en el padre en todos los casos inválidos:
- un hijo de un elemento recursivo (`item.text`, `answer[x]`);
- `_contact.gender`;
- dentro de un `entry.resource` y de `contained` (`contact.name`, `value[x]`);
- la clave `resource.id` en un `entry`;
- un `resourceType` anidado;
- `extension.url` y `value[x]` en una extensión con perfil conocido;
- la clave `` `active` `` con comillas invertidas literales.

Los controles válidos (los recursivos, `_gender`, `_valueString`) no dan errores.

gofhir hoy no da la desconocida en `answer[x]`, `_contact.gender`, `contact.name` en `entry` y en `contained`, `value[x]` en
`contained` ni en `value[x]` de la extensión, que además informa como un mínimo en `value[x]`.

**Consecuencia para el punto 1:** una clave con comillas invertidas literales existe. El identificador delimitado escapa la
comilla invertida (`` \` ``, FHIRPath N1 §Identifiers), y se agrega su test.

Los demás errores de HL7 en estas sondas (contexto de la extensión, «definition is for a simple extension», `org-1`, `bdl-5`,
el tipo del destino) son de otras piezas o ya pasan hoy. El plan no los cambia.

## 4. Ronda 2 (Codex, 18-12-2026): 1 alta y 3 medias. Plan v3: la desconocida que no es nombre va en el padre

Los hallazgos 1 a 3 tienen la misma causa: el identificador delimitado de v2 obliga a que todo consumidor de expresiones lo
entienda.
- **Alto:** el emparejamiento de `hl7diff` exige además `namesAgree`, y `lastSegment` parte por dentro de la clave entre
  comillas invertidas (`match.go:13,63,89`).
- **Medio:** las posiciones de la fuente no se encuentran. `location.FindAll` parte por puntos y corchetes
  (`location.go:55,229`), y `written` de Normalize reescribe `[01]` dentro de la clave (`normalize.go:677`).
- **Medio:** el escape. Hay que escapar `` \` `` y `\\`, y delimitar los nombres reservados. Además se rompen los ayudantes
  de `TestDuplicateKeysMatchHL7` y `TestInvalidUTF8`.

**Se acepta y se cambia el diseño (v3), en vez de parchar cada consumidor.** Una clave que no es nombre de elemento se informa
como lo hace HL7:
- la expresión es la del **padre** (`Patient`, `Patient.contact[0]`);
- la clave literal va solo en el diagnóstico (`Unknown element 'contact.gender'`).

Consecuencias:
- no hay sintaxis nueva en las expresiones: `location`, Normalize, dedup, orden y CLI no cambian;
- las claves que son nombres siguen informándose como hoy, en padre + clave (`structural_test.go:98` no cambia);
- cambia de lugar la desconocida de las claves con punto que hoy ya se informan, como `name.given`, `telecom.value` o
  `item.linkId`: de `…name[0].name.given` pasan al padre, como en HL7;
- `hl7diff`: para «Unrecognized property», `namesAgree` compara el nombre completo de HL7 con la clave que cita el diagnóstico
  de gofhir (`STRUCTURE_UNKNOWN_ELEMENT`) cuando la ubicación de gofhir es la del padre. La regla `parent` de la familia
  empareja padre con padre. Se conserva la regla de exclusión mutua (`listsVariant`).
- Test de `Assign` con dos claves hermanas `a.gender` y `b.gender` en el mismo padre, más un par cruzado a propósito que no
  debe emparejarse.

**Medio, oráculo:** se registran como esperados que quedan igual:
- `pat-1` con `_gender`, en las tres versiones (es del contenido de la sonda);
- `bdl-3a` de R5 en `bundle-entry-dotted`, fuera de alcance como `bdl-5`;
- en R5, gofhir ya da hoy la desconocida de `contact.name` en `contained`.

Codex confirmó con un prototipo del guard que las 45 combinaciones de `r2` dan las desconocidas esperadas.

## 5. Ronda 3 (Codex, 18-12-2026, la última): no converge, con 2 medias. Se para y se consulta al usuario

Las dos están en la herramienta `hl7diff`, no en el código de producción. Cada una trae una corrección concreta:

1. **Media: emparejamiento entre objetos vecinos.** Si `namesAgree` solo agrega una comparación de igualdad, queda alcanzable
   el camino de siempre. Por ejemplo, `a.bad` informado por gofhir en `Observation.code` puede emparejarse con `b.code`
   informado por HL7 en `Observation`: la regla `parent` admite ubicaciones vecinas y `lastSegment` da `code` en los dos
   (`match.go:13,84,89,196`).
   - **Propuesta:**
     - para `STRUCTURE_UNKNOWN_ELEMENT`, exigir que la clave literal sea igual y que el padre dueño coincida;
     - leer las comillas externas enteras, porque la regex corta las claves con apóstrofo;
     - en la exclusión mutua, exigir `listsVariant` y además ubicaciones iguales;
     - test negativo con objetos vecinos.
2. **Media: el gate de regresión pierde la identidad de las hermanas.** `GoIdentity` descarta el diagnóstico. Si la base
   informa `a.gender` en `Patient` y la cabeza lo reemplaza por `b.gender`, el gate no lo ve (`match.go:121–133`,
   `invariant.go:149,182`; Codex lo probó offline con `Check`).
   - **Propuesta:** incluir la clave literal en `GoIdentity` y probar el reemplazo con `Check`.

**Bajas:**
- la clave `` `active` `` no activa la regla v3 y conserva la expresión del hijo; se registra explícitamente;
- la paridad es de expresión, no de coordenadas: HL7 pone `contact.gender` en la columna 45 y gofhir pone la raíz en la 2.

**Verificado por Codex con un prototipo:**
- las desconocidas de las 93 combinaciones de sondas y versiones;
- la deduplicación de dos claves hermanas, que sobreviven en orden;
- las claves sombra;
- `TestDuplicateKeysMatchHL7`, `TestInvalidUTF8` y la CLI;
- ningún test afirma hoy las expresiones viejas de `name.given`, `telecom.value` ni `item.linkId`.

## 6. Plan v4 (aprobado por el usuario el 18-12-2026, con las correcciones de §5)

Diseño consolidado para implementar.

1. **Guard compartido** en `pkg/registry`, por ejemplo `IsElementName(key string) bool`. Una clave JSON es nombre de elemento
   si no tiene `.`. La coincidencia exacta en `byPath` se acepta solo si la clave es nombre y el elemento encontrado no es un
   choice (su ruta no termina en `[x]`). Lo usan los tres resolvers:
   - `pkg/structural/structural.go:392`;
   - `pkg/primitive/primitive.go:264`;
   - `pkg/fixedpattern/fixedpattern.go:178`.
   Con `_` delante (clave sombra), la regla se aplica al nombre sin el `_`.
2. **Expresión de la desconocida.**
   - Una clave que no es nombre de elemento (tiene `.` o resolvería exactamente a un choice `[x]`) se informa en la expresión
     del padre, con la clave literal en el diagnóstico (`Unknown element 'contact.gender'`, `STRUCTURE_UNKNOWN_ELEMENT`).
   - Las demás claves siguen como hoy (padre + clave), incluida `` `active` ``, que se registra en el test con su expresión de
     hijo.
3. **`hl7diff`.**
   - Para `STRUCTURE_UNKNOWN_ELEMENT` frente a «Unrecognized property»: la clave literal de los dos lados tiene que ser igual,
     leyendo las comillas externas enteras (una clave puede traer un apóstrofo), y el padre dueño tiene que coincidir.
   - Para gofhir, el padre dueño es la ubicación cuando la clave no es nombre, y la ubicación sin el último segmento cuando sí
     lo es.
   - En la exclusión mutua: `listsVariant` y además ubicaciones iguales.
   - `GoIdentity` incluye la clave literal de una desconocida.
   - Tests:
     - `Assign` con las hermanas `a.gender` y `b.gender`;
     - un par cruzado que no se empareja;
     - objetos vecinos (`a.bad` en `Observation.code` frente a `b.code` en `Observation`), que no se emparejan;
     - `Check` con una base `a.gender` reemplazada por `b.gender`, que tiene que fallar.
4. **Tests de validación** (los esperados salen de `probes/summary-hl7.txt`, `r1/` y `r2/`, nunca de gofhir):
   - las 31 sondas copiadas a `pkg/validator/testdata/unknown_key_resolver/`, en las tres versiones;
   - para cada sonda: la desconocida con la expresión esperada y ningún error de tipo ni de código en esas claves;
   - los demás errores, como residuos listados: `ele-1` (incremento de `ele-1`), extensiones (grupo 15), `bdl-5`, `bdl-3a`
     de R5, `pat-1`, `que-1`/`que-7`, `org-1` y el tipo del destino;
   - la paridad es de expresión, no de coordenadas.
5. **Mutaciones** (en una copia):
   - quitar la condición del punto;
   - quitar la condición del `[x]`;
   - aplicar el guard solo en el resolver estructural;
   - saltarse la resolución de la clave sombra;
   - informar la desconocida sin punto en padre + clave;
   - `namesAgree` sin exigir el padre;
   - `GoIdentity` sin la clave.
6. **Costo:** benchmark de validación antes y después.

## 7. Registro de implementación y validación (18-12-2026)

**Paso 5, tests primero.** Los esperados salen de los resúmenes de HL7. Antes del cambio fallaban:
- validación: 69 (23 sondas en tres versiones);
- `fixedpattern`: 9;
- `hl7diff`: 6;
- registro: no compilaba.

**Paso 6, implementación (Sonnet).**
- `pkg/registry/element_name.go`: `IsElementName` y `MatchesExactly`.
- El guard en los tres resolvers.
- `unknownExpression` en `pkg/structural`.
- `hl7diff`: `unknownKeyAgrees` (clave literal y padre dueño), regex con la clave entera e identidad con la clave.

Ajuste del test de validación: el mínimo de un choice que falta (`CARDINALITY_MIN` en la misma ruta que la clave `value[x]` o
`answer[x]`) no se cuenta como error bajo la clave. HL7 lo informa en las dos sondas donde pasa (`r2/summary-hl7.txt`).

**Paso 7.**
- Mutaciones: las 8 de §6.5 quedan detectadas (`evidence/…/step7/muts.txt`). M5 y la mitad primitiva de M3 las detecta solo
  el test de integración.
- Costo (`step7/benchstat.txt`): ningún delta significativo en tiempo (p > 0,13); bytes y allocs +0,01 %.
- `make compare-baseline BASE=main`: **IDENTICAL** en todo el manifiesto de hl7diff (178 s, RSS 731 MB;
  `step7/compare-baseline.txt`). Ningún archivo del corpus tiene esas claves, así que el cambio solo se ve en las sondas.

## 8. Code review

**Ronda 1 (Codex, 18-12-2026): 5 medias y 1 baja, aceptadas.** Codex las reprodujo con tests o mutaciones.
1. Las claves `""` y `"_"` pasaban al padre aunque no cumplen las condiciones de §6.2.
2. `hl7diff` recortaba la clave de HL7 (`" a.b "` emparejaba con `"a.b"`), y las claves vacías o multilínea salteaban la
   comparación.
3. El padre dueño de gofhir no salía de la expresión. Por eso `Patient.bogus[x]` y `Patient.foo[0]` no emparejaban.
4. La exclusión mutua caía al camino del último segmento si `listsVariant` fallaba.
5. El test de validación no afirmaba la severidad ni los residuos de cada sonda. La excepción general de `CARDINALITY_MIN` se
   reemplaza por una lista explícita sacada de HL7.
6. (Baja) El idioma de los strings de test y de los comentarios.

**Correcciones de la ronda 1 (Sonnet).** Cada hallazgo tiene un test que fallaba antes del arreglo, y `make check` está verde.

**Mutaciones completas antes de la ronda 2** (`step7/muts2.txt`):
- 13 de 13 detectadas (M1–M13);
- M3a, el guard quitado del resolver de primitivos, la detectaba solo el test de integración;
- se agregó `pkg/primitive/unknown_key_test.go`, que la detecta sola (verificado en una copia).

**Ronda 2 (Codex, 18-12-2026): 3 medias y 1 baja, aceptadas.**
1. **El padre dueño de una clave con punto.** La clave `"contact[0].name"` dentro de `Patient.contact[0].name` repite el final
   de la ruta de su padre, y `hl7diff` le quitaba el sufijo.
   - **Cambio:** con una clave con punto, el padre dueño es la expresión entera (§6.2: siempre va en el padre). Con las demás,
     se quita el sufijo `.`+clave si está.
   - Regresiones para los dos emparejamientos.
2. **El mínimo de `answer[x]` y del `value[x]` de la extensión estaba en `diffs`.**
   - HL7 lo informa en el padre y nombra el elemento; gofhir lo informa en el hijo que falta. Es el mismo error: la regla
     `parent` de la familia de cardinalidad de `hl7diff` ya los empareja.
   - **Cambio:** pasan a ser residuos compartidos. La expresión de gofhir se deriva de la ubicación de HL7 más el último nombre
     del elemento que HL7 nombra. Ya no es una excepción.
3. **La severidad se afirmaba solo en R4, y el lazo aceptaba `fatal`.**
   - **Cambio:** se exige `SeverityError` en cada desconocida, en las tres versiones y antes de filtrar, controles incluidos.
4. (Baja) Comentarios todavía en inglés.

**Correcciones de la ronda 2 (Sonnet).** `make check` está verde. Mutaciones completas antes de la ronda 3: 17 de 17
detectadas (`step7/muts3.txt`), incluidas M14 (quitar el sufijo de una clave con punto), M15 (desconocida `fatal`) y M16 (el
mínimo en el padre).

**Ronda 3 (Codex, 18-12-2026, la última): no converge, con 2 medias. Se para y se consulta al usuario.**
1. **El gate de `hl7diff` no ve una hermana perdida durante la migración** (`invariant.go:222`).
   - Caso: la base tiene `Patient.a.gender` y `Patient.b.gender`, HL7 informa las dos en `Patient`, y la cabeza solo
     `a.gender` en `Patient`. `Check` pasa con 0 hallazgos y 3 mejoras.
   - **Propuesta:** un reemplazo de desconocida tiene que coincidir con la clave literal y el padre dueño de la que se quitó,
     también con el formato viejo de expresión de la base. Agregar el test de migración parcial en `Check`.
2. **La normalización de arreglos reescribe el `[0]` de una clave literal** (`validator.go:982`, `match.go:146`).
   - Caso: con `"contact":{…}` (un solo objeto donde va un arreglo) y además la clave `"contact[0]":false` en la raíz, gofhir
     informa `Unknown element 'contact[0]'` en `Patient.contact` en vez de `Patient.contact[0]`. Es una expresión de
     producción equivocada, y después `hl7diff` deduce mal el padre.
   - **Propuesta:** reescribir solo la ruta del padre y después agregar la clave literal. Probarlo con validación y con
     `Assign`.

**Bajas:** quedan comentarios en inglés en `structural.go:407` y `unknown_key_test.go:184`.

**Verificado por Codex:**
- las 93 combinaciones de sondas y versiones;
- sus mutaciones del padre dueño con punto, de los mínimos del choice y de la severidad `fatal` o warning.

**Correcciones de la ronda 3** (decisión del usuario: corregir los dos y cerrar sin una cuarta ronda).
1. `invariant.go`: `replaces()` exige que el reemplazo tenga la misma clave literal y el mismo padre dueño
   (`TestUnknownKeyCheckPartialMigration`, migración parcial y completa).
2. `validator.go`: `writtenExpression()` reescribe solo la ruta del padre de una desconocida y después agrega la clave literal.
   - Sonda `probes/r3/contact-singleton-literal-index.json`, medida en HL7 en las tres versiones.
   - Ahora son 32 sondas.

**Mutaciones finales** (`step7/muts4.txt`): 18 de 19 detectadas.
- Sobrevivía M19: `replaces()` ignoraba el padre dueño.
- Se agregó el caso «misma clave `x.y` en `Patient` y en `Patient.contact[0]`», que la detecta (verificado: falla con M19 y
  pasa sin ella).
- Resultado: 19 de 19.

`compare-baseline` contra `main`: **IDENTICAL** (`step7/compare-baseline2.txt`). `make check` verde.

**Hallazgo bajo que queda (herramienta, no validador):** `unknownKeyOwner` del gate quita el sufijo `.`+clave también en una
clave con punto. Si la misma clave con punto aparece en dos objetos anidados (`contact[0].name` en `Patient` y en
`Patient.contact[0].name`), una puede excusar la baja de la otra en `Check`. El emparejamiento con HL7 (`unknownKeyAgrees`)
no tiene este problema.

## 9. Cierre (18-12-2026)

- **Qué quedó:**
  - una clave JSON que no es nombre de elemento (con `.`, o el nombre de un choice con su `[x]`) se informa como desconocida
    en el padre, como HL7, y su valor no se valida;
  - el guard se aplica en los resolvers estructural, de primitivos y de `fixedpattern`;
  - `hl7diff` empareja y compara por clave literal y padre dueño.
- **Evidencia:**
  - 32 sondas de HL7 7.0.8 en R4, R4B y R5 (`probes/`, `r1/`, `r2/`, `r3/`);
  - `TestUnknownKeyResolver`, con los residuos de HL7 de cada sonda;
  - 19 de 19 mutaciones detectadas;
  - `compare-baseline` IDENTICAL;
  - costo no significativo (`step7/benchstat.txt`, medido antes de las rondas de review).
- **Rondas:**
  - plan: 3, sin converger (decisión del usuario);
  - code review: 3, sin converger. Las medias de la tercera quedaron corregidas por decisión del usuario.
- **Pendiente:**
  - el hallazgo bajo del gate;
  - el `contentReference` canónico del resolver estructural (#189);
  - volver al incremento de `ele-1` con el plan v4.
