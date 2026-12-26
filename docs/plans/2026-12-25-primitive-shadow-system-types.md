# Pieza previa de ele-1: las sombras `_id` y `_url` de los elementos de tipo `System.*`

Estado: plan v4 (§8.2) aprobado por Roberto el 25-12-2026, sin otra ronda de plan. Issue #244. Pieza cerrada: el code review convergió en la ronda 3 (§11.5); cierre en §12. D1 decidida por Roberto: (iii).
Origen: ronda 1 del plan v11 de ele-1 (`2026-12-10-ele1-unknown-only.md` §24.7–§24.9, rama `fix/ele1-unknown-only`).
Aprobado por Roberto el 25-12-2026: (a) pieza previa en main; `Normalize` conserva lo que la especificación no permite y
`Validate` lo informa con un diagnóstico propio.

## 1. Revisión previa

### 1.1 El defecto
`shadowedElement` (`pkg/structural/structural.go:441`) acepta `_x` solo si el tipo del elemento es primitivo según
`Registry.IsPrimitiveType`, que no reconoce los códigos `http://hl7.org/fhirpath/System.*`. Esos son los tipos de
`Resource.id`, `Element.id` y `Extension.url` en R4, R4B y R5. Por eso main (y v2.3.0, verificado en el tag `9605fcae`) da
«Unknown element '_id'» o «'_url'» y deja el valor en el modelo. `Registry.IsPrimitiveTypeCode` ya los reconoce y lo usan
otras fases (`shape.go:69`, `primitive.go:484`, `typerules`, `slicematch`, `constraint`).

Barrido del núcleo (ele-1 §24.7.2: 3699 objetos con todos los hijos, cada variante de choice y la sombra de cada primitivo):
la única desconocida falsa de main es `_id`.

### 1.2 Especificación (citas literales; R4/R4B por lectura con agente, R5 y build por `curl`)
| Elemento | Texto | Snapshot |
|---|---|---|
| `Resource.id` | Ninguna versión ni la build actual restringe extensiones. Aplica la regla general de json.html#primitive | `System.String`, sin `representation` |
| `Element.id` | R4/R4B element.html#id y R5 types.html: «The id element does not have extensions itself». R5 datatypes.html y extensibility.html: «Extensions are not allowed on Extension.url or on Element.id; see ElementDefinition.representation» | `representation: xmlAttr` |
| `Extension.url` | R5 (cita anterior). R4/R4B: nada; R5 remite a `representation` | `representation: xmlAttr`, `fixedUri` en cada extensión |

