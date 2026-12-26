# Plan: la versión del Coding en la pertenencia a un ValueSet (#248, incremento 3 del evaluador)

Estado: plan v1, 26-12-2026. Base: `main` en 6afe529b. Rama `fix/version-membership` (worktree `go-validator-wt-versions`).

Decisión de Roberto (26-12): #248 se hace como el **incremento 3** de
[2026-10-18-composition-evaluator.md](2026-10-18-composition-evaluator.md), ampliado. La versión del Coding llega siempre al
evaluador común, esté cargada o no. `VersionMembership` pasa a ser un modo de ese evaluador.

## 1. Revisión previa

### 1.1 Código (main 6afe529b)

- **Registro.** `codeSystems[url]` guarda la edición por defecto: la del publisher, después la de la versión de FHIR y después
  la más alta. `codeSystemsByVersion["url|v"]` guarda cada edición (`terminology.go:131-154`).
  `GetCodeSystemVersion` (`:646`) cae a la de defecto si la pedida no está cargada.
- **Ruta local.** Va de `ResolveCodeInValueSet` (`:757`) a `localAnswer(ctx, vs, system, code)` (`:864`), y de ahí a
  `memberOf` (`membership.go:66`), `inSystem` (`:314`) y `clauseCodes`/`expandClause` (`:401-415`).
  - La versión del Coding (`opts.SystemVersion`) **no llega**: solo va a la Authority.
  - La clave de `answerCache` no la incluye.
- **Dónde se lee `include.version`.** `expandClause` elige con ella la edición, y la cláusula queda incompleta si hubo
  caída (B1). `editionLacks` (`:339-352`) da Out a un código enumerado que la edición no tiene. Un exclude pasa por el
  mismo camino.
- **Versión del Coding.** Solo `systemClause` (`version_membership.go:177`) la compara con `c.Version`, y solo corre si
  `CodeSystemVersionUnknown` (`terminology.go:667`) es true: la versión no está cargada y no hay Authority.
  - Quién lo llama: `binding.go:332,586,695` y, hasta #205, `memberOf`.
- **Tests.** Ninguno cubre un ValueSet con un Coding de una versión cargada distinta de la del include (`version_test.go`,
  `version_membership_test.go`, `filter_ops_test.go:216-501`, `membership_exclude_test.go:116-149`).

### 1.2 gofhir/server (congelado)

`compiler.go:140-160` fija la edición con `include.version`, y el conjunto compilado es `Contains(system, code)`, sin
versión del Coding. **Se descarta**, igual que en el plan del evaluador.

### 1.3 Especificación (R4, R4B y R5 iguales)

- **`ValueSet.compose.include.version`:** «The version of the code system that the codes are selected from, or the
  special version '*' for all versions». Comentario: «If no version is specified, then the exact contents of the value set
  might not be known until a context of use binds it to a particular version».
- **`Coding.version`:** «The version of the code system which was used when choosing this code».

### 1.4 HL7 7.0.10 (`-tx n/a`)

Evidencia en [evidence/2026-12-26-version-membership/](evidence/2026-12-26-version-membership/). Son 78 celdas por versión
de FHIR, todas iguales en R4, R4B y R5. Se miden `memberOf` (con su gemela `.empty()`) y un binding required.
- **Include con versión concreta:** igual versión → true. Otra versión cargada → false, con el error VD («version 'w' in
  the ValueSet include is different to the one in the value ('v')») y NV. Coding sin versión → se evalúa en la versión del
  include. Versión no cargada → vacío, con NDEF y VD.
- **Include `*`:** HL7 toma `*` como una versión literal. Da NDEF y vacío para todo Coding, también sin versión, y nunca
  evalúa el exclude. **Contradice la especificación** («'*' for all versions»).
- **Include sin versión:** compara con la última edición cargada y, si el Coding trae otra, da el aviso VDV. Para la
  pertenencia ignora la versión del Coding: `whole-nover` da true para v1c aunque `c` no existe en v1. El binding agrega
  UC («Unknown code 'c' … version '1'»).
- **Dos ediciones** (`cs|1 [a]` + `cs|2 [c]`): para v2a, `memberOf` da true pero el binding da NV. **HL7 se contradice.**
- **Solo v1 cargada:** v2a contra `cs|1` da vacío con NDEF.

