# Perfiles de otro tipo que el recurso (#255, sexto PR)

Rama `fix/profile-of-another-type`, desde `8b98fff0`.

## 1. Revisión previa (28-12-2026)

**Especificación** (R4, R4B y R5; mismas frases):
- `StructureDefinition.type`: «Otherwise the structure definition is a constraint on the stated type (and in this case, the type cannot be an
  abstract type)». Un perfil sobre `DomainResource` o `Resource` no es válido.
- `Resource.meta.profile`: «An assertion that the content conforms to a resource profile». `validation.html`: «Check that any rules in profiles
  have been followed», incluidos los de `meta.profile`.
- `$validate`, `profile`: «If a profile is nominated, and the server cannot validate against the nominated profile, it SHALL return an error».
- Ninguna de las páginas leídas dice qué hacer si el tipo del perfil no es el del recurso.

**Medido:** gofhir en `8b98fff0` y HL7 7.0.10 con `-tx n/a`, en las tres versiones; los conteos de HL7 son iguales en las tres. Perfiles propios:
uno de Patient que exige `identifier`, uno de DomainResource que exige `text`. «Malo» es un Observation sin `status` ni `code`; «bueno» los tiene.

| Caso | gofhir | HL7 |
|---|---|---|
| malo, pide Patient | 1 error, solo `identifier`; no dice que falten `status` y `code` | 1 error: el tipo no coincide |
| bueno, pide Patient | 3 errores: `status` y `code` «desconocidos», falta `identifier` | 1 error: el tipo no coincide |
| malo, pide el tipo `DomainResource` | **0 errores** | 1 error: el tipo no coincide |
| malo, declara el tipo Patient | **0 errores** | los 2 de su tipo |
| malo, declara el perfil de Patient | 1 error, solo `identifier` | los 2 de su tipo y `identifier` |
| bueno, declara el perfil de Patient | 3 errores engañosos | los mismos 3 |
| malo, declara el de Patient y uno de Observation | 4 errores: los de los dos | 6: los mismos, `status` y `code` también por el tipo |
| bueno, declara el tipo base `DomainResource` | 2 errores falsos, `status` y `code` «desconocidos» (medido al pedirlo; es el mismo camino) | 0 errores (R4) |
| malo, dentro de un Bundle o en `contained`, declara Patient | 3 errores: su tipo y `identifier` | los mismos 3 |
| Bundle con un Patient en su primera entrada, pide Patient | 3 errores engañosos | valida solo la primera entrada; el Observation malo de la segunda no se informa |

**Leído en el código.**
- HL7 (`InstanceValidator`, 7.0.10): un perfil pedido pasa por `checkResourceName`, que exige el mismo tipo, y si no coincide no valida nada más.
  Uno declarado se aplica además de la definición del tipo, sin comprobar su tipo.
- Firely (`firely-validator-api`, sin ejecutar): `FhirTypeLabelValidator` da un error si el tipo del perfil no es el de la instancia, pedido o declarado.
- gofhir: la raíz usa solo los perfiles que resolvió, y la definición del tipo solo si no hay ninguno (`Validate`). Los recursos anidados sí suman la
  definición de su tipo si ningún perfil es de él (`walker.definitions`, `constraint.nestedDefinitions`).
- **Datos publicados:** en los 14.811 archivos de ejemplo del caché local (R4, R4B, R5 y las IG), de 13.138 perfiles declarados que resuelven, ninguno
  es de otro tipo que su recurso.
- **`PROFILE_WRONG_TYPE` está documentado como error del resultado** (`error-reference/profiles.md`), y ningún código lo emite.

## 2. Plan v2 (después de la ronda adversarial, §4)

Un perfil cuyo `type` no es el `resourceType` no se aplica al recurso: se informa con `PROFILE_WRONG_TYPE`, error, como dice la documentación.

1. **Raíz.** Los perfiles pedidos y los declarados de otro tipo se separan al reunirlos, antes de sus avisos de snapshot y de contar los perfiles
   validados (`Stats`, «Validating against N profiles»). Si no queda ninguno, se valida contra la definición del tipo: nunca se deja de validar.
2. **Dónde y cuántas veces.** Un perfil pedido, una vez en el recurso, aunque se pida dos veces. Uno declarado, una vez por entrada, en `meta.profile[i]`.
   Pedido y declarado son dos hechos y se informan los dos. El mensaje nombra el perfil como está escrito, con su versión.