### 1.3 HL7 7.0.10 (matriz `evidence/2026-12-25-shadow/matrix.txt`, 16 casos × 3 versiones, generados por `cases.py`)
- **`Resource.id`:** lee `_id` como la sombra del `id`.
  - Valida su forma: `{}` da «Object must have some content»; un arreglo da «must be an object, not an Array»; una propiedad
    desconocida da «Unrecognized property»; `_id` sin `id` da «Invalid Resource id».
  - Con una extensión que resuelve (data-absent-reason) da `FHIR_RESOURCE_ID_CANT_BE_EXTENDED`: «Extensions are not allowed on
    Resource.id». Pasa en la raíz, en `contained` y en `Bundle.entry.resource`.
  - Con una extensión que no resuelve, solo informa que no la encuentra.
  - Origen de la regla: `InstanceValidator.checkExtensionContext` compara `ElementDefinition.base.path` con el literal
    `"Resource.id"`. La agregó el commit bb6b7497 (21-05-2026, mensaje sin relación) con la fecha de regla «2026-05-20», y
    811bcf7c renombró el mensaje. No cita la especificación. El único respaldo público encontrado es un mensaje de 2022 en
    chat.fhir.org («You also can't extend Resource.id»).
- **`Element.id`** (backbone, tipo de datos, extensión):
  - lee `_id` como extensiones del `id`, valida la extensión anidada y **no informa** que la especificación lo prohíbe;
  - candidato a defecto de HL7.
- **`Extension.url`:** da «No extensions allowed, as the specified fixed value doesn't contain any extensions». La regla viene
  del `fixedUri`, no de `xmlAttr`. main ya da el mismo diagnóstico, además del falso «Unknown element».

### 1.4 gofhir/server (congelado)
`internal/fhircontext/registry.go:726-750` trata los tipos `System.*` como primitivos al navegar. No valida sombras: no hay
nada que tomar para `Validate`. Descarte.

### 1.5 Decisiones antes del plan
**D1, `Resource.id` con extensiones.** La especificación no lo prohíbe; HL7 sí, con un literal sin cita.
- **(i) Diferencia deliberada:** gofhir acepta `_id` en `Resource.id`, valida su forma y su extensión, y no da el error de HL7.
  Queda documentada con esta evidencia.
- **(ii) Adoptar la regla de HL7 por ADR,** con el literal `Resource.id` justificado por la referencia, sin sección de la
  especificación.
- **(iii) Preguntar primero a HL7** (Zulip o Jira) y mientras tanto aplicar (i).

**Recomendación: (iii).** La carta pide fuentes oficiales para lo hardcodeado, y aquí la regla no está escrita.

**Lo que no depende de D1:**
- `_id`/`_url` sobre un elemento con `representation: xmlAttr` da un error propio («extensions are not allowed on an element
  represented as an XML attribute»), derivado del snapshot, en las tres versiones.
- `Normalize` conserva el valor. La diferencia con HL7 en `Element.id` es un defecto de HL7 y se redacta su reporte (sin
  publicarlo).
- La forma de `_id` (objeto, no vacío, propiedades conocidas) se valida como en cualquier sombra.

**D1 decidida por Roberto el 25-12-2026: (iii).** gofhir acepta extensiones en `Resource.id` y se le pregunta a HL7 de dónde
sale la regla (borrador en §3.1, sin publicar).

### 1.6 Inventario de `representation` en los snapshots (medido)
- En los packages embebidos de R4, R4B y R5 (core, extensions, terminology), cada elemento cuya `base.path` es `Element.id` o
  `Extension.url` lleva `xmlAttr`. No hay ninguno sin la marca.
- Los demás `xmlAttr` son los `*.value` de los primitivos, que no son propiedades JSON, y `xhtml.value` usa la representación
  `xhtml`.
- La regla se deriva del snapshot sin un solo nombre de elemento.

## 2. Plan v1

### 2.1 Alcance
1. **Reconocer la sombra de un primitivo `System.*`.**
   - `shadowedElement` usa `Registry.IsPrimitiveTypeCode`, que ya reconoce `System.*` y que usan las demás fases, en vez de
     `IsPrimitiveType`.
   - Así, `_id` en `Resource.id`, en `Element.id` (de un backbone, un tipo de datos, una extensión o una sombra) y `_url` en
     `Extension.url` dejan de ser «Unknown element».
   - Su forma y su contenido se validan como los de cualquier sombra (`checkShadowShape`, `validateShadowContent`): objeto o
     arreglo según el elemento, no vacío, propiedades conocidas, y la extensión anidada validada por su fase.
2. **Elemento representado como atributo XML.**
   - Si la definición del elemento sombreado tiene `representation` con `xmlAttr`, `validateShadow` informa un diagnóstico
     nuevo y sigue validando la forma y el contenido. El valor no se quita.
   - Diagnóstico: `STRUCTURE_SHADOW_ON_XML_ATTRIBUTE`, error, `IssueType structure`.
     - Texto: `Element '{element}' is represented as an XML attribute and cannot have an id or extensions`.
     - Expresión: la del elemento base (`Patient.name[0].id`), como HL7 ubica los errores de una sombra.
   - Fuente: R4/R4B element.html#id, y en R5 types.html, datatypes.html y extensibility.html: «Extensions are not allowed on
     Extension.url or on Element.id; see ElementDefinition.representation».
   - Se aplica a cualquier `_x` (también uno con solo `id`): un atributo XML no tiene ni `id` ni extensiones.
3. **Registro:** `ElementDefinition` gana `Representation []string` (`json:"representation,omitempty"`). Es un campo nuevo del
   API público, aditivo.

### 2.2 Fuera
- La regla de HL7 sobre extensiones en `Resource.id` (D1): diferencia deliberada mientras HL7 no responda (§3.1).
- #199 (los valores primitivos dentro de `_x`), ele-1 y #239, y las `contentReference`.
- Otros valores de `representation` (`xhtml`, `typeAttr`, `cdaText`): no tienen sombra JSON.

### 2.3 Criterio de salida (cada punto con un comando en el repo)
1. **Matriz de HL7** (`docs/plans/evidence/2026-12-25-shadow/`): 16 casos × 3 versiones, más los nuevos de §2.4. Cada issue
   de HL7 tiene su par en gofhir, por ruta escrita y clase, contando repeticiones (multiconjunto). Las únicas diferencias
   permitidas son las de §2.5, acotadas por versión, caso, ruta y cantidad.
2. **Barrido del núcleo** (el `sweep.py` de ele-1 §24.7, llevado a un test con los snapshots embebidos): 0 «Unknown element»
   en R4, R4B y R5.
3. **Ejemplos oficiales de R4, R4B y R5:** los informes de main y de la rama son iguales salvo en ejemplos que escriben `_id`
   o `_url`, y esos se listan con su cambio.
4. `make check` en verde.

### 2.4 Tests primero (esperados desde HL7 o la especificación; las tres versiones)
- **Tabla de casos en `pkg/validator`.** Cada caso cita la sección de la especificación.
  - `Resource.id`: raíz, `contained`, `Bundle.entry.resource`, `Parameters.parameter.resource`.
  - `Element.id`: backbone, tipo de datos, extensión, y `_id` dentro de una sombra (`_active.{"id":..,"_id":..}`).
  - `Extension.url`.
  - Formas inválidas: `{}`, arreglo, propiedad desconocida, `_id` sin `id`, `_id` con solo `id`.
  - Control: `_active`.
- **Metamórfico:** `_id` con una extensión de URL desconocida informa la extensión igual que el control `_active`, con la ruta
  de HL7 (`Patient.id.extension[0]`).
- **`Normalize`:** después de normalizar, el `_id` y el `_url` siguen en el modelo en los casos válidos y en los de §2.1.2.
- **Barrido:** el test del criterio 2.

### 2.5 Diferencias con HL7, previstas y acotadas
| Caso | HL7 7.0.10 | gofhir | Clase |
|---|---|---|---|
| `Resource.id` con una extensión que resuelve | `FHIR_RESOURCE_ID_CANT_BE_EXTENDED` | nada | deliberada (D1); el texto no lo prohíbe; pregunta a HL7 en §3.1 |
| `_id` en `Element.id` | nada | `STRUCTURE_SHADOW_ON_XML_ATTRIBUTE` | defecto de HL7 (element.html#id); reporte en §3.2 |
| `_url` en R4 y R4B | solo el error del valor fijo | ese error y `STRUCTURE_SHADOW_ON_XML_ATTRIBUTE` | deliberada: R5 lo escribe y remite a `representation`, que R4 y R4B también tienen |
| `_url` en R5 | solo el error del valor fijo | igual que en R4 y R4B | igual que en R4 y R4B, con el texto explícito de R5 |

### 2.6 Mutaciones (en una copia; cada una debe hacer fallar algún test)
- M1: volver a `IsPrimitiveType`.
- M2: quitar la regla `xmlAttr`.
- M3: que la regla `xmlAttr` quite el valor.
- M4: que la regla salga de un nombre (`Element.id`) en vez de `representation`, con un elemento propio de un modelo lógico
  marcado `xmlAttr`.
- M5: ignorar el contenido de la sombra (`validateShadowContent` no se llama).
- M6: que el comparador de la matriz cuente conjuntos en vez de multiconjuntos.

### 2.7 Regla 5, dependencias y riesgo
- **Regla 5:** sin excepciones nuevas. La regla sale de `representation` y el tipo, de `IsPrimitiveTypeCode`, que ya existe.
  Sin dependencias nuevas.
- **Riesgo:** los recursos que hoy escriben `_id` en la raíz pasan de un error a válidos, y los que lo escriben en un
  `Element.id` cambian de diagnóstico. El criterio 3 lo mide en los ejemplos oficiales.

## 3. Reportes redactados (sin publicar)

### 3.1 Pregunta a HL7 (Zulip #implementers o Jira FHIR-I)
> Are extensions on Resource.id allowed? The validator (7.0.10, `InstanceValidator.checkExtensionContext`, rule dated
> 2026-05-20) reports `FHIR_RESOURCE_ID_CANT_BE_EXTENDED` for `{"resourceType":"Patient","id":"p1","_id":{"extension":[...
> data-absent-reason ...]}}` in R4, R4B and R5. resource.html#id, json.html#primitive and extensibility.html (R4, R4B, R5 and
> the current build) do not say Resource.id cannot be extended, and unlike Element.id the element carries no
> `representation: xmlAttr`. Is there a ruling we can cite, and should the specification say so?
>
> The only reference we found is the change that added the rule (PR #2455, "2026 05 gg comparisons", with no
> description; commit bb6b74973).
>
> Related: `{"resourceType":"Patient","_id":{"extension":[... data-absent-reason ...]}}` (a shadow with no value) gets
> "Invalid Resource id: Invalid Characters ('null')" in R4, R4B and R5. json.html#primitive allows a primitive with
> extensions and no value, and the validator accepts it elsewhere (`_birthDate`, `_language`, `_implicitRules`,
> `meta._versionId` get no such error). Is Resource.id meant to be the exception?

### 3.2 Defecto de HL7: `_id` en `Element.id`
> `{"resourceType":"Patient","name":[{"id":"n1","_id":{"extension":[...]},"family":"F"}]}` validates without an error in
> R4, R4B and R5 (7.0.10). element.html#id says "The id element does not have extensions itself", and R5 extensibility.html
> says "Extensions are not allowed on Extension.url or on Element.id; see ElementDefinition.representation". Expected: an
> issue on Patient.name[0].id.
>
> The same happens with the id of a primitive's own shadow: `{"resourceType":"Patient","active":true,"_active":{"id":"a1",
> "_id":{"extension":[...]}}}` validates without an error. Expected: an issue on Patient.active.id.

Antes de publicarlos, buscar duplicados en `hapifhir/org.hl7.fhir.core` y en Zulip.

**Duplicados, búsqueda del 25-12-2026:**
- **`hapifhir/org.hl7.fhir.core`, issues y PRs.** Se buscó:
  - `"Element.id" extension`;
  - `"_id" extension validator`;
  - `xmlAttr extension`;
  - `FHIR_RESOURCE_ID_CANT_BE_EXTENDED`;
  - `"Invalid Resource id" null`;
  - `id element does not have extensions`.

  Solo aparece el PR #2455, que agregó la regla sin discutirla.
- **Zulip (chat.fhir.org) y Jira de HL7:** sus API exigen sesión, y los buscadores web no indexan los mensajes. Sigue sin verificar: la búsqueda tiene que hacerla Roberto con su cuenta.
  - Términos sugeridos: `FHIR_RESOURCE_ID_CANT_BE_EXTENDED`, `extend Resource.id`, `Element.id extension`, `xmlAttr`.
  - El único respaldo público conocido de la regla es el mensaje de 2022 («You also can't extend Resource.id»).
- **Antecedentes en §3.1** (sugerencia de planes-44): se citan el PR #2455 y el mensaje de 2022.
  - El mensaje se conoce por un resumen de búsqueda web: no se guardó su enlace ni se leyó el hilo.
  - Roberto no busca en Zulip (25-12): se quitó la mención del mensaje de 2022 y la pregunta va como issue en `hapifhir/org.hl7.fhir.core`, donde sí se buscaron duplicados. El defecto de §3.2 se corrige nosotros con un PR en core y otro en fhir-test-cases, que siguen el flujo de los fixes anteriores.

## 4. Ronda adversarial 1 (Codex, 25-12-2026) y observaciones de planes-44

**Cómo se verificó.** Con un prototipo en una copia de scratch: main con `shadowedElement` cambiado a `IsPrimitiveTypeCode`,
contra HL7 7.0.10 y main, en 24 casos × 3 versiones. Los 8 casos nuevos usan una URL desconocida fuera de `example.org`
(`evidence/2026-12-25-shadow/matrix-round1.txt`).

### 4.1 Hallazgos de Codex
1. **Alta, confirmada: la extensión dentro de `_id` queda sin validar.**
   - Con el prototipo, una extensión de URL desconocida en `_id` no da ningún diagnóstico, en `Resource.id`, en `Element.id`,
     en `_given[1]._id` y en `Questionnaire.item.item._id`. En `_active` da «Unknown extension», y HL7 la informa en las cuatro.
   - Causa: `Registry.TypeChildrenOf` (`instance_children.go:296`), que usa la fase de extensiones, y la búsqueda de
     `constraint` (`tree.go:755`) llaman a `GetByType` con el código `http://hl7.org/fhirpath/System.String`, y no hay
     definición con ese tipo.
   - Aceptado: el plan v2 resuelve el tipo FHIR desde la extensión `structuredefinition-fhir-type`.
