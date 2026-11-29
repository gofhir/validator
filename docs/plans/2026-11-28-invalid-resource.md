# Incremento 2a del frente mhd: el recurso inválido se lee como ausente

Rama `fix/invalid-resource`, desde `255a0e7` (PR #225, sin mergear). Revisión previa:
[evidence/2026-11-27-invalid-resource/prior-review.md](evidence/2026-11-27-invalid-resource/prior-review.md).
El usuario decidió (27-11-2026) partir el recurso inválido en dos incrementos:

- **2a, este:** el predicado, la vista sin el objeto roto (`bdl-5`, `bdl-3a`, `inv-1`) y el slicing (C1, C2, C3, B1).
- **2b, el siguiente:** destinos de referencia (`BadTargetType`, «Found Resource»), contenidos rotos
  (`CONTAINED_ORPHAN_DOM3`, `Resource_RES_ID_Missing`) y la cascada de mhd 11 y 13.

## 1. Regla (HL7 7.0.4, R4, R4B y R5)

Un objeto JSON en una posición de tipo `Resource` cuyo `resourceType` falta, no es string, es `""` o no nombra un tipo
de recurso conocido recibe el error de estructura. Después **ninguna fase lo lee**: no cuenta para FHIRPath, no calza
en ningún slice y no se validan sus hijos. Las sondas lo muestran en todas las posiciones probadas:
`Bundle.entry.resource`, `DomainResource.contained`, `Parameters.parameter.resource` y `Bundle.entry.response.outcome`
(revisión previa; `probes/positions/`).

La especificación (json.html#resources) dice que un objeto sin `resourceType` válido no es un recurso; no dice qué hace
el resto de la validación con él. Que no lo lea ninguna fase es la lectura de HL7 y es la que ya hace gofhir con todo
valor mal escrito: `structural.Normalize` lo informa y lo quita, «so that no phase reads it» (`normalize.go:72-78`).

## 2. Alcance (v4, aprobado por el usuario el 28-11-2026)

1. **`Normalize` quita el recurso roto.** Hoy, los dos sitios que lo informan (`structural.go:493-510` para
   `contained` y `:533-545` para un elemento de tipo `Resource`) informan y saltan, pero no registran la eliminación.
   Pasan a registrarla con el mecanismo que ya existe: `dropItem` en un arreglo (`contained`) y `drop` en un elemento
   simple, con la renumeración y `Written` para la ruta escrita.
   - **Cambio de arquitectura, explicado antes de implementarlo.** Ninguno: es el mismo camino que un valor mal escrito.
     Lo que cambia es que hoy `Normalize` solo quita valores según su forma JSON, y con esto quita también un objeto
     según su `resourceType`. Para un tipo desconocido (`"Foo"`), eso consulta el registro, que `Normalize` ya tiene
     (`v.registry.GetByType`).
   - **El informe pasa por `Normalize`.** Al quitarse el objeto, la fase estructural ya no lo ve. Los tres diagnósticos
     (`DiagStructureResourceTypeWrongJSONType`, el de `resourceType` ausente y `DiagStructureUnknownResource`) se suman
     al filtro de `Normalize`, con la ruta escrita, igual que `ArrayExpected` cuando las ediciones se aplican.
   - Un recurso roto como raíz no cambia: la validación termina en `validator.go:678`.
   - **Qué es «tipo desconocido» (A1, refutado con HL7):** un nombre que `GetByType` no encuentra en el registro de la
     versión, la misma prueba que hoy da `Unknown resourceType`. HL7 no quita un `resourceType` `HumanName`, `Resource`
     ni `DomainResource`: los lee como ese tipo y da «Found HumanName» (`plan-r1/`). `ActorDefinition` se quita en R4 y
     se lee en R5. No se exige que el tipo sea un recurso concreto.
   - **Un `contained` escrito como objeto suelto y roto (A2):** HL7 lo envuelve y además lo quita (`plan-r1/single-num`).
     En `edit.on`, `wrapped` gana sobre la lista de ítems quitados, así que `wrap` más `dropItem(0)` dejaría el objeto
     envuelto (B2 de Codex corrige la explicación de v2). En ese caso se registra la eliminación del elemento entero
     (`dropped`, que `edit.on` revisa primero): no queda ningún ítem, y un arreglo sin ítems no es un valor (json.html).
     El informe de «must be a JSON array» se conserva.
   - **Si `apply` falla (A5):** los datos quedan como se escribieron, igual que con cualquier valor mal escrito hoy. La
     fase estructural informa el recurso roto sobre ellos, una sola vez. Un test lo fija con una falla inyectada. La falla
     de `Encode` después de editar es un riesgo previo común a todas las ediciones: queda registrada y fuera de este
     alcance.
1b. **El recurso roto se quita sin renumerar (v4, §9).** HL7 deja de un recurso roto un nodo vacío: FHIRPath no lo ve,
   pero lo que sigue conserva el índice escrito (`plan-r2/renum`: `org-1` en `contained[1]`). Un valor mal escrito, en
   cambio, lo quita y renumera (`plan-r3/`: `ext-1` en `extension[0]`), como hace gofhir hoy.
   - Hay una edición nueva para el recurso roto, registrada aparte de `drop` y `dropItem`. En `Raw` y en los datos, el
     objeto desaparece como con `dropItem`, pero `edits` recuerda que la renumeración no se informa.
   - La salida pasa por la misma función `locate`, que reescribe a la ruta escrita la `Expression` de un issue solo en
     los segmentos de arreglo donde hubo un recurso quitado. La línea y la columna se buscan con esa misma ruta. Los
     issues ya escritos (`writtenIssues`) no se tocan, y las ediciones de valores mal escritos siguen igual.
   - **Cambio de arquitectura, explicado antes de implementarlo:** hasta ahora, la salida podía llevar una ruta distinta
     de la que se usa para la línea y la columna. Con esto, para esta clase de edición, son la misma.
   - Va después de la deduplicación (`dropReported`). Dos rutas de la instancia editada no pueden llevar a la misma
     ruta escrita, porque la traducción es inyectiva por arreglo. Un test lo fija.
   - Una ruta que `Written` no reconoce (FHIRPath, `ofType()`, el nombre de un slice) vuelve sin cambios. Un test lo
     fija.
   - C1 deja de aplicar, porque bajo los metadatos de un primitivo no hay recursos. La sonda queda como caso de
     regresión: nada cambia en `extension[0]`.
2. **El predicado.** `slicematch.IsResource` exige además un string no vacío (C1). Después de 1 ya no le llega un
   objeto roto de la instancia; sigue siendo la guarda del índice y de `ResolveScoped`. La regla del tipo conocido
   vive en `Normalize`, que tiene el registro. `slicematch` no lo tiene, y no se le agrega.
3. **Lo que sale solo, y se mide:**
   - `bdl-5` en la entry y, en R5, `bdl-3a` en el Bundle;
   - `inv-1` en `Parameters.parameter`;
   - `Validation_VAL_Profile_NotSlice` con discriminador `type` (C2) y con `profile`;
   - con `#c1` a un contenido roto: `CantResolve` y `ref-1` (medido sobre la instancia sin el objeto, `probes/as-left/`).
4. **Divergencia nueva conocida, que corrige 2b:** con una entry rota a la que apunta una referencia, HL7 da
   `BadTargetType` (error) y gofhir pasaría a dar `Bundle_BUNDLE_Not_Local` (warning), que es lo que da HL7 sin el
   objeto (`probes/as-left/l-bref`). No cambia el veredicto, porque el error de estructura sigue.

**Fuera de alcance:**

- todo lo de 2b;
- el texto de `""` y `"Foo"` («does not appear to be a FHIR resource (unknown name '…')»), que no cambia veredictos;
- el slicing de `value[x]` en Parameters de Patch (mhd 01 y 02, `entry[2]`), un defecto aparte que va a la cola;
- el discriminador `value` o `pattern` sobre `resource.resourceType` (`NoteCannotEvaluate`), también aparte;
- `fullUrl` (grupo 08).
- `CantResolve` en `.reference`, cuando HL7 lo da en la Reference (A7). Es una divergencia previa, de todo `#id` que no
  resuelve, y se ve igual sin el recurso roto (`as-left/l-cref`). Queda como excepción marcada en el esperado y va a la cola.
- Contextos externos (`WithContainer`, `WithContainingResource`) (A8). Son entradas del llamador, no la instancia que
  se valida; un destino roto en ellos es de 2b (destinos de referencia).
- `HumanName` como `resourceType`: gofhir da además `Unknown element 'resourceType'`. Es una diferencia previa y sin
  relación con este incremento.

## 3. Criterio de salida

1. Las sondas `b-*`, `s-*`, `c-*`, `pp-*` y `oc-*` dan los errores de HL7 en R4, R4B y R5, salvo:
   - las de 2b (`BadTargetType`, `CONTAINED_ORPHAN_DOM3`, `Resource_RES_ID_Missing`);
   - los textos registrados.

   Los esperados salen de `hl7.json` (paso 5), no de correr gofhir.
2. mhd 13: el `NotSlice` de `entry[1]`. La cascada (`entry[0]`, `Minimum_SLICE`) es de 2b.
3. Datos reales (11.374 archivos, como en el incremento 1): ningún veredicto cambia. Cada issue nuevo o perdido se
   clasifica contra HL7.
4. Mutaciones de los oráculos: todas mueren.
5. `make check` en verde.

## 4. Tests (paso 5)

- `pkg/validator/invalid_resource_test.go`: las 27 sondas de la revisión previa más `pp-*` y `oc-*`, × 3 versiones.
  Lee `testdata/invalid_resource/expected.json`, hecho por un script desde los `hl7.json` (mapa de mensajes de HL7 a
  los diagnósticos de gofhir, cada uno con su sección de la especificación). Compara el conjunto de errores por caso,
  en ubicación y diagnóstico. Las excepciones de 2b van marcadas en el esperado y no se piden.
- `pkg/structural`: test de `Normalize` con un recurso roto en cada posición. Comprueba:
  - que `Raw` ya no lo tiene;
  - que `Written` devuelve la ruta escrita del objeto que sigue;
  - que el issue aparece una sola vez.
- **Cobertura (A4):** las cinco formas (sin tipo, numérico, objeto, `""`, `"Foo"`) en cada posición y en las tres
  versiones, R4B incluida. Se agregan:
  - `Parameters.parameter.part.resource`;
  - Bundle dentro de Bundle;
  - un contenido roto dentro de un contenido de una entry;
  - el `contained` suelto (A2);
  - `HumanName`, `Resource` y `DomainResource`, que no se quitan en ninguna versión (A1);
  - `ActorDefinition`, que se quita en R4 y R4B y se lee en R5 (B1). El esperado de R4B se mide aparte.
- **Ruta escrita (B2):** después de un contenido quitado, un contenido válido con una invariante que falla y uno con un
  hijo que falla. Lo mismo con dos quitados anidados, con el `contained` suelto y con dos perfiles en la raíz. Se
  comprueban la expresión y la línea y columna, contra HL7.
- **Oráculo (A6):** el test falla si falta un caso o una versión, y compara multiconjuntos de (severidad, ubicación,
  diagnóstico), así que un informe duplicado se ve. `cmp.py` queda como herramienta de la evidencia, no como oráculo.
- **Ubicación escrita (A3):** el test revisa la expresión y la línea y columna de `enrichLocations`. Se prueba después
  de dos objetos quitados en profundidades distintas y con dos perfiles en la raíz.
- Metamórficos:
  - el orden de las claves del objeto roto no cambia el resultado;
  - un contenido roto antes o después de uno válido renumera bien;
  - dos objetos rotos en el mismo arreglo se quitan los dos.
- Regresión: el guard de sobre-indexación y `TestScopeInvariantSeesTheResolveChainQueries` siguen en verde.

## 5. Mutaciones (paso 7)

En una copia:

- no quitar en `contained` y sí en el elemento;
- y al revés;
- no consultar el registro, de modo que `"Foo"` se conserve;
- aceptar `""` en `IsResource`;
- no pasar el diagnóstico por el filtro de `Normalize`, para que se pierda;
- duplicarlo;
- `Written` sin renumerar;
- quitar el objeto que sigue al roto;
- tocar el esperado de un caso de cada versión.
- envolver sin quitar el `contained` suelto (A2);
- informar dos veces en el camino de respaldo (A5);
- quitar un caso del esperado, para comprobar que el oráculo lo detecta (A6).
- no reescribir `Expression` después de un recurso quitado (B2);
- reescribir también después de un valor mal escrito quitado (contradice `plan-r3/`);
- reescribir los issues ya escritos, lo que traduce dos veces.

## 6. Dependencias y ADR

Sin dependencias nuevas. ADR-005 (la regla de `resourceType` en JSON) se amplía con la consecuencia: un objeto que no es
un recurso, en una posición de recurso, se quita como cualquier valor mal escrito. Lleva la sección de json.html y estos
tests. No se escribe ningún nombre de recurso ni de elemento: las posiciones salen del tipo `Resource` del snapshot, y los
tipos conocidos, del registro.

## 7. Ronda adversarial 1 (Codex, 28-11-2026)

Codex no pudo escribir en la copia (el sandbox rechazó `mkdir`) y revisó leyendo. Cada hallazgo se verificó aquí;
las sondas están en `evidence/2026-11-27-invalid-resource/plan-r1/` (HL7 7.0.4, R4 y R5).

- **A1 (alta según Codex): rechazado, con HL7.** HL7 no quita un nombre que el registro conoce, sea de tipo de dato o
  abstracto (`c-HumanName`, `c-Resource`, `c-DomainResource`). La regla es la del registro de la versión
  (`c-ActorDefinition`, R4 frente a R5). Los casos pasan a los tests (§2.1, §4).
- **A2 (alta): aceptado.** `single-num`: HL7 envuelve y quita. Se resuelve en §2.1, con test y mutación.
- **A3 (media): aceptado.** Se agregan pruebas de la expresión y de la línea y columna (§4).
- **A4 (media): aceptado.** Faltaban R4B y las cinco formas en las posiciones; se agregan los casos anidados (§4).
- **A5 (alta, sospechado): aceptado en parte.** El camino de respaldo se define y se prueba (§2.1). La falla posterior a
  la edición es previa y común a todas las ediciones: registrada, fuera de alcance.
- **A6 (media): aceptado.** `cmp.py` no fallaba ante casos faltantes. El oráculo es el test Go, con multiconjuntos y
  mutaciones (§4, §5). `cmp.py` también se corrigió: ahora tolera salidas sin issues.
- **A7 (media): aceptado como excepción.** Es previo a este incremento y no depende del recurso roto (§2, fuera de
  alcance).
- **A8 (media, sospechado): rechazado para este alcance.** Los contextos externos son entradas del llamador; los destinos
  rotos son de 2b (§2, fuera de alcance).

## 8. Ronda adversarial 2 (Codex, 28-11-2026)

El sandbox de Codex volvió a rechazar toda escritura, y la revisión fue otra vez de lectura. Lo verifiqué aquí
(`evidence/2026-11-27-invalid-resource/plan-r2/`).

Codex da por sólidas las resoluciones de A1, A2 (el resultado, no la explicación), A5 (si los tres diagnósticos quedan
dentro de la guarda `applied`), A6, A7 y A8. Por lectura, no encontró ningún consumidor que lea el objeto roto después
de quitarlo: los índices se crean después de normalizar, y las restricciones y las comprobaciones especulativas leen los
bytes normalizados.

- **B1 (media): aceptado.** En §4, v2 decía que `ActorDefinition` no se quita; en R4 sí se quita. Corregido (§4).
- **B2 (media, sospechado): confirmado con HL7 y aceptado.** `plan-r2/renum`: HL7 informa en `contained[1]`. Sin traducir
  `Expression`, gofhir lo informaría en `contained[0]`. Corrección en §2.1b.

## 9. Ronda adversarial 3 (Codex, 28-11-2026): no converge

Esta ronda también fue de lectura, porque el sandbox rechazó la escritura. Codex informa que no revisó los demás
puntos del encargo: deduplicación, otras salidas, B1 y B2.

- **C1 (media, confirmado por lectura).** Una edición bajo los metadatos de un primitivo (`_birthDate.extension`) se
  registra con la ruta con guion bajo. La expresión que se informa no lo lleva, así que `Written` no la encuentra.

La sonda de C1 (`plan-r3/`) muestra algo más grave: **§2.1b de v3 contradice a HL7.** Con
`"_birthDate":{"extension":[7,{…}]}` y con `"extension":[7,{…}]`, HL7 informa `ext-1` en `extension[0]`, es decir, con el
índice ya renumerado. HL7 trata distinto dos casos:

- **Un valor mal escrito:** lo quita y renumera lo que sigue. gofhir ya hace eso, y su `Expression` renumerada coincide
  con HL7. Reescribir toda `Expression` (v3) rompería este caso.
- **Un recurso roto:** conserva un nodo vacío, sin tipo ni hijos. No renumera (`plan-r2/renum`: `org-1` en
  `contained[1]`), y FHIRPath no lo ve (`bdl-5`, `inv-1`).

**Propuesta v4:**

- Una edición nueva, que quita el recurso roto **sin renumerar**. Se registra aparte de `drop` y `dropItem`.
- La salida traduce a la ruta escrita solo las rutas que pasan por un arreglo con esa clase de edición.
- Las ediciones de valores mal escritos siguen como hoy.
- Así, C1 deja de aplicar: bajo los metadatos de un primitivo no puede haber un recurso.
- Lo demás de v3 se mantiene.

Esto era la tercera ronda. Se detiene y decide el usuario.

**Decisión del usuario (28-11-2026):** se aprueba v4 (§2.1b).

## 10. Tests (paso 5, 28-11-2026)

Evidencia en `evidence/2026-11-27-invalid-resource/tests/`:

- `mk_cases.py` genera 77 casos y los perfiles en `pkg/validator/testdata/invalid_resource/`.
- `run_hl7.sh` corre HL7 7.0.4 en R4, R4B y R5 (`hl7-<v>.json`, `.log`).
- `summarize.py` escribe `expected.json`.

El test es `pkg/validator/invalid_resource_test.go`:

- `TestInvalidResourceMatchesHL7` compara por caso y versión el multiconjunto de errores de tres tipos: `constraint:<clave>`,
  `not-slice` y `resource-type`. Falla si falta un caso o una versión, y verifica que no haya issues dentro de un objeto
  quitado.
- `TestInvalidResourceLaterItemKeepsItsWrittenPath` comprueba la expresión y la línea de `org-1` en `contained[1]`. Hoy
  pasa porque no se quita nada: es la guarda de B2.

Los esperados confirman v4:

- `org-1` va en `contained[1]` y en `contained[2]` (`renum-*`, `two-broken`, `nested-renum`), y `ext-1` en
  `extension[0]` (`prim-*`).
- `ActorDefinition` se quita en R4 y R4B y se lee en R5.
- `inv-1` también falla en `part`.
- En R5, `bdl-3a` aparece también en un Bundle anidado.

Divergencias previas que no cambian aquí (`irKnown`, a la cola):

- `HumanName` como `resourceType`: HL7 da `ele-1`, y gofhir, `Unknown element 'resourceType'`.
- Dos perfiles cerrados: HL7 da un `NotSlice` por perfil, y gofhir los junta.

Rojo (`tests/red.txt`): 174 de 231 subtests fallan antes de implementar. Los 57 que pasan son controles: los nombres
que se conservan, `oc-*`, `prim-*` y las entries sin `resource`.

## 11. Implementación y validación (pasos 6 y 7, 28-11-2026)

**Implementación.** La hizo Sonnet, siguiendo v4.

- **`shape.go`.** Una posición de recurso es `registry.HoldsResource(elemDef)`. Un objeto ahí es un recurso si su
  `resourceType` nombra un tipo que el registro conoce (`isResource`).
  - Un ítem que no lo es se quita con `edits.dropResource`, que registra el índice en `arrayEdit.resources`.
  - Un elemento simple, o el `contained` suelto, se quita entero (`drop`).
- **`normalize.go`.**
  - Los tres diagnósticos de `resourceType` pasan por el filtro, dentro de `applied`.
  - `WrittenResources` traduce solo en arreglos con recursos quitados. El índice es el escrito, menos los valores mal
    escritos quitados antes (`hl7Index`).
- **`validator.go`.** `rewriteExpressions` va después de `enrichLocations` y reescribe `Expression` con `express`, que
  no toca los issues ya escritos. La línea y la columna usan la ruta escrita completa (`locate`).
- **`IsResource`** exige un string no vacío.
- **ADR-005** tiene una sección nueva con esta regla.
- **Tests unitarios** en `pkg/structural/invalid_resource_test.go`. Con `apply` fallido (A5), se pasa como `raw` algo que
  no es JSON.
- **Desvíos:**
  - Un `{}` en posición de recurso se sigue informando como objeto vacío y no se quita; el oráculo pasa así.
  - Un arreglo con un valor mal escrito y un recurso roto descuenta el primero. Lo midió HL7 (`step7/mixed/`) en los dos
    órdenes, y los casos `mix-*` se agregaron a los tests: hay 79 casos.

**Verificado por mí:**

- `TestInvalidResource*` en verde (`tests/green.txt`).
- `pkg/structural`, `pkg/slicematch`, `internal/scopeindex` y `pkg/registry` en verde.
- `make check` en verde (`tests/make-check.txt`).
- Quedó un bucle de espera del subagente (`pgrep -f "make check"`), que se encontraba a sí mismo; lo maté por PID.

**Datos reales** (`step7/real/*.rep`, `real.sh` de `2026-11-18-definition-layers-descent/step7/`, base `255a0e7`). Son 11.374
archivos: IPS, mCODE, US Core 6.1.0 y los core de R4, R4B y R5. No hay informes nuevos ni perdidos, ni veredictos
cambiados.

**mhd** (`step7/mhd/`, base frente a la rama, `-ig ihe.iti.mhd#4.2.5`):

- **01, 02 y 04:** en lugar de «Invalid reference target type 'Device-roto'» salen `ref-1`, «Contained resource … not
  found» y `REFERENCE_AGGREGATION_MODE`. hl7diff empareja este último con `Reference_REF_NotFound_Bundle`, como en HL7.
- **11 y 13:** sale el `NotSlice` de la entry rota, como en HL7. Además sale el aviso `Not_Local`, la divergencia conocida
  de §2.4, que corrige 2b.
- **Quedan para 2b:** `BadTargetType`, `CONTAINED_ORPHAN_DOM3`, `RES_ID_Missing` y la cascada de SubmissionSet.

**Mutaciones** (`step7/mutations.py` y `step7/mut.txt`). Se corrieron sobre una sola copia, aplicando y revirtiendo cada
una. Mueren 17 de 17.

- Las 13 de código del §5 y las cuatro del esperado (M14a–c, una por versión, y M15, un caso quitado).
- M4 (`IsResource` acepta `""`) sobrevivió la primera pasada: después de `Normalize` ningún `""` de la instancia llega al
  índice. Pero el índice también recibe contenedores externos, que no pasan por `Normalize`.
  `TestResolveOfANonResourceIsNotAFailure` suma el caso `empty`, y con él M4 muere (`step7/mut-m4-rerun.txt`): sin la
  guarda, el índice aborta con «internal error».

## 12. Code review (paso 8)

### Ronda 1 (Codex, 28-11-2026)

El sandbox volvió a rechazar las escrituras, así que la revisión fue de lectura. Codex no revisó: arreglos anidados,
`Expression` con varias entradas, la deduplicación ni la concurrencia.

- **R1 (media): confirmado con HL7 y corregido.** `hl7Index` comparaba cada eliminación con un índice que iba
  descontando. El caso nuevo es `mix-interleaved` (`[5, {rt:7}, 5, Organization]`): HL7 da `org-1` en `contained[1]` en
  las tres versiones, y gofhir lo daba en `contained[2]`. Ahora cuenta las eliminaciones por forma anteriores al índice
  escrito y resta una vez. Hay 80 casos, y la mutación M16 reintroduce el defecto.
- **R2 (media): rechazado como cambio de comportamiento, corregido en el comentario.** Codex propone que una expresión
  con un fragmento de FHIRPath vuelva entera sin cambios. Pero `written` ya traducía así antes del incremento, y el
  prefijo de instancia nombra el nodo que HL7 informa con su índice escrito. El comentario de `WrittenResources`
  prometía otra cosa: se corrigió. El test fija `Patient.contained[1].where(id='a')` → `[5]`.
- **R3 (baja): aceptado.** Los comentarios nuevos de producción y del test pasaron al español.

Mutaciones antes de la ronda 2 (`step7/mut-r1.txt`): mueren 18 de 18, M4 y M16 incluidas.

### Ronda 2 (Codex, 28-11-2026): converge

Codex no deja hallazgos. Por lectura confirma que R1, R2 y R3 se sostienen. También revisó, por lectura, las zonas que
faltaban:

- eliminaciones anidadas en varios niveles;
- arreglos envueltos;
- `Expression` con varias entradas;
- la deduplicación, que va antes de reescribir;
- issues que se agreguen después, y no hay;
- estado compartido entre validaciones, que no hay: todo se asigna por llamada.

No pudo ejecutar nada (sandbox). Lo que pedía ejecutar ya lo cubre el repo: el anidado con una entry rota antes es
`nested-renum`, con esperado de HL7, y la detección de carreras corre en `make check` (`-race`).

## 13. Cierre (paso 9, 28-11-2026)

- **`make check` en verde** (`GOTOOLCHAIN=go1.25.13`, `evidence/2026-11-27-invalid-resource/closing-make-check.txt`).
  La primera corrida falló por `godot`, en una oración del comentario traducido que empezaba en minúscula. Se
  corrigió.
- **Criterio de salida (§3):**
  1. Los 80 casos dan los errores de HL7 en R4, R4B y R5, con las excepciones de 2b y las de `irKnown`.
  2. mhd 13 da el `NotSlice` de la entry rota.
  3. En los datos reales no hay cambios.
  4. Mueren 18 de 18 mutaciones.
  5. `make check` está en verde.
- **ADR-005** quedó ampliado con la regla: un objeto que no es un recurso se quita y lo que sigue conserva su índice
  escrito.
- **Code review:** convergió en la ronda 2.
- **Pendiente:**
  - El incremento 2b: `BadTargetType` («Found Resource»), `CONTAINED_ORPHAN_DOM3`, `Resource_RES_ID_Missing`, la
    cascada de mhd 11 y 13, y el aviso `Not_Local` (divergencia conocida, §2.4).
  - A la cola:
    - `HumanName` como `resourceType` (`ele-1`);
    - dos perfiles cerrados (un `NotSlice` por perfil);
    - `CantResolve` en `.reference` (A7);
    - el slicing de `value[x]` en los Parameters de Patch (mhd 01 y 02);
    - el discriminador `value`/`pattern` sobre `resource.resourceType`;
    - la falla de `Encode` después de editar (A5).