3. **Anidados:** la misma regla. La informa solo `constraint.nestedDefinitions`, con su guarda por ubicación; `walker.definitions` lo omite en silencio,
   porque lo recorren cuatro fases.
4. **Es un issue, no un error de Go.** El perfil se puede usar; es el recurso el que no es de ese tipo («diferenciar fallo operativo de dato inválido»).
   Uno pedido que no se puede usar sigue siendo `ErrRequestedProfile`, antes. `CheckProfiles` no cambia. DELETE no lo informa.
5. **Definición base de un tipo ancestro** (`DomainResource`, `Resource`), pedida o declarada: es verdad que el recurso es de ese tipo, y la definición
   del suyo ya incluye esas reglas. Se valida contra el tipo, sin informar nada. Un **perfil** (constraint) sobre un ancestro es de otro tipo: la
   especificación no lo permite.
6. **Slices y destinos de referencia.** Un candidato con un recurso contenido que declara un perfil ajeno no cumple, como con cualquier otro error de lo
   que contiene; hoy ya pasa si el perfil ajeno da un error. El `meta.profile` del propio candidato sigue sin participar. Se fija con tests.
7. **Bundle:** sin el caso especial de HL7 para la primera entrada, porque deja sin informar las demás.
8. Documentación en inglés y español: `PROFILE_WRONG_TYPE`, y que `WithProfile` da ese error en cada recurso de otro tipo.
9. `TestResourceElement…/04_profile_of_other_type` esperaba los dos «desconocidos» que HL7 da al aplicar el perfil ajeno: pasa a esperar el error nuevo.

**Diferencias con HL7, a propósito:**
- con un perfil pedido de otro tipo, además del error se informan los de la definición del tipo; HL7 se detiene;
- con uno declarado, un solo error claro en vez de aplicar las reglas del otro tipo, que marcan elementos correctos como no permitidos;
- un recurso que declara un perfil de otro tipo y solo tiene elementos comunes a los dos es error aquí. En HL7 es válido: medido en R4 con un Patient
  (`active`) que declara el tipo Practitioner, 0 errores. Firely, por su código, también da error;
- pedir la definición base `DomainResource` no es error; en HL7, sí. La especificación exige un error solo si no se puede validar contra lo pedido.

**Fuera:** `imposeProfile`; modelos lógicos (el único caso en que `type` es una URL); perfiles de `ElementDefinition.type.profile` y los que nombra un
titular (`holder.go` ya compara el tipo); recursos que define un paquete con url propia, que en la raíz ya dan «Unknown resourceType» (se propone
aparte); `Extension.url` que nombra una definición que no es una extensión (sin medir).

## 3. Tests primero (R4, R4B y R5)

Cada uno comprueba id, severidad, ubicación y cantidad exactas.

- Raíz, pedido (`WithProfile`, `ValidateWithProfile`, `ValidateWithCanonicalProfile`) y declarado: perfil de otro recurso, tipo base de otro recurso,
  perfil sobre un ancestro y tipo de dato. El error, los del tipo, y ninguno de las reglas del otro perfil.
- Definición base de un ancestro, pedida y declarada, con un recurso malo y uno bueno: exactamente los issues de no declarar nada.
- Uno del tipo y otro ajeno, en los dos órdenes: se aplica el del tipo. El mismo ajeno pedido y declarado; dos entradas iguales; con y sin versión.
- `contained`, entrada de Bundle y recurso en `Parameters`: un solo informe. Bundle que declara un perfil de Patient: sus entradas se validan.
- Un Patient que declara Practitioner con solo elementos comunes.
- Slice por perfil y destino de referencia: la declaración ajena en el candidato no cambia la elección; en su recurso contenido, no cumple.
- Pedido inexistente más uno ajeno: `ErrRequestedProfile`. DELETE con un ajeno: sin issue; con un inexistente: error.
- `Stats` y «Validating against N profiles» cuentan solo los que se validan. Un ajeno con notas de snapshot no las informa.
- Metamórfico: agregar una declaración ajena da los mismos issues más ese error (en recursos cuyo perfil no limita `meta.profile`).

**Salida:** los tests, mutaciones de cada regla, `make check`, y el corpus: toda diferencia explicada por un perfil de otro tipo.

## 4. Ronda adversarial del plan (Codex, 28-12-2026)

Por lectura, sin ejecutar nada.

