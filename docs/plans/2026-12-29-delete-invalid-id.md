# DELETE con un id inválido (#255, séptimo PR)

Rama `fix/delete-invalid-id`, desde `0c9d44cd` (v2.5.0).

## 1. Revisión previa (29-12-2026)

**Especificación** (R4, R4B y R5; mismas frases):
- `$validate`, modo `delete`: «The server ignores the content, and checks that the nominated resource is allowed to be deleted»; «Modes update and
  delete can only be used when the operation is invoked at the resource instance level».
- `http.html#delete`: «DELETE [base]/[type]/[id]». El recurso se nombra por su tipo y su id.
- `datatypes.html#id`: `[A-Za-z0-9\-\.]{1,64}`.
- `json.html` (R4, R4B): «properties never have null values (except for a special case documented below)»; el caso especial es el de los arreglos.
- `OperationDefinition/Resource-validate`, parámetro `resource` (0..1): «Must be present unless the mode is "delete"».

En FHIR el recurso a borrar lo nombra la URL, no el cuerpo. `Validate` no recibe esa URL: `resourceType` e `id` del cuerpo hacen de ella, y por eso son lo
único que `delete` mira. Es un contrato de esta librería; la especificación no fija estos códigos de error. Si el recurso existe, si se permite borrarlo y su
integridad referencial los comprueba el servidor.

**Medido** con un `Basic`, gofhir en `0c9d44cd` y HL7 7.0.10 con `-tx n/a`, en las tres versiones. Cada resultado es igual en las tres.
HL7 no tiene modos: sirve para la sintaxis del id.

| `id` | gofhir `delete` | gofhir `update` | HL7 |
|---|---|---|---|
| ausente | `MODE_DELETE_REQUIRES_ID` | `MODE_UPDATE_REQUIRES_ID` | nada |
| solo `_id` con una extensión | `MODE_DELETE_REQUIRES_ID` | `MODE_UPDATE_REQUIRES_ID` y los de la extensión | «Invalid Resource id» y los de la extensión |
| `null`, `{}`, `{"value":"a"}`, `["a"]`, `[]` | **nada** | `STRUCTURE_VALUE_EXPECTED` | «must be a simple value» |
| `true`, `1` | **nada** | `TYPE_WRONG_JSON_TYPE` | «the primitive value must be a string» |
| `""`, `" "`, `"a "`, `"a\n"`, `"a_b"`, `"a/b"`, `"ñ"`, 65 caracteres | **nada** | `TYPE_INVALID_FORMAT` | «Invalid Resource id» |
| `"a-1.B"`, 64 caracteres | nada | nada | nada |
| `1e+2`, `1.` y 64 ceros | **nada** | `TYPE_WRONG_JSON_TYPE` y `TYPE_INVALID_FORMAT` | sin medir |
| `"\ud800"` | solo `STRUCTURE_LONE_SURROGATE` | ese y `TYPE_INVALID_FORMAT` | sin medir |
| `"a"`, con `"_id":{}` | nada | `STRUCTURE_EMPTY_OBJECT`, también en `Basic.id` | sin medir |
| repetido: `null` y después `"a"` | solo el duplicado | el duplicado y `STRUCTURE_VALUE_EXPECTED` | los mismos dos |
| `resourceType` inexistente, con id | **nada** | «Unknown resourceType» | «unknown or unrecognized resource name» |

El id vacío da tres errores en HL7 (formato, valor vacío y `ele-1`) y uno en gofhir. En `update` los errores del valor van en `Basic.id`, con línea y columna.
`delete` no ubica sus propios issues; los de nombres repetidos y codificación ya llevan ubicación. `1e999` es «Invalid JSON» en todos los modos.

**Leído en el código.**
- gofhir: `validateMode` solo mira si la clave `id` existe, y `Validate` termina ahí, antes de buscar la definición del tipo.
- HAPI (`BaseHapiFhirResourceDao.validate`, sin ejecutar): en `DELETE` no lee el contenido; exige el id de la URL y lee el recurso guardado.
- `gofhir/server` (congelado): en `$validate` pasa el modo a esta librería (**tomar**, no hay lógica propia); para el almacenamiento tiene la regex del id escrita
  a mano (**descartar**: aquí sale de la definición).

## 2. Plan v2 (después de la ronda adversarial, §4)

En `delete`, el id se comprueba con las mismas reglas, IDs, textos y rutas que en los demás modos. El resto del contenido se sigue ignorando.

