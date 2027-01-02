---
title: "Type Errors"
linkTitle: "Types"
description: "Errors related to primitive type format validation and complex type mismatches."
weight: 3
---

Type errors occur when a value does not conform to the expected FHIR data type. This includes primitive type format violations (e.g., an invalid date string) and complex type mismatches (e.g., providing a string where an object is expected). Type validation rules are derived from the `ElementDefinition.type` array in the StructureDefinition.

## Primitive Type Errors

These errors occur when a value does not match the format rules for its declared primitive type.

| ID | Severity | Message |
|----|----------|---------|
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

## Complex Type Errors

These errors occur when the type of an element does not match what the StructureDefinition allows.

| ID | Severity | Message |
|----|----------|---------|
| `TYPE_WRONG_TYPE` | error | Element '{path}' has wrong type. Expected {expected}, got {type} |
| `TYPE_NOT_ALLOWED` | error | Type '{type}' is not allowed for element '{path}' |
| `TYPE_CHOICE_INVALID` | error | Cannot determine type for choice element '{path}' |
| `TYPE_ATTACHMENT_SIZE_MISMATCH` | error | Attachment.size is {stated}, but its data has {actual} bytes |
| `TYPE_ATTACHMENT_HASH_MISMATCH` | error | Attachment.hash is '{stated}', but the SHA-1 of its data is {actual} |
| `TYPE_ATTACHMENT_HASH_NOT_CHECKED` | warning | Attachment.hash cannot be checked: {reason} |

---

## Primitive Type Details

### TYPE_INVALID_BOOLEAN

FHIR booleans must be the JSON literal values `true` or `false`. Strings like `"true"` or numbers like `1` are not valid.

```json
{
  "resourceType": "Patient",
  "active": "yes"
}
```

**Fix:** Use the JSON boolean literal:

```json
{
  "resourceType": "Patient",
  "active": true
}
```

### TYPE_INVALID_INTEGER

FHIR integers must be JSON numbers with no fractional component. The valid range is -2,147,483,648 to 2,147,483,647 (32-bit signed integer).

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

FHIR decimals must be valid JSON numbers or strings representing decimal values. Scientific notation is not permitted.

```json
{
  "resourceType": "Observation",
  "valueQuantity": {
    "value": "1.5e2"
  }
}
```

### TYPE_INVALID_DATE

FHIR dates must match the format `YYYY`, `YYYY-MM`, or `YYYY-MM-DD`.

```json
{
  "resourceType": "Patient",
  "birthDate": "01/15/1990"
}
```

**Fix:**

```json
{
  "resourceType": "Patient",
  "birthDate": "1990-01-15"
}
```

### TYPE_INVALID_DATETIME

FHIR dateTime values must match one of: `YYYY`, `YYYY-MM`, `YYYY-MM-DD`, or `YYYY-MM-DDThh:mm:ss+zz:zz`. When a time is included, a timezone offset is required.

```json
{
  "resourceType": "Observation",
  "effectiveDateTime": "2024-01-15 10:30:00"
}
```

**Fix:**

```json
{
  "resourceType": "Observation",
  "effectiveDateTime": "2024-01-15T10:30:00+00:00"
}
```

### TYPE_INVALID_INSTANT

FHIR instant values must include a full date, time with seconds, and timezone offset: `YYYY-MM-DDThh:mm:ss.sss+zz:zz`. Unlike dateTime, partial dates are not permitted.

```json
{
  "resourceType": "Bundle",
  "timestamp": "2024-01-15"
}
```

**Fix:**

```json
{
  "resourceType": "Bundle",
  "timestamp": "2024-01-15T10:30:00.000+00:00"
}
```

### TYPE_INVALID_URI

The value must be a syntactically valid URI according to RFC 3986.

### TYPE_INVALID_URL

The value must be a syntactically valid URL (a URI that includes a scheme).

### TYPE_INVALID_UUID

FHIR UUIDs must match the format `urn:uuid:` followed by a standard UUID: `urn:uuid:xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx`.

### TYPE_INVALID_OID

FHIR OIDs must match the format `urn:oid:` followed by a valid OID: `urn:oid:1.2.3.4.5`.

### TYPE_INVALID_ID

FHIR id values must match the regex `[A-Za-z0-9\-\.]{1,64}`.

```json
{
  "resourceType": "Patient",
  "id": "patient id with spaces!"
}
```

**Fix:**

```json
{
  "resourceType": "Patient",
  "id": "patient-123"
}
```

### TYPE_INVALID_CODE