## 2. Plan

### 2.1 Reglas

La especificación manda; HL7 se sigue donde la especificación calla.

1. **Edición del Coding.** Un Coding con versión v se evalúa en la edición v. Sin versión, se evalúa en la edición de la
   cláusula (la del include, o la cargada por defecto).
2. **Include con versión concreta w.**
   - Coding de versión v ≠ w: la cláusula no lo selecciona.
   - v = w, o Coding sin versión: se evalúa en w. Es igual a HL7.
3. **Include `*`.** Selecciona en cualquier edición. Un Coding v se evalúa en la edición v. **Diferencia declarada**: HL7
   da vacío; se reporta a HL7 con issue y PR.
4. **Include sin versión.** Un Coding v cargado se evalúa en la edición v, porque así lo pide `Coding.version`. **Diferencia
   declarada** en el único caso que cambia, el código que existe en la última edición y no en v (`whole-nover` v1c): HL7 da
   true.
5. **Exclude.** Con versión w quita el código solo en la edición w. Con `*` o sin versión, lo quita en cualquier edición.
   Aplica la regla de evidencia del incremento 2.
6. **Versión no cargada.** Es el modo «versión no cargada» del PR 3, ahora dentro del evaluador: lo que hoy hace
   `systemClause`, sin cambio de resultado. HL7 da vacío en v3a; se compara celda por celda y se declara lo que difiera.
7. **Dos ediciones** (`two-ed` v2a): false. **Diferencia declarada** con `memberOf` de HL7, que se contradice con su
   propio binding. Se reporta.
8. **Caché.** La clave de `answerCache` lleva la versión del Coding (H10).
9. **Un solo camino.** La versión del Coding llega por `ResolveCodeInValueSet` → `localAnswer`, para bindings y `memberOf`.
   `VersionMembership` queda como un envoltorio con la misma firma, y sus llamadas en `binding.go` se simplifican solo si
   el resultado no cambia.

### 2.2 Fuera de alcance

- **Los mensajes VD, VDV y NDEF de HL7.** Son paridad de mensajes del binding y van en otro issue. Aquí solo cambia la
  pertenencia, y con ella NV.
- **B1** (la caída de `GetCodeSystemVersion`), **B2** (`lockedDate` anidado) y **B6** (cláusulas con y sin versión
  mezcladas): siguen en el backlog. Las reglas 2 a 4 no las cambian para un Coding sin versión.
- **#249**, el reenvío de la versión en los bindings a la Authority, va en su propio PR.

### 2.3 Criterio de salida

- Las celdas `blocked` por #248 en `pkg/constraint` pasan sin `t.Skip`: 6 por versión de FHIR, 2 subtests y el test del
  CodeableConcept.
- Tests nuevos con la matriz de 1.4, por `memberOf` y por binding, en las tres versiones. Cada celda queda clasificada
  como igual a HL7 o declarada (D-reglas 3, 4, 6 y 7), por regla.
- **Corpus:** la salida es idéntica a `main` en los corpus del plan del evaluador (core R4, THO, extensions, US Core,
  VSAC, IPS), salvo cambios nombrados con su fila. Un Coding sin versión no cambia.
- `VersionMembership` es un envoltorio y no queda un `versionWalk` aparte. Los resultados del PR 3 no cambian
  (`TestVersionMembership*`).
- `go test -race`, `go vet` y lint en verde. Los benchmarks `BenchmarkMembershipNested`, `...Warm` y
  `...CyclicDiamond` no empeoran frente a `main`.
- **Mutaciones**, cada una aislada:
  - versión del Coding ignorada;
  - `*` como versión literal;
  - un exclude versionado que quita en todas las ediciones;
  - la caché sin versión en la clave;
  - el Coding sin versión evaluado en la edición por defecto en lugar de la del include.

### 2.4 Reportes

- **HL7:** `*` como versión literal, y `memberOf` contra binding en `two-ed`. Issue y PR en core y en fhir-test-cases,
  publicados solo con aprobación.

## 3. Ronda adversarial 1 (Codex, 26-12-2026): no converge, con 4 altas y 2 medias

