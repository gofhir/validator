# ¿Conviene precompilar GoFHIR Validator?

**Revisión adversarial · 27 de diciembre de 2026**  
[GoFHIR Validator v2 · 69ccb0e](https://github.com/gofhir/validator/tree/69ccb0e784e47a561f74eaf41558edb723d01173) · [Firely Validator 3.7.0 · 7afcdc8](https://github.com/FirelyTeam/firely-validator-api/tree/7afcdc866233c9f0a0b3598ad1987426b1491649)

## Decisión recomendada

**Aprobar el aislamiento de cachés y un ensayo de preparación selectiva. Diferir un compilador general de perfiles.** Mantener el módulo actual, una sola implementación de cada regla y una sola entrada de ejecución. El ensayo no justifica mantener dos validadores ni agregar un formato persistente de planes.

Cambiaría tres puntos de la propuesta inicial de fase 05.

1. Adelantar a 01 el aislamiento por identidad efectiva de las definiciones. La auditoría reproduce contaminación de índices entre versiones. Cualquier preparación global amplificaría este riesgo.
2. Cambiar el objetivo de 05 de construir un compilador a demostrar que una tarea repetida puede moverse fuera de la solicitud con beneficio medible. La precarga de FHIRPath redujo el tiempo de primera llamada en cuatro casos. El tiempo total y el rendimiento sostenido no mejoraron uniformemente.
3. Mantener la preparación como detalle privado de los componentes actuales. Extraer una librería solo si hay consumidores independientes de un artefacto con ciclo de distribución propio y se ha demostrado el beneficio de transportarlo.

## 1. Qué demuestra realmente Firely

Leí el código del commit indicado por el paquete NuGet 3.7.0 y ejecuté la librería R4. La [documentación de internals](https://docs.fire.ly/projects/Firely-NET-SDK/en/latest/validation/profile-validation-internals.html) distingue la fachada pública de las interfaces experimentales de compilación. Esa frontera es útil para v2.

| Etapa | Mecanismo de Firely y fuente | Decisión para GoFHIR |
|---|---|---|
| 1. Entrada | [Validator.cs, líneas 35–112](https://github.com/FirelyTeam/firely-validator-api/blob/7afcdc866233c9f0a0b3598ad1987426b1491649/src/Firely.Fhir.Validation.Shared/Validator.cs#L35) conserva configuración y servicios. POCO y ElementNode llegan a PocoNode. El perfil explícito o el del tipo inicia SchemaReferenceValidator. El resultado se depura y transforma antes de producir OperationOutcome. | Mantener Validate(ctx, bytes, opts...). Conservar JSON original, duplicados, forma, precisión y remapeo de ubicaciones. La conversión temprana a un modelo tipado cambia qué errores llegan al validador. |
| 2. Resolución | [StructureDefinitionToElementSchemaResolver.cs](https://github.com/FirelyTeam/firely-validator-api/blob/7afcdc866233c9f0a0b3598ad1987426b1491649/src/Firely.Fhir.Validation.Compilation.Shared/StructureDefinitionToElementSchemaResolver.cs) combina resolvedor de definiciones corregidas y tipos de sistema. Descompone URI, versión y ancla para elegir entre esquema completo y elemento. | Resolver identidad exacta antes de buscar un plan, distinguir definición y subelemento. Reusar ParseCanonical, ResolveByCanonical, erratas y resolución de contentReference. |
| 3. Preparación | [SchemaBuilderExtensions.cs](https://github.com/FirelyTeam/firely-validator-api/blob/7afcdc866233c9f0a0b3598ad1987426b1491649/src/Firely.Fhir.Validation.Compilation.Shared/SchemaBuilderExtensions.cs#L20) navega el snapshot. [SchemaBuilder.cs](https://github.com/FirelyTeam/firely-validator-api/blob/7afcdc866233c9f0a0b3598ad1987426b1491649/src/Firely.Fhir.Validation.Compilation.Shared/SchemaBuilder.cs#L56) construye esquemas según clase, recoge subesquemas y trata hijos y slices por separado. Comprueba la cadena base. | EnsureSnapshot y Tree ya hacen parte del trabajo. Una tabla derivada de los nodos existentes evita un segundo árbol de definiciones. No confundir resolver un diferencial con compilar reglas. |
| 4. Construcción de reglas | [StandardBuilders.cs](https://github.com/FirelyTeam/firely-validator-api/blob/7afcdc866233c9f0a0b3598ad1987426b1491649/src/Firely.Fhir.Validation.Compilation.Shared/SchemaBuilders/StandardBuilders.cs) agrupa 21 constructores. [FhirPathBuilder.cs](https://github.com/FirelyTeam/firely-validator-api/blob/7afcdc866233c9f0a0b3598ad1987426b1491649/src/Firely.Fhir.Validation.Compilation.Shared/SchemaBuilders/FhirPathBuilder.cs#L25) especializa ele-1, ext-1, txt-1 y txt-2. [DiscriminatorFactory.cs](https://github.com/FirelyTeam/firely-validator-api/blob/7afcdc866233c9f0a0b3598ad1987426b1491649/src/Firely.Fhir.Validation.Compilation.Shared/DiscriminatorFactory.cs) resuelve condiciones de discriminadores. | Copiar la separación de responsabilidades. Las excepciones del estándar deben seguir en un solo lugar, versionadas y con prueba diferencial. No agregar un segundo catálogo de invariantes codificado por clave. |
| 5. Ejecución | [ElementSchema.cs](https://github.com/FirelyTeam/firely-validator-api/blob/7afcdc866233c9f0a0b3598ad1987426b1491649/src/Firely.Fhir.Validation/Impl/ElementSchema.cs#L87) diferencia una instancia de un grupo, filtra reglas en ejecución y evalúa slices obligatorios aun si no hay elementos. [SliceValidator.cs](https://github.com/FirelyTeam/firely-validator-api/blob/7afcdc866233c9f0a0b3598ad1987426b1491649/src/Firely.Fhir.Validation/Impl/SliceValidator.cs) agrupa los valores reales antes de validar. | Precargar candidatos y metadatos. Elegir el slice, contar ocurrencias y decidir la pertenencia con el recurso presente. Un recorrido que vea solo propiedades escritas perdería requisitos por ausencia. |
| 6. Estado | [ValidationState.cs](https://github.com/FirelyTeam/firely-validator-api/blob/7afcdc866233c9f0a0b3598ad1987426b1491649/src/Firely.Fhir.Validation/Schema/ValidationState.cs) separa estado de corrida, instancia y ubicación. [ValidationLogger.cs](https://github.com/FirelyTeam/firely-validator-api/blob/7afcdc866233c9f0a0b3598ad1987426b1491649/src/Firely.Fhir.Validation/Schema/ValidationLogger.cs#L75) distingue en curso y terminado por ubicación y perfil y reutiliza el resultado sin guardar el informe completo. | Conservar la memoización de Go por ámbito. Incluir versión efectiva, dueño y capa si alteran el resultado. Una ruta textual sola es insuficiente en Bundles o capas alternativas. |
| 7. Reglas dinámicas | [FhirPathValidator.cs](https://github.com/FirelyTeam/firely-validator-api/blob/7afcdc866233c9f0a0b3598ad1987426b1491649/src/Firely.Fhir.Validation/Impl/FhirPathValidator.cs#L172) compila al evaluar, recuerda expresión y compilador. [BindingValidator.cs](https://github.com/FirelyTeam/firely-validator-api/blob/7afcdc866233c9f0a0b3598ad1987426b1491649/src/Firely.Fhir.Validation/Impl/BindingValidator.cs#L410) consulta el servicio en ejecución. [ValidationSettings.cs](https://github.com/FirelyTeam/firely-validator-api/blob/7afcdc866233c9f0a0b3598ad1987426b1491649/src/Firely.Fhir.Validation/Schema/ValidationSettings.cs#L198) excluye dom-6 por defecto. | Separar expresión compilada, contexto de evaluación y política de informe. El aviso dom-6 explica una diferencia del benchmark anterior. No cambiar la política Go para mejorar una cifra. |

La unidad de reutilización es una representación ejecutable de las reglas en memoria. No se observó generación de un binario por guía en esta ruta. Preparar un perfil tampoco elimina la necesidad de resolver otros esquemas durante la validación.

### Tres pruebas para intentar refutar esa estrategia

**Prueba A · ¿Lo caro es construir la fachada?** Manteniendo el mismo Patient R4 previamente deserializado, la misma fuente cacheada de recursos y el mismo servicio local, cambié la duración de vida del validador y del resolvedor de esquemas. Tres bloques en un proceso .NET 8.0.34, después de 100 calentamientos, sin incluir lectura JSON. Medianas de los p50 de cada bloque.

| Configuración | Muestras por bloque | p50 | Llamadas al resolvedor bajo la caché por operación | Asignación aproximada |
|---|---:|---:|---:|---:|
| Reusar Validator y esquemas | 200 | 0,702 ms | 0 | 390 KB |
| Nueva fachada, mismos esquemas | 200 | 0,700 ms | 0 | 391 KB |
| Nueva fachada y caché de esquemas vacía | 50 | 19,143 ms | 15 | 7,99 MB |

El primer uso completo requirió 15 claves, entre ellas Patient, HumanName, Address, Identifier, primitivos y tipos del sistema. La cantidad mide llamadas subyacentes, no necesariamente 15 compilaciones equivalentes. Se usó GC.GetTotalAllocatedBytes(false), con alcance de proceso. Los bloques se ejecutaron en orden fijo y comparten fuentes y JIT. Son datos exploratorios. La caché evita una reconstrucción cara. No permiten proyectar un factor de mejora sobre Go, que ya conserva numerosos índices y expresiones.

**Prueba B · ¿Una caché concurrente asegura una construcción?** [CachedElementSchemaResolver.GetSchema](https://github.com/FirelyTeam/firely-validator-api/blob/7afcdc866233c9f0a0b3598ad1987426b1491649/src/Firely.Fhir.Validation/Support/CachedElementSchemaResolver.cs#L62) consulta, obtiene el valor de la fuente y después lo publica. Con una barrera y ocho solicitantes de la misma clave fría hubo ocho llamadas al resolvedor subyacente. La fuente estaba precalentada. Se probó la duplicación de consultas, no ocho compilaciones pesadas. En Go agrupar el trabajo en curso solo donde se mida contención. Evitar que una preparación recursiva espere su propia clave.

**Prueba C · ¿Una definición ausente se recupera sola?** Un resolvedor controlado devolvió null y luego tuvo acceso al perfil. La misma caché mantuvo el resultado negativo sin volver a consultar. Otra caché resolvió la definición. En una guía congelada es una política posible. Con un ProfileResolver dinámico puede dejar un perfil invisible. En Go no almacenar ausencia transitoria, cancelación ni error de transporte como imposibilidad permanente. El [resolvedor actual](https://github.com/gofhir/validator/blob/69ccb0e784e47a561f74eaf41558edb723d01173/pkg/registry/registry.go#L646) colapsa varios motivos en nil. Mientras no haya una distinción interna fiable, no cachear ese nil.

## 2. Fallo de aislamiento reproducido en GoFHIR

[El registro](https://github.com/gofhir/validator/blob/69ccb0e784e47a561f74eaf41558edb723d01173/pkg/registry/registry.go#L632) distingue URL y versión. El índice de [estructura](https://github.com/gofhir/validator/blob/69ccb0e784e47a561f74eaf41558edb723d01173/pkg/structural/structural.go#L150) y el de [primitivos](https://github.com/gofhir/validator/blob/69ccb0e784e47a561f74eaf41558edb723d01173/pkg/primitive/primitive.go#L199) se consultan solo por sd.URL. [Tree](https://github.com/gofhir/validator/blob/69ccb0e784e47a561f74eaf41558edb723d01173/pkg/registry/tree.go#L93) conserva la identidad de su snapshot y lo reconstruye cuando cambia. Esto crea una discrepancia entre la identidad que resuelve el registro y la usada por las fases.

### Experimento con ValidateWithCanonicalProfile

Se registraron dos versiones sintéticas del mismo canonical, con sus diferenciales y sus tipos base. Se comprobó la versión seleccionada y se ejecutaron secuencias A–B–A y B–A–B en instancias independientes.

| Ensayo | Comportamiento del commit | Con clave experimental por definición y árbol |
|---|---|---|
| Patient v1 con id opcional, Patient v2 con id obligatorio, entrada sin id | Correcto en ambos órdenes | Igual |
| v1 Patient y después v2 Observation | Cuatro errores de campos desconocidos en Observation | Cero errores |
| v2 Observation y después v1 Patient | Dos errores de campos desconocidos en Patient | Cero errores |

El cambio de tipo base entre versiones es una prueba deliberadamente extrema. No se afirma que sea una evolución recomendable ni que falle toda actualización de guía. El control de cardinalidad entre dos versiones del mismo tipo pasó. La falta de aislamiento sí quedó demostrada en entradas que la API acepta.

En una segunda sonda directa de ambas fases, se puso mes 13 en birthDate y effectiveDateTime. La segunda versión perdió el error de formato del primitivo y produjo errores estructurales ajenos. Con el cambio experimental ambas versiones produjeron un error de primitivo y cero estructurales en ambos órdenes. Esto no prueba una aceptación silenciosa por toda la fachada, que también ejecuta otras fases.

### Cambio candidato y límites

Una superposición temporal de Go sustituyó la clave de ambos índices por el par de punteros a la definición y a su ElementTree. Pasaron las pruebas cortas de primitive, structural y validator. La sonda concurrente con ocho goroutines dio 0 resultados inesperados en 800 pares de fases bajo -race. No se modificó el checkout.

No promovería la superposición tal cual. Tree() toma bloqueos y los mapas podrían retener árboles previos. Para producción, asociar los metadatos a una generación inmutable o a una identidad interna estable de snapshot. Capturar la identidad y el material de construcción coherentemente y retirar generaciones antiguas al terminar sus lectores. Revisar [explicit_profiles.go](https://github.com/gofhir/validator/blob/69ccb0e784e47a561f74eaf41558edb723d01173/pkg/validator/explicit_profiles.go#L12), que descarta la versión al registrar la procedencia, como riesgo separado pendiente de prueba. Evitar que un cambio en la caché silencie fallos de selección.

## 3. Intento de acelerar Go sin agregar un motor

En una segunda superposición independiente se añadió instrumentación temporal al paquete constraint. Se vació solo su caché de expresiones y se mantuvieron calientes registro, árboles, terminología y el resto de las fases. Se comparó compilación al primer uso con recorrer las restricciones del snapshot raíz y llamar al mismo getCompiledExpression antes de validar. No se compiló el cierre completo de tipos ni se sustituyó el intérprete.

32 pares por caso, orden alternado, 12 validaciones calientes después de cada primer uso. 3.328 validaciones cronometradas. Tras cada llamada se comparó la lista de issues íntegra con la referencia del caso, fuera del cronómetro. Ninguna divergencia observada. Medianas en ms. La columna total se calcula por muestra antes de tomar la mediana.

| Caso | Primera sin preparar | Preparar | Primera tras preparar | Total preparado | Caliente sin / con | Pares con menor total preparado |
|---|---:|---:|---:|---:|---:|---:|
| Patient R4 | 0,424 | 0,260 | 0,200 | 0,467 | 0,170 / 0,170 | 10/32 |
| Patient US Core | 1,306 | 0,421 | 0,872 | 1,299 | 0,783 / 0,768 | 19/32 |
| Presión arterial US Core | 0,996 | 0,368 | 0,662 | 1,033 | 0,499 / 0,520 | 9/32 |
| Extensiones complejas | 3,795 | 0,438 | 3,059 | 3,489 | 3,058 / 3,032 | 18/32 |

**Interpretación.** Precargar movió trabajo fuera de la primera petición. El cambio caliente osciló aproximadamente entre 2 % de mejora y 4 % de deterioro, lejos del objetivo de 10 %. En Patient R4 se precargaron ocho claves y se llegó a nueve, mientras el camino normal acabó en siete. En presión arterial fueron 13 anticipadas y 15 finales frente a 13 sin anticipar. El perfil raíz incluye trabajo que el recurso no requiere y omite expresiones alcanzadas a través de otras definiciones. No usar esta precarga para certificar que se preparó toda la guía.

Este ensayo no mide un arranque de proceso, ni el ahorro de una tabla de operaciones nueva. Solo pone a prueba la hipótesis de que basta con adelantar la compilación de expresiones. Una estación compartida, un corpus pequeño y un solo proceso limitan las inferencias. El porcentaje de CPU de constraint incluye recorrido y evaluación. No equivale al tiempo invertido en compilar.

## 4. Prototipo acotado de discriminadores

El punto de extensión más pequeño que encontré fue [discriminatorMatches](https://github.com/gofhir/validator/blob/69ccb0e784e47a561f74eaf41558edb723d01173/pkg/slicematch/slicematch.go#L245), que llama a [parsePath](https://github.com/gofhir/validator/blob/69ccb0e784e47a561f74eaf41558edb723d01173/pkg/slicematch/path.go#L43) antes de recorrer un valor. En una tercera superposición independiente reutilicé solo las secuencias de pasos analizados con éxito. El mismo walker, el mismo matcher y los mismos servicios mantuvieron la decisión sobre la instancia. No se cachearon resultados de conformidad.

Dos series independientes de diez pares alternados por caso, con 50 operaciones por bloque y GOMAXPROCS=1. Para cada par se calculó 100 × (tiempo con caché / tiempo sin caché − 1). Negativo significa menos tiempo. Se informa la mediana de los diez cambios relativos, no la razón de dos medianas independientes. Cada llamada comprobó igualdad de issues y el tiempo del bucle incluye esa aserción.

| Caso | Análisis de ruta/op antes → después | Asignaciones/op antes → después, serie 1 | Cambio tiempo serie 1 | Réplica |
|---|---:|---:|---:|---:|
| Patient US Core | 60 → 0 | 6.716 → 6.596 | −6,17 % | +0,17 % |
| Presión arterial | 12 → 0 | 4.476 → 4.444 | +3,90 % | +2,95 % |
| Extensiones complejas | 266 → 0 | 28.010 → 27.478 | −0,98 % | +2,95 % |

**Descartar esta caché por ahora.** En extensiones, unas 532 asignaciones evitadas representan apenas 1,9 % del total. El prototipo usa sync.Map y un contador de laboratorio serial. Un índice directo por nodo podría tener otro costo, pero estos datos no justifican una nueva estructura pública. El próximo experimento debería partir de un perfil de CPU que demuestre cuánto tiempo se va en navegación repetida, compilación, evaluación o materialización.

## 5. Arquitectura que mantendría en v2

**Una sola ruta de validación.** El índice preparado aporta datos al método existente. No debe existir un segundo ValidateCompiled que vuelva a decidir cardinalidades, clasificación, severidad o resolución. Una ruta rápida que necesita reproducir todas las excepciones del recorrido es ya un segundo motor.

| Responsabilidad | Preparar o conservar | Dejar para cada solicitud |
|---|---|---|
| [registry](https://github.com/gofhir/validator/blob/69ccb0e784e47a561f74eaf41558edb723d01173/pkg/registry/tree.go#L102) | Identidad de generación, snapshot, ElementTree, punteros a nodos y metadatos estables. | Resolver canonical no fijado y versión efectiva según el registro capturado por la sesión. |
| [structural](https://github.com/gofhir/validator/blob/69ccb0e784e47a561f74eaf41558edb723d01173/pkg/structural/structural.go#L118) y [primitive](https://github.com/gofhir/validator/blob/69ccb0e784e47a561f74eaf41558edb723d01173/pkg/primitive/primitive.go#L163) | Clave de identidad y acceso seguro al snapshot. | Conservar sus índices específicos. Estructura retiene la primera definición por path, primitivos sobrescribe en su mapa. Unificarlos sin estudiar slices alteraría el contrato. |
| [cardinality](https://github.com/gofhir/validator/blob/69ccb0e784e47a561f74eaf41558edb723d01173/pkg/cardinality/cardinality.go#L179) y [slicing](https://github.com/gofhir/validator/blob/69ccb0e784e47a561f74eaf41558edb723d01173/pkg/slicing/slicing.go#L162) | Candidatos y límites numéricos si un perfil de CPU lo justifica. | La primera filtra valores escritos según la definición y la segunda contrasta límites con la base. No intercambiar sus conteos. Validar ausencias, sombras y slices requeridos. |
| [constraint](https://github.com/gofhir/validator/blob/69ccb0e784e47a561f74eaf41558edb723d01173/pkg/constraint/constraint.go#L627) | Usar su caché actual de expresión y error de compilación. Si la compilación depende en el futuro del modelo o de funciones registradas, revisar la clave. | Foco, tipo efectivo, scopes, límites, memo, reglas ocultas por otra capa y diagnóstico de compilación en la ubicación correspondiente. |
| [slicematch](https://github.com/gofhir/validator/blob/69ccb0e784e47a561f74eaf41558edb723d01173/pkg/slicematch/slicematch.go#L245) | Como máximo, pasos sintácticos inmutables del discriminador. | Resultado de resolve(), tipo, perfil alternativo, valores de la instancia, contexto y terminología. |
| [validator](https://github.com/gofhir/validator/blob/69ccb0e784e47a561f74eaf41558edb723d01173/pkg/validator/validator.go#L651) | Selección de definiciones obligatorias al construir una generación. | Normalize, índices, selección efectivamente solicitada, perfiles implícitos, ejecución en el orden existente, deduplicación y rutas originales. |
| [terminology](https://github.com/gofhir/validator/blob/69ccb0e784e47a561f74eaf41558edb723d01173/pkg/terminology/membership.go#L60) | Metadatos del binding y expansión local controlada por su dueño. | Decisiones de Authority, versión del Coding, idioma, política de no resolución y errores operativos. No congelar resultados externos dentro del plan. |

### Contrato de preparación propuesto

1. Resolver por la misma ruta de ejecución. La preparación recibe una definición efectiva, no vuelve a buscar una URL sin su versión. Asegurar snapshot completo antes de indexar. La identidad de un nodo exige su propietario y ElementDefinition.id, ya que varios slices comparten path.
2. Usar cachés privadas por instancia o generación. Al cambiar guías, construir una nueva instancia, comprobar perfiles requeridos y cambiar la referencia del servidor de forma atómica. Las solicitudes en vuelo terminan con la anterior. Medir la memoria de ambas. No exigir un hash del registro entero en cada petición.
3. Separar disponibilidad y validez. Una guía obligatoria que no se pudo resolver deja la generación nueva sin habilitar. Una regla sin optimización usa la función existente. Una regla imposible de evaluar conserva su diagnóstico y origen. Ninguna de esas condiciones debe tratarse como éxito del perfil.
4. Evitar construcción recursiva ilimitada. Un contentReference legítimamente recursivo se representa como una referencia diferida. Una base cíclica no utilizable genera error. Probar cargas simultáneas, cancelación de un lector y reintento tras fallo. No mantener un cerrojo durante una llamada externa.
5. Dejar la ejecución actual como control. El mecanismo para desactivar la optimización cambia la obtención de metadatos. Las comprobaciones y el resultado siguen por la misma ruta.

### Cómo preservar la API y el comportamiento

- Primer PR con cero cambios exportados. Mantener New, Validate, ValidateJSON, WithProfile, ValidateWithCanonicalProfile, Registry y Config. Evitar agregar campos a estructuras públicas usadas con literales posicionales o métodos a interfaces ya implementadas por consumidores.
- Ensayar desde pruebas internas o superposiciones, sin cambiar la inicialización por defecto. Si hay evidencia suficiente, evaluar una función de paquete opcional como Prepare(ctx, v, canonicals...). Es una propuesta, no una función disponible. Precisar si prepara únicamente raíces o dependencias y qué efectos produce sobre un resolver remoto.
- En v2 distinguir compatibilidad de compilación de compatibilidad observable. Probar consumidores, cancelación, fallos operativos, número, orden, severidad, código, MessageID, expresión y posición. Separar de este trabajo los arreglos que intencionalmente cambian resultados.
- Ejecutar hl7diff same para refactors, comparación diferencial contra HL7 y Firely para cambios semánticos y una comparación adicional de todos los diagnósticos. Una prueba por conteo de errores ocultaría diferencias. Firely no es el árbitro de todos los avisos y HAPI comparte núcleo con HL7 Java.

## 6. Revisión propuesta del roadmap

| Fase | Decisión y criterio de cierre |
|---|---|
| 00 | Añadir controles de caché vacía y caliente, versiones alternadas y generación retirada. Medir tiempo de preparación, primera petición y tiempo acumulado por proceso por separado. |
| 01 | Corregir identidad de índices antes de cualquier nueva reutilización. Probar A–B–A, B–A–B y concurrencia, variantes del mismo tipo, actualización de snapshot, mismo canonical en generaciones distintas y comportamiento ante nil temporal. |
| 02–03 | Extraer sesión y selección sin cambiar firmas. Distinguir requisito explícito, meta.profile y alternativas de type.profile. Una sesión debe observar una sola generación. No consolidar mapas de rutas con precedencias distintas. |
| 04 | Volver a perfilar traversal, evaluación y creación de contexto con expresiones calientes. No atribuir el tiempo acumulado de constraint a compilación. |
| 05 | Permitir cierre con descarte. Escoger un costo medido y preparar solo ese dato con un consumidor existente. Comparar contra la mejor línea base actual. |
| 06 | Comprobar picos de recarga, memoria retenida, bloqueo y tasa de aciertos con perfiles raros y calientes. No introducir una caché global sin política de retiro. |
| 07 | Repetir controles por release con guías reales versionadas de Chile e IPS. Verificar Bundles, terminología remota y degradación por indisponibilidad. |

**Umbral de decisión propuesto.** Para throughput exigir al menos 10 % de mejora en el indicador primario previamente elegido y no más de 5 % de regresión en p95 crítico, con diez rondas intercaladas, un runner dedicado y análisis estadístico. Para precarga orientada a primera petición, fijar previamente un presupuesto de readiness y memoria, y demostrar mejora en el p95 de la primera solicitud después de una recarga real. Una reducción de latencia caliente no es requisito de esa segunda hipótesis. Para ambas exigir paridad, control de retención y reversión sin ruta semántica alternativa.

**Decisión sobre una biblioteca aparte.** Mantener el compilador privado mientras la representación retenga referencias a nodos, funciones o servicios del proceso. Considerar un formato transportable solo cuando dos consumidores concretos lo necesiten y se demuestre que cargarlo y verificarlo gana frente a preparar en memoria. Entonces habrá que fijar versión de formato, release, paquetes, erratas, funciones FHIRPath y reglas de invalidación. No serializar punteros ni contexto de solicitudes.

## 7. Evidencia y límites

El laboratorio separado GoFHIR_Precompilacion_Laboratorio.zip incluye las sondas, las superposiciones temporales, las salidas y un script de reproducción. La corrección experimental pasó go test -short en tres paquetes y una sonda de ocho goroutines con 800 pares de fases bajo -race, sin resultados imprevistos. Esta sonda no sustituye la suite completa de carreras. El resto de la instrumentación es serial, temporal y no apta para producción.

Se probó R4 con Patient, Observation y US Core 6.1.0. No se midieron guías chilenas, R4B ni R5 en esta campaña. No se ensayó un compilador completo, distribución de planes, recompilación en caliente del registro ni carga HTTP. No se ha cambiado el repositorio, el roadmap publicado ni la API. Las propuestas de fase son recomendaciones para revisión.
