# Manifiesto de sondas: elección de la variante de un choice (HL7 7.0.8, 20-12-2026)

Oráculos medidos para `docs/plans/2026-12-20-choice-variant-selection.md` (plan v4 aprobado). Todas las sondas corrieron en
HL7 `validator_cli-7.0.8.jar`, con `-tx n/a`, en R4 (4.0.1), R4B (4.3.0) y R5 (5.0.0), una JVM a la vez.

## Archivos

| Archivo | Qué es |
|---|---|
| `in/` | instancias sin perfil (corren sin `-ig`) |
| `in-profiled/` | instancias con `meta.profile`; corren con `-ig pkg-<ver>/package` |
| `in-crash/primitive-pairs.json` | aborta la corrida entera de HL7 en las tres versiones (NPE en `JsonParser.parseChildPrimitive:624`, «"main" is null»); corre sola y no deja salida (`logs/hl7-crash-<ver>.log`) |
| `pkg-<ver>/package` | perfiles de prueba (solo differential, HL7 genera el snapshot), `CodeSystem-cs` y `ValueSet-vs` locales. Los logs confirman «Load pkg-<ver>/package - 12 resources» |
| `hl7-<ver>.json`, `hl7-profiled-<ver>.json` | salida de HL7 (Bundle de OperationOutcome) |
| `summary-hl7.txt` | por versión y archivo: `severidad \| code \| message-id \| expresión \| línea:col \| texto`, sin los `information` |
| `check.txt` | la regla del plan aplicada con los StructureDefinitions **core** de cada versión (no los perfiles) contra los «Unrecognized property» de HL7, y la búsqueda de issues que lean una perdedora |
| `gen.py`, `run.sh`, `sum.py`, `check.py` | generan las sondas nuevas y los paquetes, corren HL7, resumen y comparan |

Copiados sin cambios: `choice-permuted` (de `ele1-unknown-only/v4/choice-order`), `competing-choices`, `bundle-resources`,
`parameters-resources`, `primitive-pairs` (`v4/probes-codex/in`), `obs`, `params`, `profile` (`v4/probes-codex-r3/in`),
`extension-order`, `required-choice`, `split-lines` (`choice-r2/in`) y `t21`, `t21one`, `t21rev` (`t21-r4/in`). Los
perfiles `t-t21` y `p-t21` vienen de `2026-10-31-slice-choice-types/probe/pkg-<ver>`; `p-code`, de
`2026-11-01-held-meta-profile/probe/pkg-<ver>`.

Reproducir: `python3 -I gen.py . && ./run.sh && python3 -I sum.py . > summary-hl7.txt && python3 -I check.py . > check.txt`.

## Resultado

**Ninguna medición contradice la regla de elección** (primera variante en el orden de `ElementDefinition.type` de la base
cuya clave está, `valueX` o `_valueX` si `X` es primitivo): en los 41 archivos medidos por versión, la variante que queda y
las claves descartadas coinciden con la predicción de `check.py`, y ningún issue de HL7 lee una perdedora. Los descartes
son idénticos en las tres versiones, salvo donde cambian los tipos de la base (`CodeableReference`, abajo).

Dos hallazgos para los tests y `hl7diff` (no tocan la regla):

1. **HL7 colapsa issues idénticos.** En `given-multi`, dos ítems `_given[0]` y `_given[1]` descartan `valueString`, pero
   HL7 informa **uno solo** (línea 19, del primero), porque la expresión sin el índice de la sombra
   (`Patient.name[0].given.extension[0].extension[0]`) y el texto coinciden. Con claves distintas (`given-multi-distinct`:
   `valueString` y `valueInteger`) salen los dos. Las tres versiones. Consecuencia para §10.2 y §11.1: HL7 nunca da dos
   filas con la misma expresión y la misma clave; el multiconjunto de pares escritos de gofhir (2) no puede fijarse contra
   el conteo de HL7 (1) y necesita deduplicar por (expresión proyectada, clave) antes de comparar.
2. **Línea de HL7 con el valor partido** (`split-value`): `valuePeriod` (clave en la línea 9, `{` en la 10, `}` en la 12)
   sale en 10:8; `valueBoolean` (clave en la 13, `true` en la 14) sale en 14:11. HL7 da la línea donde **empieza** el valor
   (en `split-lines`, con primitivos, coincide con la línea del valor). Confirma §10.1: no se compara la línea con HL7.

## Sondas

Leyenda: «queda» = variante que HL7 conserva; «descarta» = claves informadas como `Unrecognized property` en el padre. Si
no se indica otra cosa, el resultado es el mismo en 4.0.1, 4.3.0 y 5.0.0.

