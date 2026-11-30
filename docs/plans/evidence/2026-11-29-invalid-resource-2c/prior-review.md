# Revisión previa (paso 1, 29-11-2026): el recurso inválido, incremento 2c (contenidos)

Viene del 2b (#228, `546bd00`). Rama `fix/invalid-resource-2c`, desde `546bd00`. Origen: mhd 01 y 02, donde HL7 informa
además `CONTAINED_ORPHAN_DOM3` y `Resource_RES_ID_Missing` en un contenido sin `resourceType`
(`evidence/2026-11-24-mhd-gate-divergences/README.md`).

## Sondas (HL7 7.0.4 frente a `546bd00`; R4, R4B y R5)

26 instancias (`probes/mk.py`, `probes/run.sh`; salidas en `probes/hl7-<v>.json` y `probes/cmp-<v>.txt`). HL7 da lo
mismo en las tres versiones. gofhir cambia solo en R4B, por la expresión de `dom-3` (abajo).

### Contenidos válidos

| Caso | HL7 | gofhir |
|---|---|---|
| referido por `Reference` (`v-ref`), por un hermano referido (`v-sibling`), por `canonical` (`v-canonical`) o por `uri` (`v-uri`) | nada | nada |
| huérfano con `id` (`v-orphan`, `v-orphan-second`, `v-in-entry-orphan`) | `CONTAINED_ORPHAN_DOM3` en `contained[i]` | `dom-3` (FHIRPath) en el contenedor |
| cadena de hermanos sin referencia desde la base (`v-sibling-chain-orphan`) | dos `CONTAINED_ORPHAN_DOM3` | un `dom-3` |
| referido solo desde la narrativa, `<a href>` o `<img src>` (`v-narrative-*`) | nada | `dom-3` |
| sin `id` y huérfano (`v-noid`) | `CONTAINED_ORPHAN_DOM3` ('null') y `Resource_RES_ID_Missing` | R4 y R5: **nada**; R4B: `dom-3` |
| sin `id`, refiere al contenedor con `#` (`v-noid-to-container`) | `Resource_RES_ID_Missing` | nada |
| `id` duplicado (`v-dup-id`) | `RESOURCE_DUPLICATE_CONTAINED_ID` | lo mismo |

### Contenidos rotos (el objeto que el 2a quita)

| Caso | HL7 | gofhir |
|---|---|---|
| huérfano, en cualquiera de sus formas (`x-missing`, `x-num`, `x-empty`, `x-unknown`, `x-emptyobj`, `x-object`, `x-second`, `x-in-entry`) | el error de estructura, más `CONTAINED_ORPHAN_DOM3` ('null') y `Resource_RES_ID_Missing` en `contained[i]` | solo el error de estructura |
| referido con `#c1` (`x-ref-*`) | lo mismo, más `Reference_REF_CantResolve` y `ref-1` | el error de estructura, `ref-1` y «Contained resource 'c1' not found» |
| referido solo desde la narrativa (`x-narrative`) | lo mismo que huérfano, más `Type_Specific_Checks_DT_XHTML_Resolve` | solo el error de estructura |

HL7 deja en su lugar un nodo vacío, sin `id` (por eso 'null', aunque se escribió `"id": "c1"`), como en el 2b.

## HL7 7.0.4 (código, `/Volumes/dev/hl7/core`, `7.0.4-2-gc21e899a9`)

- `InstanceValidator.checkInvariant` **no evalúa `dom-3`**: «we don't allow dom-3 to execute - it takes too long (and
  is wrong). instead, we enforce it in code» (línea 8988). Lo reemplaza `checkContainedReferences` (9161), que informa
  `CONTAINED_ORPHAN_DOM3` en cada contenido que nadie refiere desde la base, directamente o por una cadena de hermanos.
- Cuentan como referencia: `Reference.reference` y las URL que pasan por `validateReference` que empiezan con `#`,
  y en la narrativa `<a href="#x">` y `<img src="#x">` (líneas 4018, 4387, 4455 y 5323). Un contenido que contiene `#`
  (`irefs.contains("")`) refiere al contenedor y cuenta como referido.
