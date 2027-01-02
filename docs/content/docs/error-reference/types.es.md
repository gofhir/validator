---
title: "Errores de Tipos"
linkTitle: "Tipos"
description: "Errores relacionados con la validación de formato de tipos primitivos y discrepancias de tipos complejos."
weight: 3
---

Los errores de tipos ocurren cuando un valor no se ajusta al tipo de dato FHIR esperado. Esto incluye violaciones de formato de tipos primitivos (ej., una cadena de fecha inválida) y discrepancias de tipos complejos (ej., proporcionar una cadena donde se espera un objeto). Las reglas de validación de tipos se derivan del array `ElementDefinition.type` en el StructureDefinition.

## Errores de Tipos Primitivos

Estos errores ocurren cuando un valor no coincide con las reglas de formato de su tipo primitivo declarado.

| ID | Severidad | Mensaje |
|----|-----------|---------|
| `TYPE_INVALID_BOOLEAN` | error | Value '{value}' is not a valid boolean |
| `TYPE_INVALID_INTEGER` | error | Value '{value}' is not a valid integer |
| `TYPE_INVALID_DECIMAL` | error | Value '{value}' is not a valid decimal |
| `TYPE_INVALID_STRING` | error | Value must be a string, got {type} |
| `TYPE_INVALID_DATE` | error | Not a valid date format: '{value}' |
| `TYPE_INVALID_DATETIME` | error | Not a valid dateTime format: '{value}' |
| `TYPE_INVALID_TIME` | error | Not a valid time format: '{value}' |
| `TYPE_INVALID_INSTANT` | error | Not a valid instant format: '{value}' |
| `TYPE_INVALID_URI` | error | Not a valid URI: '{value}' |
| `TYPE_INVALID_URL` | error | Not a valid URL: '{value}' |
| `TYPE_INVALID_UUID` | error | Not a valid UUID: '{value}' |
| `TYPE_INVALID_OID` | error | Not a valid OID: '{value}' |
| `TYPE_INVALID_ID` | error | Not a valid id: '{value}' |
| `TYPE_INVALID_CODE` | error | Not a valid code: '{value}' |
| `TYPE_INVALID_BASE64` | error | Not valid base64 content |
| `TYPE_INVALID_POSITIVE_INT` | error | Value '{value}' must be a positive integer (>0) |
| `TYPE_INVALID_UNSIGNED_INT` | error | Value '{value}' must be a non-negative integer (>=0) |
| `TYPE_STRING_TOO_LONG` | error | String length {count} exceeds maximum {max} |
| `TYPE_STRING_CONTROL_CHARACTER` | warning | String contains control characters, which it should not: {characters} |
| `TYPE_MARKDOWN_CONTROL_CHARACTER` | error | Markdown contains control characters, which it SHALL NOT: {characters} |

## Errores de Tipos Complejos

Estos errores ocurren cuando el tipo de un elemento no coincide con lo que permite el StructureDefinition.

| ID | Severidad | Mensaje |
|----|-----------|---------|
| `TYPE_WRONG_TYPE` | error | Element '{path}' has wrong type. Expected {expected}, got {type} |
| `TYPE_NOT_ALLOWED` | error | Type '{type}' is not allowed for element '{path}' |
| `TYPE_CHOICE_INVALID` | error | Cannot determine type for choice element '{path}' |
| `TYPE_ATTACHMENT_SIZE_MISMATCH` | error | Attachment.size is {stated}, but its data has {actual} bytes |
| `TYPE_ATTACHMENT_HASH_MISMATCH` | error | Attachment.hash is '{stated}', but the SHA-1 of its data is {actual} |
| `TYPE_ATTACHMENT_HASH_NOT_CHECKED` | warning | Attachment.hash cannot be checked: {reason} |

---

## Detalles de Tipos Primitivos

### TYPE_INVALID_BOOLEAN

Los booleanos FHIR deben ser los valores literales JSON `true` o `false`. Cadenas como `"true"` o números como `1` no son válidos.

```json
{
  "resourceType": "Patient",
  "active": "yes"
}
```

**Corrección:** Usa el literal booleano JSON:

```json
{
  "resourceType": "Patient",
  "active": true
}
```

### TYPE_INVALID_INTEGER

Los enteros FHIR deben ser números JSON sin componente fraccional. El rango válido es -2,147,483,648 a 2,147,483,647 (entero con signo de 32 bits).

