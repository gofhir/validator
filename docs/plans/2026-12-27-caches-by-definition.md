# Cachés por definición, y elementos que el tipo del recurso no tiene (#255, segundo PR)

Base: `97ad8379`. Evidencia: `evidence/2026-12-27-caches-by-definition/`.

## 1. Problema (medido)

El registro distingue las versiones de una URL, pero `structural.idxCache` y `primitive.idxCache` guardan el índice de
elementos solo por `sd.URL`: la primera definición consultada sirve para todas. `Normalize` consulta siempre primero la
definición del tipo del recurso, así que contra otra versión de esa misma URL el índice es siempre el equivocado.

| Validador 4.0.1 | HL7 7.0.10 | gofhir hoy | Solo cambiando la clave |
|---|---|---|---|
| `exposureBackground`, `subtitle` contra `Evidence\|4.3.0`, que no los tiene | error | **nada** | error |
| `assertion` (no existe en 4.0.1) contra `Evidence\|4.3.0` | error | error, por el índice equivocado | **nada** |
| `assertion` contra un perfil derivado de `Evidence\|4.3.0` | error | **nada** | **nada** |
| Dos versiones de un perfil sobre tipos distintos, en los dos órdenes | fecha mala | elementos «desconocidos» falsos, y se pierde la fecha mala | fecha mala |

Hay dos defectos. El segundo hoy queda tapado en parte por el primero, por eso van juntos.

Otras cachés revisadas:
- `structural.formats` y `ucumvalidator.quantityCache` van por nombre de tipo: guardan para siempre lo que vale la
  definición del momento, incluida su ausencia. Cambia si se carga otra después (resolver, `LoadFromPackages`).
