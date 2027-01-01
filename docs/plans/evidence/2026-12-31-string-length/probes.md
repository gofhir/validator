# #304: results of both validators

HL7 `validator_cli` 7.0.11, `-tx n/a`; this library at `60747a87` (`bin/gv`). 48 inputs per version, 39 of them about 1 MB or more. N = 1048576.

- Reproduce: `run.sh S OUT 4.0.1 4.3.0 5.0.0` (generates the inputs in OUT with `gen.py`, runs both), then `table.py OUT`. OUT is about 60 MB per version: delete it.
- Only the small inputs and the profiles are kept here. [published.md](published.md) has the counts over the package cache.
- Left out of the table: information messages, `dom-6` and the messages about the unknown probe extension.
- HL7's text for `Type_Specific_Checks_DT_String_Length` is "value is longer than permitted maximum length of 1 MB (1048576 bytes)". It says bytes and counts UTF-16 units.
- `astral-n`: n times U+1F600 (one code point, two UTF-16 units, four UTF-8 bytes). `combining`: `e` + U+0301, N+1 code points.
- `@Patient.extension[0].value.ofType(canonical)`: an error on the `example.net` URL, not on the length.

| Probe | Version | HL7 7.0.11 | This library |
|---|---|---|---|
| eid-backbone-1048575 | all | - | - |
| eid-backbone-1048576 | all | - | - |
| eid-backbone-1048577 | all | error/invalid Type_Specific_Checks_DT_String_Length @Location.position.id | - |
| eid-datatype | 4.0.1 | error/invalid Type_Specific_Checks_DT_String_Length @Patient.name[0].id | - |
| eid-datatype | 4.3.0, 5.0.0 | error/invalid Type_Specific_Checks_DT_ID_Valid @Patient.name[0].id | error/value Value 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa...' does not match expected format for type id @Patient.name[0].id |
| eid-extension | 4.0.1 | error/invalid Type_Specific_Checks_DT_String_Length @Patient.extension[0].id | - |
| eid-extension | 4.3.0, 5.0.0 | error/invalid Type_Specific_Checks_DT_ID_Valid @Patient.extension[0].id | error/value Value 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa...' does not match expected format for type id @Patient.extension[0].id |
| eid-primitive | all | error/invalid Type_Specific_Checks_DT_String_Length @Patient.birthDate.id | - |
| id-type-backbone | all | - | - |
| id-type-backbone-65 | all | - | - |
| id-type-datatype | 4.0.1 | - | - |
| id-type-datatype | 4.3.0, 5.0.0 | error/invalid Type_Specific_Checks_DT_ID_Valid @Patient.name[0].id | error/value Value 'a_b' does not match expected format for type id @Patient.name[0].id |
| id-type-datatype-65 | 4.0.1 | - | - |
| id-type-datatype-65 | 4.3.0, 5.0.0 | error/invalid Type_Specific_Checks_DT_ID_Valid @Patient.name[0].id | error/value Value 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa...' does not match expected format for type id @Patient.name[0].id |
| id-type-extension | 4.0.1 | - | - |
| id-type-extension | 4.3.0, 5.0.0 | error/invalid Type_Specific_Checks_DT_ID_Valid @Patient.extension[0].id | error/value Value 'a_b' does not match expected format for type id @Patient.extension[0].id |
| pos-array | all | error/invalid Type_Specific_Checks_DT_String_Length @Patient.name[0].given[1] | - |
| pos-bundle | all | error/invalid Type_Specific_Checks_DT_String_Length @Bundle.entry[0].resource/*Patient/null*/.name[0].family | - |
| pos-contained | all | error/invalid Type_Specific_Checks_DT_String_Length @Patient.contained[0]/*Patient/c*/.name[0].family | - |
| pos-contentref | all | error/invalid Type_Specific_Checks_DT_String_Length @Questionnaire.item[0].item[0].item[0].text | - |
| pos-nested-ext | all | error/invalid Type_Specific_Checks_DT_String_Length @Patient.extension[0].extension[0].value.ofType(string) | - |
| pos-parameters | all | error/invalid Type_Specific_Checks_DT_String_Length @Parameters.parameter[0].value.ofType(string) | - |
| pos-primitive-ext | all | error/invalid Type_Specific_Checks_DT_String_Length @Patient.birthDate.extension[0].value.ofType(string) | - |
| prof-family3-3 | all | - | - |
| prof-family3-4 | all | error/invalid Type_Specific_Checks_DT_Primitive_Length @Patient.name[0].family | - |
| prof-family3-astral-2cp-3u | all | - | - |
| prof-family3-astral-3cp-4u | all | error/invalid Type_Specific_Checks_DT_Primitive_Length @Patient.name[0].family | - |
| prof-familybig-1048577 | all | error/invalid Type_Specific_Checks_DT_String_Length @Patient.name[0].family | - |
| rid | all | error/invalid Resource_RES_ID_Malformed_Length @Patient.id | error/value Value 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa...' does not match expected format for type id @Patient.id |
| string-2byte-1048576 | all | - | - |
| string-2byte-1048577 | all | error/invalid Type_Specific_Checks_DT_String_Length @Patient.name[0].family | - |
| string-ascii-1048575 | all | - | - |
| string-ascii-1048576 | all | - | - |
| string-ascii-1048577 | all | error/invalid Type_Specific_Checks_DT_String_Length @Patient.name[0].family | - |
| string-astral-1048576 | all | error/invalid Type_Specific_Checks_DT_String_Length @Patient.name[0].family | - |
| string-astral-1048577 | all | error/invalid Type_Specific_Checks_DT_String_Length @Patient.name[0].family | - |
| string-astral-524288 | all | - | - |
| string-astral-524289 | all | error/invalid Type_Specific_Checks_DT_String_Length @Patient.name[0].family | - |
| string-astral-escaped-524289 | all | error/invalid Type_Specific_Checks_DT_String_Length @Patient.name[0].family | - |
| string-combining-1048577 | all | error/invalid Type_Specific_Checks_DT_String_Length @Patient.name[0].family | - |
| string-trailing-space-1048577 | all | error/invalid Type_Specific_Checks_DT_String_Length @Patient.name[0].family<br>warning/invalid Type_Specific_Checks_DT_String_WS @Patient.name[0].family | - |
| two-values | all | error/invalid Type_Specific_Checks_DT_String_Length @Patient.name[0].family<br>error/invalid Type_Specific_Checks_DT_String_Length @Patient.name[0].given[0] | - |
| type-base64 | all | - | - |
| type-canonical | all | error/invalid TYPE_SPECIFIC_CHECKS_DT_URL_EXAMPLE @Patient.extension[0].value.ofType(canonical) | - |
| type-code | all | - | - |
| type-id | all | error/invalid Type_Specific_Checks_DT_ID_Valid @Patient.extension[0].value.ofType(id) | error/value Value 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa...' does not match expected format for type id @Patient.extension[0].valueId |
| type-markdown | all | - | - |
| type-markdown-N | all | - | - |
| type-oid | all | - | - |
| type-string | all | error/invalid Type_Specific_Checks_DT_String_Length @Patient.extension[0].value.ofType(string) | - |
| type-uri | all | - | - |
| type-url | all | - | - |
| type-xhtml | all | - | - |

## Cost (Go microbenchmark, 12 cores, not the library)

| Operation | Time |
|---|---|
| Length check of a short text (`len` only) | 0.36 ns |
| Published regex of `string` on a short text (already run today) | 167 ns |
| Length check of N+1 ASCII characters | 0.27 ms |
| Length check of N emoji (4 MB) | 2.0 ms |
| Published regex on 1 MB: `string` R4 / `string` R5 / `code` (already run today) | 7.3 / 5.4 / 9.5 ms |

No allocations in the length check. Whole run of the 48 inputs, loading included: this library 1.7 to 2.0 s; HL7 2 s of validation after 3.6 to 5.9 s of loading.
