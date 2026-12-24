# ADR-008: con varias opciones de un choice escritas, se lee una sola: la primera según el orden de tipos de la base

## Estado

Aceptado (21-12-2026), con el plan [docs/plans/2026-12-20-choice-variant-selection.md](../plans/2026-12-20-choice-variant-selection.md).
Lo verifican:
- `TestChoiceSelection` y `TestChoiceSelectionProbes` (`pkg/validator/choice_selection_test.go`): 41 sondas medidas con HL7
  7.0.8 en R4, R4B y R5. Las sondas están en `evidence/2026-12-20-choice-variant-selection/manifest/`.
  - La línea base es la de `main` (d3a6530f), con severidad.
  - Cada cambio (`gone`, `add`) cita la línea de HL7 que lo explica.
- `TestNormalizeChoiceUsesBaseTypesWithAProfile` (`pkg/structural/choice_selection_test.go`): con un perfil que reordena
  los tipos, manda el orden de la base.
- `TestChoiceSelectionPhases`: con una sola opción leída, ninguna fase (cardinalidad, slicing, fixed/pattern, invariantes)
  ve las perdedoras.
- Mutaciones de los oráculos: `evidence/2026-12-20-choice-variant-selection/step8-r3/muts.txt`.

## Contexto

`formats.html#choice` (R4, R4B y R5) dice que un elemento `[x]` se escribe con el nombre más el tipo. No dice qué hacer si
la instancia trae varias opciones a la vez («valueString» y «valueBoolean»). Es un error, y la especificación no fija cuál
se lee.

El validador de HL7 7.0.8 lee una sola, medido en las tres versiones:
- **Quién gana:** el primer tipo, en el orden de `ElementDefinition.type` de la **base**, cuya clave está presente.
  - `valueX` cuenta siempre. `_valueX` cuenta solo si X es primitivo.
  - No importan el orden de las claves del JSON ni el perfil.
- **Sin respaldo:** si la ganadora está mal formada (null, arreglo, vacía), no se pasa a la siguiente.
- **Las demás claves:** cada una (valor y sombra, por separado) recibe un «Unrecognized property» en el padre, y no se
  lee.

Antes, gofhir leía todas las opciones y daba un diagnóstico agregado. Con eso, los errores de perfil de las perdedoras
aparecían como divergencias declaradas (#196). Esas divergencias partían de una premisa falsa: que HL7 elige por el orden
de las claves.

## Decisión

- **Excepción a la regla 5:** la especificación no fija cuál se lee. Se toma el comportamiento de la referencia. El orden
  sale de `ElementDefinition.type` de la base (`Registry.ChoiceTypes`), nunca de una lista escrita en el código.
- **Normalización:**
  - Se selecciona antes de descender (`elementvalues.Selection`).
  - Las perdedoras se quitan del mapa y del gemelo exacto. El gemelo se codifica antes de editar el mapa, y si no se puede
    codificar, se vuelve atrás.
  - Cada clave descartada da un `STRUCTURE_CHOICE_MUTUAL_EXCLUSION`, en la ubicación de la clave, con el texto
    `'<descartada>' is not read: only one variant of choice type '<base>[x]' is allowed, and '<leída>' is the one read`.
- **API vieja:** `ValidateData` sin `Normalize` conserva el diagnóstico agregado. `HadContent` y `ContentJudged` no marcan al
  dueño por un descarte.
- **Gate (`hl7diff`):**
  - Cada descarte se empareja con el «Unrecognized property» de HL7 que tiene la **misma clave literal y el mismo dueño**.
  - Se quita solo el índice de un ítem primitivo que HL7 omite bajo su sombra. Se resuelve con las definiciones core
    embebidas de la versión de la corrida, siguiendo choices tipados, `contentReference` y recursos embebidos.
  - Varias filas de gofhir comparten una fila de HL7 solo si sus dueños difieren únicamente en ese índice.
- Se quitaron las 10 divergencias declaradas de #196.

## Consecuencias

- Se ven menos errores de perfil sobre opciones que no se leen. En las sondas desaparecen 14 errores que HL7 no explicaba.
  Los ejemplos core de R4 y los de los IG no cambian: `compare-baseline` da 58 de 62 grupos idénticos.
- El costo no cambia de forma significativa (`step7/bench-compare.txt`).
- Defecto de HL7 encontrado y redactado para reportar (borrador F): `"_given": null` hace caer 7.0.8 con un NPE en
  `JsonParser.parseChildPrimitive`.