| Archivo | Perfil | Prueba (plan) | Observado en HL7 |
|---|---|---|---|
| in/choice-permuted | (core `workflow-episodeOfCare`) | §1: `string`/`Period` en dos órdenes, `Quantity`/`CodeableConcept`, 3 variantes, `time`/`dateTime`, extensión que solo permite `Reference` | ext[0]: queda `valueString`, descarta `valueReference`; comp[0], comp[1]: queda `valueString`, descarta `valuePeriod`; comp[2]: `valueQuantity` / `valueCodeableConcept`; comp[3]: `valueString` / `valueBoolean`, `valueInteger`; comp[4], comp[5]: `valueTime` / `valueDateTime` |
| in/competing-choices | — | §1: ganadora vacía, perdedoras vacías | comp[0]: `valueQuantity` (vacía) / `valueString`; [1]: `valueQuantity` / `valueCodeableConcept`; [2]: `valueString` / `valuePeriod`; [3]: `valueRange` / `valuePeriod`; [4]: `valueQuantity` / `valueString`; [5]: `valueString` / `valueRange`; [6]: `valueString` / `valuePeriod`. Sin error de objeto vacío en perdedoras. `ele-1` solo sobre las ganadoras vacías (comp[0], [3], [4]); R4B lo da dos veces por ganadora, con sus dos textos de `ele-1` |
| in/obs | — | §1: `_valueQuantity`, sombra sola, ganadora `null`/`[]` | comp[1]: `valueString` / `valueBoolean`; [2]: `valueQuantity` / `valueString`, `_valueString`; [3]: `valueString` / `valueBoolean`; [4]: `valueQuantity` / `valueBoolean`; [5]: `valueString` / `valuePeriod`; [6]: `valueString` / `valueBoolean`; [7]: `valueQuantity` / `valueString`. `_valueQuantity` ×2 desconocida (no es variante) |
| in/params | — | §1: `CodeableReference`/`Reference` en `Parameters` | R4, R4B: `valueCodeableReference` desconocida (no es tipo de la base), queda `valueReference`; R5: queda `valueCodeableReference`, descarta `valueReference`. `parameter[1].resource.component`: `valueString` / `valuePeriod` |
| in/bundle-resources | — | §9.4: recursos en Bundle | sin variantes en competencia; sin descartes |
| in/parameters-resources | — | §9.4: recursos en Parameters | sin variantes en competencia; sin descartes |
| in/extension-order | — | §11.2: `valueCode`/`valueString` | ext[0], ext[1]: queda `valueCode`, descarta `valueString`; ext[2]: queda `valueBoolean`, descarta `valueCode`, `valueString` |
| in/required-choice | — | §10: requerido mal formado | enableWhen[0–3]: queda `answerBoolean` (null, `[]`, solo sombra, `"wrong"`), descarta `answerString` |
| in/split-lines | — | §10.1, §10.2 | `given[1]` (expresión sin índice): queda `valueBoolean`, descarta `valueString`; Patient: queda `deceasedBoolean`, descarta `deceasedDateTime` |
| in/refcr-ext | — | §9.1 c: `Extension.value[x]` `Reference`+`CodeableReference`, dos órdenes | R4: `valueCodeableReference` ×2 desconocida, queda `valueReference`; R4B, R5: queda `valueCodeableReference`, descarta `valueReference` ×2 |
| in/refcr-params | — | §9.1 c: `Parameters.parameter.value[x]` | R4, R4B: `valueCodeableReference` ×2 desconocida, queda `valueReference`; R5: queda `valueCodeableReference`, descarta `valueReference` ×2 |
| in/card-loser | — | §9.3 cardinalidad, violación en la perdedora | queda `answerBoolean: true`, descarta `answerString: null`; sin error de mínimo |
| in/card-winner | — | §9.3 cardinalidad, violación en la ganadora | queda `answerBoolean: null` (forma), descarta `answerString`; `Validation_VAL_Profile_Minimum` en `enableWhen[0]` |
| in/nested-choice | — | §9.4 choice interno bajo rama ganadora y descartada | comp[0]: queda `valueCodeableConcept`, descarta `valueString`; dentro, `coding[0].extension[0]`: queda `valueBoolean`, descarta `valueString` (expresión `component[0].value[x].coding[0].extension[0]`); comp[1]: queda `valueQuantity`, descarta `valueCodeableConcept`, **sin nada** del choice interno |
| in/given-multi | — | §10.2 multiplicidad | dos `_given` pierden `valueString`; HL7 informa **uno** (hallazgo 1) |
| in/given-multi-distinct | — | control de given-multi | `valueString` (19:28) y `valueInteger` (33:27), misma expresión |
| in/shadow-padding | — | §9.4 arreglos de distinto largo con `null` | name[0] (`_given` más corto), name[1] (`_given` más largo), name[2] (`given[0]` null): queda `valueBoolean`, descarta `valueString` en `Patient.name[i].given.extension[0]` |
| in/three-variants | — | §5 tres variantes | queda `valueString`, descarta `valueBoolean`, `valuePeriod` |
| in/wrapped | — | §5 objeto envuelto | «must be a JSON Array»; queda `valueString`, descarta `valuePeriod` en `Observation.component` (sin índice) |
| in/unknown-suffix | — | §5 `valueFoo` | comp[0]: `valueFoo` desconocida, queda `valueString`; comp[1]: `valueFoo` desconocida, queda `valueString`, descarta `valuePeriod` |
| in/shadow-winner | — | §5 ganadora solo con sombra, perdedora con las dos claves | queda `_valueString`, descarta `valueBoolean`, `_valueBoolean` |
| in/bundle-entry | — | §9.4 Bundle.entry.resource | queda `valueString`, descarta `valuePeriod` en `Bundle.entry[0].resource.component[0]` |
| in/contained | — | §9.4 contained | queda `valueString`, descarta `valuePeriod` en `Observation.contained[0].component[0]` |
| in/params-resource | — | §9.4 Parameters.parameter.resource | queda `valueString`, descarta `valuePeriod` |
| in/split-value | — | §10.1 valor partido | queda `valueString`, descarta `valuePeriod` (10:8) y `valueBoolean` (14:11) (hallazgo 2) |
| in-profiled/reorder | p-reorder (`Period, string`) | §9.1 perfil que reordena | queda `valueString` en los dos órdenes del JSON, descarta `valuePeriod`; sin error de perfil |
| in-profiled/forbid-winner | p-period (`Period`) | §9.1 perfil que prohíbe la ganadora | queda `valueString`, descarta `valuePeriod` (dos órdenes); después `Extension_PROF_Type` «allows for the type Period but found type string» |
| in-profiled/profile | p-code (`code`) | §1 perfil sobre un descartado | par[0], par[1]: queda `valueCode`, descarta `valueString`; par[2]: queda `valueBoolean`, descarta `valueString`, y `Extension_PROF_Type` sobre el booleano |
| in-profiled/t21, t21rev | p-t21 → t-t21 (`bounds` solo `Period`) | §11.3 | queda `boundsDuration`, descarta `boundsPeriod` en `Parameters.parameter[0].value[x].repeat`; `Extension_PROF_Type` y 4 `Validation_VAL_Profile_NotAllowed` sobre `Duration` |
| in-profiled/t21one | p-t21 | §11.3 control | sin descarte; mismos errores de tipo que t21 |
| in-profiled/pcard-loser | p-card (`value[x]` min 1) | §9.3 cardinalidad con perfil, en la perdedora | queda `valueString`, descarta `valuePeriod: null`; sin error |
| in-profiled/pcard-winner | p-card | §9.3 en la ganadora | queda `valueString: null` (forma), descarta `valuePeriod`; mínimo 1 incumplido (`Validation_VAL_Profile_Minimum`) |
| in-profiled/slice-loser | p-slice (cerrado, por tipo, `str`) | §9.3 slicing en la perdedora | queda `valueString`, descarta `valuePeriod`; sin error de slicing |
| in-profiled/slice-winner | p-slice | §9.3 en la ganadora | queda `valueQuantity`, descarta `valueString`; `Validation_VAL_Profile_NotSlice` (cerrado) |
| in-profiled/pattern-loser | p-pattern (`patternCodeableConcept` cs#a) | §9.3 pattern en la perdedora | queda `valueCodeableConcept` (a), descarta `valueString`; sin error |
| in-profiled/pattern-winner | p-pattern | §9.3 en la ganadora | queda `valueCodeableConcept` (b), descarta `valueString`; `TYPE_CHECKS_PATTERN_CC` |
| in-profiled/inv-loser | p-inv (`cv-1`) | §9.3 invariante en la perdedora | queda `valueQuantity`, descarta `valueString: "long"`; sin `cv-1` |
| in-profiled/inv-winner | p-inv | §9.3 en la ganadora | queda `valueString: "long"`, descarta `valuePeriod`; `cv-1` falla en `component[0]` |
| in-profiled/bind-loser | p-bind (required, `vs` local) | §9.3 binding en la perdedora | queda `valueCodeableConcept` (a), descarta `valueString: "zzz"`; sin error |
| in-profiled/bind-winner | p-bind | §9.3 en la ganadora | queda `valueCodeableConcept` (zzz), descarta `valueString`; `Unknown_Code_in` y `Terminology_TX_NoValid_1_CC` |
| in-crash/primitive-pairs | — | (sin choices; forma de primitivos) | aborta la corrida en 4.0.1, 4.3.0 y 5.0.0; excluido |
