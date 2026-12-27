# Una Authority dice por qué no decide: value set desconocido o consulta sin decidir

**Reemplazado** por [2026-12-27-unresolved-cache-per-query.md](2026-12-27-unresolved-cache-per-query.md): no se implementa.

Requisito de #249 (plan [2026-12-26-binding-version-authority.md](2026-12-26-binding-version-authority.md), §5–§7).
Roberto (26-12-2026) eligió «contrato primero». Rama `fix/authority-unresolved-kind`, desde `69ccb0e7`; #249 se
apila encima.

## 1. Revisión previa (paso 1)

**El defecto.** Con una Authority autoritativa, `Registry.ResolveCodeInValueSet` recuerda cada `Unresolved` por
la URL del value set (`terminology.go:779-781`, `markUnresolved`). Durante el TTL, esa caché:
- responde `Unresolved` a toda consulta siguiente al mismo value set, sin preguntarle a la Authority
  (`:763-765`);
- hace que `ResolvesValueSet` dé false (`:1273`). De eso dependen el respaldo del binding base
  (`binding/walk.go:83-85`, `:105-109`) y `memberOf` sin code (`constraint/terminology_adapter.go:47`).

El contrato permite `Unresolved` por consulta, «cannot decide» (`authority.go:190-195`), así que un
`Unresolved` de un código o de una versión se generaliza a todo el value set. Un `Invalid` de otro elemento sale
entonces como «sin decidir» (informativo), y no como error. Con #249 eso se vuelve alcanzable en el binding (§7
del plan de #249).

**La referencia, HL7 7.0.10.** `org.hl7.fhir.r5.terminologies.utilities.TerminologyServiceErrorClass` separa
`VALUESET_UNKNOWN` de `CODESYSTEM_UNSUPPORTED` y de `CODESYSTEM_UNSUPPORTED_VERSION`, entre otros. Se verificó
con `javap` sobre `validator_cli-7.0.10.jar`. **Tomar:** distinguir «value set desconocido» de «no se puede
decidir esta consulta».

**gofhir/server (congelado, `4a80fbc0`), el único implementador conocido.**
- `internal/validation/terminology_authority_adapter.go:43-69` devuelve `Unresolved` solo con
  `isValueSetNotResolvable(err)`, es decir, el value set no se resuelve. Otros fallos van como error.
- Para ese implementador, «`Unresolved` sin motivo = value set desconocido» es exactamente lo que hace hoy.

**Especificación.** No gobierna esta API interna. `$validate-code` informa el resultado y un mensaje, sin una
clase de error normativa.

## 2. Plan

**Cambio de contrato, compatible.** Se agrega un campo nuevo a `CodeResult`:

```go
// UnresolvedReason dice, en un resultado Unresolved, qué no se pudo decidir.
type UnresolvedReason int

const (
	UnresolvedUnspecified UnresolvedReason = iota // sin motivo: se trata como hoy (el value set)
	UnresolvedValueSet                            // el value set no se encuentra o no se puede expandir
	UnresolvedQuery                               // solo esta consulta: su sistema, su versión o su código
)
```

- `UnresolvedUnspecified`, el valor cero, conserva el comportamiento de hoy: se recuerda por canonical. Ningún
  implementador existente cambia.
- `UnresolvedValueSet` se recuerda por canonical, como hoy.
- `UnresolvedQuery` **no** se recuerda. No afecta a otras consultas ni a `ResolvesValueSet`.
- La documentación de `Authority` dice cuándo usar cada uno.
- `ResolveCodeInValueSet` del Registry propaga el motivo que recibe. El camino local no lo fija: no usa la
  caché.
- `ResolveCodeInCodeSystem` no tiene caché negativa. El campo vale solo para `ResolveCodeInValueSet`.

**Fuera del alcance.**
- `Provider` no tiene la noción de `Unresolved`.
- El defecto del servidor congelado (`version` por `systemVersion`), registrado en el plan de #249, §3.
- Usar el motivo en los mensajes de los diagnósticos.

**Criterio de salida.**
- Con una Authority que responde `UnresolvedQuery` para A y luego `Invalid` para B en el mismo value set, se
  informa el error de B, en los dos órdenes, en el binding y en `memberOf`.
- Con `UnresolvedValueSet` o con `UnresolvedUnspecified`, se mantiene lo de hoy: caché, `ResolvesValueSet`
  false y respaldo del binding base.
- `make check` en verde. El corpus da IDENTICAL contra `69ccb0e7`: sin Authority no cambia nada.

