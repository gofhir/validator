# Plan: `ele-1` en un elemento con solo propiedades desconocidas (10-12-2026)

Revisión previa: `evidence/2026-12-10-ele1-unknown-only/prior-review.md` (sondas en `probes/`, HL7 7.0.8, R4, R4B y R5).

## 1. Alcance

- Un elemento cuyo contenido son solo propiedades desconocidas no tiene propiedades definidas para su tipo (json.html) ni
  nodos FHIRPath (fhirpath.html §2.9.1), así que **falla `ele-1`, como en HL7**. Esto vale para las tres formas:
  - dentro de un arreglo;
  - un objeto escrito donde va un arreglo (se juzga como `[0]`, como gofhir ya hace con su contenido);
  - un elemento que no repite.
- **El error de la propiedad desconocida no cambia:** se sigue informando, como hoy.
- **Fuera de alcance:**
  - el «Coding has no system» de más que da gofhir en un Coding sin contenido conocido (diferencia aparte, se registra);
  - el `ident-1` de R5;
  - ignorar las propiedades desconocidas sin informarlas (json.html lo permite, pero ni HL7 ni gofhir lo hacen).

## 2. Diseño (a decidir en la ronda adversarial)

- **A (propuesto):** `Normalize` quita del modelo cada propiedad desconocida que el chequeo de forma ya informó, en el mapa y
  en el gemelo exacto, con la misma maquinaria de drop de #235. Así las demás fases ven el modelo de HL7, que descarta la
  propiedad al parsear: `ele-1`, las invariantes, los slices y los patterns.
  - Riesgo: una fase que hoy lee una propiedad desconocida (un discriminador, un pattern, `rawJSON`) cambia de resultado.
    Se mide con los ejemplos oficiales y la puerta.
  - Un objeto que queda vacío por el drop no se juzga como «objeto vacío» en la forma (eso se juzga sobre la fuente), sino
    por `ele-1`, como en HL7: la propiedad no reconocida más `ele-1`, sin «Object must have some content».
- **B:** solo `ele-1` deja de contar las propiedades desconocidas (al evaluar sobre una vista sin ellas). Es más acotado, pero
  deja las demás fases con un modelo distinto del de HL7.

## 3. Criterio de salida

- Las sondas de `probes/` dan en gofhir, en R4, R4B y R5, los mismos `ele-1` que HL7: ruta y cantidad. HL7 da dos en R4B;
  se define en la ronda si gofhir da hoy dos `ele-1` en R4B en los casos que ya coinciden (`arr-empty`).
- 0 diferencias con `main` en los ejemplos oficiales, salvo las clasificadas contra HL7.
- El grupo 04 de la puerta desaparece. No aparecen grupos nuevos.
- `make check` verde. Costo en las cuatro cargas de §9.4 del plan anterior, con el mismo criterio.

## 4. Tests (paso 5), esperados de HL7

- Las seis sondas.
- Posiciones nuevas, a medir en HL7 antes de escribirlas:
  - un BackboneElement;
  - una extensión con una propiedad desconocida (`{"url":…,"x":1}`) y una sin `url`;
  - el hermano `_x` de un primitivo con solo una propiedad desconocida (`"_birthDate": {"x": 1}`);
  - una propiedad desconocida junto a una conocida (no falla `ele-1`);
  - un objeto anidado desconocido (`{"x": {"y": 1}}`);
  - un recurso contenido y una entry de un Bundle;
  - una propiedad desconocida en la raíz del recurso (sin `ele-1`: un recurso no lo tiene);
  - `modifierExtension`;
  - `resourceType` mal escrito dentro de un contenido.
- **Si el diseño es A:** que el drop no cambie un discriminador, un pattern ni una invariante que lea la propiedad, con un
  caso por cada uno medido en HL7.

## 5. Mutaciones (paso 7)

- no quitar la propiedad (o no excluirla de `ele-1`);
- quitarla también cuando es conocida;
- no quitarla del gemelo exacto;
- juzgar el objeto vacío por la forma y no por `ele-1` (issue de más);
- quitar el error de la propiedad desconocida.

## 6. Regla 5 y dependencias

- Nada hardcodeado: «desconocida» sale de la definición (`ChildrenOf`), y `ele-1`, del registro.
- Sin dependencias nuevas.

## 7. Riesgos

- `Normalize` corre una vez por recurso. Si el drop cambia lo que leen los slices, puede mover la conformidad. Se mide con
  la puerta y los ejemplos oficiales.

## 8. Ronda 1 (Codex, 10-12-2026): 2 altas, 3 medias y 1 baja, todas aceptadas. Plan v2

Evidencia nueva: `evidence/…/probes-r1/`. Son las sondas de Codex medidas en HL7 7.0.8 en R4, R4B y R5 (`summary-hl7.txt`):
los perfiles van en `ig-<versión>/`, las corridas con perfil en `profiled/`, dos sondas mías en `extra/`, y la salida de gofhir
en R4 en `gofhir-4.0.1-summary.txt`.

**Lo que mide HL7** (igual en las tres versiones, salvo el `ele-1` doble de R4B):

| Caso | `ele-1` en el elemento | Fuente |
|---|---|---|
| solo propiedades desconocidas: `x`, `_x`, un objeto o arreglo desconocido, `fhir_comments` | sí | `arr-unknown`, `underscore-unknown`, `nested-unknown`, `unknown-array`, `comments-only` |
| `id` y una desconocida; solo `id` | sí | `id-and-unknown`, `extra/id-only` |
| una conocida y una desconocida | no | `known-and-unknown`, `comments-known` |
| desconocida y un hijo vacío (`period:{}`) | no en el padre; sí en `period` | `unknown-plus-empty` |
| desconocida y un hijo mal formado (`period:"x"`) | sí en el padre | `unknown-plus-misshapen` |
| **solo un hijo mal formado, sin desconocidas** | **sí en el padre** | `extra/misshapen-only` |
| BackboneElement, entry de un Bundle, `name` en un recurso de una entry | sí | `backbone`, `bundle` |
| una extensión sin `url` (y su `modifierExtension`) | sí | `extension-no-url`, `modifier-no-url` |
| una extensión con `url` y una desconocida | no (`url` cuenta) | `extension-url`, `modifier-url` |
| `_birthDate:{x}`, con o sin valor | sí sin valor (y `Primitive_ValueExt`); no con valor | `primitive-unknown`, `primitive-value-unknown` |
| raíz del recurso; un contenido con `x` y contenido | no | `root-unknown`, `contained-valid-type` |
| con perfil: fixed, slice por valor, pattern, invariante | **calzan como si `x` no estuviera** | `profiled/` |

**Diferencia de gofhir hoy:** no da ninguno de esos `ele-1`, y tampoco el de `misshapen-only`.

**Hallazgos:**
1. **Alta, aceptada: reusar el drop de #235 suprime el `ele-1` buscado.** `Normalize` marca como `hadContent` al padre de un
   valor quitado (`normalize.go:201`), y el árbol de invariantes quita `ele-1` de esos padres (`constraint/tree.go:810`).
   Pero HL7 da `ele-1` en `misshapen-only`, así que la marca ya es incorrecta para un valor mal formado quitado; con `x`,
   también. **Cambio:** ni un valor mal formado quitado ni una propiedad desconocida quitada cuentan como contenido del
   padre. Sí cuenta un hijo vacío (`period:{}`), que HL7 conserva. Los tests de #154 que hoy dependen de `HadContent` se
   vuelven a medir en HL7 7.0.8 antes de cambiarlos.
2. **Alta, aceptada: el diagnóstico de la propiedad desconocida se perdería.** Hoy lo da la fase estructural sobre los datos
   (`structural.go:303`, `:327`). **Cambio:** cuando `Normalize` quita una propiedad desconocida, informa su diagnóstico una
   vez, en la ruta de la fuente, y la fase estructural ya no lo encuentra.
3. **Media, aceptada: falta probar que no cambia nada correcto.** **Cambio:** el criterio pasa a ser los resultados medidos
   en HL7, antes y después (`profiled/`: fixed, slice, pattern e invariante calzan sin `x`), y no «el drop no cambia
   resultados».
4. **Media, aceptada: el criterio incluía una diferencia que ya existe.** `arr-empty` y `obj-empty` hoy dan en gofhir un
   issue de objeto vacío, que el mapeo de familias empareja con los dos de HL7. **Cambio:** el criterio es el multiconjunto de
   issues por caso y versión, a través de `families.json`. El objeto vacío no cambia y queda fuera de alcance. Para el `ele-1`
   doble de R4B, gofhir ya da dos en `id-only` (lo observó Codex), igual que HL7.
5. **Media, aceptada: bordes.** Están todos en la tabla, medidos. Falta medir en la ronda 2:
   - arreglos alineados de un primitivo con un `_x` desconocido;
   - un contenido con `resourceType` inválido (sigue ADR-005; no es una propiedad desconocida);
   - la propiedad de una versión posterior (`Encounter.admission` en R4).
6. **Baja, aceptada: costo.** Se agrega una carga con muchas propiedades desconocidas. Quitar una propiedad activa la
   reescritura del gemelo exacto en recursos que hoy no se tocan: se mide.

**Plan v2:**
- `Normalize` quita cada propiedad desconocida, como el parser de HL7, en el mapa y en el gemelo exacto, con un tipo de
  edición propio que informa el diagnóstico (punto 2) y no marca contenido en el padre.
- Un valor mal formado quitado tampoco marca contenido (punto 1).
- El objeto vacío sigue juzgándose sobre la fuente, como hoy.
- Con eso, `ele-1` se evalúa sobre el modelo de HL7 sin una regla especial. La regla 5 no cambia: «desconocida» sale de la
  definición.

## 9. Ronda 2 (Codex, 10-12-2026): 3 medias, aceptadas con evidencia. Plan v3

Evidencia: `evidence/…/probes-r2/`. Son 57 sondas de Codex medidas en HL7 7.0.8 en R4, R4B y R5 (`summary-hl7.txt`; perfiles
del discriminador en `ig-<versión>/`). Entre versiones solo cambia el contenido propio de cada una (las constantes `bdl-3a` y
`bdl-15` de R5, y `Encounter.admission`, que solo existe en R5), además del `ele-1` doble de R4B.

1. **Media: el cambio de contenido abarca más que el caso medido.** Codex quitó en una copia la marca de `Normalize` y
   aparecieron 8 `ele-1` en 7 sondas de #154: a7, b1, b7, b9 (dos), c2, d2 y d3. **HL7 7.0.8 los da todos, en esas mismas
   rutas.** También, en los discriminadores por perfil, el `ele-1` hace que el slice no calce (`Minimum_SLICE` en
   `profile-discriminator-misshapen`, `-unknown` y `-empty-child`).
   
   **Cambio:**
   - se quita la marca de contenido por un valor quitado;
   - los esperados de esos tests se actualizan con las sondas de `probes-r2` (hoy solo d2 los afirmaba, con una medición
     vieja);
   - se mantiene la marca del objeto vacío de la fuente, que HL7 conserva: `ele-1` va en el hijo vacío y no en el padre
     (`js_e1`, `empty-child-and-dropped-sibling`);
   - el reemplazo de un recurso inválido (ADR-005) no es un valor quitado: `contained-invalid` y `bundle-invalid` no dan
     `ele-1` en el marcador.
2. **Media: no está definido cuándo sobrevive el diagnóstico de una desconocida.** HL7 no informa una desconocida bajo un
   ancestro quitado (`unknown-shadow-dropped-ancestor`, `unknown-shadow-dropped-array-item`). **Cambio:** se informa solo si
   es alcanzable, con la misma maquinaria `reachable` de #235.
3. **Media: falta probar el orden y la aplicación fallida.** **Cambio:**
   - tests con los diagnósticos en orden, sus expresiones y sus ubicaciones de la fuente, para casos que mezclan desconocida,
     arreglo envuelto y valor quitado (`unknown-wrapped-renumbered`, `unknown-diagnostic-order`);
   - si la edición del gemelo exacto no se aplica, los datos quedan como se escribieron y la fase estructural informa como
     hoy, una sola vez.

**Verificado por Codex:**
- `Normalize` y la fase estructural comparten el recorrido y el resolver: la desconocida se determina con el índice
  `byPath` y las opciones de los choice, que se mantienen;
- dentro de `_given[i]` se quita solo la clave y se conserva el lugar en el arreglo.

**Defecto de HL7 encontrado (borrador E, lo publica el usuario):** un `parameter` sin `name` cuyo `resource` es inválido o
mal formado hace caer el validador con un NullPointerException (`ParametersValidator.java:191`, `ImmutableCollections.get`
con clave nula). Las entradas están en `probes-r2/crash/in/` y la salida en `crash/`. gofhir no se ve afectado.

## 10. Ronda 3 (Codex, 18-12-2026, la última): no converge. Se para y se consulta al usuario

El primer intento (10-12) se cortó por el límite de uso de Codex. Hallazgos del segundo intento, todos medios y abiertos:

1. **El resolver deja pasar claves desconocidas.**
   - Afecta a las claves literales `"value[x]"` en Observation y `"contact.name"` en Patient: dan 0 errores en gofhir (verificado el 18-12 con la CLI, R4).
   - Causa: `structural.go:127` indexa las rutas completas del snapshot, y `:392` acepta la coincidencia exacta antes de mirar los sufijos de los choice.
   - Es un defecto de `main`, anterior a este incremento.
   - Propuesta: resolver solo los nombres de los hijos directos y las variantes concretas de cada choice, con sondas en R4, R4B y R5.
2. **El criterio de salida multiconjunto no puede cumplirse tal como está escrito.**
   - Objeto vacío de la fuente (`arr-empty`):
     - HL7 da el error de objeto vacío y además `ele-1` (uno en R4 y R5, dos en R4B);
     - gofhir lo suprime a propósito (`shape.go:124`, `tree.go:810`), y `families.json:177` empareja solo el error.
   - `unknown-shadow-null`: HL7 da además `Primitive_ValueExt` (`summary-hl7.txt:235`).
   - Propuesta: registrar los residuos esperados por versión, o implementar esos diagnósticos.
3. **Falta especificar el oráculo de orden.**
   - En `unknown-diagnostic-order`:
     - gofhir da el envoltorio, luego `aaa` y después `x`;
     - HL7 da el envoltorio, luego `x` y después `aaa`, con expresiones del padre (`summary-hl7.txt:217`).
   - Propuesta: fijar en el plan la secuencia, las expresiones y las coordenadas esperadas.
4. **La vuelta atrás no es atómica.**
   - `normalize.go:611` edita los datos parseados antes de que la codificación pueda fallar en `:617`.
   - `:194` publica los metadatos del recurso perdido antes de saber si la edición salió bien.
   - Propuesta: codificar primero el gemelo editado y confirmar juntos las ediciones, los metadatos y los diagnósticos.

**Confirmado por Codex:**
- las 8 ubicaciones de #154, el silencio bajo un ancestro quitado y los marcadores de ADR-005, en las tres versiones;
- los mínimos del discriminador con un overlay que conserva las marcas de vacío.

**Corrección de conteo:** son 55 sondas resumidas por versión, más 2 que hacen caer a HL7 en R4.

## 11. Plan v4 (20-12-2026): hallazgos 2–4 de la ronda 3, con evidencia nueva. Ciclo adversarial nuevo

El usuario eligió hacer primero la pieza del resolver y después reescribir el plan con un ciclo de rondas nuevo (máximo 3).
Evidencia en `evidence/…/v4/`:
- `cmp.py` compara, por sonda y versión, los `ele-1` y los `Primitive_ValueExt` de gofhir con los de `summary-hl7.txt`;
- `cmp-main.txt` es gofhir en `main` (`d3a6530f`);
- `cmp-without-content-judged.txt` es una copia sin el filtro de §11.2;
- `primitive-value/` tiene sondas de un primitivo sin valor, medidas en HL7 7.0.8 en R4.

Para reproducir: compilar la CLI, correrla con `-output json` sobre `probes*/in/*.json` en cada versión y pasarle las salidas a
`cmp.py`.

### 11.1 Hallazgo 1 (el resolver): resuelto en #237

Lo resolvió `d3a6530f`. Las claves `"value[x]"` y `"contact.name"` ahora dan `Unknown element` en el padre, en R4, R4B y R5:
están en la tabla de `pkg/validator/unknown_key_resolver_test.go`. Este incremento parte de ese resolver y no lo toca.

### 11.2 Hallazgo 2 (el criterio multiconjunto): se quita la supresión de `ele-1`, y `Primitive_ValueExt` queda como residuo explícito

**Lo medido:**
- **HL7 7.0.8 da `ele-1` en todo objeto vacío de la fuente que ocupa un elemento**, junto con «Object must have some
  content», en las tres versiones (en R4B, dos veces). Vale para un complejo, un BackboneElement, el valor de una extensión y
  la sombra `_x` de un primitivo. Hay 9 sondas: `arr-empty`, `obj-empty`, `unknown-plus-empty`,
  `empty-child-and-dropped-sibling`, `js_e1`, `js_e2`, `profile-discriminator-empty-child`, `pv-empty` y `pv-array-empty`.
- No lo da en la posición de un recurso (`js_e3` `contained[0]`, `js_e4` `entry[0].resource`), porque un recurso no tiene
  `ele-1`.
- El comentario de `constraint/tree.go:811` («as the HL7 validator judges it») no se cumple con HL7 7.0.8. Viene de #154,
  medido con una versión anterior.
- **Prueba en una copia sin el filtro** (`validator.go:1102` con `ContentJudged = nil`): las diferencias de
  `ele-1`/`Primitive_ValueExt` (caso × versión) bajan de 134 a 86, y no aparece ninguna nueva.
  - Desaparecen 16 por versión: los objetos vacíos y los valores quitados de #154, con el doble de R4B incluido.
  - Las 86 que quedan son:
    - los casos con solo propiedades desconocidas (el objetivo de este incremento);
    - `Primitive_ValueExt`;
    - 2 de notación de choice (`value.ofType(Address)` frente a `valueAddress`), que `hl7diff/location.go` ya normaliza.
- **`Primitive_ValueExt` es una regla que falta en gofhir y no depende de las desconocidas.**
  - HL7 la da en `_birthDate: {}` y en `_given: [null, {}]`; gofhir hoy no la da en ninguno de los dos.
  - HL7 no la da con solo `id` (`pv-id-only`, `pv-array-id`: solo `ele-1`) ni con una extensión.

**Cambio de diseño:**
- Se elimina la supresión de `ele-1` por «contenido juzgado en la fuente»: el filtro de `tree.go:810`, `contentJudged` de
  `validator.go:1043` y la marca de contenido (`holders`) de `Normalize`. `ele-1` se evalúa sobre el modelo tal como lo deja
  `Normalize`, sin excepciones. Esto cubre el punto 1 de la ronda 1 y el 1 de la ronda 2: ya no hay marca que quitar solo a
  medias.
- **API exportada** (publicada en v2.1.0 y v2.2.0): `constraint.ValidateOptions.ContentJudged`,
  `structural.Normalized.ContentJudged` y `structural.Normalized.HadContent`. Quitarlas rompe la compatibilidad del módulo v2.
  Se decide en la aprobación.
  - **Recomendación:**
    - conservar las tres, marcadas `Deprecated`;
    - `ValidateOptions.ContentJudged` sigue funcionando si un llamador externo la pone, pero el validador deja de ponerla;
    - `Normalized.ContentJudged` responde solo por los objetos vacíos de la fuente, que `Normalize` sigue registrando para
      la forma;
    - `HadContent` responde `false`, documentado.
  - **Alternativa:** quitarlas y anotarlo como cambio incompatible en el CHANGELOG.
- La familia `empty-object` de `families.json` no cambia: el `ele-1` nuevo se empareja por la familia de `ele-1`.

**Criterio de salida reescrito** (reemplaza el punto 4 de la ronda 1):
- Por sonda y por versión, el multiconjunto de issues de las familias que este incremento mueve tiene que ser igual al de
  HL7, emparejado con `families.json` y la normalización de ubicaciones de `hl7diff`. Esas familias son `ele-1`,
  `unknown-element`, `empty-object`, las de forma JSON y `Primitive_ValueExt`.