| # | Hallazgo | Resolución |
|---|---|---|
| 1 alta | el error nuevo puede cambiar qué slice o destino coincide | aceptado como regla escrita y tests (punto 6): es lo que ya pasa con cualquier error de un contenido |
| 2 alta | al informar después de reunirlos se pierden el índice, la versión escrita y el origen; y salen notas de perfiles descartados | aceptado (puntos 1 y 2) |
| 3 alta | un recurso definido por un paquete no se valida en la raíz | rechazado aquí: ya da un error visible, «Unknown resourceType», y no depende de los perfiles; se propone aparte |
| 4 media | cuatro fases recorren los anidados: que informe una sola | aceptado (punto 3). La extensión con otra definición queda fuera |
| 5 media | ninguna frase obliga a rechazar la definición base de un ancestro | aceptado (punto 5). Medido después: HL7 da 0 errores si se declara, y gofhir 2 falsos |
| 6 media | conservar la precedencia de `ErrRequestedProfile` y las estadísticas | aceptado (puntos 1 y 4) |
| 7 baja | tests que ya pasan o no pueden fallar; un test fija lo obsoleto | aceptado (§3 y punto 9) |

Aprobado por Roberto el 28-12-2026.

## 5. Implementación (28-12-2026)

- `registry.RelateToType` decide si una definición es del tipo, la base de un ancestro, o de otro tipo; la usan `gatherProfiles` y `resolveProfiles` (raíz),
  `constraint.declaredProfile` (anidados, el único que informa) y `walker.definitions`.
