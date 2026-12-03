# Recursos de conformidad con BOM o ilegibles (plan v6, 02-12-2026)

Revisión previa: [evidence/2026-12-02-loader-unreadable/prior-review.md](evidence/2026-12-02-loader-unreadable/prior-review.md).
Rama `fix/loader-unreadable`, apilada sobre `fix/json-bom` (#233). **La v4 (§14) reemplaza la lectura de §2.1 y la
compuerta de §5; el resto sigue.**

## 1. Decisiones del usuario (02-12-2026)

1. Un recurso ilegible se informa como HL7: el paquete guarda la lista y el validador la escribe como warning en el
   log al cargar, y sigue.
2. Los diferidos (ValueSets, CodeSystems y NamingSystems de `OpenPackage`) solo reciben el recorte del BOM; su aviso
   queda como incremento aparte.

## 2. Diseño

### 2.1 Un solo punto de lectura en el loader

`pkg/loader` lee la identidad de cada recurso (`resourceType`, `id`, `url`) en cinco lugares, cada uno con su
`json.Unmarshal` y su descarte silencioso: `LoadPackage` (`loader.go:189`), `addTgzFile` (`:408`),
`LoadFromResourcesWithMeta` (`:467`), `addExample` (`open.go:190`). `openIndexed` (`open.go:136`) guarda los
StructureDefinitions sin leerlos.

Se agrega `func (p *Package) read(name string, data []byte) (resourceIdent, []byte, bool)`:
- recorta el BOM con `jsonsource.TrimBOM` (RFC 8259 §8.1);
- decide si es **legible** (ronda 1, hallazgo 3; el límite sale de lo que HL7 7.0.8 ignora con «ignored due to
  error», `probes/`): JSON válido (RFC 8259), un objeto, sin nombres repetidos (json.html, «Property names SHALL be
  unique»; `jsonsource.Duplicates`) y con `resourceType` string no vacío. Un archivo vacío, solo el BOM, `null`,
  un arreglo, un escalar, `{}`, `resourceType` nulo o numérico, o un nombre repetido, es ilegible;
- si no es legible, agrega `UnreadableResource{Name, Err}` a `p.Unreadable` y devuelve `false`;
- devuelve los bytes recortados, que son los que se guardan en `Resources`. Así el registry y todo lo que siga leen el
  recurso sin BOM.

Los cinco lugares lo usan. **Un error al leer el archivo** (por ejemplo un enlace roto) también se registra en
`Unreadable` y la carga sigue, en las cinco rutas; hoy `LoadPackage` y `loadExamples` lo saltan en silencio y
`openIndexed` aborta la carga entera (`open.go:144`) (ronda 1, hallazgo 1).

Los bytes recortados se guardan **una sola vez** y se comparten entre las dos claves (URL y `tipo/id`), porque
`EachResource` deduplica por `&data[0]` (`open.go:46`) (ronda 1, hallazgo 4). En `openIndexed`, los StructureDefinitions pasan a decodificarse al cargar (hoy solo se
leen del disco): es el costo de informarlos, y se mide (§5).

`Name` es el nombre del archivo dentro del paquete (`package/StructureDefinition-x.json`, `package/example/…`), y en
`LoadFromResources`, `resource[i]` (posición en el slice). `Err` es la causa del rechazo, nunca nula (ronda 2, hallazgo 3): el error del sistema de archivos al leer, el de
`encoding/json` si no es JSON válido, y uno propio con el motivo para lo demás («not a JSON object», «duplicate
property name "url"», «no resourceType»).

### 2.2 Tipo público nuevo

```go
// UnreadableResource is a file of a package that the loader could not read as a FHIR resource.
type UnreadableResource struct {
	Name string // the file in the package, or "resource[i]" for resources given in memory
	Err  error
}
```

`Package.Unreadable []UnreadableResource`. Es un campo nuevo de un tipo público: solo rompe un literal de `Package`
sin nombres de campo, fuera del módulo (ronda 1, hallazgo 7). El comentario del campo dice su alcance: los
recursos del paquete que el loader no pudo leer o no son un recurso FHIR, en el orden en que se leyeron; no incluye
los diferidos.

### 2.3 Aviso

En `pkg/validator/validator.go`, donde se registra «Loaded %s#%s …» (`:516`), por cada `pkg.Unreadable`:
`logger.Warn("  Ignored %s in %s#%s: %v", u.Name, pkg.Name, pkg.Version, u.Err)`. El texto sigue al de HL7 («load file:
… - ignored due to error: …»). El CLI lo muestra con el resto del log.

### 2.4 Diferidos

`openIndexed` envuelve su `Read`: `data, err := os.ReadFile(path); return jsonsource.TrimBOM(data), err`.

### 2.5 Perfiles que llegan por un resolvedor

`Registry` también recibe bytes de un resolvedor externo (`registry.go:656–665`, contrato en `resolver.go:16–23`) y
los decodifica directo. Se les recorta el BOM ahí, con test (ronda 1, hallazgo 2). Informar un recurso ilegible de un
resolvedor es un aviso en el momento de resolver, no al cargar: queda fuera (§2.6).

### 2.6 Fuera de alcance

- El aviso de un diferido ilegible (decisión 2): incremento aparte, en `pkg/terminology`.
- Un StructureDefinition con JSON válido pero con un tipo inesperado (por ejemplo `"min": "x"`): pasa la identidad y
  lo descarta el registry al decodificarlo entero (`registry.go:470`). Es otro defecto (contenido inválido, no JSON
  ilegible): issue aparte.
- El aviso de un recurso ilegible que devuelve un resolvedor.
- Un archivo vacío: HL7 7.0.8 lo ignora sin aviso; gofhir lo informa (no es un texto JSON, RFC 8259 §2). Diferencia
  menor y deliberada.
- El manifiesto (`package.json`) y el índice (`.index.json`) ya fallan o caen a la carga completa con error.

## 3. Criterio de salida

- Un perfil con BOM inicial se carga y se aplica por las cinco rutas, como en HL7.
- Un recurso ilegible (JSON roto o U+FEFF fuera del inicio) aparece en `Package.Unreadable` con su nombre y su error,
  por las cinco rutas, y el validador lo escribe como warning al cargar.
- Los paquetes oficiales cargan con `Unreadable` vacío, y el registry queda idéntico (mismas URLs y mismos bytes que
  antes, salvo el recorte).
- `make check` en verde.

## 4. Tests (paso 5)

Esperados de HL7 7.0.8 (`probes/`) y de la RFC.

- `pkg/loader`, por ruta (directorio, tgz en memoria, recursos en memoria, ejemplos, índice), con los archivos de
  `probes/ig/`: legibles `sd-plain`, `sd-bom` (guardado sin el BOM) y `sd-bom-in-string` (el U+FEFF del string se
  conserva); ilegibles, con su nombre, `sd-broken`, `sd-bom-inside`, `sd-dup-url` y los `x-*` (vacío, solo BOM,
  `null`, arreglo, escalar, `{}`, `resourceType` nulo y numérico), como los ignora HL7; ningún otro.
- Un archivo que no se puede leer (enlace roto) queda en `Unreadable` y la carga sigue, en cada ruta de archivos.
- Un recurso con BOM y con URL y `tipo/id`: `Each` y `EachResource` lo visitan **una vez**.
- Un resolvedor que devuelve `sd-bom` da el perfil.
- `Read` de un diferido con BOM devuelve los bytes sin él.
- `pkg/validator`: con los cuatro perfiles cargados, los casos `lp-*` de las sondas dan lo que da HL7 para el perfil
  (`lp-plain`, `lp-bom` y `lp-bom-in-string`: la cardinalidad del perfil; `lp-broken`, `lp-dup` y `lp-dup-second`:
  el perfil no encontrado). `lp-bom-inside`:
  perfil no encontrado, diferencia deliberada con HL7 (que lo carga quitando todos los U+FEFF).
- El warning sale en el log al construir el validador, con el nombre del archivo.

## 5. Datos variados (paso 7)

- **Paquetes fijados** (ronda 1, hallazgo 6): la lista de paquetes del caché que se usan (core de R4, R4B y R5,
  terminología, extensiones y los IG presentes), con el sha256 de cada `package/` en `step7/packages.sha256`. Para
  cada uno, por las rutas de directorio, índice y tgz: `Unreadable` vacío.
- **Registry idéntico a la base:** volcado ordenado de (URL, versión, `PackageID`, si es ejemplo, sha256 de `raw`) de
  cada StructureDefinition; **el ganador resuelto** de cada URL, de cada URL con versión y de cada tipo
  (`byURL`, `byURLVersion`, `byType`, `registry.go:519–548`), y los perfiles de cada paquete; y la lista de
  diferidos (tipo, URL, versión). Con y sin el cambio (ronda 2, hallazgo 2). Mutaciones del oráculo, con paquetes de
  prueba que hacen chocar URL y versión entre un recurso del paquete y uno de ejemplo: cambiar la precedencia de los
  ejemplos y la elección de versión deben cambiar el volcado.
- **Costo al iniciar** (ronda 1, hallazgo 5; ronda 2, hallazgo 1): procesos nuevos del CLI, R4, R4B y R5, 10
  corridas intercaladas por rama, tiempo y RSS máximo, en dos configuraciones:
  - **por defecto**, con los paquetes embebidos (`LoadFromEmbeddedData`, que lee todos los recursos, terminología
    incluida, así que el chequeo de legibilidad corre sobre todos);
  - con `-base-package` del caché (paquetes con índice, para que corra `openIndexed`; se verifica que lo tengan). Se acepta con el IC 95 % de la diferencia de tiempo bajo +5 % y RSS sin aumento fuera del
  ruido, en cada configuración; si no, vuelve al plan.
- Mutaciones (en una copia): no recortar en una ruta; no registrar en una ruta; registrar sin nombre; guardar los bytes
  sin recortar; copiar los bytes por clave (dos visitas); aceptar un nombre repetido; aceptar `null`; abortar ante
  un error de lectura; no avisar en el log; no recortar en el resolvedor; recortar el BOM del diferido después de
  devolverlo.

## 6. Dependencias

Ninguna. `pkg/loader` importa `internal/jsonsource` (mismo módulo).

## 7. Ronda 1 del plan (Codex, 02-12-2026)

| # | Severidad | Hallazgo | Resolución |
|---|---|---|---|
| 1 | media | Un error al leer el archivo escapa al aviso: se salta en silencio o aborta la carga | **Aceptado, confirmado** (`loader.go:178`, `open.go:144`, `:171`): se registra y se sigue (§2.1) |
| 2 | media | El resolvedor externo entrega bytes que se decodifican directo | **Aceptado, confirmado** (`registry.go:656–665`): recorte del BOM con test; su aviso, fuera (§2.5) |
| 3 | media | Decodificar la identidad no prueba que sea un recurso: `null`, `{}`, `resourceType` nulo pasan; nombres repetidos | **Aceptado:** límite definido con HL7 7.0.8, que ignora todos esos con «ignored due to error» (10 sondas nuevas en `probes/`), incluido un nombre repetido (§2.1) |
| 4 | media | Los tests no protegen la deduplicación por `&data[0]` ni el U+FEFF dentro de un string | **Aceptado:** bytes compartidos entre claves, test de una visita, mutación de copia por clave, y `sd-bom-in-string` (§2.1, §4) |
| 5 | media | Medir `New` puede no pasar por `openIndexed` (paquetes embebidos) | **Aceptado:** CLI con `-base-package` del caché, procesos nuevos, tiempo y RSS, con criterio (§5) |
| 6 | media | La comparación con datos variados no tiene un oráculo reproducible | **Aceptado:** paquetes con sha256 y volcado definido del registry, con mutaciones del oráculo (§5) |
| 7 | baja | «No rompe a nadie» exagera | **Aceptado** (§2.2) |

## 8. Ronda 2 del plan (Codex, 02-12-2026)

Cierran #1–#4 y #7; #5 y #6 en parte.

| # | Severidad | Hallazgo | Resolución |
|---|---|---|---|
| 1 | media | La medición de arranque no cubre los paquetes embebidos, que leen todo (`validator.go:1451`) | **Aceptado:** dos configuraciones, por defecto y con `-base-package`, con el mismo criterio (§5) |
| 2 | media | El volcado del registry no ve un cambio de la elección de versión (`registry.go:519–548`) | **Aceptado:** se vuelcan los ganadores de `byURL`, `byURLVersion` y `byType`, y los perfiles por paquete, con paquetes de prueba que chocan (§5) |
| 3 | baja | El contrato de `Err` contradice el límite nuevo | **Aceptado:** `Err` es la causa del rechazo, nunca nula, con su motivo (§2.1) |

## 9. Ronda 3 del plan (Codex, 02-12-2026): converge

Cierran los tres hallazgos de la ronda 2; nada medio o mayor.

## 10. Paso 5: tests primero (02-12-2026)

Los escribió Sonnet y los revisé. Esperados de HL7 7.0.8 (qué archivos ignora y qué da cada `lp-*`) y de la RFC.

- `pkg/loader/unreadable_test.go`: las 14 sondas (`testdata/unreadable/`, iguales en bytes a `probes/ig/`) por 8
  rutas; enlace roto en las 5 rutas de archivos; una sola visita de un recurso con BOM; `Read` de un diferido.
- `pkg/registry/resolver_bom_test.go`: un resolvedor que devuelve `sd-bom`.
- `pkg/validator/unreadable_test.go`: los 7 `lp-*` contra HL7 con el paquete cargado por `WithPackageData`, y un
  WARN por cada uno de los 11 ilegibles.

**Rojo por la razón correcta:** no hay `Unreadable`, el BOM queda guardado, entra `x-rt-null`, `openIndexed` aborta
con el enlace roto, `lp-dup-second` se resuelve (`encoding/json` se queda con el último `url`), `lp-bom` no se
encuentra y no hay aviso. Los tests anteriores pasan.

**Ambigüedades resueltas:** nombres `package/<archivo>`, `package/example/<archivo>` y `resource[i]`; el texto del
aviso solo se fija en «WARN» y el nombre del archivo.

## 11. Paso 6: implementación (02-12-2026)

Sonnet: `read` y `addResource` en `pkg/loader` para las cinco rutas, bytes compartidos entre claves, `openIndexed`
que registra y sigue, el `Read` de los diferidos y el resolvedor con el BOM recortado, y el aviso en el log.

**Hallazgo al implementar: los siete tgz embebidos (`pkg/specs`) traían una entrada AppleDouble de macOS (`._<archivo>`)
por cada archivo, y xattrs de macOS:** 15 473 entradas en total. Antes el loader las descartaba en silencio; con el
cambio salían como 7 500 warnings al arrancar (`TestDependenciesOnLoadedPackages`). La causa es nuestra:
`scripts/download-specs.sh` reempaquetaba con el `tar` de macOS. No se filtra `._*` en el loader (sería rodear el
defecto); se corrige en el origen:
- `scripts/download-specs.sh`: `COPYFILE_DISABLE=1 tar --no-xattrs` (probado con un archivo con xattrs: sin `._*` ni
  xattrs);
- los siete tgz se limpian sin volver a descargar, con `evidence/…/specs/strip_appledouble.py`, que verifica que las
  demás entradas quedan en el mismo orden y con los mismos bytes (`specs/strip.txt`, `specs/before.sha256`).

Un paquete de terceros con `._*` ahora se informa con un warning por archivo: es un archivo que no es un recurso, y
en el bytecode de `org.hl7.fhir.utilities.npm` de HL7 7.0.8 no aparece ninguna constante `._` (no se probó un paquete así contra HL7).

Tests de §10 en verde; `make check` en verde.

## 12. Paso 7: datos, oráculo, costo y mutaciones (02-12-2026)

Sonnet, en copias. Evidencia: `evidence/2026-12-02-loader-unreadable/step7/`.

- **Paquetes reales** (25 del caché, con sha256 en `packages.sha256`, por directorio, índice y tgz, más los 7
  embebidos): `Unreadable` vacío en todos (`unreadable-real-packages.txt`).
- **Oráculo del registry** (`oracle/`): 15 volcados (3 versiones × 5 modos) idénticos byte a byte a la base `51216e0`,
  también con los paquetes de prueba que chocan. Cinco mutaciones del oráculo (precedencia de ejemplos, elección de
  versión, bandera de ejemplo) cambian el volcado.
- **Mutaciones** (`mutations/result.txt`): 22 de 23 mueren. Sobrevive la de no registrar un error de `io.ReadAll` en
  un tgz: un tgz truncado falla antes, en la lectura del encabezado del tar; rama casi inalcanzable.
- **Costo al iniciar** (`timing-summary.csv`, 10 corridas intercaladas, IC 95 %): **la compuerta de §5 falla.**

  | Configuración | R4 | R4B | R5 |
  |---|---|---|---|
  | por defecto (embebidos) | +4,2 % [+2,8, +4,9] | +6,9 % [+4,4, +8,7] | +6,5 % [+4,8, +8,3] |
  | `-base-package` (índice) | +26,7 % (+80 ms) | +29,7 % (+110 ms) | +32,5 % (+130 ms) |

  RSS sin aumento. Causa: por defecto, el escaneo de duplicados (73 ms sobre 96 MB en R5) se suma al `Unmarshal` de
  identidad que ya existía (125 ms); con índice, `openIndexed` pasa de solo leer los StructureDefinitions (20–51 MB)
  a decodificarlos y escanearlos. Según §5, vuelve al plan.

## 13. Rediseño por el costo (borrador de v4, 02-12-2026; sin ronda adversarial ni medición)

Usuario (02-12): escaneo único. Reemplaza, en `read` (§2.1), el `json.Unmarshal` de identidad más
`jsonsource.Duplicates` por `jsonsource.Identify(src) (Identity, error)`, en `internal/jsonsource`:
- una sola pasada que valida la gramática de RFC 8259, exige un objeto, detecta un nombre repetido en cualquier objeto
  y toma los valores string de `resourceType`, `id` y `url` de la raíz;
- sin armar rutas ni expresiones: basta con el primer nombre repetido.

**Lo que hay que resolver antes de implementar:**
1. El escáner actual supone JSON válido (`Duplicates`: «src, que es JSON válido»), así que **no** valida. O `Identify`
   valida por su cuenta, con `json.Valid` como oráculo en un fuzz diferencial, o se llama a `json.Valid` antes y ya no
   es una sola pasada. Medir las dos.
2. `encoding/json` compara los nombres de los campos sin distinguir mayúsculas (`"URL"` llena `url`); `Identify` los
   compararía exactos, como manda json.html. Es un cambio de comportamiento: necesita test y la salida de HL7.
3. Un `id` o `url` que no es string hoy hace fallar el `Unmarshal` (ilegible). `Identify` debe conservarlo.
4. **La compuerta:** con índice, la base no decodificaba nada, así que cualquier escaneo suma. La estimación que se le
   dio al usuario (alrededor de +10 %) no está medida y supera el +5 % de §5. Se mide un prototipo primero; si no
   cabe, el usuario decide entre subir el tope en esa ruta o confiar en el índice.

Próximo paso: prototipo medido (por defecto y con índice, R4, R4B y R5), v4 completa y ronda adversarial nueva. El
código del paso 6 sigue en el árbol, sin commit.

### 13.1 Prototipo medido (02-12-2026)

Evidencia: `evidence/2026-12-02-loader-unreadable/step7/redesign/` (`bench.txt`, `timing.py`, `timing.txt`,
`prototype.diff`). Prototipo en una copia: `json.Valid`, y en la pasada de `Duplicates` que ya existe se toman
`resourceType`, `id` y `url` de la raíz. No hace falta una gramática propia (punto 1). Los tests de `pkg/loader` pasan;
no cubren los puntos 2 y 3, que siguen abiertos. 15 corridas rotadas, carga de máquina 3, contra `51216e0`:

| Configuración | R4 | R4B | R5 |
|---|---|---|---|
| por defecto | −2,3 % [−4,4, −1,7] | −3,0 % [−4,4, −1,0] | −1,2 % [−2,3, +0,4] |
| con índice | +17,3 % [+14,7, +18,6] | +21,6 % [+19,5, +22,9] | +20,5 % [+19,3, +22,7] |

Por defecto cumple (la base incluye además leer las entradas `._*`). Con índice no: +50, +79 y +88 ms. Solo
`json.Valid` cuesta 12, 22 y 26 ms (R4, R4B, R5) sobre los StructureDefinitions del core, y `Duplicates` 17, 30 y
36 ms; el +5 % son 15, 18 y 20 ms. Revisar cada archivo en serie no cabe en el tope: decide el usuario (punto 4).

Con la base limpia (`51216e0` con los tgz sin `._*`, `timing-cleanbase.txt`; carga de máquina 12 a 21), por defecto
el prototipo queda en −0,4 % [−2,5, +1,3], +1,2 % [−1,0, +15,9] y +1,0 % [−0,4, +2,1]: la mejora de la tabla viene de
los tgz limpios, y el escaneo por defecto sale casi gratis. Se repite con la máquina libre en el paso 7.

Usuario (02-12): **acepta el costo en la ruta con índice**; el tope de esa ruta pasa a +25 %.

### 13.2 Sondas de los puntos 2 y 3 (02-12-2026)

`evidence/2026-12-02-loader-unreadable/probes2/` (`mk.py`, 16 perfiles `lq-*` con un caso cada uno, HL7 7.0.8 con
`-ig`, `hl7-console.txt`, `summary-hl7.txt`; gofhir base, paso 6 y prototipo en `gofhir.txt`). json.html (R4 §2.6.2):
«Property names are case-sensitive», «properties never have null values», «Property names SHALL be unique».

| Perfil | HL7 7.0.8 | paso 6 (`Unmarshal`) | v4 |
|---|---|---|---|
| `lq-rt-case` (`ResourceType`) | ignorado | legible (lo toma como `resourceType`) | ilegible, como HL7 |
| `lq-url-case`, `lq-id-case` (`URL`, `ID`) | cargado, sin esa identidad | toma el `URL`/`ID` | cargado, sin esa identidad (ver nota) |
| `lq-rt-escaped`, `lq-url-escaped` (`\u0072esourceType`) | cargado y aplicado | igual | igual |
| `lq-id-null`, `lq-url-null` | ignorado | legible (null = ausente) | ilegible, como HL7 |
| `lq-id-object` | ignorado | ilegible | ilegible |
| `lq-id-number`, `lq-url-number` | cargado | ilegible | ilegible: diferencia deliberada, `id` y `url` son strings JSON (json.html, primitivos) |
| `lq-rt-empty` | ignorado | ilegible | ilegible |
| `lq-dup-nested`, `lq-dup-escaped` | ignorado | ilegible | ilegible |
| `lq-dup-case` (`url` y `URL`) | cargado y aplicado | legible, pero el registry indexa el `URL` | legible; el registry sigue indexando el `URL` (nota) |
| `lq-plain`, `lq-no-id` | aplicado | aplicado | aplicado |

**Nota, defecto aparte del registry:** `loadResourceUnlocked` (`registry.go:462–470`) decodifica el
StructureDefinition entero con `encoding/json`, que no distingue mayúsculas: un `URL` llena `url` (y el último gana).
Así `lq-url-case` se aplica en gofhir y no en HL7, y `lq-dup-case` se indexa con otra URL. Afecta a todos los campos,
no solo a la identidad: es otro incremento (issue aparte, con estas sondas), no se rodea en el loader.

## 14. Plan v4 (02-12-2026)

### 14.1 Lectura

`read` (§2.1) queda así, sin `json.Unmarshal`:
1. `jsonsource.TrimBOM`.
2. `json.Valid`. Si falla, el error es el de `json.Unmarshal` en un `json.RawMessage`, solo en ese caso (un
   `json.Decoder` lee solo el primer valor y da `nil` con `{…} {}` o `{…}x`: ronda 1 de v4, hallazgo 2). La gramática no se reescribe: `json.Valid` es la
   referencia, y la pasada de `Duplicates` supone JSON válido.
3. Si el primer valor no es un objeto: «not a JSON object».
4. `jsonsource.Identify(data) Identity`, nueva en `internal/jsonsource`, sobre la misma
   pasada que `Duplicates` (mismo `scanner`, sin armar rutas): devuelve el primer nombre repetido, si hay, y de la
   raíz `resourceType`, `id` y `url`, **comparados exactos** después de desescapar el nombre (json.html,
   case-sensitive), con su valor desescapado y si ese valor es un string, otro tipo o falta.
5. Ilegible si hay un nombre repetido, si `resourceType` falta, no es string o es vacío, o si `id` o `url` están y no
   son strings (null incluido: json.html, «never have null values»; HL7 ignora `null` y un objeto).

Tamaño de API: `Identify` devuelve un struct (`ResourceType`, `ID`, `URL string`; `HasDuplicate bool` y
`Duplicate string`, el primer nombre repetido, que puede ser `""`; `BadMember string`, el primer miembro de identidad
que no es string). Sin `Expression`.

6. **Ejemplos sin `id`:** `addExample` hoy exige un `id` (`open.go:192`), y con nombres exactos `lq-id-case` (`ID`)
   lo perdería en silencio por esa ruta, aunque tenga `url` y HL7 lo aplique. Un ejemplo legible sin `id` se guarda
   por `example/<archivo>` (su nombre en el paquete, `package/example/x.json`, único por paquete) si tiene `url`; sin
   ninguno de los dos no tiene identidad y se descarta, como hoy. No por su `url` (ronda 2 de v4, hallazgo 1): dos
   versiones de la misma URL se pisarían antes de llegar al registry, y un `url` `StructureDefinition/x` pisaría el
   ejemplo de `id` `x`. La clave de archivo empieza con `package/`; choca con `example/<tipo>/<id>` solo si el tipo
   es `package` y el `id` lleva `/`, que el `id` de FHIR no admite (datatypes.html, `id`: `[A-Za-z0-9\-\.]{1,64}`). La
   detección de ejemplo de `EachResource` es por el prefijo `example/` (`open.go:38`, `:54`), que se conserva.

### 14.2 Costo (compuerta de §5, nueva)

- `timing.py` se reescribe (ronda 1 de v4, hallazgo 4): guarda cada observación pareada cruda, el RSS máximo de
  cada proceso (`/usr/bin/time -l`) y la carga antes de cada bloque; un bloque con carga ≥ 4 se repite; el bootstrap
  remuestrea pares (base, cambio) y recalcula la razón completa, sin fijar el denominador.
- **Por defecto:** IC 95 % bajo +5 % contra la base con los tgz limpios (para que no se cuente la limpieza).
- **Con índice:** IC 95 % bajo +25 % (decisión del usuario, §13.1).
- RSS sin aumento, en las dos. Mismo `timing.py` (15 corridas rotadas, procesos nuevos), con la máquina libre (carga
  bajo 4, registrada).

### 14.3 Tests nuevos (además de §4)

- Los 16 `lq-*` en `pkg/loader` (por las rutas de §4) con lo que da la columna v4, y en `pkg/validator` el caso de
  cada uno contra HL7, salvo `lq-id-number`, `lq-url-number` (diferencia deliberada), `lq-url-case` y `lq-dup-case`
  (defecto aparte del registry, test que documenta la pérdida, carta principio 10).
- `internal/jsonsource`: `Identify` frente a un oráculo **independiente del escáner** (ronda 1 de v4, hallazgo 5),
  escrito en el test sobre `json.Decoder.Token` con `UseNumber` (un número que no cabe en `float64` no hace
  fallar al oráculo; un `json.Number` es «no string»; ronda 2 de v4, hallazgo 2), que entrega cada nombre (ya desescapado) y cada valor sin
  deduplicar: pila de objetos con su conjunto de nombres, identidad de la raíz exacta. Casos a mano con esperados de
  json.html y de las sondas, y un fuzz contra ese oráculo. Nombres y valores con escapes; nombre vacío repetido en la
  raíz y anidado; `id` anidado en otro objeto o arreglo (no cuenta); `resourceType` repetido; miembros de identidad
  repetidos; cada miembro de identidad como booleano, número, `null`, arreglo, objeto vacío y objeto con un `id`
  string adentro (hallazgo 6); identidad después de otros miembros de la raíz; llamadas seguidas que reusan el
  escáner del pool (la segunda no hereda nada de la primera).
- `pkg/loader`, ruta de ejemplos: `lq-id-case` y `lq-no-id` se conservan y `EachResource` los marca como ejemplos
  (hallazgo 3). Dos ejemplos sin `id` con la misma URL y versiones distintas: los dos quedan, en los dos órdenes de
  inserción, y el registry resuelve cada versión; un ejemplo sin `id` con `url` `StructureDefinition/x` junto al
  ejemplo de `id` `x`: los dos quedan (ronda 2 de v4, hallazgo 1).
- `internal/jsonsource`: `1e1000` como valor de otro miembro (no afecta) y como `id` (`BadMember`).
- `pkg/loader`: `{…} {}` y `{…}x` ilegibles con `Err` no nulo (hallazgo 2).

### 14.4 Mutaciones nuevas

Comparar nombres sin distinguir mayúsculas; aceptar `null`; aceptar un `id` numérico; tomar un `id` anidado; no
desescapar el nombre; no desescapar el valor; saltar `json.Valid`; ignorar el repetido en un objeto anidado; tratar `Duplicate == ""` como sin repetido; obtener el error con un
`json.Decoder`; descartar un ejemplo sin `id`; guardar un ejemplo sin `id` por su `url`; heredar la identidad de la llamada anterior del pool.

### 14.5 Fuera de alcance (además de §2.6)

El decodificado del registry que no distingue mayúsculas (nota de §13.2): issue aparte.

## 15. Ronda 1 de v4 (Codex, 02-12-2026)

Codex no pudo ejecutar en la copia (sistema de archivos bloqueado): hallazgos por lectura. Verifiqué el 2 (corrida en
Go: `json.NewDecoder(...).Decode` da `nil` con `{…} {}` y `{…}x`; `json.Unmarshal`, el error) y el 3 (`open.go:192`).

| # | Severidad | Hallazgo | Resolución |
|---|---|---|---|
| 1 | media | `Duplicate string` no distingue un nombre vacío repetido | **Aceptado:** `HasDuplicate`, casos con `""` (§14.1, §14.3) |
| 2 | media | El error por un decodificador puede ser `nil` | **Aceptado, confirmado:** `json.Unmarshal` (§14.1) |
| 3 | media | Con nombres exactos, un ejemplo con `ID` se pierde en silencio | **Aceptado, confirmado:** ejemplo sin `id` por su `url` (§14.1, punto 6) |
| 4 | media | `timing.py` no mide RSS ni la carga por bloque; el bootstrap fija el denominador | **Aceptado** (§14.2) |
| 5 | baja | El oráculo comparte el escáner con lo que se prueba | **Aceptado:** oráculo sobre `json.Decoder.Token` (§14.3) |
| 6 | baja | Faltan booleanos, arreglos, objetos no vacíos, identidad tardía, pool | **Aceptado** (§14.3) |

## 16. Ronda 2 de v4 (Codex, 02-12-2026)

Cierran 1, 2, 4 y 6 de la ronda 1; 3 y 5 en parte, por:

| # | Severidad | Hallazgo | Resolución |
|---|---|---|---|
| 1 | media | La clave `example/<url>` pisa versiones de la misma URL y puede chocar con `example/<tipo>/<id>` | **Aceptado:** clave por nombre de archivo, con tests de las dos colisiones (§14.1 punto 6, §14.3) |
| 2 | baja | El oráculo de tokens sin `UseNumber` falla con `1e1000` | **Aceptado** (§14.3) |

## 17. Ronda 3 de v4 (Codex, 02-12-2026): converge

Cierran los dos hallazgos de la ronda 2 y, con ellos, el 3 y el 5 de la ronda 1; nada medio o mayor.

## 18. Paso 5 de v6: tests primero (02-12-2026)

Usuario (02-12): aprueba v6. Los escribió Sonnet; verifiqué el rojo.

- `internal/jsonsource/identify_test.go`: unos 62 casos a mano (esperados de json.html y de las sondas), 39 de
  miembros de identidad no string, pool, ancho y hondo, y `FuzzIdentify`, todos contra un oráculo sobre
  `json.Decoder.Token` con `UseNumber`, sin `jsonsource`. Los esperados a mano coinciden con el oráculo (probado con
  un `Identify` provisorio, ya borrado). El fuzz salta entradas con UTF-8 inválido (el decodificador las lee como
  U+FFFD).
- `pkg/loader`: los 16 `lq-*` por las 8 rutas, con claves esperadas por ruta y la marca de ejemplo de `EachResource`;
  `TestUnreadableTrailingValue` (6 colas × 8 rutas), `TestExamplesWithoutIDAreKeptByFile`,
  `TestExampleWithoutIDDoesNotCollideWithTypeID`. `pkg/registry`: `TestExamplesWithoutIDResolveEachVersion`.
- `pkg/validator`: `TestUnreadableLQProbesValidator` (14 contra HL7) y `TestUnreadableLQKnownRegistryCaseLoss`
  (documenta la pérdida del registry).

**Rojo por la razón correcta:** `Identity` no existe; `lq-rt-case`, `lq-id-null` y `lq-url-null` se aceptan
(`Unmarshal` sin mayúsculas y `null` como ausente); los ejemplos sin `id` se descartan. Verdes como guardas: los
tests anteriores, `TestUnreadableTrailingValue` y la pérdida conocida.

## 19. Paso 6 de v6: implementación (02-12-2026)

Sonnet: `internal/jsonsource/identify.go` (`Identify` sobre la misma pasada del escáner, sin rutas; en ese modo
`repeated` solo anota el primer repetido y no suprime nada, para seguir viendo `BadMember`), `read` con `json.Valid`,
`json.Unmarshal` solo para el error, y `Identify`; `addExample` con la clave por archivo. Rendimiento sobre los
StructureDefinitions de R5: `json.Valid` ~1780 MB/s, `Duplicates` ~1262, `Identify` ~1265.

**Defectos de los tests del paso 5, que encontró la implementación y corregí yo (solo el test):** el oráculo de
tokens fallaba con todo objeto (el `}` de cierre entraba por la rama del nombre), aunque el informe del paso 5 decía
haberlo probado; y los casos de nombres y valores con escapes habían perdido los `\u` al escribirse (uno esperaba
algo imposible). Repuestos con escapes reales; esperados sin cambio (json.html). Lint de tests en estilo.

`go test` de `jsonsource`, `loader`, `registry` y `validator` en verde; `FuzzIdentify` 60 s (12 M ejecuciones) sin
fallas; `make check` en verde.

## 20. Paso 7 de v6 (02/03-12-2026)

Sonnet, en copias. Evidencia: `evidence/2026-12-02-loader-unreadable/step7v6/`.

- **Paquetes reales:** `Unreadable` vacío en los 25 del caché (directorio, índice y tgz) y en los embebidos;
  `packages.sha256` sin cambio.
- **Oráculo del registry:** los 15 volcados idénticos a `51216e0` (con los tgz limpios), también el de los paquetes
  que chocan.
- **Mutaciones** (`mutations.txt`, 170 s): 36; mueren 34 de entrada. Sobrevive `readerr-norecord-tgz` (la misma de
  §12, rama casi inalcanzable) y `duplicate-empty-is-none` (tratar `Duplicate == ""` como sin repetido): faltaba un
  test del loader. Agregado `TestUnreadableEmptyNameRepeated` (json.html, «Property names SHALL be unique»); la
  mutante muere.
- **Costo: sin medir.** La carga de la máquina no bajó de 4 entre las 23:05 y la 01:01 (de 4,2 a 12, por otras
  sesiones), y el criterio de §14.2 no se evalúa con carga. Parcial, solo por defecto, en bloques con carga 3,8–3,96
  (`timing-partial.txt`, no vale como compuerta): R4 +0,6 % [−1,4, +1,4], R4B +0,8 % [0,0, +2,4]; RSS +1,0 a +1,3 %
  (unos 3 MB). Falta la corrida completa con la máquina libre.

## 21. Paso 8 de v6: code review, ronda 1 (Codex, 03-12-2026)

| # | Severidad | Hallazgo | Resolución |
|---|---|---|---|
| 1 | media | Con índice, los ejemplos sin `id` se guardan por el `id` vacío del índice y se pisan (`open.go:148`) | **Aceptado, confirmado** (test de Codex: una clave para dos archivos): `openIndexed` usa la misma regla que `addExample`; `TestIndexedExamplesWithoutIDAreKeptByFile`, en rojo sin la corrección |
| 2 | baja | Ningún test fija que `Identify` conserva el primer valor de un miembro repetido | **Aceptado, confirmado** por la mutación de Codex: `TestIdentifyKeepsTheFirstValueOfARepeatedMember` |
| 3 | baja | Comentarios nuevos en inglés (`addExample`, `manifestFile`, resolvedor) | **Aceptado**: traducidos |

`make check` en verde. Mutaciones completas antes de la ronda 2 (`step7v6/mutations/result.txt`; la de la ronda
anterior en `result-round0.txt`): 5 patrones adaptados al código nuevo y una mutante nueva
(`drop-indexed-example-without-id`); mueren 36 de 37, sobrevive `readerr-norecord-tgz` (§12).

## 22. Paso 8 de v6: code review, ronda 2 (Codex, 03-12-2026)

Codex confirmó con reversiones que las correcciones de la ronda 1 cierran sus hallazgos, y que las claves
`package/x.json` de la ruta con índice no chocan ni cambian el orden de `EachResource` (sonda con seis recursos).

| # | Severidad | Hallazgo | Resolución |
|---|---|---|---|
| 1 | media | `TestIndexedExamplesWithoutIDAreKeptByFile` es inestable: compara claves en el orden del map | **Aceptado, confirmado** (falló 14 de 100): claves ordenadas; 100 de 100 en verde |
| 2 | baja | Quedan comentarios en inglés (`G304`, «Repackage») | **Aceptado**: traducidos |

`make check` en verde. Mutaciones completas antes de la ronda 3 (`result-round1.txt` es la anterior): 36 de 37.

## 23. Paso 8 de v6: code review, ronda 3 (Codex, 03-12-2026): converge

Cierran los hallazgos de la ronda 2; nada medio o mayor. Sin otros tests dependientes del orden de un map
(`-count=50` sobre `pkg/loader` e `internal/jsonsource`, y sobre los tests nuevos de `pkg/registry` y
`pkg/validator`). Resto bajo: dos explicaciones `G304` en inglés en `open.go:142` y `:182`; son anteriores a este
cambio (no están en el diff), y quedan como están.

## 24. Costo final y cierre (paso 9, 03-12-2026)

**Costo** (`step7v6/timing.py`, binario final, `step7v6/timing-final/`): 15 pares por configuración, todos los
bloques con carga bajo 4 (3,57 a 3,97). Base `51216e0` con los tgz limpios.

| Configuración | Versión | Tiempo, IC 95 % | Tope | RSS, IC 95 % |
|---|---|---|---|---|
| por defecto | R4 | +0,4 % [−0,2, +1,2] | +5 % ✓ | +1,2 % [−0,7, +2,1] |
| por defecto | R4B | +1,0 % [−0,9, +2,0] | +5 % ✓ | +0,8 % [+0,3, +1,2] (unos 2 MB) |
| por defecto | R5 | +1,8 % [+0,9, +4,6] | +5 % ✓ | +0,0 % [−0,9, +1,0] |
| con índice | R4 | +18,1 % [+16,4, +19,2] | +25 % ✓ | +0,2 % [+0,1, +0,3] |
| con índice | R4B | +21,8 % [+20,0, +23,5] | +25 % ✓ | −0,8 % [−2,9, +0,9] |
| con índice | R5 | +22,6 % [+20,1, +24,8] | +25 % ✓ | −2,6 % [−2,8, −2,5] |

Pasa la compuerta de §14.2. El RSS de R4B por defecto sube unos 2 MB (IC sin el 0); se acepta como ruido de
asignación, sin estructuras nuevas retenidas.

**Cierre:** `make check` en verde; mutaciones 36 de 37 (§22); code review convergido en la ronda 3 (§23). Borrador
del issue del registry en `evidence/2026-12-02-loader-unreadable/closing/report-drafts.md`. Incremento cerrado, sin
commit.