- Un índice construido sin snapshot se guarda vacío y no se rehace cuando el snapshot se genera.
- Ya van por identidad: `constraint.published`, `cardinality.shapes`, `registry.holderPaths`/`choiceBases`,
  `fixedpattern.cache`. `primitive.formatCache` vale para la definición de la que se leyó (PR #270).

Un perfil publicado puede además traer en su snapshot un elemento que el tipo no tiene aunque su base sea la correcta:
HL7 lo rechaza («Unrecognized property 'ghost'»), pedido expresamente o declarado, y gofhir lo acepta.

## 2. Cambio (v4, tras la ronda 3)

**A. Índices por definición** (`structural`, `primitive`). La clave es la `*StructureDefinition`.
- El snapshot de una definición se asigna una vez y no se reemplaza (`snapshotOf`, `Clone`); la documentación de `Snapshot`
  dirá que no se modifica después de cargarla. Sin snapshot, el índice no se guarda. Al construirlo, el snapshot se busca con
  su candado.
- Solo se guarda el índice de una definición que el registro devuelve, por su canonical o por su tipo. Una que trae quien
  llama se indexa sin guardar: así la caché no crece más que el registro. Lo mismo para `registry.choiceBases`. La
  pertenencia se mira solo al construir.
- En `primitive`, el destino de una `contentReference` se guarda solo si es de la misma definición. Uno externo depende
  del registro y se resuelve en cada uso (30 en R4B y 75 en R5; ninguno en R4).

**B. Regex de los números** (`structural.formats`). Guarda la definición de la que leyó la regex y vale solo mientras
`GetByType` dé esa. Un tipo sin definición o sin snapshot no se guarda.

**C. Elementos que el tipo del recurso no tiene.** Cuando un recurso se comprueba contra una definición que no es la de su
tipo, el recorrido estructural lleva, junto a la posición en el perfil (índice y ruta), la **posición en el tipo**. Una clave
que no está en esa posición es desconocida, aunque el perfil la tenga, y no se baja a su contenido.
- El tipo es el de la **instancia** (`resourceType`), no `sd.Type`: un perfil de `DomainResource` se comprueba contra Patient.
  Para un valor que no es un recurso (comprobación de conformidad), el tipo es `sd.Type`.
- Al bajar, la posición sigue la definición del tipo, no la ruta del perfil: un elemento definido en línea sigue en el mismo
  índice; una `contentReference` va al elemento que nombra, en su definición (`Registry.ContentReferenceTarget`); un tipo de
  dato va al índice de ese tipo. Donde el perfil también pasa al índice del tipo de dato, deja de hacer falta.
- **Sin evidencia no se afirma:** si la definición del tipo no está, o su snapshot no se generó, o la posición no se puede
  determinar, no se comprueba nada más, como hoy.
- Las sombras se miran igual: `_ghost` es desconocida si el tipo no tiene un primitivo `ghost`. HL7 informa `ghost` y
  `_ghost` por separado.
- La ruta del informe (`unknownExpression`) sale de la posición en el tipo cuando la hay: un solo informe por clave y perfil,
  igual en todos, y `dropReported` quita el repetido entre perfiles.
- Sin asignaciones de más por elemento: cuando las dos rutas son iguales se usa el mismo texto, y la búsqueda exacta no
  construye un `resolvedElement`.

**D. Lectura del snapshot en `primitive`.** `isInlineContainerType` lo lee sin candado mientras otra goroutine puede
generarlo. Pasa a usar el mismo acceso con candado que el índice, sin costo por elemento (se guarda con él).

Sin API pública nueva ni textos nuevos.

## 3. Fuera

- `WithConformanceResources` y un paquete guardan sus recursos por URL (`loader.addResource`): de dos versiones de una URL
  en el mismo grupo queda la última. Es otro contrato: se informa aparte.
- `explicit_profiles.go` descarta la versión del perfil pedido (riesgo que anota la auditoría), los perfiles obligatorios,
  `-strict` y DELETE: siguientes PR de #255.
- Un perfil publicado que cambia el **tipo** de un elemento (`birthDate` como string). HL7 informa el tipo no permitido y
  sigue comprobando la fecha. Es un perfil inválido y otro contrato (primitivos contra el tipo del recurso).
- Tablas que se leen una sola vez de las definiciones núcleo (`eld-11`, `ele-1`, modelo de FHIRPath, `cardinality.shapes`):
  solo quedarían viejas si se reemplaza `Element` o `ElementDefinition` con el validador en uso.
- Un tipo de recurso con URL que no es de HL7 no se reconoce en la raíz, y el snapshot generado de un tipo nuevo
  (`derivation: specialization`) deja fuera sus elementos propios. Ya era así.
- `ucumvalidator.quantityCache` guarda por nombre de tipo si deriva de Quantity, y ni ella ni `IsSubtype` leen un
  `baseDefinition` con versión. Cambiarlo afecta a slicing, referencias, holders y FHIRPath, y ningún paquete oficial tiene
  bases con versión. Va aparte, con un issue. No empeora respecto de `main`.
- HL7 dice qué perfil no permite el elemento; aquí el texto sigue siendo «Unknown element».

## 4. Tests (primero, esperados de HL7 o de un validador aislado)

- T1 fachada: las filas de la tabla, con rutas y severidad, en los dos órdenes y alternando (A, B, A), y `ghost` pedido
  expresamente y en `meta.profile`.
- T2 fachada: `Evidence` y `ActivityDefinition` 4.0.1/4.3.0 en un validador 4.0.1, y al revés en uno 4.3.0; en R5, dos
  versiones sintéticas del mismo tipo con el snapshot publicado.
- T3 fases: mismo tipo con conjuntos de elementos distintos, `structural` y `primitive`, mes 13 en las dos versiones.
- T4: tipo cuyo snapshot se genera después del primer uso; `integer` reemplazado (`Normalize` usa la regex nueva);
  `contentReference` externa cuyo destino se carga después, y cuya versión preferida cambia.
- T5: elementos recursivos: `Questionnaire.item.item` con un perfil que los despliega (ningún falso desconocido) y con un
  elemento inventado dentro (uno).
- T6: concurrencia con `-race`: ocho goroutines alternan versiones mientras se generan snapshots,
  también el de un tipo de dato por el que pasan.
- T7, lista completa y ordenada de issues con su ubicación, con un elemento que solo tiene el perfil: clave literal
  `value[x]`, clave con punto, variantes de un choice en conflicto, entries de un Bundle corridas por una normalización,
  recurso contenido, y las dos sombras descartadas de la ronda 2 (`_birthDate`, `_given`), en las que HL7 solo informa la forma. Cada desconocido sale una vez, también con dos perfiles
  y en los dos órdenes.
- T8 retención: un índice por definición del registro, sin crecer al repetir; una definición de quien llama no se guarda.
- T9: los casos de `gen.py` en R4, R4B y R5, con los esperados de `hl7-r4.txt`, `hl7-r4b.txt` y `hl7-r5.txt` (HL7 nombra el
  objeto y la clave; gofhir, objeto + clave).
- T10: perfil que despliega una `contentReference` a otra definición; tipo sin snapshot en la primera validación.
- Benchmark de la fase estructural con perfil, en caliente: las mismas asignaciones que `main`.
- Mutaciones: clave por URL en cada fase, índice vacío guardado, ausencia guardada, destino externo guardado, definición
  ajena guardada, C quitada, C sin seguir `contentReference`, C bajando al contenido, C con `sd.Type`, C
  sin exigir snapshot, C sin mirar sombras, `choiceBases` sin acotar, snapshot leído sin candado.

## 5. Criterio de salida

Tests rojos antes y verdes después; corpus idéntico contra `97ad8379` (cada diferencia, comprobada en HL7); costo por
recurso sin cambio medible (R4 y R5); `make check`; review convergido (máximo 3 rondas).

## 6. Ronda 1 del plan (Codex): no converge

1. **Alto, aceptado, medido en HL7.** Un snapshot publicado puede tener elementos que el tipo no tiene aunque su cadena de
   bases termine bien. C usa lo que `Normalize` ya encuentra. La parte de los primitivos queda fuera (§3).
2. **Alto, aceptado.** El índice de primitivos guardaba destinos externos y ausentes.
3. **Alto, aceptado.** La clasificación de Quantity depende de toda la cadena, y no leía bases con versión.
4. **Medio, aceptado en parte.** La retención se acota al registro. Reemplazar `sd.Snapshot` a mano se documenta como no
   admitido: comprobarlo en cada uso pondría un candado en el camino más usado.
5. **Medio, fuera de alcance (§3).** Exige reemplazar definiciones núcleo con el validador en uso. `eld-11` se lee de la
   definición de cada versión, así que `Duration` ya cuenta en R4B y R5.
6. **Medio, aceptado:** T7. El recurso con URL ajena a HL7 ya era así (§3).

## 7. Ronda 2 del plan (Codex): no converge

1. **Alto, aceptado.** Tomar los desconocidos de `Normalize` informa los de datos descartados. C cambia: se comprueban en el
   recorrido del perfil, sobre lo que queda.
2. **Alto, aceptado.** Una clave podía salir dos veces con rutas distintas. Con un solo recorrido y una sola regla para la
   ruta no hay repetidos que quitar.
3. **Medio, aceptado:** D y T6. La pertenencia al registro se comprueba solo al construir un índice.
4. **Medio, aceptado sacándolo del alcance (§3).** Quitar la caché de Quantity duplicaba el costo de esa fase, y cambiar
   `IsSubtype` toca otras cinco partes.

## 8. Ronda 3 del plan (Codex): no converge. Sin cuarta ronda: decide Roberto

Los hallazgos 1 a 5 son de C, y los cuatro altos se confirman leyendo el prototipo.
1. **Alto.** Un perfil que despliega una `contentReference` a otra definición: el prototipo busca el destino en el tipo
   equivocado y da un falso desconocido.
2. **Alto.** El tipo se toma del perfil y no de la instancia: con un perfil de `DomainResource`, los elementos de Patient
   salen desconocidos.
3. **Alto.** Un tipo cuyo snapshot todavía no se generó parece no tener elementos.
4. **Alto.** `_ghost`, la sombra de un elemento que el tipo no tiene, se acepta.
5. **Medio.** `answer[x]` literal dentro de `Questionnaire.item` recursivo sale dos veces, con rutas distintas.
6. **Medio.** Con definiciones de quien llama, `registry.choiceBases` retiene un nodo por cada una.
7. **Medio.** 15 o 16 asignaciones más por recurso en la fase estructural con perfil.

1, 5 y 7 tienen la misma causa: el prototipo vuelve a deducir, en cada clave, la posición en el tipo a partir de la ruta del
perfil. La corrección es que el recorrido lleve esa posición (definición y ruta) junto a la del perfil.

Corpus con el prototipo contra `97ad8379`: 62 grupos idénticos. Ningún elemento de los datos reales sale desconocido de más.

**Decisión de Roberto (27-12-2026): corregir e implementar, sin cuarta ronda del plan.** v4 (§2 C y A, T9, T10) incorpora los
siete hallazgos. Los casos se midieron en HL7 7.0.10 en las tres versiones (`gen.py`, `hl7-*.txt`): la misma regla en las tres.

## 9. Pasos 5 a 7 (27-12-2026)

- **Tests primero** (subagente Sonnet, revisados por Opus). Rojos antes y verdes después: la tabla, las dos versiones del tipo,
  los mismos errores que contra el tipo, los casos de `gen.py` con un elemento que el tipo no tiene, y los de fase. Los de
  retención se escribieron después del código; los cubren las mutaciones.
- **Código:** `internal/defcache` (caché por definición, compartida por `structural` y `primitive`); `typePosition` en
  `structural`; regex de números con su definición; `choiceBases` acotada; el contenedor en línea de `primitive` va con su
  índice. En `structural`, un elemento del tipo está «en línea» si tiene hijos en su snapshot, sin nombrar tipos.
- **Mutaciones:** mueren 24 de 24. En la primera pasada sobrevivían tres; faltaban casos, que se midieron en HL7 y se
  agregaron: `value[x]` con un perfil que omite el elemento, un inventado bajo un `item` recursivo sin desplegar, y la
  regex leída sin snapshot. También la sombra de un elemento que el perfil vuelve primitivo.
- **Costo** de la fase estructural con perfil, en caliente: 98 asignaciones y 3368 B, igual que antes.
- **Diferencia que ya existía:** con un perfil de `DomainResource`, un elemento propio de Patient que el perfil no tiene sale
  desconocido con la ruta `DomainResource.…`. Sin medir en HL7.

## 10. Code review (Codex)

**Ronda 1: no converge (3 altos, 3 medios, 1 bajo).** Un alto rechazado; los demás, corregidos con su test.
1. **Alto, aceptado, medido en HL7.** Con un perfil de `DomainResource` y otro de Patient, la misma clave salía dos veces
   (`DomainResource.ghost` y `Patient.ghost`). Las rutas de la fase estructural parten del `resourceType`.
2. **Alto, rechazado con HL7.** Que `gender` se rechace contra un perfil de `DomainResource` que no lo tiene es lo que hace
   HL7 en las tres versiones («This element is not allowed by the profile», caso `domain-own`).
3. **Alto, aceptado.** Un modelo lógico cuyo tipo se llama como un recurso se comparaba con ese recurso. Un modelo lógico
   define sus elementos: no se compara.
4. **Medio, aceptado.** La regex de un número se leía por nombre y podía quedar guardada con otra definición. Se lee de la
   misma definición (`internal/valueformat`, con lo que ya había en `primitive`).
5. **Medio, aceptado.** Una cadena de justo ocho `contentReference` no llegaba al último elemento.
6. **Medio, anterior a la rama, aceptado.** Una `contentReference` a otra definición, sin desplegar, daba falsos
   desconocidos.
7. **Bajo, aceptado.** Los tests comprueban que el índice se reutiliza.

Diferencia que queda con HL7: de un elemento que el perfil no permite no se informa además lo que tiene dentro
(`domain-nested`). El veredicto es el mismo.

**Ronda 2: no converge (2 medios, 1 bajo).** Los medios son anteriores a la rama; se corrigen aquí porque son la misma regla.
1. **Medio, aceptado.** El hallazgo 6 quedaba a medias: una `contentReference` por varias definiciones, a un tipo de dato, o
   con un elemento propio del mismo id, daba falsos desconocidos, y un ciclo también. `followReference` sigue la cadena
   igual que `primitive` y `Registry.ChildrenOf`, y la usan el recorrido y la posición en el tipo. Si no se puede
   determinar el contenido, no se dice nada.
2. **Medio, aceptado, medido en HL7** (casos `domain-id` y `domain-min`). `primitive` y `cardinality` también partían sus
   rutas del tipo del perfil. `Registry.InstanceType` lo decide para las tres fases.
3. **Bajo, aceptado.** La regex la lee `numberFormatOf(sd)`, que no ve el registro: no puede tomar otra definición.

Mutaciones completas sobre este código: 35. La única que sobrevivía (una referencia con hijos propios) muere con su test.

**Ronda 3: no converge (1 alto, 2 medios, 1 bajo).** Roberto decidió (27-12) corregir 1 y 2 sin una cuarta ronda, dejar 3
como borrador de issue y no hacer nada con 4. La corrección de 1 y 2 no tuvo otra revisión.
1. **Alto, introducido en la ronda 2, corregido.** Con un perfil de `DomainResource` pedido explícitamente, los recursos
   contenidos dejaron de comprobarse contra el perfil que nombra su `contained`. El recorrido de `cardinality` vuelve a
   partir del tipo del perfil; solo la ruta usa el del recurso. Con `meta.profile` no fallaba, así que el test lo pide de
   las dos formas. HL7: caso `domain-contained`.
2. **Medio, introducido en la ronda 2, corregido.** Los hijos de un slice de `item.item` contaban como los de todo ítem, y
   los demás daban falsos desconocidos. `inSlice` los separa por su id. HL7: casos `sliced-*`.
3. **Medio, anterior a la rama, borrador de issue.** En `structural`, una `contentReference` a un tipo primitivo exige un
   objeto.
4. **Bajo, rechazado.** `numberFormatOf(sd)` no recibe el registro, así que no puede leer otra definición; volver a
   buscarla exige cambiar la función.

**Encontrado al corregir 2, anterior a la rama, borrador de issue:** `primitive` cuenta igual los hijos de un slice, así que
con un slice en `item.item` no valida `required` ni `maxLength` de los demás ítems (se pierden errores de formato).

Mutaciones completas sobre el código final: mueren 37 de 38. La que queda (contar o no el propio slice como hijo) es
equivalente: a un slice siempre lo precede, con su misma ruta, el elemento que divide.

## 11. Comprobaciones finales

- **Corpus** contra `bd136338` (v2.4.1): 61 grupos idénticos y uno distinto, `resource-element-probes`, en dos líneas. Una
  Observation validada contra un perfil de Patient informaba `Patient.code` y `Patient.status`; ahora `Observation.code` y
  `Observation.status`, como HL7 7.0.10. Cambia igual el valor esperado de `TestResourceElementsByDefinition`.
- **Costo de los tests:** `cdCoreDefinition` toma las definiciones de los paquetes que comparten los tests, y ya no los carga
  otra vez. Con `-race`, los tests nuevos de `pkg/validator` agregan unos 4 s a los que cargan la base, en vez de unos 45 s.

## 12. Recarga y retención (29-12-2026)

#255 pide medir la retención «tras dos recargas y GC» y probar la recarga con validaciones en curso; T6 y T8 no lo cubrían.
`pkg/validator/reload_test.go` lo comprueba con un perfil y un CodeSystem de igual URL y versión, y reglas y códigos
distintos en cada generación.

- **Recargar es crear otro `Validator`.** Tras dos recargas y GC no quedan el validador, los registros, el perfil ni su
  snapshot de los anteriores (R4, R4B y R5), y cada uno aplica sus reglas. En R4, con validadores que cargan todo, el heap
  de cada generación no supera al de la primera en más de 2 MiB (test que `-short` salta).
- **`Registry().LoadFromPackages` en un validador en uso agrega y no reemplaza:** solo StructureDefinitions, y ninguna se quita.
  Entre dos con la misma URL y versión, escritas para la misma versión de FHIR, se usa la primera; sin versión en el
  canonical, antes la de quien la publica que una copia. Se documenta en `Registry` y en la guía de configuración; no se
  cambia.
- **Memoria,** una sola medición con validadores que cargan todo (sin la base compartida de los tests), después de GC: 101,6
  MiB en R4, 118,7 en R4B y 131,3 en R5, iguales en las tres generaciones; cerca de 1 MiB al soltar la última.
- **Mutaciones:** 12 de 12 detectadas (validador, registro, registro terminológico o snapshot retenidos, caché global por
  definición, gana la última cargada, con versión y sin ella, se guarda la primera en vez de la nueva, carga sin candado con
  `-race`, perfiles globales por URL, y el registro terminológico de la primera generación reutilizado, con la carga de lo
  nuevo y sin ella), con un control sin mutar.
- **Code review (Codex), ronda 1:** 5 medios y 3 bajos. Aceptados: los textos decían de más (la primera no gana siempre, la
  terminología no se carga, la memoria se puede liberar, no se libera); faltaban el registro terminológico, el canonical sin
  versión, crear el validador con validaciones en curso, los errores `fatal` y terminar las goroutines si falla una carga.
  Rechazados: exigir que una carga coincida con una validación (`-race` detecta la falta de candado sin eso: mutación) y el
  idioma del comentario de `Registry` (es documentación pública, en inglés como su bloque).
- **Ronda 2:** 2 medios y 2 bajos, aceptados: un registro o un snapshot retenidos no se detectaban, la cuenta de definiciones
  no decía cuáles, y dos generaciones tenían la misma regla.
- **Ronda 3, la última:** no convergió, con 1 medio y 2 bajos, todos del test y de este texto. Corregidos con autorización de
  Roberto y sin otra ronda: no se detectaba un validador nuevo que reutilizara el registro terminológico anterior (ahora cada
  generación tiene su CodeSystem), el plan decía que el heap no crece y el test tolera 2 MiB, y el test suponía un orden que
  `GetProfilesByPackage` no promete.
