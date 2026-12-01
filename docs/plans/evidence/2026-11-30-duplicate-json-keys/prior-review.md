# #221: claves JSON repetidas, revisión previa (paso 1, 30-11-2026)

## Especificación

- json.html, R4 §2.6.2 y R5 §2.1.6.4: «Property names SHALL be unique» (más estricto que RFC 8259 §4, que dice
  SHOULD). También: «Property names are case-sensitive». No dice qué valor vale cuando un nombre se repite.
- RFC 8259 §4: «When the names within an object are not unique, the behavior of software that receives such an object
  is unpredictable. Many implementations report the last name/value pair only.»

## HL7 7.0.4 (`services/elementmodel/JsonParser.java:300` y `:468`)

Procesa la primera aparición de cada nombre de elemento conocido. La siguiente queda sin procesar y da
`DUPLICATE_JSON_PROPERTY_KEY` («The JSON property '{0}' is a duplicate and will be ignored»), con severidad error,
en la ruta del objeto que la contiene. Exime a `resourceType` (`checkNotProcessed`, `hasResourceType`).

## Sondas (`cases/`, 29 × 3 versiones; `summary.txt`): HL7 da lo mismo en R4, R4B y R5

- **Vale el primer valor:** con `gender-bad-then-valid`, HL7 valida `xx` (`TX_NoValid`). Con `gender-valid-then-bad`,
  solo informa el duplicado. Lo mismo con `birthDate`.
- **Un issue por nombre**, aunque el nombre se repita tres veces (`gender-triple`), en el objeto que lo contiene:
  `Patient`, `Patient.name[0]`, `Patient.contained[0]`, `Bundle.entry[0].resource`, `Patient.meta`, `Patient.text`,
  `Patient.maritalStatus.coding[0]` y `Patient.extension[0]`.
- **Comparación del nombre:** se hace desescapado (`gender` repite `gender`). Un nombre que difiere solo en
  mayúsculas no es un duplicado (`Gender`: «Unrecognized property»).
- **Valores repetidos con null:** `null` y después un valor da el error de null y el duplicado; un valor y después
  `null` da solo el duplicado (el primer valor vale).
- **`_x` repetido:** se informa como cualquier otro nombre.
- **`resourceType` repetido:** no lo informa. Con dos valores distintos usa el **último** (`rt-dup-diff` se valida
  como Observation), al revés que en el resto de las propiedades.
- **Propiedad desconocida repetida:** da un solo «Unrecognized property 'foo'» y ningún duplicado.

## gofhir hoy (`encoding/json`)

Vale el último valor y no se informa nada. Por ejemplo, `gender-bad-then-valid` pasa, y `gender-valid-then-bad`
informa `xx` en vez del duplicado. `resourceType` coincide con HL7 (el último). Para la desconocida repetida da un
solo «Unknown element», como HL7.

## `gofhir/server`

No lo detecta: depende del validador. La responsabilidad es de `validator` (`Validate` decodifica la entrada en
`pkg/validator/validator.go:668`).

## Costo (prototipo en `bench/`)

Un escáner de bytes que sigue las claves de cada objeto con un único buffer (rangos sobre la entrada) y una pila de
inicios no asigna memoria. Contra `json.Unmarshal` de la misma entrada:

| Entrada | Tamaño | Escáner | `json.Unmarshal` |
|---|---|---|---|
| `Bundle-resources` | 35 MB | 19,5 ms | 97 ms |
| `Patient-example` | 3,7 KB | 2,9 µs | 20,4 µs |

Frente a una validación completa (unos 16 ms por archivo en los datos reales), queda por debajo del 0,1 %. Con un
duplicado, que es raro, se toma un camino lento que decodifica quedándose con el primer valor y arma las rutas.

## Para el plan

- **Tomar:** la regla de HL7 (error en el objeto contenedor, uno por nombre, comparación desescapada).
- **Decidir:**
  - qué valor se valida: el primero, como HL7, o el último, como `encoding/json`;
  - `resourceType`: la especificación lo cubre («SHALL be unique»), así que se informa. Falta decidir qué valor vale
    (HL7 toma el último);
  - la propiedad desconocida repetida: la especificación también la cubre.
- **Revisar:** las otras entradas que decodifican de nuevo la entrada cruda (`Normalized.Raw` y los paquetes que
  hacen `json.Unmarshal` del recurso). Todas tienen que ver el mismo valor.

## Decisiones del usuario (30-11-2026)

- Se valida el **primer** valor, como HL7.
- El duplicado se informa **siempre**, también en `resourceType` y en una propiedad desconocida, con la misma regla de
  valor. Las diferencias con HL7 quedan declaradas, con test, y se reportan a HL7.

## Sondas adicionales (`probes/cases2/`, R4 y R5, `hl7b-<v>.json`): iguales en las dos versiones

- Un duplicado **dentro del valor ignorado** no se informa (`dup-inside-ignored`, `ext-in-ignored`). Dentro del
  valor que se conserva, sí (`dup-inside-kept`).
- Un nombre repetido dentro de `_gender` se informa en `Patient.gender`, el elemento primitivo, no en `_gender`.
- `contained` repetido: el segundo arreglo se descarta entero, y la referencia a `#o2` no se resuelve.
- `resourceType` repetido en una entry: HL7 también valida con el último.
