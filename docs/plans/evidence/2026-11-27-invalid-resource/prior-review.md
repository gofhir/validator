# Revisión previa (paso 1, 27-11-2026): el recurso inválido

Incremento 2 del frente mhd. Viene del alcance que el incremento 1 dejó fuera
([2026-11-27-numeric-resource-type.md](../../2026-11-27-numeric-resource-type.md) §2.6 y §9): `bdl-5`, B1, C1, C2, C3,
la decisión por posición (A2, B2) y los grupos 01, 02, 04 y 11 de mhd. Rama `fix/invalid-resource`, desde `255a0e7`
(PR #225, sin mergear).

## Especificación

- **json.html#resources** (R4, R4B y R5): un recurso es un objeto JSON con `resourceType`, que da su tipo. ADR-005 lo
  fija para `resourceType` que no es string. Lo que la especificación no dice es qué es, para el resto de la
  validación, un objeto en una posición de recurso que no es un recurso.
- **bundle.html**: `bdl-5` («must be a resource unless there's a request or response»); en R5, `bdl-3a` («all entries
  must contain resources»).
- **references.html#contained**: un contenido debe ser referido desde el contenedor (`dom-3`) y lleva `id`.
- **Tipos de referencia**: `ElementDefinition.type.targetProfile` limita el tipo del destino.

## Sondas (HL7 7.0.4 frente a `255a0e7`, R4, R4B y R5)

27 instancias por versión, generadas por [`probes/mk.py`](probes/mk.py). Hay cinco formas de recurso roto: sin
`resourceType`, numérico, objeto, `""` y `"Foo"`. Cada una se prueba en cuatro posiciones:

- contenido referenciado (`c-ref-*`);
- contenido sin referencia ni id (`c-orphan-*`);
- entry referenciada desde otra (`b-ref-*`);
- entry de un Bundle con slicing cerrado por `type` y por `profile` (`s-type-*`, `s-profile-*`, perfiles en
  `probes/<v>/ir.tgz`).

A eso se suman dos controles (`b-noresource` y `b-emptyresource`). Salidas en `probes/<v>/hl7.json`, `gof.tgz` y
`cmp.txt` (comparador [`probes/cmp.py`](probes/cmp.py)).

### La regla de HL7

Igual en las tres versiones y en las cinco formas, `""` y `"Foo"` incluidos. Un objeto en posición de recurso que no
es un recurso recibe el error de estructura y **después se trata como si no hubiera recurso**:

| Posición | HL7 | gofhir `255a0e7` |
|---|---|---|
| entry (`b-*`, `s-*`) | `bdl-5` en `Bundle.entry[i]`; en R5 también `bdl-3a` en `Bundle` | nada (solo con `resource` ausente o `{}`) |
| slicing `type` (`s-type-*`) | `Validation_VAL_Profile_NotSlice` | calza en el slice `Patient` con sin tipo, numérico, objeto y `""` (**C2 confirmado**); con `"Foo"` no calza |
| slicing `profile` (`s-profile-*`) | `NotSlice` | `NotSlice` (coincide) |
| destino de referencia (`b-ref-*`) | `Reference_REF_BadTargetType`: «Found Resource, but expected one of ([Organization])» | nada; con `"Foo"`, «Invalid reference target type 'Foo'» |
| contenido referenciado (`c-ref-*`) | `CONTAINED_ORPHAN_DOM3` («'null'»), `Resource_RES_ID_Missing` aunque tenga `id`, `Reference_REF_CantResolve` y `ref-1` en la referencia `#c1` | nada (en R4B, `dom-3` del FHIRPath de la versión) |
| contenido huérfano (`c-orphan-*`) | `CONTAINED_ORPHAN_DOM3` y `Resource_RES_ID_Missing` | nada |
| hijos del objeto roto (`children/`) | no se validan | no se validan (coincide) |

Así, para HL7, el objeto roto no tiene tipo ni hijos, tampoco `id`. Como nodo existe, de tipo `Resource`, para el
chequeo de contenidos y de referencias. Para FHIRPath (`bdl-5`, `bdl-3a`) no existe.

Textos que difieren y no cambian veredicto:
- `""` y `"Foo"`: HL7 dice «Contained resource does not appear to be a FHIR resource (unknown name '…')». gofhir dice
  `Missing 'resourceType' property` para `""` y «Unknown resourceType 'Foo'» para `"Foo"`.
- Sin `resourceType`: HL7 dice «Unable to find resourceType property» y gofhir `Missing 'resourceType' property`. Ya
  estaba registrado en el incremento 1.

### mhd (`probes/mhd/`, `-ig ihe.iti.mhd#4.2.5`, grupos 01, 02, 03, 04, 11 y 13)

- **01 y 02** (contenido `Device-roto` referido por `#node`): HL7 da dom-3, RES_ID, `CantResolve`, `NotFound_Bundle` y
  `ref-1`. gofhir, en cambio, da «Invalid reference target type 'Device-roto'».
- **04** (contenido sin `resourceType` referido por `#pat`): HL7 da lo mismo que en 01. gofhir no informa nada sobre la
  referencia ni sobre el contenido.
- **11 y 13** (entry sin `resourceType` o con uno numérico): HL7 da `BadTargetType` en el `item` de la List que apunta a
  ella. Después hay una cascada: la List deja de ajustarse a SubmissionSet, y eso da `NotSlice` en `entry[0]` y
  `Minimum_SLICE`. Además, la entry rota da `NotSlice`. gofhir no da nada de eso: la entry rota calza en un slice (C2,
  en su forma real).
- **01 y 02, `entry[2]`** (Parameters de Patch): HL7 da `Extension_PROF_Type`; gofhir, «matches more than one slice»
  en `value[x]`. Es otro defecto, sin relación con este (slicing de un tipo de elección), y va a la cola.
- **03** (sin `fullUrl`): es el grupo 08, fuera de este incremento.

## Código de gofhir que decide

- `pkg/slicematch/slicematch.go:561` `IsResource`: acepta `""` (C1). Ningún consumidor exige que el tipo exista
  (`"Foo"`).
- `pkg/structural/structural.go:493-545`: el error de estructura y el `continue` o `return`. Ya no baja a los hijos.
- `pkg/slicematch/path.go:663` `typeOfCursor` y `walker.typeOf`: el discriminador `type` toma el único tipo declarado
  sin mirar el valor (C2).
- `pkg/reference/reference.go:801-836`: el tipo del destino sale de la URL o del `resourceType` del destino. Con uno
  roto queda `""` y la referencia no se comprueba. Con `"Foo"` se informa `Foo`.
- Contenidos: `#id` se resuelve contra el `id` del objeto roto (`ResolveScoped`, incremento 1). Ningún chequeo de
  `dom-3` ni de id del lado Go.
- `pkg/constraint/constraint.go:877`: FHIRPath recibe el elemento serializado (`json.Marshal`). El objeto roto le
  llega presente, y por eso `bdl-5` y `bdl-3a` pasan.

## gofhir/server (congelado)

`4a80fbc0`: no valida, delega en `validator/v2` v2.1.0. Su resolvedor de `urn:uuid`
(`internal/service/bundleurn/resolver.go:348`) solo trata como recurso un `resourceType` string no vacío. **Tomar** la
regla (resuelve C1). **Descartar** el código: es procesamiento de transacciones de un servidor, no validación.

## Para el plan

1. **Un predicado** en un solo lugar: es recurso si `resourceType` es un string que nombra un tipo de recurso cargado.
   No basta con que sea string: `""` y `"Foo"` caen fuera, como en HL7. Todo consumidor lo usa.
2. **La vista FHIRPath sin el objeto roto** (`bdl-5`, `bdl-3a`). Decide el modelo de la instancia, del lado del
   validador, por json.html#resources: no se rodea `fhirpath`, que evalúa bien lo que recibe. Hay que explicarlo como
   cambio de arquitectura antes de implementarlo, porque toca qué se serializa.
3. **Slicing:** un objeto roto no calza en ningún slice (C2 y B1).
4. **Referencias:** un destino roto es «Resource», no del tipo permitido, y da `BadTargetType`. Un `#id` que solo cae
   en un contenido roto no resuelve: `CantResolve`, y `ref-1` por su FHIRPath.
5. **Contenidos rotos:** `RES_ID_Missing` y `CONTAINED_ORPHAN_DOM3`. Son diagnósticos nuevos y necesitan decidir si se
   siguen tal cual (el id del objeto se ignora).
6. **La cascada de mhd 11 y 13** sale sola de 3 y 4 si `Conforms` informa el `BadTargetType`. Hay que medirlo.

Decisión para el usuario antes del plan: si los seis puntos van en un incremento o en dos. Una opción es predicado,
FHIRPath y slicing primero; referencias y contenidos después.
