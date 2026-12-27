# Auditoría técnica de GoFHIR Validator v2

**27 de diciembre de 2026 · [gofhir/validator en 69ccb0e](https://github.com/gofhir/validator/tree/69ccb0e784e47a561f74eaf41558edb723d01173)** · Rama main, posterior a la entrada 2.3.0 del changelog. Go 1.25.0, FHIRPath 1.16.6 y UCUM v4.3.4. Revisión estática dirigida, ejecución de pruebas, casos diferenciales y perfiles de rendimiento. El inventario cubre todos los paquetes del módulo principal. No se hizo una revisión manual línea por línea de los 362 archivos Go ni una certificación FHIR.

## 1. Dictamen

**Mantener v2 y refactorizar por etapas.** El principal riesgo al integrar el motor en un servidor es aceptar un recurso sin haber ejecutado todas las reglas requeridas por el contrato. El motor ya tiene árboles de definiciones, snapshots diferidos, un registro versionado, índices por instancia y caché de expresiones. Una reescritura perdería comportamiento documentado y demoraría la corrección de problemas reproducibles.

Para un servidor Go usaría una instancia precargada por conjunto de paquetes y política. En CI mantendría HL7 Java como referencia diferencial con versiones fijadas y una lista revisada de divergencias. Hasta cerrar los casos críticos, una integración que exija un perfil debe verificar que este se cargó, se resolvió en su versión y se aplicó. Un resultado sin errores por sí solo es insuficiente. Para una Conectatón o validación externa publicaría la matriz de cobertura por guía y release.

## 2. Hallazgos demostrados

Los códigos de prioridad expresan mi propuesta para este proyecto. P0 bloquea el uso como control único de aceptación, P1 debe preceder a una nueva promesa de compatibilidad y P2 requiere evidencia antes de invertir.

| Prioridad | Evidencia y efecto | Corrección y prueba de aceptación |
|---|---|---|
| P0 · fecha | Patient.birthDate acepta 2021-02-29, 1900-02-29 y 2024-04-31 en 4.0.1, 4.3.0 y 5.0.0. El 13 como mes sí falla. Java R4 rechaza 2021-02-29. | En `pkg/primitive/primitive.go:615` el formato se decide por regex. Añadir validación calendárica posterior al formato en el punto común. Mantener año y año-mes parciales, 2000 y 2020 bisiestos. Probar dateTime e instant por separado, incluidos zona horaria y segundos intercalares. |
| P0 · modo estricto | Con `ValidateWithCanonicalProfile` sobre una versión ausente, tanto con strict como sin él, hubo 0 errores, 2 avisos y se validó Patient base. Lo mismo con IG ausente. La CLI con `-strict` y perfil desconocido en meta terminó en 0. | `pkg/validator/validator.go:129,760,1418` y `cmd/gofhir-validator/main.go:303,432`. Cumplir el contrato de escalamiento al finalizar todas las salidas con resultado. Probar biblioteca, CLI, JSON y código de retorno. Publicar el cambio, porque dom-6 por sí solo también pasaría a error. |
| P0 si el perfil es obligatorio | Una advertencia por perfil ausente conserva la validación base. En `New` los paquetes adicionales ilegibles y en `dependencies.go` dependencias ausentes pueden producir solo logs y continuar. | Separar la política de perfil requerido de la severidad global. Distinguir solicitado por consumidor, declarado en meta y deducido. Ofrecer informe de carga y opción de arranque con requisitos obligatorios. Un fallo de infraestructura debe distinguirse de un recurso inválido. |
| P1 · selección implícita | El ejemplo de `BenchmarkValidateObservation` con LOINC 29463-7 pasa en Go con un aviso. HL7 aplica bodyweight y detecta ausencia de category y VSCat. En Go con ese perfil explícito aparecen los dos errores. | Añadir selección documentada por versión, sistema y código para signos vitales con controles negativos. Separar la política de resolución de Patient/example, que también difiere en Java. Probar con y sin meta.profile y con la categoría corregida. |
| P1 · duplicación | Pasar bodyweight dos veces produce 4 errores y 20 fases frente a 2 y 10. | Deduplicar definiciones efectivamente resueltas antes del bucle, guardando procedencia y orden. Conservar versiones distintas. `dropReported` preserva cardinalidades de perfiles distintos intencionalmente. No arreglarlo filtrando textos al final. |
| P1 · delete | En R4, `ValidateModeDelete` acepta id null, cadena vacía, número, objeto y booleano, sin issues ni fases. El modo documenta validación mínima. | En `validateMode:1268` comprobar cadena no vacía y formato id según versión. Acordar qué debe comprobar el servidor sobre existencia y referencias. La biblioteca por sí sola carece del estado para eso. |
| P1 · telemetría | En el caso de 100 claves desconocidas la mediana externa fue 2,125 ms y Stats.Duration 1,857 ms. El tiempo se captura antes de ubicar y reescribir. PhasesRun avanza incluso si se salta binding. | Medir duración hasta la devolución, definir fases ejecutadas y omitidas, registrar todos los perfiles efectivos. Medianas separadas, la diferencia no aísla exclusivamente el costo de ubicación. |

**Caso mínimo reproducible** para cubrir el defecto de calendario en la suite de regresión.

```json
{"resourceType":"Patient","birthDate":"2021-02-29"}
```

La [especificación R4 de tipos](https://hl7.org/fhir/R4/datatypes.html#date) exige fechas válidas. Para los [signos vitales R4](https://hl7.org/fhir/R4/observation-vitalsigns.html) la selección por 29463-7 importa aun sin meta.profile. Un error de categoría y el de su slice describen requisitos relacionados, no dos defectos clínicos independientes.

## 3. Arquitectura actual

1. **Construcción.** `pkg/specs` incorpora paquetes por versión, `loader` lee archivos y manifiestos, `validator.New` integra paquetes y dependencias, construye registro, terminología y validadores. R4B trae solo el core embebido, R4 y R5 incluyen también THO y extensiones. Una misma configuración no garantiza la misma cobertura terminológica en las tres versiones.
2. **Entrada.** `readResource` decodifica a map[string]any. `internal/jsonsource` conserva información de claves duplicadas y codificación. `structural.Normalize` adapta la entrada, `internal/exactjson` permite recuperar números exactos bajo demanda. Mantendría el vínculo entre ruta original, valor normalizado y ubicación. Un cambio de parser exige equivalencia en los tres.
3. **Definiciones.** `registry` distingue canonical y versión, genera snapshots si faltan y construye ElementTree según ElementDefinition.id. La jerarquía de slices no puede deducirse solo de path. `EnsureSnapshot` tiene vía rápida para snapshots listos y serializa la generación pendiente con snapshotGen. Precalentar perfiles obligatorios antes de habilitar tráfico. Verificar espera de mutex antes de cambiar esa exclusión.
4. **Sesión.** `Validate:651` construye posiciones, contención, descubrimientos, alcance, referencias y perfiles. Se encadenan valores de context.Context. Hay 34 coincidencias de context.WithValue en el árbol de producción revisado. Es una señal de dependencias implícitas, no una medición de costo. Extraería una sesión privada tipada primero para estado de raíz, perfiles, diagnóstico y finalización. Mantendría cancelación, deadlines y los adaptadores existentes de alcance.
5. **Reglas.** `validateAgainstProfile:1057` coordina estructura, cardinalidad, primitivos, extensiones, constraints, slicing, referencias, bindings, UCUM y reglas de tipo. Binding necesita la selección del slice. Los alcances de Bundle, contained y extensiones cambian el significado de %resource y %rootResource. No paralelizar indiscriminadamente las fases. `internal/fhirpathcache` requiere acceso de una goroutine por colección.
6. **Salida.** `pkg/issue`, `location.FindAll`, colapso de severidades y remapeo de rutas. Ya existe búsqueda agrupada de ubicaciones. El coste debe exponerse en la medición total. Mantener un orden determinista y el MessageID además de severity, code, expresión, línea y columna.

### Dónde dividir y qué conservar

| Área | Diagnóstico | Cambio incremental |
|---|---|---|
| pkg/validator | 27 dependencias locales directas, archivo principal de 1.520 líneas. Es la fachada adecuada, pero mezcla API, construcción, selección y ejecución. | Separar en options.go, build.go, profiles.go, session.go, phases.go y finalize.go en el mismo paquete. Mantener firmas. Tener una prueba diferencial de salida por extracción. |
| pkg/registry | 19 consumidores internos directos. Une identidad, snapshots, metamodelo, árboles, resolución y modelo FHIRPath. | Mantener el metamodelo. Introducir interfaces pequeñas donde se usan y limitar cambios de firma. Dividir snapshot.go por responsabilidad solo con tests de merge, choice y reslicing. |
| pkg/constraint y walker | tree.go y constraint.go implementan lógica sensible al foco. Varios módulos hacen recorridos. | Medir visitas por nodo y fase usando walkprobe. Compartir primero datos derivados inmutables. Conservar reglas que cambian de ámbito y el orden de emisión. |
| pkg/terminology y binding | Provider y Authority tienen semánticas distintas. La caché de pertenencia incluye versión y se vacía en bloque a 65.536 respuestas. | Mantener la separación. Medir aciertos, vaciados, latencia y resultados indeterminados con alta cardinalidad. Evaluar reemplazo por segmentos solo ante picos observados. |
| pkg/slicing, slicematch, fixedpattern, jsoncompare | Separación útil entre elección de slice, matching y comparación. | Conservar límites. Probar que la misma definición gobierne cardinalidad, pattern, constraint y binding después de seleccionar el slice. |
| pkg/loader, specs, logger | Configuración y registros expuestos, logs globales. Config() devuelve el puntero vivo. | Snapshot de diagnóstico de solo lectura, copia profunda de slices cuando proceda, logger por instancia y manifiesto de paquetes. Reemplazo atómico de instancia completa al cambiar una guía. |
| cmd, scripts, internal/tools | La CLI reutiliza la biblioteca. hl7diff y corpusrun ya resuelven buena parte del trabajo diferencial. | Conservar. Reusar hl7diff run y diff para comparar errores. same prueba estabilidad respecto de Go. Agregar control independiente de avisos y de perfiles aplicados. |
| docs, testdata, CI | 8 ADR, planes extensos y 7.580 archivos en docs/plans/evidence, unos 96 MiB en disco. Suite organizada por hitos. | Conservar ADR y evidencia de decisión mínima. Para nuevos datos pesados usar artefactos versionados con manifiesto, hash y retención explícita. No reescribir historial. Añadir índice por capacidad FHIR y versión sobre los hitos. |

El changelog de 2.3.0 advierte de cuatro cambios de API pública que pueden romper compilación. Mantendría import paths de v2 y publicaría qué paquetes tienen soporte estable. Comprobar diferencias de API en CI. Reservar el traslado de paquetes públicos a internal para una versión mayor. En README comprobar err antes de result.HasErrors(), porque hay retornos nil con error operativo.

## 4. Comparación con otros motores

| Implementación | Qué hace y qué conviene adoptar | Límite de esta comparación |
|---|---|---|
| [HL7 Java 6.9.12](https://github.com/hapifhir/org.hl7.fhir.core/releases/tag/6.9.12) | ValidationEngine prepara el entorno e InstanceValidator valida. Referencia para políticas implícitas, mensajes y pruebas de interoperabilidad. Fijar versión por línea base. | Ejecutado localmente para R4, sin servidor TX. Las políticas de referencias y perfiles cambian el trabajo realizado. |
| [HAPI FHIR](https://hapifhir.io/hapi-fhir/docs/validation/validation_support_modules.html) | Su [ValidatorWrapper](https://github.com/hapifhir/hapi-fhir/blob/master/hapi-fhir-validation/src/main/java/org/hl7/fhir/common/hapi/validation/validator/ValidatorWrapper.java) construye org.hl7.fhir.validation.instance.InstanceValidator. IValidationSupport y su cadena separan resolución, terminología y fuentes. Adoptar precedencia explícita, trazabilidad y política de caché por fuente. | Comparación arquitectónica. HAPI y HL7 comparten núcleo, así que sus dictámenes no son dos referencias independientes. No medí el servidor HAPI. |
| [Firely .NET](https://docs.fire.ly/projects/Firely-NET-SDK/en/latest/validation/profile-validation-internals.html) | Compila StructureDefinitions en esquemas y ejecuta aserciones. Separa [resolvedor y servicios](https://docs.fire.ly/projects/Firely-NET-SDK/en/latest/validation/profile-validation.html). Útil como segundo motor independiente y como inspiración para planes inmutables. | Comparación documental. Las interfaces de bajo nivel se describen como experimentales. No medí .NET. |
| GoFHIR | Despliegue embebido, dependencias directas acotadas, paquetes locales y puertos para terminología y resolución de perfiles. Suficiente para optimización incremental por perfil. | Alcance medido JSON. Falta auditoría sistemática de paridad para cada release, guía y política. |

### Medición directa Go frente a Java

Linux amd64 virtualizado, AMD EPYC 9V45, Go 1.25.0 con GOMAXPROCS=4 y Java 21 con ActiveProcessorCount=4 y Xmx2g. Un flujo secuencial, datos sintéticos ya leídos en memoria. R4 4.0.1, THO 7.0.1 y extensiones 5.2.0, Java también usa xver-extensions 0.1.0. Sin consultas a un servicio externo de terminología. Java permite URL de ejemplo en el ensayo principal para no convertir el identificador sintético en un error.

En cada proceso se reutiliza el validador. Tres rondas con distinto orden de casos, 250 llamadas de calentamiento y 500 medidas por caso y ronda. Mediana de los percentiles de cada ronda, obtenidos ordenando y tomando el índice entero n×p. Cada lado parte de los mismos bytes, Go devuelve issue.Result y Java una lista de ValidationMessage mediante InstanceValidator. No se serializa OperationOutcome, no hay HTTP. La instrumentación inspecciona una salida por caso y ronda. Son observaciones exploratorias en una máquina compartida con otros trabajos, sin aislamiento de CPU, sin equivalencia exhaustiva de diagnósticos ni control de compilación JIT.

| Entrada | Go p50 | Go p95 | Java p50 | Java p95 | Dictamen observado |
|---|---:|---:|---:|---:|---|
| Patient mínimo | 0,029 ms | 0,043 ms | 0,075 ms | 0,132 ms | Ambos avisan dom-6 |
| Patient con datos del benchmark | 0,153 ms | 0,269 ms | 3,336 ms | 12,446 ms | Ambos avisan dom-6 |
| Patient con 2020-02-29 | 0,037 ms | 0,074 ms | 0,424 ms | 0,885 ms | Ambos aceptan la fecha |
| Dos variantes deceased[x] | 0,043 ms | 0,088 ms | 0,306 ms | 2,227 ms | Ambos rechazan, mensaje distinto |

La diferencia a favor de Go en esos casos es relevante para una biblioteca embebida. La p50 de Patient mínimo en Java varió de 0,067 a 0,208 ms según la ronda. Los p95 altos requieren repetición en hardware dedicado antes de fijar un SLO. En particular, no extrapolar un multiplicador global a Bundles, IG nacionales ni producción. El tiempo interno de construcción mediano fue 2,754 s en Go y 6,853 s en Java hasta prepare, sin el arranque del proceso ni la creación posterior de InstanceValidator. El ensayo auxiliar con ValidationEngine.validate, API marcada obsoleta, usa otra salida y configuración. Se excluye de la tabla.

El caso de fecha imposible y la Observation de peso quedan fuera de la tabla por diferencia de reglas. En el caso auxiliar de primitivo con extensión y sin valor, Go dio dom-6 y el InstanceValidator directo no emitió mensajes. Ambos quedaron sin errores. El caso con 100 campos desconocidos produjo 101 mensajes por lado, sin comparar texto por texto. No se deduce un porcentaje de conformidad a partir de esta muestra.

### Benchmarks nativos de Go

Medianas de tres rondas por columna, una CPU lógica en el runtime, con `-benchmem`. Tiempo objetivo 350 ms en base y 500 ms con guía. Son medias por operación de testing.B, distintas de los percentiles de llamadas individuales. B/op representa bytes asignados a lo largo de cada operación, no memoria retenida.

| Escenario | ms/op | B/op | Asignaciones/op |
|---|---:|---:|---:|
| Patient mínimo | 0,050 | 19.844 | 245 |
| Patient con datos | 0,221 | 89.587 | 1.761 |
| Observation base | 0,256 | 76.156 | 1.358 |
| Patient US Core 6.1.0 | 0,935 | 411.699 | 6.714 |
| Presión arterial US Core | 0,565 | 276.633 | 4.474 |
| Extensiones complejas con la guía cargada | 3,939 | 1.852.769 | 28.003 |
| Bundle de 25 Patient, TX local | 9,773 | 3.116.061 | 61.804 |
| Mismo Bundle, Authority positiva simulada | 8,214 | 3.006.704 | 58.686 |
| Authority sin resolución, simulada | 8,569 | 3.712.623 | 75.721 |
| Ejemplos R4, vuelta medida completa de 4.778 | 1,007 | 337.630 | 5.890 |

Las entradas US Core y base son distintas. Sus tiempos no aíslan el costo de un perfil. Las autoridades simuladas responden en proceso y producen diagnósticos diferentes. El Bundle local osciló entre 8,97 y 18,07 ms/op. No elegiría un proveedor de terminología basándome en esas diferencias. El benchmark de heap vivo informó 108,8 MiB adicionales retenidos tras GC, con unos 441 MB acumulados de asignaciones durante la construcción. No representa RSS, pico del contenedor ni consumo con varias guías.

**Concurrencia.** BenchmarkValidateParallel usa un Patient corto con apellido. Medianas 81,2 / 35,2 / 19,4 µs por operación agregada con 1 / 2 / 4 procesadores Go, equivalentes a unos 12.310 / 28.445 / 51.541 recursos por segundo en ese bucle. Son cifras de throughput sin HTTP. La aparente mejora superior a 4× evidencia ruido de entorno. No son latencias individuales ni capacidad garantizada.

**Problema metodológico en BenchmarkValidateRotating.** En `profiled_bench_test.go:112` se ordena por longitud, se excluye el 10 % mayor y cada medición empieza en el más pequeño. A 500 ms las rondas recorrieron 2.013, 3.316 y 3.498 recursos de los 4.778. La mediana fue 0,577 ms/op. Forzar `-benchtime=4778x` produjo 1,007 ms/op y una primera pasada mediana de 4,467 s. El cambio de carga y las condiciones del host impiden atribuir toda la diferencia al orden. Recomiendo ciclos enteros, semilla fija, resultados por tamaño y una categoría separada para el 10 % más pesado, sin excluirlo de la decisión de capacidad.

**Controles de calidad.** Algunos bucles ignoran tanto resultado como error y varios usan Skipf si falla New. BenchmarkValidateHL7Example busca testdata/hl7-examples, ausente en el checkout. Antes del cronómetro verificar resultado esperado, severidades y perfil, y fallar ante error operativo o ausencia de fixture obligatorio. Para carga mixta registrar un resumen determinista de todas las salidas fuera del tramo medido. Conservar el anclaje por hash de scripts/bench-packages.txt y las rondas intercaladas de scripts/bench-compare.sh.

## 5. Perfil de CPU y asignaciones

Dos perfiles Go de 4 s objetivo con una CPU. Los perfiles incluyen preparación de tests. Para aislarla se usa como denominador el acumulado de Validate y no el total del proceso. Los costos acumulados de funciones anidadas se superponen.

| Caso | Validate CPU | constraint.Validate CPU | Fracción | Asignación de constraint sobre Validate |
|---|---:|---:|---:|---:|
| Patient con datos | 6,38 s | 2,50 s | 39,2 % | 1.356 / 2.396 MiB ≈ 56,6 % |
| Bundle local | 4,68 s | 1,95 s | 41,7 % | 846 / 1.632 MiB ≈ 51,9 % |

La ruta `pkg/constraint/constraint.go:516` crea un eval.Context por expresión y establece resource y rootResource. En Patient, NewContextForRoot y SetVariable sumaron unos 496 MiB de asignación directa muestreada. En Bundle fueron 304 MiB. El mapa de variables se crea en la primera escritura. Esto hace más prometedor ajustar cómo se guardan esas dos variables que volver a compilar expresiones, ya cacheadas junto con fallos de compilación en getCompiledExpression.

### Experimento A/B en una copia de FHIRPath 1.16.6

En una copia aislada cambié el almacenamiento de las dos variables a campos dedicados con indicadores de presencia, conservando el mapa para las demás. Un modfile alternativo enlazó la copia. No se tocó el módulo instalado ni el repositorio. Pasaron las pruebas cortas de pkg/validator, pkg/constraint y fhirpath/eval con el cambio. No se certificó equivalencia completa.

| Escenario | B/op original → ensayo | Asignaciones/op | Tiempo mediano original → ensayo |
|---|---:|---:|---:|
| Patient con datos | 89.131 → 80.059 | 1.759 → 1.705 | 192,3 → 210,8 µs |
| Observation | 75.875 → 68.147 | 1.357 → 1.311 | 157,4 → 182,3 µs |

Secuencia A-B-B-A, tres mediciones de 3.000 operaciones por bloque, seis por variante y caso. En una corrida previa de cinco rondas por tiempo también bajó B/op, incluso en Bundle de 3.172.770 a 2.916.436, con mediana de tiempo de 10,96 a 12,25 ms. **No incorporar el parche.** El ahorro de asignaciones es consistente y el aumento de tiempo observado es desfavorable, con intervalos de muestras que se solapan. El aumento del tamaño de Context y sus copias es una hipótesis a comprobar. Probar un entorno de variables inmutable por ámbito, referenciado desde el contexto de evaluación, frente al enfoque actual. No compartir estado de defineVariable(), reloj, foco, deadline ni resolvers mutables entre validaciones.

## 6. Estrategia de implementación

### Primera entrega · corregir la aceptación

- Incorporar los casos de probes.go como pruebas que fallen antes del arreglo. Cubrir librería, CLI y consumidor de $validate. Mantener identificadores estables de diagnóstico, fechas parciales, perfil desconocido por origen, dos versiones reales de una misma URL y DELETE con id incorrecto.
- Inicializar el servidor con manifiesto de canonical, versión, paquete y digest. Verificar snapshots de perfiles exigidos. Si la carga nueva falla, mantener la generación previa identificada y hacer visible el fallo en readiness del despliegue nuevo. Exponer diagnósticos de arranque consultables sin depender del nivel de log.
- Establecer una política explícita para el caso de varias definiciones del mismo tipo en una IG. `resolveIGProfiles` incorpora todas las coincidentes y GetProfilesByPackage recorre el registro. Elegir una guía no equivale a elegir una de varias alternativas clínicas. Para endpoints con contrato fijo exigir canonical y versión. La autoridad terminológica debe distinguir inválido de indeterminado.

### Segunda entrega · refactor acotado y trazable

- Crear una selección de perfiles por solicitud que guarde el origen, la definición efectiva, su versión, el motivo de omisión y los fallos de resolución. Orden estable, deduplicación por identidad efectiva y trazabilidad de todos los orígenes. Introducir política de perfiles implícitos y evitar activarlos por código sin comprobar el sistema.
- Separar construcción, sesión y finalización. Cada extracción puramente mecánica debe mantener la salida de `hl7diff same`. Para cambios de semántica comparar con Java y revisar diferencias nuevas, tanto falsos positivos como falsos negativos. Mantener divergencias con fixture mínimo, versión de motor, fundamento y fecha de revisión.
- Sustituir cifras aproximadas de docs/content/docs/getting-started/comparison por resultados asociados a commit, hardware, política, tamaño y corpus. Separar costo de proceso, construcción, primera validación, estado caliente y serialización. Diferenciar coste por solicitud de throughput.

### Tercera entrega · optimizaciones condicionadas a medición

1. **Plan de perfil opcional.** Extender ElementTree con referencias preparadas a restricciones compiladas, reglas y discriminadores de uso frecuente. Clave por generación del registro, release y definición versionada efectiva. Invalidar al cambiar dependencias. Evitar guardar objetos de instancia. Medir el costo adicional de memoria y primer uso. Evitar por ahora generar código Go por IG o serializar todo el registro.
2. **Recorrer menos.** Contar recorridos, consultas de hijos, conversiones JSON a colección, evaluaciones repetidas e índices por Bundle. Compartir metadatos de navegación donde el ámbito sea idéntico. Conservar cursor y contexto por perfil si afectan slicing o resolución.
3. **Precarga selectiva.** Instancia longeva por combinación de definiciones. Medir primera validación concurrente frente a precarga de los perfiles más frecuentes. Probar ráfagas de terminología con distintos sistemas y versiones, Authority lenta, cancelada o sin resolución. Incluir heap vivo después de rotar dos generaciones.
4. **Decisión experimental.** Como criterio propuesto, exigir mejora de al menos 10 % en el objetivo del cambio, sin empeorar más de 5 % el p95 en cargas críticas y sin divergencias nuevas no explicadas. Confirmar con diez o más rondas intercaladas en un runner dedicado y benchstat. Es una regla de ingeniería propuesta, no un umbral FHIR.

### Matriz de aceptación para tu servidor y Conectatón

| Familia | Casos mínimos | Resultado que se debe controlar |
|---|---|---|
| Identidad Chile | Patient con RUN, otros identificadores de la guía, sistema incorrecto, versión de perfil ausente, dígito verificador según contrato local | Perfil aplicado y ubicación exacta. La validación del dígito requiere una regla explícita. |
| Documento y transacción | Bundle document y transaction con 1, 25, 100 y 500 entradas, Composition, contained, fullUrl repetida, referencias cruzadas | Recursos alcanzados, resolución, estabilidad de ruta y costo por entrada |
| Perfiles complejos | Core CL, IPS y guías efectivamente desplegadas con versiones y hashes fijados, differential y snapshot, reslicing y extensiones anidadas | Mismos errores relevantes que la referencia o divergencia aprobada |
| Terminología | required y extensible, SNOMED CT y LOINC con autoridad controlada, versiones cruzadas, memberOf y códigos indeterminados | Diferenciar inválido, sin resolución y caída de servicio. Registrar número de llamadas y tiempo |
| Operación | Frío y caliente, 1/2/4/8 trabajadores, válidos e inválidos, cambios de guía y solicitudes canceladas | p50/p95/p99, recursos/s, B/op, allocs/op, RSS máximo, CPU, bloqueos y errores operativos |

Los escenarios chilenos son trabajo propuesto. Esta auditoría no midió una IG chilena ni terminología remota. No se ejecutaron HAPI, Firely, una carga HTTP, la suite completa sin -short, race local o toda la campaña hl7diff. El repositorio sí tiene CI con -race -short, herramientas de comparación y evidencia histórica. Conservaría esos mecanismos.

## 7. Verificación y mapa completo de paquetes

`go mod verify` y `go vet ./...` pasaron. La primera ejecución de `go test -short -cover ./...` falló en TestSlicingValidation_OpenRules por falta de hl7.fhir.r4.core#4.0.1 en disco. La CI también prepara ese recurso. Con caché FHIR temporal preparada desde los paquetes del propio proyecto, la repetición pasó, con 30 paquetes que informaron ok y otros sin pruebas propias. El segundo pase reutilizó resultados válidos de la caché de Go. Conviene que la prueba de slicing consuma una fixture autocontenida.

Cobertura local por paquete en esa ejecución, validator 93,4 %, registry 83,8 %, constraint 50,8 %, binding 22,8 % y reference 27,3 %. Esta modalidad no atribuye toda la cobertura cruzada de integración. Para evaluar brechas usar también -coverpkg con informe combinado por función, especialmente en binding, reference, UCUM y recorridos de recursos anidados.

Inventario calculado con go list en Linux y conteo físico de archivos .go por directorio, incluidos comentarios, líneas vacías y herramientas. 37 paquetes, 113 archivos Go sin sufijo de test y 249 de test, 36.315 y 56.184 líneas respectivamente. Las dos últimas columnas cuentan importaciones directas entre paquetes del módulo sin aristas de tests. El módulo Hugo de docs queda fuera de este grafo.

| Paquete | Go sin tests | Líneas de tests | Importa locales | Lo importan |
|---|---:|---:|---:|---:|
| `cmd/gofhir-validator` | 497 | 195 | 3 | 0 |
| `internal/bundleref` | 358 | 376 | 1 | 4 |
| `internal/elementvalues` | 378 | 107 | 1 | 11 |
| `internal/exactjson` | 71 | 0 | 0 | 3 |
| `internal/fhirpathcache` | 22 | 0 | 0 | 2 |
| `internal/jsonsource` | 918 | 2020 | 0 | 3 |
| `internal/objectkeys` | 39 | 68 | 0 | 3 |
| `internal/reslang` | 47 | 27 | 1 | 2 |
| `internal/scopeindex` | 342 | 462 | 2 | 4 |
| `internal/slicerecord` | 75 | 46 | 1 | 5 |
| `internal/testfhir` | 99 | 0 | 4 | 0 |
| `internal/tools/corpusrun` | 183 | 0 | 2 | 0 |
| `internal/tools/hl7diff` | 3589 | 2352 | 4 | 0 |
| `internal/versionorder` | 127 | 43 | 0 | 5 |
| `internal/walkprobe` | 34 | 0 | 0 | 1 |
| `pkg/binding` | 1486 | 291 | 7 | 1 |
| `pkg/cardinality` | 359 | 575 | 4 | 1 |
| `pkg/constraint` | 3531 | 2810 | 9 | 2 |
| `pkg/extension` | 1230 | 128 | 8 | 1 |
| `pkg/fixedpattern` | 758 | 397 | 4 | 1 |
| `pkg/issue` | 1289 | 354 | 0 | 14 |
| `pkg/jsoncompare` | 129 | 295 | 0 | 2 |
| `pkg/loader` | 1137 | 1244 | 2 | 6 |
| `pkg/location` | 349 | 418 | 0 | 2 |
| `pkg/logger` | 155 | 0 | 0 | 1 |
| `pkg/primitive` | 840 | 628 | 4 | 3 |
| `pkg/reference` | 1062 | 588 | 8 | 1 |
| `pkg/registry` | 5335 | 9131 | 3 | 19 |
| `pkg/slicematch` | 1532 | 633 | 2 | 5 |
| `pkg/slicing` | 645 | 664 | 8 | 1 |
| `pkg/specs` | 48 | 86 | 0 | 3 |
| `pkg/structural` | 2034 | 2050 | 8 | 1 |
| `pkg/terminology` | 2553 | 4095 | 2 | 5 |
| `pkg/typerules` | 292 | 230 | 5 | 1 |
| `pkg/ucumvalidator` | 179 | 0 | 4 | 1 |
| `pkg/validator` | 2811 | 25482 | 27 | 2 |
| `pkg/walker` | 520 | 271 | 2 | 10 |

## 8. Evidencia y enlaces

Esta auditoría corresponde a la campaña inicial. La [ampliación](BENCHMARK.md) incorpora HAPI y Firely, datos sintéticos y herramientas reproducibles. Las conclusiones de rendimiento de ambas campañas se interpretan por separado. Los informes de CPU y asignación se tomaron antes de modificar la copia de FHIRPath.

- [Fachada y fases del commit revisado](https://github.com/gofhir/validator/blob/69ccb0e784e47a561f74eaf41558edb723d01173/pkg/validator/validator.go#L651)
- [Ejecución de constraints](https://github.com/gofhir/validator/blob/69ccb0e784e47a561f74eaf41558edb723d01173/pkg/constraint/constraint.go#L516)
- [Benchmark de corpus y US Core](https://github.com/gofhir/validator/blob/69ccb0e784e47a561f74eaf41558edb723d01173/pkg/validator/profiled_bench_test.go#L94)
- [Comparador diferencial existente](https://github.com/gofhir/validator/tree/69ccb0e784e47a561f74eaf41558edb723d01173/internal/tools/hl7diff)
- [HAPI Instance Validator](https://hapifhir.io/hapi-fhir/docs/validation/instance_validator.html) y [validación en FHIR R4](https://hl7.org/fhir/R4/validation.html).