```json
{
  "resourceType": "RiskAssessment",
  "prediction": [
    {
      "relativeRisk": "three"
    }
  ]
}
```

### TYPE_INVALID_DECIMAL

Los decimales FHIR deben ser números JSON válidos o cadenas que representan valores decimales. La notación científica no está permitida.

```json
{
  "resourceType": "Observation",
  "valueQuantity": {
    "value": "1.5e2"
  }
}
```

### TYPE_INVALID_DATE

Las fechas FHIR deben coincidir con el formato `YYYY`, `YYYY-MM` o `YYYY-MM-DD`.

```json
{
  "resourceType": "Patient",
  "birthDate": "01/15/1990"
}
```

**Corrección:**

```json
{
  "resourceType": "Patient",
  "birthDate": "1990-01-15"
}
```

### TYPE_INVALID_DATETIME

Los valores dateTime de FHIR deben coincidir con uno de: `YYYY`, `YYYY-MM`, `YYYY-MM-DD` o `YYYY-MM-DDThh:mm:ss+zz:zz`. Cuando se incluye una hora, se requiere un offset de zona horaria.

```json
{
  "resourceType": "Observation",
  "effectiveDateTime": "2024-01-15 10:30:00"
}
```

**Corrección:**

```json
{
  "resourceType": "Observation",
  "effectiveDateTime": "2024-01-15T10:30:00+00:00"
}
```

### TYPE_INVALID_INSTANT

Los valores instant de FHIR deben incluir una fecha completa, hora con segundos y offset de zona horaria: `YYYY-MM-DDThh:mm:ss.sss+zz:zz`. A diferencia de dateTime, las fechas parciales no están permitidas.

```json
{
  "resourceType": "Bundle",
  "timestamp": "2024-01-15"
}
```

**Corrección:**

```json
{
  "resourceType": "Bundle",
  "timestamp": "2024-01-15T10:30:00.000+00:00"
}
```

### TYPE_INVALID_URI

El valor debe ser un URI sintácticamente válido según RFC 3986.

### TYPE_INVALID_URL

El valor debe ser una URL sintácticamente válida (un URI que incluye un esquema).

### TYPE_INVALID_UUID

Los UUIDs de FHIR deben coincidir con el formato `urn:uuid:` seguido de un UUID estándar: `urn:uuid:xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx`.

### TYPE_INVALID_OID

Los OIDs de FHIR deben coincidir con el formato `urn:oid:` seguido de un OID válido: `urn:oid:1.2.3.4.5`.

### TYPE_INVALID_ID

Los valores id de FHIR deben coincidir con la regex `[A-Za-z0-9\-\.]{1,64}`.

```json
{
  "resourceType": "Patient",
  "id": "patient id with spaces!"
}
```

**Corrección:**

```json
{
  "resourceType": "Patient",
  "id": "patient-123"
}
```

### TYPE_INVALID_CODE

