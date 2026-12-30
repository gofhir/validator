---
title: "Validator"
linkTitle: "Validator"
description: "Constructor, metodos y opciones de configuracion del GoFHIR Validator."
weight: 1
---

El `Validator` es el punto de entrada principal para validar recursos FHIR. Se crea una sola vez con opciones de construccion y luego se reutiliza para multiples llamadas de validacion.

```go
import "github.com/gofhir/validator/v2/pkg/validator"
```

## Constructor

```go
func New(opts ...Option) (*Validator, error)
```

Crea un nuevo `Validator`. Durante la construccion, el validador carga paquetes FHIR, construye el registro de StructureDefinitions, indexa recursos de terminologia y compila expresiones FHIRPath. Este es el paso costoso -- las llamadas subsecuentes a `Validate` son rapidas.

`New` devuelve un error cuando un paquete que pides (`WithPackage`, `WithPackageTgz`, `WithPackageURL`, `WithPackageData`, `WithConformanceResources`, `WithConformancePackage`) no se puede cargar, o es el núcleo de otra versión de FHIR que la validada. El error nombra cada paquete que falló y conserva su causa para `errors.Is` y `errors.As`. Una dependencia que falta, y un archivo de un paquete que no se puede leer, solo van al log. Un paquete ya cargado en la versión pedida, como uno embebido, no se vuelve a buscar.

La version FHIR por defecto es `4.0.1` (R4). Use `WithVersion` para cambiarla.

```go
v, err := validator.New(
    validator.WithVersion("4.0.1"),
)
if err != nil {
    log.Fatal(err)
}
```

## Metodos

### Validate

```go
func (v *Validator) Validate(
    ctx context.Context,
    resource []byte,
    opts ...ValidateOption,
) (*issue.Result, error)
```

Valida un recurso FHIR proporcionado como bytes JSON sin procesar. Retorna un `Result` con todos los issues de validacion, o un error si el contexto es cancelado.

Cuando un recurso declara multiples perfiles en `meta.profile`, se valida contra **todos** ellos, como lo requiere la especificacion FHIR.

```go
result, err := v.Validate(ctx, patientJSON)
if err != nil {
    log.Fatal(err)
}
if result.HasErrors() {
    fmt.Printf("Se encontraron %d errores\n", result.ErrorCount())
}
```

### ValidateJSON

```go
func (v *Validator) ValidateJSON(
    ctx context.Context,
    jsonStr string,
    opts ...ValidateOption,
) (*issue.Result, error)
```

Wrapper de conveniencia que acepta un string JSON en lugar de `[]byte`. Internamente llama a `Validate`.

```go
result, err := v.ValidateJSON(ctx, `{"resourceType":"Patient"}`)
```

### Registry

```go
func (v *Validator) Registry() *registry.Registry
```

Retorna el registro de StructureDefinitions subyacente. Util para casos de uso avanzados como inspeccionar perfiles cargados o consultar definiciones de elementos directamente.

### Config

```go
func (v *Validator) Config() *Config
```

Retorna la configuracion aplicada durante la construccion.

### Version

```go
func (v *Validator) Version() string
```

Retorna el string de version FHIR (por ejemplo, `"4.0.1"`).

---

## Opciones de Construccion

Las opciones de construccion se pasan a `New` y configuran el validador durante toda su vida util. Siguen el patron de opciones funcionales: cada opcion es una funcion de tipo `Option`.

```go
type Option func(*Config)
```

### WithVersion

```go
func WithVersion(version string) Option
```

Establece la version FHIR a cargar. Los valores soportados incluyen `"4.0.1"` (R4), `"4.3.0"` (R4B) y `"5.0.0"` (R5). Por defecto es `"4.0.1"`.

```go
v, _ := validator.New(
    validator.WithVersion("4.0.1"),
)
```

### WithProfile

```go
func WithProfile(profileURL string) Option
```