1. **Id ausente:** sin cambios, `MODE_DELETE_REQUIRES_ID`. Con solo `_id`, también: no hay valor que nombre al recurso.
2. **Id presente:** se arma un recurso privado de la llamada, con solo `resourceType` y el `id` **con su literal de la fuente** (`json.RawMessage`, sobre los bytes
   que deja `readResource`, sin los nombres repetidos). Pasa por `v.normalize` y `primitivePhase` con la definición del tipo, el mismo mapa y el contexto que
   devuelve `normalize`. Son las que ya informan estos casos en `update`: ninguna regla ni regex nueva. No se arma desde el valor decodificado: `1e+2` pasaría
   a ser `100` y perdería un error. La clave es `id` exacta, también escrita `i\u0064`; `ID` es otra. Un id presente e inválido no da además
   `MODE_DELETE_REQUIRES_ID`.
3. **Tipo desconocido:** «Unknown resourceType», como en los demás modos: sin definición no hay regla para el id, y ese tipo no puede nombrar un recurso.
   Si además falta el id, los dos errores, como en `update`.
4. **Ubicación:** los issues de `delete` llevan línea y columna de la fuente completa, como en los demás modos; los que ya la tenían la conservan, y los
   de un id ausente y un tipo desconocido no la tienen (con solo `_id`, el del id ausente apunta a `_id`, como en `update`). El orden es el de los demás modos: repetidos, codificación, forma, formato.
5. **No cambian:** `update`, `create` ni la validación sin modo; `ErrRequestedProfile` antes de leer el recurso; que `delete` no informe `meta.profile`, `_id`
   ni ningún otro elemento; los nombres repetidos y la codificación, que se siguen informando; el error de una IG que no se puede usar, antes que
   cualquier issue; `Stats` de `delete` (`PhasesRun` 0, sin `ProfileURL`, `ResourceSize` el recibido).
6. **Documentación** en inglés y español: los modos no están documentados; se agrega `ValidateWithMode` a las opciones por llamada, con lo que mira cada uno.

**Efecto para quien usa la librería:** `delete` con un id inválido o un tipo desconocido, que hoy no da issues, da un error.

**Fuera:**
- #214, la longitud del id en una referencia. Aquí solo se usa la regla del tipo `id`; no se toca `pkg/reference`.
- #199, los valores bajo `_x`: `delete` no mira `_id`.
- #208, el arreglo vacío de un primitivo en R5: un `id: []` ya es error en las tres versiones, porque `id` no es un arreglo.
- Dos defectos de `main` ajenos al modo: un tipo sin snapshot, y el nombre de un perfil como `resourceType`.

## 3. Tests primero (R4, R4B y R5)

- La tabla de §1 completa, con esperados escritos en el test: id de diagnóstico, severidad, ruta, línea y columna y cantidad exactas. Esperados: la especificación y HL7, no la salida actual.
- Longitudes 1, 64 y 65.
- `ID` e `id` en los dos órdenes, y `i\u0064`; BOM, id `null` y un segundo `id` con un surrogate suelto, con el orden y las posiciones exactas.
- Equivalencia con `update`, sin `_id` ni perfiles: los issues en `<Tipo>.id` son los mismos, con su ubicación. En `Patient`, `Bundle` y `Parameters` (estos dos no
  derivan de `DomainResource`).
- La regla sale de la definición: un tipo cuyo snapshot declara otro formato para `id` cambia el resultado.
- Se ignora el contenido, **con un id inválido** (con uno válido ya pasaba): elementos desconocidos, un `contained` con id inválido, `_id` vacío o con una extensión, y
  `meta.profile` ajeno no agregan ni quitan issues.
- Reordenar las claves no los cambia, salvo la ubicación.
- Un perfil o una IG válidos que restringen `id`: los mismos issues, porque `delete` no los aplica. Uno que no se puede usar: `ErrRequestedProfile`, también con un id inválido.
- `Stats` como en el punto 5. Modo estricto, como regresión: no hay warnings que subir.
- Con el mismo validador y `-race`: entradas distintas en paralelo, y los bytes recibidos sin cambios.

**Salida:** los tests; mutaciones de cada regla; `make check`; corpus idéntico (`make compare-baseline`, solo como regresión de lo demás: no usa modos); costo de `delete` y de los otros
modos medido contra `0c9d44cd`; antes y después con HL7 en R4, que pide el issue.

## 4. Ronda adversarial del plan (Codex, 29-12-2026)

Ejecutó un test desechable en las tres versiones, en una copia. Los casos de los hallazgos 1, 2 y 7 se repitieron aquí.

