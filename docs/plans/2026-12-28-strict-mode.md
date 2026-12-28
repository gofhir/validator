# #255, tercer PR: `WithStrictMode` y `-strict`

## 1. Revisión previa (28-12-2026, `10f80053`)

- **La opción no hace nada.** `Config.StrictMode` se asigna en `WithStrictMode` y ningún código la lee; así desde la primera
  versión (`d21da33b`). El issue lo vio con un perfil desconocido, pero pasa con toda advertencia.
- **Medido con el CLI (R4, `-tx n/a`):** con `-strict`, un Patient con un perfil desconocido en `meta.profile`, el mismo pedido
  con `-ig`, y uno sin narrativa (`dom-6`) dan `VALID`, 0 errores, `"valid": true` y salida 0, igual que sin `-strict`.
- **Lo que promete la documentación:** «Treat warnings as errors»; `result.md`: «warnings are promoted to errors».
- **HL7 7.0.10** no tiene un modo equivalente. Lo más cercano es `-best-practice=ignore|hint|warning|error` (por defecto
  `warning`), solo para las buenas prácticas, como `dom-6`.
- **`gofhir/server`** (congelado) lo activa con `VALIDATION_STRICT` o `validation.strict`: hoy no tiene efecto, y lo tendrá.

## 2. Decisión pendiente

Si `-strict` sube también las buenas prácticas (`dom-6`): todo recurso sin narrativa sería inválido.
**Decidido por Roberto (28-12-2026): opción A.** `-strict` sube a error toda advertencia, también `dom-6` y las demás buenas
prácticas, como promete la documentación.

## 3. Plan (v2, después de la ronda adversarial)

**Contrato:** con `StrictMode`, toda advertencia **del resultado de la validación** es un error.

**Cambio, en `Validate` de `pkg/validator`:** después de `constraint.CollapseSeverities` y antes del log final, la severidad de
cada issue `warning` pasa a `error`.

- **Un solo punto, al final:** no altera las comprobaciones internas (elegir el slice o el perfil de un destino), que deciden
  con la severidad original. Cambiarla en cada `AddWarning` sí las alteraría.
- **Las salidas tempranas** (JSON inválido, `resourceType` ausente o desconocido, `delete`) solo dan errores: no necesitan el
  cambio, y un test lo fija.
- **Lo demás del issue no cambia:** código, `messageId`, texto, ruta, ubicación, orden y cantidad. `information` sigue igual.
- **`HasErrors`, los contadores, el log, el texto, el JSON y el código de salida** se derivan de las severidades: en el CLI solo
  cambia el texto de ayuda.
- **Sin `StrictMode`,** ningún cambio de resultado ni de costo.

**Fuera de alcance**
- **Paquetes que no cargan** (`-package-file` inexistente, dependencia faltante, recurso ilegible): se avisan en el log, no en
  el resultado, y aun con `-strict` la salida es 0. Medido. Es del siguiente PR de #255 (perfiles obligatorios, «IG
  obligatoria incompleta»), con o sin `-strict`.
- Una opción como `-best-practice`.

**Documentación,** en inglés y español: `configuration`, `result`, `validator`, `comparison`, `cli-reference` y
`cicd-integration`, más la ayuda del CLI y el comentario de `WithStrictMode`: qué sube, que incluye `dom-6`, que `information` no
cambia y que los avisos de carga de paquetes no están incluidos.

**Notas de la versión:** `-strict` y `WithStrictMode` no hacían nada; quien los usa verá errores nuevos.

## 4. Tests y criterio de salida

1. En R4, R4B y R5, el resultado estricto es el normal con `warning` → `error` y nada más (issues completos, en orden). Cada
   caso exige antes que el resultado normal tenga la advertencia esperada, por `messageId` y ruta: perfil desconocido en
   `meta.profile` y pedido por llamada, IG sin perfiles, `dom-6`, binding extensible, UCUM, recurso contenido, Bundle y varios
   perfiles.
2. Un recurso limpio, y uno con solo `information` (al menos uno), siguen siendo válidos.
3. Las salidas tempranas no dan advertencias en ningún modo.
4. El slice elegido no cambia: discriminador por perfil cuyo candidato da una advertencia de binding extensible; se comprueba
   qué slice gana en los dos modos.
