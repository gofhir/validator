# Puerta de gofhir/validator: resultado (04-12-2026 09:39)

- Corpus: 1366 Bundles (70 publicaciones válidas, 70 reemplazos válidos, 1226 mutados: map[break:70 dangling:70 drop:70 dropall:946 type:70]).
- Oráculo: validator_cli 7.0.4, `-version 4.0.1 -ig ihe.iti.mhd#4.2.5 -tx n/a -no-http-access`, 3 corridas de JVM en 71 s; el validador oficial lanzó una excepción con 2 Bundles (excluidos de la comparación).
- Comparados: 1364 Bundles. Omitidos: 2.
- Errores conocidos del PATCH (IHE/ITI.MHD#288), iguales en los dos y fuera de la comparación: 1603 (3 por reemplazo).
- Bundles válidos con algún error distinto de los conocidos: 0.
- Bundles que uno acepta y el otro rechaza (sin terminología): 14.
- Terminología (clasificada aparte, no bloquea): 22 diferencias.

## Medidas de gofhir

| Medida | Valor | Umbral |
|---|---|---|
| Carga de los packages | 1000 ms | |
| p50 por Bundle | 4.3 ms | |
| p95 por Bundle (todos) | 5.6 ms | < 200 ms |
| p95 por Bundle (válidos) | 6.1 ms | |
| p99 / máximo | 6.9 / 188.8 ms | |
| RSS tras cargar (con GC y devolución al SO) | 269 MiB | < 300 MiB |
| RSS al terminar el corpus (con GC y devolución al SO) | 402 MiB | < 300 MiB |
| RSS máximo del proceso (incluye la carga) | 402 MiB | informativo |

Curva de RSS (con GC y devolución al SO) cada 100 Bundles validados: 0:269 100:381 200:388 300:390 400:390 500:392 600:392 700:392 800:394 900:395 1000:398 1100:398 1200:401 1300:402.

## Comparación por categoría (errores únicos por Bundle)

| Categoría | Coinciden | Divergen |
|---|---|---|
| structure | 387 | 23 |
| cardinality | 612 | 8 |
| profile | 804 | 50 |
| reference | 327 | 86 |
| terminology | 34 | 0 |

Divergencias totales (sin terminología): 167, en 16 grupos.

## Grupos de divergencias

| Lado | Categoría | Mensaje | N | Ejemplo | Cambio sobre un Bundle válido |
|---|---|---|---|---|---|
| oracle-only | reference | `Resource_RES_ID_Missing` | 44 | `divergences/01-mut-break-013.json` | break: romper .entry[0].resource.contained[0].resourceType |
| oracle-only | reference | `CONTAINED_ORPHAN_DOM3` | 26 | `divergences/02-mut-break-013.json` | break: romper .entry[0].resource.contained[0].resourceType |
| oracle-only | profile | `Validation_VAL_Profile_NotSlice` | 17 | `divergences/03-mut-drop-060.json` | drop: quitar .entry[1].fullUrl |
| oracle-only | structure | `http://hl7.org/fhir/StructureDefinition/Element#ele-1` | 16 | `divergences/04-mut-type-011.json` | type: cambiar tipo .entry[1].resource.context.facilityType.coding |
| gofhir-only | profile | `PATTERN_ITEM_UNMATCHED` | 12 | `divergences/05-mut-drop-036.json` | drop: quitar .entry[0].resource.code.coding[0] |
| oracle-only | reference | `Bundle_BUNDLE_Entry_NoFullUrl` | 12 | `divergences/06-mut-drop-060.json` | drop: quitar .entry[1].fullUrl |
| gofhir-only | profile | `FIXED_VALUE_MISSING` | 11 | `divergences/07-mut-dropall-0008.json` | dropall: quitar .entry[0].resource.code.coding |
| gofhir-only | profile | `SLICING_NO_MATCH` | 9 | `divergences/08-mut-type-000.json` | type: cambiar tipo .entry[1].resource.identifier[0].type.coding[0].system |
| oracle-only | structure | `Type_Specific_Checks_DT_Identifier_System` | 5 | `divergences/09-mut-type-013.json` | type: cambiar tipo .entry[0].resource.extension[1].valueIdentifier.system |
| oracle-only | cardinality | `Validation_VAL_Profile_Minimum_SLICE` | 5 | `divergences/10-mut-dropall-0002.json` | dropall: quitar .entry[0].fullUrl |
| gofhir-only | cardinality | `SLICING_CARDINALITY_MIN` | 3 | `divergences/11-mut-type-004.json` | type: cambiar tipo .entry[0].resource.contained[0].identifier[0].value |
| oracle-only | reference | `BUNDLE_BUNDLE_ENTRY_FULLURL_REQUIRED` | 2 | `divergences/12-mut-dropall-0744.json` | dropall: quitar .type |
| oracle-only | reference | `Bundle_BUNDLE_FullUrl_Missing` | 2 | `divergences/13-mut-dropall-0607.json` | dropall: quitar .entry[1].fullUrl |
| gofhir-only | structure | `STRUCTURE_ARRAY_EMPTY` | 1 | `divergences/14-mut-dropall-0292.json` | dropall: quitar .entry[1].resource.contained[2].name[0].given[0] |
| oracle-only | profile | `Extension_EXT_Unknown_NotHere` | 1 | `divergences/15-mut-break-020.json` | break: romper .entry[0].resource.extension[0].url |
| oracle-only | structure | `Type_Specific_Checks_DT_UUID_Valid` | 1 | `divergences/16-mut-break-016.json` | break: romper .entry[0].fullUrl |

## Detalle de un ejemplo por grupo

1. `Resource_RES_ID_Missing` oracle-only reference en `reference|Bundle.entry[0].resource.contained[0]`: Resource requires an id, but none is present
2. `CONTAINED_ORPHAN_DOM3` oracle-only reference en `reference|dom-3|Bundle.entry[0].resource`: The contained resource 'null' is not referenced to from elsewhere in the containing resource nor does it refer to the containing resource (dom-3)
3. `Validation_VAL_Profile_NotSlice` oracle-only profile en `profile|Bundle.entry[1]`: This element does not match any known slice defined in the profile https://profiles.ihe.net/ITI/MHD/StructureDefinition/IHE.MHD.Comprehensive.ProvideBundle|4.2.5 and slicing is CLOSED: Bundle.entry[1]: Does not match slice 'SubmissionSet' (discriminator: resource.conformsTo('https://profiles.ihe.net...
4. `http://hl7.org/fhir/StructureDefinition/Element#ele-1` oracle-only structure en `structure|empty|Bundle.entry[1]`: Constraint failed: ele-1: 'All FHIR elements must have a @value or children' (defined in http://hl7.org/fhir/StructureDefinition/Element)
5. `PATTERN_ITEM_UNMATCHED` gofhir-only profile en `profile|Bundle.entry[0].resource.code`: No item of 'coding' matches {"code":"submissionset","system":"https://profiles.ihe.net/ITI/MHD/CodeSystem/MHDlistTypes"}, which the profile's pattern requires
6. `Bundle_BUNDLE_Entry_NoFullUrl` oracle-only reference en `reference|Bundle.entry[1]`: Bundle entry missing fullUrl
7. `FIXED_VALUE_MISSING` gofhir-only profile en `profile|Bundle.entry[0].resource.code.coding`: Missing element 'coding', which the profile requires to be [{"code":"submissionset","system":"https://profiles.ihe.net/ITI/MHD/CodeSystem/MHDlistTypes"}]
8. `SLICING_NO_MATCH` gofhir-only profile en `profile|Bundle.entry[1]`: Element does not match any defined slice (slicing rules are 'closed')
9. `Type_Specific_Checks_DT_Identifier_System` oracle-only structure en `structure|Bundle.entry[0].resource.extension[1].value[x]`: Identifier.system must be an absolute reference, not a local reference
10. `Validation_VAL_Profile_Minimum_SLICE` oracle-only cardinality en `cardinality|Bundle.entry:SubmissionSet`: Slice 'Bundle.entry:SubmissionSet': a matching slice is required, but not found (from https://profiles.ihe.net/ITI/MHD/StructureDefinition/IHE.MHD.Comprehensive.ProvideBundle|4.2.5). Note that other slices are allowed in addition to this required slice
11. `SLICING_CARDINALITY_MIN` gofhir-only cardinality en `cardinality|Bundle.entry:SubmissionSet`: Minimum cardinality of 'Bundle.entry:SubmissionSet' is 1, but found 0
12. `BUNDLE_BUNDLE_ENTRY_FULLURL_REQUIRED` oracle-only reference en `reference|Bundle.entry[2]`: Except for transactions and batches, each entry in a Bundle must have a fullUrl which is the identity of the resource in the entry
13. `Bundle_BUNDLE_FullUrl_Missing` oracle-only reference en `reference|Bundle.entry[1].resource.relatesTo[0].target`: Relative Reference appears inside Bundle whose entry is missing a fullUrl
14. `STRUCTURE_ARRAY_EMPTY` gofhir-only structure en `structure|empty|Bundle.entry[1]`: 'given' is an empty array: a property with no values must be omitted
15. `Extension_EXT_Unknown_NotHere` oracle-only profile en `profile|Bundle.entry[0].resource.extension[0]`: The extension https://profiles.ihe.net/ITI/MHD/StructureDefinition/ihe-designationType-roto could not be found so is not allowed here
16. `Type_Specific_Checks_DT_UUID_Valid` oracle-only structure en `structure|Bundle.entry[0].fullUrl`: UUIDs must be valid and lowercase (049bbc96-c34a-4d2e-9364-fc324dede0f7-roto)

## Bundles omitidos

- mut-dropall-0728.json (dropall: quitar .entry[2].resource.parameter[0].name): el oráculo lanza una excepción: Validation Infrastructure fail validating org.hl7.fhir.validation.ValidatorUtils$SourceFile@5e77e9d2: Cannot invoke "Object.hashCode()" because "pk" is null
- mut-dropall-0929.json (dropall: quitar .entry[2].resource.parameter[0].name): el oráculo lanza una excepción: Validation Infrastructure fail validating org.hl7.fhir.validation.ValidatorUtils$SourceFile@63143b83: Cannot invoke "Object.hashCode()" because "pk" is null

## Veredicto

NO ADOPTA: 167 divergencias (16 grupos), p95 5.6 ms (cumple), RSS 402 MiB (no cumple), 0 identificadores sin clasificar.