| # | Hallazgo | Resolución |
|---|---|---|
| 1 alta | armar el id desde el valor decodificado pierde un error con `1e+2` | aceptado (punto 2): literal de la fuente |
| 2 alta | `_id: {}` también se informa en `Basic.id`: comparar por ruta con `update` da falsos fallos | aceptado (§3): equivalencia sin `_id`, y un test aparte |
| 3 alta | en FHIR el recurso lo nombra la URL, no el cuerpo | aceptado (§1): escrito como contrato de la librería. Considera defendibles los puntos 2 y 3 |
| 4 media | el orden y las posiciones existentes son observables | aceptado (punto 4 y §3) |
| 5 media | usar el mismo mapa privado y el contexto que devuelve `normalize`; probar un snapshot distinto y el paralelo | aceptado (punto 2 y §3) |
| 6 media | fijar `Stats` y la precedencia de la IG | aceptado (punto 5 y §3) |
| 7 media | tests que pasan aunque falte el cambio; dos datos de HL7 mal escritos en §1 | aceptado: §1 corregida; corpus y modo estricto quedan solo como regresión |

Roberto aprobó el plan v2 el 29-12-2026.

## 5. Implementación y verificación (29-12-2026)

**Código** (`pkg/validator/validator.go`): `validateDelete` comprueba tipo e id; `idOnly` arma el recurso privado (un número, con su texto de la fuente; los
demás valores no pierden nada al decodificarse); `coreDefinition`
comparte «Unknown resourceType» con los demás modos. Tests en `mode_delete_test.go`, escritos antes: sin el cambio fallan, salvo los de ids válidos, `Stats` y
modo estricto, que son regresión.

**Antes y después, con HL7** (R4; en R4B y R5, lo mismo): las 16 filas inválidas de §1 y el tipo desconocido, que en `delete` no daban issues, ahora dan los de la
columna `update`, que tienen su par en HL7. Sin cambios: id ausente, ids válidos y el nombre de un perfil como `resourceType` (fuera de alcance).

**Mutaciones:** 16 de 16 detectadas en el código final. Las que sobrevivieron en el camino mostraron tres llamadas sin efecto en `delete` (modo estricto,
reescritura de rutas, issues previos), que se quitaron, y tests flojos, que se endurecieron: el tipo JSON informado una sola vez, los bytes recibidos sin un
nombre repetido, y un `id` numérico junto a `ID`.

**Costo** contra `0c9d44cd` (mediana de 3, máquina con carga): `delete` mínimo, de 1,0 a 4,8 µs y de 13 a 45 asignaciones. Con un Bundle de 1 000 entradas o un
`Binary` de 4 MiB, 2 KB más por llamada, y el tiempo dentro del ruido. `update` y sin modo: las mismas asignaciones.

`make check` en verde (código de salida 0). `make compare-baseline BASE=0c9d44cd`: idéntico; no usa modos, así que solo muestra que lo demás no cambia.

## 6. Code review (Codex)

**Ronda 1** (29-12-2026): 2 medias y 2 bajas.

| # | Hallazgo | Resolución |
|---|---|---|
| 1 media | un tipo cuyo snapshot fija el id (`fixedId`) no se comprueba en `delete` | **rechazado**: el punto 2 acota `delete` a forma y formato. Medido: ninguno de los 453 tipos de recurso oficiales (148, 143 y 162) pone `fixed`, `pattern`, `maxLength`, binding ni invariantes en su `id` |
| 2 media | leer el literal duplicaba la memoria con un `Binary` grande | aceptado: el recurso solo se vuelve a leer si el id es un número |
| 3 baja | dos mutaciones sobreviven a los tests | aceptado: tests endurecidos |
| 4 baja | la documentación decía que sin modo hay error; un comentario prometía el literal exacto | aceptado: corregidos |

**Ronda 2** (29-12-2026): **converge**, sin hallazgos medios ni altos; 3 bajas.

| # | Hallazgo | Resolución |
|---|---|---|
| 1 | con un tipo sintético de `id` repetible, `[1e+2]` pierde el error de formato | sin cambio: en los 453 tipos oficiales el `id` es un primitivo con máximo 1 |
| 2 | con un id numérico, el recurso se vuelve a leer y copia sus valores | sin cambio: solo pasa con un id que ya es un error, una vez por llamada |
| 3 | la documentación decía «los mismos errores» sin limitarlo al tipo JSON y al formato | aceptado: corregida |

Ya existían, y quedan fuera (§2): un perfil o un tipo de dato como `resourceType`, y un tipo sin snapshot.