2. **Alta, aceptada en parte: `xmlAttr` justifica menos de lo propuesto.**
   - R5 lo dice en `ElementDefinition.representation.definition`: «No extensions are allowed on elements with a representation
     of 'xmlAttr', no matter what FHIR serialization format is used». Solo habla de extensiones.
   - R4 y R4B no tienen esa frase. En R4 y R4B, solo `Element.id` es explícito (element.html#id).
   - **Plan v2:**
     - el diagnóstico sale solo si `_x` trae `extension` o `modifierExtension`;
     - un `_x` con solo `id`, o `{}`, queda como cualquier sombra: lo informa la forma, o nada;
     - en R4 y R4B, aplicarlo más allá de `Element.id` es una **inferencia declarada**: el significado del código `xmlAttr` no
       cambió entre versiones, y R5 lo aclara.
3. **Alta, confirmada: dos resultados de HL7 no estaban clasificados.**
   - `_id` con data-absent-reason y sin `id`: HL7 da «Invalid Resource id: Invalid Characters ('null')» además de la regla de
     D1. Lee como «null» el valor que falta, pero json.html#primitive permite un primitivo con solo extensiones. Se clasifica
     como defecto de HL7 y queda acotado.
   - La URL de ejemplo: HL7 agrega «Example URLs are not allowed». Ya está aislado con la URL `unknown.test`.
4. **Alta, verificada: no es de esta pieza.**
   - `"_id": null` hace que se quiten el `id` y el `_id`. Lo mismo pasa hoy con `_active: null` y `_family: null`
     (`shape.go`), para cualquier primitivo. HL7 da el mismo error en la misma ruta.
   - `{"zz":1}` se informa en `Patient._id.zz`, como hoy `_active.zz` en `Patient._active.zz`, y HL7 lo informa en
     `Patient.id`.
   - Las dos son diferencias previas y comunes a todas las sombras: quedan como diferencias conocidas acotadas en la matriz,
     y fuera.
5. **Media, aceptada: el prefijo `System.` acepta cualquier código.**
   - El tipo FHIR sale de `structuredefinition-fhir-type`. Medido en los tres núcleos, ese tipo es `Resource.id`
     `string/id/id`, `Element.id` `string/id/string` y `Extension.url` `uri/uri/uri`.
   - Un código `System.*` sin esa extensión no es primitivo para esta regla, y hay un test con un modelo lógico.
6. **Media, aceptada: oráculos débiles.**
   - Se agregan `_valueQuantity` (negativo), `_valueString` (positivo), `_given` con un ítem nulo antes,
     `Questionnaire.item.item` y la ruta completa en `Parameters.parameter.resource`.
   - M6 inyecta un duplicado de un solo lado.

### 4.2 Observaciones de planes-44 (verificadas)
- **`xmlAttr` en general:** lo cubre el punto 2.
- **Snapshots sin `representation`:** el comentario de `representation` dice «profiles must reproduce what the base standard
  does». Si falta, se toma del elemento de `base.path` en la definición del tipo base, con un test de un perfil que lo omite.
- **`_id` con solo `id`:** fuera de la regla (punto 2).
- **Duplicados en HL7:** ninguno. Se buscó con `gh search issues|prs` en `hapifhir/org.hl7.fhir.core`, 7 consultas.
- **§3.2:** «Expected: an issue».

## 5. Plan v2 (reemplaza §2 donde difieren)

### 5.1 Alcance
1. **Tipo FHIR de un código `System.*`.**
   - Una función del registro devuelve el tipo FHIR de un `ElementDefinition.type`: el valor de `structuredefinition-fhir-type`
     si lo tiene, y si no, el código. Generaliza `primitive.extractFHIRType` (`primitive.go:261`), que pasa a usarla, sin
     reescribir en minúsculas.
   - La usan `shadowedElement` (el tipo es primitivo si su definición es `kind = primitive-type`), `TypeChildrenOf` y la
     búsqueda de `constraint`.
2. **Las sombras de un elemento de tipo `System.*`:** se validan como cualquier sombra (forma, contenido y extensiones, por
   sus fases).
3. **Regla `xmlAttr`.**
   - Un `_x` con `extension` o `modifierExtension` sobre un elemento con `representation: xmlAttr` (propia, o del elemento de
     `base.path` si falta) da `STRUCTURE_EXTENSION_ON_XML_ATTRIBUTE`, error, `IssueType structure`.
   - Texto: `Extensions are not allowed on '{element}', which is represented as an XML attribute`.
   - Se informa en el elemento base (`Patient.name[0].id`).
   - El valor no se quita, y sus extensiones se siguen validando.
4. **Registro:** `ElementDefinition.Representation []string`.

### 5.2 Fuera
- D1.
- `_x: null`, que quita también el valor, y la ruta de una propiedad desconocida dentro de `_x` (§4.1.4).
- #199, ele-1 y la severidad de una extensión desconocida (gofhir da advertencia y HL7 error, también en el control
  `_active`: es previo).

