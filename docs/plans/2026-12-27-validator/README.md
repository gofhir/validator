# Roadmap de Validator v2

Revisión 2 del 27 de diciembre de 2026. [Auditoría original](AUDITORIA.md) · [Comparativa ampliada](BENCHMARK.md) · [Decisión propuesta sobre precompilación](PRECOMPILACION.md). Base reproducible [69ccb0e](https://github.com/gofhir/validator/tree/69ccb0e784e47a561f74eaf41558edb723d01173).

## Cómo ejecutar el roadmap

Las ocho fases y las cuatro subtareas de 05 son entregas verificables. Cada responsable debe poder tomar un issue, dividirlo en PR pequeños y cerrar con resultados. Las correcciones de aceptación confirmadas pueden avanzar mientras se instrumenta la línea base. La matriz de integración empieza durante 01 y 03. No hay que esperar al prototipo de optimización para comprobar la conformidad.

| Fase | Alcance | Dependencia | Condición de salida |
|---|---|---|---|
| 00 | Medición y conformidad | Ninguna | Resultados reproducibles y corpus controlado |
| 01 | Aislamiento de índices y contratos de aceptación | Línea base disponible por caso | Defectos reproducidos y corregidos |
| 02 | Fachada pública | 01 | API y diagnósticos estables |
| 03 | Sesión y perfiles | 01–02 | Identidad, procedencia y orden verificables |
| 04 | Evaluación FHIRPath | 00 y 03 | Adopción o descarte medido |
| 05 | Seguimiento | 01, 03 y decisión 04 | Decisión de 05D registrada |
| 05A | Diseño privado | 01, 03 y decisión 04 | Presupuesto y contrato |
| 05B | Experimento | 05A | Comparación reproducible |
| 05C | Paridad y concurrencia | 05B | Evidencia funcional y de memoria |
| 05D | Decisión | 05C | Adoptar o descartar |
| 06 | Recorridos y cachés | 03, 04 y 05D | Escalado y límites medidos |
| 07 | Interoperabilidad | Inicia con 01 y 03 | Matriz publicada y divergencias revisadas |

## Reglas de revisión

- Una optimización sin beneficio puede cerrar como descartada con evidencia. No se promueve automáticamente por reducir bytes asignados.
- Un cambio de reglas debe citar especificación, release, caso mínimo y diagnóstico esperado. La divergencia con otro motor se investiga antes de cambiar una regla.
- Los issues previos mantienen su propio ciclo. Confirmar su estado y aplicabilidad al commit candidato. Las referencias en esta propuesta evitan volver a crear el mismo defecto.
- El PR documental no cierra fases de implementación. Conservar matriz de evidencia por commit sin incluir datos sensibles ni ejecutables de terceros.

## Decisión de arquitectura

La preparación será interna y selectiva. El aislamiento de índices es una corrección P0 independiente de los resultados de rendimiento. El control con dos versiones de Patient pasó en el laboratorio. El caso extremo con cambio de tipo base falló. En US Core Patient, adelantar FHIRPath redujo la primera llamada de 1,306 a 0,872 ms, con 1,299 ms de mediana total incluyendo la preparación. No se justifica otro motor. La auditoría original es histórica y esta revisión prevalece para ejecución.

## [00] Fijar la línea base de conformidad y rendimiento de Validator v2

### Objetivo

Hacer reproducible la auditoría de `69ccb0e784e47a561f74eaf41558edb723d01173` antes de evaluar cambios. Fase inicial, sin dependencias. Prioridad alta. Incluye `pkg/validator/*bench*`, `scripts` e `internal/tools/hl7diff`.

### Criterios de aceptación

- [ ] Registrar SHA, versión Go, hardware, GOMAXPROCS, hashes de paquetes y fixtures, política de terminología, comando, calentamiento y muestras. Preparar el core R4 desde una caché aislada y demostrar que los tests corren desde una instalación limpia.
- [ ] Verificar errores operativos, perfil y severidades esperadas antes de medir. Fallar si falta un fixture obligatorio. Separar pruebas opcionales.
- [ ] Corregir el sesgo de BenchmarkValidateRotating. Medir vueltas completas, con semilla fija, y medir aparte el decil de mayor tamaño. Informar recursos efectivamente procesados.
- [ ] Registrar tres rondas como mínimo para Go, HL7 Java, HAPI y Firely sobre los mismos JSON R4, con resultados por caso. Separar arranque, primera llamada, p50/p95/p99 calientes y throughput. Publicar B/op y allocs/op de Go y distinguir RSS de heap.
- [ ] Conservar línea base de diagnósticos, incluida divergencia de IssueType de #202, y demostrar que un cambio deliberado en una copia de los resultados se detecta.

### Cierre

Adjuntar al PR comandos, datos crudos, versiones, comparación y limitaciones. No bloquear la corrección de un defecto de aceptación confirmado por falta de un runtime externo. No cambiar semántica en esta fase.

## [01] Aislar cachés por definición y corregir fechas, modo estricto, perfiles obligatorios y DELETE

### Objetivo

Primero corregir los índices de pkg/structural y pkg/primitive. En 69ccb0e, una prueba sintética extrema con un canonical y dos versiones de distinto tipo base dio cuatro campos espurios en un orden y dos en el inverso. En e8d4966 ambas cachés aún consultan sd.URL. Reproducir en la revisión candidata. El alcance es distinto de la caché terminológica de #220 y #247.

El recurso con birthDate 2021-02-29 pasa en las tres versiones. En R4, -strict devolvió 0 ante un perfil desconocido y DELETE aceptó id null. Trabajar en pkg/primitive, pkg/validator y cmd/gofhir-validator. Dividir en PR pequeños por contrato.

**Prioridad** P0  
**Dependencias** 00 como referencia. Los defectos reproducibles pueden corregirse inmediatamente.

### Criterios de aceptación

- [ ] Añadir regresión antes del cambio con A→B, B→A y alternancia. Incluir mismo tipo con snapshots distintos, el caso extremo Patient/Observation y mes 13 en las dos fases. Comparar cada versión con un validador aislado, incluyendo rutas, severidad y diagnóstico.
- [ ] Aislar por definición efectiva y árbol dentro de su release y generación. Cubrir versión ausente, dos registros y recarga con igual URL y versión. Demostrar invalidación y liberación sin fijar como contrato la clave experimental por punteros.
- [ ] Ejecutar go test -race en structural, primitive y validator con validación concurrente y recarga soportada. Medir retención tras dos recargas y GC. Conservar New, Validate y opciones. Esta corrección es independiente de 05.
- [ ] Rechazar 1900-02-29, 2021-02-29 y 2024-04-31 en R4, R4B y R5. Aceptar 2000-02-29, 2020-02-29, 2021 y 2021-02. Cubrir dateTime e instant según cada release, sin perder precisión parcial permitida.
- [ ] Verificar WithStrictMode y -strict en biblioteca, texto, JSON y código de salida, incluido dom-6. Preservar el comportamiento por defecto y documentar el efecto sobre consumidores.
- [ ] Separar un perfil obligatorio de una mera declaración en meta. Cuando se exige un canonical inexistente, versión incorrecta, snapshot no utilizable o IG obligatoria incompleta, impedir éxito silencioso contra el perfil base y diferenciar fallo operativo de dato inválido.
- [ ] Probar DELETE con id ausente, null, vacío, booleano, objeto, número, longitud inválida y cadena válida. Coordinar #214 para la sintaxis sin duplicar su alcance.
- [ ] Adjuntar los casos antes y después y una comparación R4 con HL7. Revisar impacto sobre #199 y #208.

### Cierre

Adjuntar al PR el SHA base y candidato, comandos, resultados, limitaciones y evidencia de regresión. Vincular los issues previos pertinentes sin cerrarlos automáticamente.

## [02] Dividir la fachada del validador conservando la API v2

### Objetivo

pkg/validator/validator.go agrupa construcción, configuración, resolución, ejecución y resultados. Extraer responsabilidades en archivos del mismo paquete y reducir dependencias implícitas sin reorganizar imports públicos.

**Prioridad** P1  
**Dependencias** 00 y 01

### Criterios de aceptación

- [ ] Aislar opciones, construcción, ejecución de fases y finalización en cambios revisables. Mantener el orden de evaluación y la dependencia de binding con slicing.
- [ ] Comparar API exportada contra la base, compilar un consumidor externo y preservar los import paths de v2. No mover paquetes públicos a internal.
- [ ] Verificar con hl7diff same y comparador complementario de severidad, MessageID, expresión, ubicación y orden que no cambien salidas. Separar cambios funcionales en otro PR.
- [ ] Asegurar que la configuración publicada para inspección no permita alterar accidentalmente datos compartidos. Añadir una vista de solo lectura compatible o documentar y probar el contrato de acceso existente.
- [ ] Ejecutar go test -race -short ./... con caché preparada y go vet ./...; adjuntar el resultado antes de cerrar.

### Cierre

Adjuntar al PR el SHA base y candidato, comandos, resultados, limitaciones y evidencia de regresión. Vincular los issues previos pertinentes sin cerrarlos automáticamente.

## [03] Aislar la sesión y resolver perfiles por identidad y procedencia

### Objetivo

Dos solicitudes idénticas de bodyweight provocaron 20 fases y cuatro errores. Una sola produjo diez fases y dos errores. En la Observation 29463-7 sin meta, HL7 activa bodyweight. Intervenir en pkg/validator, registry, walker y scopeindex.

**Prioridad** P1  
**Dependencias** 01 y 02

### Criterios de aceptación

- [ ] Mantener en una sesión privada el estado por llamada, trazabilidad, deadlines y cancelación. Validar raíz, Bundle, contained, extensiones y concurrencia sin compartir estado mutable.
- [ ] Reutilizar el aislamiento probado en 01. Registrar perfiles pedidos, declarados, implícitos y aplicados con canonical, versión y procedencia. Deduplicar tras resolver identidad, conservar versiones distintas y el orden. Probar las combinaciones de opciones, meta e IG.
- [ ] Comprobar que una IG con perfiles alternativos no obliga accidentalmente a cumplir todos. Documentar la semántica de selección y de ausencia de coincidencias.
- [ ] Probar signos vitales R4 con bodyweight explícito e implícito, otro sistema con el mismo código, categoría válida y ausente. Basar las reglas en definiciones o política versionada trazable al estándar. Separar referencia no resuelta de la categoría.
- [ ] Contabilizar tiempo hasta terminar ubicación y remapeo y reportar fases efectivas y omitidas. Mantener compatibilidad y medir el costo de instrumentación.

### Cierre

Adjuntar al PR el SHA base y candidato, comandos, resultados, limitaciones y evidencia de regresión. Vincular los issues previos pertinentes sin cerrarlos automáticamente.

## [04] Reducir el costo de las restricciones FHIRPath con paridad verificable

### Objetivo

constraint.Validate concentró cerca del 40 % de la CPU de Validate en dos casos. El prototipo de campos dedicados para resource y rootResource ahorró bytes pero empeoró medianas. No incorporarlo sin nueva evidencia.

**Prioridad** P1  
**Dependencias** 00 y 03

### Criterios de aceptación

- [ ] Repetir pprof para Patient, Observation, Bundle y un perfil con extensiones. Separar compilación, evaluación, creación de contexto, navegación y conversiones.
- [ ] Comparar al menos una alternativa con la caché actual, conservando %resource, %rootResource, %context, defineVariable(), modelo, reloj, cancelación y límites. Evitar reutilizar estado mutable entre solicitudes.
- [ ] Probar resolve(), memberOf(), slicing y primitivas con extensiones, coordinando #205 y #199. Adjuntar revisión del contrato con gofhir/fhirpath si se propone allí un cambio.
- [ ] Realizar diez rondas intercaladas en runner dedicado y analizar con benchstat. Exigir mejora mediana de al menos 10 % en la métrica objetivo predefinida, p95 crítico sin regresión mayor a 5 % y cero diferencias nuevas sin explicar.
- [ ] Cerrar con evidencia de adopción o descarte. Si no supera los umbrales, conservar el código base y publicar los resultados negativos.

### Cierre

Adjuntar al PR el SHA base y candidato, comandos, resultados, limitaciones y evidencia de regresión. Vincular los issues previos pertinentes sin cerrarlos automáticamente.

## [05] Coordinar la preparación selectiva de perfiles en Validator v2

### Objetivo

Seguimiento de 05A → 05B → 05C → 05D. La decisión puede ser descartar. Mantener un único motor y una única semántica de validación. Diferir compilador general y serialización.

**Prioridad** P2  
**Dependencias** 01, 03 y decisión de 04 para iniciar 05A

### Criterios de aceptación

- [ ] 05A documenta el contrato interno y el presupuesto.
- [ ] 05B aporta un experimento aislado y reversible.
- [ ] 05C publica paridad, concurrencia y límites.
- [ ] 05D registra la decisión y habilita 06 incluso si se descarta.

### Cierre

Adjuntar SHA, comandos, resultados, limitaciones y enlaces a la evidencia. Conservar compatibilidad de la API v2.

## [05A] Diseñar metadatos privados y su ciclo de vida

### Objetivo

Documentar una decisión de arquitectura sobre un costo repetido medido. Reutilizar ElementTree, snapshots e índices existentes.

**Prioridad** P2  
**Dependencias** 01, 03 y decisión de 04

### Criterios de aceptación

- [ ] Delimitar qué se prepara y qué permanece por solicitud, incluyendo foco FHIRPath, referencias, terminología, elección de slices y políticas.
- [ ] Definir identidad por release, definición efectiva, dependencias y generación usando 01. Especificar invalidación, fallos y concurrencia.
- [ ] Mantener New, Validate y opciones sin ValidateCompiled ni reglas duplicadas. Definir reversión.
- [ ] Fijar corpus, indicador primario, umbrales de memoria y tiempo para quedar listo antes de medir.

### Cierre

Adjuntar SHA, comandos, resultados, limitaciones y enlaces a la evidencia. Conservar compatibilidad de la API v2.

## [05B] Comparar preparación bajo demanda y precarga selectiva

### Objetivo

Instrumentar una sola tarea sobre el pipeline actual. La precarga de FHIRPath redujo la primera llamada en cuatro casos, sin beneficio sostenido uniforme. Evitar asumir que omitir 266 análisis de rutas por recurso mejora el tiempo.

**Prioridad** P2  
**Dependencias** 05A

### Criterios de aceptación

- [ ] Comparar control, demanda y precarga con igual configuración y hashes. Medir construcción, primer uso, uso caliente, solicitudes para amortizar y trabajo innecesario.
- [ ] Reutilizar compilación y evaluadores actuales. Mantener la ruta normal si falta preparación y fallar explícitamente si una regla obligatoria no puede evaluarse.
- [ ] Contar construcciones concurrentes por clave y generación. No publicar datos parciales ni conservar fallos transitorios indefinidamente.
- [ ] Entregar prototipo privado desactivable con trazas y resultados brutos.

### Cierre

Adjuntar SHA, comandos, resultados, limitaciones y enlaces a la evidencia. Conservar compatibilidad de la API v2.

## [05C] Verificar equivalencia, concurrencia y recarga

### Objetivo

Contrastar el mismo Validate con y sin preparación, incluida la regresión de 01.

**Prioridad** P2  
**Dependencias** 05B

### Criterios de aceptación

- [ ] Exigir paridad de OperationOutcome, orden, rutas, severidad, códigos y errores operativos en R4, R4B y R5. Incluir IG versionadas, Bundle, contained, perfiles derivados, extensiones, slices y recursos inválidos.
- [ ] Ejecutar -race con ocho solicitudes simultáneas en frío. Probar cancelación de una, error transitorio, reintento y recarga atómica con solicitudes en vuelo.
- [ ] Probar separación de contexto, versiones y terminología. Medir heap retenido tras dos recargas y GC.
- [ ] Registrar cualquier diferencia por regla. Bloquear adopción ante divergencia, carrera o crecimiento sin límite.

### Cierre

Adjuntar SHA, comandos, resultados, limitaciones y enlaces a la evidencia. Conservar compatibilidad de la API v2.

## [05D] Decidir adopción o descarte con benchmarks reproducibles

### Objetivo

Comparar con la mejor línea base de 04. Separar el objetivo de arranque de la capacidad sostenida. No extrapolar resultados de Firely.

**Prioridad** P2  
**Dependencias** 05C

### Criterios de aceptación

- [ ] Publicar diez rondas intercaladas en runner dedicado, benchstat, p50/p95/p99, bytes/op, asignaciones, heap, costo total y amortización.
- [ ] Para rendimiento sostenido exigir mejora mediana ≥10 % en la métrica acordada y regresión ≤5 % del p95 crítico.
- [ ] Para precarga de arranque exigir mejora del p95 de primera solicitud tras recarga real y respetar presupuestos de disponibilidad y memoria de 05A. No cambiar de objetivo después de medir.
- [ ] Exigir paridad de 05C, API compatible y reversión. Si falla, descartar y conservar evidencia negativa. Documentar decisión para 06 y 07.

### Cierre

Adjuntar SHA, comandos, resultados, limitaciones y enlaces a la evidencia. Conservar compatibilidad de la API v2.

## [06] Optimizar recorridos y cachés bajo carga concurrente

### Objetivo

Medir el costo de traversals, caché de terminología, snapshotGen y ubicaciones antes de cambiar su diseño. Mantener inmutable lo derivado de definiciones y local lo derivado del recurso.

**Prioridad** P2  
**Dependencias** 03, 04 y decisión de 05D, aunque se descarte el prototipo

### Criterios de aceptación

- [ ] Mantener como regresión el aislamiento de índices resuelto en 01. Instrumentar visitas por fase y nodo, conversiones, hit/miss y vaciados. Capturar CPU, heap, mutex y bloqueos con Bundles de 1, 25, 100 y 500 entradas.
- [ ] Medir a 1, 2, 4 y 8 trabajadores según hardware, alta cardinalidad de códigos, caché fría y caliente, Authority lenta, cancelada y sin resolución. Cubrir #249, #247 y #217.
- [ ] Verificar que versión, sistema, perfil, ámbito y política no contaminen resultados entre peticiones ni entre generaciones. Medir retención después de dos recargas y GC.
- [ ] Mantener determinismo de rutas/orden y ausencia de carreras. Usar el criterio de fase 04 para cada optimización aislada y registrar resultados negativos.

### Cierre

Adjuntar al PR el SHA base y candidato, comandos, resultados, limitaciones y evidencia de regresión. Vincular los issues previos pertinentes sin cerrarlos automáticamente.

## [07] Validar interoperabilidad por release y guías chilenas antes de promover v2

### Objetivo

Publicar matriz de cobertura por escenario. Separar errores FHIR, políticas de servidor y reglas locales. Solo usar fixtures sintéticos publicables y versiones verificadas.

**Prioridad** P1  
**Dependencias** 01 y 03 para comenzar. Incorporar decisiones de 04–06 al cierre.

### Criterios de aceptación

- [ ] Fijar versiones, hashes y dependencias de R4, R4B, R5 y las guías Core CL e IPS aplicables. Declarar versiones no soportadas y servicios externos requeridos.
- [ ] Cubrir identificadores y RUN según contrato, document/transaction, contained, referencias, slicing, extensiones, required/extensible y terminología versionada. Revisar #200, #202, #206, #207, #210, #212, #213 y #216.
- [ ] Comparar Go con HL7, HAPI y Firely en los casos compatibles. Distinguir núcleo compartido de implementaciones independientes. Registrar errores adicionales y omitidos, IssueType, ubicación, severidad y diferencias aprobadas con fundamento.
- [ ] Publicar matriz con controles positivos y negativos, cobertura real y métricas de rendimiento separadas por política. No declarar equivalencia en casos no ejecutados.
- [ ] Exigir CI, race, pruebas de integración, compatibilidad v2 y cero divergencias críticas sin resolver en alcance publicado. Documentar limitaciones y reversión al camino dinámico.

### Cierre

Adjuntar al PR el SHA base y candidato, comandos, resultados, limitaciones y evidencia de regresión. Vincular los issues previos pertinentes sin cerrarlos automáticamente.
