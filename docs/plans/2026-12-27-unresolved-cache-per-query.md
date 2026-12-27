# #247: un `Unresolved` de un código no marca el value set entero

Issue: gofhir/validator#247. Requisito de #249. Rama `fix/unresolved-cache-per-query`, desde `69ccb0e7`.
Reemplaza al plan [2026-12-26-authority-unresolved-reason.md](2026-12-26-authority-unresolved-reason.md) (cambio de
contrato, no implementado): Roberto eligió el 27-12-2026 separar la caché (su §9).

## 1. Revisión previa

- **Defecto.** Con una Authority autoritativa, `Registry.ResolveCodeInValueSet` recuerda cada `Unresolved` por la
  URL del value set (`terminology.go:763-781`). Las consultas de otros códigos del mismo value set salen de la
  caché sin preguntar.
- **Dos usos de una sola caché.** La pertenencia (arriba) y `ResolvesValueSet` (`terminology.go:1270-1281`), del
  que dependen el respaldo del binding base (`binding/walk.go:78-86`), `memberOf` sin code
  (`constraint/terminology_adapter.go:47`) y el concepto required sin code (`binding.go:542-549`).
- **Contrato.** `Unresolved` es «cannot decide» sobre una consulta (`authority.go:190-195`); `Supports(false)` es
  sobre el canonical.
- **HL7 7.0.10** separa `VALUESET_UNKNOWN` de `CODESYSTEM_UNSUPPORTED` (`TerminologyServiceErrorClass`).
- **gofhir/server (congelado, `4a80fbc0`).** Devuelve `Unresolved` por un value set o un CodeSystem no cargado, y
  tiene su propia caché por value set y versión, sin el sistema (`terminology_authority_adapter.go:43-59`).
  **Mejorar:** la clave de la pertenencia lleva todo lo que identifica la consulta.
- FHIR no gobierna esta caché: es interna.

## 2. Plan

**Pertenencia.** `ResolveCodeInValueSet`, con una Authority autoritativa:
- responde sin preguntar si `Supports(false)` está recordado para el canonical, o si está recordado un
  `Unresolved` de la misma consulta: (value set, system, `SystemVersion`, code), una clave de tipo struct;
- un `Unresolved` se recuerda para esa consulta. Un error no se recuerda, como hoy.

**Estado por canonical**, que lee `ResolvesValueSet`, con el TTL de hoy:
- *no soportado*: `Supports` dio false. También corta la pertenencia, como hoy;
- *sin decidir*: hubo un `Unresolved` y ninguna respuesta decidida. `ResolvesValueSet` da false, como hoy;
- *encontrado*: hubo un `Valid` o un `Invalid`. El value set existe y `ResolvesValueSet` da true. Un `Unresolved`
  posterior no lo degrada mientras dure el TTL, así que el respaldo no depende del orden de los codings una vez
  consultados todos.

**Memoria.** Al insertar, si pasó un TTL desde el último barrido, se borran las entradas vencidas.

**Cambio de Authority.** `SetAuthority` y `SetProvider` vacían los dos estados: lo que dijo la anterior no vale
para la nueva.

**Diferencias con `main`, declaradas.**
- Un código que `main` dejaba sin decidir por la caché ahora se pregunta y se decide.
- Con un value set que la Authority ya demostró tener, no se comprueba además el binding base.
- Un value set inexistente con `Supports(true)` cuesta una llamada por consulta distinta, no una por canonical.

**Fuera del alcance.** El respaldo con TTL 0 o con la entrada vencida; una consulta en vuelo durante un cambio de
Authority; la lectura del TTL sin lock en `Clone` (issue aparte, borrador). La caché del servidor congelado, que va
a su repo. Sin API pública nueva.

**Tests (paso 5).** Authority falsa que registra cada `Supports` y cada consulta; reloj falso.
- U1: `Unresolved` de un código y luego otro código `Valid` o `Invalid`, en los dos órdenes: cada uno con su
  respuesta. Lo mismo variando solo el system y solo la versión.
