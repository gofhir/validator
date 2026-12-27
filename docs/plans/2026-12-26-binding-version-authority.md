# #249: el binding reenvía la versión del Coding a la Authority

Issue: gofhir/validator#249. Rama `fix/binding-version-authority`, desde `69ccb0e7` (main con #248).

## 1. Revisión previa (paso 1)

**Qué pasa hoy.** Las dos consultas de pertenencia del binding con un Coding con system llaman a
`ResolveCodeInValueSet` con `LookupOptions{CodingVersion: version}` (`pkg/binding/binding.go:597`, en
`codingInValueSet`, el camino del CodeableConcept, y `:719`, en `validateCodingBinding`, el Coding suelto).
`CodingVersion` no llega a la Authority (#248, §8): la Authority recibe `SystemVersion == ""`. En cambio:
- `checkCodingAgainstCodeSystem` (`binding.go:267`) envía `SystemVersion`;
- `memberOf()` (`pkg/constraint/terminology_adapter.go:76`) envía `SystemVersion: version, CodingVersion: own`.

El mismo Coding se decide en contextos de versión distintos según el camino. Lo fija hoy el test M10 de #248
(`pkg/binding/version_authority_test.go`), que afirma `SystemVersion == ""` y remite a este issue.

**Camino local.** `SystemVersion` no se lee en la evaluación local de `ResolveCodeInValueSet`
(`terminology.go:757-794`: el camino local usa solo `opts.CodingVersion`). Agregar `SystemVersion` no cambia
ningún resultado sin Authority. Se verifica con el corpus (paso 7).

**Especificación.**
- Coding.version: «The version of the code system which was used when choosing this code»
  (R4 https://hl7.org/fhir/R4/datatypes-definitions.html#Coding.version; igual en R4B y R5).
- `ValueSet/$validate-code`: `systemVersion` («The version of the system, if one was provided in the source
  data») y `coding`, que lleva su `version` (R4 https://hl7.org/fhir/R4/valueset-operation-validate-code.html;
  igual en R4B y R5).
- La versión del Coding es la del sistema de códigos: `LookupOptions.SystemVersion` (authority.go:112).

**gofhir/server (congelado, `4a80fbc0`).** `internal/validation/terminology_authority_adapter.go:43-69`
implementa `Authority`. Mapea `opts.SystemVersion` a `ValueSetValidateCodeParams.Version`, documentado como
«the optional CodeSystem version» (`internal/terminology/service.go:467`). Su caché negativa usa la clave
`valueSetURL|SystemVersion`. **Tomar:** el significado de `SystemVersion` coincide. **Mejorar:** la caché
negativa del Registry usa solo la URL del value set (§2, D2).

**HL7.** Con un servidor de terminología, HL7 envía el Coding entero, con su versión, a `$validate-code`. Con
`-tx n/a` no hay Authority: no hay comparación directa con HL7 en este camino. Los esperados salen de la
especificación (Coding.version, `$validate-code`) y de la paridad con `memberOf`, que ya envía la versión.

## 2. Plan

**Alcance.**
1. `binding.go:597` y `:719` envían `LookupOptions{SystemVersion: version, CodingVersion: version}`.
2. **D2, caché negativa.** Un `Unresolved` de la Authority, en `ResolveCodeInValueSet`, se recuerda con la clave
   `valueSetURL` si `SystemVersion == ""`. Si no está vacía, con la clave `valueSetURL|SystemVersion`.
   - Motivo: una respuesta `Unresolved` para la versión 2 del sistema no prueba que el value set no se resuelva.
     Con la clave de hoy, envenenaría las consultas sin versión, o con otra versión, de todo el recurso.
   - `memberOf` ya tiene hoy ese riesgo; #249 lo extiende al binding.
   - `ResolvesValueSet` sigue consultando la clave de la URL sola. Una respuesta para una versión no dice nada
     del value set.

**Fuera del alcance.**
- **Provider.** `Provider.ValidateCodeInValueSet` no tiene parámetro de versión. Agregarlo cambia una interfaz
  pública (rompe a quien la implementa). Si se quiere, va en un issue aparte.
- **`versionUnknown` antes de la Authority.** Con una Authority autoritativa, un Coding cuya versión pertenece a
  un CodeSystem cargado aquí, pero con otra versión, se decide localmente (`VersionMembership`,
  `binding.go:587` y `:696`) y nunca llega a la Authority. `memberOf` no tiene ese atajo. Es una asimetría
  anterior (#167), con otro alcance: queda como **decisión del usuario** (D3).
- El `code` primitivo (`:664`) y el Coding sin system (`:621`) no tienen versión propia que reenviar.

**Criterio de salida.**
- Con una Authority que registra las opciones, el binding (CodeableConcept y Coding suelto) y `memberOf`
  reciben el mismo `SystemVersion` para el mismo Coding, en R4, R4B y R5.
- Sin Authority, el corpus da IDENTICAL contra `69ccb0e7`.
- Un `Unresolved` con versión no vuelve `Unresolved` la consulta sin versión del mismo value set.
- Mutaciones (paso 7) muertas, y `make check` en verde.

**Tests (paso 5).**
- T1: invertir M10. `codingInValueSet` con `version: "2"` → la Authority recibe `SystemVersion == "2"` y
  `CodingVersion == ""`.
- T2: lo mismo por `validateCodingBinding` (Coding suelto).
- T3: paridad en el validador completo, en R4, R4B y R5. Un `Observation.code` (CodeableConcept) y un elemento
  Coding con binding required. El mismo Coding pasa por el binding y por una constraint con `memberOf`; la
  Authority que registra las opciones ve el mismo `SystemVersion`. También un Coding sin versión: `""` en ambos.
- T4: caché negativa. Authority `Unresolved` para `SystemVersion "2"`, luego una consulta sin versión del mismo
  value set → se le pregunta a la Authority (no sale de la caché).
- T5: el control de T4 es `Unresolved` sin versión, luego otra consulta sin versión → sale de la caché.

**Mutaciones (paso 7).**
- M1: quitar `SystemVersion` en `:597`.
- M2: quitar `SystemVersion` en `:719`.
- M3: la clave de la caché ignora la versión.
- M4: la clave de la caché siempre lleva la versión, también vacía (`url|`) → T5 o `ResolvesValueSet` deben fallar.
- M5: reenviar `CodingVersion` a la Authority.

**Dependencias nuevas:** ninguna. **Excepciones a la regla 5:** ninguna.

**Decisiones pendientes.**
- D2: caché por versión, recomendado.
- D3: atajo `versionUnknown` con una Authority, recomendado fuera del alcance como issue aparte.

## 3. Ronda adversarial 1 (Codex, 26-12-2026)

Resultado: no converge (2 altos, 5 medios). Cada hallazgo se verificó en el código.

1. **Alto, aceptado.** D2 deja que un `Unresolved` para un código suprima otro código válido del mismo value set
   y versión. El contrato permite `Unresolved` por consulta (`authority.go:185-195`), y con D2 el resultado
   depende del orden de los codings.
2. **Alto, aceptado.** La clave `U|2` choca con la canonical fijada `U|2` que consulta `ResolvesValueSet`.
3. **Medio, aceptado como registro.**
   - El servidor congelado envía la versión como `version` en `ValueSet/$validate-code`
     (`go-fhir-server` `4a80fbc0`, `internal/terminology/remote_client.go:175-179`). La operación define
     `systemVersion` en R4, R4B y R5.
   - Es un defecto aguas abajo, del servidor congelado, que no se rodea aquí. La garantía de #249 llega hasta la
     frontera de la Authority.
4. **Medio, aceptado.**
   - `Observation.code` tiene un binding `example` en los tres core, y `binding.go:415` lo salta.
   - El recorder de M10 guarda solo la última consulta y siempre responde Valid.
   - Corrección: un perfil con binding required, un recorder por llamada y un veredicto que dependa de la versión.
   - Con el Coding suelto sin system, hoy `:719` recibiría la versión con `system == ""`.
5. **Medio, aceptado: D3 se retira.** Con una Authority autoritativa, `CodeSystemVersionUnknown` devuelve false
   (`terminology.go:671-673`), así que el atajo `versionUnknown` no se activa. Se agrega un test de regresión:
   versión 1 cargada localmente y una Authority que decide la versión 2.
6. **Medio, se resuelve con v2.** Las claves por versión crecen sin límite. Con v2 no se guardan claves por
   versión. La carrera del TTL en `Clone` es anterior y queda fuera.
7. **Medio, aceptado.** T4 y T5 no prueban la política: M4 sobrevive. Los tests se rehacen (v2).

## 4. Plan v2

- **Reenvío.** `binding.go:597` y `:719` envían `SystemVersion: version` solo cuando `system != ""`.
  `CodingVersion` queda como hoy.
  - Un Coding sin system no tiene sistema al que aplicar la versión. El binding no infiere el sistema, a
    diferencia de `memberOf`.
  - La paridad con `memberOf` se define para Codings con system, y para una Authority configurada con
    `SetAuthority`.
- **D2 v2, caché negativa.** Un `Unresolved` de la Authority en `ResolveCodeInValueSet` con
  `SystemVersion != ""` **no se recuerda**. Sin versión, el comportamiento es el de hoy.
  - No hay claves nuevas, ni choques con `U|2`, ni crecimiento.
  - Que un `Unresolved` sin versión de un código suprima a otro código del mismo value set (hallazgo 1) es un
    comportamiento anterior a esta rama. Va a un issue aparte, en borrador, que se publica cuando lo apruebe el
    usuario.
- **Fuera del alcance:** el Provider (interfaz sin versión) y el defecto del servidor (hallazgo 3).
- **Tests.**
  - T1 y T2: invertir M10 y cubrir el Coding suelto. El recorder guarda cada llamada.
    - Con `version: "2"` y system: `SystemVersion == "2"` y `CodingVersion == ""` en la Authority.
    - Sin system: `SystemVersion == ""`.
  - T3: validador completo en R4, R4B y R5.
    - Un perfil de `Observation` con binding required en `code` (CodeableConcept) y en un Coding suelto (por
      ejemplo, en una extensión con binding required). La Authority responde Valid para la versión 2 e Invalid
      para la 1 y para ninguna.
    - El veredicto del binding y el de `memberOf` coinciden para `version` igual a 1, 2, vacío, `*` y una URI.
  - T4: con la versión 1 del CodeSystem cargada localmente y una Authority, un Coding de la versión 2 llega a la
    Authority, sin atajo local.
  - T5: caché negativa.
    - `Unresolved` con versión, en los dos órdenes contra una consulta sin versión y contra otra versión: la
      Authority recibe cada consulta. Se cuentan `Supports` y `ResolveCodeInValueSet` por separado.
    - Control: `Unresolved` sin versión se recuerda, y `ResolvesValueSet` lo ve.
    - `Supports(false)` se recuerda en los dos órdenes.
  - T6: un CodeableConcept con dos codings. Uno, de la versión 2, recibe `Unresolved`, y el otro es válido, en
    los dos órdenes: el binding acepta el concepto.
- **Mutaciones.**
  - M1 y M2: quitar el reenvío en `:597` y en `:719`.
  - M3: recordar el `Unresolved` con versión.
  - M4: no recordar el `Unresolved` sin versión.
  - M5: reenviar `CodingVersion`.
  - M6: reenviar la versión con `system == ""`.

## 5. Ronda adversarial 2 (Codex, 26-12-2026)

Resultado: no converge (1 alto, 3 medios, 1 bajo).

1. **Alto: confirmado.** Un `Unresolved` sin versión marca la canonical. Una consulta posterior de la versión 2
   sale de la caché antes de que la Authority pueda responder `Valid` (`terminology.go:763-781`).
2. **Medio: confirmado.** El binding consulta primero la pertenencia (`walk.go:78`). Después,
   `valueSetNotFound` lee la caché que dejó esa consulta (`walk.go:83-85`, `:105-109`).
   - Si el `Unresolved` con versión no se recuerda, `ResolvesValueSet` sigue en true, porque `Supports` es
     optimista (`authority.go:208-210`).
   - Entonces se pierde el respaldo del binding base cuando el value set del perfil no existe. D2 v2 introduce
     esa regresión.
3. **Medio, aceptado.** M6 sobrevive a T2 si se omite `system`, porque el camino pasa por
   `validateCodeBinding`. El test usa `"system": ""` explícito, y aparte un caso sin la clave.
4. **Medio, aceptado.**
   - T3 carga, por versión, el perfil de `Observation` y una extensión de contexto `Observation` con
     `value[x]` Coding y binding required.
   - Se afirman por separado el diagnóstico del binding y el resultado de `memberOf`, y la versión exacta que
     registró la Authority, incluidas `*` y la URI.
5. **Bajo, aceptado.** T6 exige cero diagnósticos de «sin decidir».

**Diagnóstico.** Los hallazgos 1 de las dos rondas y el 2 de esta tienen una sola causa, anterior a la rama: la
caché negativa (`markUnresolved`) junta dos cosas que el contrato `Authority` no distingue.
- Que el value set no se encuentre, lo que el respaldo del binding base necesita recordar.
- Que esta consulta no se pueda decidir, lo que no debería afectar a otras.

Sin un cambio de contrato, cualquier política de caché sacrifica una de las dos. Ese cambio (por ejemplo, un
campo en `CodeResult` que diga «value set no encontrado») es API pública y queda fuera de #249: va a un issue
aparte, con borrador para el usuario.

## 6. Plan v3

- **Reenvío.** Como v2: `SystemVersion: version` en `:597` y en `:719`, solo con `system != ""`.
- **Caché negativa sin cambios** (se retira D2). Un `Unresolved` de la Authority, con o sin versión, se
  recuerda por canonical, como hoy y como ya ocurre en `memberOf`, que envía la versión desde #205.
  - Se conserva el respaldo del binding base.
  - El riesgo de que un `Unresolved` para un código o una versión enmascare otra consulta ya existe. #249 lo
    extiende al binding con versión, y queda declarado en GO-GAP con el issue del contrato.
- **Tests.**
  - T1 y T2 como en §4, con el recorder por llamada. T2 usa `"system": ""` explícito y aparte un caso sin la
    clave.
  - T3 como en el hallazgo 4.
  - T4 como en §4: la versión local 1 no desvía la versión 2 a un atajo local.
  - T5, regresión de la caché.
    - Un `Unresolved` con versión se recuerda por canonical, como hoy: la consulta siguiente no llega a la
      Authority, y `ResolvesValueSet` da false.
    - Con un value set del perfil inexistente, un binding base que rechaza el código sigue informando, en las
      dos variantes: con versión y sin ella.
  - T6 se retira: no es comportamiento nuevo.
- **Mutaciones.**
  - M1 y M2: quitar el reenvío.
  - M3: no recordar el `Unresolved` con versión.
  - M5: reenviar `CodingVersion`.
  - M6: reenviar la versión con `system == ""`.
- **Issue aparte (borrador):** el contrato `Authority` no distingue «value set no encontrado» de «consulta sin
  decidir», y la caché negativa por canonical generaliza un `Unresolved` de una consulta a todo el value set.

## 7. Ronda adversarial 3 (Codex, 26-12-2026): no converge

1. **Alto, confirmado por razonamiento sobre el código.** v3 puede suprimir un error de binding required que hoy
   informa `main`.
   - Ejemplo: dos elementos required atados al mismo value set. La Authority responde `Valid` a A sin versión,
     `Unresolved` a A con la versión 2 e `Invalid` a B sin versión.
   - En `main`, A va sin versión y B llega a la Authority: se informa el error de B.
   - En v3, A va con la versión 2, su `Unresolved` queda en la caché por canonical (`terminology.go:763-781`), y
     B sale de la caché como «sin decidir», con severidad informativa por defecto (`binding.go:93-102`).
   - La causa es la de §5, anterior a la rama, pero el reenvío la vuelve alcanzable en el binding.
2. **Bajo.** El diagnóstico de §5 es correcto. Hay que corregir el motivo para retirar T6 y mantener el test del
   respaldo.
3. **Bajo.** Las aserciones previstas matan M1, M2, M3, M5 y M6. Para que no enmascare M3, T5 debe fijar
   `Supports == true`.

Tope de rondas alcanzado: se detiene y decide el usuario.

## 8. Plan final, sobre #247 (27-12-2026)

El hallazgo de §7 se resuelve en [2026-12-27-unresolved-cache-per-query.md](2026-12-27-unresolved-cache-per-query.md),
sin cambiar el contrato: la afirmación contraria de §5 era falsa. #249 queda como v3 (§6), para toda Authority, y T5
y M3 se reemplazan por los tests de #247. La caché del servidor congelado, que omite el sistema, es un defecto de su
repo.

## 9. Hallazgo abierto (27-12-2026), por decidir antes de implementar

Con #247 resuelto queda un caso (ronda 2 de #247, hallazgo 1, medido por Codex con una sonda): un `Unresolved` con
versión marca el canonical, y un elemento required posterior, solo con texto y con el mismo value set, baja de error
a aviso. Propuesta, sin revisar todavía:
- el respaldo del binding base usa el resultado de la consulta del propio elemento, y no la caché. Corrige además
  el respaldo que hoy se pierde con TTL 0 o con la entrada vencida;
- un `Unresolved` con versión no marca el canonical.
Costo: un value set inexistente, consultado solo con versión, da error y no aviso en el elemento con texto, que es
lo que `main` da cuando ese elemento va primero.

## 10. Plan v5 (27-12-2026), sobre #247 mergeado (`e8d49664`); reemplaza §8 y la propuesta de §9

Rama `fix/binding-coding-version`.

**Reenvío (`pkg/binding`).** `codingInValueSet` y `validateCodingBinding` envían
`LookupOptions{SystemVersion: version, CodingVersion: version}` cuando `system != ""`; sin system, solo
`CodingVersion`, como hoy. Sin Authority, `SystemVersion` no se lee: nada cambia.

**Marca del canonical (`Registry.ResolveCodeInValueSet`).** Un `Unresolved` a una consulta con `SystemVersion` no dice
si falta esa versión o el value set. Para saberlo, el Registry hace la misma consulta sin versión, que es la que el
binding hace en `main`:
- si también queda `Unresolved`, se recuerda la consulta con versión y se marca el canonical, como hoy;
- si se decide, o da error, se recuerda la consulta con versión y no se marca el canonical.

El veredicto sigue siendo el de la consulta con versión, `Unresolved`: la respuesta sin versión no se usa como
pertenencia, porque sería la de otra edición.

**Por qué no la propuesta de §9.** Sin marca, un value set inexistente consultado solo con versión daría error, y no
aviso, en un elemento con solo texto: peor que `main` y que HL7. Con la consulta sin versión, la marca queda como en
`main` en los dos casos, y `walk.go` no cambia. El respaldo que depende del TTL sigue en el issue aparte.

**Diferencias con `main`, declaradas.**
- Un Coding con versión se decide en ella, y su veredicto puede cambiar en cualquier sentido. Si la Authority no puede
  decidir esa versión, un `Invalid` o un `Valid` de otra edición pasa a «sin decidir». Es lo que pide #249.
- `memberOf`, que ya envía la versión, deja de marcar el canonical por una versión que falta.
- Una consulta con versión que queda sin decidir cuesta dos llamadas la primera vez.

**Fuera del alcance.** El Provider (sin versión en su interfaz) y los dos defectos del servidor congelado (§3 y §5 del
plan del contrato): se reportan en su repo.

**Tests.** Authority falsa que registra cada consulta.
- V1: CodeableConcept y Coding suelto con versión `2`, `*` y una URI: la Authority recibe exactamente esa versión y
  `CodingVersion` vacía; sin versión, y con `"system": ""` y versión, recibe `""`. Reemplaza a M10.
- V2: el veredicto del binding sigue la versión (`Valid` en una, `Invalid` en otra), y coincide con `memberOf`, en el
  validador completo, en R4, R4B y R5, con un CodeSystem cargado aquí en otra versión.
- V3, Registry: consulta con versión sin decidir y sin versión decidida (`Valid` e `Invalid`): `Unresolved`, y
  `ResolvesValueSet` true. Las dos sin decidir: false. Error en la segunda: true, y no se propaga.
- V4: repetir la consulta con versión no cuesta llamadas. Escalonado: la marca no vence antes que la consulta con
  versión, aunque la consulta sin versión estuviera ya en la caché.
- V5, validador completo en las tres versiones: el caso de §9 (elemento posterior solo con texto) da error si el value
  set existe y aviso si no, y con el value set del perfil inexistente y un Coding con versión el binding base informa.
- V6: `memberOf` sin code tras una versión sin decidir da false si el value set existe.

**Mutaciones.** Quitar cada reenvío; enviar la versión sin system; marcar siempre el canonical con versión; no marcarlo
nunca; usar la respuesta sin versión como veredicto; propagar su error; marcar con el instante de la consulta sin
versión; no recordar la consulta con versión.

**Criterio de salida.** Tests y mutaciones, corpus IDENTICAL contra `e8d49664`, `make check`.

## 11. Revisión del plan v5 (Codex, 27-12-2026): 3 altos, 2 medios, 1 bajo; ajustes finales

1. **Alto, rechazado como defecto; se declara.** Un concepto con un coding `Unresolved` sin versión y `Valid` en la suya
   deja de comprobarse contra el binding base. En `main` se comprobaba solo porque el value set se daba por no
   encontrado. Ahora la Authority muestra que lo tiene y que el concepto cumple, y «conformar con él es conformar con el
   base» (`walk.go:79-82`). Es el mismo resultado que `main` da si ese coding es `Valid` sin versión. Si la consulta con
   versión da error de transporte, no hay marca ni respaldo, como con cualquier error en `main`.
2. **Alto, rechazado** por el motivo de #247 §5.2: si la marca venciera con la evidencia más vieja, la consulta con
   versión, todavía en la caché, perdería el respaldo del binding base. La marca renovada solo dice, unos segundos más,
   que un value set que no se resuelve no se resuelve.
3. **Alto, aceptado.** Repetir la función entera vuelve a preguntar `Supports`, y una cancelación entre las dos
   consultas puede marcar el canonical como no soportado. La consulta sin versión:
   - se busca primero en la caché;
   - si no está, va directa a la Authority, sin otro `Supports`;
   - si da error, no se recuerda nada, y la próxima vez se reintentan las dos;
   - si queda `Unresolved`, se recuerdan las dos consultas y la marca, con el mismo instante.
4. **Medio, aceptado: se declara y se prueba.** Un slice que se decide por pertenencia a un value set también queda sin
   decidir si la Authority no conoce la versión, y un `SLICING_CARDINALITY_MAX` pasa a aviso informativo.
5. **Medio, anterior a la rama, aceptado en los tests.** Dos `Unresolved` no prueban que el value set no exista. V5 y V6
   se enuncian por lo que responde la Authority, no por si el value set existe.
6. **Bajo, aceptado.** V1 cubre también la ausencia de `system`. Mutaciones nuevas: la consulta sin versión pierde la
   pertenencia estricta o el idioma; no usa la caché; repite `Supports`; recuerda algo tras un error.

V3 cuenta `Supports` y consultas por separado, también con TTL 0. **Plan final: §10 con estos ajustes.**

## 12. Pasos 5 a 7 (27-12-2026)

- **Tests antes del cambio.** Fallan, en cada paquete, los que cubren el reenvío y la consulta sin versión; en el
  validador, los mismos 8 casos en R4, R4B y R5. Los controles que ya pasaban están señalados en los comentarios.
- **Dos ajustes al revisar la implementación.**
  - Una consulta sin versión que ya estaba en la caché no se renueva: renovarla podía aplazar sin límite que se
    volviera a preguntar. La marca del canonical sí lleva el instante nuevo (§11, punto 2).
  - Con TTL 0 no se hace la consulta sin versión: no hay nada que recordar.
- **Mutaciones.** Mueren 23 de 23.
- **Corpus contra `e8d49664`** (`make compare-baseline`): 62 grupos idénticos. Se corrió con el código anterior a las
  correcciones de la ronda 1, que solo tocan el camino con Authority; el corpus no conecta ninguna.

## 13. Code review (Codex)

**Ronda 1: no converge (3 medios, 2 bajos).**
1. **Medio, aceptado.** Un `Supports(false)` que llegaba durante la consulta con versión se tomaba por la respuesta a la
   consulta sin versión, y alargaba la marca. Ahora solo cuenta la consulta recordada (`freshQuery`).
2. **Medio, aceptado.** Faltaban tests de la cancelación entre las dos consultas y de la concurrencia con versión.
3. **Medio, anterior a la rama.** `Clone` lee el TTL sin el candado: ya está en el borrador de issue de #247 (§9).
4. **Bajo, aceptado.** El test del límite no repetía la consulta sin versión.
5. **Bajo, aceptado.** Tres comentarios imprecisos.

Mutaciones completas tras las correcciones: mueren 27 de 27, con las cuatro que salen de esta ronda.

**Ronda 2: no converge (1 medio, 2 bajos), los tres aceptados.**
1. **Medio.** Entre leer la consulta sin versión y registrar la otra se soltaba el candado; un cambio del TTL en ese
   hueco dejaba una marca basada en una respuesta ya borrada. Ahora las dos cosas van en un solo tramo
   (`settledUnresolved`). No hay test: se probó una carrera de 3000 repeticiones y no detectaba el hueco (0 de 10), así
   que se quitó. La propiedad se cumple por construcción.
2. **Bajo.** El test del `Supports(false)` no comprobaba que la consulta sin versión se hiciera.
3. **Bajo.** El comentario del TTL no decía que la segunda consulta exige la caché activa.

Mutaciones completas sobre el código final: mueren 28 de 28.

**Ronda 3: converge.** Los tres hallazgos de la ronda 2 están corregidos y no hay nuevos. Para el hueco del candado,
Codex describe un test con `go test -overlay` que reemplaza el mutex; no se agrega: es infraestructura de test nueva
para una propiedad que se ve en una sola función.

## 14. Cierre (27-12-2026)

`make check` sobre el código final: sale con 0, lint sin avisos, ningún paquete falla (`pkg/validator`, 446 s; 521 s en
total).
