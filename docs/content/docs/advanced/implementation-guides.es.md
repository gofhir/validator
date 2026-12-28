---
title: "Guias de Implementacion"
linkTitle: "Guias de Implementacion"
description: "Carga y valida recursos FHIR contra Guias de Implementacion desde paquetes NPM, archivos locales, URLs o datos en memoria."
weight: 1
---

Las Guias de Implementacion (IGs) son colecciones de recursos de conformidad FHIR -- StructureDefinitions, ValueSets, CodeSystems y mas -- que definen como se usa FHIR para un caso de uso especifico. El GoFHIR Validator soporta la carga de IGs desde multiples fuentes y la validacion de recursos contra los perfiles que definen.

## Resumen

El flujo de trabajo tipico para validar contra un IG es:

1. **Instalar** el paquete IG (o proporcionarlo directamente)
2. **Cargar** el paquete en el validador
3. **Validar** un recurso contra un perfil del IG

## Carga desde Cache NPM

Los paquetes FHIR siguen la [convencion de empaquetado NPM](https://wiki.hl7.org/FHIR_NPM_Package_Spec). Si tienes paquetes instalados en tu cache local de FHIR, usa `WithPackage()` para cargarlos por nombre y version.

### CLI

```bash
# Instalar un paquete primero (si no esta en cache)
fhir install hl7.fhir.us.core 6.1.0

# Validar contra un perfil de US Core
gofhir-validator \
  -package hl7.fhir.us.core#6.1.0 \
  -ig http://hl7.org/fhir/us/core/StructureDefinition/us-core-patient \
  patient.json
```

### API Go

```go
v, err := validator.New(
    validator.WithPackage("hl7.fhir.us.core", "6.1.0"),
    validator.WithProfile("http://hl7.org/fhir/us/core/StructureDefinition/us-core-patient"),
)
if err != nil {
    log.Fatal(err)
}

result, err := v.Validate(ctx, patientJSON)
```

## Carga desde Archivos .tgz

Si tienes un paquete como archivo `.tgz` en disco -- por ejemplo, un IG construido localmente o un archivo descargado -- usa `WithPackageTgz()`.

### CLI

```bash
gofhir-validator \
  -package-file /path/to/my-ig-1.0.0.tgz \
  -ig http://example.org/fhir/StructureDefinition/my-profile \
  resource.json
```

### API Go

```go
v, err := validator.New(
    validator.WithPackageTgz("/path/to/my-ig-1.0.0.tgz"),
)
if err != nil {
    log.Fatal(err)
}
```

## Carga desde URLs

Para paquetes alojados en un registro como Simplifier o un servidor personalizado, usa `WithPackageURL()` para descargarlos y cargarlos al inicio.

### CLI

```bash
gofhir-validator \
  -package-url https://packages.simplifier.net/hl7.fhir.us.core/6.1.0 \
  patient.json
```

### API Go

```go
v, err := validator.New(
    validator.WithPackageURL("https://packages.simplifier.net/hl7.fhir.us.core/6.1.0"),
)
if err != nil {
    log.Fatal(err)
}
```

## Carga desde Memoria

Para aplicaciones que embeben paquetes IG en sus binarios (usando la directiva `//go:embed` de Go) o los cargan desde una base de datos, usa `WithPackageData()`.

### API Go

```go
import "embed"

//go:embed testdata/my-ig-1.0.0.tgz
var myIGData []byte

func main() {
    v, err := validator.New(
        validator.WithPackageData(myIGData),
    )
    if err != nil {
        log.Fatal(err)
    }

    result, err := v.Validate(ctx, resourceJSON)
    // ...
}
```

{{< callout type="info" >}}
`WithPackageData()` acepta bytes `.tgz` crudos. Este es el enfoque recomendado para construir binarios autocontenidos que incluyan todo lo necesario para la validacion sin dependencias externas.
{{< /callout >}}

## Carga de Recursos Individuales

Si solo necesitas algunos recursos de conformidad (por ejemplo, un unico StructureDefinition cargado desde una base de datos), usa `WithConformanceResources()` para cargarlos directamente como bytes JSON.

### API Go

```go
sdJSON, err := os.ReadFile("my-structuredefinition.json")
if err != nil {
    log.Fatal(err)
}

vsJSON, err := os.ReadFile("my-valueset.json")
if err != nil {
    log.Fatal(err)
}

v, err := validator.New(
    validator.WithConformanceResources([][]byte{sdJSON, vsJSON}),
)
if err != nil {
    log.Fatal(err)
}
```

Cada entrada debe ser un recurso de conformidad FHIR valido codificado en JSON -- StructureDefinition, ValueSet, CodeSystem o cualquier otro tipo de recurso de conformidad.

## Combinacion de Fuentes

En aplicaciones del mundo real, frecuentemente necesitas combinar multiples fuentes. Todas las opciones `With*` se componen naturalmente.

```go
//go:embed igs/custom-ig.tgz
var customIG []byte

func createValidator() (*validator.Validator, error) {
    return validator.New(
        // FHIR R4 base (cargado automaticamente)
        validator.WithVersion("4.0.1"),

        // US Core desde cache NPM
        validator.WithPackage("hl7.fhir.us.core", "6.1.0"),

        // IG personalizado embebido en el binario
        validator.WithPackageData(customIG),

        // Un SD adicional cargado desde base de datos
        validator.WithConformanceResources([][]byte{sdFromDB}),

        // Un paquete remoto
        validator.WithPackageURL("https://packages.simplifier.net/hl7.fhir.us.mcode/3.0.0"),
    )
}
```

## Dependencias y Versiones

Un paquete declara los paquetes con que fue construido en las `dependencies` de su `package.json`. Sus perfiles se enlazan a los value sets de esos paquetes y usan sus extensiones, así que para validar contra la guía hay que cargarlos, en esas versiones. El validador los carga por ti:

- **De forma transitiva, en las versiones declaradas.** Un comodín (`3.3.x`) toma la mayor versión publicada que coincide.
- **Solo lo que falta.** Una dependencia que ya cumple un paquete cargado (uno base, o uno que pasaste) no se busca.
- **Desde el cache de paquetes** (`WithPackagePath`). Una dependencia que falta se informa y no se carga, salvo que configures `WithPackageRegistry` (por ejemplo `loader.DefaultRegistry`, `https://packages.fhir.org`): entonces se descarga al cache. La biblioteca nunca descarga si no se lo pides; la CLI sí, por defecto.
- **Un solo paquete núcleo**, el de la versión de FHIR validada. Una dependencia del núcleo de otra versión de FHIR se informa y no se carga; pedirlo directamente es un error.

**Un paquete que pides tiene que cargar.** `New` devuelve un error cuando un paquete dado con cualquiera de las opciones de abajo no se puede cargar (no está en el cache, el archivo o la URL no se pueden leer, no es un paquete) o es el núcleo de otra versión de FHIR. El error nombra cada paquete que falló, con su causa (`errors.Is` la encuentra). Solo una dependencia que falta, y un archivo de un paquete que no se puede leer, van al log.

Qué fuentes traen dependencias:

| Fuente | Se cargan sus dependencias |
| --- | --- |
| `WithPackage`, `WithPackageTgz`, `WithPackageURL`, `WithPackageData` | Sí: el paquete incluye su `package.json` |
| `WithConformanceResources`, `WithConformancePackage` | No: los recursos no traen la lista de dependencias, así que pasa también los recursos de las dependencias |

Se pueden cargar varias versiones de un paquete a la vez, por ejemplo una guía que depende de un paquete de terminología más antiguo que el base. Un canónico que indica versión (`url|1.0.0`) resuelve solo a esa versión. Uno que no la indica resuelve a la mayor versión cargada, prefiriendo las definiciones escritas para la versión de FHIR validada (la variante R5 de un paquete no reemplaza a la R4). En R4 y R4B, las copias que trae el paquete núcleo de los CodeSystem y ValueSet de HL7 Terminology quedan por debajo de las de HL7 Terminology.

## Estructura del Cache de Paquetes

El cache de paquetes FHIR sigue una estructura de directorio estandar. Por defecto, los paquetes se almacenan en `~/.fhir/packages/`:

```text
~/.fhir/packages/
├── hl7.fhir.r4.core#4.0.1/
│   └── package/
│       ├── package.json
│       ├── StructureDefinition-Patient.json
│       ├── StructureDefinition-Observation.json
│       ├── ValueSet-administrative-gender.json
│       └── ...
├── hl7.fhir.us.core#6.1.0/
│   └── package/
│       ├── package.json
│       ├── StructureDefinition-us-core-patient.json
│       └── ...
└── hl7.terminology.r4#5.0.0/
    └── package/
        ├── package.json
        ├── CodeSystem-v3-ActCode.json
        └── ...
```

Puedes cambiar esta ubicacion con la variable de entorno `FHIR_PACKAGE_PATH` o la opcion `WithPackagePath()`.

## Paquetes por Defecto segun Version

Los siguientes paquetes base se cargan automaticamente segun la version de FHIR:

| Version FHIR | Paquete Base | Paquete de Terminologia |
|---------------|-------------|------------------------|
| `4.0.1` (R4) | `hl7.fhir.r4.core#4.0.1` | `hl7.terminology.r4#5.0.0` |
| `4.3.0` (R4B) | `hl7.fhir.r4b.core#4.3.0` | `hl7.terminology.r4#5.0.0` |
| `5.0.0` (R5) | `hl7.fhir.r5.core#5.0.0` | `hl7.terminology.r5#5.0.0` |

{{< callout type="tip" >}}
El GoFHIR Validator incluye copias embebidas de estos paquetes base. No se requiere ninguna descarga externa para la validacion basica -- los paquetes solo se obtienen del disco o la red cuando cargas IGs adicionales.
{{< /callout >}}
