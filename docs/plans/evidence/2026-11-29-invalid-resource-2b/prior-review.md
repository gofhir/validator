# Revisión previa (paso 1, 29-11-2026): el recurso inválido, incremento 2b

Viene del incremento 2a (#227, `1c075a5`; plan `docs/plans/2026-11-28-invalid-resource.md` §13). Rama
`fix/invalid-resource-2b`, desde `1c075a5`.

## Sondas (HL7 7.0.4 frente a `1c075a5`; R4, R4B y R5)

Son 14 instancias (`probes/mk.py`). Las salidas están en `probes/<v>/hl7.json`, `gof/` y `cmp.txt`. Las tres versiones
coinciden, salvo `bdl-3a` en R5 y el `dom-3` de FHIRPath de gofhir en R4B, cuya expresión cambia entre versiones.

### Destinos de referencia en un Bundle

| Caso | HL7 | gofhir |
|---|---|---|
| entry con recurso roto, `Reference(Organization)` (`t-org-*`: numérico, sin tipo, `Foo`) | `Reference_REF_BadTargetType` (error): «Found Resource, but expected one of ([Organization])» | `Bundle_BUNDLE_Not_Local` (warning) |
| entry con recurso roto, `Reference(Any)` (`t-any-num`, `List.entry.item`) | nada | `Not_Local` (warning), **que HL7 no da** |
| entry sin `resource` (`t-noresource`) | `Not_Local` | `Not_Local` (coincide) |
| `fullUrl` REST y recurso roto (`t-rel-num`) | `BadTargetType`, `BUNDLE_ENTRY_URL_MATCHES_NO_ID` y `Resource_RES_ID_Missing` en la entry | nada |

Para HL7, una entry con un recurso roto resuelve: a un nodo sin tipo ni hijos («Resource»). Una entry sin `resource` no
resuelve. gofhir trata las dos como la segunda.

### Contenidos

| Caso | HL7 | gofhir |
|---|---|---|
| válido referenciado (`v-ref`) | nada | nada |
| válido huérfano (`v-orphan`, `v-two-one-orphan`) | `CONTAINED_ORPHAN_DOM3` en `contained[i]` | `dom-3` (FHIRPath) en `Patient` |
| válido sin `id` (`v-noid`) | `CONTAINED_ORPHAN_DOM3` ('null') y `Resource_RES_ID_Missing` en `contained[0]` | **nada** |
| roto, huérfano o referido (`x-*`) | lo mismo que sin `id` ('null'), más `CantResolve` y `ref-1` si se lo refiere | solo el error de estructura, más `ref-1` y «not found» si se lo refiere |

Esto deja dos brechas en los contenidos:

- **Previa y general:** gofhir no exige `id` en un contenido válido. HL7 lo exige (`Resource_RES_ID_Missing`), y
  también informa como huérfano a uno sin `id`.
- **Del recurso roto:** después del 2a, el contenido roto ya no existe para FHIRPath, así que ni `dom-3` ni el `id`
  pueden verlo. HL7 lo informa como un contenido sin `id` y huérfano.

En `v-orphan`, gofhir y HL7 dan el mismo veredicto, pero con otro ID y otra ubicación. hl7diff no empareja
`CONTAINED_ORPHAN_DOM3` ni `Resource_RES_ID_Missing` con ninguna familia (`families.json`).

### mhd 11 y 13 (incremento 2a, `step7/mhd/cmp-head.txt`)

- La entry rota da `Not_Local` en lugar de `BadTargetType` en el `item` de la List.
- Falta la cascada: la List no se ajusta a SubmissionSet, y por eso faltan `NotSlice` en `entry[0]` y `Minimum_SLICE`.
  Es de esperar que salga sola una vez que `Conforms` vea el `BadTargetType`; hay que medirlo.

## Especificación

- **references.html#contained** (R4, R4B y R5): un contenido solo va si algo del recurso lo refiere (`dom-3`), y se lo
  refiere por su `id`, así que un contenido sin `id` no puede ser referido.
- **resource.html#id:** el `id` de un contenido es lo que lo identifica dentro del contenedor.
- **bundle.html#references:** una referencia se resuelve contra `fullUrl`. Que se resuelva a una entry cuyo recurso no
  es un recurso y que el tipo no calce (`targetProfile`) es la lectura de HL7.

## gofhir/server (congelado)

No valida: delega en `validator/v2` v2.1.0. Se descarta, como en 2a.

## Para el plan

1. **Destino roto en un Bundle.** La entry sigue resolviendo, a un destino sin tipo:
   - con tipos restringidos, `REFERENCE_INVALID_TARGET` (`Reference_REF_BadTargetType`) con el tipo «Resource»;
   - con `Reference(Any)`, nada;
   - sin `Not_Local` en ningún caso.

   `Normalize` debe recordar qué entries perdieron su recurso. Después hay que medir la cascada de mhd.
2. **Contenido roto:** se informa como contenido sin `id` y huérfano en su ruta escrita.
3. **Regla general previa:** `id` obligatorio en un contenido. Es un cambio para recursos válidos, con datos reales en
   riesgo.
4. **Fuera de este alcance, a la cola:** el ID y la ubicación de `dom-3` para un huérfano válido
   (`CONTAINED_ORPHAN_DOM3` frente a la constraint), y `BUNDLE_ENTRY_URL_MATCHES_NO_ID`, que hay que ver si gofhir lo
   tiene para recursos válidos.
