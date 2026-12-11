# Revisión previa: «Identifier.system must be an absolute reference» (09-12-2026)

Origen: grupo 09 de la puerta de mhd (`DT_Identifier_System`, 5) y el caso `mut-type-013`, con `"system": 42`. HL7
informa el error; gofhir no tiene la regla.

## Especificación

- R4 y R4B, `Identifier.system`: «Establishes the namespace for the value - that is, a URL that describes a set values that
  are unique.»
- R5, `Identifier.system`: «… that is, an **absolute** URL that describes a set values that are unique.»
- En las tres versiones el tipo es `uri`, sin `constraint`. Ninguna definición expresa la regla de forma computable: sale del
  texto de la definición, así que necesita un ADR (regla 5).
- R5 agrega `ident-1` (warning: un Identifier sin `value`), que es otra regla y ya sale del snapshot.

## gofhir/server (congelado)

No tiene la regla. Las apariciones de `Identifier.system` son del MDM (`internal/mdm`), sin validación. **Descartar:** no hay
nada que tomar.

## HL7 7.0.8 (medido)

Las sondas están en `probes/in/` (33 × R4, R4B y R5) y la salida en `probes/summary-hl7.txt`; se arman con `probes/sum.py`.
**El resultado es igual en las tres versiones**, así que HL7 aplica el texto de R5 también a R4 y R4B. El error va en el
Identifier, no en `.system`: «Identifier.system must be an absolute reference, not a local reference».

- **Acepta:** `http://…`, `https://…`, `urn:oid:…`, `urn:uuid:…`, `urn:mhd:node`, `http:example` (sin `//`), y un Identifier
  sin `system` o con solo `_system`.
- **Rechaza:**
  - `ftp://…`, `mailto:…` y `HTTP://…` (en mayúsculas);
  - `x:y`, `abc:`, `1x:y` y `:abc`;
  - `local`, `#local`, `42` (como string y como número, además del error de tipo), `1.2.3`, un OID o un UUID sin prefijo;
  - `/ids`, `//example.org/x` e `ids/patients`.
- El criterio observado es «empieza con `urn:`, `http:` o `https:`», en minúsculas. Es más estrecho que «URL absoluta» de
  RFC 3986, que admite `ftp:` y `mailto:`.
- **Con `"http://exa mple.org"`** (un espacio) no da la regla: da «URI values cannot have whitespace» en `.system`. gofhir da
  ahí un error de formato de `uri`.
- **Regla vecina, fuera de alcance por ahora:** con `system` = `urn:ietf:rfc:3986`, HL7 exige que `value` sea una URI completa
  («if identifier.system is 'urn:ietf:rfc:3986', then the identifier.value must be a full URI»).
- **Posiciones:** la regla vale en todo Identifier, en cualquier posición:
  - un ítem de un arreglo;
  - `Reference.identifier`;
  - `valueIdentifier` de una extensión;
  - un recurso contenido;
  - una entry de un Bundle.

## gofhir (`main`, `0c34ef2`)

Ningún error en las mismas sondas, salvo el formato de `uri` con un espacio y el error de tipo con `42`. Salida en
`probes/gofhir-*.txt`.

## Decisiones para el plan

1. **Criterio de «absoluta».** Opciones:
   - el de HL7, `urn:`, `http:` o `https:`;
   - RFC 3986: un scheme válido, con lo que `ftp:` y `mailto:` pasan.
   
   Recomendado: el de HL7, como diferencia mínima con la referencia. Se documenta en el ADR con la sección de R5 y la
   evidencia.
2. **Versiones.** HL7 la aplica en R4 y R4B, aunque esos textos dicen solo «a URL». Recomendado: igual que HL7, en las tres,
   y el ADR lo registra.
3. **Dónde vive.** Es una regla por tipo de dato (Identifier) que no está en el snapshot. Hay que revisar si existe un lugar de
   reglas de tipo, como el de las URL de extensión (`absoluteURLDefect`, `pkg/extension`), para no duplicar el análisis de un
   scheme.
4. **La regla de `urn:ietf:rfc:3986`:** incremento aparte, o en este si se decide.
