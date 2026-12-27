# #255, primer PR: días que no existen en `date`, `dateTime` e `instant`

Rama `fix/calendar-dates`, desde `82c78a51` (v2.4.0). Es uno de los contratos del issue #255; los demás (cachés por
definición, `-strict`, perfiles obligatorios, DELETE) van en otros PR.

## 1. Revisión previa

**Defecto.** El texto de un primitivo se comprueba solo con la regex de su definición (`validateStringFormat`,
`pkg/primitive/primitive.go`), que acepta los días 01 a 31 en cualquier mes. `2021-02-29` pasa.

**Especificación.** En `datatypes.html` de R4, R4B y R5:
- `date` y `dateTime`: «Dates SHALL be valid dates».
- `dateTime`: con hora, la zona horaria «SHALL be populated» (R5: «a timezone offset SHALL be populated»).
- «Leap Seconds are allowed».
- Sobre las regex de los tipos: «additional validation is always needed».

**Medición.** 79 valores en un `Parameters`, en R4, R4B y R5, contra HL7 7.0.10 (`-tx n/a`). Datos y scripts en
[evidence/2026-12-27-calendar-dates/](evidence/2026-12-27-calendar-dates/):
- Días que no existen, en los tres tipos: HL7 da error y nosotros nada.
- `dateTime` de R5: la regex publicada hace opcional la zona, la deja incompleta (`+` sin horas) y la admite sin hora.
  HL7 rechaza `2021-02-28T10:00:00`, `…T10:00:00+`, `2021-02-28Z`, `2021-02+02:00` y `2021-02-`, y nosotros no. En R4 y
  R4B ya los rechaza la regex. Son 20 valores más (`gen_offset.py`).
- Segundo 60, a cualquier hora: HL7 lo acepta, y nosotros también.
- Longitud de los decimales y desplazamientos fuera de rango: ya coinciden.
- Años fuera de un rango «razonable»: HL7 avisa. **Queda fuera:** no es una regla de la especificación.
- El resto coincide en error o no error.

**`gofhir/server` (congelado).** No tiene una comprobación de calendario para los primitivos: nada que tomar.

**De dónde sale el tipo.** `<tipo>.value` declara `System.Date` (`date`) o `System.DateTime` (`dateTime`, `instant`) en
las tres versiones. La regla se aplica por ese código, sin nombres de tipos FHIR en el código.

## 2. Diseño

En `validateStringFormat`, el punto común del recurso y de los valores de extensiones, después de que la regex acepta:
1. Si el tipo es `System.Date` o `System.DateTime` y el texto tiene día, los diez primeros caracteres tienen que ser una
   fecha del calendario gregoriano (`time.Parse("2006-01-02", …)`).
2. Si es `System.DateTime`, hay zona si y solo si hay hora, y completa: con `T`, el texto termina en `Z` o en `±hh:mm`;
   sin `T`, es solo `YYYY`, `YYYY-MM` o `YYYY-MM-DD`.

El error es el que ya existe, `TYPE_INVALID_FORMAT`: el mismo que da `2021-13`, sin API nueva. Un valor da un solo error.
El código de sistema se guarda en la misma caché que la regex, para no buscarlo por cada valor.

## 3. Lo que cambia para quien usa la librería

Recursos que antes pasaban ahora dan error. Es una corrección de conformidad y se declara en las notas de la versión.

## 4. Tests

Valores esperados de la especificación y de HL7, nunca de ejecutar gofhir. En R4, R4B y R5:
- T1. Las dos tablas de la evidencia para `date`, `dateTime` e `instant`, con error o sin error según HL7.
- T2. Los caminos: elemento del recurso (`Patient.birthDate`), arreglo de primitivos (`Timing.event`), `value[x]` de una
  extensión y recurso contenido. Un solo error por valor, en la ruta del elemento.
- T3. Todos los meses: para cada mes de 2021 y 2024, el último día es válido y el siguiente hasta 31 no lo es. Años
  múltiplos de 100 y de 400.
- T4. `time` y `string` con textos parecidos a fechas no cambian.
- T5. Un valor que la regex ya rechaza sigue dando un solo error.

**Mutaciones:** quitar cada regla; aplicar solo a `date`; solo a `dateTime`; calendario juliano en los múltiplos de 100;
rechazar el segundo 60; exigir zona a una fecha sin hora; aceptar un signo suelto; aceptar una zona sin hora; dos errores por valor.

**Criterio de salida:** tests y mutaciones; corpus contra `82c78a51`, con cada diferencia nueva comprobada en HL7; costo
por validación sin asignaciones nuevas en valores válidos; `make check`.

## 5. Ronda 1 del plan (Codex, 27-12-2026): no converge (2 altos, 3 medios, 1 bajo); ajustes

1. **Alto, anterior a la rama: queda fuera.** Los valores de las extensiones de un `_x` (`Patient._birthDate.extension`)
   no se validan, ni siquiera `2021-13`. Es #199, abierto. Cuando se corrija, esta regla les llega sola, porque está en
   el punto común.
2. **Alto, aceptado: diferencia declarada con HL7.** `1000-02-29` da error aquí y solo un aviso en HL7, que usa el
   calendario juliano antes de 1582 (el de Java). La especificación define `date` como unión de tipos de XML Schema, que
   usan el gregoriano también hacia atrás, y el año 1000 no es bisiesto en él. T1 lo lleva como excepción explícita.
3. **Medio, aceptado.** La regla no depende de que haya regex: un tipo primitivo de una IG con `System.Date` y sin regex
   rechaza el 30 de febrero, y un texto corto no rompe nada. Uno con regex y sin código de sistema queda como hoy. T6
   prueba los dos, con nombres de tipo inventados.