5. Una clave declarada como error y como advertencia en dos perfiles de tipo da dos errores, en su orden (HL7 informa las dos).
6. El log final cuenta después de subir. Un validador estricto y uno normal, a la vez, no se afectan (`-race`).
7. CLI: texto (`INVALID`), JSON (`valid: false`, contadores y severidad de cada issue) y salida 1 con `-strict`; salida 0 sin
   él; con varios archivos y por stdin.
8. Mutaciones: no subir nada, subir también `information`, subir siempre, subir después del log, subir antes de elegir slices,
   quitar repetidos, cambiar el texto.
9. Corpus sin `-strict` idéntico y `make check`.

## 5. Ronda adversarial del plan (Codex, 28-12-2026)

Un hallazgo alto y cuatro medios, todos verificados y aceptados.
1. **Alto:** los avisos de carga no están en el resultado. El contrato lo dice ahora, y el defecto pasa al siguiente PR.
2. **Medio:** un envoltorio dejaba el log con los totales anteriores. El cambio va antes del log.
3. **Medio:** el test del slice usaba un binding extensible como discriminador, que solo admite `required`. Usa un perfil.
4. **Medio:** los errores repetidos eran previsibles, no algo por medir. Se conservan y se fija con un test.
5. **Medio:** la comparación podía pasar sin que hubiera advertencias. Cada caso las exige.

## 6. Implementación (28-12-2026)

- Código: `applyStrictMode`, llamado en `Validate` después de `CollapseSeverities`. Tests: `pkg/validator/strict_mode_test.go` y
  `TestStrictFlagOutputsAndExitCode` en `cmd/gofhir-validator`.
- **Precisión sobre §4.5 y la ronda del plan (4):** los dos errores de k15 no tienen el mismo texto: el que era advertencia
  termina en «(Best Practice Recommendation)». Se conservan los dos.
- **Caso agregado por las mutaciones:** una invariante que dos perfiles del recurso declaran como error y como advertencia es un
  solo error, en los dos modos. Subir las severidades antes de `CollapseSeverities` daría dos.
- **Mutaciones (en una copia):** 12, caen todas: no subir, subir `information`, subir siempre, subir después del log, subir antes
  de elegir slices, subir antes de `CollapseSeverities`, cambiar el texto, subir solo la primera, quitar los issues idénticos,
  vaciar una estadística, devolver el estado del último archivo y omitir `valid` del JSON cuando es `false`.

## 7. Code review (Codex)

**Ronda 1:** sin defectos en el código; cuatro medios y tres bajos en tests y documentación, todos verificados y aceptados.
1. El test del CLI no distinguía el estado del conjunto del estado del último archivo: ahora el último es válido.
2. Quitar issues idénticos pasaba los tests: se agregó el Bundle con dos `CARDINALITY_MAX` iguales (HL7 los informa por perfil).
3. El JSON se leía con la misma estructura que lo escribe: ahora se lee como un mapa.
4. Los ejemplos de CI decían usar `-strict` y el script y el test de Go no lo usaban. El script tenía además dos defectos
   anteriores: terminaba antes de mostrar los detalles (`set -e` con `pipefail`) y leía un campo `filename` que no existe.
   Se corrigió y se ejecutó con un recurso limpio y uno con una advertencia.
5. (Bajo) Se comparan también las estadísticas.
6. (Bajo) `troubleshooting`: las extensiones desconocidas son advertencias, salvo en modo estricto.
7. (Bajo) Códigos de salida: `2` es solo para opciones incorrectas; una entrada que falta da `1`. Medido.

**Ronda 2 (sobre lo corregido):** dos medios y dos bajos, todos en tests y documentación, verificados y aceptados.
1. El script aceptaba un archivo llamado como una opción (`-v`): ahora pasa `--` antes de los archivos.
2. `troubleshooting` generalizaba: una extensión desconocida en `modifierExtension` es siempre un error. Medido.
3. (Bajo) El test del JSON comprueba también `info`.
4. (Bajo) El Bundle con errores idénticos compara los issues completos de los dos modos.

**Ronda 3 (solo las cuatro correcciones):** las cuatro confirmadas, sin hallazgos nuevos. Converge.

## 8. Cierre

- 28-12-2026: `make check` pasa sobre el resultado final y `make compare-baseline BASE=10f80053` (sin `-strict`) es idéntico; después del corpus solo cambiaron tests y documentación.
- Queda de #255: paquetes y perfiles obligatorios que no se cargan (hoy solo un aviso en el log y salida 0), y DELETE con un
  id inválido.