| # | Hallazgo | Resolución en v2 |
|---|---|---|
| 1, alta | La regla 4 es una política local, no lo que dice la especificación; falta `lockedDate` y una edición histórica desconocida | Aceptado: se declara como política, `lockedDate` manda (§4.1.4), y la edición no cargada va al modo versión no cargada |
| 2, alta | La regla 3 cambia el resultado de Codings sin versión (`*` buscaría en todas las ediciones) | Aceptado: **un Coding sin versión no cambia** (§4.1.1) |
| 3, alta | `clauseCache` está indexada por puntero de cláusula y comparte la expansión entre ediciones | Aceptado (§4.1.7) |
| 4, alta | Los bindings pasan opciones vacías; el Provider responde antes de la evaluación local | Aceptado en parte: la versión llega a la evaluación local por los dos caminos del binding (§4.1.8). Lo que se manda al Provider o a la Authority es #249. |
| 5, media | Los imports pierden la evidencia de edición (`VS\|w` que falta, `contains.version`) | Fuera de alcance: backlog **B7**, con su test de control |
| 6, media | El diferencial necesita deltas explícitos; `two-ed` también difiere para los Codings sin versión | Aceptado (§4.3): NV agregado o quitado por recurso y ruta. `two-ed` sin versión es una diferencia previa (B6), sin cambio. |

## 4. Plan v2 (reemplaza a §2 donde difieren)

### 4.1 Reglas

1. **Sin versión no cambia nada.** Un Coding sin `version` sigue el camino de hoy, igual a `main`, con la caída B1 y las
   cláusulas mezcladas B6. Las reglas que siguen se aplican solo cuando el Coding trae `version` = v.
2. **Include con versión concreta w.** Si v ≠ w, la cláusula no lo selecciona (igual a HL7). Si v = w, se evalúa como hoy.
3. **Include `*`.** Se evalúa en la edición v. **Diferencia declarada**: HL7 toma `*` como una versión literal. Es un
   diagnóstico para reportar a HL7, sin afirmar que el vacío sea un defecto, porque el servidor elige qué ediciones
   soporta.
4. **Include sin versión.** La edición sale de `lockedDate` si la composición lo trae. Si no, es la edición v. Es una
   **política local**, coherente con `Coding.version` («the version … used when choosing this code»), porque la
   especificación deja la edición al contexto de uso. **Diferencia declarada**: HL7 usa la última edición cargada.
5. **Edición v no cargada.** Va al modo versión no cargada (lo que hoy hace `systemClause`), sin cambio de resultado.
6. **Exclude.** Con una versión w quita el código solo si v = w. Con `*` o sin versión se evalúa en la edición v, con la
   regla de evidencia del incremento 2.
7. **Cachés.** `answerCache` y `clauseCache` se indexan también por la edición efectiva. Se prueban en frío y en
   caliente, en los dos órdenes, sobre un mismo registro.
8. **Un solo camino local.** `ResolveCodeInValueSet` → `localAnswer` recibe la versión del Coding, y los dos caminos del
   binding (`binding.go:586-597, 694-718`) se la pasan a la evaluación local. `VersionMembership` queda como un envoltorio
   del evaluador.

### 4.2 Tests

- **Matriz de §1.4** por `memberOf` y por binding, en las tres versiones. La pertenencia y el NV se registran por
  separado.
- **Controles:**
  - B1 (caída de edición) y B6 (cláusulas mezcladas), con un Coding sin versión, que deben quedar igual a `main`;
  - B7 (import `VS|w` que falta);
  - `lockedDate` con un include sin versión;
  - un código quitado en v2;
  - un filtro cuya jerarquía cambia entre ediciones;
  - un fragment, un not-present y un supplement en el exclude;
  - versiones opacas de SNOMED y LOINC (URI de edición);
  - un CodeableConcept con dos Codings, uno válido, que evita el NV.

### 4.3 Diferencial de corpus

Se mide en los corpus del plan del evaluador:
- cuántas evaluaciones de binding llevan un Coding con versión;
- los NV agregados y quitados, por recurso y ruta.