**Tests (paso 5).**
- R1–R3, en `terminology`, con un recorder que cuenta `Supports` y `ResolveCodeInValueSet` y responde
  `Supports == true`. Para cada motivo, `Unresolved` seguido de una segunda consulta y de `ResolvesValueSet`.
  - R1, `Unspecified`, y R2, `ValueSet`: la segunda consulta sale de la caché y `ResolvesValueSet` da false.
  - R3, `Query`: la segunda llega a la Authority y `ResolvesValueSet` da true.
- R4: el motivo se propaga al llamador.
- B1, en `binding`: el contraejemplo de Codex (§7 de #249), con dos elementos required y el mismo value set, en
  los dos órdenes.
  - Con `UnresolvedQuery` para A: B informa error y no hay diagnóstico «sin decidir» para B.
  - Con `Unspecified`: se mantiene lo de hoy, y el test lo fija.
- B2: con un value set del perfil inexistente (`UnresolvedValueSet`), el binding base rechaza el código, igual
  que hoy.
- C1, en `constraint`: `memberOf` sobre dos codings con `UnresolvedQuery` y luego `Invalid`; el segundo da
  false, no vacío.
- Los tres en R4, R4B y R5 donde pasan por el validador completo: B1 y B2 con un perfil propio, porque el core
  no tiene bindings required útiles para esto.

**Mutaciones (paso 7).**
- M1: recordar también `UnresolvedQuery`.
- M2: no recordar `UnresolvedValueSet`.
- M3: no recordar `Unspecified`.
- M4: no propagar el motivo.
- M5: `ResolvesValueSet` ignora la caché.

**Dependencias nuevas:** ninguna. **Excepciones a la regla 5:** ninguna. **API pública:** un tipo y un campo
nuevos, aditivos y sin ruptura.

## 3. Ronda adversarial 1 (Codex, 26-12-2026)

Resultado: no converge (2 altos, 4 medios, 1 bajo).

1. **Alto: confirmado.** La premisa del §1 era falsa. El servidor congelado también devuelve `Unresolved` sin
   motivo cuando un CodeSystem no está cargado (`go-fhir-server`
   `internal/validation/terminology_adapter.go:69-77`). Su caché propia usa la clave value set más versión.
   - Con el valor cero «como hoy», un `Unresolved` de la versión 2 se generaliza al value set entero, y la
     regresión de #249 §7 sigue alcanzable.
2. **Alto: confirmado, anterior a la rama.**
   - El respaldo del binding base depende de la caché. Con TTL 0, `markUnresolved` no guarda nada; con una
     entrada vencida, tampoco queda. En los dos casos `ResolvesValueSet` da true (con `Supports` optimista) y
     se pierde el respaldo (`terminology.go:253-277`, `:1273-1280`; `walk.go:78-85`).
   - Aceptado: el respaldo usa también el veredicto de la consulta del perfil.
3. **Medio: aceptado.** No está especificado qué motivo devuelve un acierto de la caché ni `Supports(false)`. Un
   valor del enum desconocido se trata como el valor cero.
4. **Medio: aceptado como costo declarado.** N consultas `UnresolvedQuery` iguales son N llamadas a la
   Authority, mientras hoy son 1.
   - El servidor ya tiene su propia caché.
   - Se mide en un test que cuenta las llamadas y se documenta en el contrato: «una Authority que responde
     `UnresolvedQuery` debe tener su propia caché si consultar es caro».
5. **Medio: en parte.**
   - `SetAuthority` no limpia la caché negativa: se corrige, porque es barato.
   - Una consulta en vuelo de la Authority anterior y la lectura del TTL sin lock en `Clone` son anteriores a
     la rama y van a un issue aparte.
6. **Medio: aceptado.** Se agregan tests de consumidores:
   - `ValidateCodeContext`;
   - el aislamiento respecto de `ResolveCodeInCodeSystem`;
   - el slice estricto;
   - `memberOf` sin code;
   - quitar el skip de `terminology_adapter_test.go:362-387`.
7. **Bajo: aceptado.** La compatibilidad vale para literales con nombre de campo y para el comportamiento del
   valor cero.

## 4. Plan v2

**Regla de la caché negativa por canonical.** Solo se guardan en ella:
- `Supports(false)`, como hoy;
- `UnresolvedValueSet`;
- `UnresolvedUnspecified` (valor cero o motivo desconocido) **de una consulta sin `SystemVersion`**, como hoy,
  para no cambiar nada a los implementadores que no conocen el campo.

No se guardan `UnresolvedQuery` ni un `Unspecified` de una consulta con `SystemVersion`.
- Hoy el binding nunca pregunta con versión: solo `memberOf` lo hace, desde #205.
- Para un implementador viejo, un `Unresolved` con versión no prueba nada del value set: el servidor congelado
  lo devuelve también por un CodeSystem no cargado.
- Esto cierra el hallazgo 1 sin optar por nada y sin cambiar nada para las consultas de hoy sin versión.

**Respaldo del binding base (hallazgo 2).**
- `checkBinding` devuelve si la consulta del perfil terminó en `Unresolved` con motivo `UnresolvedValueSet`, o
  en `Unspecified` sin versión.
- `walk.go` usa ese veredicto o, como hoy, `ResolvesValueSet`. Así el respaldo deja de depender del TTL.

**Acierto de la caché.** El acierto devuelve `Unresolved` con `UnresolvedValueSet`, porque solo se guarda lo
que se trata como value set desconocido. Lo mismo para `Supports(false)`.

**`SetAuthority` limpia la caché negativa.**

**Tests (además de R1–R4, B1, B2 y C1 del §2).**
- R5: `Unspecified` con `SystemVersion` no se guarda. La consulta siguiente sin versión llega a la Authority.
- R6: un motivo fuera del enum se trata como `Unspecified`.
- R7: un acierto de la caché y `Supports(false)` devuelven `UnresolvedValueSet`.
- R8: `SetAuthority` limpia la caché.
- R9: N consultas `UnresolvedQuery` hacen N llamadas a la Authority (costo declarado).
- B2 con TTL 0 y con la entrada vencida (reloj falso): el binding base sigue informando.
- B3: un Authority igual al congelado responde `Unresolved` sin motivo para A con versión 2 y `Invalid` para B
  sin versión, en los dos órdenes. B informa el error. Es el contraejemplo de #249 §7, con el reenvío ya activo
  en el test.
- Consumidores (hallazgo 6) en R4, R4B y R5.

**Mutaciones.** M1–M5 del §2, más:
- M6: guardar `Unspecified` con versión;
- M7: el respaldo ignora el veredicto propio;
- M8: `SetAuthority` no limpia la caché;
- M9: el acierto devuelve `Unspecified`.

## 5. Ronda adversarial 2 (Codex, 26-12-2026)

Resultado: no converge (2 altos, 2 medios, 1 bajo).

1. **Alto: confirmado.** Con el servidor congelado, un value set del perfil inexistente devuelve `Unresolved` sin
   motivo, y `Supports` da true (`terminology_authority_adapter.go:56-59`, `:96-102`).
   - Con versión, v2 no lo guarda en la caché, y el respaldo propio tampoco se activa (`Unspecified` con
     versión): se pierde el error del binding base que `main` informa.
2. **Alto: confirmado.** La caché del servidor usa la clave value set más versión, sin el sistema. Un `Unresolved`
   del sistema A en la edición 2 enmascara, dentro del servidor, un código inválido del sistema B en la edición 2.
   En `main` el binding no envía la edición, así que eso no pasa. Es un defecto del servidor congelado,
   alcanzable solo si se le envía la versión.
3. **Medio: aceptado por reducción de alcance.** Agregar los motivos por coding, primitivo y Quantity en el
   respaldo vuelve el cambio grande, y el respaldo dependiente del TTL es anterior a la rama. Sale del alcance.
4. **Medio: aceptado.** `memberOf` ya envía versiones a implementadores viejos (desde #205). v3 no cambia nada
   para ellos. Para quien opta, se prueba la secuencia en un mismo registro.
5. **Bajo: registrado.** La escritura de una consulta en vuelo y el TTL leído sin lock en `Clone` van al issue
   aparte.

**Conclusión.** Con implementadores que no conocen el campo, cualquier envío nuevo de la versión desde el binding
crea un caso que `main` informa y la rama no. La única forma sin regresión es que la Authority **opte**.

## 6. Plan v3

- **Opción explícita.** Se agrega una interfaz opcional:

  ```go
  // ReasonReporter la implementa una Authority que dice por qué no decide (CodeResult.UnresolvedReason) y
  // que decide cada consulta en su propia versión (LookupOptions.SystemVersion), sin generalizarla a otras.
  type ReasonReporter interface{ ReportsUnresolvedReason() bool }
  ```

  `Registry.AuthorityReportsReasons()` dice si la Authority configurada la implementa y responde true.
- **`CodeResult.UnresolvedReason`**, con `Unspecified`, `ValueSet` y `Query`, como en §2.
- **Caché negativa.**
  - Para una Authority que no opta, todo queda como hoy, sin excepciones: también `Unspecified` con versión,
    que se guarda por canonical, como hoy en `memberOf`.
  - Para una que opta, se guardan solo `Supports(false)` y `UnresolvedValueSet`. Un `Unspecified` se trata
    como `UnresolvedQuery`, porque esa Authority prometió decir el motivo.
  - Un acierto de la caché devuelve `UnresolvedValueSet`.
- **#249 queda condicionado.** El binding envía `SystemVersion` solo si `AuthorityReportsReasons()`. `memberOf`
  queda como hoy.
- **`SetAuthority` limpia la caché negativa.**
- **Fuera del alcance (issue aparte):**
  - el respaldo del binding base, que depende del TTL;
  - la consulta en vuelo;
  - `Clone`;
  - la caché del servidor por value set más versión sin el sistema.
- **Tests.**
  - L1, implementador viejo: el binding envía `SystemVersion == ""`, y la caché se comporta igual que en `main`
    en todos los casos (R1, R5-viejo).
  - O1–O4, Authority que opta:
    - O1: `UnresolvedQuery` y `Unspecified` no se guardan.
    - O2: `UnresolvedValueSet` se guarda, `ResolvesValueSet` da false y el binding base informa.
    - O3: el contraejemplo de #249 §7 en los dos órdenes, con B que informa el error.
    - O4: la secuencia mixta `memberOf`/binding en un mismo registro.
  - R6–R8 del §4. Consumidores (hallazgo 6 de la ronda 1) en R4, R4B y R5.
- **Mutaciones.**
  - M1: la Authority que opta guarda `Query`.
  - M2: no guarda `ValueSet`.
  - M3: el implementador viejo no guarda `Unspecified` con versión.
  - M4: el binding envía la versión sin opción.
  - M5: el acierto devuelve `Unspecified`.
  - M6: `SetAuthority` no limpia.
  - M7: `AuthorityReportsReasons` ignora el bool.

## 7. Ronda adversarial 3 (Codex, 26-12-2026): no converge

1. **Alto.** Cambiar la Authority en medio de una validación es una carrera.
   - El binding decide si envía la versión antes de despachar, pero el Registry elige la Authority y escribe la
     caché por separado (`terminology.go:758`, `:779-781`). Una versión puede llegar a un implementador viejo.
   - Un `Unresolved` en vuelo puede volver a llenar la caché ya limpia.
   - Propuesta: decidir el envío con la Authority capturada al despachar, dentro del Registry, y atar las
     escrituras de la caché a una generación de la configuración.
2. **Alto.** O2 depende del TTL: con TTL 0 o con la entrada vencida, `UnresolvedValueSet` no deja rastro, y se
   pierde el respaldo del binding base (`walk.go:78-85`, `:105-108`).
   - Es el defecto anterior a la rama (§3, hallazgo 2) que v3 sacó del alcance.
   - Propuesta: llevar el motivo de la consulta del perfil por `checkBinding`, agregado por coding.
3. **Medio.** El comportamiento con implementadores viejos cambia en dos puntos:
   - `SetAuthority` limpia una caché que en `main` se conserva;
   - un acierto se etiqueta `UnresolvedValueSet`.
   Propuesta: conservar la caché entre implementadores viejos y devolver `Unspecified` en sus aciertos. El
   condicionamiento vale solo para la pertenencia a un value set.
4. **Medio.** M7 sobrevive: falta un `ReasonReporter` que responda false. Faltan también los decoradores que
   ocultan o promueven la marca, y las combinaciones de `SetProvider`, `SetAuthority` y `Clone`.

Tope de rondas alcanzado: decide el usuario.

## 8. Plan v4, final (Roberto, 27-12-2026: corregir 1, 3 y 4, llevar 2 a un issue aparte, sin ronda 4)

El contrato y #249 van apilados: un commit para cada uno.

**Contrato (`pkg/terminology`).**
- `CodeResult.UnresolvedReason`, con `UnresolvedUnspecified` (0), `UnresolvedValueSet` y `UnresolvedQuery`. Un
  valor desconocido se trata como `Unspecified`.
- La interfaz opcional `ReasonReporter { ReportsUnresolvedReason() bool }`.
  - Una Authority opta si la implementa **y** responde true. Se mira la Authority exterior configurada.
  - Un decorador que cambie la semántica de las consultas debe sobrescribirla. Se documenta.
- **La decisión se toma dentro del Registry (hallazgo 1).** Bajo un mismo lock se capturan la Authority, si opta
  y la generación `optGen`, que cambia solo al instalar o retirar una Authority que opta.
- **Versión condicionada.** El llamador marca el contexto con `WithVersionForReasonReporters(ctx)`, como
  `WithStrictMembership`. Si la Authority capturada no opta, el Registry vacía `SystemVersion` antes de
  despachar. Sin la marca se envía como hoy: `memberOf`, `ResolveCodeInCodeSystem` y el display no cambian.
- **Caché negativa.** Cada entrada guarda su motivo.
  - Sin opción: se escribe como hoy (todo `Unresolved` y `Supports(false)`), y el acierto da `Unspecified`.
  - Con opción: se escriben solo `UnresolvedValueSet` y `Supports(false)`, y el acierto da `UnresolvedValueSet`.
    Un `Unspecified` se trata como `UnresolvedQuery`.
  - Al cambiar `optGen` la caché se vacía, y se descarta la escritura de una consulta con un `optGen` anterior.
    Entre implementadores viejos `optGen` no cambia y la caché se conserva, como en `main` (hallazgo 3).
- `Clone` conserva la configuración y empieza con la caché vacía, como hoy.

**#249 (`pkg/binding`).** Las consultas de `codingInValueSet` y `validateCodingBinding` usan el contexto marcado
y `LookupOptions{SystemVersion: version, CodingVersion: version}`, solo con `system != ""`.

**Tests (paso 5).**
- L1, implementador viejo, igual que en `main`: recibe `SystemVersion == ""` del binding y la versión de
  `memberOf`; todo `Unresolved` se recuerda; la caché se conserva al reinstalarlo; el acierto da `Unspecified`.
- F1: un `ReasonReporter` que responde false es un implementador viejo.
- D1: un decorador hereda la marca si embebe la Authority concreta, la oculta si embebe la interfaz, y la
  puede sobrescribir con false.
- G1, la carrera, con barreras y `-race`: una consulta en vuelo del implementador viejo termina después de
  instalar la Authority que opta, y no oculta el `Invalid` de la nueva. En el sentido inverso, el viejo no
  recibe la versión.
- P1: las combinaciones de `SetProvider` y `SetAuthority`, y sus clones.
- O1–O4 de §6, con TTL mayor que 0. R6 y R9 de §4. O3 es el contraejemplo de #249 §7, en los dos órdenes.
- T1–T4 del plan de #249, en R4, R4B y R5, con una Authority que opta.
- Consumidores: `ValidateCodeContext`, `ResolveCodeInCodeSystem` con la misma URL, el slice estricto, `memberOf`
  sin code, y el skip de `terminology_adapter_test.go` retirado con un fake que responde `UnresolvedQuery`.

**Mutaciones (paso 7).** M1–M7 de §6, más:
- M8: aceptar una escritura con un `optGen` viejo;
- M9: el acierto de un implementador viejo da `UnresolvedValueSet`;
- M10: vaciar la caché entre implementadores viejos;
- M11: ignorar la marca y enviar siempre la versión;
- M12: vaciar `SystemVersion` también sin la marca;
- M13 y M14: quitar el reenvío en cada una de las dos consultas del binding.

**Issue aparte (borrador para Roberto).** El respaldo del binding base que depende del TTL, y la lectura del TTL
sin lock en `Clone`. Los dos defectos del servidor congelado (la clave de su caché sin el sistema, y `version`
por `systemVersion`) van a su repo.

## 9. Alternativa sin cambio de contrato (27-12-2026), pendiente de Roberto

La revisión previa no leyó gofhir/validator#247, que es este mismo defecto, y no evaluó su opción 2. La
conclusión de §5 («la única forma sin regresión es que la Authority opte») y la del plan de #249 §5 («sin un
cambio de contrato, cualquier política de caché sacrifica una de las dos») son falsas: los dos usos de la caché
se pueden separar.

- **Pertenencia** (`ResolveCodeInValueSet`): recuerda `Supports(false)` por canonical y cada `Unresolved` por
  consulta (value set, system, versión y code).
- **Resolución** (`ResolvesValueSet`, el respaldo del binding base): conserva la marca por canonical de hoy.

Prototipo en una copia, con el reenvío de #249 para toda Authority:
- el contraejemplo de #249 §7 da `Invalid` para B en los dos órdenes, y `ResolvesValueSet` sigue en false; con la
  caché de `main`, B queda sin decidir;
- pasa el orden «unresolved first» que `terminology_adapter_test.go` omite por #247;
- pasan `terminology` y `constraint`; en `binding` falla solo M10, que afirma el comportamiento que #249 cambia.

Costos y límites:
- un value set inexistente cuesta una llamada por code distinto, y no una por canonical (falta medirlo, como pide
  #247);
- la caché propia del servidor congelado, por value set y versión sin el sistema, puede enmascarar un código
  dentro del servidor (§5, hallazgo 2). Es un defecto del servidor: se reporta, no se rodea aquí;
- el respaldo que depende del TTL sigue como en `main`.