- Se exceptúa una lista de residuos explícita, que es un dato del test.
- Las demás familias quedan idénticas a `main` (`compare-baseline`).
- **Residuos:** solo los `Primitive_ValueExt` de HL7.
  - Sondas: `primitive-unknown`, `primitive-array-unknown` y `unknown-shadow-null`, en R4, R4B y R5.
  - Cada residuo lleva su línea de `summary-hl7.txt`.
  - El test falla si gofhir da uno de esos issues (el residuo se cerró y hay que quitarlo de la lista) o si falta un issue
    que no es residuo. Es el mismo esquema que `ukResiduals` de #237.
- `Primitive_ValueExt` se agrega al punto de reanudación como el incremento siguiente, con las sondas de
  `primitive-value/`.

### 11.3 Hallazgo 3 (el oráculo de orden): el orden no se compara con HL7; el de gofhir se define y se prueba

- `OperationOutcome.issue` no le da significado al orden (operationoutcome.html), y `hl7diff` compara multiconjuntos.
- El orden de HL7 sale de su parser: en cada objeto recorre los hijos conocidos en el orden de la definición (con las
  desconocidas de cada uno dentro) y deja las desconocidas propias del objeto para el final. En `unknown-diagnostic-order`
  da: envoltorio, `x` y después `aaa`. Copiar ese orden exigiría recorrer en el orden de la definición. Eso cambia todas las
  salidas y no gana conformidad, así que queda fuera.