- `RESOURCE_RES_ID_MISSING` (9117) sale cuando `idstatus` es `REQUIRED`. Un contenido siempre lo es (7632). Las entries
  de un Bundle siguen `idStatusForEntry` (8850), y una extensión `id-expectation` en el `ElementDefinition` lo fija.

## Especificación (references.html#contained, R4, R4B y R5)

- «A contained resource SHALL only be included in a resource if something in that resource refers to it». R5 agrega:
  «or if the contained resource references the container resource».
- «For a resource that references the container, the reference is "#"», con el ejemplo de una Provenance contenida
  **sin `id`**, comentada en R4 y R5 «no id necessary (though still allowed)» (en R4B, «id element etc»).
- «Both `Reference` and `canonical` types may refer to contained resources». La sección no define un enlace de la
  narrativa como referencia.
- Ninguna sección (references.html, resource.html) exige `id` a un contenido. Un contenido sin `id` no se puede referir,
  así que solo puede estar si refiere al contenedor.

Las expresiones de `dom-3` (DomainResource):

- R4 y R5: `'#'+id in (...)`. Sin `id`, el operando es vacío, el `where` lo descarta y **un huérfano sin `id` pasa**, en
  contra del texto de la invariante.
- R4B: `(id.exists() and '#'+id in (...))`. Corrige ese caso.
- R6 (`hl7.fhir.r6.core#6.0.0-snapshot1`): sin `id.exists()`. Conserva el defecto.

## gofhir

- `dom-3` se evalúa como cualquier invariante, desde el `StructureDefinition`. En los datos reales del 2b (11.374
  archivos) no aparece ningún `dom-3`.
- No hay regla de `id` en contenidos (`grep` en `pkg/` e `internal/`: nada).
- `pkg/registry/errata.go` corrige invariantes publicadas con defecto, con una publicación oficial posterior como
  fuente. El precedente es `ref-1`: la de R4 se corrige con la de R4B.
- Censo de los ejemplos del core (`probes/census.py`): 240 contenidos en R4, 262 en R4B y 815 en R5. Ninguno sin `id`,
  ninguno huérfano y ninguno referido solo desde la narrativa.

## gofhir/server (congelado)

No valida: delega en `validator/v2` v2.1.0. Se descarta, como en el 2a y el 2b.

## Para el plan

1. **El contenido roto.** Por coherencia con el 2b (ADR-005), queda como un nodo vacío en `contained`, sin `id`. Con
   eso, `#c1` sigue sin resolver y FHIRPath ve el nodo.
2. **El huérfano sin `id`.** El texto de `dom-3` lo prohíbe, y la expresión de R4 y R5 no lo detecta. Es el caso que
   cambia el veredicto: HL7 da error y gofhir (R4 y R5) da válido. Hay dos caminos:
   - **(a) Desde la especificación:** errata de `dom-3` en R4 con la expresión de R4B (como `ref-1`). En R5 no hay una
     publicación posterior que lo corrija, así que se reporta a HL7 y queda como pérdida conocida, con su test.
   - **(b) Como HL7:** un control propio que reemplaza `dom-3`, con la clave escrita en el código. Necesita un ADR, y
     arrastra la narrativa como referencia.
3. **El `id` obligatorio.** La especificación no lo exige, y su ejemplo de R4 y R5 lo descarta para el contenido que
   refiere al contenedor. HL7 lo exige siempre. Se propone no exigirlo y registrar `v-noid-to-container` como un defecto
   de HL7, con un borrador de reporte.
4. **Ubicación e ID del huérfano** (`dom-3` en el contenedor, HL7 en `contained[i]`). Es el mismo veredicto con otro
   mensaje: con (a), es una diferencia de reporte que el oráculo empareja; con (b), sale igual que HL7.
5. **Fuera de alcance, a la cola:**
   - la narrativa como referencia (`v-narrative-*`): gofhir da error y HL7 válido, y la especificación no lo resuelve;
   - la resolución de los enlaces de la narrativa (`XHTML_Resolve`);
   - `#` desde un recurso que no está contenido (`v-in-entry-noid`);
   - el texto de `CantResolve` frente a «not found».
