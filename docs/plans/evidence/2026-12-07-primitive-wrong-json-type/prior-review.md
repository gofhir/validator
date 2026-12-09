# Primitivo con el tipo JSON equivocado: revisión previa (paso 1, 07-12-2026)

Origen: triage de la puerta de mhd (`../2026-12-04-mhd-gate-rerun/triage.md`): 22 divergencias (grupos 08, 09, 11 y
parte del 03).

## Especificación

- json.html (R4 §2.6.2, R5 §2.1.6.4): los primitivos van como string JSON, salvo `boolean` (true/false) e `integer`,
  `decimal`, `positiveInt`, `unsignedInt` (número JSON). Otro tipo JSON no es FHIR válido.
- Nada dice qué valor se valida después, ni si el error de sintaxis cuenta al decidir un slice: decisión de
  implementación.

## Sondas (`probes/`: 22 casos × R4, R4B, R5; HL7 7.0.8 `hl7-*.json` y `summary-hl7.txt`; gofhir `1494228` en `gofhir-main.txt`)

**HL7 informa el error de tipo y sigue validando el texto del valor** (el número `42` como `"42"`, `true` como
`"true"`, `"2"` como el entero 2). gofhir se detiene en el error de tipo.

| Caso | HL7 7.0.8 (además del error de tipo) | gofhir |
|---|---|---|
| `gender: 42`, `gender: true` | el valor `'42'`/`'true'` no está en el value set requerido | nada |
| `identifier.system: 42` | «Identifier.system must be an absolute reference» | nada |
| `birthDate: 2020.5`, `deceasedDateTime: 12` | «Not a valid date format: '2020.5'», «… date/time … '12'» | nada |
| `active: 1`, `active: "yes"` | «Boolean values must be 'true' or 'false'» | nada |
| `multipleBirthInteger: "dos"` | «The value 'dos' is not a valid integer» | nada |
| `birthDate: 2020`, `id: 42`, `active: "true"`, `multipleBirthInteger: "2"`, `family: 42` | nada más (el texto es válido) | igual |
| `generalPractitioner.reference: 42` | nada más (`ref-1` pasa con `'42'`) | **`ref-1` falla** («could not be evaluated» en R4) |
| `valueString: 42` en una extensión | nada más | igual |
| objeto o arreglo donde va un primitivo | otro mensaje, y `ele-1` en el padre que queda vacío | sin `ele-1` (es el grupo 04, aparte) |

Igual en las tres versiones, salvo el `ele-1` duplicado de R4B en el padre y el texto de `ref-1`.

**Slicing** (`gate-cases/`, `gofhir-gate-cases.txt`, con `ihe.iti.mhd#4.2.5`): en `mut-type-000` (un `system` `42` en
el DocumentReference), gofhir da `SLICING_NO_MATCH` en la entry; con `"42"` (string) la entry calza. HL7 no da
`NotSlice` en ese caso: su error de tipo es del parser y no cuenta al decidir el slice. Donde el texto sí rompe una
regla (`mut-type-013`, `DT_Identifier_System`), HL7 da `NotSlice` también. Lo mismo explica `SLICING_CARDINALITY_MIN`.

## `gofhir/server`

No tiene un validador de tipos JSON de primitivos propio (`grep`): nada que tomar.

## Dónde va

`pkg/primitive` (`validatePrimitiveValue`, `primitive.go:448`): hoy informa `TYPE_WRONG_JSON_TYPE` y retorna. El resto
de las fases (binding, formato, chequeos por tipo, FHIRPath) lee el valor JSON tal cual. El slicing decide con
`conformer.Conforms` (`pkg/validator/slicematch.go:245`), que cuenta cualquier error.

## Para el plan (decisiones del usuario)

1. **¿Seguir validando el texto del valor, como HL7?** Binding, formato del tipo, chequeos por tipo y FHIRPath sobre
   el literal JSON como string (y un string de un booleano o número, leído como tal). Es lo que hace HL7 y lo que da
   una validación útil de un dato mal serializado.
2. **¿El error de tipo cuenta al decidir un slice?** HL7: no (es sintaxis, no contenido). Si gofhir sigue a HL7, la
   entry calza y lo demás (cardinalidad del slice) no se dispara en cascada.
3. Objeto o arreglo donde va un primitivo (`ele-1` en el padre, grupo 04): incremento aparte.