Todo NV agregado o quitado tiene que caer en una regla de §4.1. Cualquier otro cambio es un defecto.

### 4.4 Mutaciones (aisladas)

- La versión del Coding se ignora en el camino local.
- `*` se toma como una versión literal.
- Un exclude con versión quita en todas las ediciones.
- `answerCache` sin la versión en la clave.
- `clauseCache` sin la edición en la clave.
- `lockedDate` no tiene precedencia.
- Un Coding sin versión toma la rama nueva, lo que rompe la regla 1.

## 5. Ronda 2 (Codex, 26-12-2026), observaciones de planes-44 y sonda r2: no converge

- **Codex (3 altas, 1 media).** Todas vienen de la parte amplia:
  - la versión inferida contra la original del Coding;
  - `lockedDate` sin fechas de edición en el registro;
  - la frontera con la versión no cargada, la Authority, SNOMED y LOINC;
  - un diferencial por multiconjunto de issues.
- **planes-44:** `lockedDate` debe dar Unresolved; la comparación textual con versiones opacas, y el caso inverso de
  whole-nover.
- **Sonda r2** (`evidence/…/r2/`, HL7 7.0.10, R4, R4B y R5 iguales):
  - **Include sin versión:** HL7 usa la última edición, nunca la del Coding (d-v1 da false con VDV) e ignora `lockedDate`.
  - **Versiones con forma de URI:** se comparan como texto exacto, y otra versión con fecha da false con VD.
  - **Include con una versión que no es una edición cargada** (`…/ed/1`): un Coding con versión da true sin mensajes.

**Decisión de Roberto (26-12):** acotar #248 al núcleo. La unificación del incremento 3, `*`, los includes sin versión y
`lockedDate` vuelven al incremento 3 del evaluador, como incremento propio.

## 6. Plan v3: el núcleo (reemplaza a §2 y §4); ronda 3 de 3

### 6.1 Regla única

Un Coding con su **propia** `version` = v, de un sistema S, se evalúa contra una cláusula (include o exclude) de S con una
versión **concreta** w (no `*`). Si:
- v ≠ w comparadas como texto exacto (igual que HL7, r1 y r2),
- **y las ediciones v y w están cargadas las dos,**

entonces esa cláusula no selecciona el código: un include no lo incluye y un exclude no lo quita. En cualquier otro caso
la cláusula se evalúa como hoy:
- con v = w;
- con w igual a `*` o sin versión;
- con v o w sin edición cargada, que sigue en la caída B1 o en el camino de versión no cargada;
- con un Coding sin versión.