- U2: la misma consulta repetida N veces es una llamada; vencido el TTL, se pregunta de nuevo; con TTL 0, siempre.
- U3: `Supports(false)` se recuerda entre `ResolvesValueSet` y la pertenencia, en los dos órdenes.
- U4: `ResolvesValueSet` da false tras un `Unresolved`; true tras `Unresolved` y `Valid`, y tras `Valid` y
  `Unresolved`; lo mismo con `Invalid`.
- U5: `SetAuthority` y `SetProvider` vacían; un `Clone` empieza vacío.
- U6: las entradas vencidas se borran con muchas consultas distintas.
- U7: un error no se recuerda. U8: uso concurrente con `-race`.
- U9: `memberOf` sobre un CodeableConcept, los dos órdenes, sin el skip actual de `terminology_adapter_test.go`.
- U10, validador completo en R4, R4B y R5, con un perfil de binding required: dos elementos, uno sin decidir y otro
  inválido, en los dos órdenes, informan el error del inválido; con el value set del perfil inexistente, el binding
  base informa.
- Costo: llamadas a la Authority en `main` y en la rama, con un canonical mal escrito y 1, 10 y 1000 códigos
  distintos.

**Mutaciones (paso 7).** Quitar de la clave el system, la versión o el code; no recordar la consulta; no recordar
`Supports(false)`; `Unresolved` degrada a *encontrado*; una respuesta decidida no marca *encontrado*; no vaciar en
`SetAuthority` ni en `SetProvider`; no barrer; recordar un error.

**Criterio de salida.** Tests y mutaciones; el corpus IDENTICAL contra `69ccb0e7` (sin Authority no cambia nada);
`make check` en verde. **Dependencias:** ninguna. **Excepciones a la regla 5:** ninguna.

## 3. Ronda adversarial 1 (Codex, 27-12-2026): no converge (1 alto, 4 medios, 1 bajo)

1. **Alto, aceptado.** El estado *encontrado* (§2) oculta un error que `main` informa: con A `Valid` y luego B
   `Unresolved`, B pierde el respaldo del binding base. Que el value set exista no dice que B cumpla. Se quita.
2. **Medio, aceptado.** *Encontrado* cambia también el concepto required sin code y `memberOf` sin code. Se quita.
3. **Medio, aceptado** (anterior a la rama). La clave omite `DisplayLanguage` y la pertenencia estricta del
   contexto, que una Authority que delega en un Registry puede leer.
4. **Medio, aceptado.** Barrer por tiempo no acota una ráfaga. Se pone un tope de entradas.
5. **Medio, en parte.** La carrera al cambiar de Authority es anterior y sin *encontrado* no crece: va al issue
   aparte, junto con vaciar en `SetAuthority`. `SetUnresolvedCacheTTL` vacía los dos mapas.
6. **Bajo, aceptado.** Se renombra el test «per canonical» y se agrega el caso de códigos distintos.

## 4. Plan v2 (reemplaza la solución y los tests de §2)

**Estado por canonical**, el de `main`: lo escriben `Supports(false)` y todo `Unresolved`, y lo lee
`ResolvesValueSet`. Cada entrada dice además si vino de `Supports(false)`.

**Pertenencia.** Responde sin preguntar solo si el canonical está marcado por `Supports(false)`, o si la misma
consulta quedó sin decidir. La clave es un struct: value set, system, code, las `LookupOptions` que se envían y si
la pertenencia es estricta. Un `Unresolved` escribe la consulta y la marca del canonical.

**Memoria.** El mapa de consultas tiene un tope de 4096 entradas; al llegar, se vacía. Perder la caché cuesta
llamadas, no cambia veredictos. El mapa por canonical queda como en `main`.