Si el perfil [no se puede usar](#perfiles-que-no-se-pueden-usar), `Validate` devuelve un error.

Agrega una URL de perfil contra la cual se validara cada recurso. Se puede llamar multiples veces para agregar varios perfiles. Un recurso de otro tipo que el del perfil recibe en cambio el error [`PROFILE_WRONG_TYPE`](../error-reference/profiles#profile_wrong_type): el perfil no se le aplica.

```go
v, _ := validator.New(
    validator.WithProfile("http://hl7.org/fhir/us/core/StructureDefinition/us-core-patient"),
)
```

### WithStrictMode

```go
func WithStrictMode(strict bool) Option
```

Cuando se habilita, toda advertencia del resultado de la validacion se promueve a error, incluidas las buenas practicas como `dom-6`; los issues `information` no cambian. Los avisos sobre dependencias que faltan y archivos ilegibles de un paquete van al log y no estan incluidos.

```go
v, _ := validator.New(
    validator.WithStrictMode(true),
)
```

### WithPackagePath

```go
func WithPackagePath(path string) Option
```

Establece una ruta personalizada para el directorio de cache de paquetes FHIR. Por defecto el validador usa la ubicacion estandar del cache de paquetes NPM FHIR (`~/.fhir/packages`).

```go
v, _ := validator.New(
    validator.WithPackagePath("/opt/fhir/packages"),
)
```

### WithPackage

```go
func WithPackage(name, version string) Option
```

Carga un paquete FHIR adicional desde el cache de paquetes NPM, y los paquetes de los que depende, de forma transitiva, en las versiones que declara su `package.json` (ver [Dependencias y Versiones](../../advanced/implementation-guides/#dependencias-y-versiones)). El paquete debe estar instalado en el directorio de cache, salvo que se configure `WithPackageRegistry`. Se puede llamar múltiples veces.

```go
v, _ := validator.New(
    validator.WithPackage("hl7.fhir.us.core", "6.1.0"),
    validator.WithPackage("hl7.fhir.uv.ips", "1.1.0"),
)
```

### WithPackageRegistry

```go
func WithPackageRegistry(url string) Option
```

Establece el registro de paquetes desde el que se descargan, al cache, los paquetes que faltan en él: los agregados con `WithPackage` y los paquetes de los que dependen. Sin esta opción no se descarga nada, y una dependencia que falta en el cache se informa y no se carga.

```go
v, _ := validator.New(
    validator.WithPackageRegistry(loader.DefaultRegistry), // https://packages.fhir.org
    validator.WithPackage("hl7.fhir.us.core", "6.1.0"),
)
```

### WithBasePackages

```go
func WithBasePackages(packages ...PackageSpec) Option
```

Carga desde el cache de paquetes los paquetes base indicados, en lugar del conjunto embebido para la versión de FHIR (paquetes núcleo, de terminología y de extensiones): para validar contra otras versiones de ellos.

```go
v, _ := validator.New(
    validator.WithBasePackages(
        validator.PackageSpec{Name: "hl7.fhir.r4.core", Version: "4.0.1"},
        validator.PackageSpec{Name: "hl7.terminology.r4", Version: "6.2.0"},
        validator.PackageSpec{Name: "hl7.fhir.uv.extensions.r4", Version: "5.3.0"},
    ),
)
```

### WithPackageTgz

```go
func WithPackageTgz(path string) Option
```

Carga un paquete FHIR desde un archivo `.tgz` local. Util cuando el paquete no esta en el cache NPM. Se puede llamar multiples veces.

```go
v, _ := validator.New(
    validator.WithPackageTgz("/path/to/custom-ig.tgz"),
)
```

### WithPackageURL

```go
func WithPackageURL(url string) Option
```

Carga un paquete FHIR desde una URL remota de un archivo `.tgz`. El archivo se descarga durante la construccion. Los errores, el log y la ruta del paquete cargado muestran solo el esquema, el host y la ruta de la URL, nunca su usuario, contraseña ni query. Se puede llamar multiples veces.

```go
v, _ := validator.New(
    validator.WithPackageURL("https://packages.fhir.org/hl7.fhir.us.core/6.1.0"),
)
```

### WithPackageData

```go
func WithPackageData(data []byte) Option
```

Carga un paquete FHIR desde bytes `.tgz` en memoria. Ideal para paquetes embebidos en el binario via `//go:embed`. Se puede llamar multiples veces.

```go
//go:embed packages/custom-ig.tgz
var customIG []byte

v, _ := validator.New(
    validator.WithPackageData(customIG),
)
```

### WithConformanceResources

```go
func WithConformanceResources(resources [][]byte) Option
```

Carga recursos de conformance individuales (StructureDefinition, ValueSet, CodeSystem, etc.) directamente en el registro. Cada entrada debe ser JSON valido. Util cuando los recursos de conformance se almacenan en una base de datos en lugar de paquetes.

```go
resources := [][]byte{structureDefJSON, valueSetJSON}
v, _ := validator.New(
    validator.WithConformanceResources(resources),
)
```

### WithTerminologyProvider

```go
func WithTerminologyProvider(provider terminology.Provider) Option
```

Establece un proveedor de terminologia externo para validar codigos en sistemas que no pueden expandirse localmente (por ejemplo, SNOMED CT, LOINC). Consulte la pagina [Proveedor de Terminologia](terminology-provider) para mas detalles.

```go
v, _ := validator.New(
    validator.WithTerminologyProvider(myTermProvider),
)
```

### WithProfileResolver

```go
func WithProfileResolver(resolver registry.ProfileResolver) Option
```

Establece un resolvedor de perfiles externo para carga de StructureDefinitions bajo demanda. Cuando se configura, el registro recurre a este resolvedor para perfiles no encontrados en memoria. Consulte la pagina [Resolvedor de Perfiles](profile-resolver) para mas detalles.

```go
v, _ := validator.New(
    validator.WithProfileResolver(myResolver),
)
```

### WithNoTerminology

```go
func WithNoTerminology() Option
```

Deshabilita toda la validacion de terminologia y bindings; en la CLI, `-no-terminology`. No equivale al `-tx n/a` del HL7 Validator, que solo prescinde de un servidor de terminologia y sigue validando los codigos contra las ValueSets y CodeSystems cargados, como hace este validador por defecto (y con `-tx n/a`).

```go
v, _ := validator.New(
    validator.WithNoTerminology(),
)
```

---

## Opciones por Llamada

Las opciones por llamada se pasan a `Validate` o `ValidateJSON` y afectan solo esa validacion individual. No modifican la configuracion de construccion del validador.

```go
type ValidateOption func(*validateConfig)
```

### ValidateWithProfile

```go
func ValidateWithProfile(profileURL string) ValidateOption
```

Si el perfil [no se puede usar](#perfiles-que-no-se-pueden-usar), `Validate` devuelve un error.

Agrega una URL de perfil para validar solo en esta llamada. Se puede pasar multiples veces.

```go
result, _ := v.Validate(ctx, resource,
    validator.ValidateWithProfile("http://example.org/StructureDefinition/my-patient"),
)
```

### ValidateWithCanonicalProfile

```go
func ValidateWithCanonicalProfile(canonical string) ValidateOption
```

Agrega una referencia canonica (`url|version`) como perfil para validar solo en esta llamada. La version se usa para resolucion con reconocimiento de version. Si no hay separador `|`, se comporta como `ValidateWithProfile`.

```go
result, _ := v.Validate(ctx, resource,
    validator.ValidateWithCanonicalProfile("http://example.org/StructureDefinition/my-patient|1.0.0"),
)
```

### ValidateWithMode

```go
func ValidateWithMode(mode ValidateMode) ValidateOption
```

Define el modo de la operación [`$validate`](https://hl7.org/fhir/R4/resource-operation-validate.html) para esta llamada. Sin modo, o con `ValidateModeNone`, se aplican las reglas de siempre. Con un modo desconocido, `Validate` devuelve un error.

| Modo | Qué se comprueba |
|------|------------------|
| `ValidateModeCreate` | Las reglas de siempre. No se exige el id. |
| `ValidateModeUpdate` | Las reglas de siempre, y además se exige el id (`MODE_UPDATE_REQUIRES_ID`). |
| `ValidateModeDelete` | Solo `resourceType` e `id`. El resto del contenido se ignora. |

En el modo `delete`:

- Si falta el id, el error es `MODE_DELETE_REQUIRES_ID`.
- Un id con un tipo JSON o un formato inválido produce los mismos errores que en los demás modos.
- Un `resourceType` desconocido es un error.
- Los nombres repetidos y los problemas de codificación del JSON se siguen informando.
- Si pides un perfil, se comprueba que se pueda usar, pero no se aplica.

`Validate` no recibe la URL que nombra el recurso a borrar (`DELETE [base]/[type]/[id]`), así que usa el `resourceType` y el `id` del cuerpo. Que el recurso exista y que se pueda borrar lo comprueba el servidor.

```go
result, err := v.Validate(ctx, []byte(`{"resourceType":"Patient","id":"a_b"}`),
    validator.ValidateWithMode(validator.ValidateModeDelete),
)
// result trae un error: "a_b" no es un id válido
```

---

## Perfiles que no se pueden usar

Un perfil que pides, con `WithProfile`, `ValidateWithProfile`, `ValidateWithCanonicalProfile` o `ValidateWithIG`, es un error cuando no se puede usar: `Validate` no devuelve `Result`, y el error coincide con `ErrRequestedProfile`. Es lo que la operación `$validate` pide de un perfil nominado («If a profile is nominated, and the server cannot validate against the nominated profile, it SHALL return an error»). Un perfil no se puede usar cuando:

- no se encuentra, o no en la versión que nombra su canónico (`url|version`);
- no tiene snapshot y no se puede generar uno de su diferencial (un snapshot sin elementos cuenta como ausente);
- el `ProfileResolver` falló: el error envuelve el del resolvedor;
- con `ValidateWithIG`, no hay ningún paquete cargado con ese `nombre#versión`, o uno de sus perfiles del tipo del recurso no tiene snapshot posible. Un paquete cargado sin perfiles solo agrega un warning.

El error nombra todos los perfiles que fallan, con su motivo. Salvo para los perfiles de una IG del tipo del recurso, la comprobación se hace antes de leer el recurso, en todos los modos. `New` no comprueba los perfiles de `WithProfile`, porque un `ProfileResolver` puede tenerlos después.

Un perfil que el recurso declara en `meta.profile` no es uno que hayas pedido: se informa en el `Result`.

```go
var ErrRequestedProfile = errors.New("requested profile cannot be used")

func (v *Validator) CheckProfiles(ctx context.Context, opts ...ValidateOption) error
```

`CheckProfiles` hace la misma comprobación sin un recurso, para los perfiles de `WithProfile` y los de `opts`; un servidor puede llamarla al arrancar. No puede comprobar los perfiles de una IG para un tipo de recurso, que solo `Validate` conoce.

```go
result, err := v.Validate(ctx, resource, validator.ValidateWithProfile(url))
if errors.Is(err, validator.ErrRequestedProfile) {
    // la solicitud nombra un perfil que no se puede usar
}
```

---

## Config

La estructura `Config` contiene todos los valores de configuracion establecidos via opciones de construccion. Es accesible via `v.Config()` despues de la creacion.

```go
type Config struct {
    FHIRVersion          string                   // e.g., "4.0.1", "4.3.0", "5.0.0"
    Profiles             []string                 // Profiles to validate against
    StrictMode           bool                     // Report every warning of the result as an error
    PackagePath          string                   // Path to FHIR package cache
    BasePackages         []PackageSpec            // Base packages to load instead of the embedded set
    AdditionalPackages   []PackageSpec            // Additional packages to load, with their dependencies
    PackageRegistry      string                   // Registry to download missing packages from; empty downloads none
    PackageTgzPaths      []string                 // Paths to local .tgz files
    PackageURLs          []string                 // URLs to remote .tgz files
    PackageData          [][]byte                 // In-memory .tgz bytes
    ConformanceResources [][]byte                 // Individual conformance resource JSON
    TerminologyProvider  terminology.Provider     // External terminology provider
    ProfileResolver      registry.ProfileResolver // External profile resolver
    NoTerminology        bool                     // Skip terminology validation
}
```

---

## Ejemplo Completo

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"

    "github.com/gofhir/validator/v2/pkg/validator"
)

func main() {
    // Crear un validador con varias opciones
    v, err := validator.New(
        validator.WithVersion("4.0.1"),
        validator.WithPackage("hl7.fhir.us.core", "6.1.0"),
        validator.WithProfile("http://hl7.org/fhir/us/core/StructureDefinition/us-core-patient"),
        validator.WithStrictMode(true),
    )
    if err != nil {
        log.Fatal(err)
    }

    // Leer un recurso FHIR
    resource, err := os.ReadFile("patient.json")
    if err != nil {
        log.Fatal(err)
    }

    // Validar con un perfil adicional por llamada
    ctx := context.Background()
    result, err := v.Validate(ctx, resource,
        validator.ValidateWithProfile("http://example.org/StructureDefinition/custom-patient"),
    )
    if err != nil {
        log.Fatal(err)
    }

    // Procesar resultados
    fmt.Printf("Errores:      %d\n", result.ErrorCount())
    fmt.Printf("Advertencias: %d\n", result.WarningCount())
    fmt.Printf("Informacion:  %d\n", result.InfoCount())
    fmt.Printf("Duracion:     %.2f ms\n", result.Stats.DurationMs())

    for _, iss := range result.Issues {
        fmt.Printf("[%s] %s: %s\n", iss.Severity, iss.Code, iss.Diagnostics)
    }
}
```