Cómo se acota:
- **La versión es la propia del Coding,** no la que se infiere ni la que se reenvía. En `memberInferred` (#205) se lleva por
  separado, así que un Coding sin system y sin versión no entra en la regla (hallazgo 1 de la ronda 2).
- **Solo el camino local,** `ResolveCodeInValueSet` → `localAnswer`. La Authority y el Provider responden antes, igual que
  hoy. Lo que se les reenvía es #249.
- **Bindings.** Los dos caminos de `binding.go` le pasan la versión del Coding a la evaluación local. Con una versión que
  no está cargada, `versionUnknown` y `VersionMembership` siguen como hoy.
- **Caché.** La clave de `answerCache` lleva v solo cuando la regla puede aplicar. `clauseCache` no cambia, porque la regla
  no cambia expansiones: solo decide qué cláusulas cuentan.

### 6.2 Coincide con HL7

En r1 y r2:
- pin1 y pin2c con otra versión cargada dan false;
- `star-excl1` con v2a da true, porque el exclude v1 no quita a v2;
- `uri-exact` con otra fecha da false;
- `uri-ed` da true, porque `…/ed/1` no está cargada.

**Diferencias que ya existen y no cambian**, para el incremento 3: `*` como versión literal en HL7, los includes sin
versión, `lockedDate`, `two-ed` y v3a.

### 6.3 Criterio de salida

- Las celdas `blocked` por #248 en `pkg/constraint` pasan sin `t.Skip`: 6 por versión de FHIR, 2 subtests y el test del
  CodeableConcept.
- Tests nuevos con las celdas de §6.2 por `memberOf` y por binding, en R4, R4B y R5, con los esperados de HL7.
- Controles:
  - un Coding sin versión;
  - un Coding sin system;
  - `*`;
  - un include sin versión;
  - una edición no cargada (v o w);
  - Authority presente;
  - versiones alternas (sin versión y explícita) sobre un mismo registro, en los dos órdenes.

  Todos deben dar lo mismo que `main`.
- **Corpus:** se compara el multiconjunto completo de issues contra `main`, con la base y el manifiesto fijados. Todo
  cambio tiene que ser un Coding con versión v contra una cláusula con w, las dos cargadas y distintas. Los de los ejemplos
  oficiales de HL7 se cuentan aparte.
- `go test -race`, `go vet`, lint y benchmarks de membresía sin regresión.
- **Mutaciones,** cada una desde HEAD limpio y con su aserción nombrada:
  - sin la regla;
  - la regla también con `*`;
  - la regla sin exigir que las dos ediciones estén cargadas;
  - la versión inferida en lugar de la propia;
  - el exclude sin la regla;
  - `answerCache` sin v en la clave.

## 7. Ronda 3 (Codex, 26-12-2026, la última): no converge; detenido

**Estado de la ronda 2:**
- **Cerrados:** versión propia contra inferida, versiones opacas, y frontera local/remota.
- **Fuera de alcance:** la unificación, `*`, includes sin versión y `lockedDate`.
- **Abierto:** la atribución del corpus.

**Abiertos de la ronda 3:**
1. **Alta.** §6.3 pide desbloquear 3 tests que cargan solo v1, mientras el Coding es v2. La regla del núcleo no los
   cambia. Van al incremento diferido, y se agregan sus pares con las dos ediciones cargadas. Las 6 celdas del motor por
   versión se mantienen.
2. **Alta.** El oráculo de §6.2 está mal en dos celdas:
   - `star-excl1`/v2a: HL7 da **vacío** con NDEF y VD, así que nuestro true es una diferencia declarada.
   - `two-ed`/v2a: pasa de true a false con la regla.

   Además, el esperado de pertenencia y el del binding (con qué diagnósticos le tocan a #248) se fijan por separado.
3. **Media.** Falta el límite de implementación:
   - la versión propia se lleva por `membership.selects` (también por los imports);
   - después de comparar el sistema y antes de `inSystem`, `answerOut` si las dos ediciones concretas son distintas y
     `CodeSystemVersionMatches` confirma las dos;
   - `answerCache` usa la v propia como clave;
   - en `binding.go:586,694` se conservan los `versionUnknown`;
   - la v local va aparte de las opciones de la Authority.
4. **Media.** Faltan aserciones que distingan:
   - sin versión y v2, alternados contra pin1 en los dos órdenes;
   - `*` registrado como texto literal, para que muera la mutación del comodín;
   - el fixture que mata cada mutante, incluido un v1 inferido contra un exclude v2;
   - en el corpus, multiplicidades con signo por recurso y ruta, más el testigo de la cláusula que causa cada cambio.

Los cuatro corrigen el criterio de salida y el oráculo, no el diseño de la regla. Se para según la carta (tope de 3
rondas), y la decisión va a Roberto.

## 8. Plan v4 (26-12-2026): v3 corregido por la ronda 3, sin otra ronda de plan

**Decisiones de Roberto (26-12):**
- Corregir e implementar sin una cuarta ronda. El code review, de hasta 3 rondas, verifica contra este §8.
- La regla exige solo que **w esté cargada**, como propuso planes-44. Con la regla del v3 (las dos ediciones cargadas)
  seguía vivo el falso positivo de #205 en el caso más común, con solo v1 cargada.

### 8.1 Regla

En el camino local, una cláusula (include o exclude) del sistema S con versión concreta w (no `*`) **cuya edición w está
cargada** no selecciona un Coding de S con versión **propia** v ≠ w. La comparación es de texto exacto, y vale esté o no
cargada la edición v. En cualquier otro caso la cláusula se evalúa como hoy:
- con v = w;
- con w igual a `*` o sin versión;
- con w no cargada (sigue la caída B1, como `uri-ed`);
- con un Coding sin versión propia.

**Dónde va** (hallazgo 3 de la ronda 3):
- La versión propia del Coding se lleva por `membership.selects`, también a través de los ValueSets importados.
- La comprobación va después de comparar el sistema y antes de `inSystem`: si w es concreta, está cargada
  (`CodeSystemVersionMatches(S, w)`) y v ≠ w, la cláusula da `answerOut`. Así cubre los filtros antes de expandir, y
  `editionLacks` y la evidencia de los excludes del incremento 2 quedan intactas.
- La clave de `answerCache` lleva la v propia. `clauseCache` no cambia.
- `binding.go:586,694`:
  - los `versionUnknown` se conservan;
  - la v local va aparte de las opciones de la Authority (#249);
  - el Provider sigue teniendo precedencia;
  - un Coding sin versión lleva la v local vacía.
- `memberInferred` (#205): la versión inferida no es la propia. Un Coding sin system ni versión lleva la v local vacía.

### 8.2 Oráculo (hallazgo 2 de la ronda 3)

Pertenencia y binding se fijan por separado. #248 solo es dueño del resultado de pertenencia y, por él, del NV. Los
mensajes VD, VDV y NDEF de HL7 quedan fuera.

| Caso | HL7 | Esperado | Clase |
|---|---|---|---|
| pin1/v2a y pin2c/v1c, las dos ediciones cargadas | false | false | igual |
| `uri-exact` con otra fecha | false | false | igual |
| `uri-ed` (w no cargada) | true | true | igual (control) |
| `star-excl1`/v2a | **vacío** | true | **declarada**: HL7 toma `*` como literal |
| `two-ed`/v2a | true (y NV en el binding) | false | **declarada**: HL7 se contradice |
| solo v1 cargada, v2a contra cs\|1 | vacío (NDEF) | false | **declarada**: w está cargada y v ≠ w |

### 8.3 Tests (hallazgos 1 y 4 de la ronda 3)

- Pasan sin `t.Skip`:
  - las 6 celdas `blocked` del motor por versión de FHIR (las dos ediciones cargadas);
  - los 2 subtests y el test del CodeableConcept con solo v1 cargada.
- Tabla de §8.2 por `memberOf` y por binding, en R4, R4B y R5.
- Controles que deben dar lo mismo que `main`:
  - un Coding sin versión;
  - un Coding sin system;
  - `*`;
  - un include sin versión;
  - w no cargada.
- Hay que distinguir:
  - un Coding sin versión y uno v2, alternados contra pin1 en los dos órdenes sobre un mismo registro: true y false;
  - `*` registrado como texto literal;
  - un v1 inferido contra un exclude v2.
- **Mutaciones**, cada una desde HEAD limpio y con el fixture que la mata nombrado:
  - sin la regla;
  - con la regla también para `*`;
  - sin exigir que w esté cargada (la mata `uri-ed`);
  - con la versión inferida en lugar de la propia;
  - sin la regla en el exclude;
  - `answerCache` sin v en la clave.

### 8.4 Corpus

Se compara contra `main`, con la base y el manifiesto fijados:
- multiplicidades de issues con signo, por recurso y ruta;
- para cada cambio, la cláusula que lo causa (w cargada y concreta, v ≠ w), incluidas las rutas agregadas de un
  CodeableConcept y de una invariante;
- los ejemplos oficiales de HL7, por separado;

## 9. Paso 5, tests primero (26-12-2026)

**Tests:**
- `pkg/constraint`: las 6 celdas del motor por versión de FHIR, los 2 subtests y el test del CodeableConcept ya no se
  saltan. star-excl1/v2a pasa a declarada (`d5star`). Se agrega `…InferredVersionIsNotTheCodingsOwn`.
- `pkg/terminology/version_pin_membership_test.go`: §8.2 y los casos discriminantes.
- `pkg/validator/version_membership_matrix_test.go`: la matriz por binding, en R4, R4B y R5, desde los `hl7-raw.json`
  (`pkg/binding` no tiene tests propios).

**Resultado con el código actual:** los tests nuevos y los que dejaron de saltarse fallan porque se ignora la versión. Los
controles (33 en la matriz) pasan con el valor de `main`.

**Celdas declaradas que §8.2 no listaba:**
- **pin1/v3a**, v no cargada: false, y HL7 da vacío. Aplica la regla «esté o no cargada v», y es lo que `systemClause` ya
  hace en los bindings.
- **Solo v1 cargada, pin1/v2a por binding:** gofhir da NV, que hoy ya da por `versionUnknown`. HL7 da vacío sin NV.

**Canal de la versión local:** para no adelantar #249, la versión del Coding llega a la evaluación local por un campo
propio de `LookupOptions`, separado de `SystemVersion`, que es lo que se le manda a la Authority. El helper `vpResolve` de
los tests se ajusta a ese canal.

## 10. Paso 6: implementación (26-12-2026)

**Cambios:**
- `LookupOptions.CodingVersion`: un canal local, separado de `SystemVersion`.
- `pinsOtherEdition`, en `membership.selects`, después de comparar el sistema y antes de `inSystem`.
- `answerCache` lleva la versión en la clave.
- Los bindings pasan `CodingVersion` y conservan `versionUnknown`.
- El adaptador de `memberOf` pasa solo la versión propia.

**Tests:** `terminology`, `constraint` y `binding` pasan con `-race`.

**Celda reclasificada.** `pkg/validator` falló en `star-excl1/v3a`, que el test tenía como control con el valor de
`main`. Por §8.1 el exclude fija la edición 1, que está cargada, y como v = 3 ≠ 1 no quita `a`. La celda pasa a declarada
(true; HL7 da vacío), igual que star-excl1/v2a. El valor sale de la regla del plan, no del código.

**Benchmarks `BenchmarkMembership*`:**
- Nested: 3091 contra 3092 asignaciones por operación.
- CyclicDiamond: 20 contra 20.
- El tiempo queda dentro del ruido.

## 11. Paso 7: mutaciones y corpus (26-12-2026)

**Mutaciones.** Son 10 mutantes, cada uno aislado en una copia.
- En la primera pasada murieron 7 (M1-M3 y M5-M8).
- Sobrevivieron 3. Se agregó un test que mata a cada uno:
  - **M4**, la versión inferida tomada como propia: `TestFhirpathTermService_MemberOfInferredCodingKeepsEmptyOwnVersion`.
  - **M9**, la comparación por prefijo: `TestVersionPinMembershipVersionIsNotMatchedByPrefix`.
  - **M10**, `CodingVersion` copiada a `SystemVersion` en el binding:
    `TestCodingInValueSetDoesNotForwardCodingVersionAsSystemVersion`.
- Al final mueren los 10. El detalle está en el scratchpad, `v248-mutations.md`.

**Corpus** (`evidence/…/corpus/`). Se corrió `hl7diff same -baseline 6afe529b -heavy` sobre el manifiesto
`testdata/m12-slice-scoping/corpus.json`: 62 grupos más los 5307 ejemplos de `hl7.fhir.r4.examples`.
- **Resultado:** IDENTICAL, sin cambios, también en los ejemplos oficiales de HL7.
- **Lo que no cubre:**
  - casi no tiene un Coding con versión que llegue a un include fijado;
  - no trae los ejemplos de R4B y R5.

  Esos casos los cubren los tests (la matriz y los fixtures).

## 12. Code review, ronda 1 (26-12-2026)

Siete hallazgos, todos confirmados:

1. **`CodingVersion` llegaba a la Authority.** `ResolveCodeInValueSet` le pasaba `opts` completo. Ahora le pasa una copia con
   `CodingVersion = ""` y `SystemVersion` como llega. Tests con una Authority que registra las opciones, por el binding
   (`pkg/binding/version_authority_test.go`) y por `memberOf` (`pkg/constraint`, un test nuevo y la aserción del existente).
2. **Fixtures URI de r2 sin cubrir.** `TestVersionMembershipMatrixURIVersions` compara `uri-exact` y `uri-ed` (control, w sin
   cargar) en R4, R4B y R5, con `memberOf` y NV por separado y los valores de los `hl7-raw.json` de r2 (el test falla si lo
   esperado no es lo que HL7 respondió).
3. **Cláusulas con filtros e imports sin test.** `version_pin_membership_test.go`: include con filtro `is-a` fijado a la 1 y un
   value set que importa uno fijado; Coding v2 no es miembro, v1 sí, sin versión propia como en `main`.
4. **Coding suelto sin test.** `pkg/binding/version_standalone_coding_test.go`: binding required sobre un Coding suelto por
   `validateCodingBinding`, v2 con NV, v1 sin NV.
5. **Cero sondas fallidas se leía como true.** `vmDecode` exige exactamente dos claves distintas fallidas entre mot, mof y moe;
   con otra cantidad el test falla.
6. **Plan.** §8.4 y §11 corregidos: una Authority con `Supports=false` devuelve Unresolved (`terminology.go`) y no cae a la
   evaluación local; el punto «no medido» se quitó.
7. **Higiene de la evidencia (repo público).** Los 9 `hl7-stdout.txt` tenían rutas absolutas locales: reemplazadas por
   marcadores (`<HOME>`, `<TMPDIR>`, `<EVIDENCE_DIR>`). Se quitaron las instancias de r4, r4b y r5 que ningún test lee (se
   regeneran con `gen.py`); los `hl7-raw.json`, los IG y las instancias de r2 se conservan.

**Mutaciones (juego completo M1–M16, uno por vez en una copia):** mueren los 16.
- M1–M10, los de §11: mueren todos, incluidos M4, M9 y M10, que sobrevivían en la primera pasada.
- M11, la Authority recibe `CodingVersion`: `TestCodingInValueSetDoesNotForwardCodingVersionAsSystemVersion`.
- M12, el binding descarta las versiones con forma de URI: `TestVersionMembershipMatrixURIVersions`.
- M13, la regla no actúa en cláusulas con filtros: `TestVersionPinMembershipFilteredClause`.
- M14, la versión del Coding se borra al importar: `TestVersionPinMembershipImportedValueSet`.
- M15, el binding del Coding suelto pierde `CodingVersion`: `TestValidateCodingBindingStandaloneCodingVersion`.
- M16, cero sondas fallidas se leen como true: `TestVMTriStateRequiresExactlyTwoFailedProbes`. Su primera versión sobrevivía:
  la lectura de datos correctos nunca da cero, así que se separó la lectura pura (`vmTriState`) y se probó con 0, 1 y 3.


## 13. Code review, ronda 2 (Codex, 26-12-2026)

Los 6 hallazgos de la ronda 1 quedaron cerrados, cada uno verificado con su mutación.

**Hallazgos nuevos y su resolución:**
1. **Medio.** `ResolveCodeInCodeSystem` le reenviaba `CodingVersion` a la Authority.
   - Ahora le pasa una copia con el campo vacío.
   - `TestCodingVersionDoesNotReachAuthority` cubre los dos caminos: el del ValueSet y el del CodeSystem.
   - La mutación que vuelve a reenviarlo falla en el camino del CodeSystem.
2. **Medio.** `run.sh` corría sobre la evidencia recortada y habría sobrescrito el oráculo con menos entradas. Ahora
   `run.sh` y `r2/run.sh` corren antes `gen.py`.
3. **Bajo.** Faltaba `uri-ed__a-nover`. Entra como control igual a `main`:
   - gofhir da true, y no hay NV;
   - HL7 da vacío, sin NV.
4. **Bajo.** Los logs tenían la ruta del JDK. Ahora dice `<JAVA_HOME>`.

## 14. Code review, ronda 3 (Codex, 26-12-2026, la última): no converge formalmente

Los hallazgos 1, 3 y 4 de la ronda 2 quedaron cerrados, cada uno verificado con su mutación.

**Abiertos y su resolución después de la ronda**, sin una cuarta ronda:
- **Medio.** `run.sh` y `r2/run.sh` seguían corriendo aunque `gen.py` fallara. Ahora llevan `|| exit $?`. Sin `python3`
  en el PATH, el runner termina con código 127 antes de llamar a Java.
- **Bajo.** El control `uri-ed__a-nover` comprobaba solo la ausencia de NV en HL7. Ahora exige el resultado completo
  registrado (`empty`, sin NV).

Ninguno toca código de producción. Según la carta (tope de 3 rondas), la decisión de cerrar va a Roberto.
