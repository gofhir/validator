# Revisión previa: ele-1 en un elemento con solo propiedades desconocidas (10-12-2026)

Origen: el grupo 04 de la puerta de mhd (16 divergencias, `triage.md` del 04-12), clasificado como «objeto donde va un
arreglo». Al medir, el hueco resultó más general.

## Medición (`probes/`, HL7 7.0.8, R4, R4B y R5; gofhir `351b7d3`, R4)

| Sonda | HL7 | gofhir |
|---|---|---|
| `arr-unknown` (`coding: [{"x":1}]`) | propiedad no reconocida y `ele-1` en `coding[0]` | solo el elemento desconocido |
| `obj-unknown` (`coding: {"x":1}`) | no es arreglo, propiedad no reconocida y `ele-1` en `coding[0]` | no es arreglo y el elemento desconocido, sin `ele-1` |
| `obj-identifier-unknown` | igual, en `identifier[0]` | igual, sin `ele-1` |
| `obj-known` (`coding: {"code":"M"}`) | no es arreglo; valida el contenido como `coding[0]` | lo mismo: también valida `coding[0]` |
| `arr-empty`, `obj-empty` | «Object must have some content» y `ele-1` | un solo issue de objeto vacío |

**Conclusión:** gofhir ya toma el objeto como el ítem `[0]` (`obj-known`). Lo que falta es que una propiedad desconocida no
cuente como hijo para `ele-1`. HL7 la descarta de su modelo al parsear. gofhir evalúa `ele-1` con FHIRPath sobre el JSON
crudo (`pkg/constraint/tree.go`, `rootCollection`), donde `children()` incluye la propiedad desconocida.

**Diferencias por versión en HL7:**
- en R4B `ele-1` sale dos veces, con dos textos (el de Element y el de R4B, «unless an empty Parameters…»);
- en R5, `obj-identifier-unknown` da además `ident-1` (warning).

**Diferencia aparte:** en `arr-unknown`, gofhir da «Coding has no system» en `coding[0]` y HL7 no.

## gofhir/server (congelado)

No juzga `ele-1` sobre propiedades desconocidas: parsea con structs tipados (`internal/fhirtypes/*/marshaler.go`). Se
descarta como fuente.

## Pendiente del paso 1

- La sección de la especificación: FHIRPath `children()` sobre el modelo FHIR (fhirpath.html) y lo que dice json.html de un
  elemento desconocido.
- Decidir dónde se arregla:
  - quitar la propiedad desconocida del modelo una vez informada (`Normalize`, como HL7);
  - o excluirla al evaluar `ele-1`.
  
  Hay que medir el efecto en las demás invariantes.

## Especificación

- **json.html** (R4 §2.6.2 y R5 §2.1.6.4), con el mismo texto en las dos:
  - «If an element is present in the resource, it SHALL have properties as defined for its type, or 1 or more extensions»;
  - «Objects are never empty»;
  - sobre las propiedades desconocidas: «Applications MAY choose to ignore unknown properties… but may also choose not to».
- **fhirpath.html** (R4 §2.9.1): «Elements of datatypes and resources are used as the name of the nodes which can be
  navigated over». FHIRPath N1 §1.3: «JSON and XML specific features are not visible to the FHIRPath language».

Una propiedad que no está en el modelo no es un nodo, así que `children()` no la cuenta, y el elemento no tiene propiedades
definidas para su tipo. `ele-1` falla, que es lo que hace HL7.