A `code`, or a value of a type that derives from it, has at least one character, no leading or trailing white space, and no white space other than single spaces in its contents ([datatypes, code](https://hl7.org/fhir/R4/datatypes.html#code)). White space is the Unicode property `White_Space`: tab, line feed, carriage return, form feed, U+000B, U+0085, the no-break space (U+00A0), U+2028 and the other Unicode spaces. U+200B and U+FEFF are not white space. A value that breaks the rule is reported as `TYPE_INVALID_FORMAT`, once; it has no `TYPE_STRING_CONTROL_CHARACTER` warning, and its length is still checked. The published regex of `code` is applied too.

### TYPE_INVALID_BASE64

The value is not valid base64-encoded content. FHIR base64Binary values must contain only valid base64 characters (A-Z, a-z, 0-9, +, /) with optional padding (`=`).

Padding only completes the last group of four characters, with one or two `=` (RFC 4648), so `aGVsbG8=d29ybGQ=` is not valid. A badly padded value is reported as `TYPE_INVALID_FORMAT`.

### TYPE_INVALID_POSITIVE_INT

FHIR positiveInt values must be integers greater than zero (> 0). The valid range is 1..2,147,483,647. This is enforced via the regex pattern `[1-9][0-9]*` derived from the positiveInt StructureDefinition.

**Example -- invalid resource:**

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

`Timing.repeat.frequency` is a positiveInt. The value `0` is not allowed.

**Fix:** Use a value greater than zero:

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

FHIR unsignedInt values must be non-negative integers (>= 0). The valid range is 0..2,147,483,647. This is enforced via the regex pattern `[0]|([1-9][0-9]*)` derived from the unsignedInt StructureDefinition.

**Example -- invalid resource:**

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

`Timing.repeat.offset` is an unsignedInt. Negative values are not allowed.

**Fix:** Use a non-negative value:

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

A text has more characters than its primitive type allows. Strings SHALL NOT exceed 1,048,576 (1024*1024) characters ([datatypes, string](https://hl7.org/fhir/R4/datatypes.html#string)); the limit is the `maxLength` that the definition of `string` declares, so `string` and the types that derive from it have it: `markdown`, `code` and `id`. `uri`, `url`, `canonical`, `oid`, `uuid`, `base64Binary` and `xhtml` have none.

The unit is characters, counted as Unicode code points, not bytes or UTF-16 units: an emoji is one character. The HL7 validator (7.0.11) counts UTF-16 units and checks only `string`.

Only a value written as a JSON string is judged, and only after its format: a value that does not match the regex of its type gets that error alone. An `id` over 64 characters is such a case. A `code` with white space it may not have gets both errors only if it also matches the published regex of its type and is over the limit; one that the regex rejects gets the format error alone. The `maxLength` that a profile declares on an element is not checked.

---

### TYPE_STRING_CONTROL_CHARACTER

A text has a character below U+0020 other than tab (U+0009), line feed (U+000A) and carriage return (U+000D). Strings SHOULD not contain them ([datatypes, string](https://hl7.org/fhir/R4/datatypes.html#string)). `string` and the types that derive from it (`markdown`, `code`, `id`) are judged; `uri`, `base64Binary` and `xhtml` do not derive from it. The message names each different character, in order: `U+0001, U+000C`. With strict mode it is an error.

### TYPE_MARKDOWN_CONTROL_CHARACTER

The same in a `markdown` of R4 or R4B, whose content SHALL NOT have them ([datatypes, markdown](https://hl7.org/fhir/R4/datatypes.html#markdown)). In R5 markdown follows the rules of `string` and gets the warning. What counts is the version the definition of `markdown` that the type derives from was written for.

Only a value written as a JSON string is judged, and only if its format is right.

---

## Complex Type Details

### TYPE_WRONG_TYPE

The JSON type of the value does not match what the ElementDefinition declares. For example, a string was found where an object (complex type) was expected.

```json
{
  "resourceType": "Patient",
  "name": "John Smith"
}
```

`Patient.name` expects an array of `HumanName` objects, not a string.

**Fix:**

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

The type used for a polymorphic (choice) element is not among the types permitted by the ElementDefinition.

```json
{
  "resourceType": "Observation",
  "valueAddress": {
    "city": "Boston"
  }
}
```

If the profile only allows `valueQuantity`, `valueString`, or `valueCodeableConcept`, then `valueAddress` is not permitted.

### TYPE_CHOICE_INVALID

A choice element (e.g., `value[x]`) was provided but the validator cannot determine which type was intended. This can happen when the suffix does not match any allowed type name.

{{< callout type="info" >}}
Choice elements in FHIR use the pattern `elementName[x]`, where `[x]` is replaced with the type name in PascalCase. For example, `valueString`, `valueQuantity`, `valueCodeableConcept`. The allowed types are listed in `ElementDefinition.type` for that element.
{{< /callout >}}

### TYPE_ATTACHMENT_SIZE_MISMATCH

Attachment.size is not the number of bytes of the inline `data`, before base64 encoding. Only `data` is checked: the validator does not fetch `url`.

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

`data` holds `hello world`, which is 11 bytes. In R5 `size` is a string (`"11"`).

**Fix:**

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

Attachment.hash is not the SHA-1 of the bytes of the inline `data`, written in base64. A hash in hexadecimal is a mismatch too.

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

**Fix:**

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

The platform does not allow SHA-1, the algorithm that FHIR defines for `Attachment.hash`, so a hash of 20 bytes, the length of a SHA-1, was not compared with the data. One of another length is still a `TYPE_ATTACHMENT_HASH_MISMATCH`. It happens when the program runs in Go's FIPS 140-only mode (`GODEBUG=fips140=only`). The resource is not wrong for it; validate it without that mode to have the hash checked.

## Absolute URIs

| MessageID | Severity | Code | Message |
|---|---|---|---|
| `VALUESET_SYSTEM_NOT_ABSOLUTE` | error | `invalid` | the system '{system}' is not an absolute URI |
| `CANONICAL_URL_NOT_ABSOLUTE` | error | `invalid` | the url '{url}' is not an absolute URI |

An absolute URI starts with a scheme and `:` (RFC 3986), as `http://…` or `urn:uuid:…`.

- `VALUESET_SYSTEM_NOT_ABSOLUTE`: the `system` of a `ValueSet.compose.include` or `exclude`, or of an `expansion.contains`, is relative, such as `CodeSystem/c1` or `#c1`. A contained code system is named by its `url`, not by a fragment.
- `CANONICAL_URL_NOT_ABSOLUTE`: the `url` of a canonical resource, or of a `Contract`, `Composition` (R5) or `ResearchStudy` (R5), is relative.

**Fix:**

```json
{
  "resourceType": "ValueSet",
  "url": "http://example.org/fhir/ValueSet/a",
  "status": "active",
  "compose": { "include": [ { "system": "http://example.org/fhir/CodeSystem/c1" } ] }
}
```
