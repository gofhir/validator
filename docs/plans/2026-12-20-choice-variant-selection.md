# Plan: elegir la variante de un choice como HL7 y quitar las demás (20-12-2026)

Pieza previa de `2026-12-10-ele1-unknown-only.md`, por decisión del usuario del 20-12. Parte de los hallazgos de ese plan:
§12.1, §13.1–§13.5 y §14, de los ciclos de rondas sobre el plan v4. La evidencia de HL7 7.0.8 está en
`evidence/2026-12-10-ele1-unknown-only/v4/`: `choice-order/`, `probes-codex/` (`competing-choices`) y `probes-codex-r3/`.

## 1. Revisión previa

**Especificación** (R4, R4B y R5):
- formats.html#choice dice que un elemento con elección de tipo no repite y que la instancia lleva un solo elemento, con un
  tipo elegido de la lista permitida. En JSON, el nombre es la base más el tipo con inicial mayúscula (json.html).
- **No dice qué hace un lector con dos o más variantes.** Por eso la regla de cuál se conserva se toma de la referencia
  (HL7), derivada de `ElementDefinition.type`, sin nada hardcodeado.

**HL7 7.0.8** (bytecode de `org.hl7.fhir.r5.elementmodel.JsonParser.parseChildItem`, más sondas en R4 y R5):
- recorre los tipos de la definición **base** en su orden y se queda con el primero cuya clave está en la fuente;
- la clave cuenta si es `valueX`, o si es `_valueX` y `X` es primitivo;
- las demás claves de variantes se informan una por una («Unrecognized property '<clave>'», en el padre, con la línea de
  cada clave) y no se leen: su forma no se informa;
- la ganadora queda aunque esté mal formada (`null`, un arreglo, un objeto vacío). Si pasa eso, se informa su forma y no
  se prueba la siguiente variante;
- el perfil no cambia la elección. En `workflow-episodeOfCare`, que solo permite `Reference`, gana `valueString` y después
  se informa que el tipo no es el que permite el perfil.

Casos medidos:

| Caso | Gana | Evidencia |
|---|---|---|
| `string` y `Period`, en los dos órdenes del JSON | `string` | `choice-order/` R4 y R5 |
| `Quantity` y `CodeableConcept` | `Quantity` | `choice-order/` |
| `boolean`, `integer` y `string` | `string` (2 descartes) | `choice-order/` |
| `time` y `dateTime`, en los dos órdenes | `time` | `choice-order/` |
| `Extension.value[x]` `string` y `Reference`, con un perfil que solo permite `Reference` | `string` | `choice-order/` |
| `_valueQuantity` (no es variante) y `valueString` | `string`, y `_valueQuantity` desconocida | `probes-codex-r3/obs` [0], [7] |
| `_valueString` solo con sombra y `valueBoolean` | `string` | `probes-codex-r3/obs` [1] |
| `valueString` `null` o `valueQuantity` `[]` contra otra | la primera, mal formada | `probes-codex-r3/obs` [3], [4], [6] |
| `valueQuantity: {}` (vacía) contra `valueString` | `Quantity`, con objeto vacío | `competing-choices` [0] |
| perdedora vacía (`valuePeriod: {}`) | sin el error de objeto vacío en la perdedora | `competing-choices` [1–3] |
| R5 `Parameters.parameter` `valueCodeableReference` y `valueReference` | `CodeableReference` | `probes-codex-r3/params` |
| componente envuelto (objeto donde va un arreglo) | perdedora en el padre escrito, sin índice | Codex r3 |
| con perfil (`p-code`) sobre un `valueString` descartado | solo el descarte, sin el error de perfil | `probes-codex-r3/profile` |