### 5.3 Criterio de salida
Como en §2.3. La matriz agrega los casos de §4.1.6, y la tabla de §5.4 reemplaza a la de §2.5.

### 5.4 Diferencias con HL7 previstas
Acotadas por versión, caso, ruta y cantidad.

| Caso | HL7 | gofhir | Clase |
|---|---|---|---|
| `Resource.id` con una extensión que resuelve | `FHIR_RESOURCE_ID_CANT_BE_EXTENDED` | nada | deliberada (D1) |
| `_id` sin `id` en `Resource.id` | «Invalid Resource id … ('null')» | nada | defecto de HL7 (json.html#primitive) |
| `_id` con extensión en `Element.id` | nada | `STRUCTURE_EXTENSION_ON_XML_ATTRIBUTE` | defecto de HL7 (element.html#id; R5 representation) |
| `_url` con extensión, R5 | error del valor fijo | ese error y la regla | deliberada, por el texto de R5 |
| `_url` con extensión, R4 y R4B | error del valor fijo | ese error y la regla | deliberada, por inferencia declarada (§4.1.2) |
| `_x: null`; `{"zz":1}` | ruta del elemento base | ruta del `_x` | previa y común a toda sombra (§4.1.4) |
| severidad de una extensión desconocida | error | advertencia | previa (control `_active`) |

### 5.5 Mutaciones
Las de §2.6, más:
- M7: `TypeChildrenOf` sin resolver el tipo.
- M8: el mismo cambio en `constraint`.
- M9: la regla `xmlAttr` también con un `_x` de solo `id`.
- M10: no tomar `representation` del elemento base.
- M11: `IsPrimitiveTypeCode` por prefijo en vez de la extensión.

## 6. Ronda adversarial 2 (Codex) y segunda tanda de planes-44

Se verificó con un prototipo de `TypeChildrenOf` en la copia de scratch, contra HL7 7.0.10, en 5 casos × 3 versiones
(`evidence/2026-12-25-shadow/round2/`).

### 6.1 Hallazgos de Codex
1. **Alta, confirmada: el contexto de la extensión tampoco resuelve el tipo.**
   - Con `TypeChildrenOf` resuelto, data-absent-reason en `Patient._id` da error de contexto en R4, R4B y R5, aunque su
     contexto es `Element`. Pasa porque `targetNames` (`extension/context.go`) busca los ancestros de `System.String`.
   - Aceptado: el contexto también usa el tipo resuelto. `res-root` debe quedar con 0 errores, por D1.
2. **Alta, aceptada: el resolvedor no debe cambiar el contrato vigente.**
   - Hoy, `extractFHIRType` devuelve el tipo de `structuredefinition-fhir-type`, y si no la hay, `System.X` → `x`. De eso
     dependen `JSONKind` y la coerción de `Normalize`. Ejemplos: un modelo lógico con `System.Boolean` sin la extensión, y
     `xhtml.id` en R4 y R4B.
   - El v3 mueve esa función al registro **sin cambiar su resultado**.
   - `System.Inventado` da `inventado`, que no tiene definición y por eso no es primitivo. Eso cubre §4.1.5 sin cambiar el
     contrato.
3. **Alta, confirmada: §4.1.4 descartaba un cambio observable, pero coincide con HL7.**
   - Con `"id":"b1","_id":null` en un recurso `contained`, HL7 también quita el `id` en las tres versiones: «Resource requires
     an id», «Unable to resolve resource with reference '#b1'».
   - El prototipo lo quita igual, y lo que sigue (`dom-3` en R4 y R4B, nada en R5) es la tabla conocida del plan 2c §1.
   - En `dt-id-null`, HL7 y gofhir informan la misma ruta.
   - Aceptado: se separa la fila de §5.4, y el test comprueba el mapa y el JSON normalizado.
4. **Alta, aceptada: la matriz no estaba completa.**
   - `matrix-round1.txt` imprime R4B y R5 solo cuando difieren de R4, y no lo decía.
   - El v3 versiona el generador con todos los casos, y su comparador escribe las tres versiones.
   - El caso con `example.org` se reemplaza por `unknown.test`.
5. **Media, aceptada: `base.path` no identifica una definición.**
   - El respaldo de `representation` sigue la cadena de `baseDefinition` (canónica), no un nombre de ruta.
   - Test con dos modelos lógicos que comparten `M.code` y difieren en `xmlAttr`.
6. **Media, aceptada: faltaba un oráculo independiente para M8.**
   - Se agrega un perfil con la invariante `id.extension.exists()`, con y sin extensión.
   - Y una invariante dentro de la extensión que falla solo si se recorre.

### 6.2 planes-44 (segunda tanda, medida: `round2/p44*`)
- `_x: null`: la misma ruta que HL7. La diferencia de ruta es solo `{"zz":1}`.
- `_status: null`: HL7 también da la cardinalidad mínima. No es un defecto.
- `_id` sin `id`: HL7 solo falla en `Resource.id`; en `_birthDate`, `_implicitRules` y `meta._versionId` no da nada. Pasa a la
  pregunta de §3.1.

## 7. Plan v3 (reemplaza a §5 donde difieren)

### 7.1 Alcance
1. **El tipo FHIR de un `ElementDefinition.type`.**
   - `primitive.extractFHIRType` pasa al registro como función pública, con el mismo resultado.
   - La usan:
     - `shadowedElement` (el tipo es primitivo si su definición es `kind = primitive-type`);
     - `TypeChildrenOf`;
     - la búsqueda de `constraint`;
     - el contexto de extensión (`targetNames`);
     - `primitive`.
2. **Las sombras de tipo `System.*`:** igual que en §5.1.2.
3. **Regla `xmlAttr`:** igual que en §5.1.3, con un cambio. Si el elemento no trae `representation`, se toma la del mismo
   elemento en la definición de su `baseDefinition`, siguiendo la cadena.
4. **Registro:** igual que en §5.1.4.

### 7.2 Diferencias con HL7 previstas (reemplaza §5.4)
| Caso | HL7 | gofhir | Clase |
|---|---|---|---|
| `Resource.id` con una extensión que resuelve | `FHIR_RESOURCE_ID_CANT_BE_EXTENDED` | nada | deliberada (D1) |
| `_id` sin `id` en `Resource.id` | «Invalid Resource id … ('null')» | nada | va en la pregunta de §3.1 (solo en `Resource.id`) |
| `_id` con extensión en `Element.id` | nada | `STRUCTURE_EXTENSION_ON_XML_ATTRIBUTE` | defecto de HL7 |
| `_url` con extensión (R5 por el texto; R4 y R4B por inferencia) | error del valor fijo | ese error y la regla | deliberada |
| `_x` con una propiedad desconocida | en el elemento base | en `_x.prop` | previa, común a toda sombra |
| severidad de una extensión desconocida | error | advertencia | previa |
| huérfano sin `id` tras `_id: null` | «Resource requires an id» | `dom-3` en R4 y R4B, nada en R5 | previa (plan 2c §1) |

### 7.3 Tests y mutaciones
Los de §2.4, §4.1.6 y §6.1, más:
- `res-root` con data-absent-reason y 0 errores;
- `_id: null` comprobado en el mapa y en el JSON normalizado;
- dos modelos lógicos con `M.code`;
- los perfiles con invariantes de §6.1.6.

Las mutaciones son M1–M11, más:
- M12: el contexto sin el tipo resuelto;
- M13: el resolvedor sin la regla `System.X` → `x`;
- M14: el respaldo de `representation` por `base.path` en vez de `baseDefinition`.

## 8. Ronda adversarial 3 (Codex): no converge; detenido

Las tres rondas se agotaron. Quedan pendientes 2 hallazgos altos y 3 medios, aún sin verificar aquí. Cada uno lleva una
propuesta de resolución que no cambia el diseño. Se espera la decisión de Roberto.

1. **Alta: la matriz no cierra para `contained-idnull`.**
   - HL7 da 5 errores; el prototipo da 4 en R4, 4 en R4B y 3 en R5.
   - §7.2 no lista:
     - `dom-3`, frente a «Resource requires an id»;
     - la ruta de la referencia que no resuelve (`.reference`);
     - un `dom-6` extra.
   - **Propuesta:** son diferencias previas del recurso huérfano y de la ubicación de las referencias, ajenas a las sombras.
     Se agregan a §7.2 como filas previas, acotadas por caso, ruta y cantidad, con la tabla del plan 2c como fuente.
2. **Alta: el resolvedor acepta códigos espurios.**
   - Ejemplo: `System.bOoLeAn` sin `fhir-type` pasa a `boolean`.
   - **Propuesta:** separar el contrato de coerción, que sigue intacto, del de admitir una sombra.
     - Para admitir `_x` hace falta el tipo de `structuredefinition-fhir-type`, que tienen todos los `System.*` medidos de los
       núcleos con sombra JSON posible.
     - Sin la extensión, un `System.*` no admite sombra, y queda como hoy («Unknown element»).
     - Mutación: admitir por la coerción.
3. **Media: una variante de choice restringida por un perfil.**
   - Ejemplo: `_valueString` contra un perfil que limita `value[x]` a `Quantity`.
   - **Propuesta:** test que fija el comportamiento actual de main antes del cambio, y el resolvedor recibe el tipo escrito,
     no `Type[0]`.
4. **Media: el respaldo de `representation` por la cadena de `baseDefinition` pierde el salto al tipo del padre.**
   - Ejemplo: `Extension.extension:code.url` en `codesystem-alternate`.
   - **Propuesta:** si falta en toda la cadena, se busca en la definición del tipo del elemento padre (`Extension` →
     `Extension.url`). Test con ese caso.
5. **Media: el test de contexto no distingue `id` de `string`.**
   - Ejemplo: en R4B y R5, `HumanName.id` es `id` y `Patient.contact.id` es `string`.
   - **Propuesta:** una extensión de prueba con contexto exacto `id`, que exige `EXTENSION_INVALID_CONTEXT` en un camino y no en
     el otro.

### 8.1 Verificación de la ronda 3 (prototipo en scratch y HL7 7.0.10; `evidence/2026-12-25-shadow/round3/`)
1. **Confirmado, y es previo.** Control: el mismo recurso `contained` sin `id` y sin `_id` (`contained-noid`).
   - En el control, main y el prototipo dan lo mismo que en `contained-idnull`: `dom-3` en R4 y R4B y nada en R5 frente a
     «Resource requires an id»; `.reference` frente a la referencia; y falta «The contained resource 'null' is not referenced».
   - Con `_id: null`, el prototipo solo agrega el error de forma, en la misma ruta y con la misma clase que HL7.
   - Las diferencias son previas, demostradas con el control.
2. **Confirmado:** `extractFHIRType` (`primitive.go:304-318`) pasa a minúsculas lo que sigue a `System.`.
   - En los núcleos, un solo `System.*` no tiene `fhir-type`: `xhtml.id` en R4 y R4B (1 de 1811 y 1 de 1821; R5: 0 de 1388).
     Ese elemento no tiene sombra JSON.
   - Observación de planes-44: un perfil de terceros que omita `fhir-type` daría de nuevo el falso «Unknown element» (y con
     #239 se borraría). Por eso el tipo se toma con el mismo respaldo que `representation`.
3. **Riesgo solo de implementación.** `resolveElementDefinition` ya devuelve el tipo escrito de la variante (`baseChoiceType`,
   `structural.go:535-545`), y es un código FHIR, no `System.*`. El resolvedor se aplica solo cuando no hay `resolvedType`.
   Un test lo fija.
4. **Confirmado.**
   - En R4B, `codesystem-alternate` declara `Extension.extension.url` con `xmlAttr`. El snapshot de `Extension` no tiene esa
     ruta (solo `Extension`, `.id`, `.extension`, `.url`, `.value[x]`).
   - Si un perfil la omitiera, la cadena de `baseDefinition` no la encontraría: hace falta el tipo del elemento padre.
5. **Confirmado.** En R4B y R5, `HumanName.id` es de tipo `id` y `Patient.contact.id` es `string`. En R4, los dos son `string`.

### 8.2 Plan v4: el v3 con estas resoluciones (sin otra ronda de plan; espera la aprobación de Roberto)
1. **Matriz.** Las diferencias previas del recurso `contained` sin `id` entran en §7.2 como filas previas, acotadas por caso,
   ruta y cantidad. El control `contained-noid` forma parte de la matriz.
2. **Una sola función del registro**, «propiedad del elemento con respaldo en la base», para `representation` y para el
   `fhir-type` de un tipo `System.*`.
   - Primero toma la del elemento.
   - Si falta, la busca en el mismo elemento siguiendo la cadena de `baseDefinition`.
   - Si tampoco está, la busca en la definición del tipo del elemento padre, con el nombre del hijo.
3. **Admisión de `_x`.**
   - Un elemento `System.*` admite `_x` solo si esa función le da un `fhir-type` que sea un primitivo.
   - La coerción (`System.X` → `x`) no cambia.
   - Un código espurio sin respaldo no admite sombra.
4. **Tests adicionales:**
   - `_valueString` contra un perfil que limita `value[x]` a `Quantity` (se fija lo que hace main);
   - un perfil que omite `fhir-type` y `representation`;
   - un perfil de `codesystem-alternate` que omite `representation` en `extension.url`;
   - una extensión de prueba con contexto `id`: debe dar `EXTENSION_INVALID_CONTEXT` en `Patient.contact.id` y no en
     `HumanName.id` (R4B, R5);
   - en R4, ninguno de los dos.
5. **Mutaciones:**
   - M15: admitir por la coerción;
   - M16: sin el salto al tipo del padre;
   - M17: dos funciones de respaldo que divergen (`representation` sin respaldo).
6. **Code review:** Codex cierra o reporta uno por uno los 5 puntos de §8.

## 9. Paso 5: tests primero (25-12-2026)

**Archivos:**
- `pkg/validator/primitive_shadow_system_types_test.go`;
- `pkg/validator/primitive_shadow_system_types_models_test.go`, con el flag `-shadow-dump` para volcar las definiciones de prueba y repetirlas en HL7;
- `pkg/structural/primitive_shadow_normalize_test.go`.

Los escribió un subagente Sonnet y los verifiqué aquí.

**Rojo contra main 4d933b04** (`evidence/2026-12-25-shadow/step5/red.txt`):
- 12 tests fallan, con 172 líneas `--- FAIL`. Todas fallan por el defecto: «Unknown element '_id'/'_url'», falta el diagnóstico nuevo, falta el error de contexto, o `_id: null` no quita el valor ni la sombra en `Element.id`.
- Pasan, y fijan lo que hace main:
  - los controles `_active` y `ctl-*`;
  - `_valueString` sin perfil y contra un perfil que limita a `Quantity`;
  - un `System.*` sin `fhir-type` o con un código espurio sigue siendo «Unknown element»;
  - la coerción de `System.Boolean`;
  - las invariantes sobre `id.extension`;
  - el control `contained-noid`;
  - los 10 casos de Normalize que conservan la sombra.
- Duración: 5,2 s y 1,1 GB de RSS, en los dos paquetes, con `-run`. El barrido por los snapshots tarda unos 1,1 s.

**Sondas nuevas en HL7 7.0.10** (`step5/hl7in*`, `step5/hl7sum*.txt`; una sola instancia de Java a la vez):
- `_id` dentro de una sombra (`_active._id`): HL7 no da nada. Es el mismo defecto de HL7 que `bb-id`, y gofhir dará la regla `xmlAttr`.
- Con contexto `id`, `Patient.contact.id` da `EXTENSION_INVALID_CONTEXT` en R4, R4B y R5. `HumanName.id` lo da solo en R4, donde es `string`.
- **Errata de §8.2.4:** el plan decía «en R4, ninguno de los dos». Lo correcto, medido y deducible de los tipos, es que en R4 los dos dan el error. El test usa lo medido.

**Casos sin oráculo de HL7.** El esperado sale del plan y de la especificación:
- **Perfil con snapshot sin `fhir-type`:** HL7 da «Unknown type System.String». El esperado sale de §8.2.2.
- **Differential que repite `System.String`:** HL7 lo rechaza («invalid constrained type»). Por eso el perfil lleva un snapshot explícito, copiado del núcleo embebido.
- **Extensión anidada con `_url`:** el test exige el diagnóstico `xmlAttr` y que no haya «Unknown».

**Decisiones del paso 5** (dentro del plan, sin cambiar el diseño):
- **Texto del diagnóstico.** En `Extensions are not allowed on '{element}', …`, `{element}` es el nombre del elemento base (`id`, `url`), no el de la propiedad (`_id`). El test exige exactamente eso.
- **`modifierExtension` dentro de `_x`.** El contenido de `_x` es un `Element`, que no define `modifierExtension`. Por eso:
  - sigue siendo una propiedad desconocida, como hoy en cualquier sombra;
  - la regla `xmlAttr` la dispara solo `extension`.
  - Esto reemplaza «`extension` o `modifierExtension`» de §5.1.3.

## 10. Pasos 6 y 7: implementación y validación (25-12-2026)

**Implementación.** La hizo un subagente Sonnet y yo la revisé. Funciones nuevas:
- `pkg/registry/element_property.go`:
  - `FHIRTypeOf`, que se mueve sin cambios desde `primitive`;
  - `DeclaredFHIRType`, `ResolveTypeCode` e `IsSystemTyped`;
  - `elementProperty[T]`, la única función de respaldo, que usan `ElementRepresentation` y `ElementFHIRType`. Busca en el elemento, después en la cadena de `baseDefinition` (por id y por `base.path`) y por último en el tipo del padre. Tope de 32 saltos.
- `shadowedElement` admite un `System.*` solo si `ElementFHIRType` da un tipo primitivo.
- `reportExtensionOnXMLAttribute` informa en el elemento base, con un error por ítem cuando la sombra es un arreglo.
- `shadowBase`: un `_id` dentro de una sombra se informa en la ruta base (`Patient.active.id`), como lo hace HL7.
- La fase de extensiones valida las sombras de los hijos `id` y `url` de una extensión.
- `childrenOf` no cambia. El cambio que el subagente le había hecho era un mutante equivalente (M7b): con la suite instrumentada, 23.457 llamadas con `Self == nil`, y `TypeChildrenOf` ya resuelve el tipo. Lo revertí.

**Mutaciones** (`evidence/2026-12-25-shadow/step7/mut.log` es la primera corrida; `mut2.log`, la final):
- En la primera corrida sobrevivieron 8: M3, M6, M7b, M16, M17, O2, O3 y O5. Se agregaron tests para cada uno:
  - el contenido de una sombra xmlAttr se valida (M3);
  - un elemento xmlAttr repetido, con un error por ítem (O2 y O5);
  - una metaprueba del comparador multiconjunto (M6);
  - un modelo derivado que solo se resuelve por `base.path` (O3);
  - un elemento que solo se resuelve por el tipo del padre (M16 y M17).
- **Hallazgo:** con un perfil no se llega al salto al tipo del padre, porque la fase estructural baja a la definición del tipo, no al nodo del perfil. El salto solo se alcanza con un modelo lógico.
- **Final:** mueren M1–M17 (salvo M7b, revertido), O1–O5 y A1 (`mut2.log`), además de E1 y E2, los dos atajos de asignación anulados (`step7/mut-e1e2.log`).

**compare-baseline contra 4d933b04** (`step7/same-report.md`, `cs-only-*.txt`; 168 s):
- 60 de los 61 grupos quedan idénticos.
- La única diferencia es que desaparece el falso «Unknown element '_id'» de `us_r5_t1` en R5. Es esperada.
- Ningún ejemplo oficial ni IG cambia.

**Costo** (`step7/bench-report.md`; `bench-report2.md` y `evidence/2026-12-25-1539-bench-compare-4d933b04a104/`):
- **Primera medición:** las asignaciones subían de +1,1 % a +2,2 %. Hubo tres causas:
  - `ResolveTypeCode` en `constraint.valueType` daba a `Resource.id` la capa de su tipo (`ele-1` en cada recurso);
  - `elementvalues.Of` corría por cada hijo de cada extensión;
  - el mapa `shadowBase` se armaba en cada sombra.
- **Correcciones:**
  - `typeLayerOf` no evalúa un `System.*` sin sombra;
  - `hasShadowOf` y `hasShadowKey` saltan el trabajo cuando no hay ninguna clave `_x`.
- **Cifras reales** (observación de planes-44):
  - `bench-report2.md` es la segunda medición, hecha antes de la última corrección. Profiled/patient: 6,301k → 6,308k asignaciones por operación (+0,11 %, p=0,002). `ValidatorCreation`: +0,37 %.
  - La medición final, después de `hasShadowOf` y `hasShadowKey` (`step7/base6.txt`, `head6.txt`, `benchstat-final.txt`, `-count=6`, solo los dos benchmarks afectados):
    - Profiled/patient: 6,301k → 6,301k (todas las muestras iguales).
    - Profiled/extension-values: 26,50k → 26,49k (`~`, p=0,567).
    - Bytes por operación: `~`.
  - Los tiempos de esa corrida no son comparables, porque no se intercalaron.
  - `ValidatorCreation` no se volvió a medir: la última corrección no toca la creación, así que su +0,37 % sigue siendo la cifra vigente.

**`make check`:** pasa con exit 0, en unos 4 min.

## 11. Code review (Codex)

### 11.1 Ronda 1 (25-12-2026)
Hallazgos, verificados aquí:
1. **Alta, confirmado:** el cambio borra `primitive.FHIRTypeOf`, que es exportada en la v2 (`git show 4d933b04:pkg/primitive/jsonkind.go:37`). Se restituye como un envoltorio que llama a `registry.FHIRTypeOf`.
2. **Media, confirmado por lectura:** `ResolveTypeCode` (contexto, `constraint`, `TypeChildrenOf`) lee solo el `fhir-type` del propio nodo, mientras que la admisión usa el respaldo en la base. Con un perfil sin `fhir-type`, la búsqueda posterior obtiene `string` por la coerción en vez del tipo heredado `id`. Primero un test que falle, después la corrección con una sola fuente.
3. **Media:** el test del choice restringido a `Quantity` acepta un error ajeno. Pasará a exigir el multiconjunto exacto que da HL7.
4. **Media:** la comparación de `contained` filtra `dom-6` y oculta su cantidad. Se incluye en la comparación.
5. **Baja:** la regex del diagnóstico acepta el nombre de elemento equivocado. Pasa a comparar el texto completo de cada caso.

Puntos de §8, según Codex:
- Cerrados: 1, 2, 4 y 5.
- Abierto: 3, que se resuelve con el hallazgo 3.

Salvedad: el sandbox de Codex no pudo crear la caché de build, así que verificó con `go doc`, sondas en memoria y la evidencia. Correcciones en curso (Sonnet).

### 11.2 Correcciones de la ronda 1
1. **`primitive.FHIRTypeOf` vuelve,** como un envoltorio que llama a `registry.FHIRTypeOf`. Comparé `go doc -all` de los 7 paquetes tocados contra 4d933b04: no falta ningún símbolo exportado y solo hay agregados en `registry`.
2. **`ResolveTypeCode` pasa a ser un método de `*Registry`.**
   - Para un código `System.*` usa `ElementFHIRType`, la misma fuente que la admisión. Si no encuentra nada, recurre a `FHIRTypeOf`.
   - El test que fallaba antes de corregir es `TestResolveTypeCodeInheritsTheFHIRType` (`evidence/.../cr1/red.txt`): daba `string` donde se esperaba `id`.
   - Con una validación completa no se puede observar: la fase de extensiones recorre la definición del núcleo, no la del perfil.
3. **El choice restringido** exige exactamente `STRUCTURE_TYPE_NOT_ALLOWED` en `Observation.valueString`, con `_valueString` y sin él, que es lo que da HL7 (`step5/hl7sum.txt`).
4. **La comparación de `contained`** cuenta las dos `dom-6`.
5. **El diagnóstico** se compara con su texto completo en cada caso.

**Mutaciones** (`step7/mut3.log`): 26 mutantes, todos muertos.
- Se agregaron dos: M18, el flujo que ignora el respaldo en la base, y M19, `dom-6` oculta.
- M7b ya no aplica, porque `childrenOf` quedó como en la base.

**Asignaciones** (`cr1/benchstat*.txt`, `-count=6`, contra una copia limpia de 4d933b04 hecha con `git archive`):
- Profiled/patient: 6.301 → 6.301 asignaciones por operación.
- Profiled/extension-values: 26.494 → 26.494.
- PatientWithData: 1.741 → 1.741.
- Observation: 1.343 → 1.342.
- No cambian de forma significativa ni los bytes ni el tiempo por operación.

**Salvedad sobre la medición de §10 (`step7/base6.txt`):** se hizo con `copyB`, cuya HEAD es 4d933b04 pero cuyo árbol tenía los cambios de la rama. Por eso no vale como base. La cifra válida es la de `cr1/`.

**`make check`:** exit 0.

### 11.3 Ronda 2 (25-12-2026)
**Los 5 hallazgos de la ronda 1 quedan cerrados, y también el punto 3 de §8.** Con eso, los 5 puntos de §8 quedan cerrados. El sandbox de Codex volvió a negar la caché de build, así que verificó con el código fuente, los logs de mutaciones y la evidencia de HL7.

Hallazgos nuevos:
1. **Media, aceptado.** Los topes de 32 saltos en `elementProperty` e `inBaseChain` dan la coerción, `string` en vez de `id`, con una cadena de 32 perfiles o más.
   - Es improbable, pero la corrección es barata: detectar ciclos por identidad.
2. **Media, confirmado por lectura.** `ResolveTypeCode` desreferencia `node` siempre, así que `TypeChildrenOf(nil, "Quantity")` entra en pánico.
   - En 4d933b04 funcionaba, porque la condición cortaba antes cuando `typeCode != ""`.
   - Es una regresión de la API pública.
3. **Baja, se registra y no bloquea.** En `TestPrimitiveShadowContextOfAProfileThatOmitsTheFHIRType`, los casos con el perfil dan lo mismo que el control.
   - La fase de extensiones recorre la definición del núcleo (§11.2.2), así que ese test solo protege que el perfil no cambie el resultado.
   - La cobertura del perfil la da el test unitario de `pkg/registry`.

Las correcciones de 1 y 2 están en curso (Sonnet), con los tests primero.

### 11.4 Correcciones de la ronda 2
- **`ResolveTypeCode`.**
  - Un `typeCode` que no es de FHIRPath ni vacío vuelve sin tocar `node`.
  - Un `node` o un `Def` nil devuelven `typeCode`.
  - Test: `TestTypeChildrenOfNilNode`, que exige los hijos de Quantity (datatypes.html#Quantity).
- **Sin topes de saltos.** `elementProperty` e `inBaseChain` cortan los ciclos por identidad, con `visited[T]`: 8 elementos en la pila y después un slice.
  - Tests: `TestResolveTypeCodeLongBaseChain`, con 40 perfiles en las tres versiones; `TestResolveTypeCodeBaseCycleTerminates`; `TestResolveTypeCodeBaseChainWithoutTheElement`.
- **Rojo antes de corregir** (`cr2/red.txt`): la cadena larga da `string` en las tres versiones, y el nodo nil entra en pánico.
- **Mutaciones:** `cr2/mut.log` corre los 31 mutantes: mueren 29, y N3 y N4 sobreviven con los primeros tests. `cr2/mut2.log` repite esos dos y otros 3 después de agregar `TestResolveTypeCodeBaseChainWithoutTheElement`: los 5 mueren. Se actualizaron O4 y M17. M7b ya no aplica.
- **Asignaciones** (`cr2/benchstat*.txt`), contra una copia limpia de 4d933b04: Profiled/patient 6.301 y PatientWithData 1.741, sin diferencia significativa.
- **`make check`:** exit 0. La primera corrida falló por `misspell` en un comentario, que se corrigió.

### 11.5 Ronda 3 (25-12-2026): converge
- Codex dio por cerrados los dos hallazgos medios de la ronda 2.
- Esta vez corrió los tests, con `GOCACHE=$(mktemp -d)`.
- Además probó, en sondas aparte:
  - ciclos que pasan por el salto al tipo del padre: un modelo cuyo tipo es él mismo, y dos modelos en ciclo;
  - nodos nil en cada rama.
- La búsqueda heredada no asigna memoria: 0 asignaciones por llamada.
- No encontró defectos nuevos. El hallazgo bajo de la ronda 2 queda registrado (§11.3).
- **Converge**, sin hallazgos de severidad media o mayor.

## 12. Cierre
- **`make check`:** exit 0 sobre el código final. El código que revisó la ronda 3 es idéntico al del worktree (`diff -rq` sin docs).
- **Puntos abiertos en §8:** los 5 están cerrados (§11.1–§11.3).
- **Comparaciones:**
  - `compare-baseline` contra 4d933b04: solo cambia lo esperado (§10).
  - Mutaciones: todas muertas (§10, §11.2, §11.4).
  - Asignaciones: iguales a la base (§11.2, §11.4).
- **Sin publicar** (cada uno espera la aprobación de Roberto):
  - la pregunta a HL7 sobre `Resource.id` (§3.1);
  - el defecto de HL7 de `_id` en `Element.id` (§3.2).
- **Sigue:** retomar ele-1 (#239) cuando esta pieza esté en main.

## 13. Publicaciones en HL7 (25-12-2026)
- **§3.1, pregunta sobre `Resource.id`:** publicada como issue, con la aprobación de Roberto: https://github.com/hapifhir/org.hl7.fhir.core/issues/3000.
  - Se publicó en GitHub y no en Zulip, porque la regla solo existe en el código del validador y ahí sí se buscaron duplicados.
  - Texto: `scratchpad/hl7F/resid/issue.md`.
- **§3.2, defecto de `Element.id`:** publicado con la aprobación de Roberto (25-12), sin merge:
  - issue https://github.com/hapifhir/org.hl7.fhir.core/issues/3003;
  - corrección https://github.com/hapifhir/org.hl7.fhir.core/pull/3004 (rama `fix-extensions-on-xml-attribute` del fork);
  - casos https://github.com/FHIR/fhir-test-cases/pull/370 (36 casos `xmlattr-*`, 12 por versión).
  - La regla está en `InstanceValidator.checkChildByDefinition`, en la rama de los hijos `Extension`, antes de resolver la URL. Lee `representation` de la definición del contenedor y reporta en la ruta de cada extensión, con un texto que no depende de la definición usada.
  - `ValidationTests` completa (1473 casos): master falla 27, exactamente los nuevos; con la corrección, 0.
  - Ronda adversarial con Codex, 3 rondas, convergió en la tercera:
    - Ronda 1: la regla solo se disparaba con URL resuelta y cortaba las demás revisiones; se corrigió.
    - Ronda 2: errores duplicados bajo un perfil, y hermanas con la misma URL que colapsaban; se corrigió.
    - Ronda 3: dos detalles de texto, corregidos.

## 14. Merge (26-12-2026)

- #245 se integró en main como `d2c637cb` (squash, con aprobación de Roberto); el CI de main quedó en verde (CI, Release, Deploy Documentation).
- La rama de ele-1 (`fix/ele1-unknown-only`) integró main con un merge (`133c0ba3`). La línea base de main del manifiesto de ele-1 cambió en 3 filas (`probes-codex/patient-mixed.json`, una por versión): `name[10]._id: {}` ya no da «Unknown element» sino `STRUCTURE_EMPTY_OBJECT` en `name[10].id`, como HL7 («Object must have some content»).