4. **Medio, aceptado.** La promesa es un solo error **de formato** por valor. Otras reglas pueden informar además lo suyo,
   como ya hacen (`per-1` en un `Period`). T7 comprueba el conjunto completo de issues en un `Period` con inicio
   inexistente y en un valor fijo distinto.
5. **Medio, aceptado en los tests.** T2 suma una entrada de Bundle, un elemento con `contentReference` y un `value[x]`
   duplicado, donde solo se valida el que se conserva. Los límites anteriores a la rama no se tocan aquí.
6. **Bajo, aceptado.** Se miden ns/op y allocs/op contra la base, con fecha parcial, fecha con hora y texto común.

**Plan final: §1 a §4 con estos ajustes.**

## 6. Pasos 5 a 7 (27-12-2026)

- **Tests antes del cambio.** Fallan T1, T2, T3, T6 y T7 en las tres versiones. T4, T5 y los casos válidos ya pasaban.
- **T7.** Un `Period` con inicio inexistente y un fin posterior da el error de formato y además `per-1`, que `main` ya
  informaba. HL7 7.0.10 da los dos.
- **Implementación.** `pkg/primitive/calendar.go`. El prefijo de los tipos de sistema pasa a `internal/systemtype`, que
  usa también `pkg/registry`. Sin API pública nueva.
- **Mutaciones.** Mueren 26 de 26.
- **Costo** por valor, sin asignaciones en ningún caso (código tras la ronda 2): fecha parcial 112 → 112 ns; fecha con
  hora 265 → 300 ns; texto común 161 → 169 ns.
- **Corpus contra `82c78a51`** (`make compare-baseline`): 62 grupos idénticos, antes del review y después de la ronda 1.

## 7. Code review (Codex)

**Ronda 1: no converge (2 altos, 2 medios, 1 bajo), todos aceptados.**
1. **Alto.** El formato se leía de `sd.Snapshot` sin su candado, y podía coincidir con otra goroutine que lo publicaba.
   La lectura de la regex tenía ya esa carrera. Ahora los dos pasan por `EnsureSnapshot`, que además genera el snapshot
   de un tipo que solo trae diferencial. Alcanza también a `FormatRegex`, que usa `pkg/structural`.
2. **Alto.** La caché por nombre conservaba el formato de una definición ya reemplazada. Ahora vale solo para la
   definición de la que se leyó.
3. **Medio, anterior a la rama.** `ValidateSinglePrimitive` devolvía `true` junto con un error de formato, contra su
   documentación. Corregido: nadie más lo llama en este repo, pero es público, y va en las notas de la versión.
4. **Medio.** Tests que faltaban: desplazamiento con minutos (`+05:30`), tipo cargado después, y regex en un tipo cuyo
   valor no es de sistema.
5. **Bajo.** T3 corría solo en R4. Ahora corre en las tres versiones, en el validador.

**Cambios en los tests.** `TestCalendarDates` usa los validadores que el paquete ya tiene en su caché: crear otros tres
sumaba 90 s con `-race` a un paquete cercano a su límite de 10 minutos. Por eso sale de T7 el valor fijo, que es una regla
independiente de esta.

Mutaciones completas sobre este código: mueren 33 de 33.

**Ronda 2: no converge (1 alto, 3 medios, 1 bajo).**
1. **Alto, aceptado.** Generar el snapshot desde la lectura del formato (corrección de la ronda 1) podía bloquearse si un
   resolver llamaba a `FormatRegex` mientras se generaba otro. Se quita: el elemento del valor se lee con `sd.Tree()`,
   que toma el snapshot publicado con su candado y nunca lo genera. Un tipo sin snapshot no se comprueba ni se recuerda.
2. **Medio, resuelto con el 1.** Consultas al resolver sin el plazo de quien llama: ya no hay consultas.
3. **Medio, anterior a la rama; resuelto con el 1 en lo que toca aquí.** El registro recuerda «base no encontrada» aunque
   la base se cargue después. Validar un primitivo ya no lo provoca.
4. **Medio, anterior a la rama: queda fuera.** `structural.formatOf` guarda la regex por nombre de tipo. Es el contrato de
   cachés por definición del mismo issue #255, que va en otro PR.
5. **Bajo, aceptado.** Tests de `FormatRegex` en concurrencia y de un número inválido en `ValidateSinglePrimitive`.

Mutaciones completas sobre este código: mueren 34 de 34.

**Ronda 3: no converge (1 medio, 1 bajo).** Los hallazgos 1, 2, 3 y 5 de la ronda 2 están resueltos. Sin cuarta ronda:
decide Roberto.
1. **Medio, introducido.** Un tipo primitivo cuyo snapshot no trae `id` en sus elementos pierde la regex: `main` buscaba el
   valor por `path`, y el árbol se arma por `id`. Una definición así incumple `sdf-14` (error).
2. **Bajo.** El test del snapshot generado no cubre `FormatRegex` antes de generarlo, ni que no se consulte al resolver.

**Decisión de Roberto (27-12-2026): corregir los dos, sin cuarta ronda.**
1. El elemento del valor se busca de nuevo por `path`. El árbol solo dice, con el candado, si el snapshot ya está; una vez
   puesto no se reemplaza (`snapshotOf` lo asigna solo si falta).
2. Tests nuevos: definición sin `id`, snapshot vacío, `FormatRegex` antes de generar, y base sin cargar con un resolver que
   no debe recibir consultas.

Mutaciones completas sobre el código final: mueren 39 de 39. Esta última corrección no la revisó Codex.

## 8. Cierre (27-12-2026)

Sobre el código final: `make check` sale con 0, lint sin avisos y ningún paquete falla (`pkg/validator`, 404 s). Corpus
contra `82c78a51`: 62 grupos idénticos.