**gofhir hoy:**
- `internal/elementvalues` ya define qué es una variante (`variantOf`): la sombra cuenta solo para primitivos, y un tipo
  que solo declara el perfil no cuenta (#180). También ordena las variantes por la posición del tipo en la base (`rank`).
- `structural.go:233–260` informa **un** `STRUCTURE_CHOICE_MUTUAL_EXCLUSION` por elemento, en el objeto, con todas las
  variantes. Esta parte no cambia: la siguen leyendo todas las fases (cardinalidad con `Occurrences`, slicing,
  fixed/pattern e invariantes FHIRPath), que ven todas las variantes.
- `Normalize` recorre todas las variantes e informa su forma: el objeto vacío de una perdedora sale de más.
- `hl7diff` empareja el diagnóstico agregado, en la familia `unknown-element`, con uno cualquiera de los «Unrecognized» de
  HL7. Con dos perdedoras, queda uno de HL7 sin pareja.

**`gofhir/server`** (congelado) delega la validación en `gofhir/validator` v2.1.0: no tiene nada propio que tomar.

**Decisión: tomar** la definición de variante y el orden de `elementvalues`; **mejorar** la elección, el descarte y el
diagnóstico, para que coincidan con HL7.

## 2. Alcance

- `Normalize` elige la variante de cada choice antes de bajar:
  - la primera del orden de `ElementDefinition.type` de la base cuya clave está presente (`variantOf`);
  - sin pasar a otra si la ganadora está mal formada.
- Las demás claves de variante se quitan del mapa y del gemelo exacto, con la maquinaria de edición de #154/#235, y no se
  recorren.
- Se informa un `STRUCTURE_CHOICE_MUTUAL_EXCLUSION` **por cada clave literal descartada** (`valueString` y `_valueString`
  son dos):
  - en el padre, con la ruta escrita (#237);
  - con la clave y la variante que quedó;
  - con la ubicación de **la clave**, no la del padre (hace falta una ruta literal para el enriquecimiento de ubicaciones,
    `validator.go:1254`).
- El diagnóstico agregado de `structural.go:233–260` se reemplaza por ese. Si la edición no se aplica, se vuelve a lo de
  hoy (§4).
- `hl7diff` empareja cada descarte por su clave literal, como `unknownKeyAgrees` de #237.
- **Fuera de alcance:**
  - las propiedades desconocidas que no son variantes (`ele-1`, la pieza siguiente);
  - la supresión de `ele-1` (`ContentJudged`), que sigue como hoy;
  - `Primitive_ValueExt`.

## 3. Criterio de salida

- **Manifiesto** de caso × versión × perfil para las sondas de §1. Las que hoy solo están medidas en R4 se miden en R4B y R5
  antes de escribir los tests.
- Por cada fila, el multiconjunto con signo de tuplas (familia o ID, severidad, expresión normalizada, clave literal), con
  las advertencias incluidas:
  - las diferencias con HL7 después del cambio son un subconjunto de las de `main` (fijadas aparte del candidato);
  - las de la lista objetivo desaparecen (descarte por clave, forma de perdedoras, perfil o slicing sobre un valor
    descartado);
  - las que quedan se enumeran con su causa.
- El test falla si falta una salida, si sobra un issue o si una excepción quedó obsoleta.
- En todas las sondas, las claves que sobreviven en el mapa y en el gemelo exacto son las esperadas.
- `compare-baseline BASE=main` IDENTICAL en los ejemplos oficiales (que no traen variantes en competencia). Si aparece una
  diferencia, se clasifica contra HL7.
- La puerta de mhd no gana grupos.
- `make check` verde. Costo medido con benchstat en las cargas habituales.

## 4. Vuelta atrás y compatibilidad

- Si las ediciones no se aplican (por ejemplo, porque falla la codificación del gemelo), la salida es idéntica a la de
  `main`:
  - el recorrido de forma de hoy sobre los datos como se escribieron, perdedoras incluidas;
  - el diagnóstico agregado.
- El test inyecta un codificador que falla y compara contra la salida de `main` para `competing-choices` y `obs`. La
  edición se hace primero sobre el gemelo y después sobre el modelo (hallazgo §10.4 del plan de `ele-1`).
- **API deprecada:** `HadContent` y `ContentJudged` dan lo mismo que en `main`, medido en `probes-codex-r3/legacy.log`. Una
  perdedora vacía marca a su dueño; el reemplazo de ADR-005 en un arreglo lo marca, y el singleton envuelto no. Test
  directo de los métodos.

## 5. Tests (paso 5), esperados de HL7

- Las filas de §1, en R4, R4B y R5.
- Además:
  - ganadora solo con sombra y perdedora primitiva con las dos claves;
  - tres variantes;
  - variante dentro de un arreglo (`component[i]`) y en un objeto envuelto;
  - `Extension.value[x]` con un perfil;
  - una variante con sufijo desconocido (`valueFoo`, que sigue siendo desconocida y no compite).
- Se actualizan con mediciones de HL7 los esperados viejos que lo contradicen:
  - `choice_variants_test.go:132–134` (error de perfil sobre un descartado);
  - `choice_variants_test.go:174–176` (slicing sobre un descartado);
  - `issue_order_test.go:194–211` (mensaje agregado).
- La secuencia de los diagnósticos que emite `Normalize` es la de su recorrido (claves en orden lexicográfico, el padre
  antes que los hijos). Variante metamórfica: las claves permutadas dan la misma secuencia, con las coordenadas del nuevo
  archivo.

## 6. Mutaciones (paso 7)

- elegir por el orden del JSON, por orden alfabético o por el tipo del perfil;
- contar la sombra de un tipo complejo;
- pasar a la siguiente variante si la ganadora está mal formada;
- recorrer las perdedoras (vuelve su objeto vacío);
- un solo diagnóstico agregado, o uno por variante en vez de uno por clave;
- la ubicación del padre en vez de la de la clave;
- no quitar del gemelo exacto;
- editar el modelo antes de codificar el gemelo;
- en el gate, cambiar la severidad de un descarte, o emparejar sin la clave literal.

## 7. Regla 5 y dependencias

- La variante, su tipo y el orden salen de `ElementDefinition.type` de la base, con `elementvalues.variantOf`. Que se
  conserve la primera es el comportamiento de la referencia, que la especificación no fija: se registra como ADR-008, con su
  sección (formats.html#choice) y sus sondas.
- Sin dependencias nuevas.

## 8. Riesgos

- Las fases que hoy leen todas las variantes (cardinalidad, slicing, fixed/pattern, invariantes) van a ver una sola. Es lo
  que hace HL7 (`profile` en `probes-codex-r3`), pero puede mover resultados con perfiles: se mide con los ejemplos y con la
  puerta.
- Una edición nueva en recursos que hoy no se editan activa la reescritura del gemelo. Solo pasa con variantes en
  competencia, que son raras: se mide el costo.

## 9. Ronda 1 (Codex, 20-12-2026): 4 altas y 1 media, todas aceptadas. Plan v2

Codex trabajó con la evidencia registrada y el código, sin mediciones nuevas de HL7. Las mediciones que pide se hacen en el
paso 5, antes de escribir cada esperado.

1. **Alta, aceptada: el orden de hoy no es necesariamente el de la base.**
   - `choiceProperties` ordena por `node.Def.Type` (`elementvalues.go:92–109`): con un perfil, es la lista restringida.
   - `CompetingVariants` ordena por nombre (`:163`).
   - **Cambio:** la elección usa siempre el elemento **base** de la versión en curso (el snapshot del tipo base, no el nodo
     del perfil) y su orden de `type`. No hay una tabla de sufijos por versión.
   - **Tests:**
     - un perfil que reordena los tipos;
     - un perfil que prohíbe a la ganadora de la base;
     - el par `Reference`/`CodeableReference` en `Extension.value[x]` y en `Parameters.parameter.value[x]`, en R4, R4B y R5.
       En R4B el snapshot admite `CodeableReference` solo en `Extension`.
2. **Alta, aceptada: la vuelta atrás exige preparar todo junto y repetir el recorrido de hoy.**
   - **Cambio:** las ediciones, los diagnósticos y los metadatos (`empty`, `lost`, `holders`, placeholders) se preparan
     juntos y se publican solo si las ediciones se aplican.
   - Si no se aplican, se repite el recorrido de forma de hoy (con perdedoras) sobre la entrada intacta.
   - **Test**, contra una corrida de `main` con la misma falla inyectada: el mapa, los bytes, los issues y los dos métodos
     de contenido. Con perdedoras bien formadas y vacías.
   - Una perdedora quitada no marca `holders` por el descarte; solo marca lo que marca hoy (§4).
   - Los que llaman a `ValidateData` directo, sin `Normalize` (`structural.go:179–207`), conservan el diagnóstico agregado
     de hoy.
3. **Alta, aceptada: faltan tests que discriminen el efecto en las otras fases.**
   - **Cambio:** por cada fase (cardinalidad, slicing, fixed/pattern, invariantes FHIRPath y binding local con `-tx n/a`),
     un par de casos medidos en HL7: la única violación en la perdedora, y después en la ganadora.
   - Cardinalidad: un choice requerido con la ganadora mal formada y la perdedora válida (`cardinality.go:184–187`).
4. **Alta, aceptada: hay más esperados viejos que contradicen el plan.**
   - `choice_variants_test.go:137–173` (Bundle, contained, Parameters y choices recursivos) se vuelve a medir en HL7.
   - **Casos nuevos:**
     - un choice interno en competencia bajo una rama externa ganadora y bajo una descartada (silencio bajo la descartada);
     - una extensión dentro de una extensión bajo la sombra indexada de un primitivo;
     - arreglos de valor y sombra de distinto largo, con relleno `null` (`elementvalues.go:218–236`,
       `structural.go:381–395`).
   - Se afirman los índices escritos.
5. **Media, aceptada: el gate sigue sesgado.**
   - `hl7diff/match.go:178–193` no incluye la clave literal en la identidad del choice.
   - **Cambio:**
     - la clave descartada entra en la identidad;
     - las filas de HL7 se fijan aparte;
     - dos mutaciones separadas: cambiar la clave de un hermano y cambiar sus coordenadas.
   - **Coordenadas:** con HL7 solo se compara la **línea**. La columna sigue la convención de gofhir (el desplazamiento
     después de la clave, `location_test.go:357–358`), porque HL7 usa otra (33:27 y 34:8 en `obs-out.json`), y se fija a
     mano desde la fuente.

**Verificado por Codex en las salidas registradas:**
- HL7 descarta `valuePeriod` en los dos órdenes;
- informa por separado el valor y la sombra descartados, en el mismo padre;
- informa contra el perfil a una ganadora booleana que el perfil prohíbe.

## 10. Ronda 2 (Codex, 20-12-2026): 3 altas y 2 medias, todas aceptadas. Plan v3

Evidencia nueva: `evidence/2026-12-20-choice-variant-selection/choice-r2/` (HL7 7.0.8, R4).

1. **Alta, aceptada: la línea de HL7 no es la de la clave.** En `split-lines`, la clave está en las líneas 11 y 18, pero
   HL7 informa la 12 y la 19, donde termina el valor.
   - **Cambio:** las coordenadas no se comparan con HL7. Se fijan a mano desde la fuente con la convención de gofhir, con un
     caso de valor partido en dos líneas.
   - Reemplaza la paridad de líneas de §9.5.
2. **Alta, aceptada: la expresión de HL7 omite el índice de la sombra de un primitivo.**
   - HL7 da `Patient.name[0].given.extension[0].extension[0]` para una perdedora bajo `_given[1]`.
   - **Cambio:**
     - gofhir da la ruta FHIRPath con el índice (`given[1]`), y el test la afirma;
     - `hl7diff` empareja con la regla medida: quita el índice del primitivo solo cuando HL7 lo omite;
     - se agregan dos ítems de sombra que pierden la misma clave, para probar la multiplicidad.
3. **Alta, aceptada: el oráculo de la falla contradecía la vuelta atrás atómica.**
   - `main` edita el mapa antes de codificar (`normalize.go:609–618`). Con `valueQuantity: []`, una falla inyectada deja el
     mapa de `main` cambiado.
   - **Cambio:**
     - con la falla, el mapa y los bytes se comparan contra la **entrada**;
     - los diagnósticos y los metadatos se comparan contra un recorrido de hoy cuyas ediciones no pueden confirmarse.
4. **Media, aceptada: hay más esperados que validan perdedoras.** `issue_order_test.go:325–345` y
   `slice_choice_types_test.go:83–85` se vuelven a medir. Se afirma el descarte literal y que no haya diagnósticos de la
   perdedora.
5. **Media, aceptada: hay un hueco de sustitución entre hermanos en el gate.** En `hl7diff/invariant.go:221–224,268–277`, un
   issue emparejado nuevo puede excusar a uno de choice quitado.
   - **Cambio:** un reemplazo por clave tiene que tener el mismo dueño y la misma clave descartada.
   - **Mutación:** a través del chequeo de quitados.

**Verificado por Codex en HL7 (R4):**
- `Extension.valueCode` gana a `valueString` en los dos órdenes;
- un `answerBoolean` requerido escrito como `null` o `[]` da el mínimo incumplido, aunque haya un `answerString` válido
  perdedor.

## 11. Ronda 3 (Codex, 20-12-2026, la última): no converge, con 3 medias. Se consulta al usuario

Codex no pudo escribir ni medir. Medí yo el hallazgo 3 (`evidence/…/t21-r4/`, HL7 7.0.8, R4, con el paquete de perfiles de
`2026-10-31-slice-choice-types/probe/pkg-4.0.1`).

1. **Media: la proyección sin índice de HL7 puede ocultar un descarte atribuido al ítem de sombra equivocado.**
   - Si dos filas de HL7 comparten la expresión y la clave, dos issues de gofhir atribuidos a `given[0]` emparejan igual,
     aunque el segundo sea de `given[1]` (`hl7diff/match.go:222–237`, `invariant.go:141–161`).
   - **Corrección propuesta:**
     - fijar aparte el multiconjunto de pares escritos (dueño con índice, clave literal) antes de proyectar a la forma de
       HL7;
     - una mutación que copie el primer dueño en el segundo y conserve los dos issues.
2. **Media: una excepción vieja quedaría obsoleta y mantendría verde una comparación rota.**
   - `duplicate_keys_test.go:153–154` dice que HL7 descarta `valueCode`. HL7 7.0.8 descarta `valueString`
     (`choice-r2/extension-order-out.json`), que es lo que predice la regla de la base.
   - **Corrección propuesta:** quitar la excepción, clasificar el diagnóstico por clave y afirmar el literal medido en las
     tres versiones.
3. **Media: un perfil de tipo de datos con evidencia en conflicto. Resuelta con medición a favor del plan.**
   - `2026-10-31-slice-choice-types.md:305–315` registró que HL7 descartaba `boundsDuration`.
   - **HL7 7.0.8 conserva `boundsDuration`** (primero en la base: `Duration, Range, Period`) y descarta `boundsPeriod`, en
     los dos órdenes del JSON (`t21`, `t21rev`), aunque el perfil `t-t21` solo permite `Period`. Después informa el tipo
     contra el perfil.
   - `t21one` da el mismo error de tipo.
   - La regla «siempre la base» se cumple.
   - **Corrección propuesta:** actualizar `slice_choice_types_test.go:120–129` con esta medición, más R4B y R5 en el paso 5.

**Lectura:**
- Los tres son de precisión del oráculo y de esperados viejos.
- Ninguno cambia el diseño, y la regla de elección quedó confirmada por la medición nueva.
- Las rondas 2 y 3 no encontraron defectos de diseño.

**Decisión del usuario (20-12-2026): incorporar y aprobar.** Plan v4 = v3 más las correcciones de §11:
- el multiconjunto de pares escritos (dueño con índice, clave literal), fijado antes de la proyección a HL7, con su
  mutación;
- `dkKnown` de `duplicate_keys_test.go` quitado, con el literal medido;
- `t21`, `t21rev` y `t21one` actualizados con la medición de 7.0.8.

**Plan aprobado.**

## 12. Paso 5: oráculos medidos (20-12-2026)

Están en `evidence/2026-12-20-choice-variant-selection/manifest/` (`MANIFEST.md`, `summary-hl7.txt`, `check.txt`; se
reproduce con `run.sh`, `sum.py` y `check.py`).
- 41 sondas por versión (25 sin perfil y 16 con perfil), en R4, R4B y R5, con paquetes de perfiles por versión. Las
  corridas con perfil comprobaron que el perfil se cargó.
- **La regla de elección coincide con HL7 en las 41 sondas y las tres versiones** (`check.py` la aplica con los
  StructureDefinitions core):
  - ningún issue de HL7 lee a una perdedora;
  - los pares por fase (cardinalidad, slicing, pattern, invariante y binding local) dan solo el descarte con la violación
    en la perdedora, y el error de la fase con la violación en la ganadora;
  - `CodeableReference`: desconocida en R4; en R4B gana en `Extension` y es desconocida en `Parameters`; en R5 gana en los
    dos.
- **HL7 junta los issues idénticos.** En `given-multi`, dos ítems `_given` pierden la misma clave y HL7 da un solo issue,
  porque la expresión sin el índice de la sombra y el texto son iguales. Con claves distintas da dos. Es la única marca de
  `check.txt`.
  - gofhir informa los dos, con su índice escrito (§10.2). La comparación con HL7 deduplica por (expresión proyectada,
    clave), después de afirmar aparte los pares escritos (§11.1).
- **Línea de HL7 con el valor partido** (`split-value`): la línea donde empieza el valor. Confirma §10.1: no se comparan
  coordenadas con HL7.
- **Defecto de HL7 (borrador F, lo publica el usuario):** `primitive-pairs.json` (`in-crash/`) hace caer a HL7 7.0.8 en las
  tres versiones con un NullPointerException en `JsonParser.parseChildPrimitive:624` («"main" is null»). Pasa con sombras
  `_given` de formas inválidas (`null`, `{}`, `false`, `[]`, `[{}]`, `[null]`, `[3]`, …) sin el valor. gofhir no se ve
  afectado. El borrador va en `evidence/…/manifest/hl7-issue-draft-F.md`.

## 13. Paso 5: tests (20-12-2026)

- `pkg/validator/choice_selection_test.go` y `choice_selection_cases_test.go` cubren 41 sondas × R4, R4B y R5, más los
  pares por fase. Cada descarte, cada issue que desaparece (`gone`) y cada issue que aparece (`add`) cita su línea de
  `summary-hl7.txt`, y el test verifica esa cita.
  - El resto de los errores se compara contra una **línea base de regresión** congelada desde `main` (`d3a6530f`):
    `testdata/choice_selection/main-baseline.json`, generada con
    `CHOICE_BASELINE=write go test ./pkg/validator/ -run TestChoiceSelectionBaseline -count=1`.
  - Esa línea base no es un oráculo: guarda las diferencias previas con HL7 para que no cambien sin que se note.
- `pkg/structural/choice_selection_test.go` prueba las claves que sobreviven en el mapa y en el gemelo, el orden, las
  coordenadas (con el valor partido en dos líneas), la API vieja y `ValidateData` sin `Normalize`.
  `normalize_rollback_test.go` usa `encodeTwin`, que se agrega en el paso 6.
- `internal/tools/hl7diff/choice_discard_test.go` prueba la identidad por clave, el dueño, la proyección del índice, la
  sustitución entre hermanos y la fila de HL7 que junta dos descartes.
- Se actualizaron `choice_variants_test.go`, `issue_order_test.go`, `slice_choice_types_test.go` (`t21`) y
  `duplicate_keys_test.go` (sin `dkKnown`).
- **Contra `main`:**
  - `pkg/validator`: 244 fallan y 459 pasan;
  - `hl7diff`: 9 fallan;
  - `pkg/structural`: no compila hasta el paso 6 (antes del archivo de la vuelta atrás, fallaban 29 de 35).
  - Los que pasan son los controles sin cambio.
- **Decisiones de detalle:**
  - `Normalize` fija la ubicación de cada descarte en su clave;
  - en cada objeto, los descartes van ordenados por clave literal y antes de bajar a los hijos;
  - una ganadora que solo tiene sombra se nombra por la clave del valor;
  - la firma es `encodeTwin func(map[string]any) ([]byte, error)`.

## 14. Paso 6: implementación (20-12-2026)

Implementó Sonnet; verifiqué yo.
- `internal/elementvalues`: `Selection` elige la ganadora por el orden de `type` de la base y devuelve cada clave literal
  perdedora.
- `pkg/structural`:
  - `validateElement` descarta las perdedoras antes de bajar (`discardLosingVariants`) y emite un diagnóstico por clave, en
    orden de clave, con la ruta escrita del dueño;
  - `markLoser` conserva `HadContent` y `ContentJudged` como en `main`;
  - `ValidateData` sin `Normalize` conserva el diagnóstico agregado;
  - `Normalize` hace la pasada que elige; si las ediciones no se aplican, repite la pasada de hoy sobre la entrada intacta.
    `apply` edita y codifica primero el gemelo (`encodeTwin`).
- `pkg/issue`: `AddChoiceVariantDiscarded`, con el mismo ID y el texto por clave.
- `hl7diff`:
  - identidad por clave literal, el mismo dueño y la misma clave en `replaces()`, y la proyección del índice de la sombra;
  - dos descartes de gofhir que caen sobre la única fila de HL7;
  - `primitive.go`, nuevo: decide con las StructureDefinitions core si un elemento es primitivo. Es una desviación del plan,
    necesaria para la regla del índice. Queda para el review: usa la primera versión que resuelve y no la de la corrida.
- **Test corregido con HL7:** en `slice-winner`, sin la perdedora, la ganadora no calza en ningún slice cerrado. HL7 da
  `Validation_VAL_Profile_NotSlice` en `component[0]` (`summary-hl7.txt:330/689/1039`), y gofhir ahora da
  `SLICING_NO_MATCH` en lugar del error de tipo de `main`. El cambio va en el delta (`gone` y `add`), con la cita verificada.
- Lint de los tests: se reescribieron palabras en español que `misspell` marca (como hace el resto del repo), y se aplicaron
  `godot` y `errname`.
- **`GOTOOLCHAIN=go1.25.13 make check` en verde** (349 s; RSS máximo 4,9 GB).

## 15. Paso 7: comparaciones (20-12-2026)

Evidencia en `evidence/2026-12-20-choice-variant-selection/step7/`.
- **`make compare-baseline BASE=main`**: 168 s, RSS 732 MB. **58 de 62 grupos son idénticos.** Entre ellos, los 5301
  ejemplos core de R4 y los de los IG: US Core, mCODE, AU Core, CH Core, CL Core, DEQM y los demás.
  - Los 4 que cambian son sondas con variantes en competencia:
    - `choice-variant-probes`: 55 líneas;
    - `content-reference-probes` en R4, R4B y R5: 2 líneas cada uno, en `Questionnaire.item.initial.value[x]`.
  - Cambian el diagnóstico agregado por uno por clave (con la ubicación de la clave) y se van los errores de perfil sobre
    las perdedoras.
- **`hl7diff run` contra HL7 7.0.8 en esos 4 grupos: PASS, 0 hallazgos.** En `choice-variant-probes` desaparecen 6 errores
  de `main` que HL7 no explicaba.
- **Divergencias declaradas obsoletas:** las 10 entradas de #196 de `declared-divergences.json` (sondas `ov_*`).
  - Su premisa («HL7 conserva la primera variante por orden de clave» y «gofhir compara todas las variantes con el
    perfil») no se cumple: HL7 7.0.8 elige por el orden de `type` de la base, y gofhir ya no lee a las perdedoras.
  - 8 ya no aplicaban. Las 2 de sombra sola (`ov_e-u1`, `ov_o-u1`) coinciden ahora con el «Unrecognized» de HL7.
  - Se quitaron las 10, y el grupo se volvió a correr contra HL7: **PASS, 0 divergencias declaradas, 14 errores
    inexplicados menos.** Los tests de `hl7diff` siguen verdes.
  - Para el review: `hl7diff` no avisa cuando una divergencia declarada ya no aplica.
- **Mutaciones** (`step7/muts.txt`): detectadas 22 de 23 en la primera corrida, en una copia.
  - El sobreviviente M12 (un descarte marca a su dueño en la API vieja) mostró un hueco real: faltaba una perdedora bien
    formada en `TestNormalizeLegacyContentMethods`. Se agregaron dos casos, medidos en `main`
    (`step7/legacy-wellformed-main.txt`). Con la mutación reinyectada falla: **23 de 23**.
  - M1 y M3 son aproximaciones: el orden de las claves del JSON se pierde al parsear, y el nodo del perfil no llega a
    `Selection`.
- **Costo** (`make bench-compare BASE=main`, `step7/bench-compare.txt`):
  - tiempo sin cambio significativo (media geométrica −0,75 %; ningún p < 0,05);
  - B/op −0,42 % y allocs/op entre −1 % y −2 %, ambos significativos.

## 16. Code review, ronda 1 (Codex, 21-12-2026): 2 altas y 3 medias, todas aceptadas

Codex no pudo compilar en la copia (el sandbox le negó crear `.cache`). Usó sondas de solo lectura y el binario de
`hl7diff`. Verifiqué en el código los hallazgos 1 y 2.

1. **Alta: con un perfil, la elección sigue el orden del perfil.** `Selection` ordena por `node.Def.Type`
   (`elementvalues.go:197`). Quien llama a `Normalize` directamente con un perfil le pasa el nodo del perfil. Con
   `reorder.json` gana `valuePeriod`, y HL7 descarta `valuePeriod`.
   - **Corrección:** resolver el elemento base una vez y ordenar con su lista de tipos.
   - **Test:** `Normalize` directo con un snapshot de perfil que reordena los tipos; afirmar la clave que sobrevive en el
     mapa y en los bytes.
2. **Alta: un descarte duplicado pasa el gate.** Con el mismo `(dueño, clave)` dos veces, `sharesRow`
   (`match.go:308`) deja que la segunda copia reuse la fila de HL7: PASS, 0 hallazgos.
   - **Corrección:** compartir solo entre dueños escritos distintos que difieren en un índice de primitivo omitido, y
     exigir la multiplicidad de cada `(dueño, clave)` exacto antes de proyectar.
3. **Media: `primitive.go` usa la primera versión que resuelve, no la de la corrida.** En `DeviceDefinition.version`, R4
   tiene un `string` que repite y R5 un BackboneElement: un índice equivocado pasa en R5. A la inversa, `TestScript.profile`
   da hallazgos falsos.
   - **Corrección:** pasar la versión del grupo del corpus al emparejamiento y usar su registro.
4. **Media: la proyección falla dentro de un choice tipado o de un recurso embebido.** `valueHumanName` y
   `Bundle.entry[0].resource` dan FAIL.
   - **Corrección:** resolver el segmento de un choice tipado con su StructureDefinition, y en el límite de un recurso usar
     el `resourceType` de la instancia.
5. **Media: el test de aceptación descarta las advertencias que pide §3.** Una advertencia inyectada en el dueño no se ve.
   - **Corrección:** la línea base lleva la severidad, y se comparan las tuplas de advertencia, error y fatal con su
     multiplicidad.

**Verificado por Codex:**
- el chequeo del manifiesto reproduce las 123 comparaciones (la única discrepancia es el `given-multi` documentado);
- el gate rechaza la sustitución de `valueString` por `_valueString`;
- `ValidateData` directo conserva el diagnóstico agregado;
- `apply` codifica el gemelo antes de editar el mapa.

**Corrección de la ronda 1 (Sonnet, 21-12-2026).** Cada test falló antes de su corrección; `make check` en verde.
1. `TestNormalizeChoiceUsesBaseTypesWithAProfile` (R4, R4B y R5): el orden sale de `Registry.ChoiceTypes(node)`, nuevo y
   exportado, que solo agrega a la API. Sale de la lista de tipos de la base, y la interfaz `Types` (interna) lo incluye.
2. `TestChoiceDiscardDuplicateOwnerKeyIsAFinding`: cada `(dueño, clave)` exacto cuenta una vez, y `sharesRow` solo
   comparte entre dueños escritos distintos.
3. `TestChoiceDiscardShadowIndexFollowsTheRunRelease`: `Families.ForRelease(version)`. `run` pasa la versión del grupo y
   `diff` recibe `-version` (por defecto 4.0.1). Los tipos se verificaron en las especificaciones embebidas:
   `DeviceDefinition.version` y `TestScript.profile` difieren entre R4/R4B y R5.
4. `TestChoiceDiscardShadowIndexThroughTypedChoiceAndEmbeddedResource`:
   - el segmento de un choice tipado se resuelve con `Registry.ChoiceType`;
   - el tipo de un recurso embebido sale del comentario de la ruta de HL7 (`resource/*Patient/p1*/`), conservado en
     `HL7Issue.Written`;
   - sin ese comentario no se resuelve y no se empareja, como antes.
5. La línea base (`main-baseline.json`) se regeneró desde `d3a6530f` con tuplas `severidad ID @ expr`, advertencias
   incluidas.
   - Se va una advertencia: `EXTENSION_UNKNOWN` bajo la rama descartada (`goneWarn`, citada a «Unrecognized property»,
     líneas 112/467/821).
   - Una advertencia inyectada en `validator.go` hace fallar 111 subtests.
- **Mutaciones antes de la ronda 2** (`step8-r1/muts.txt`): las 23 anteriores y 7 nuevas (M23–M29), **29 de 30 detectadas**.
  - **M24 es equivalente.** Quitar `gos[i].Location() != g.Location()` en `sharesRow` no cambia nada: un duplicado con el
    mismo dueño y la misma clave tiene la misma identidad que el dueño de la fila. Esa identidad ya está en `taken`
    (`match.go:296` o `:329`), y `sharesRow` corta antes de llegar a esa condición (verificado en el código).
  - M3 ahora se implementa tal cual (ordenar por `node.Def.Type`) y se detecta.

## 17. Code review, ronda 2 (Codex, 21-12-2026): 3 medias, aceptadas

Codex no pudo compilar: el sandbox le negó los directorios de caché, aunque estaban dentro de la copia. Probó con el
binario de `hl7diff` ya compilado.

**Estado de la ronda 1:**
- 2 y 3 resueltas;
- 4 resuelta en sus dos casos, pero falla en `Parameters.parameter.part` (hallazgo 2 de abajo);
- 5 verificada en parte;
- 1 no pudo correrla. La corrí yo: `TestNormalizeChoiceUsesBaseTypesWithAProfile` y los tests `TestChoiceDiscard*` pasan.

M24 es equivalente, coincide Codex (44.444 estados modelados).

Hallazgos nuevos, verificados en el código:
1. **Media: `sharesRow` (`match.go:328`) solo exige dueños distintos.** Con un descarte en `valueHumanName` y otro en
   `valueAddress`, los dos de `valueString` contra una sola fila de HL7, el gate da PASS.
   - **Corrección:** compartir solo si los dos dueños son iguales salvo en índices de ítems primitivos que HL7 omite. Al
     comparar, conservar los nombres de los choices tipados.
2. **Media: la proyección no resuelve `contentReference`** (`primitive.go`). En
   `Parameters.parameter[0].part[0].valueHumanName.given[1].extension[0]` aparece un hallazgo falso. En R4, `part` es una
   `contentReference` a `#Parameters.parameter`.
3. **Media: `registryOf` (`primitive.go:28`) lee la caché de paquetes del disco y no los paquetes embebidos**, como dice su
   comentario. Sin caché devuelve nil sin avisar, y aparecen hallazgos falsos.
   - **Corrección:** cargar `specs.GetPackages(version)` con `LoadFromEmbeddedData`, como `validator.go:1495`. Si la versión
     no está embebida, es un error de configuración que se informa antes de cualquier veredicto.

**Corrección de la ronda 2 (Sonnet, 21-12-2026).** `make check` en verde y `go test -race ./internal/tools/hl7diff/ -run Choice`
en verde.
1. `TestChoiceDiscardSharedRowNeedsTheSameProjectedOwner` (falló antes: 0 hallazgos en lugar de 1).
   - `projectOwner` quita solo los índices de segmentos primitivos, con el mismo criterio que `sameOwner`.
   - `sharesRow` comparte la fila solo si los dueños proyectados son iguales.
2. `TestChoiceDiscardShadowIndexThroughContentReference`, en R4, R4B y R5 (falló antes en las tres).
   - `elementTypeCode` sigue `ContentReferenceTarget` del registro, con `MaxContentReferenceHops`.
3. `TestForReleaseLoadsEmbeddedCoreAndFailsOnUnknownRelease`, con HOME vacío.
   - `registryOf` carga con `specs.GetPackages` y `LoadFromEmbeddedData`, y devuelve un error.
   - `ForRelease(version) (*Families, error)`; `main.go` y `run.go` propagan el error.
   - El test no se vio fallar antes, porque la firma nueva no compilaba con el código viejo. Lo cubre la mutación M32.
- Desviación: `writeExcluded` se extrajo de `runGroup` porque gocyclo marcó 21.
- **Mutaciones antes de la ronda 3** (`step8-r2/muts.txt`): 33 de 36 detectadas en la primera corrida.
  - **M32 sobrevivía por la caché de registros del proceso.** Los tests anteriores ya cargaban 4.0.1 desde el disco, y
    el test con HOME vacío nunca llegaba a cargar. El test ahora vacía la caché y la restaura. Con la mutación
    reinyectada falla: **34 de 36**.
  - **M24 y M34 son equivalentes.** `projectOwner` solo se llama después de que los dos dueños pasaron `sameOwner`
    contra la misma fila. Eso ya iguala todos los segmentos no primitivos, índices incluidos.

## 18. Code review, ronda 3 de 3 (Codex, 21-12-2026): no converge, 3 medias

Codex corrió los binarios de test compilados que le dejé. El sandbox le negó compilar, `-race` y `t.TempDir`.

**Estado de la ronda 2:** 2 y 3 resueltas. La 1 está resuelta en parte (ver el hallazgo 1 de abajo).

Hallazgos nuevos, todos en `internal/tools/hl7diff` (el gate). Ninguno toca el código de validación, y desde la ronda 1
ningún hallazgo tocó producción. Verificados leyendo el código:
1. **Media (`match.go:351`):** `given[0]` y `_given[0]` (el mismo ítem) tienen identidades distintas en `taken`, pero el
   mismo dueño proyectado. Un duplicado pasa sin hallazgo.
   - **Corrección propuesta:** contar los duplicados por el dueño normalizado con sus índices, y compartir solo si de
     verdad difieren en un índice omitido.
2. **Media (`match.go:171`):** `choiceOf` acepta `valueCodeableConcept[7]` contra el `value[x]` de HL7 antes de comparar
   índices. Pasa en las tres versiones. Esto **desmiente la equivalencia de M34**.
   - **Corrección propuesta:** comparar el índice aparte, y permitir que falte solo en un primitivo resuelto.
3. **Media (`primitive.go:128`):** `childOf` usa `Type[0].Code` tal cual. Un tipo FHIRPath (`Patient.id`, que es
   `System.String`) corta el recorrido y da un hallazgo falso.
   - **Corrección propuesta:** resolverlo con `primitive.FHIRTypeOf`.

Por la regla de 3 rondas, no se abre una cuarta: se consulta al usuario.

**Decisión del usuario (21-12-2026): corregir y cerrar.**
- Las 3 se corrigen con test primero y se repiten todas las mutaciones.
- Siguen `make check` y `compare-baseline`, y se cierra sin una cuarta ronda.

**Corrección de la ronda 3 (Sonnet, 21-12-2026).** Cada test falló antes de su corrección. `make check`, el paquete
`hl7diff` completo y `-race` en verde.
1. `TestChoiceDiscardShadowSpellingIsTheSameOwner`:
   - `discardIdentity` usa el dueño normalizado (`ComparableGoLocation`) con sus índices;
   - `sharesRow` comparte solo si los dueños normalizados difieren y su `projectOwner` es igual.
2. `TestChoiceDiscardTypedChoiceIndexMustMatch` (R4, R4B y R5): `sameOwner` compara el nombre del choice y el índice por
   separado. Que falte un índice solo se acepta en un ítem primitivo resuelto.
3. `TestChoiceDiscardShadowIndexThroughFHIRPathTypedElement` (R4, R4B y R5): `childOf` usa `primitive.FHIRTypeOf`.
   Verifiqué que `Patient.id` es `http://hl7.org/fhirpath/System.String` en los tres cores embebidos.

## 19. Cierre (paso 9, 21-12-2026)

- **Mutaciones finales** (`step8-r3/muts.txt`): 36 de 40 detectadas.
  - **M24, M35 y M38 son defensas redundantes contra un duplicado:** `discardIdentity` con `taken`, y el `a != b` de
    `sharesRow`. Cada una enmascara a la otra. Combinadas (M35+M38 y M35+M24), las detecta
    `TestChoiceDiscardShadowSpellingIsTheSameOwner`.
  - **M34 es equivalente,** ahora que `sameOwner` compara el índice aparte. El contraejemplo de la ronda 3
    (`valueCodeableConcept[7]`) ya no pasa `sameOwner` (lo detecta M36).
- **`compare-baseline BASE=main`** (`step9/compare-baseline.txt`, 188 s, RSS 699 MB): cambian los mismos 4 grupos que en el
  paso 7. Los otros 58 son idénticos.
- **`hl7diff run` contra HL7 7.0.8 en esos 4 grupos** (`step9/hl7run.txt`): los 4 dan PASS, con 0 hallazgos y 0
  divergencias declaradas. Hay 14 errores inexplicados menos.
- **`GOTOOLCHAIN=go1.25.13 make check`**: exit 0, lint con 0 avisos (`check.txt` del scratchpad final; los tests salieron
  de la caché de Go, sin cambios de código desde la corrida completa del subagente de la ronda 3).
- **ADR-008:** [docs/adr/ADR-008-choice-variant-selection.md](../adr/ADR-008-choice-variant-selection.md).
- **Code review:** 3 rondas sin converger. La ronda 3 dejó 3 medias, todas en el gate (`hl7diff`), corregidas por decisión
  del usuario sin una cuarta ronda.
- **Pendiente fuera de esta pieza:**
  - el borrador F de un issue para HL7 (`manifest/hl7-issue-draft-F.md`), que publica el usuario;
  - que `hl7diff` avise cuando una divergencia declarada ya no aplica;
  - retomar ele-1 con un plan más chico, y después `Primitive_ValueExt`.