**Diferencias con `main`, declaradas.**
- Un código que `main` dejaba sin decidir por la caché ahora se pregunta y se decide.
- Un value set inexistente con `Supports(true)` cuesta una llamada a `Supports` y una consulta por cada consulta
  distinta, no una por canonical.
- Cada `Unresolved` nuevo renueva la marca del canonical, que puede durar más de un TTL desde el primero.

**Sin cambios:** el respaldo del binding base, el concepto sin code y `memberOf` sin code siguen leyendo la misma
marca que en `main`, con sus límites (TTL, orden entre elementos).

**Tests.** U1, U2, U3, U7, U8 y U9 de §2, y la medición de costo. U1 varía también `DisplayLanguage` y la
pertenencia estricta. Cambian:
- U4: `ResolvesValueSet` da false tras un `Unresolved`, haya o no una respuesta decidida antes o después.
- U5: `SetUnresolvedCacheTTL` vacía los dos mapas; un `Clone` empieza vacío.
- U6: el mapa de consultas no pasa del tope, y los veredictos son los mismos al vaciarse.
- U10: como en §2, y además A `Valid` y B `Unresolved` con un binding base que rechaza B: el error del base, con su
  ruta, sale en los dos órdenes y también si A es de una validación anterior.

**Mutaciones.** Quitar de la clave cada componente; no recordar la consulta; que la pertenencia no lea
`Supports(false)`; que lea toda marca del canonical (el defecto de #247); que un `Unresolved` no marque el canonical;
que una respuesta decidida borre la marca; quitar el tope; recordar un error; no vaciar uno de los mapas al cambiar
el TTL.

## 5. Ronda adversarial 2 (Codex, 27-12-2026): 2 altos, 1 medio, 1 bajo

1. **Alto, de #249, no de #247.** Con el reenvío, un `Unresolved` de la versión 2 marca el canonical, que en `main`
   no se marcaba porque la consulta iba sin versión y era `Valid`. Un elemento required posterior, solo con texto,
   baja de error (`BINDING_REQUIRED_NO_CODE`) a aviso, y `memberOf` sin code pasa de false a vacío. Sin el reenvío
   no ocurre. Se resuelve en el plan de #249 (§9), que no se implementa hasta decidirlo.
2. **Alto, rechazado como defecto; la diferencia ya está declarada en §4.** Con A sin decidir en el segundo 0 y B en
   el 4, la marca del canonical vence en el 9 y no en el 5.
   - Conservar el vencimiento original haría que la entrada de B durara más que la marca: B repetido en el segundo
     6 saldría de la caché con `ResolvesValueSet` en true, y perdería el respaldo del binding base.
   - Con v2, la marca nunca vence antes que la entrada de una consulta, así que el elemento recién consultado
     conserva su respaldo. Lo que cambia es la ventana que ven los consumidores sin code, que en `main` ya depende
     del tiempo y del orden.
   - Para garantizarlo, las dos escrituras llevan el mismo instante, bajo el mismo lock. Se agrega un test con
     consultas escalonadas.
3. **Medio, aceptado como documentación.** Vaciar en el tope revalida antes del TTL. Que una Authority responda
   según otros datos del contexto (un tenant) no lo cubre la clave, igual que en `main`: se documenta.
4. **Bajo, aceptado.** U7 comprueba también `ResolvesValueSet` tras un error; U5 usa un TTL positivo y observa cada
   mapa por separado.

**Plan final: v2 (§4) con estos ajustes.** No queda ningún hallazgo medio o mayor confirmado contra #247.

## 6. Pasos 5 a 7 (27-12-2026)

- **Tests antes del cambio.** Fallan los que cubren el defecto: las consultas que difieren en un componente (20
  subtests), la concurrencia, el costo con 10 y 1000 códigos, `memberOf` con «unresolved first», y «undecided, then
  invalid» y «undecided, then valid» del validador en R4, R4B y R5. El resto son controles, marcados en los tests del
  validador.
- **Costo de un canonical mal escrito**, cada código repetido 3 veces: 1, 10 y 1000 llamadas a la Authority para 1, 10
  y 1000 códigos distintos; en `main`, 1 en los tres casos. Queda fijado en `TestMisspelledCanonicalCost`.
- **Mutaciones.** Mueren 19 de 20. La otra quitaba de `fresh` la comprobación de TTL 0, y era equivalente: con TTL 0
  no se escribe nada y ninguna edad es menor que 0. La comprobación sobraba y se quitó.

## 7. Code review, ronda 1 (Codex, 27-12-2026): no converge (4 medios, 2 bajos)

1. **Medio, corregido.** Un `Unresolved` en vuelo borraba un `Supports(false)` más nuevo. La marca del canonical
   guarda por separado cuándo lo rechazó `Supports`, y una consulta ni lo borra ni lo alarga.
2. **Medio, corregido.** Las marcas vencidas ya no se borraban al leerlas, como hacía `main`.
3. **Medio, corregido.** El test del tope usaba la constante de la implementación. Ahora fija 4096, cuenta las llamadas
   después de vaciar y comprueba que la marca del canonical se conserva.
4. **Medio, anterior a la rama, fuera del alcance.** La lectura del TTL sin lock en `Clone`, confirmada con `-race`: va
   al issue aparte. Se agrega un test de que `Clone` conserva el TTL.
5. **Bajo, corregido.** Tests de que `CodingVersion` no separa consultas y de que `Supports(false)` vence.
6. **Bajo, corregido.** Comentarios que describían una caché por canonical.

Mutaciones completas sobre el código corregido, con las que propuso Codex: mueren 29 de 29.

## 8. Code review, ronda 2 (Codex, 27-12-2026): converge (4 bajos, corregidos)

1. Renovar una consulta vencida con el mapa lleno lo vaciaba: ahora solo lo vacía una consulta nueva.
2. El test del tope comprueba también la marca de otro canonical.
3. El test de la consulta en vuelo comprueba también que esa consulta y su marca se recuerdan.
4. El comentario de `DefaultUnresolvedCacheTTL` describe los dos alcances.

Mutaciones completas sobre el código final: mueren 32 de 32.

**Corpus.** `make compare-baseline BASE=69ccb0e7`: los 62 grupos, IDENTICAL. Corrió antes de las correcciones de las dos
rondas, que solo tocan el camino con una Authority autoritativa. El corpus no configura ninguna: muestra que sin
Authority nada cambia y no ejercita esta caché.

## 9. Issue aparte (borrador, sin publicar)

**Title:** terminology: base-binding fallback depends on the unresolved cache's TTL, and Clone reads the TTL without its lock

- **Fallback.** Where a profile's ValueSet is not found, the base element's binding is checked instead
  (`pkg/binding/walk.go`, `valueSetNotFound`). With an authoritative Authority whose `Supports` is optimistic, "not
  found" is known only from the mark the element's own lookup just left. With `SetUnresolvedCacheTTL(0)`, or if the mark
  expires in between, `ResolvesValueSet` answers true and the base error is lost.
  Expected: the fallback follows the outcome of the element's own lookup.
- **Race.** `Registry.Clone` reads `unresolvedTTL` without `unresolvedMu`; a concurrent `SetUnresolvedCacheTTL` is a
  data race (confirmed with `-race`). An Authority swapped during a lookup can also leave the old one's `Unresolved` in
  the cache for a TTL.

## 10. Cierre (27-12-2026)

`make check` sobre el código final: formato, vet y lint (0 avisos) en verde y 29 paquetes ok. `pkg/validator` venció el
límite de 10 minutos por paquete, sin ningún test fallido, con la máquina cargada por otras sesiones. Repetido aparte con
las mismas opciones (`-race -short`) y un límite de 25 minutos: ok en 344 s, 370 tests. El paso final
(`DoesNotAllocate`), que el corte no dejó correr, también pasa. El test nuevo del validador tarda 0,18 s.