- **El orden de gofhir:**
  - `Normalize` recorre en profundidad con las claves en orden lexicográfico (`objectkeys.Sorted`, `structural.go:274`), y
    el padre va antes que sus hijos;
  - los diagnósticos de forma y los de las desconocidas que `Normalize` quita salen en ese orden;
  - las invariantes van después.
  - En `unknown-diagnostic-order` la secuencia esperada es:
    1. el envoltorio en `Patient.name`;
    2. `aaa` en `Patient.aaa`;
    3. `x` en `Patient.name.x`, con la ruta escrita (#237);
    4. `ele-1` en `Patient.name[0]`.
- **El oráculo, por issue:**
  - el ID, la severidad y la expresión salen de HL7, con la normalización de `hl7diff`;
  - la línea y la columna salen del archivo fuente, con la convención de gofhir (el inicio de la clave), fijadas a mano en
    el test. HL7 usa otra columna (5:11, el final del valor de `x`), así que las coordenadas no se comparan con HL7.
- **Tests:**
  - la secuencia exacta para `unknown-diagnostic-order` y `unknown-wrapped-renumbered`;
  - una variante metamórfica de cada una con las claves de la fuente reordenadas, que tiene que dar la misma secuencia y las
    mismas expresiones, con las coordenadas del nuevo archivo;
  - una mutación que ordena por inserción en vez de por clave tiene que fallar.

### 11.4 Hallazgo 4 (la vuelta atrás no es atómica): primero el gemelo, después el modelo

**El problema:**
- En `edits.apply` (`normalize.go:~600`), `x.on(targets[i].parsed, …)` edita los datos parseados y registra los
  placeholders antes de que `enc.Encode(root)` pueda fallar.
- `Normalize` publica `n.empty`, `n.hadContent` y `n.lost` (`normalize.go:192–194`) antes de saber si las ediciones se
  aplicaron.
- Si la codificación falla, el modelo queda editado a medias, mientras la fase estructural informa sobre «los datos como se
  escribieron».

**Cambio:**
1. `apply` edita y codifica primero solo el gemelo exacto, que es una copia descartable de `exactjson.New`. Si la
   codificación falla, devuelve `raw, false` sin haber tocado `data` ni registrado placeholders.
2. Solo con el gemelo codificado aplica las mismas ediciones al modelo parseado y registra los placeholders.
3. `Normalize` publica `edits`, `lost`, `placeholders` y los diagnósticos de las desconocidas quitadas solo si `applied`. Si
   no, los datos quedan como se escribieron y la fase estructural informa como hoy, una sola vez: sin issues dobles y sin
   ninguno perdido.
- **Test:** la falla de codificación no se provoca con JSON real, así que el codificador del gemelo queda detrás de una
  variable del paquete que el test reemplaza por una que falla. El test comprueba que:
  - `data` es igual (`reflect.DeepEqual`) a una copia profunda tomada antes;
  - no hay placeholders ni `LostResource`;
  - las desconocidas se informan una vez, por la fase estructural, en las mismas rutas que sin la falla.
- **Mutaciones:**
  - editar el modelo antes de codificar;
  - publicar `lost` antes de `applied`;
  - informar las desconocidas también cuando la edición no se aplicó (doble).

### 11.5 Lo que no cambia del plan v3

- El diseño A: `Normalize` quita la desconocida en el mapa y en el gemelo, y la informa una vez en la ruta escrita, solo si
  es alcanzable (§9.2).
- Los marcadores de ADR-005 no cuentan como valores quitados.
- Las ocho ubicaciones de #154, con los esperados de `probes-r2`.
- Las mutaciones de §5 y §9, más las de §11.3 y §11.4.
- Se agregan dos mutaciones por §11.2:
  - volver a suprimir `ele-1` en un objeto vacío de la fuente;
  - dar `ele-1` en la posición de un recurso vacío.
- El costo se mide en las cuatro cargas, más la de muchas desconocidas (§8.6).

## 12. Ciclo v4, ronda 1 (Codex, 20-12-2026): 3 altas y 4 medias, todas aceptadas. Plan v5

Evidencia de Codex en `v4/probes-codex/` (entradas en `in/`, HL7 7.0.8 en las tres versiones, `comparison.txt`). La mía, en
`v4/choice-order/`.

1. **Alta, aceptada: variantes de un choice en competencia.**
   - En `competing-choices`, sin el filtro, gofhir da 5 `ele-1` de más por versión, en variantes que HL7 descartó.
   - Verificado:
     - HL7 conserva una variante e informa las demás como «Unrecognized property»;
     - gofhir las informa (`STRUCTURE_CHOICE_MUTUAL_EXCLUSION`, ya emparejado con la familia `unknown-element`), pero las
       deja en el modelo y las valida.
   - **Cuál conserva HL7** (`choice-order/`, R4 y R5, con las claves permutadas): la primera según el orden de
     `ElementDefinition.type`, no la del JSON. Casos medidos:
     - `string` gana a `Period` en los dos órdenes;
     - `Quantity` gana a `CodeableConcept`;
     - `string` gana a `boolean` e `integer`;
     - `time` gana a `dateTime` en los dos órdenes;
     - en `Extension.value[x]`, `string` gana a `Reference`.
   - **Cambio:** `Normalize` también quita las variantes descartadas, con la misma edición que una desconocida. La variante
     que queda es la primera según el orden de los tipos de la definición. El diagnóstico de exclusión mutua no cambia.
     Tests: `competing-choices` y `choice-permuted`, en las tres versiones.
2. **Alta, aceptada: el criterio absoluto choca con diferencias que ya existen.** Los casos:
   - el doble de HL7 en `telecom` (`probes-r2/summary-hl7.txt:33–34`);
   - el dueño de `_given[0].x` frente a `given`;
   - `given: []` en R5 (ADR-003).
   
   **Cambio:** el criterio pasa a ser un delta contra `main`.
   - Las diferencias con HL7 después del cambio (con `hl7diff`, por caso, versión y perfil) tienen que ser un subconjunto
     de las de `main`.
   - Las de la lista objetivo tienen que desaparecer: `ele-1` en solo desconocidas, objeto vacío, valor quitado y variante
     descartada.
   - Las que quedan se listan una por una y se clasifican como anteriores a este incremento (con su causa) o como
     `Primitive_ValueExt`.
3. **Alta, aceptada: congelar las otras familias contradice a HL7.**
   - Con el perfil cargado, `profile-discriminator-misshapen` gana el mínimo de slice que HL7 exige
     (`summary-hl7.txt:212`).
   - **Cambio:** los cambios fuera de las familias tocadas se enumeran con su línea de HL7, y lo demás queda igual a `main`.
     Una corrida con perfil solo cuenta si el perfil se cargó (comprobado en la salida).
4. **Media, aceptada: residuos incompletos y `cmp.py` débil.**
   - **Cambio:** un manifiesto de caso × versión × perfil, con las tuplas exactas de HL7 (ID, severidad y ubicación). Falla
     si falta una salida, si sobra un issue de gofhir o si una excepción quedó obsoleta.
   - Se agregan `pv-empty` y `pv-array-empty` a los residuos de `Primitive_ValueExt`.
5. **Media, aceptada: la secuencia de §11.3 estaba mal.**
   - Con las desconocidas en el recorrido ordenado, el orden es `aaa`, envoltorio, `x`, después las invariantes. Además, R4B
     tiene un segundo `ele-1`.
   - **Cambio:** la secuencia afirmada es la del recorrido de `Normalize` (claves en orden lexicográfico, el padre antes que
     los hijos), solo para los diagnósticos que emite `Normalize`. Para el resto se afirma el multiconjunto, con las
     advertencias incluidas.
   - Las coordenadas se prueban contra la fuente, independientes de las expresiones de HL7.
6. **Media, aceptada: la vuelta atrás no es lo mismo que un éxito.** Con `apply=false`, la fase estructural ve
   `Patient._birthDate.x` bajo un ancestro que el éxito habría quitado.
   - **Cambio:** el contrato de la vuelta atrás es «idéntico a `main`»: la salida de la fase estructural sobre los datos como
     se escribieron, no la de HL7. El test compara contra esa salida, con un codificador que falla inyectado por llamada.
   - La equivalencia entre el mapa y el gemelo en el éxito se prueba aparte.
   - Queda documentada la precondición de que `data` sea el parseo de `raw`.
   - `emptyResources` y los diagnósticos de forma de la fuente se publican igual que hoy, porque no dependen de las ediciones.
7. **Media, aceptada: deprecar no puede cambiar el comportamiento.**
   - **Cambio:** v2 conserva `ValidateOptions.ContentJudged` con su efecto (el filtro de `tree.go:810` se queda), y
     `Normalized.ContentJudged` y `HadContent` conservan su semántica (sigue la marca `holders`). Las tres se marcan
     `Deprecated`.
   - Solo se desconecta la asignación interna de `validator.go:1102`.
   - Se mide el costo de mantener la marca; si es significativo, se discute con el usuario.

**Verificado por Codex:** sin el filtro, `ele-1` calza con HL7 en las posiciones de recursos vacíos o inválidos (contained,
Bundle y Parameters con nombre), en el primitivo `{}` en posición de valor y en la sombra vacía junto a un valor válido.

## 13. Ciclo v4, ronda 2 (Codex, 20-12-2026): 4 altas y 1 media, todas aceptadas. Plan v6

Codex no pudo escribir en la copia: respondió con la evidencia ya registrada, el bytecode de 7.0.8 (`JsonParser.parseChildItem`)
y los snapshots. Lo que se pudo, lo verifiqué contra las salidas de HL7 de `v4/`.

1. **Alta, aceptada: la variante se elige con la definición base y por la presencia de la clave.**
   - En `choice-permuted` (R4), el perfil de `workflow-episodeOfCare` exige `Reference`. Aun así, HL7 conserva `valueString`
     (orden de la base de `Extension`), descarta `valueReference` y después informa el tipo como no permitido por el perfil.
   - HL7 recorre los tipos de la definición y se queda con el primero cuya clave está presente: el valor o la sombra `_x`.
     Esa variante gana aunque esté mal formada; no se prueba la siguiente (`competing-choices` [4]: `valueQuantity` con
     `value: {}` gana a `valueString`).
   - **Cambio:** `Normalize`, que ya mira solo la base, elige así la variante: la primera de `ElementDefinition.type` de la
     base cuya clave (`valueX` o `_valueX`) está en la fuente, sin pasar a otra si la ganadora está mal formada.
   - **Tests:**
     - ganadora mal formada;
     - ganadora solo con sombra;
     - perdedora primitiva con las dos claves;
     - `Parameters.parameter.valueCodeableReference` frente a `valueReference` (el tipo existe solo en R5, y va antes);
     - perfil que restringe los tipos.
     
     Los casos sin medir se miden en HL7 antes de escribir el test.
2. **Alta, aceptada: un único diagnóstico no identifica cada variante descartada.**
   - HL7 da un «Unrecognized property» por cada variante descartada (`choice-permuted` [3]: `valueBoolean` y
     `valueInteger`). gofhir da uno solo, que las lista todas (`structural.go:255`).
   - **Cambio:**
     - gofhir da un `STRUCTURE_CHOICE_MUTUAL_EXCLUSION` por cada propiedad descartada, en el padre, con su clave literal y el
       nombre de la variante que quedó;
     - el oráculo registra cada clave descartada;
     - el test afirma las claves que sobreviven en el mapa y en el gemelo exacto.
3. **Alta, aceptada: elegir la variante antes de bajar.**
   - HL7 no informa la forma de una perdedora: `competing-choices` [1] y [2] dan solo «Unrecognized», sin el objeto vacío.
   - **Cambio:** la elección ocurre antes de recorrer los hijos, y las perdedoras no se recorren.
   - **Tests:** los dos componentes, también con la vuelta atrás inyectada.
   - `choice_variants_test.go:174–176`, que espera errores de slicing sobre valores descartados, se vuelve a medir en HL7 y se
     actualiza con esa medición.
4. **Alta, aceptada: el gate de delta no veía la severidad.**
   - `hl7diff` excluye las advertencias (`issues.go:47,70,157`) y empareja sin mirar la severidad (`match.go:259`).
   - **Cambio:** el manifiesto compara multiconjuntos con signo de tuplas (ID o familia, severidad, expresión), con las
     advertencias incluidas y la multiplicidad. La revisión de `main` y las salidas de HL7 se fijan aparte del candidato.
   - **Mutación:** pasar un `ele-1` de error a fatal tiene que hacer fallar el gate.
5. **Media, aceptada: conservar `holders` tal cual cambia la API deprecada.** Reusar la edición para una desconocida
   marcaría a su padre, y `HadContent` daría `true` donde hoy da `false`.
   - **Cambio:** la marca vieja se lleva solo por sus motivos de hoy (valor mal formado quitado y objeto vacío de la fuente).
     Una desconocida o una variante descartada no marca.
   - **Test:** directo de los tres métodos exportados, con los esperados de `main`.

**Verificado por Codex:**
- desconectar `validator.go:1102` conserva la supresión opcional externa en `tree.go:810`;
- una ganadora vacía sigue dando `ele-1`;
- un sufijo de tipo desconocido sigue siendo desconocido (`probes-r1/summary-hl7.txt:25,162,312`).

## 14. Ciclo v4, ronda 3 (Codex, 20-12-2026, la última): no converge. Se para y se consulta al usuario

Evidencia en `v4/probes-codex-r3/`: entradas, salidas de HL7 7.0.8 en R4 (y R5 para Parameters) y `legacy.log`, que registra
la API vieja medida en `main`. Todos los hallazgos están abiertos y tienen una corrección concreta:

1. **Alta: la sombra de un tipo complejo no cuenta como presencia.**
   - Con `_valueQuantity: {"id": …}` y `valueString`, HL7 descarta solo `_valueQuantity` y conserva el string
     (`obs-out.json`, componentes [0] y [7]).
   - Corrección: `_valueX` cuenta como presencia de la variante solo si `X` es un primitivo en la base.
2. **Media: no recorrer las perdedoras hace perder un diagnóstico en la vuelta atrás.**
   - Con `valueString` y `valuePeriod: {}`, hoy `Normalize` da `STRUCTURE_EMPTY_OBJECT` y la fase estructural no lo da.
   - Corrección: si la edición falla, volver a recorrer la forma de la fuente como hoy y afirmar el multiconjunto combinado.
3. **Media: la marca vieja tiene dos casos más.**
   - En `main`, una perdedora vacía marca a su dueño (`HadContent` y `ContentJudged` dan `true`).
   - El reemplazo de ADR-005 en `contained: [{"id": "bad"}]` también lo marca, pero el singleton envuelto no.
   - Corrección: llevar esa marca aparte y fijar los tres casos con test.
4. **Media: un diagnóstico por propiedad necesita su propia ubicación.**
   - HL7 da `valueString` y `_valueString` en el mismo padre, pero en las líneas 33 y 34.
   - La ubicación de gofhir sale de la expresión (`validator.go:1254`).
   - Corrección: pasar la ruta literal de la propiedad al enriquecimiento de ubicaciones y probar las dos coordenadas con
     las claves permutadas.
5. **Media: más esperados viejos contradicen v6.**
   - `choice_variants_test.go:132–134` espera un error de perfil sobre un `valueString` descartado, pero HL7 con el perfil
     cargado da solo el descarte, en los dos órdenes (`profile-out.json`).
   - `issue_order_test.go:194–211` espera un mensaje agregado.
   - Corrección: actualizarlos con las mediciones.

**Verificado por Codex en HL7:**
- la ganadora solo con sombra primitiva;
- un descarte por cada clave literal perdedora;
- sin pasar a otra variante si la ganadora es `null` o un arreglo;
- en R5, `valueCodeableReference` gana a `valueReference` en Parameters;
- en un componente envuelto, la perdedora se informa en el padre escrito, sin índice;
- el multiconjunto con signo distingue la severidad y la multiplicidad.

**Lectura:** las rondas 2 y 3 atacaron casi solo la elección de la variante de un choice, que entró en la ronda 1. Es una
pieza con reglas propias (base, presencia, sombras primitivas, ubicaciones, la API vieja).

**Decisión del usuario (20-12-2026):** la elección de la variante de un choice pasa a ser una pieza previa, con su plan
(`2026-12-20-choice-variant-selection.md`) y su propio ciclo de rondas, que parte de los hallazgos de §12.1, §13.1–3 y §14.
Después vuelve `ele-1` con un plan más chico, que no incluye los choices.

## 15. Plan v7 (23-12-2026): ele-1 sin los choices. Ciclo adversarial nuevo (máximo 3 rondas)

La elección de la variante de un choice se mergeó como #238 (`130aabf6`). Este plan quita del v6 todo lo que esa pieza
resolvió y conserva lo demás. Lo aprobado por el usuario (vía planes-44, 23-12) es preparar el plan y su revisión; la
implementación espera aprobación.

### 15.1 Lo que ya está en `main` y este plan no vuelve a hacer

- **#237:** las claves que no son nombres de elementos (`"value[x]"`, `"contact.name"`) dan `Unknown element` en el padre.
- **#238:**
  - la variante que se lee y el descarte de las demás, con un diagnóstico por clave (§12.1, §13.1–3, §14.1 y §14.4);
  - la edición atómica: `encodeTwin` codifica el gemelo antes de tocar el mapa, y si falla no se toca nada
    (`normalize.go`, `edits.apply`; §11.4 y §12.6);
  - la regla de la marca vieja para una variante descartada (`markLoser`; §13.5 y §14.3);
  - los esperados viejos de `choice_variants_test.go` y `issue_order_test.go` (§14.5).

### 15.2 Medición en `main` nuevo (evidencia en `v7/`)

Las mismas sondas y el mismo `cmp.py` de §11, con la CLI de `130aabf6`:
- `v7/cmp-main-130aabf6.txt`: 134 diferencias de `ele-1`/`Primitive_ValueExt` (caso × versión), las mismas que en
  `d3a6530f`;
- `v7/cmp-nf-130aabf6.txt`: una copia con la línea `validator.go:1102` desconectada (sin la supresión de `ele-1`) baja a
  86, y no aparece ninguna nueva. La lista es la misma que `v4/cmp-without-content-judged.txt`.

Las 86 se reparten así:
- **objetos con solo desconocidas** (el objetivo): `arr-unknown`, `backbone`, `bundle`, `comments-only`,
  `extension-no-url`, `id-and-unknown`, `modifier-no-url`, `nested-unknown`, `obj-identifier-unknown`, `obj-unknown`,
  `underscore-unknown`, `unknown-array`, `unknown-plus-misshapen`, `bundle-invalid`, `contained-invalid`,
  `extension-nested-unknown`, `parameters-invalid`, `profile-discriminator-unknown`, `unknown-diagnostic-order`,
  `unknown-wrapped-renumbered` (R4, R4B y R5) y `later-version`/`later-release` (solo R5: `Encounter.admission`);
- **`Primitive_ValueExt`** (residuo, el incremento siguiente): `primitive-unknown`, `primitive-array-unknown` y
  `unknown-shadow-null`;
- **notación de choice** (`value.ofType(Address)` frente a `valueAddress`; `js_e1`, `js_d3`): `cmp.py` no normaliza la
  ubicación; `hl7diff/location.go` sí. No es una diferencia.

### 15.3 Alcance

1. **`Normalize` quita las propiedades desconocidas** (diseño A, §9.2):
   - la quita del mapa y del gemelo exacto con las mismas ediciones que usa #238 para una variante descartada;
   - la informa una sola vez, con el ID, la severidad y la ubicación de hoy (la de #237: en el padre si la clave no es un
     nombre, en padre + clave si lo es), y solo si es alcanzable;
   - vale para la desconocida de un objeto, la de la sombra `_x` (bajo la ruta escrita, `writtenOwner`) y la sombra de algo
     que no es un primitivo;
   - no marca al dueño en la marca vieja (`holders`), igual que una variante descartada (§13.5);
   - sin `Normalize` (`ValidateData` directo), todo sigue como hoy.
2. **`ele-1` sin la supresión:** se desconecta solo la asignación de `validator.go:1102`. `ele-1` se evalúa sobre el
   modelo como lo deja `Normalize`.
3. **API vieja** (§12.7): `ValidateOptions.ContentJudged`, `Normalized.ContentJudged` y `Normalized.HadContent` se
   marcan `Deprecated` y conservan su comportamiento (el filtro de `tree.go:810` sigue para un llamador externo). Se mide el
   costo de seguir llevando la marca.

**Fuera:** la elección de la variante (#238), `Primitive_ValueExt` (incremento siguiente), el orden de HL7 (§11.3) y la
notación de choice.

### 15.4 Criterio de salida

- **Delta contra `main`** (§12.2, §13.4): un manifiesto por caso × versión × perfil con multiconjuntos con signo de tuplas
  (ID o familia, severidad, expresión normalizada por `hl7diff`), con advertencias y multiplicidad. La revisión de `main`
  (`130aabf6`) y las salidas de HL7 7.0.8 quedan fijadas aparte del candidato.
  - Tienen que desaparecer: las diferencias de `ele-1` de §15.2 en objetos con solo desconocidas y las 16 por versión de
    objeto vacío y valor quitado (§11.2).
  - No puede aparecer ninguna diferencia nueva.
  - **Residuos:** solo `Primitive_ValueExt` en `primitive-unknown`, `primitive-array-unknown`, `unknown-shadow-null`,
    `pv-empty` y `pv-array-empty`, cada uno con su línea de `summary-hl7.txt`. El test falla si un residuo se cierra o si
    aparece uno que no está en la lista.
  - Una corrida con perfil cuenta solo si el perfil se cargó.
- **compare-baseline:** fuera de las familias de `ele-1`, `unknown-element`, `empty-object` y forma JSON, idéntico a
  `main`; todo cambio se enumera con su línea de HL7.
- `hl7diff` sobre los grupos que cambian: PASS sin divergencias nuevas.

### 15.5 Orden de los diagnósticos (§12.5)

Para los que emite `Normalize`: la secuencia de su recorrido (claves en orden lexicográfico, el padre antes que los hijos),
que ahora incluye las desconocidas. Para el resto, el multiconjunto. Las coordenadas se prueban contra la fuente, con la
convención de gofhir. Variante metamórfica de cada caso con las claves permutadas.

### 15.6 Vuelta atrás

Con el codificador del gemelo que falla (la variable `encodeTwin` de #238), la salida es idéntica a la de `main` sobre los
datos como se escribieron: las desconocidas se informan una vez, por la fase estructural, `data` no cambia
(`reflect.DeepEqual` contra una copia profunda) y no hay placeholders ni `LostResource`.

### 15.7 Tests (paso 5), en R4, R4B y R5, esperados de HL7 7.0.8

- El manifiesto de §15.4 sobre `probes`, `probes-r1`, `probes-r2`, `v4/probes-codex` y `v4/primitive-value`.
- Las ocho ubicaciones de #154 (`probes-r2`).
- Desconocida bajo la sombra de un primitivo repetido (`_given[1].x`), desconocida dentro de un recurso `contained` o de
  `Bundle.entry.resource`, y dentro de un recurso roto que ADR-005 reemplaza (los marcadores no cuentan como valores
  quitados).
- Desconocida junto a una variante descartada en el mismo objeto (las dos ediciones juntas).
- Desconocida en una posición que no se alcanza (bajo un valor mal formado): no se informa dos veces ni se quita.
- La API vieja: los tres métodos con los esperados medidos en `main`, con desconocidas presentes (no marcan).
- La vuelta atrás de §15.6 y la secuencia de §15.5.

### 15.8 Mutaciones (paso 7)

- no quitar la desconocida del mapa (o solo del gemelo);
- informarla dos veces, o también cuando la edición no se aplicó;
- marcar al dueño en `holders` por una desconocida;
- volver a conectar `validator.go:1102`;
- dar `ele-1` en la posición de un recurso vacío;
- pasar un `ele-1` de error a fatal (el manifiesto tiene que fallar);
- ordenar por inserción en vez de por clave;
- borrar un residuo de la lista, o agregar uno que no está.

### 15.9 Costo

`bench-compare` contra `main` en las cuatro cargas, más una de muchas desconocidas (§8.6). Si el costo de la marca vieja
es significativo, se discute con el usuario.

### 15.10 Riesgos

- Una desconocida que hoy no se alcanza porque el padre está mal formado: quitarla cambiaría el informe. Solo se quita si
  la fase estructural la habría informado.
- R4B duplica algunos `ele-1` en HL7: es una diferencia anterior de HL7 que queda como está en el delta.
- Regla 5: nada nuevo hardcodeado; el carácter de desconocida sale del registro, como hoy.

## 16. Ciclo v7, ronda 1 (Codex, 23-12-2026): 6 altas y 2 medias, todas aceptadas. Plan v8

Evidencia nueva en `v7/`:
- `probes-codex-v7/`: `dom3-unknown` y `dom3-deleted`, medidos en HL7 7.0.8 en R4, R4B y R5;
- `primitive-value/`: las cinco sondas `pv-*` medidas en R4B y R5 (en `v4/` solo estaba R4).

1. **Alta, aceptada: el criterio «ninguna diferencia nueva» conserva errores de `main` que HL7 no da.**
   - Verificado en `main` con los perfiles de `probes-r1/ig-*` (cargados como paquete):
     - `fixed-and-slice` con `probe-fixed` da «the fixed value the profile requires has none» en `identifier[0].x`, en
       R4 y R5;
     - con `probe-slice` da «does not match any defined slice (closed)» y el mínimo de `identifier:test`;
     - `invariant-known-unknown` con `probe-invariant` da `probe-1`.
   - HL7 da solo la desconocida y `dom-6` en los tres (`probes-r1/profiled/hl7-*.json`). El perfil de patrón ya coincide.
   - **Cambio:** esos errores entran en la lista de los que tienen que desaparecer, en las tres versiones. El patrón queda
     como control negativo.
2. **Alta, aceptada, y a favor del plan: quitar la desconocida cambia `dom-3`.**
   - En `main`, `x: {"reference": "#c"}` (desconocida) cuenta como referencia al recurso `contained`, y no sale `dom-3`.
   - HL7 7.0.8 informa el recurso huérfano en `Patient.contained[0]` en las dos sondas y en las tres versiones: no lee la
     desconocida.
   - **Cambio:**
     - el `dom-3` nuevo es un esperado, con su línea de HL7;
     - la tolerancia de `choice_key_sweep_test.go:293` se quita para las desconocidas alcanzables.
3. **Alta, aceptada: la lista de residuos estaba incompleta.**
   - `cmp.py` no mira `v4/probes-codex`, donde HL7 da `Primitive_ValueExt` dos veces en `primitive-present` y en
     `patient-mixed` por versión, y `main` no da ninguno.
   - **Cambio:**
     - el manifiesto se arma con los OperationOutcome completos de todos los corpus: `probes`, `probes-r1` (con
       `profiled`), `probes-r2`, `v4/probes-codex`, `v4/probes-codex-r3`, `v4/primitive-value` y `v7/`;
     - exige una fila por caso × versión × perfil, y las diferencias con signo se fijan por índice;
     - `pv-*` ya está medido en las tres versiones. HL7 da `ele-1` dos veces en R4B, como en el resto.
4. **Alta, aceptada: la vuelta atrás no definía todo lo que se publica.**
   - `LostResource` se registra en `shape.go:135–137`, y `normalize.go:208` lo publica antes de codificar.
   - **Cambio:**
     - todo lo que dependa de las ediciones (`lost`, los placeholders, los diagnósticos de las desconocidas quitadas) se
       publica solo si se aplicaron;
     - la vuelta atrás vuelve a conectar el filtro de `ContentJudged`, porque sin ediciones el modelo es el de `main` y la
       salida tiene que ser la de `main`;
     - test con la falla inyectada sobre la salida completa del validador, con `LostResource(entry, "resource")` y con una
       desconocida junto a un objeto vacío de la fuente.
5. **Alta, aceptada: la tupla normalizada pierde la identidad de la propiedad.**
   - Dos desconocidas que no son nombres van al mismo padre (`contact.name` y `other.dot` en `Patient`).
   - `ComparableGoLocation` junta `_x` y `x`, y HL7 las nombra por separado.
   - **Cambio:**
     - la tupla del manifiesto lleva también la clave literal y el ID del diagnóstico de gofhir;
     - la ubicación de cada propiedad se prueba por sus segmentos literales del JSON (no por la expresión, que
       `location.go` interpreta);
     - mutación: cambiar la clave informada sin cambiar la cantidad, la severidad ni el dueño.
6. **Alta, aceptada: la alcanzabilidad bajo una sombra.**
   - `settle` no revisa la alcanzabilidad si no hay coerciones pendientes (`normalize.go:306`).
   - En `unknown-shadow-after-drop` se informa `Patient.name[0]._given[1].x`; en `unknown-shadow-dropped-array-item`, solo
     el error de forma.
   - **Cambio:**
     - la supervivencia de una desconocida se decide después de todas las ediciones de su padre y de su ítem;
     - los tests afirman la expresión cruda, los ítems alineados y los dos mapas que quedan (modelo y gemelo);
     - una mutación por representación;
     - `unknown-exact-numbers` conserva `1.500e+2` y `0.0100` en el gemelo.
7. **Media, aceptada: el orden lexicográfico choca con el orden de hoy.**
   - Los descartes de un choice salen antes del recorrido de claves (`structural.go:283–293`).
   - Las coerciones salen antes que los issues del recorrido (`normalize.go:222–237`).
   - **Cambio:** el orden afirmado es:
     1. coerciones;
     2. descartes de choice del objeto;
     3. las demás claves en orden lexicográfico, con sus desconocidas.
     
     Hay tests de las dos mezclas, con las claves permutadas.
8. **Media, aceptada: dos contratos más que se prueban con mutaciones.**
   - Quitar el filtro externo de `tree.go:810` tiene que hacer fallar un test directo de `ValidateOptions.ContentJudged`,
     con el objeto marcado y sin marcar.
   - Resolver con el registro de R4 en todas las versiones tiene que fallar. En `Encounter.admission`, HL7 rechaza el
     elemento en R4 y R4B y su hijo `x` en R5 (`probes-r1/summary-hl7.txt:69,209,356`). Se afirma la clave que queda en las
     dos representaciones.
   - En `extension` y `modifierExtension` con solo desconocidas, junto a `ele-1` se conservan `ext-1` y los dos
     diagnósticos de `url` (`:49–54,72–77`).

## 17. Ciclo v7, ronda 2 (Codex, 23-12-2026): 5 altas y 3 medias, todas aceptadas. Plan v9

1. **Alta, aceptada (verificada en `main`): una «desconocida» puede ser el discriminador de un recurso.**
   - En `invalid_resource/cases/b-ref-HumanName.json`, `main` informa `resourceType` y `name` como desconocidos en
     `entry[0].resource` (`HumanName` es un tipo registrado, no un recurso) y, en la referencia,
     «Invalid reference target type 'HumanName'».
   - HL7 rechaza `name`, da `ele-1` y también nombra el tipo de destino.
   - **Cambio:** `resourceType` en la posición de un recurso (según la definición) nunca se quita. Se afirma en las dos
     representaciones, junto con los diagnósticos de referencia de los fixtures de Bundle y `contained`.
2. **Alta, aceptada: la granularidad de `dom-3`.**
   - gofhir da un `dom-3` en `Patient`; HL7 informa cada recurso huérfano en `Patient.contained[n]`, y la regla del
     padre de `hl7diff` (`location.go:82–86`) no los empareja.
   - **Cambio:**
     - el manifiesto fija los dos lados de esa diferencia como anterior a este incremento (con su línea de HL7);
     - lo nuevo es solo que el `dom-3` de gofhir aparece donde HL7 informa el huérfano;
     - el barrido de `choice_key_sweep_test.go` corre con su bandera activada como parte del criterio de salida.
3. **Alta, aceptada: no toda entrada tiene un OperationOutcome de HL7.**
   - `v4/probes-codex/in/primitive-pairs.json` hace caer a HL7 en las tres versiones (borrador F).
   - **Cambio:**
     - el manifiesto tiene un estado explícito «HL7 se cae» por versión, y rechaza una fila vacía marcada como éxito;
     - los fixtures `obs`, `params` y `profile` se unen con sus salidas completas por versión y perfil.
4. **Alta, aceptada: hay tests que exigen el estado contrario.**
   - `TestNormalizeChoiceSurvivors` (`choice_selection_test.go:93,95,105,122–126`) exige que `_valueQuantity` o
     `valueFoo` sobrevivan en las dos representaciones; HL7 los rechaza.
   - **Cambio:**
     - esos esperados se reemplazan: queda la variante ganadora, y la identidad del diagnóstico no cambia;
     - se quitan las exclusiones `pat-name-given` de `unknown_key_resolver_test.go:158–165`. Los dos `ele-1` de R4B, con
       textos distintos, se afirman una vez cada uno.
5. **Alta, aceptada: el reintento de `Normalize` puede aplicar ediciones.**
   - Si `apply` falla con descartes, `Normalize` repite el recorrido sin elegir (`normalize.go:188–193`), y ese segundo
     recorrido puede aplicar ediciones de forma si el codificador ya no falla.
   - **Cambio:**
     - el segundo recorrido solo produce diagnósticos (no aplica ediciones);
     - el test usa un codificador que falla una sola vez y afirma: el JSON crudo idéntico byte a byte, `data` sin cambios y
       la marca vieja;
     - restaurar el filtro de `ContentJudged` depende de «las ediciones fallaron», no de «no hubo ediciones» (un éxito sin
       ediciones no lo restaura), y se prueba `HadContent` en los dos casos.
6. **Media, aceptada: §15.3 y §16.6 prescriben expresiones distintas para la sombra.**
   - **Cambio:** se especifican por separado, cada una con su test:
     - la expresión cruda de gofhir (hoy `Patient.name[0]._given[1].x`);
     - las coordenadas de la clave literal en la fuente;
     - la ubicación con la que se compara con HL7 (`Patient.name[0].given`).
     
     El orden de los diagnósticos que quedan conserva el índice de la fuente.
7. **Media, aceptada: la mutación de registro de §16.8 no separa R4 de R4B.**
   - En `refcr-ext`, HL7 rechaza `valueCodeableReference` en R4 y `valueReference` en R4B.
   - **Cambio:** la mutación usa el registro equivocado solo en R4B, y se afirma la clave que queda en las dos
     representaciones.
8. **Media, aceptada: §16.1 pasa aunque el perfil no se aplique.**
   - **Cambio:** controles que deben fallar con el perfil cargado:
     - `obj-identifier-unknown` con `probe-fixed`, porque sin `x` al identificador le siguen faltando `system` y `value`
       fijos (`ig-4.0.1/fixed-r4.json:22–25`);
     - uno análogo para el slicing cerrado;
     - uno análogo para `probe-1`.
     
     Se miden en HL7 antes de escribir los tests.

## 18. Ciclo v7, ronda 3 (Codex, 23-12-2026, la última): no converge. Se para y se consulta al usuario

Todos los hallazgos tienen una corrección concreta. Ninguno contradice el diseño (quitar las desconocidas en `Normalize` y
evaluar `ele-1` sin la supresión). Tres son oráculos viejos que esperan el estado de `main`.

1. **Alta: `Normalize` con una definición sin snapshot.**
   - `buildElementIndex` (`structural.go:118`) devuelve un índice vacío sin snapshot, y entonces todo hijo sería
     desconocido y se quitaría.
   - El validador le pasa siempre la definición core, con snapshot (`validator.go:943`). Pero `Normalize` es exportado.
   - **Corrección:** no quitar nada si la definición no tiene snapshot, y probarlo con el SD diferencial de
     `ig-4.0.1/fixed-r4.json`: `identifier`, `system` y `value` sobreviven en las dos representaciones.
2. **Alta: `b-ref-HumanName` tiene que dar también `ele-1`.**
   - HL7 da `name` desconocido, `ele-1` en `Bundle.entry[0].resource` y el destino inválido, en las tres versiones
     (`invalid_resource/expected.json:206–248`). Hoy `invalid_resource_test.go:49–53,159–165` resta ese `ele-1`.
   - **Corrección:**
     - el multiconjunto completo de errores para los fixtures de Bundle y `contained`, sin esas exclusiones;
     - el `resourceType` que se conserva es metadato del parser: no cuenta como contenido al validar el tipo de dato.
3. **Alta: dos oráculos más esperan el estado de `main`.**
   - `json_shape_test.go:209–225` exige solo `ext-1` y `pat-1` en `js_e1`, y HL7 da además `ele-1` en el Address vacío y
     en `contact[0].name` (`probes-r2/summary-hl7.txt:163–169`).
   - `empty_array_metamorphic_test.go:405–433` suma dos veces el `ele-1` compartido.
   - **Corrección:**
     - los esperados salen de HL7;
     - la comparación metamórfica cuenta una sola vez la multiplicidad compartida;
     - ese test corre también fuera del modo corto.
4. **Media: un residuo de índice sin declarar.**
   - En `primitive-present`, `name[43]`, gofhir da `ele-1` en `given[1]` y HL7 en `given[0]`, en las tres versiones.
   - **Corrección:**
     - fijar las dos ubicaciones con signo como residuo anterior (dos veces en R4B);
     - exigir las demás ocurrencias en sus índices de HL7.
5. **Media: `probe-pattern` no tiene un control que falle.**
   - **Corrección:** usar `probes-r2/in/unknown-twins.json` (`family: "A"`) con el perfil, medir en HL7 en las tres
     versiones y exigir el error de patrón junto a las dos desconocidas.

**Lectura:** las tres rondas bajaron de 8 a 8 y a 5 hallazgos. Los de esta ronda son de oráculo y de borde, no de
diseño.

**Opciones para el usuario:**
- incorporar §18 y aprobar (plan v10) — **recomendada**;
- incorporar §18 y abrir otro ciclo adversarial;
- partir el incremento: primero `Normalize` quita las desconocidas, después se desconecta la supresión de `ele-1`.

## 19. Plan v10 (23-12-2026): aprobado

**Decisión del usuario (vía planes-44, 23-12-2026):** opción (a). Se incorpora §18 y se implementa, sin cuarta ronda. Commit,
push, PR y merge se piden al cerrar.

El plan v10 es §15 con los cambios de §16 (v8), §17 (v9) y §18, más tres condiciones del usuario:

1. **Sin snapshot no se quita nada, en ningún nivel.**
   - La protección vale para cada objeto cuya definición no tiene snapshot: la raíz y también los tipos anidados que se
     resuelven durante el recorrido (tipo de dato, recurso `contained` o de `Bundle.entry`, perfil de tipo).
   - Las desconocidas de ese objeto se informan como hoy, pero no se quitan del mapa ni del gemelo, y su dueño no cambia
     para `ele-1`.
   - **Tests:**
     - la raíz con el SD diferencial de `ig-4.0.1/fixed-r4.json`;
     - un tipo anidado sin snapshot (registro sintético) y su hermano con snapshot en la misma entrada.
     
     En los dos tests, las claves sobreviven en las dos representaciones.
   - **Mutación:** aplicar la protección solo en la raíz.
2. **El cierre cuenta las 86 diferencias de §15.2:** cuántas se resolvieron, cuántas quedan y por qué, con el mismo
   `cmp.py` (y el manifiesto).
3. **Notas del cambio** (CHANGELOG y PR):
   - **errores que aparecen:** `ele-1` en objetos con solo desconocidas (y en los objetos vacíos o con valores quitados
     de #154), y `dom-3` por recursos `contained` huérfanos cuya única referencia estaba en una desconocida;
   - **errores que desaparecen:** los de perfil de §16.1 (valor fijo, slicing cerrado, mínimo de slice y `probe-1` sobre
     una desconocida).

**Orden de trabajo:**
- paso 5: tests primero, que fallan contra `main` donde el plan cambia el comportamiento, con esperados de HL7;
- paso 6: implementación (subagente Sonnet);
- paso 7: mutaciones, `compare-baseline`, `hl7diff` y costo;
- paso 8: code review, máximo 3 rondas;
- paso 9: cierre.

Rama `fix/ele1-unknown-only` desde `main` (`130aabf6`).

## 20. Paso 5 (24-12-2026): tests primero

Lista de fallas: `v10/step5-failing.txt`. Corrida de verificación: `v10/step5-verify-main.txt` (`structural`, `constraint` y
`validator` contra `main`: 279 subtests fallan; `constraint` pasa, porque su test es el contrato que no cambia; 50 s,
1,8 GB de RSS).

**Tests escritos:**
- un manifiesto de 365 entradas (`pkg/validator/testdata/ele1_unknown_only/`), con línea base congelada de `main` y la
  línea base de la vuelta atrás;
- tests de quitar desconocidas, de la API deprecada, de la vuelta atrás, de `ContentJudged` y de la falta de snapshot;
- los oráculos viejos de §17.4 y §18.3, actualizados a HL7;
- `TestChoiceKeySweep`, sin la tolerancia: da 145 DIFF, todos `dom-3`.

**Mediciones de HL7 nuevas:** `v10/` (5 sondas de control × 3 versiones).

**Validación del oráculo:** en una copia de `main` con `validator.go:1102` desconectado, el manifiesto falla solo en las
entradas de desconocidas, los 4 perfiles y `dom3-unknown`. De 158 filas `ele-1` distintas de HL7 en `main`, el cambio
resolvería 155; quedan 3 (el residuo de índice de `name[43]`).

**Observaciones del subagente y su resolución:**
1. **`SLICING_CARDINALITY_MIN` en `profile-discriminator-misshapen`.** Aparece al quitar la supresión. HL7 lo da
   (§12.3, ya aceptado), y queda como `add` del manifiesto.
2. **`ele-1` en `json_shape` d2 y e2.** También lo ganan (`contact[0]` y `name[0]`). HL7 lo da, así que se agrega a §18.3.
3. **`LostResource` en la vuelta atrás.** En `main`, con el codificador que falla, `LostResource` se publica igual. §16.4
   lo cambia, pero solo se prueba en el nivel estructural; la línea base de la vuelta atrás del validador excluye esos
   casos. Es una diferencia deliberada con `main` en la vuelta atrás, cubierta por el test estructural.
4. **El `dom-3` de `dom3-unknown`.** Se afirma con la granularidad de gofhir (`Patient`). HL7 lo da en
   `Patient.contained[0]`, medido en `v7/probes-codex-v7`. Es el residuo de granularidad de §17.2.
5. **`primitive-pairs`.** HL7 se cae en esta entrada. Se afirma el resto igual a la línea base, y los `ele-1` como
   superconjunto de los de `main`.
6. **`probes-codex-r3/profile.json`.** Necesita el perfil `p-code`, que no está en la evidencia, así que queda fuera del
   manifiesto.
7. **El orden de `unknown-diagnostic-order`.** Es distinto del de HL7; está fuera de alcance (§11.3).
8. **Una desconocida dentro de un recurso roto que ADR-005 reemplaza.** No se informa, como en `main`, y se afirma así.

## 21. Paso 6 (24-12-2026): implementación

**Cambios:**
- **`structural.go`:**
  - `reportUnknown` y `removesUnknown`, llamados desde `validateKey` y `validateShadow`;
  - `validationContext.resource`, que protege el `resourceType` de la raíz, de un recurso `contained` y de
    `Bundle.entry.resource`.
  
  Sin snapshot en la definición del objeto (raíz o tipo anidado) no se quita nada.
- **`normalize.go`:**
  - `edits.unknown`, `settleUnknowns` (la supervivencia se decide después de las demás ediciones) y `reach`;
  - `Normalized.publish` y `RolledBack()`.
  
  El reintento ya no aplica ediciones, y ahora corre ante cualquier falla de `apply`, no solo con descartes (§17.5). `lost`
  y las desconocidas quitadas se publican solo si se aplicaron.
- **`validator.go`:** el filtro de `ContentJudged` vuelve a usarse solo si `RolledBack()`.
- **API vieja:** `Deprecated:` en las tres.
- **`CHANGELOG.md`:** errores que aparecen y que desaparecen (§19.3), más `bdl-5`, `ext-1`, `inv-1` y `pat-1`.

**Oráculos corregidos después de la implementación**, cada uno con su línea de HL7:
- le faltaban al manifiesto invariantes que HL7 da: `bdl-5`, `ext-1`, `inv-1` y `pat-1`;
- tres tests de `structural` tenían el oráculo mal armado;
- `TestChoiceSelection`, `TestPrimitiveWrongJSONTypeMatchesHL7` y `bundle-entry-dotted` tenían esperados anteriores al
  incremento;
- `TestResourceElementsByDefinition/02` se midió en HL7 7.0.8, en las tres versiones (`v10/re02/`): `ele-1` en
  `Observation.subject`.

**Desviación consultada al usuario:** `TestContentReferencePrimitivesProfiles` (10 casos) usa un perfil de restricción que
agrega elementos a Observation, y profiling.html no lo permite. HL7 7.0.8 da «Unrecognized property 'chainA'»
(`v10/cref-profile/`), y `Normalize` ahora los quita igual que HL7. Opciones:
1. rehacer el fixture como especialización o como test de `registry` (recomendada);
2. quitar los casos;
3. no quitar los elementos de un perfil.

**Decisión (24-12-2026, usuario vía planes-44): opción 1**, con cuatro condiciones: conservar todos los casos, incluidos los
válidos; probar con mutaciones; conservar un caso con el perfil inválido que afirme el resultado de HL7; y anotarlo en las
notas del cambio. Hecho así:
- **`pkg/primitive/content_reference_specialization_test.go`:** los 10 casos de la tabla más 9 válidos (19 subtests), sobre
  `testdata/content-reference/StructureDefinition-cref-chain.json`.
  - Es un modelo lógico (`derivation=specialization` de Element) con los mismos elementos de `cref-profile`, renombrados a
    `CrefChain.*`.
  - Una especialización sí puede definir elementos. No pasa por `Validator.Validate`, porque una instancia no puede
    declarar un tipo de recurso propio: gofhir responde «Unknown resourceType», como corresponde en R4.
  - Llama a `primitive.ValidateData` con la definición, el mismo camino (`validateContentReference`) que ejercía el test
    viejo.
- **`TestContentReferencePrimitivesProfiles`:** queda con el perfil inválido y afirma lo de HL7 7.0.8
  (`v10/cref-profile/hl7-chain.json`): un error de propiedad desconocida en `Observation.chainA`, nada dentro de ella y
  ningún issue de primitivos.
  - Diferencia previa, que ya está en main `130aabf6` (medida): `meta`, `status` y `code` salen como desconocidos porque
    el snapshot del perfil no los declara. HL7 los informa en el mismo path y con la misma severidad, con otro mensaje
    («not allowed by the profile»).
- **Mutaciones** (en una copia, `scratchpad/mut-cref`):

  | Mutación | Resultado |
  |---|---|
  | M1: sin hijos desenrollados | 6 subtests fallan |
  | M2: cota un salto antes | 1 falla (k0) |
  | M3: cota 1e6 | equivalente con estos fixtures |
  | M3b: sin cota | se detecta por timeout |
  | M4: no sigue cadenas | falla por desbordamiento de pila |
  | M4b: un solo salto | 4 fallan |
  | M5: el destino nunca resuelve | 8 fallan |
  | M6: no se quitan las desconocidas | falla `TestContentReferencePrimitivesProfiles` |
- **`CHANGELOG.md`:** un perfil de restricción que agrega elementos recibe ahora un error de propiedad desconocida, y no
  se valida su contenido.
- **`make check`:** en verde (`v10/make-check-step6.txt`). Fin del paso 6.

## 22. Paso 7 (24-12-2026): validación

Evidencia en `evidence/2026-12-10-ele1-unknown-only/v10/`.

### 22.1 Las 86 de §15.2 (condición 2 de §19), con el mismo `cmp.py`

Se compilaron las CLI de `130aabf6` y del candidato y se corrieron sobre `probes*/in` en las tres versiones. Main
reproduce las 134 de `v7/cmp-main-130aabf6.txt`.
- **El candidato deja 27:** ninguna nueva respecto de main y ninguna fuera de las 86. Se resolvieron 59 de las 86.
- **Las 27 que quedan:**
  - **9 de `Primitive_ValueExt`:** `primitive-unknown`, `primitive-array-unknown` y `unknown-shadow-null`, en las tres
    versiones. Su `ele-1` ya coincide con HL7, y falta el `Primitive_ValueExt`: es el residuo declarado, y el incremento
    siguiente.
  - **18 de notación, sin diferencia real:** `bundle`, `bundle-invalid`, `contained-invalid`, `parameters-invalid`,
    `js_d3` y `js_e1` en las tres versiones. Los `ele-1` son los mismos; `cmp.py` no normaliza `/*Patient/null*/` ni
    `.ofType(X)`, y `hl7diff/location.go` sí.

### 22.2 Las 158 del manifiesto, medidas

Antes, `TestEle1UnknownOnlyClosingCount` calculaba las resueltas como «main menos los residuos declarados». Ahora cuenta
sobre la salida real del candidato, y falla si una fila distinta de HL7 no tiene residuo declarado.
- **Resultado:** main 158 filas, candidato 3, resueltas 155. Las 3 son el residuo de índice `name[43]`.

### 22.3 `probes-codex-r3/profile.json`, recuperado

Se descartaba porque el perfil `p-code` parecía faltar en la evidencia. No faltaba:
- la entrada es idéntica a `in-profiled/profile.json` del manifiesto de #238;
- HL7 7.0.8 la midió en las tres versiones con `pkg-<versión>`, que incluye `p-code`.

Cambios:
- `gen_hl7.py` toma esas salidas y copia el paquete a `testdata/ele1_unknown_only/ig-r3/<versión>/`;
- `eoValidator` lo carga para `probes-codex-r3`;
- la cobertura pasa a 2 + 3;
- `main-baseline.json` se regeneró en una copia de `130aabf6`: las 365 filas anteriores quedaron idénticas, y se
  agregaron 3.

En main y en el candidato, esa entrada da lo mismo que HL7: 3 descartes y el error de tipo de `p-code`, sin delta.

### 22.4 `compare-baseline BASE=130aabf6` (`compare-baseline.txt`, 1576 s con la batería de mutaciones en paralelo; RSS 671 MB)

- **Idénticos:** 55 de 62 grupos, incluidos los ejemplos core de R4, R4B y R5 y los IG.
- **Los 7 que cambian:** `json-shape-probes`, `binding-probes`, `held-resource-probes`, `empty-array-probes` (R4, R4B y
  R5) y `resource-element-probes`.
- **Delta exacto** (`compare-baseline-delta.txt`): las CLI de main y del candidato sobre los archivos de esos grupos, con
  sus versiones y paquetes.
  - **Solo se agregan `ele-1`: 23 errores (11 + 2 + 1 + 2 + 4 + 2 + 1).** No se va ningún issue y no cambia nada más; el
    resto de las líneas distintas del informe de `same` son reordenamientos.
  - Ejemplos: `js_a7`, `js_b1`, `js_b7`, `js_b9`, `js_c2`, `js_d2`, `js_d3`, `js_e1` y `js_e2`; `bn_cc_empty` y
    `bn_cc_text_misshapen`; `hr_z5`; `ea_f07` y `ea_f08`; `re_02`.

### 22.5 `hl7diff run` contra HL7 7.0.8 en los 7 grupos (`hl7run-changed-groups.txt`, 926 s)

- **Resultado:** PASS en los 7, con 0 hallazgos.
- **«Unexplained errors removed»:** 11, 2, 1, 2, 4, 2 y 1, los mismos 23 de §22.4. HL7 da cada uno de esos `ele-1`.
- **Declaradas:** las divergencias declaradas de antes no cambian (8 en `held-resource`; 4, 4 y 2 en `empty-array`).

### 22.6 Mutaciones (`scratchpad/mut-ele1`, Sonnet; tabla en `scratchpad/mut-ele1-results.md`)

Se probaron las 21 de §5, §11, §15.8, §16, §17 y §19.1, con las variantes 15a/15b y 21a/21b/21c. Las primeras 6 de la
opción 1 están en §21.

| Mutación | Lo detecta |
|---|---|
| 1, 2, 3, 5, 6 y 11 | `TestNormalizeRemovesUnknownProperties` |
| 4 | `TestNormalizeLegacyContentMethods` |
| 7 y 12 | `TestNormalizeUnknownRollsBackWhenTheTwinCannotBeEncoded` |
| 8 | `TestNormalizeLegacyContentMethodsWithUnknowns` |
| 9 | `TestNoEditsDoNotRestoreTheContentJudgedFilter` |
| 13 | `TestNormalizeLostResourceIsPublishedOnlyWhenTheEditsApply` |
| 14 | `TestValidateUnknownElement` |
| 15a y 15b | `TestNormalizeUnknownUnderRepeatedPrimitiveShadow` |
| 16 | `TestValidateOptionsContentJudgedFiltersEle1` |
| 17 | `TestNormalizeUnknownResolvesWithTheRegistryOfTheRelease` |
| 18 (protección sin snapshot solo en la raíz) | `TestNormalizeWithoutSnapshotNestedLevel` |
| 19 | `TestNormalizeKeepsResourceTypeInAResourcePosition` |
| 20, 21a, 21b y 21c | `TestEle1UnknownOnlyManifest` |

- **Resultado: 22 detectadas de 23; la 10 se creyó equivalente, y no lo es (corrección en §23.10).**
- **La 10** (recorrer como elemento un objeto sin `resourceType` en la posición de un recurso, `tree.go:488`):
  - El subagente la dio por detectada con `TestIdentifierSystemAbsoluteIsInAFamilyWithHL7`, pero era una falsa detección:
    la copia excluyó `internal/tools/hl7diff`, y ese test falla en la copia de todos modos. Lo verifiqué.
  - **Es equivalente para `ele-1`.** En R4, R4B y R5, `Resource` declara `ele-1` solo en sus hijos, y ni `contained` ni
    `Bundle.entry.resource` la declaran. Recorrer `{}` como `Resource` no evalúa nada, y con Normalize, ADR-005 reemplaza
    antes el recurso roto.
  - Se agregó igual `pkg/constraint/empty_resource_position_test.go`, que fija lo que mide HL7 en `js_e3` y `js_e4`: sin
    `ele-1` en `contained[0]` ni en `entry[0].resource`, en las tres versiones, llamando a la fase sin Normalize.

### 22.7 Costo

- **`bench-compare BASE=130aabf6`** (`bench-compare.txt`, carpeta `evidence/2026-12-24-0850-bench-compare-130aabf6cf99/`):
  ningún benchmark cambia de forma significativa en tiempo; todos marcan «~». El geomean (+6,5 %) es varianza alta, con
  la máquina compartida. En memoria, B/op +0,01 % y allocs −0,02 %.
- **Carga de muchas desconocidas** (`BenchmarkValidateManyUnknowns`, nuevo: 3·n desconocidas, n = 10 y 100; intercalado
  10 × 2 contra `130aabf6`, `bench-many-unknowns.txt`):

  | Medida | Cambio |
  |---|---|
  | Tiempo | sin cambio significativo (p = 0,12 y 0,25) |
  | B/op | +7,2 % y +6,8 % |
  | allocs | −0,6 % y −1,6 % |

  - **De dónde sale el 7 %** (perfil de memoria): en `Normalize`, el índice del gemelo exacto que arma `edits.apply` para
    editarlo (`exactjson.Index.Of`/`pairAll`) y `settleUnknowns`. La fase de invariantes asigna menos, porque recorre
    menos.
  - **Por qué se acepta:** el índice es el diseño atómico de #238 (primero el gemelo) y se arma solo cuando hay
    ediciones. Se acepta como costo medido.

### 22.8 Cierre del paso

`make check` en verde (`make-check-step7.txt`). Archivos nuevos del paso:
- `pkg/constraint/empty_resource_position_test.go`;
- `pkg/validator/unknown_properties_bench_test.go`;
- `testdata/ele1_unknown_only/ig-r3/`;
- `TestEle1UnknownOnlyClosingCount`, que ahora mide.

## 23. Paso 8, ronda 1 de code review (Codex, 24-12-2026): no converge, con 3 altas, 4 medias y 2 bajas

Copia `scratchpad/cr1`, con binarios de test. Cada hallazgo se verificó así:

1. **Alta, aceptada: una `contentReference` que la fase estructural no resuelve hace que se quiten hijos definidos.**
   - **Qué pasa:** `validateComplexElement` sigue un solo salto y busca en el índice actual (`structural.go:~725`).
   - **Verificado con `Normalize` sobre `cref-chain`:** se quitan `chainA.flag` (cadena), `chainOut.flag` y
     `viaModel[0].value` (`url#id` a otra definición), `viaSlice[0].flag` (destino que es un slice) y `missingRef.flag`
     (hijo propio con el destino no cargado). Sobreviven solo `ownFirst` y `midA`.
   - **Origen:** en main ya se informaban como desconocidos, un issue de más (`chainA.flag` con cref-profile, §21). Ahora,
     además, se borran, y se pierde el error de primitivo.
   - **Corrección:** la fase estructural resuelve la `contentReference` como `registry.ChildrenOf` y
     `primitive.validateContentReference`:
     - en cada salto, primero los hijos propios desenrollados;
     - `ContentReferenceTarget` para `#id`, `url#id` y slices;
     - cadenas hasta `MaxContentReferenceHops`.
     
     Lo que no resuelve (destino no cargado sin hijos propios, o un ciclo) no se juzga: no se informa ni se quita.
2. **Alta, aceptada: el índice de elementos se guarda en caché por URL, y la guarda del snapshot puede mirar uno viejo.**
   - **Verificado:** un SD sin snapshot deja en caché un índice vacío. Cuando después tiene snapshot en el mismo puntero
     (como hace `EnsureSnapshot`), `Normalize` quita `gender`, que es conocido.
   - **Corrección:** solo se guarda en caché un índice armado desde un snapshot, y un índice del caché que es de otra
     definición (otro puntero con la misma URL) no se usa.
3. **Alta, rechazada: perfiles de tipo anidados.**
   - La fase estructural juzga qué es desconocido con el tipo base (`GetByType`, que en el núcleo siempre tiene snapshot),
     no con el perfil del tipo. HL7 hace lo mismo: rechaza `chainA` aunque cref-profile lo declare
     (`v10/cref-profile/hl7-chain.json`).
   - Un perfil no puede agregar elementos (profiling.html), así que una propiedad desconocida para la base también lo es
     para cualquier perfil válido. Quitarla contra la base es lo que hace HL7, y que el perfil no tenga snapshot no cambia
     qué es desconocido.
   - **Se precisa §19.1:** la protección vale para la definición con la que se juzga (raíz, tipo de dato, recurso
     contenido o de una entrada).
4. **Media, aceptada: las citas de `invalid_resource_test.go` son de HL7 7.0.4.**
   - **Medido en 7.0.8** (`v10/humanname-708/`, R4, R4B y R5): `c-ref-HumanName` y `b-ref-HumanName` dan lo mismo que la
     grabación de 7.0.4 (`Unrecognized property 'name'`, `ele-1` en el objeto, `BadTargetType`).
   - Se cita 7.0.8, y el comentario deja de hablar del «multiconjunto completo»: se comparan las familias de `irCompared`.
     El `Unknown element 'resourceType'` de gofhir frente al `name` de HL7 queda fuera de esas familias, como diferencia
     previa.
5. **Media, aceptada: la tupla del manifiesto no lleva la clave literal de la desconocida (§16.5).**
   - Se agrega la clave a las tuplas de `STRUCTURE_UNKNOWN_ELEMENT`, y la línea base se regenera en main.
   - La mutación 14 (informar la clave de un hermano) tiene que hacer fallar el manifiesto.
6. **Media, aceptada: faltaba registrar el barrido con el flag en el candidato.**
   - **Resultado:** `TOTAL differences 0` (`v10/choice-key-sweep-candidate.txt`).
   - En main eran 146: los 145 `dom-3` y una diferencia previa distinta, que el candidato también resuelve.
7. **Media, aceptada: el caso del perfil inválido admite issues de más.**
   - Ahora se exige exactamente un error de desconocida en `Observation.chainA` y ningún issue debajo de
     `Observation.chainA`.
8. **Baja, aceptada: la cobertura no exige las 6 filas de `probes-r1-extra`.**
9. **Baja, rechazada: el conteo de `ele-1` de R4B en `empty_array_metamorphic`.**
   - El test es metamórfico, entre la entrada escrita y la omitida. El número exacto por versión lo fija el gate de
     `hl7diff` contra HL7 7.0.8 en `empty-array-probes-r4b` (PASS, §22.5).

**Confirmado por Codex:**
- los oráculos del grupo A;
- las 368 filas del manifiesto, reproducidas desde las grabaciones;
- la cuenta 158 → 3;
- que conservar y deprecar `ValidateOptions.ContentJudged` es correcto;
- la atomicidad de `apply`.

10. **La mutación 10 no era equivalente (corrige §22.6).**
    - Con `{"meta":{}}` en la posición de un recurso, la mutación da `ele-1` en `contained[0].meta`.
    - **HL7 7.0.8 no lo da**, en R4, R4B y R5 (`v10/resource-position/`), y el candidato tampoco. HL7 informa la falta de
      `resourceType` y no lee el objeto.
    - Se agregaron los dos casos (`contained` y `Bundle.entry.resource`) a `TestEmptyResourcePositionHasNoEle1`, y ahora la
      detectan en las tres versiones.

### 23.11 Corrección y verificación antes de la ronda 2

**Corrección** (Sonnet, tests primero):
- **Alta 1:** `validateContentReference` y `resolveContentTarget` en `structural.go`, con el patrón de `pkg/primitive`. El
  test nuevo `content_reference_unknown_test.go` (17 casos) fallaba en 14 antes de la corrección.
- **Alta 2:** `getOrBuildIndex` guarda en caché solo un índice armado desde un snapshot, y solo lo usa si `idx.sd == sd`.
  Test nuevo `index_cache_test.go`, que fallaba antes.
- **Media 4:** cita de 7.0.8.
- **Media 5:** la clave literal entra en las tuplas de desconocida. `main-baseline.json` se regeneró en main: 368 filas,
  2815 tuplas, y solo cambiaron las 213 de desconocida, que ahora llevan su clave. Con la mutación de clave, el manifiesto
  falla (183 FAIL).
- **Media 7 y baja 8:** las aserciones más estrictas.

**Verificación:**
- **`make check`:** en verde (`v10/make-check-cr1.txt`).
- **`compare-baseline BASE=130aabf6`** (`v10/compare-baseline-cr1.txt`, 158 s): idéntico línea por línea al de §22.4.
  Resolver la `contentReference` no cambia ninguna salida del corpus.
- **Mutaciones completas** (`v10/mutations-before-r2.md`): 32 detectadas de 33, es decir, las 23 de §22.6 más N1–N7. Cada
  test que detecta pasa sin la mutación.
  - **N7a, equivalente:** un segundo informe idéntico de la desconocida que se quita no sale, porque `publish` copia solo
    el issue anotado.
  - **Su variante N7c**, que duplica toda desconocida, la detectan cuatro tests (vuelta atrás y validador).

**Encargo de la ronda 2** (24-12):
- el delta desde la ronda 1, más el diff completo;
- la lista de hallazgos de la ronda 1 con su resolución;
- revisar expresamente los dos rechazos: la alta 3 (perfiles de tipo) y la baja 9, con su evidencia (§23.3 y §23.9), e
  impugnarlos si la evidencia no se sostiene.

Si Codex mantiene la alta 3, se lleva al usuario como desacuerdo, sin resolverlo aquí. Para el commit, los archivos se
agregan por nombre: ni los binarios `hl7diff` ni la evidencia de otros planes.

### 23.12 Ronda 2 de code review (Codex, 24-12-2026): no converge

Codex cierra la alta 3 (acepta el rechazo), y también las medias 4–7 y la baja 8. Deja abiertas la alta 1 y la alta 2 de la
ronda 1, y la baja 9. Cada hallazgo se verificó con sondas en la copia `scratchpad/verify-cr2`.

1. **Alta, confirmada: no se miran los hijos propios del destino final.**
   - Con `viaRoot → #CrefChain`, `{"viaRoot":{"zz":1}}` no da ningún issue. Main daba `CrefChain.viaRoot.zz`.
   - **Corrección:** en cada nodo, también en el último, se miran primero los hijos propios, después la referencia y al
     final el tipo.
2. **Alta, confirmada: un destino que es un slice se juzga con la entrada de un slice hermano.**
   - Con `two:one.detail` Quantity y `two:second.detail` HumanName, `viaSecond → #two:second` da `given` como desconocida y
     la quita.
   - Solo ocurre en especializaciones cuyos slices tienen hijos que la base no tiene. En un perfil de restricción, la base
     ya trae todos los hijos.
   - **Corrección:** a un destino que es un slice, o que está dentro de uno, se le arma un índice de su subárbol.
3. **Alta, confirmada: un destino no resuelto queda en caché.**
   - Con un mismo validador, `late` sigue sin resolverse después de `EnsureSnapshot` del perfil al que apunta.
   - **Corrección:** solo se guardan en caché los destinos resueltos. Se mide el costo de recalcular los que no resuelven.
4. **Alta, confirmada con `go test -race`: lectura de `sd.Snapshot` en carrera con `EnsureSnapshot`.**
   - La carrera está entre `structural.go:126` (`removesUnknown`) y `registry/snapshot.go:163`.
   - La misma sonda en main no da ninguna carrera: es la lectura nueva.
   - **Corrección:** el índice registra el snapshot que se leyó, una sola vez, al armarse. El caché y `removesUnknown` usan
     ese dato.
5. **Bajas, aceptadas:**
   - el conteo exacto de R4B, tomado de la grabación de HL7 (reabre la baja 9);
   - `t.TempDir` dentro de `sync.Once`;
   - la equivalencia de N7a vale solo para `Validate`, así que se agrega una aserción por `ValidateData`.

**Salida si la ronda 3 no converge** (los altos 1–3 vienen de resolver la `contentReference`): separar esa resolución en otro
incremento, y que bajo una `contentReference` no se quite nada, solo se informe como en main. compare-baseline (§23.11) mostró
que la resolución no cambia ninguna salida del corpus.

### 23.13 Corrección de la ronda 2 y verificación antes de la ronda 3

**Correcciones** (Sonnet, con tests primero; cada test falló antes del cambio):
1. **Hijos propios en cada nodo.** En `validateContentReference`, cada nodo, el último incluido, se juzga en este orden: hijos
   propios, después la referencia, después el tipo.
2. **Índice por subárbol.** Un destino que es un slice, o que está dentro de uno, se juzga con un índice armado solo con su
   subárbol. Los casos nuevos cubren `viaSecond` (un slice) y `viaSub` (dentro de un slice). Este último lo agregué después
   de que la mutación R2a sobreviviera.
3. **Solo se guardan los destinos resueltos.** El benchmark `BenchmarkNormalizeDanglingMany` (n=1000) da 577 µs sin guardar
   los fallos, contra 492 µs guardándolos: +17 % en ese caso extremo.
4. **Snapshot leído una vez.** El índice lee el snapshot una sola vez, con `StructureDefinition.CurrentSnapshot()`. Es un
   accesor nuevo y exportado de `pkg/registry` (compatible), que lo lee bajo el lock con que `EnsureSnapshot` lo publica.
   - La lectura directa de `sd.Snapshot` ya existía en main. La corrección la deja más frecuente, porque ya no se guarda el
     índice sin snapshot.
   - El test concurrente corre completo con `-race` y pasa en 5 de 5 corridas, sin el `Skip` que había propuesto el
     subagente.
5. **Bajas:**
   - `crefRegistry` ya no usa `t.TempDir` dentro de `sync.Once`;
   - hay una aserción por `ValidateData`, que detecta N7a;
   - el conteo exacto de `ele-1` en los controles f07 y f08 (1, 2 y 1 en R4, R4B y R5) está medido en HL7 7.0.8
     (`v10/empty-array-omit/`). Pasa en el candidato y falla en main (12 fallos).

**Verificación:**
- **`make check`:** en verde (`v10/make-check-cr2.txt`). La primera corrida se cortó a los 10 minutos por la carga de la
  máquina, con la batería de mutaciones en paralelo.
- **Tiempo de `pkg/validator` y `pkg/structural` sin `-race`,** corridos alternados con main: 56 s en main contra 61 s en
  el candidato. La diferencia corresponde a los tests nuevos.
- **compare-baseline contra 130aabf6** (`v10/compare-baseline-cr2.txt`): idéntico al de §23.11.
- **Mutaciones** (`v10/mutations-before-r3.md`): se detectan 41 de 43, más R2a después del caso nuevo.
  - R4a es probabilística: falla en 11 de 20 corridas.
  - R5 la detecta solo `-race`, en 5 de 5 corridas.
  - R3b es equivalente: un destino resuelto siempre tiene snapshot.

### 23.14 Ronda 3 de code review (Codex, 24-12-2026): no converge, y el incremento se detiene (tope de 3 rondas)

Codex cierra H3 y H4 de la ronda 2 (caché de fallos y carrera), las bajas de f07/f08 y de N7a, y todo lo de la ronda 1
menos H1. Deja **2 altas, confirmadas** con las mutaciones de fixture que propone, en la copia `scratchpad/verify-cr3`:

1. **Los hijos de un slice imponen hijos a un destino sin slicing.**
   - `parents` se marca por path (`structural.go:175`), así que un hijo de `amount:one` marca `CrefModel.amount` como si
     tuviera hijos propios.
   - Con `amount:one.unit`, `viaModel[0].value` se informa como desconocida y se quita.
   - **Corrección:** decidir por `ElementNode.Children` del nodo destino, no por path.
2. **Un slice o reslice sin hijos pierde los que hereda.**
   - El subárbol empieza en el destino (`structural.go:215`). `ChildrenOf` sube por `SliceOf` hasta el nodo que tiene hijos
     (`instance_children.go:214`).
   - Con `flag` declarado en `sliced` y no en `sliced:one`, `viaSlice.flag` se quita.
   - **Corrección:** subir por `SliceOf` hasta el nodo con hijos.

Las dos solo aparecen en definiciones con slicing bajo el destino de una `contentReference`, y en ningún caso del corpus
(compare-baseline idéntico).

**Bajas:**
- el test de primitive todavía llama a `t.TempDir` dentro de `sync.Once`;
- el comentario de `CurrentSnapshot` está en inglés, y la carta pide comentarios en español.

**Estado:** la PR #239 queda en borrador y el merge, detenido. La decisión es del usuario.

**Decisión del usuario (24-12-2026):** corregir las 2 altas, y autoriza una cuarta ronda de Codex fuera del tope. La
corrección decide los hijos del destino por nodo, como `registry.ChildrenOf`: los `Children` del nodo y, si no tiene, los
del primero que los tenga subiendo por `SliceOf`. El índice del destino se arma desde ese subárbol, que nunca incluye los
slices hermanos.

Antes de la ronda 4, por sugerencia de planes-44:
- un test diferencial contra `registry.ChildrenOf`, sobre combinaciones generadas de destino;
- la propiedad central: no se quita ningún hijo que `ChildrenOf` reconozca, y lo ambiguo o lo que no se resuelve no se quita;
- el CI en verde en el commit nuevo.

Si la ronda 4 no converge, no hay quinta: queda la opción B (§23.12).

### 23.15 Corrección de la ronda 3

- **Hijos por nodo:** `governingNode` toma el nodo si tiene `Children` y, si no, el primero que los tenga subiendo por
  `SliceOf`. `elementIndex.subtree` arma, y guarda en caché, el índice de ese subárbol, sin los slices hermanos.
  `walkContentReference` recorre la cadena en este orden: hijos propios, después la referencia, después el tipo. Se quitaron
  `parents`, `buildSubtreeIndex` e `inSlice`.
- **Tests:**
  - 7 filas nuevas en `content_reference_unknown_test.go` (`viaTyped`, `viaBare`, `viaReslice`); 5 fallaban antes de la
    corrección.
  - `content_reference_generated_test.go` (diferencial): 16 destinos generados × 1–3 saltos, en la misma definición y con
    `url#id`.
    - (a) Los nombres de los hijos coinciden con `registry.ChildrenOf` en las 96 combinaciones.
    - (b) Con `Normalize`, en 100 combinaciones (incluidos ciclos y destinos que no se resuelven), no se quita ningún hijo
      que `ChildrenOf` reconozca y solo se informa `zz`. Antes de la corrección fallaban 30.
- **Bajas:**
  - `loader.NewLoader(crefDir)` en el test de primitive;
  - el comentario de `CurrentSnapshot`, en español.
- **Verificación:**
  - compare-baseline contra 130aabf6: idéntico (`v10/compare-baseline-cr3.txt`).
  - `go test ./pkg/structural ./pkg/primitive ./pkg/constraint ./pkg/registry`, `-race ./pkg/structural` y
    `./pkg/validator` pasan.
  - `make check` pasa vet y lint, pero corta `pkg/validator` a los 10 minutos con `-race`, con la máquina a una carga de
    22–25 por otras sesiones. `TestEntryIndexesPerValidation`, el test en curso al cortarse, corrido alternado con
    `-race`: 25–29 s en main y 26–27 s en el candidato. El paquete aislado pasa en 536 s. La confirmación queda para el CI
    del commit nuevo.
- **Mutaciones** (`v10/mutations-before-r4.md`), sobre 53:
  - 50 detectadas: R4a solo con `-count=40`, y R5 solo con `-race` (7 de 9 corridas).
  - R3b es equivalente: un nodo resuelto implica un snapshot publicado.
  - G4a y G4b (los slices de un descendiente dentro del destino) eran un hueco. Los cubren dos filas nuevas (`viaDeep`), y
    ahora ambas se detectan: 52 de 53.
  - G6, sobre el oráculo: con un oráculo circular, la parte (a) pierde 7 de 8 defectos. Con `ChildrenOf` los detecta.

### 23.16 Costo de los tests en el CI

El CI de f5afa05b y de e16e3347 falla por tiempo: `pkg/registry` y `pkg/validator` pasan de los 10 minutos con `-race`, `-short`
y cobertura. En main ya tardaban 333 s y 353 s, y todos los paquetes corrían ~1,8 veces más lento.

**Medición local, con las banderas del CI** (`v10/testcost/summary.txt`):
- `pkg/registry`, con los mismos 182 tests en los dos árboles, tarda 260 s en main y en el candidato. La lentitud del CI es
  contención por la CPU de los tests nuevos, que corren en paralelo, no un cambio de código.
- `pkg/structural` tardaba 183 s, contra 75 s en main. Lo caro era que cada test de cref armaba su propio registro R4
  (~12 s cada uno), y que el test de vuelta atrás construía tres validadores en serie (~16 s cada uno).

**Corrección:**
- un solo registro cref por binario, clonado del R4 que `testfhir` ya carga, con las definiciones cref, late-patient y las
  generadas;
- los tests que lo modifican usan `Clone()`, que copia las definiciones sin snapshot, así que no dependen del orden ni de
  `-count`;
- `NestedLevel` usa `testfhir.Registry`;
- los tres validadores de vuelta atrás se construyen a la vez;
- primitive clona su registro compartido.

No se subió ningún timeout y no se quitó ninguna aserción.

**Resultado:**
- `pkg/structural` pasa de 183 s a 98 s, y `pkg/primitive` de 63 s a 51 s (en main, 50 s).
- `-shuffle=on` con `-race` y `-count=2` pasa con las semillas 1735084800 y 20261224.
- Las mutaciones cuyos detectores se tocaron se siguen detectando: N1–N5, R1, R2a/b, R3a, R4b, R5 (`-race`), G1–G5, G4a y
  G4b.

### 23.17 Ronda 4 (extra, autorizada por el usuario): no converge

**Cerrado por Codex:**
- las altas H1 y H2 de la ronda 3, con sus sondas (reslice de un reslice, subconjunto de hijos, `[x]`, referencia anidada,
  `url#id` a un slice de otra definición);
- las bajas de la ronda 3;
- todo lo de las rondas 1 y 2, menos la H1 de la ronda 1 (el recorrido de la `contentReference`);
- el cambio de costo de los tests: `Clone()` aísla los tests que llaman a `EnsureSnapshot`, y `-shuffle=on` con `-race` no
  muestra carreras ni dependencia del orden.

**Abiertas (informadas por Codex, sin reproducir aquí):**
1. **Alta: un destino `BackboneElement` sin hijos propios pierde los que hereda de su tipo.**
   - `validateComplexElement` busca los hijos en el path del destino. `ChildrenOf` usa la raíz del tipo
     (`instance_children.go:311`).
   - Se informan `id` y `extension` como desconocidas, con `ele-1`. Main no lo hacía.
2. **Alta: los slices de un descendiente dependen del orden en que están declarados.**
   - Gana la primera definición de cada path (`structural.go:177`).
   - Con `detail` declarado solo en los slices (Quantity en uno, HumanName en otro), `given` se quita o no según el orden.
   - Corregirlo requiere elegir el slice por su discriminador, o no quitar nada cuando la elección no está resuelta.
3. **Baja:** los subtests generados usan el `t` del test padre.

Por el acuerdo, no hay quinta ronda. Queda la opción B (§23.12), que neutraliza las dos altas porque bajo una
`contentReference` no se quita nada. La decisión es del usuario.

### 23.18 Opción B (aprobada por el usuario el 24-12-2026)

Bajo un elemento con `contentReference` todo queda idéntico a main 130aabf6. Seguir la `contentReference` entre definiciones,
en cadena y por slices queda para otro incremento.

**Cambios:**
- La rama de `contentReference` de `validateComplexElement` vuelve a la de main: un salto por `contentRefPath`.
- `validationContext.underReference` marca ese tramo. Allí `removesUnknown` es falso, y `edits.reference` anota los objetos
  del tramo (`Normalized.UnderContentReference`).
- `eleContentJudged` (`validator.go`) aplica el filtro `ContentJudged` de main solo a esos objetos, además de la vuelta atrás.
- Se quitaron `governingNode`, `subtree`, `targets`, `contentTarget`, `validateContentReference`, `walkContentReference`,
  `resolveContentTarget` y el benchmark de fallos. `CurrentSnapshot` y las reglas del caché del índice se conservan.

**Pruebas:**
- **Diferencial contra main** (`content_reference_main_test.go`): un golden de 2500 casos, generado con el mismo test en la
  copia de main. Compara ID, severidad, ubicación, orden, modelo y gemelo, en elementos del núcleo (`Questionnaire.item.item`,
  ValueSet, Parameters, Observation, Bundle, TestScript), cref-chain y cref-gen y los fixtures de la ronda 4. Antes de B
  diferían 2216 casos; con B, ninguno.
- **Las dos altas de la ronda 4** se reproducen en `TestNormalizeContentReferenceRound4`, en los dos órdenes de declaración:
  fallaban sus 5 filas en 77331455 y con B pasan.
- **Control fuera de la referencia:** conserva la conducta nueva.
- **Mutaciones:**
  - m1 (quitar bajo la referencia): el diferencial falla en 1985 casos;
  - m2 (sin el filtro de main bajo la referencia): falla en 228;
  - m3 (el filtro también fuera de la referencia): falla el control.

**Mediciones:**
- Manifiesto: 158 → 3 (155 resueltas, sin regresión).
- compare-baseline: igual a cr3.

**Borde, fuera de B:** si el valor mismo del elemento con `contentReference` está mal escrito (un arreglo donde va un objeto)
y se descarta, su dueño no queda bajo la referencia. Recibe `ele-1` como cualquier dueño de un valor descartado, que es la
conducta nueva y la de HL7 en las sondas js_*.

### 23.19 Revisión única de la opción B (Codex, sobre 274ca563): no converge

**Alta confirmada:** un `contained` repetido cuyo elemento tiene `contentReference` pierde sus desconocidas.
- **Causa:** `structural.go:612` despacha el arreglo de un path `.contained` directo a `validateContainedResources`, sin pasar por la
  marca `underReference` de la rama de `contentReference` (`structural.go:755`).
- **Sonda:** un modelo lógico `ProbeC`, con `ProbeC.r` de tipo `Resource` y el invariante `probe-1` (`abc.exists()`), y
  `ProbeC.contained` con `contentReference: #ProbeC.r`. La instancia `{"contained":[{"resourceType":"Patient","abc":1,"name":[{"given":5}]}]}`
  da:

  | | `abc` en el modelo y en el gemelo | `probe-1` | Orden de los dos informes |
  |---|---|---|---|
  | main 130aabf6 | se conserva | no falla | arreglo esperado, desconocida |
  | 274ca563 | se quita | falla en `ProbeC.contained[0]` | desconocida, arreglo esperado |

  La salida está en `scratchpad/probeB/{main,cand}.txt`.
- **Alcance:** ninguna definición del núcleo R4, R4B o R5 declara `contained` con `contentReference`. Solo lo alcanza un modelo
  propio.
- **Corrección propuesta:** en ese despacho, marcar `underReference` cuando `resolved.contentRefPath != ""`, y agregar el caso al
  diferencial.

**Baja, informada y sin verificar aquí:** `empty_array_metamorphic_test.go:482` olvida la referencia que envuelve a un recurso
anidado (`Parameters.parameter.part.resource`).

**Por la condición aprobada,** si aparecía otra alta, #239 quedaba en borrador y no se insistía. #239 queda en borrador. La decisión
es del usuario.

**Decisión (Roberto, 24-12-2026): opción (a).**
- #239 queda en borrador, sin corregir y sin otra revisión, y v2.3.0 sale desde main, sin ele-1. Se retoma después de v2.3.0.
- **Al retomar,** antes de corregir: listar todos los caminos que salen de un elemento con `contentReference` (`validateChildren`
  con arreglos y con el despacho de `.contained`, `validateComplexElement`, los recursos contenidos y los de Bundle, choices,
  `_x`, tipos de datos), para cubrirlos de una vez en el diferencial y no descubrirlos de a uno por ronda.

### 23.20 Inventario de los caminos que pasan por una `contentReference` (análisis, 25-12-2026, sin cambios de código)

**Encargo (Roberto, vía planes-44):** responder cuáles son todos los caminos del validador que pasan por una `contentReference` y
cuánto falta para que `ele-1` quede bien en todos. Solo lectura y sondas temporales fuera del repo.

**Dónde está la evidencia.** Las sondas corrieron en copias limpias del scratchpad de la sesión: `git archive` de main `4d933b04`
(entre `130aabf6` y `4d933b04` no cambió nada en `pkg/` ni en `internal/`) y de `274ca563`. Directorio
`/Volumes/dev/tmp/claude/claude-501/-Users-robertoaraneda-projects-personal-opensource-go-validator/11d0cc65-98da-4af5-bcc8-65c4743d06bd/scratchpad/ele1paths/`:
- `scripts/` (`crefs.py`, `cases.py`, `allkids.py`, `cmp.py`, `hl7cmp.py`, `probe_paths_test.go`);
- `crefs.json` y `spec-crefs.txt` (el inventario);
- `out-*.jsonl` (las salidas de gofhir);
- `hl7out/`, `hl7x/`, `hl7ctl/`, `prov/` (HL7 7.0.10).

El scratchpad no es durable: si se decide seguir, los scripts pasan al repo como tests.

#### 23.20.1 Cómo se aseguró que la lista está completa

**Desde el código.** Todo objeto que recorre `Normalize` entra por `validateElement`. Los llamados son
`normalize.go:238` y `structural.go:252, 517, 521, 691, 732, 756, 789, 811` (líneas de `274ca563`). Los contextos se crean en
`normalize.go:235` y `structural.go:245, 432, 678, 720`.
- La zona congelada empieza solo en `structural.go:755` (la rama de `contentReference` de `validateComplexElement`).
- La heredan los contextos de un recurso contenido (`:686`) y de uno que guarda un elemento (`:728`).
- Los únicos contextos con el contador en cero son la raíz (`:245`, `normalize.go:235`) y el de `markLoser` (`:432`). Este
  último no edita: `selecting` es falso.
- Por eso un objeto que cuelga de una referencia solo escapa de la zona si llega a él una rama que se decide **antes** de
  `validateComplexElement`. La única es el despacho de `.contained` de `validateChildren` (`:611-614`).

`grep` de `contentReference|contentRefPath|underReference|ContentJudged` en `pkg/` e `internal/` (producción). Las demás fases
siguen la referencia por su cuenta, pero leen el modelo que dejó `Normalize` y no deciden qué se quita:
- `primitive.go:383-460`;
- `constraint/tree.go:221, 791`;
- `cardinality.go:292`;
- `extension/context.go:454, 539`;
- `slicematch/path.go:654`;
- `registry/instance_children.go:219`, `fhirpath_model.go:95`, `holders.go:111`;
- `walker/discover.go`, `binding/walk.go`, `reference.go`;
- `internal/tools/hl7diff/primitive.go:110`.

**Desde los packages** (los embebidos en `pkg/specs`, que son los que carga el validador): 328 elementos con `contentReference`.
- **191 en especializaciones** (R4 55, R4B 58, R5 78). `Normalize` recorre solo la definición del núcleo del recurso
  (`validator.go:716` y `:943`), así que estos son los únicos que alcanza `Validate`. Todos tienen estas propiedades:
  - son `#id` en la misma definición, sin URL;
  - el destino existe, no es un slice, no es otra referencia y tiene hijos;
  - el elemento no trae hijos desenrollados;
  - ninguno termina en `.contained`.
- **Características de los 191:**
  - en 38 el elemento no se repite;
  - en 74 hay otra referencia dentro del destino (recursión);
  - en 48 el destino tiene choices;
  - en 3 el destino guarda un recurso (`Parameters.parameter.part`, una por versión);
  - en 119 el destino no es un ancestro (p. ej. `ValueSet.compose.exclude` → `include`).
- **137 en perfiles del núcleo** (R4 32, R4B 30, R5 75). Solo los ve la fase estructural contra el perfil
  (`validator.go:977`), que informa y no edita.
  - 105 llevan URL (`http://…/Observation#Observation.referenceRange`) y su destino está en el índice del perfil.
  - **Uno apunta a un slice:** R4 `provenance-relevant-history`, `#Provenance.agent:Author`.

**Prueba de que el recorrido de un salto es exacto en el núcleo** (`allkids.py`): en cada uno de los 191 se pusieron todos los
hijos directos del destino. Main no informa ninguno como desconocido (0 de 191). El salto por `contentRefPath` de main conoce
exactamente los nombres que define la especificación en todo lo que alcanza `Validate`.

#### 23.20.2 Tabla de caminos

En «Main» y «#239»: «congela» quiere decir que no quita las desconocidas y que `ele-1` usa el filtro `ContentJudged` de main.
La columna HL7 resume lo medido con HL7 7.0.10 (§23.20.3).

| # | Camino (`274ca563`) | Lo alcanza | ¿#239 lo cubre? | Main | #239 | HL7 / especificación | Test que lo demuestra |
|---|---|---|---|---|---|---|---|
| 1 | `validateComplexElement`, rama `contentRefPath` (`structural.go:747-757`) | objeto en los 191 del núcleo y en modelos lógicos | sí | congela | igual a main (973/973) | quita la desconocida; `ele-1` en el objeto que queda sin hijos (`Questionnaire.item.item`, `ValueSet.compose.exclude`, `TestScript.test.action.assert`, …) | generador de los 191 × variantes, comparado con HL7 |
| 2 | `validateChildren` con arreglo → cada ítem → 1 (`:615-621`) | los 153 repetidos | sí | congela | igual | igual que 1 | mismo |
| 3 | `validateChildren`, despacho de `.contained` antes de 1 (`:611-614`) | ninguno del núcleo (0/328); solo un modelo propio (`ProbeC`) | **no** | conserva `abc` | quita `abc` y falla `probe-1` | sin dato de HL7 (no valida un modelo lógico); por regla, igual que fuera de la referencia | `ProbeC` en el diferencial |
| 4 | Recursión: otra referencia dentro del destino (contador, `:755`) | 74 del núcleo; profundidad 3 medida | sí | congela | igual | `ele-1` en `Questionnaire.item.item.item` con solo una desconocida (R4, R4B, R5), y `que-1` en R4 | `depth3-*` |
| 5 | Recurso que guarda el destino (`validateResourceElement`, `:697-733`; hereda el contador) | `Parameters.parameter.part.resource` | sí | congela | igual | `ele-1` en `…resource.name` con `name:[{"zz":1}]`, también en un Bundle anidado | `res-onlyunk-dt`, `res-bundle` |
| 5b | Recurso vacío o sin `resourceType` ahí: sale antes de `validateElement` y no se marca | mismo | sin efecto medido | — | igual | sin `ele-1` (no aplica a la posición de un recurso) | `res-empty`, `res-nort` |
| 6 | Recursos contenidos dentro de 5 (`validateContainedResources`, `:678-691`; hereda el contador) | mismo | sí | congela | igual | sin `ele-1` | `res-contained` |
| 7 | Sombra `_x` (`validateShadowContent`, `:509-524`, mismo contexto) | destinos con primitivos | sí | congela | igual | sin `ele-1` (la sombra conserva `extension` o el valor) | `shadow-*` |
| 8 | Choice: resolución (`:556-590`) y descarte (`discardLosingVariants`, `:384-419`; `markLoser`, `:432`, sin edición) | 48 destinos con choices | sí | congela | igual | `ele-1` en `initial` con solo una desconocida | `choice-*` |
| 9 | Ediciones de forma bajo la referencia (`checkShape`, `shape.go:80-146`: drop, wrap, replace, empty) | todos | sí (el objeto envuelto vuelve a 1) | como main | igual | — | variantes del diferencial |
| 10 | El valor mismo del elemento con referencia mal escrito (arreglo donde no se repite, primitivo) | 38 no repetidos | borde fuera de B (§23.18) | se quita | igual; el dueño queda fuera de la zona | como cualquier valor mal escrito | diferencial |
| 11 | Referencia no exacta: a otra definición, a un slice, en cadena, destino con tipo sin todos sus hijos, elemento con hijos propios | 0 en el núcleo; modelos lógicos (`cref-chain`, `cref-gen*`, `cref-r4*`) | sí (congela) | congela, con desconocidas falsas | igual | seguir la referencia (`ElementDefinition.contentReference`); main ya informa de más | diferencial lógico |
| 12 | Fase estructural contra el perfil (`ValidateDataSkipping`, `validator.go:977`; mismo salto, sin edición) | 137 de perfiles | n/a (no edita) | R4 `provenance-relevant-history`: «Unknown element 'who'» falso en `Provenance.entity.agent.who` | igual | HL7 7.0.10 no lo da | `prov/` (defecto previo, fuera de ele-1) |
| 13 | Filtro de `ele-1` (`validator.go:1059-1069`, `normalize.go:427`, `constraint.go:72`) | todo lo marcado | sí | filtro en todo el recurso | filtro solo en la zona | `ele-1` sobre el modelo, sin filtro | — |
| 14 | Oráculo del test `empty_array_metamorphic_test.go:482` | recurso anidado dentro de una referencia | — | — | olvida la referencia que lo envuelve (baja, solo test) | — | — |

#### 23.20.3 Lo medido

**Bajo la referencia #239 es idéntico a main en todas las fases.** Con `Validate`, 973 casos: los 191 del núcleo por 5
variantes (`{"zz":1}`, `{}`, `{"zz":{"yy":1}}`, `{"id":"a","zz":1}` y una extensión con una desconocida), más 6 de recursos
anidados en `Parameters.parameter.part`. El informe y el gemelo de `Normalize` son iguales en los 973; más 21 de choices,
sombras y profundidad 3. La sonda es sensible: la mutante que no congela da 776 diferencias.

**Contra HL7 7.0.10** (129 casos en R4, R4B y R5: 6 caminos × variantes, más los 21). Se compararon las invariantes de
severidad error, por clave y ubicación sin índices:

| | Coinciden con HL7 |
|---|---|
| main `4d933b04` | 40 / 129 |
| #239 (`274ca563`) | 40 / 129 |
| sin congelar (m2: no quita nada de la zona y sin filtro) | 125 / 129 |
| prototipo de un solo punto (abajo) | 125 / 129 |

- **Las 4 que no coinciden** son `bdl-15` y `dom-3` en recursos anidados en `Parameters`. Main las da igual: no vienen de la
  referencia.
- **Controles fuera de la referencia** (`hl7ctl/`): con un objeto vacío y con uno que solo trae una desconocida, #239 ya da
  `ele-1` como HL7 en las tres versiones.
- **Detalle de R4B:** bajo una referencia, HL7 da `ele-1` dos veces en R4B. m2 también.

**Prototipo de «un solo punto»** (solo en la copia del scratchpad: `structural.go.singlepoint2`).
- **Regla.** En la rama de `contentReference` se sigue la referencia sin congelar si se cumple todo esto:
  - es `#id` (o la URL de la misma definición);
  - `id` no nombra un slice;
  - el destino está en el índice con `ID == Path` y no es otra referencia;
  - el destino no tiene tipo, o es `BackboneElement` o `Element` (los mismos que ya distingue `validateComplexElement`);
  - el destino tiene hijos;
  - el elemento no trae hijos propios.
- Si no, congela como B. El despacho de `.contained` también congela cuando la referencia no es exacta.
- **Resultados:**
  - núcleo: idéntico a m2 (973/973 y 21/21), es decir, 125/129 con HL7;
  - `ProbeC`: idéntico a main;
  - diferencial de 2500 casos: cambian 173. De ellos, 94 son del núcleo (lo buscado) y 79 son de modelos lógicos cuyo
    destino cumple la regla (`chainB`, `viaDeep`, `viaRoot`, `hop1_bb*`, `viaMember`);
  - en esos 79 solo se quitan claves que main ya informa como desconocidas, con el mismo índice por ruta que fuera de una
    referencia;
  - los demás casos lógicos (2301 de 2380) quedan como main.
- **Las dos guardas que se agregaron después de la primera versión** (cambiaba 218) vienen de casos de las rondas anteriores:
  - `ownFirst`: el elemento trae hijos propios;
  - `viaTyped`: el destino es un `Quantity` con solo algunos hijos.

#### 23.20.4 Opciones

| Opción | Qué es | Costo | Riesgo | Resultado contra HL7 en lo que alcanza `Validate` |
|---|---|---|---|---|
| A. Completar #239 (B) | Marcar `underReference` en el despacho de `.contained` (camino 3), `ProbeC` en el diferencial y corregir el oráculo del camino 14 | ~10 líneas y 1 caso; una revisión acotada | bajo | 40/129: los 191 elementos del núcleo siguen sin `ele-1` ni quitar desconocidas bajo la referencia; queda una limitación conocida, contra el principio de no documentar limitaciones |
| B. Rehacer con un solo punto | La regla del prototipo; el resto de B queda como respaldo para lo no exacto | ~40 líneas en `structural.go`. Tests: (1) el generador de los 191 × variantes con esperados de HL7 guardados en el repo; (2) el diferencial lógico, que se queda contra main salvo los casos exactos, con un oráculo metamórfico (el mismo destino escrito como backbone en línea debe dar lo mismo); (3) mutaciones: congelar todo, seguir todo, sin la marca de `.contained` y cada guarda quitada. Hasta 3 rondas de Codex | medio-bajo: el código nuevo es solo la regla, y sobre lo que no es exacto es main | 125/129; las 4 restantes, previas y ajenas |
| C. Limitación conocida | Dejar #239 como está (con el camino 3 abierto) o cerrarla | nulo | #239 rompe su propio contrato en el camino 3 | 40/129 y el defecto de `ProbeC` |

**Recomendación: B.** Es la única que deja `ele-1` como HL7 en todo lo que alcanza `Validate`. Las 191 referencias del núcleo
cumplen la regla, y el salto de main es exacto en todas (0 de 191 desconocidas falsas). Lo que hizo fracasar las rondas 1 a 4
(slices, cadenas, destinos con tipo, hijos propios, referencias a otra definición) queda congelado como main, sin código nuevo
que lo recorra.

**Hallazgos fuera de ele-1, para registrar:**
1. **R4 `provenance-relevant-history`:** la fase del perfil da «Unknown element 'who'» falso en `Provenance.entity.agent`
   (`contentReference` a un slice). HL7 no lo da. Está en main y en #239.
2. **`bdl-15` y `dom-3`** en recursos anidados en `Parameters`: gofhir los da y HL7 no. Están en main; hay que clasificarlos.

**Medición completa contra HL7 (25-12, después del resumen a planes-44).** Los 973 casos del generador se corrieron en HL7
7.0.10, en tres corridas de 8 a 9 s cada una (`hl7all/`):
- main y #239: 196/973;
- prototipo: 959/973.

Las 14 restantes son diferencias ya clasificadas:
- `bdl-15` en R4 y R4B (12): errata deliberada de `registry/errata.go`. HL7 da la misma regla de la prosa con otro mensaje
  («Except for transactions and batches, each entry in a Bundle must have a fullUrl»).
- `dom-3` de un contenido roto (2): diferencia deliberada del incremento 2c.

## 24. Plan v11: «un solo punto» (paso 2, 25-12-2026; el usuario pidió continuar)

**Base.** La rama `fix/ele1-unknown-only` en `274ca563` (opción B). La maquinaria de B (`underReference`, `edits.reference`,
`UnderContentReference`, `eleContentJudged`) se queda como respaldo para lo que no es exacto.

### 24.1 Alcance

- **Regla única.** En la rama de `contentReference` de `validateComplexElement`, la referencia se sigue sin congelar si es exacta.
  Exacta quiere decir que cumple todo esto, leído del índice de la definición que se recorre:
  1. `#id`, o `url#id` con la URL de esa misma definición;
  2. `id` no nombra un slice (sin `:`);
  3. el índice tiene un elemento con `ID == Path == id`, y ese elemento no tiene `contentReference` (no es una cadena);
  4. el destino define sus hijos en línea: sin tipo, o con los tipos que `validateComplexElement` ya recorre en línea (los
     mismos dos códigos que hoy usa en `structural.go:787`; se comparte la función, sin una lista nueva);
  5. el destino tiene hijos en el índice;
  6. el elemento con la referencia no trae hijos propios en el índice.
- **Si no es exacta,** se congela como en B: no se quita nada y `ele-1` usa el filtro de main.
- **Despacho de `.contained`** (`validateChildren`, `:611-614`): si el elemento tiene una referencia no exacta, el contador
  `underReference` envuelve el despacho (camino 3 de §23.20).
- **Costo de la regla:**
  - «tiene hijos» (5 y 6) se calcula una vez al armar el índice, con un conjunto de rutas padre en `elementIndex.add`, y no
    recorriendo el índice por objeto;
  - el resultado de la regla se guarda en el índice por elemento.
- **Oráculo del test** `empty_array_metamorphic_test.go:482`: que no olvide la referencia que envuelve a un recurso anidado
  (camino 14).
- **Fuera de alcance:**
  - seguir una referencia no exacta (otra definición, slice, cadena, tipo, hijos propios), que queda como main;
  - el «Unknown element 'who'» falso del perfil R4 `provenance-relevant-history` (§23.20, hallazgo 1), que va a otro incremento;
  - `Primitive_ValueExt`.

### 24.2 Criterio de salida

1. **Núcleo contra HL7.** El generador de las referencias del núcleo (191 en R4, R4B y R5, leídas del registro y no de una
   lista) da, con las variantes de §23.20.3 más las 21 de choices, sombras y profundidad, las mismas invariantes de severidad
   error que HL7 7.0.10 (clave y ubicación sin índices).
   - Se excluyen solo las diferencias ya clasificadas: `bdl-15` de la errata y `dom-3` del 2c.
   - Los esperados de HL7 se guardan en el repo y no se generan con gofhir.
2. **Modelos lógicos.**
   - Los casos de referencia no exacta, iguales a main: el golden de `content_reference_main`, recortado a esos casos.
   - Los de referencia exacta, iguales a su gemelo metamórfico: la misma definición con los hijos del destino escritos en
     línea bajo el elemento y sin la referencia. Misma instancia, mismos informes salvo la ruta de la definición, mismo modelo
     y mismo gemelo.
3. **`ProbeC`** igual a main.
4. **Sin regresión:**
   - el control fuera de la referencia;
   - compare-baseline contra `4d933b04`, sin grupos nuevos;
   - hl7diff de los grupos que cambian, con PASS contra HL7.
5. **Costo de los tests nuevos** medido con las banderas del CI, sin pasar el presupuesto de §23.16.
6. **`make check`** en verde.

### 24.3 Tests (paso 5, antes del código)

- `TestContentReferenceCoreMatchesHL7`: el generador y los esperados de HL7 en `testdata/content_reference_hl7/` (salidas
  reducidas de las corridas de §23.20).
  - Los esperados se regeneran con un target aparte del Makefile, porque usa Java.
  - Con las exclusiones aplicadas, falla en 773 de 973 contra `274ca563` y contra main, y en 0 con el prototipo (medido).
- `TestContentReferenceExactMatchesInline`: el oráculo metamórfico de los modelos lógicos.
- `TestContentReferenceIdenticalToMain`: se recorta a lo no exacto, y suma `ProbeC`.
- Cada guarda de la regla tiene un fixture que la ejercita. Ya existen: `viaModel` (otra definición), `viaSlice`, la cadena,
  `viaTyped`, el destino sin hijos de la ronda 4 y `ownFirst`. Falta uno para la URL de la misma definición.

### 24.4 Mutaciones (paso 7, antes del review)

| Mutación | Debe fallar |
|---|---|
| congelar todo (B) | núcleo contra HL7 |
| seguir todo (m2) | lógicos no exactos contra main |
| sin el contador en `.contained` | `ProbeC` |
| quitar la guarda 1, 2, 3, 4, 5 o 6 (una por mutante) | su fixture |
| quitar el filtro bajo la referencia | lógicos no exactos |
| `exact` siempre falso solo en recursión (profundidad ≥ 2) | `depth3-*` contra HL7 |

### 24.5 Excepciones a la regla 5 y dependencias

- **Regla 5:** ninguna nueva. Los dos códigos de tipo en línea ya están en `validateComplexElement`, y la regla reusa esa
  función.
- **Dependencias:** ninguna.

### 24.6 Riesgo

- **Superficie:** la única conducta nueva es la de los destinos exactos. En el núcleo son las 191, y el salto de main es exacto
  en todas: 0 desconocidas falsas con todos los hijos del destino (`allkids`).
- **Si la regla se equivoca hacia «exacta»,** el peor caso es quitar una clave que main ya informa como desconocida. Lo
  detecta el oráculo metamórfico.
- **Si se equivoca hacia «no exacta»,** queda como main.

### 24.7 Ronda 1 del plan v11 (Codex, 25-12-2026): no converge, con 2 altas, 3 medias y 1 baja, verificadas

Codex leyó el plan, el código de `274ca563` y las salidas archivadas. No corrió tests. El agregado de planes-44 (atacar lo que el
generador no produce) no le llegó a tiempo: va en la ronda 2. Cada hallazgo se verificó aquí con sondas en el scratchpad
(`ele1paths/f2*`, `sweep-*`).

1. **Alta, confirmada, y no es solo de la referencia: un descendiente con slices de tipos distintos.**
   - **Caso:** en `cref-r4a-qp`, `member.detail` es `Quantity` en un slice y `HumanName` en otro. El índice por ruta guarda la
     primera definición. Con `{"kind":"person","detail":{"given":["Ada"]}}`, `given` sale como desconocida.
   - **main:** la informa y la conserva.
   - **#239:** la quita fuera de la referencia (`member`).
   - **Prototipo:** la quita también bajo la referencia (`viaMember`). En el orden PQ, nada se quita.
   - **Alcance:** solo definiciones propias por el API de `Normalize`. Ninguna especialización del núcleo tiene slices.
2. **Alta, confirmada, alcanza a `Validate` en el núcleo y no es solo de la referencia: `_id` y `_url`.**
   - **Causa:** `shadowedElement` (`structural.go:484-499`) no reconoce como primitivo un tipo
     `http://hl7.org/fhirpath/System.*`, y ese es el tipo de `Resource.id`, `Element.id` y `Extension.url`.
   - **main** informa «Unknown element '_id'» en la raíz de un recurso, en un backbone y en un tipo de datos, y «'_url'» en una
     extensión, en R4, R4B y R5.
   - **HL7 7.0.10** acepta los cuatro y los lee como extensiones del `id` o del `url` (`f2/`, `f2b/`, `f2c/`).
   - **#239** quita el `_id` en la raíz y en `Parameters.parameter.resource`. El prototipo lo extiende a lo que está bajo la
     referencia.
   - **Es pérdida de datos:** la extensión desaparece del modelo.
   - **Barrido del núcleo** (`sweep.py`: 3699 objetos, uno por elemento con hijos y por variante de choice, con todos los hijos y
     la sombra de cada primitivo): las únicas desconocidas falsas de main son `_id` (1071 en R4, 1126 en R4B y 1502 en R5).
     Fuera de eso, el reconocimiento de desconocidas de main es exacto en el núcleo.
3. **Media, aceptada: el comparador oculta diferencias.**
   - Compara conjuntos, quita índices y el tipo del recurso anidado, y excluye `bdl-15` y `dom-3` por clave.
   - Pasa a comparar multiconjuntos con la ruta escrita.
   - Cada excepción queda acotada por versión, fixture, ruta y cantidad.
4. **Media, aceptada: `allkids` generaba una sola variante de cada choice y `"x"` para todo.**
   - El barrido del punto 2 ya genera cada variante con su forma JSON y la sombra `_x`.
   - Pasa al test con los hijos de los destinos.
5. **Media, aceptada: el oráculo de `empty_array_metamorphic_test.go:428` exige cero `ele-1` en toda referencia.**
   - Bajo una referencia exacta, HL7 da `ele-1`.
   - Se fijan los dos esperados, exacto y congelado, con fixtures propios.
6. **Baja, aceptada:**
   - la guarda 2 la implica la 3, y su mutación es equivalente: se quita;
   - los dos códigos de tipo en línea requieren justificación según la carta §2, o derivarlos.

**Efecto en los ejemplos oficiales (pedido de planes-44):** main y el prototipo dan los mismos informes de invariantes y
desconocidas en los 10 968 ejemplos (R4 5306, R4B 2840, R5 2822). La versión no cambia ningún ejemplo oficial.

**Conclusión de la ronda.** El riesgo de #239 no está en la referencia: #239 quita todo lo que main informa como desconocido, así
que cada desconocida falsa de main se vuelve un borrado. En el núcleo hay una sola, `_id`/`_url` de los tipos `System.*`, y es un
defecto de main. Las opciones van a Roberto (§24.8).

### 24.8 Opciones para seguir (a decidir)

- **(a) Pieza previa en main: las sombras de los tipos `System.*`.**
  - El tipo FHIR del elemento sale de la extensión `structuredefinition-fhir-type` del tipo en el snapshot, sin lista nueva.
  - Su oráculo es HL7 en los cuatro casos de §24.7.2, más el barrido en las tres versiones, que debe quedar con 0 desconocidas
    falsas.
  - Después sigue ele-1 con el plan v12: v11 más la guarda «sin slices en el destino ni debajo», el comparador por
    multiconjuntos y los esperados dobles.
  - **Para el hallazgo 1 fuera de la referencia:** `removesUnknown` no quita una clave cuyo padre tenga, en el índice, más de
    una definición con tipos distintos. Afecta solo a definiciones propias.
- **(b) Todo en #239,** sin pieza previa: mezcla un defecto de main con ele-1.
- **(c) Detener ele-1** hasta tener (a) en main.

**Recomendación: (a).**

### 24.9 Qué dice la especificación de `_id` y `_url` (pedido de planes-44, 25-12-2026)

HL7 7.0.10 acepte las cuatro formas, pero eso no prueba que la especificación las permita. El texto, versión por versión:

| Elemento | R4 | R4B | R5 | Snapshot (las tres) | ¿`_x` permitido? |
|---|---|---|---|---|---|
| `Resource.id` | resource.html#id no lo restringe; aplica la regla de primitivos de json.html#primitive | igual | resource.html#id no lo restringe | tipo `System.String` (fhir-type `string` en R4, `id` en R4B y R5), **sin** `representation` | **sí** |
| `Element.id` (backbone, tipo de datos) | element.html#id: «The `id` element does not have extensions itself» | element.html#id, misma frase | types.html: misma frase; datatypes.html y extensibility.html: «Extensions are not allowed on Extension.url or on Element.id; see ElementDefinition.representation» | `representation: xmlAttr` | **no** |
| `Extension.url` | extensibility.html no lo dice | no lo dice | extensibility.html: «Extensions are not allowed on Extension.url…» | `representation: xmlAttr` | **no en R5**; en R4 y R4B se deriva de `xmlAttr`, como explica R5 |

Las citas de R4 y R4B salen de una lectura con un agente (web-fetch), y las de R5, de `curl` y `grep` sobre las páginas
(`scratchpad/spec/`). La de R5 element.html no existe: esa URL responde 300.

**Lo que hace cada versión del código (v2.3.0 = `9605fcae`, verificado en el tag):**
- **v2.3.0 y main:** dan «Unknown element» en los cuatro casos y conservan el valor en el modelo. No hay pérdida de datos
  publicada.
- **#239:** quitaría el valor en los cuatro casos.
- **HL7 7.0.10:** conserva los cuatro.
  - En `Element.id` y en `Resource.id` no da error de forma.
  - En `Extension.url` de R4 da «No extensions allowed, as the specified fixed value doesn't contain an extension».
  - Valida la extensión anidada en los cuatro.

**Consecuencia para la pieza previa (opción a):** hay que separar qué informa `Validate` de qué quita `Normalize`.
- **`Resource.id`:** `_id` es la sombra de un primitivo y se valida como tal. Hoy main tiene ahí un falso «Unknown element».
- **`Element.id` y `Extension.url`:**
  - `Validate` informa que no admiten extensiones. La regla sale de `representation: xmlAttr` del snapshot, no de una lista de
    nombres.
  - `Normalize` no lo quita en silencio. Queda a decidir si lo conserva, como HL7, o si lo quita después de informarlo.
- **Duplicados:** `gh issue list` sobre `_id`, `_url`, `shadow` y `System.String`. El más cercano es #199 (los valores
  primitivos dentro de `_x`), que es otro defecto. No hay duplicado.

## 25. Plan v12 (paso 2, 26-12-2026): v11 corregido por la ronda 1 y con la pieza previa en main

**Decisión de Roberto (25-12):** opción (a) de §24.8. La pieza previa se integró en main como #245 (`d2c637cb`, plan
[2026-12-25-primitive-shadow-system-types.md](2026-12-25-primitive-shadow-system-types.md)).

**Rondas.** v12 es v11 corregido, así que su ronda adversarial es la **2 de 3** del plan (la 1 es §24.7). Si la 3 no
converge, se para y se avisa con los hallazgos pendientes.

**Base.** `fix/ele1-unknown-only` después de integrar main con un merge (`133c0ba3`, sin rebase). Con #245, las sombras
de `Resource.id`, `Element.id` y `Extension.url` ya no son desconocidas, así que el hallazgo 2 de §24.7 deja de ser un borrado
de #239.

**Por qué cambiaron 3 filas de `main-baseline.json`.** Se regeneró en una copia de `d2c637cb` con
`ELE1_BASELINE=write`. Solo cambió `probes-codex/patient-mixed.json`, una fila por versión: `name[10]` es
`{"id":"s","_id":{}}`.
- Antes de #245, main daba «Unknown element '_id'» en `Patient.name[10]._id`.
- Ahora da `STRUCTURE_EMPTY_OBJECT` en `Patient.name[10].id`.
- HL7 7.0.10 da lo mismo: «Object must have some content» en `Patient.name[10].id` (`testdata/ele1_unknown_only/hl7.json`, las
  tres versiones), y la misma `ele-1` en `Patient.name[10]`.
- El cambio es efecto de #245, no un ajuste para que el test pase. Las otras 365 filas quedaron idénticas.

### 25.1 Cambios respecto de v11 (§24)

1. **Guarda 2 quitada** (baja 6 de §24.7): la implica la 3 (`ID == Path` no admite `:`).
2. **Guarda 4 derivada, no por código de tipo** (baja 6 de §24.7, carta §2):
   - El destino define sus hijos en línea si el snapshot tiene hijos bajo su ruta. Eso ya lo dice la guarda 5, así que la 4 se
     quita y la regla no nombra tipos.
   - El `typeName == "BackboneElement" || typeName == "Element"` de `structural.go:875` es anterior a ele-1 y no se toca. Va al
     backlog como deuda de la regla 5.
3. **Guarda 7 nueva** (alta 1 de §24.7, bajo la referencia): ni el destino ni sus descendientes tienen slices en el índice.
   - Se calcula al armar el índice, con el mismo conjunto de rutas padre de v11, y se guarda por elemento.
   - Si hay slices, la referencia se congela como en B.
4. **Fuera de la referencia, también por la alta 1:** `removesUnknown` no quita una clave si su objeto tiene, en el índice, más
   de una definición con tipos distintos (slices de tipos distintos en la misma ruta).
   - En ese caso la desconocida se informa y se conserva, como en main.
   - El índice guarda una marca «tipos ambiguos» por ruta al agregar un elemento.
   - Solo alcanza a definiciones propias: ninguna especialización del núcleo tiene slices.
5. **Comparador por multiconjuntos** (media 3): compara multiconjuntos de (severidad, clave, ruta escrita con índices).
   - Cada excepción queda acotada por versión, fixture, ruta y cantidad, y se lista en el test: `bdl-15` de la errata y `dom-3`
     del 2c.
   - Una excepción que no aparece hace fallar el test, así no queda una excepción muerta.
6. **Variantes completas** (media 4): el generador de los hijos de los destinos usa el barrido de §24.7.2 (`sweep.py`).
   - Genera cada variante de choice con su forma JSON y su sombra `_x`.
   - Los esperados de HL7 se regeneran para esas variantes, con el target del Makefile que usa Java.
7. **Esperados dobles en `empty_array_metamorphic_test.go`** (media 5):
   - bajo una referencia exacta, `ele-1` como HL7;
   - bajo una congelada, ninguna, como main.
   - Cada caso tiene su fixture.
8. **Barrido del núcleo con #245** (criterio nuevo): 0 desconocidas falsas en las tres versiones con los 3699 objetos de §24.7.2.
   Se mide en el paso 5, antes del código, y queda en la evidencia.

### 25.2 Criterio de salida

El de §24.2, con dos cambios:
- **Punto 1:** el comparador es el del cambio 5. HL7 7.0.10 es la referencia.
- **Punto 4:** compare-baseline contra `d2c637cb`, no contra `4d933b04`.

Se agregan:
- **7.** Barrido del núcleo con 0 desconocidas falsas (cambio 8).
- **8.** El caso de la alta 1 en `cref-r4a-qp`: dentro y fuera de la referencia, en los dos órdenes (QP y PQ), la desconocida
  se informa y se conserva, como main.

### 25.3 Tests (paso 5) y mutaciones (paso 7)

**Tests:** los de §24.3, con estos cambios:
- `TestContentReferenceCoreMatchesHL7` usa el comparador del cambio 5 y las variantes del cambio 6.
- Fixtures nuevos:
  - URL de la misma definición;
  - slices en el destino y en un descendiente (guarda 7);
  - tipos ambiguos fuera de la referencia (cambio 4);
  - los dos esperados de `empty_array_metamorphic` (cambio 7).

**Mutaciones:** las de §24.4, sin la de la guarda 2 (equivalente) ni la de la guarda 4 (quitada). Se agregan:

| Mutación | Debe fallar |
|---|---|
| quitar la guarda 7 | fixture de slices bajo la referencia |
| quitar la marca de tipos ambiguos en `removesUnknown` | fixture de tipos ambiguos (QP y PQ) |
| comparador por conjuntos (sin multiplicidad) | un fixture con la misma invariante dos veces |
| excepción sin uso | el test de excepciones muertas |

### 25.4 Excepciones a la regla 5, dependencias y riesgo

- **Regla 5:** ninguna nueva. La guarda 4 se deriva del snapshot.
- **Dependencias:** ninguna.
- **Riesgo:** el mismo de §24.6. La guarda 7 y la marca de tipos ambiguos solo pueden llevar a «como main».

### 25.5 Ronda 2 del plan (Codex, 26-12-2026): no converge, con 2 altas y 2 medias, verificadas

Verificación hecha aquí leyendo el código de `555a1e10`:
- **Hallazgo 1, alta, confirmado** (`structural.go:883-900`).
  - Al bajar a `detail`, que tiene el tipo del primer slice (`Quantity`), `validateElement` recibe el índice de `Quantity`.
  - Una marca guardada en `member.detail` del índice padre no llega a `removesUnknown`.
  - Además, §25.2.8 decía mal lo que hace main. Main conserva `given` en los dos órdenes y solo la informa en QP
    (`content_reference_unknown_test.go:253-268`).
- **Hallazgo 2, cerrado:** las 3 filas de la línea base, con evidencia.
- **Hallazgo 3, media, aceptado:** en R4B las dos `ele-1` tienen textos distintos. Si una se duplica y la otra se pierde, el
  multiconjunto de (severidad, clave, ruta) no cambia.
- **Hallazgo 4, media, aceptado:** `sweep.py` tiene tres huecos.
  - Da `integer64` numérico en R5, y json.html lo pide como string.
  - Solo recorre recursos concretos y no los hijos de tipos de datos ni las referencias.
  - Un hermano válido puede ocultar un borrado si solo se cuentan invariantes.
- **Hallazgo 5, cerrado** en el plan.
- **Hallazgo 6, alta, confirmado** (`structural.go:875-900`). Sea un modelo lógico con una `contentReference` a un elemento
  `Quantity` cuyo snapshot expande solo `unit`:
  - la guarda 4 derivada lo da por exacto;
  - el descenso por la referencia busca `value` en línea, no lo encuentra y lo quita;
  - el descenso normal lo encuentra en el `StructureDefinition` de `Quantity`.

## 26. Plan v13 (26-12-2026): v12 corregido por la ronda 2

Su ronda es la **3 de 3**, la última. Si no converge, se para y se avisa a Roberto con lo pendiente.

### 26.1 Cambios respecto de v12

1. **Ambigüedad al bajar, no en el índice padre** (hallazgo 1).
   - Al resolver una clave hija, se mira cuántas definiciones tiene su ruta en el índice padre: los slices y los reslices. Si
     tienen tipos distintos o `contentReference` distintas, el descenso a esa clave sube un contador `ctx.ambiguous`, como
     `underReference`.
   - Bajo ese contador, `removesUnknown` no quita nada: se informa como main y se conserva.
   - Vale igual para una variante de choice y para su sombra `_x`: se mira el candidato antes de rechazarlo.
   - Reemplaza a la marca por ruta de §25.1.4. La guarda 7 (slices bajo la referencia) se queda.
   - **§25.2.8 corregido:** main conserva `given` en los dos órdenes y la informa solo en QP. El criterio es igual a main en
     los dos órdenes, y el test mira el mapa del modelo y `Normalized.Raw`.
2. **Guarda 4 por cobertura derivada del snapshot** (hallazgo 6). Una referencia es exacta si su destino cumple una de estas dos:
   - no tiene tipo;
   - para cada código de tipo, cada hijo directo del `StructureDefinition` de ese tipo tiene su elemento bajo la ruta del destino
     en el snapshot que se recorre. La expansión está completa, y buscar en línea encuentra lo mismo que el descenso por el tipo.
   Si no se cumple, la referencia se congela.
   - En el núcleo, los destinos son `BackboneElement`. Sus hijos (`id`, `extension`, `modifierExtension`) siempre están
     expandidos, así que siguen siendo exactos. Se mide en el paso 5.
   - La regla no nombra tipos (carta §2). El `structural.go:875` anterior queda en el backlog.
   - Fixture: el `Quantity` expandido solo con `unit`. `value` se conserva en los dos resultados y no se informa como desconocida,
     como en el descenso normal.
3. **Comparador por identidad de la invariante** (hallazgo 3).
   - La tupla es (severidad, clave, texto normalizado de la invariante o expresión, ruta escrita con índices).
   - Las anotaciones de HL7 como `/*Patient/null*/` se comprueban contra la instancia antes de convertir la ruta. Si una no
     coincide, el test falla.
   - Las excepciones son diferencias residuales con signo (sobra o falta) y con cantidad exacta, acotadas por versión, fixture
     y ruta.
   - Una excepción que no se usa hace fallar el test.
   - Antes del código se vuelven a pasar las 973 filas archivadas del prototipo con el comparador nuevo. Se clasifican las 18
     diferencias que encontró Codex, con evidencia de HL7 para cada una.
4. **Generador derivado de la release** (hallazgo 4). Reemplaza a `sweep.py` como fuente de los tests, en Go y dentro del repo:
   - la forma JSON de cada primitivo sale de la release: el tipo FHIRPath del `value` y json.html. `integer64` va como string
     en R5;
   - cubre los hijos de los tipos de datos (no solo recursos concretos) y el descenso por referencias;
   - un valor complejo se genera con un hijo real de su tipo, no con una extensión genérica.
   - **Aserción de supervivencia:** cada clave generada que HL7 conserva sigue en el modelo y en `Normalized.Raw`. Ya no
     alcanza con contar invariantes.

### 26.2 Criterio de salida, tests y mutaciones

- **Criterio:** el de §25.2, con el punto 8 corregido (cambio 1) y con el comparador del cambio 3. Se agrega:
  - **9.** La aserción de supervivencia del cambio 4, en las tres versiones.
- **Mutaciones nuevas:**

| Mutación | Debe fallar |
|---|---|
| no subir `ctx.ambiguous` | fixture de tipos ambiguos, QP y PQ, en el modelo y en `Raw` |
| guarda 4 solo «tiene hijos» (v12) | fixture del `Quantity` expandido a medias |
| comparador sin el texto de la invariante | fixture de R4B con las dos `ele-1` cambiadas |
| `integer64` numérico | la supervivencia en R5 |

- **Regla 5, dependencias y riesgo:** como en §25.4. Nada nuevo se hardcodea, y `ctx.ambiguous` y la guarda de cobertura solo
  pueden llevar a «como main».

### 26.3 Ronda 3 del plan (Codex, 26-12-2026, la última): no converge; incremento detenido

Codex verificó las 191 referencias del núcleo contra los snapshots: sus destinos `BackboneElement` tienen expandidos todos los hijos del tipo (R4 55, R4B 58, R5 78). Lo que falla está en los modelos lógicos y en los perfiles.

**Hallazgos de la ronda 2:**
- **1, cerrado.** El contador viaja con el contexto al cambiar al índice del tipo.
- **3, cerrado.**
- **4, queda abierto como media.** La mutación de `integer64` numérico puede sobrevivir: `Normalize` convierte `100` en `"100"` en la misma clave.
  - Corrección propuesta: comprobar la forma JSON generada antes de validar, con `primitive.JSONKind` (ADR-006), y comparar valores con índice.
- **6, queda abierto como media.** Congelar evita el borrado, pero el recorrido congelado busca en línea e informa `value` como desconocida, así que el esperado «no se informa» está mal.
  - Hay que esperar lo que hace main o recorrer por el tipo.

**Hallazgos nuevos:**
1. **Alta. La guarda de cobertura da exactitud falsa.**
   - Si se expanden los hijos directos de `Timing` pero falta `repeat.bounds[x]`, el descenso en línea quita `boundsPeriod`.
   - Un destino `Resource` abstracto pasa por alto los campos del recurso concreto.
   - La unión de nombres no prueba lo mismo con varios tipos ni con `type.profile`.
2. **Alta. Candidatos ambiguos.**
   - La búsqueda por nombre exacto va antes que la de choice, así que un `valueQuantity` literal choca con `value[x]`.
   - Dos slices de extensión con el mismo código pueden diferir en `type.profile`.
   - Hay que juntar todos los candidatos de la clave escrita (sombras, reslices, perfiles) y copiar el contador en los contextos de recurso: `contained` y `Bundle.entry.resource`.
3. **Media. `Normalize` y `ele-1` desalineados.**
   - Un objeto ambiguo no se borra, pero no recibe el filtro de main en `ele-1`.

**Lectura.** En tres rondas, cada regla de «exacta» que se deriva del snapshot dejó un hueco nuevo. Todos están en modelos lógicos o en perfiles, ninguno en el núcleo. Se para, según la carta, y las opciones van a Roberto.

## 27. Plan v14: alcance acotado al núcleo (26-12-2026)

**Decisión de Roberto (26-12, en la sesión de desarrollo):** «Acotar al núcleo». La opción elegida incluía «Plan v14 con una
ronda nueva de 3», así que v14 abre una serie de revisión nueva, con tope de 3 rondas. Si esa serie no converge, la
recomendación de planes-44 es cerrar #239 sin integrar y registrar la diferencia.

### 27.1 Sondas previas (Sonnet, en una copia; evidencia en `scratchpad/ele1-v14probe/`)

1. **Qué definición recibe `Normalize`.**
   - `Validate` le pasa `coreSD`, la definición de `resourceType` (`validator.go:716`, `:943`).
   - Un perfil (`meta.profile` u opción) se recorre aparte, sin `selecting`: informa y no borra (sonda A2).
   - Al bajar, la definición cambia en cuatro lugares:
     - los tipos complejos, con `GetByType`;
     - `contained`, con `GetByType(resourceType)`;
     - `Bundle.entry.resource` y `Parameters.parameter.resource`, con `validateResourceElement`;
     - la `contentReference`, con un salto en el mismo índice.
   - De las extensiones solo se recorre `Extension` del núcleo, nunca el perfil de la extensión (sonda E1).
2. **Dos caminos dejan entrar con borrado algo que no es del núcleo, y el criterio de v14 cierra los dos.**
   - **Un modelo lógico con URL `http://hl7.org/fhir/StructureDefinition/X`** (A5–A7): como raíz, en `contained` o en
     `Bundle.entry.resource`.
   - **Un perfil con la URL de un recurso del núcleo** (A8, N2): `GetByURL` lo prefiere, y `Normalize` **borra `Patient.name`**.
     - Es un dato real, y la rama lo pierde hoy. main no, porque no borra.
     - Es el único borrado indebido observado, y es una razón más para v14.
3. **Censo del registro.** Las especializaciones del núcleo con snapshot son 187 en R4, 184 en R4B y 209 en R5.
   - Hay 0 ambigüedades entre un literal `<x><Tipo>` y `<x>[x]`.
   - Hay 0 slices con nombre. Los `slicing` (56, 57 y 66) están solo en `*.extension` y `*.modifierExtension`.
4. **Las 191 `contentReference` del núcleo.**
   - Todos sus destinos son `BackboneElement` o `Element`, ninguno con otro tipo.
   - Los 191 tienen todos sus descendientes expandidos en el snapshot, no solo los hijos directos.
5. **Veredicto:**
   - la alta 1 de §26.3 (cobertura) no es alcanzable con v14;
   - la alta 2 (candidatos ambiguos) tampoco.

### 27.2 Alcance

- **Regla única de borrado.** `removesUnknown` quita una clave solo si la definición del objeto que se recorre es del núcleo.
  Una definición es del núcleo si cumple todo esto:
  - su `PackageID` es el paquete base de la versión FHIR que cargó el validador. Ese dato lo pasa el validador al registro; no
    hay una lista de nombres de paquetes;
  - su `derivation` es `specialization`, o está vacía, como en las raíces abstractas (`Resource`, `Element` y `Base`);
  - su `kind` no es `logical`.
- La condición vale en cada cambio de definición, y se guarda en el `validationContext` igual que `underReference`.
  - Cubre la raíz, `contained`, `Bundle.entry.resource`, `Parameters.parameter.resource` y los tipos complejos.
  - Una definición que no es del núcleo sube un contador que también abarca su descenso.
- **Bajo una `contentReference` del núcleo:** se sigue con un salto y se borra.
  - Las 191 cumplen lo que v11 pedía con guardas (§27.1.4).
  - Se quitan las guardas 4 y 7, la cobertura y `ctx.ambiguous`.
  - Lo que garantiza la regla es el test del censo (§27.3).
- **Fuera del núcleo**, es decir en modelos lógicos, perfiles y definiciones propias, todo queda como en main:
  - la desconocida se informa y se conserva;
  - `ele-1` usa el filtro de main, con la misma marca que hoy usa B para la referencia congelada (media 3 de §26.3).
  - Queda documentado como diferencia conocida con HL7, que sí las descarta.
- **Medias de §26.3:**
  - **`integer64`:** el generador comprueba la forma JSON de cada valor con `primitive.JSONKind` (ADR-006) antes de validar,
    y compara valores con índice en el modelo y en `Raw`.
  - **`Quantity` congelado:** el esperado es el de main, que informa `value` y lo conserva.

### 27.3 Criterio de salida y tests

1. **Censo como test** (`TestCoreSpecializationsCensus`, R4, R4B y R5, desde el registro):
   - 0 ambigüedades literal/choice;
   - 0 slices con nombre fuera de `extension` y `modifierExtension`;
   - todos los destinos de `contentReference` son de tipo inline y tienen sus descendientes completos.
   Si una release futura rompe una de estas premisas, el test falla y la regla deja de ser segura.
2. **Núcleo contra HL7** (de §26): comparador por identidad de invariante, variantes completas derivadas de la release y
   supervivencia de claves.
3. **Fuera del núcleo, igual a main** (informes, modelo y `Raw`), con fixtures:
   - modelo lógico como raíz, en `contained` y en `Bundle.entry.resource`;
   - perfil con la URL de `Patient` (A8, `Patient.name` conservado);
   - el `Quantity` expandido a medias;
   - el `Timing` parcial (N1);
   - el literal `valueQuantity`.
4. **`ProbeC`**, compare-baseline contra `d2c637cb` y hl7diff de los grupos que cambian.
5. **Costo en el CI** dentro de §23.16, y `make check` en verde.

**Mutaciones** (paso 7):

| Mutación | Debe fallar |
|---|---|
| el núcleo sin la condición de `PackageID` | perfil con URL del núcleo (A8) |
| sin `kind != logical` | modelo lógico con URL de HL7 (A5) |
| sin el contador en `contained` o en `Bundle.entry` | sus fixtures |
| congelar todo | núcleo contra HL7 |
| `ele-1` sin el filtro fuera del núcleo | objeto vacío en un modelo lógico |
| censo sin el chequeo de descendientes | un destino incompleto sintético |

**Regla 5:** sin nombres nuevos; el paquete base sale del validador. **Dependencias:** ninguna.

### 27.4 Ronda 1 de la serie v14 (Codex, 26-12-2026): no converge, con 3 altas y 2 medias, verificadas

Verificado aquí: `loader.Package.IsCore()` (`loader.go:94`), `GetByType("Element")` en las sombras (`structural.go:582`),
`WithBasePackages` (`validator.go:140`) y el hijo vacío que se anota antes del descenso (`shape.go:125-132`).

1. **Alta: identidad del paquete base.**
   - `WithBasePackages` acepta una lista que puede omitir el núcleo o traer varias versiones.
   - Si un IG reexporta una definición del núcleo y gana la resolución, conserva el `PackageID` del IG.
2. **Alta: falta un camino en el inventario.** Es `validateShadowContent`, que baja con `GetByType("Element")`. Una
   especialización que no es del núcleo y gana como `Element` hereda el contexto.
3. **Alta: la sonda del censo no afirmaba nada.** Cuenta `crOK` y sigue de largo. Codex leyó los packages por su cuenta: 209,
   206 y 231 definiciones elegibles, y las 55, 58 y 78 referencias completas con los descendientes heredados del tipo.
4. **Media: `ele-1` con tipo no resuelto.** El hijo vacío se anota en `shape.go` antes de bajar. Si el tipo no se resuelve
   (`structural.go:883-887`), la marca de B no llega, y `validator.go:1068` da un resultado distinto del de main.
5. **Media: mutaciones que no aíslan cada condición.**
   - Sin `PackageID`, A8 sigue excluida por `derivation=constraint`.
   - Sin la condición de `kind`, A5 sigue excluida por `custom#0.0.0`.

## 28. Plan v15 (26-12-2026): v14 corregido por la ronda 1

Su ronda es la **2 de 3** de la serie v14.

1. **Núcleo por manifiesto, marcado al cargar** (hallazgo 1).
   - Al cargar un package, el registro marca cada definición con `fromCore = pkg.IsCore()`. `IsCore` lee el `type` del
     manifiesto (`fhir.core`), así que no hace falta una lista de nombres.
   - La marca se conserva al clonar el registro.
   - Una definición es del núcleo si cumple tres condiciones:
     - `fromCore`;
     - la `fhirVersion` de su package es la del validador;
     - hay **un solo** package del núcleo cargado para esa versión.
   - Si falta el núcleo o hay más de uno, no se borra nada en todo el recorrido.
   - Una copia reexportada por un IG trae el `PackageID` del IG, así que no es del núcleo y se conserva. Es el lado seguro.
2. **El estado se calcula al entrar a `validateElement`** (hallazgo 2).
   - Se mira `idx.sd`, la definición que de verdad se recorre, y no el lugar desde donde se llega.
   - Un objeto que no es del núcleo sube `ctx.outsideCore` durante su descenso. Eso cubre de una vez:
     - las sombras (`GetByType("Element")`);
     - los tipos complejos;
     - la `contentReference`;
     - las extensiones.
   - Los contextos nuevos de recurso (`:767`, `:809`, incluido `Parameters`) copian el contador del ancestro.
     - Un recurso del núcleo que cuelga de un ancestro que no es del núcleo no borra.
   - Fixture:
     - una especialización ajena que gana como `Element`, en `Patient._active`;
     - se mira el modelo y `Raw`.
3. **Censo como test real** (hallazgo 3). `TestCoreSpecializationsCensus` afirma sobre el predicado de producción:
   - 0 ambigüedades;
   - 0 slices con nombre fuera de `extension` y `modifierExtension`;
   - para cada `contentReference`, el canónico local, el `ID` y la ruta del destino;
   - los descendientes completos, incluidos los heredados del tipo del destino.
   Antes del salto, producción comprueba el canónico local, el `ID` y la ruta. Si algo falla, se congela, como en B.
   Fixtures:
   - un destino sintético al que le falta un descendiente;
   - un canónico ajeno con un `ID` local que coincide.
4. **`ele-1` alineado con `Normalize`** (hallazgo 4).
   - Fuera del núcleo y bajo congelado, el hijo se marca como «juzgado por la fuente» en `shape.go`, al anotarlo.
   - No se espera a bajar, así que un tipo no resuelto queda cubierto.
   - Test: un elemento con `ele-1` y tipo no resuelto. El veredicto de `ContentJudged` debe ser igual al de main.
5. **Mutaciones que aíslan cada condición** (hallazgo 5):

| Mutación | Fixture que la aísla |
|---|---|
| sin `fromCore` | especialización de recurso con la URL de `Patient`, en un package que no es del núcleo |
| sin `kind != logical` | especialización lógica dentro de un package del núcleo sintético |
| sin `derivation` | `constraint` dentro de un package del núcleo sintético |
| sin «un solo núcleo» | dos packages del núcleo de la misma versión |
| sin copiar el contador al recurso | un ancestro que no es del núcleo con un recurso del núcleo dentro |
| sin la marca en `shape.go` | el `ele-1` con tipo no resuelto |

El resto de §27 queda igual.

### 28.1 Ronda 2 de la serie v14 (Codex, 26-12-2026): no converge

- **Cerrados:** el camino de las sombras, el censo y la marca de `ele-1` en `shape.go`.
- **Abiertos:**
  - **Identidad del núcleo:** al clonar el registro hay que copiar `unpublishedCopy` y el inventario de packages.
  - **Mutaciones:**
    - falta un fixture con una definición de otra release junto a un solo núcleo;
    - la marca de `shape.go` se tiene que comprobar por la `ele-1` emitida (`validator.go:1068`), no solo por `ContentJudged`.
- **Altas nuevas:**
  1. **Detección de la release.** El manifiesto de R4 declara solo `fhir-version-list`, y `PackageManifest` lo ignora. Por eso la
     condición de la misma `fhirVersion` congelaría R4 completo.
  2. **Núcleo autodeclarado.** `IsCore` acepta `Core` o `fhir.core`. Un package que pasa quien llama y dice ser `Core` autorizaría
     a borrar contra un snapshot que nadie censó.
  3. **Tipo ajeno que gana `GetByType("boolean")`.** `Patient._active` parece desconocida, y `reportUnknown` encola el borrado con
     el índice de `Patient`, que sí es del núcleo, antes de bajar a la sombra. main la conserva.

## 29. Plan v16 (26-12-2026): v15 corregido por la ronda 2

Su ronda es la **3 de 3** de la serie v14, la última. Si no converge, se para y se cierra #239 sin integrar, como recomendó
planes-44, con la decisión en manos de Roberto.

1. **Núcleo = el núcleo embebido de la versión** (altas 1 y 2, abierto 1). Reemplaza a `fromCore`.
   - Se borra solo si el validador cargó su conjunto embebido para la versión. Esos packages están en el binario, y el censo
     los verifica en el CI.
   - Con `WithBasePackages`, `PackageData` o cualquier reemplazo de la base, no se borra nada en todo el recorrido: queda como
     en main.
   - Una definición cuenta como del núcleo si su `PackageID` es el del package del núcleo embebido. El validador conoce ese
     package, así que no se lee del manifiesto ni hace falta una lista de nombres.
   - Así no depende de `fhir-version-list` ni de lo que el package dice ser.
   - La marca se copia al clonar el registro, junto con `unpublishedCopy` y el inventario.
2. **Cada definición que se consulta tiene que ser del núcleo** (alta 3).
   - Al juzgar una clave se consulta la definición de su elemento y la de su tipo: `GetByType` para la sombra, el primitivo, el
     tipo complejo y `Element`.
   - Si alguna de esas consultas devuelve una definición que no es del núcleo, esa clave no se borra.
3. **Solo se borran desconocidas por nombre** (alta 3, defensa en profundidad).
   - `removesUnknown` quita una clave solo si su nombre no nombra ningún elemento del índice: ni directo, ni sin `_`, ni como
     variante de choice.
   - Una clave que nombra un elemento pero falla por su tipo (como `_active` con el tipo ajeno) se informa y se conserva, como
     en main.
   - Esto se lee del índice, sin listas.
4. **Mutaciones** (abierto 2). Se agregan:

| Mutación | Fixture que la aísla |
|---|---|
| sin la condición de release | una definición de otra release junto al núcleo embebido |
| sin la marca de `shape.go` | se afirma la `ele-1` que emite `Validate` (`validator.go:1068`) |
| sin la condición de consulta del núcleo | un `boolean` ajeno cargado primero; `_active` sobrevive en el modelo y en `Raw` |
| sin la condición de «por nombre» | la misma `_active` con la consulta del núcleo desactivada |
| borrar con la base reemplazada | `WithBasePackages` con el mismo núcleo |

El resto de §27 y §28 queda igual.

### 29.1 Ronda 3 de la serie v14 (Codex, 26-12-2026, la última): no converge; incremento detenido

**Cerrados:**
- la identidad al clonar;
- la release de R4;
- el `Core` autodeclarado;
- la base reemplazada;
- el `boolean` ajeno en `_active`.

**Abiertos:**
1. **Alta: la identidad del núcleo embebido se puede falsificar.**
   - `v.Registry().LoadFromPackages` no pasa por el filtro de `name#version` (`dependencies.go:122-132`) y asigna el ID que recibe.
   - `GetPackages` expone el slice de los bytes embebidos.
   - Hay que sellar las definiciones en una ingesta de confianza y proteger esos bytes.
2. **Alta: «solo por nombre» contradice a HL7.**
   - `_valueQuantity` sin `valueQuantity` queda conservada, aunque HL7 la quita (`choice_selection_test.go:92-96`).
   - Una sombra solo es de confianza si su elemento es primitivo.
3. **Media: la procedencia se detiene en la clave.** Un `boolean` primitivo ajeno acepta `_active`, y bajar por `Element` del
   núcleo puede borrar `_active.x`. La procedencia tiene que viajar por los descendientes.
4. **Media: el `ele-1` de un perfil explícito.**
   - `Normalize` corre antes de elegir el perfil, así que el perfil ve el `name[0]` vacío ya normalizado.
   - Su filtro no recibe el perfil (`validator.go:1068`, `:1120`).
5. **Media: mutaciones que no aíslan.** El veto por nombre enmascara la guarda de consulta.

**Lectura.** Son seis rondas en dos series (§24-§26, §27-§29). Cada vez que se acota el alcance, la revisión encuentra otro
camino por el que borrar algo que main conserva. La causa de fondo: borrar datos del modelo exige que «desconocida» sea
inequívoca, y en este recorrido depende de la resolución del registro, que se puede extender.

Se para, según la carta. La recomendación de planes-44 es cerrar #239 sin integrar y registrar la diferencia con HL7: gofhir
informa las desconocidas y no las borra. La decisión es de Roberto.
