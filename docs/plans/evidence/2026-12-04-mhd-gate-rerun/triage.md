# Triage de las 167 divergencias de la puerta (07-12-2026)

Fuente: `full-run.tgz` (salidas de gofhir `1494228` y de HL7 7.0.4 por Bundle) y `triage-dump.txt` (un ejemplo por grupo,
con los errores de los dos lados). Grupos por ID del informe (`report.md`).

| Clase | Grupos (N) | Total | Qué es | Acción |
|---|---|---|---|---|
| Deliberada, contenidos (#229) | 01 `RES_ID_Missing` (44), 02 `CONTAINED_ORPHAN_DOM3` (26) | 70 | plan del 2c, §1 | marcar en el harness |
| Deliberada, `fullUrl` (#163) | 06 `Entry_NoFullUrl` (12), 03 `NotSlice` por `fullUrl` (12 de 17), 10 `Minimum_SLICE` (5), 13 `FullUrl_Missing` (2) | 31 | HL7 exige `fullUrl` en un POST de una transaction | marcar en el harness; el 13 (referencia relativa desde la entry sin `fullUrl`) falta verificarlo contra bundle.html |
| Mismo hallazgo, otro ID | 05 `PATTERN_ITEM_UNMATCHED` (12), 07 `FIXED_VALUE_MISSING` (11) | 23 | el `pattern` de un CodeableConcept sin `coding`: HL7 lo da como `Terminology_TX_Coding_Count` («Expected 1 but found 0 coding elements»), que el harness cuenta como terminología | equivalencia en el harness |
| Primitivo con tipo JSON equivocado | 08 `SLICING_NO_MATCH` (9), 11 `SLICING_CARDINALITY_MIN` (3), 09 `DT_Identifier_System` (5), 03 `NotSlice` por tipo (5) | 22 | los dos dan «the primitive value must be a string»; HL7 sigue validando el valor (como texto) y la entry calza su slice; gofhir lo descarta y la entry deja de calzar | **incremento**: revisión previa (qué valor conserva HL7, qué dice json.html) |
| Objeto donde va un arreglo | 04 `ele-1` (16) | 16 | HL7 envuelve el objeto como `[0]` y evalúa `ele-1` (sin hijos reconocidos); gofhir da `ARRAY_EXPECTED` y el elemento desconocido, sin `ele-1` | **incremento** (cascada; a medir) |
| `fullUrl` con `urn:uuid:` inválido | 16 `DT_UUID_Valid` (1) | 1 | HL7 valida el formato del UUID; gofhir no | **incremento** chico |
| Extensión con url desconocida | 15 `EXT_Unknown_NotHere` (1) | 1 | HL7 la rechaza (dominio de un IG cargado); gofhir solo da el `min` del slice | revisión previa |
| Bundle sin `type` | 12 `ENTRY_FULLURL_REQUIRED` (2) | 2 | sin `type`, HL7 exige `fullUrl` como si no fuera transaction; gofhir solo da el `type` faltante | decidir (cascada de un `type` ausente) |
| Arreglo vacío de primitivos en un contenido | 14 `STRUCTURE_ARRAY_EMPTY` (1) | 1 | `"given": []` en `contained[2]`: HL7 no dice nada (sí lo dice con `coding: []`); json.html lo prohíbe | sondear HL7; probable defecto suyo |

Suma: 70 + 31 + 23 + 22 + 16 + 1 + 1 + 2 + 1 = 167.