Un `code`, o un valor de un tipo que deriva de él, tiene al menos un carácter, no tiene espacios en blanco al inicio ni al final, y en su contenido no hay otro espacio en blanco que espacios simples ([datatypes, code](https://hl7.org/fhir/R4/datatypes.html#code)). Espacio en blanco es la propiedad Unicode `White_Space`: tabulación, salto de línea, retorno de carro, salto de página, U+000B, U+0085, el espacio de no separación (U+00A0), U+2028 y los demás espacios Unicode. U+200B y U+FEFF no son espacios en blanco. Un valor que incumple la regla se informa como `TYPE_INVALID_FORMAT`, una vez; no recibe la advertencia `TYPE_STRING_CONTROL_CHARACTER`, y su largo se revisa igual. La regex publicada de `code` también se aplica.

### TYPE_INVALID_BASE64

El valor no es contenido codificado en base64 válido. Los valores base64Binary de FHIR deben contener solo caracteres base64 válidos (A-Z, a-z, 0-9, +, /) con relleno opcional (`=`).

El relleno solo completa el último grupo de cuatro caracteres, con uno o dos `=` (RFC 4648), así que `aGVsbG8=d29ybGQ=` no es válido. Un valor con relleno incorrecto se informa como `TYPE_INVALID_FORMAT`.

### TYPE_INVALID_POSITIVE_INT

Los valores positiveInt de FHIR deben ser enteros mayores que cero (> 0). El rango válido es 1..2,147,483,647. Esto se aplica mediante el patrón regex `[1-9][0-9]*` derivado del StructureDefinition de positiveInt.

**Ejemplo -- recurso inválido:**

```json
{
  "resourceType": "Observation",
  "status": "final",
  "code": {"text": "test"},
  "effectiveTiming": {
    "repeat": {
      "frequency": 0
    }
  }
}
```

`Timing.repeat.frequency` es un positiveInt. El valor `0` no está permitido.

**Corrección:** Usa un valor mayor que cero:

```json
{
  "resourceType": "Observation",
  "status": "final",
  "code": {"text": "test"},
  "effectiveTiming": {
    "repeat": {
      "frequency": 1
    }
  }
}
```

### TYPE_INVALID_UNSIGNED_INT

Los valores unsignedInt de FHIR deben ser enteros no negativos (>= 0). El rango válido es 0..2,147,483,647. Esto se aplica mediante el patrón regex `[0]|([1-9][0-9]*)` derivado del StructureDefinition de unsignedInt.

**Ejemplo -- recurso inválido:**

```json
{
  "resourceType": "Observation",
  "status": "final",
  "code": {"text": "test"},
  "effectiveTiming": {
    "repeat": {
      "frequency": 1,
      "offset": -5
    }
  }
}
```

`Timing.repeat.offset` es un unsignedInt. Los valores negativos no están permitidos.

**Corrección:** Usa un valor no negativo:

```json
{
  "resourceType": "Observation",
  "status": "final",
  "code": {"text": "test"},
  "effectiveTiming": {
    "repeat": {
      "frequency": 1,
      "offset": 30
    }
  }
}
```

### TYPE_STRING_TOO_LONG

Un texto tiene más caracteres de los que admite su tipo primitivo. Una cadena NO DEBE superar 1.048.576 (1024*1024) caracteres ([datatypes, string](https://hl7.org/fhir/R4/datatypes.html#string)); el límite es el `maxLength` que declara la definición de `string`, así que lo tienen `string` y los tipos que derivan de él: `markdown`, `code` e `id`. `uri`, `url`, `canonical`, `oid`, `uuid`, `base64Binary` y `xhtml` no tienen.

La unidad es el carácter, contado como punto de código Unicode, no bytes ni unidades UTF-16: un emoji es un carácter. El validador de HL7 (7.0.11) cuenta unidades UTF-16 y solo revisa `string`.

Solo se juzga un valor escrito como cadena JSON, y solo después de su formato: un valor que no cumple la regex de su tipo recibe únicamente ese error. Es el caso de un `id` de más de 64 caracteres. Un `code` con espacios en blanco que no puede tener recibe los dos errores solo si además cumple la regex publicada de su tipo y supera el límite; uno que la regex rechaza recibe únicamente el error de formato. El `maxLength` que un perfil declara en un elemento no se revisa.

---

### TYPE_STRING_CONTROL_CHARACTER

Un texto tiene un carácter por debajo de U+0020 que no es tabulación (U+0009), salto de línea (U+000A) ni retorno de carro (U+000D). Las cadenas NO DEBERÍAN contenerlos ([datatypes, string](https://hl7.org/fhir/R4/datatypes.html#string)). Se juzgan `string` y los tipos que derivan de él (`markdown`, `code`, `id`); `uri`, `base64Binary` y `xhtml` no derivan de él. El mensaje nombra cada carácter distinto, en orden: `U+0001, U+000C`. Con el modo estricto es un error.

### TYPE_MARKDOWN_CONTROL_CHARACTER

Lo mismo en un `markdown` de R4 o R4B, cuyo contenido NO DEBE tenerlos ([datatypes, markdown](https://hl7.org/fhir/R4/datatypes.html#markdown)). En R5 el markdown sigue las reglas de `string` y recibe la advertencia. Cuenta la versión para la que se escribió la definición de `markdown` de la que deriva el tipo.

Solo se juzga un valor escrito como cadena JSON, y solo si su formato es correcto.

---

## Detalles de Tipos Complejos

### TYPE_WRONG_TYPE

El tipo JSON del valor no coincide con lo que declara el ElementDefinition. Por ejemplo, se encontró una cadena donde se esperaba un objeto (tipo complejo).

```json
{
  "resourceType": "Patient",
  "name": "John Smith"
}
```

`Patient.name` espera un array de objetos `HumanName`, no una cadena.

**Corrección:**

```json
{
  "resourceType": "Patient",
  "name": [
    {
      "text": "John Smith"
    }
  ]
}
```

### TYPE_NOT_ALLOWED

El tipo utilizado para un elemento polimórfico (choice) no está entre los tipos permitidos por el ElementDefinition.

```json
{
  "resourceType": "Observation",
  "valueAddress": {
    "city": "Boston"
  }
}
```

Si el perfil solo permite `valueQuantity`, `valueString` o `valueCodeableConcept`, entonces `valueAddress` no está permitido.

### TYPE_CHOICE_INVALID

Se proporcionó un elemento choice (ej., `value[x]`) pero el validador no puede determinar qué tipo se pretendía. Esto puede ocurrir cuando el sufijo no coincide con ningún nombre de tipo permitido.

{{< callout type="info" >}}
Los elementos choice en FHIR usan el patrón `elementName[x]`, donde `[x]` se reemplaza con el nombre del tipo en PascalCase. Por ejemplo, `valueString`, `valueQuantity`, `valueCodeableConcept`. Los tipos permitidos se listan en `ElementDefinition.type` para ese elemento.
{{< /callout >}}

### TYPE_ATTACHMENT_SIZE_MISMATCH

Attachment.size no es la cantidad de bytes del `data` incluido, antes de codificarlo en base64. Solo se revisa `data`: el validador no descarga `url`.

```json
{
  "resourceType": "Patient",
  "photo": [
    {
      "contentType": "text/plain",
      "data": "aGVsbG8gd29ybGQ=",
      "size": 16
    }
  ]
}
```

`data` contiene `hello world`, que son 11 bytes. En R5 `size` es una cadena (`"11"`).

**Corrección:**

```json
{
  "resourceType": "Patient",
  "photo": [
    {
      "contentType": "text/plain",
      "data": "aGVsbG8gd29ybGQ=",
      "size": 11
    }
  ]
}
```

### TYPE_ATTACHMENT_HASH_MISMATCH

Attachment.hash no es el SHA-1 de los bytes del `data` incluido, escrito en base64. Un hash en hexadecimal tampoco coincide.

```json
{
  "resourceType": "Patient",
  "photo": [
    {
      "contentType": "text/plain",
      "data": "aGVsbG8gd29ybGQ=",
      "hash": "t8j/uPvGfBcTKODo9kNpTo5hszU="
    }
  ]
}
```

**Corrección:**

```json
{
  "resourceType": "Patient",
  "photo": [
    {
      "contentType": "text/plain",
      "data": "aGVsbG8gd29ybGQ=",
      "hash": "Kq5sNclPz7QV2+lfQIuc6R7oRu0="
    }
  ]
}
```

### TYPE_ATTACHMENT_HASH_NOT_CHECKED

La plataforma no permite SHA-1, el algoritmo que FHIR define para `Attachment.hash`, así que un hash de 20 bytes, el largo de un SHA-1, no se comparó con los datos. Uno de otro largo sigue siendo un `TYPE_ATTACHMENT_HASH_MISMATCH`. Ocurre cuando el programa corre en el modo FIPS 140 exclusivo de Go (`GODEBUG=fips140=only`). El recurso no está mal por eso; para comprobar el hash, valídalo sin ese modo.

## URI absolutas

| MessageID | Severidad | Code | Mensaje |
|---|---|---|---|
| `VALUESET_SYSTEM_NOT_ABSOLUTE` | error | `invalid` | the system '{system}' is not an absolute URI |
| `CANONICAL_URL_NOT_ABSOLUTE` | error | `invalid` | the url '{url}' is not an absolute URI |

Una URI absoluta empieza con un esquema y `:` (RFC 3986), como `http://…` o `urn:uuid:…`.

- `VALUESET_SYSTEM_NOT_ABSOLUTE`: el `system` de un `ValueSet.compose.include` o `exclude`, o de un `expansion.contains`, es relativo, como `CodeSystem/c1` o `#c1`. Un sistema de códigos contenido se nombra por su `url`, no por un fragmento.
- `CANONICAL_URL_NOT_ABSOLUTE`: el `url` de un recurso canónico, o de un `Contract`, `Composition` (R5) o `ResearchStudy` (R5), es relativo.

**Corrección:**

```json
{
  "resourceType": "ValueSet",
  "url": "http://example.org/fhir/ValueSet/a",
  "status": "active",
  "compose": { "include": [ { "system": "http://example.org/fhir/CodeSystem/c1" } ] }
}
```
