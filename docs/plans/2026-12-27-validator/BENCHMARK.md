# Comparativa ampliada de Validator v2, HL7, HAPI y Firely

27 de diciembre de 2026 · R4 · [Datos de las 12 ejecuciones](bench/cross/) · [CSV agregado](bench/resultados.csv) · [Código](bench/)

## Lectura del resultado

En esta campaña GoFHIR obtuvo la menor mediana en los tres Patient válidos. En el Patient corto el p95 de Firely fue ligeramente menor y los intervalos de las rondas se solapan. Esto refuerza la conveniencia de conservar el motor y experimentar con planes de perfil sin suponer que la precompilación por sí sola mejora la latencia.

| JSON de entrada | Motor | p50 ms | p95 ms | p99 ms |
|---|---|---:|---:|---:|
| id y active | GoFHIR | 0,082 | 0,159 | 0,242 |
| id y active | HL7 | 0,744 | 1,553 | 1,956 |
| id y active | HAPI | 9,906 | 17,708 | 51,071 |
| id y active | Firely | 0,093 | 0,150 | 0,324 |
| Patient con datos | GoFHIR | 0,272 | 0,594 | 0,716 |
| Patient con datos | HL7 | 3,188 | 5,713 | 18,512 |
| Patient con datos | HAPI | 12,650 | 23,513 | 45,596 |
| Patient con datos | Firely | 0,732 | 1,746 | 8,456 |
| birthDate 2020-02-29 | GoFHIR | 0,033 | 0,063 | 0,219 |
| birthDate 2020-02-29 | HL7 | 0,678 | 1,045 | 2,068 |
| birthDate 2020-02-29 | HAPI | 8,966 | 14,511 | 55,641 |
| birthDate 2020-02-29 | Firely | 0,084 | 0,160 | 0,348 |

Cada celda resume tres percentiles por mediana. Se ordenaron 200 tiempos por caso y ronda y se tomaron los índices 100, 190 y 198 desde cero. El p99 es exploratorio por el tamaño muestral. El CSV también muestra el mínimo y máximo de la mediana de cada caso. En el Patient con datos oscilaron entre 0,157 y 0,475 ms para Go y entre 0,596 y 2,516 ms para Firely. No extrapolar proporciones a producción.

## Protocolo y alcance

- Linux amd64 compartido, AMD EPYC 9V45, cuatro procesadores configurados por runtime, una llamada a la vez. Tres procesos independientes por motor en orden alternado, tres casos rotados por proceso, 100 llamadas de calentamiento y 200 medidas para cada uno. En total 7.200 observaciones medidas y 3.600 calentamientos. La lectura desde disco, construcción, compilación de programas, HTTP y serialización final quedan fuera del cronómetro.
- Mismos bytes JSON sintéticos ya cargados en memoria. La conversión a string en HAPI y Firely y la deserialización están incluidas. Se verificó el resultado de aceptación de cada operación fuera del cronómetro. En la primera muestra de cada caso Go, HL7 y HAPI informaron dom-6 y Firely devolvió cero issues. Coincide la aceptación, no la política de avisos.
- **GoFHIR** 69ccb0e, Go 1.25.0. Validator.Validate y terminología local predeterminada. **HL7** Java 21, validator_cli 6.9.12, ValidationEngine preparado, InstanceValidator reutilizado. THO 7.0.1, extensiones 5.2.0 y xver 0.1.0, sin servidor TX. Se permiten URL sintéticas.
- **HAPI** 8.10.0 con Java 21, FhirValidator y FhirInstanceValidator, DefaultProfileValidationSupport, CommonCodeSystemsTerminologyService e InMemoryTerminologyServerValidationSupport. Se permite example.org. Núcleo de HL7 aportado por el mismo JAR 6.9.12 en el classpath, recursos R4 propios de HAPI. HAPI registró advertencias de carga de XML y ausencia de Schematron. No se atribuye la diferencia a una sola operación interna, ni se considera HAPI otra implementación independiente de las reglas Java.
- **Firely.Fhir.Validation.R4** 3.7.0, SDK FHIR 6.9.0, .NET 8.0.34, compilación Release. FhirJsonDeserializer a Resource, Validator con CachedResolver, DirectorySource de core R4 4.0.1 y LocalTerminologyService. No usa un resolver remoto. No se cargaron automáticamente los mismos paquetes complementarios en todos los motores.
- Como control fuera de la tabla se ensayaron datos inválidos. Para 2021-02-29 Go aceptó la fecha, HL7 y HAPI emitieron error y Firely rechazó la deserialización. Para dos variantes de deceased[x] Firely también falló al deserializar. Un Patient con solo resourceType fue rechazado al leerlo en Firely y se sustituyó para la comparación por short.json con id y active. No se comparan tiempos de estas rutas.
- Esta ampliación es una campaña nueva. La anterior usó otro número de llamadas y condiciones de carga. No mezclar ambas para deducir una regresión. La comparación ampliada no cubre IG chilenas, Bundles, transacciones ni concurrencia. Para completar la fase 00 se requieren más controles, especialmente arranque y throughput por motor.

## Reproducción

Ejecutar desde la carpeta de esta guía con Bash, Python 3, Git, curl, tar, shasum, Go 1.25, JDK 21 con soporte de ejecución de archivos fuente y SDK .NET 8. Se requiere red para descargar versiones fijadas. El script trabaja en una carpeta temporal que imprime al inicio y conserva para revisar resultados.

```bash
bash bench/reproducir.sh
```

Para recalcular la tabla desde los registros incluidos, basta Python 3.

```bash
cd bench
python3 resumen.py
```

Los programas y el bucle de medición se ejecutaron durante la auditoría. El instalador consolida la preparación realizada por separado. Se comprobó su sintaxis y se volvieron a calcular los datos publicados. El archivo Go se almacena como texto y se compila en la carpeta temporal para evitar añadir paquetes al módulo principal.

[HL7 Java](https://github.com/hapifhir/org.hl7.fhir.core/releases/tag/6.9.12) · [HAPI](https://hapifhir.io/hapi-fhir/docs/validation/instance_validator.html) · [Firely](https://docs.fire.ly/projects/Firely-NET-SDK/en/latest/validation/profile-validation.html)