- **Tests anteriores que cambian:** `caches_by_definition_test.go` (#274) aplicaba a un Patient perfiles sobre `DomainResource`, con lo que HL7 responde;
  ahora esperan `PROFILE_WRONG_TYPE` (punto 5). Lo que protegían, que el perfil de un recurso diga a cuál se ajusta lo que contiene, pasa a un perfil de
  Patient (`patholder`), con los valores de HL7 7.0.10 en las tres versiones. También cambian `resource_element_test.go` (punto 9) y
  `TestWalkWithProfilesVisits`, que visitaba un Patient con el perfil `bmi`.
- **Mutaciones:** 25, caen las 25, con un control sin mutar en verde.
- **Metamórfico con ejemplos oficiales:** en 400 recursos por versión (54, 83 y 87 tipos), agregar una declaración ajena da los mismos issues más ese error.
- **Otras expectativas anteriores:** las sondas `cn_11`, `hr_h3` y `re_04` declaran un perfil de otro tipo (las únicas del corpus cuyo resultado cambia). `canonicals_test.go` y
  `held_resources_test.go` esperan ahora `PROFILE_WRONG_TYPE`. HL7 7.0.10 aplica esos perfiles: diferencia declarada **B-D42**. En `families.json` el ID va
  en una familia propia con `Validation_VAL_Profile_WrongType`, que es lo que HL7 informa con un perfil pedido.
- **Costo (asignaciones por validación, `8b98fff0` → candidato):** sin perfil 446 → 446; declarado 928 → 930; pedido 761 → 762; anidado 1972 → 1972.

## 6. Code review de Codex

- **Ronda 1, incompleta, no cuenta:** el disco del sistema bajó a 4,5 GB (mínimo 5) y se detuvo antes de terminar un test. No informó hallazgos de
  severidad media o mayor, pero solo leyó el código. Se repite cuando haya espacio.
- **Ronda 1, repetida con espacio en disco.** Cada hallazgo se midió en el candidato y en `8b98fff0`:

| # | Severidad | Hallazgo | Resolución |
|---|---|---|---|
| 1 | alta | Si la definición del tipo no tiene snapshot, el recurso no recibe ningún issue | Ya pasa en `main`, sin pedir ni declarar perfiles. Fuera de este PR; proponer un issue |
| 2 | alta | `resourceType: "actualgroup"` se acepta: la definición del tipo se busca por URL y encuentra un perfil | Ya pasa en `main`, sin perfiles. Fuera de este PR; proponer un issue |
| 3 | media | Con `[null, P, P]` el error sale en `[0]` y `[1]` | Rechazado: así numeran todas las fases después de quitar el `null` (`PROFILE_NOT_FOUND`, `identifier[0].use`); línea y columna son las correctas |
| 4 | media | El comparador emparejaba `PROFILE_WRONG_TYPE` con `Validation_VAL_Profile_NoMatch` | Aceptado: familia propia |
| 5 | baja | Un perfil ajeno anidado cuya base falta consulta al resolvedor externo | Rechazado: las mismas consultas que antes |
| 6 | baja | Más asignaciones con un perfil del tipo | Aceptado: solo los pedidos guardan el canónico |
| 7 | baja | `patholder` exigía `language` también al Patient de afuera | Aceptado; valores medidos otra vez con HL7 en las tres versiones |
| 8 | baja | El test del walker no notaba que se visitara solo el primer perfil | Aceptado: caso con `bmi`, `actualgroup` y `bp`, y su mutación |
| 9 | baja | Los ejemplos de salida de la documentación tienen tres líneas y la CLI imprime una | Rechazado aquí: es el formato de las 46 salidas de esa referencia; proponer aparte |

- **Ronda 2.** Los controles de Codex respaldan los rechazos 1 a 3 y 5 de la ronda 1.

| # | Severidad | Hallazgo | Resolución |
|---|---|---|---|
| 1 | media | Un tipo cuyo `baseDefinition` fija la versión (`DomainResource\|4.0.1`) no reconoce a su ancestro, y la base se informa como de otro tipo | Aceptado: `IsSubtype` resuelve el canónico con su versión (references.html#canonical). 3 de las 1.872 definiciones de tipos de los packages locales la fijan |
| 2 | media | Si el resolvedor falla la primera vez y responde la segunda, los dos informes de `[P, P]` van en `[0]` | Aceptado: cada declaración guarda su índice |
| 3 | media | El comparador no emparejaba `PROFILE_WRONG_TYPE` con `Validation_VAL_Profile_WrongType`: la otra familia lo tomaba antes | Aceptado: ese ID de HL7 queda solo en la familia nueva, con los tres IDs de gofhir que lo informan |
| 4 | baja | Pedido `P` en la llamada y `P\|1` en la configuración, el único informe nombra `P` | Rechazado: el punto 2 del plan pide un solo informe; nombra el primero pedido, como está escrito |
| 5 | baja | 2 asignaciones más con un perfil declarado | Rechazado: separar los perfiles por tipo necesita una lista |

Los tres tests nuevos fallan con el código de la ronda anterior.

- **Ronda 3: no converge.** Es el tope; no se abre otra. Roberto aprobó la corrección del hallazgo 1 sin una cuarta ronda; está aplicada, con su test (`TestAnotherVersionOfAnAncestor`).

| # | Severidad | Hallazgo | Estado |
|---|---|---|---|
| 1 | media, nueva | Pedir otra versión de la base de un ancestro (`DomainResource\|0.1`) se acepta en silencio, aunque el tipo no derive de ella y sus reglas no se comprueben | Corregido. Reproducido en las tres versiones. Solo se acepta en silencio la definición, con su versión, de la que deriva el tipo; cualquier otra es `PROFILE_WRONG_TYPE`. |
| 2 | media, ya en `main` | El modelo de FHIRPath e `IsDomainResource` no reconocen a un ancestro con la versión fija | Leído en el código, no ejecutado aquí; fuera de este PR |
| 3 | media, ya en `main` | `Reference(DomainResource)` a un tipo así da `REFERENCE_INVALID_TARGET` | Informado por Codex, sin comprobar aquí; fuera de este PR |
| 4 | baja | 64 bytes por llamada al recorrer una base con la versión fija | Rechazado: solo ocurre con esas bases, y antes la respuesta era incorrecta |

## 7. Cierre (29-12-2026)

- **`make check`** (`GOTOOLCHAIN=go1.25.13`): formato, vet y lint en verde. En la corrida completa, `pkg/registry` y `pkg/validator` llegaron al límite de 10
  minutos por paquete con la máquina cargada (44 de carga, 12 núcleos), sin tests fallidos; repetidos con `-race -short -timeout 25m`, pasan. El paso que
  cuenta asignaciones se corrió aparte.
- **Corpus contra `8b98fff0`** (`make compare-baseline`): cambian solo `cn_11`, `hr_h3` y `re_04`, las tres con un perfil de otro tipo.
- **HL7 7.0.10** (`hl7diff run`): pasan los grupos de esas tres sondas, con B-D42 declarada, y `holder-profile-probes`.
- **Por proponer como issues:** los hallazgos 1, 2 y 9 de la ronda 1 y los 2 y 3 de la ronda 3.
