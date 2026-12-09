# Paso 7: datos variados y mutaciones (plan 2026-12-07-primitive-wrong-json-type)

Generado por `readme.py` desde las salidas de los scripts de este directorio. Las rutas son relativas a este directorio;
`S` es el scratchpad (`.../scratchpad/step7`) con `main/` (git archive de HEAD), `branch/` (rsync del worktree) y `prog/`.

## 1. Equivalencia con main en los ejemplos oficiales (plan §3)

Reproducir: `./equiv.sh $S` (compila `program/main.go` en `main` y en la rama, vuelca los issues por archivo de R4, R4B y R5).

```
r4 files_main=5306 files_branch=5306 issue_lines_main=61086 different_files=0 TYPE_WRONG_JSON_TYPE main=0 branch=0
r4b files_main=2840 files_branch=2840 issue_lines_main=27858 different_files=0 TYPE_WRONG_JSON_TYPE main=0 branch=0
r5 files_main=2822 files_branch=2822 issue_lines_main=29385 different_files=1 TYPE_WRONG_JSON_TYPE main=0 branch=0 Observation-decimal.json
```

SHA-256 de los volcados (`dumps.sha256`):

```
800242b2e9ed19559a3a57db028f9f6ffe0c778370209d656550ae6dd2bc0f94  branch-r4.txt
8d29bf15470f7fa52e0d50835b759e52659fddc8d506bb522a42d4f98613f4dc  branch-r4b.txt
1b7b2c25c93216414ed06e23db1bee2ed511a79fd42040ae132db5740d9260e0  branch-r5.txt
800242b2e9ed19559a3a57db028f9f6ffe0c778370209d656550ae6dd2bc0f94  main-r4.txt
8d29bf15470f7fa52e0d50835b759e52659fddc8d506bb522a42d4f98613f4dc  main-r4b.txt
dafad1b75871c91adbbe00a421befe09fdce3f7b8110d05232e7db57adc292f1  main-r5.txt
```

Diferencias (`diff-files.txt`, `<` solo en main, `>` solo en la rama):

```
## r5 Observation-decimal.json
< error|value|TYPE_INVALID_FORMAT|Observation.component[4].valueQuantity.value|1|3909|Value '1e+16' does not match expected format for type decimal
< error|value|TYPE_INVALID_FORMAT|Observation.component[6].valueQuantity.value|1|4085|Value '-1e+245' does not match expected format for type decimal
```

Clasificación: la única diferencia es `Observation-decimal.json` en R5, donde main informaba `TYPE_INVALID_FORMAT` para los decimales `1e+16` y `-1e+245` (valores numéricos del ejemplo oficial, que HL7 acepta) por la `}` de más de la regex de `decimal` en R5; la errata de `pkg/registry/errata.go` (plan §11) la corrige. Ningún ejemplo oficial tiene un primitivo mal tipado: `TYPE_WRONG_JSON_TYPE` es 0 en main y en la rama (columna `TYPE_WRONG_JSON_TYPE` de `counts.txt`).

## 2. Casos de la puerta (plan §3)

Reproducir: `./gate.sh $S` (CLI de cada árbol, `-package ihe.iti.mhd#4.2.5`, solo errores).

main:
```
== mut-type-000-as-string.json
   errors=0 warnings=14
== mut-type-000.json
   Bundle.entry[1].resource.identifier[0].type.coding[0].system | Error parsing JSON: the primitive value must be a string
   Bundle.entry[1] | Element does not match any defined slice (slicing rules are 'closed')
   errors=2 warnings=14
== mut-type-004.json
   Bundle.entry:SubmissionSet | Minimum cardinality of 'Bundle.entry:SubmissionSet' is 1, but found 0
   Bundle.entry[0].resource.contained[0].identifier[0].value | Error parsing JSON: the primitive value must be a string
   Bundle.entry[0] | Element does not match any defined slice (slicing rules are 'closed')
   errors=3 warnings=13
== mut-type-013.json
   Bundle.entry:SubmissionSet | Minimum cardinality of 'Bundle.entry:SubmissionSet' is 1, but found 0
   Bundle.entry[0].resource.extension[1].valueIdentifier.system | Error parsing JSON: the primitive value must be a string
   Bundle.entry[0] | Element does not match any defined slice (slicing rules are 'closed')
   errors=3 warnings=12
```
rama:
```
== mut-type-000-as-string.json
   errors=0 warnings=14
== mut-type-000.json
   Bundle.entry[1].resource.identifier[0].type.coding[0].system | Error parsing JSON: the primitive value must be a string
   errors=1 warnings=14
== mut-type-004.json
   Bundle.entry[0].resource.contained[0].identifier[0].value | Error parsing JSON: the primitive value must be a string
   errors=1 warnings=13
== mut-type-013.json
   Bundle.entry[0].resource.extension[1].valueIdentifier.system | Error parsing JSON: the primitive value must be a string
   errors=1 warnings=12
```

Lectura: en `mut-type-000` y `-004` la rama da solo el error de tipo (sin `SLICING_NO_MATCH` ni `SLICING_CARDINALITY_MIN`, como HL7). En `mut-type-013` HL7 da `NotSlice` porque `Identifier.system` relativo rompe `DT_Identifier_System`; gofhir no tiene esa regla (ni con el valor bien tipado), así que la rama no da ni `DT_Identifier_System` ni el `NotSlice` que se sigue de él: el criterio de §3 «con `DT_Identifier_System` donde HL7 lo da» no se cumple, por una regla ajena al incremento.

## 3. Metamórficos (plan §4.4)

Reproducir: `go test ./pkg/validator/ -run 'MetamorphicKeyOrder|MetamorphicUnknownExtension|PrimitiveWrongJSONTypeMetamorphic' -count=1 -v`

```
TestPrimitiveWrongJSONTypeMetamorphic: PASS x96
TestPrimitiveWrongJSONTypeMetamorphicKeyOrder: PASS x146
TestPrimitiveWrongJSONTypeMetamorphicUnknownExtension: PASS x146
ok  	github.com/gofhir/validator/v2/pkg/validator	6.667s
```

## 4. Fuzz (plan §4.6)

Reproducir: `./fuzz.sh 120` (desde el worktree; `PWFUZZ_VERSION` fija la versión).

```
4.0.1 exit=0 0 FAIL lines; fuzz: elapsed: 2m0s, execs: 360947 (0/sec), new interesting: 319 (total: 363)
4.3.0 exit=0 0 FAIL lines; fuzz: elapsed: 2m0s, execs: 392881 (0/sec), new interesting: 51 (total: 414)
5.0.0 exit=0 0 FAIL lines; fuzz: elapsed: 2m0s, execs: 460260 (0/sec), new interesting: 58 (total: 472)
```

- 4.0.1: `fuzz: elapsed: 2m0s, execs: 360947 (0/sec), new interesting: 319 (total: 363)`
- 4.3.0: `fuzz: elapsed: 2m0s, execs: 392881 (0/sec), new interesting: 51 (total: 414)`
- 5.0.0: `fuzz: elapsed: 2m0s, execs: 460260 (0/sec), new interesting: 58 (total: 472)`

## 5. Mutaciones (plan §5 y rondas)

Reproducir: `python3 run.py <worktree> $S [Mnn ...]` (copia en `$S/mut-copy`; parche y log por mutación en `mutations/`).

```
M1 KILLED targeted by TestPrimitiveWrongJSONTypeMatchesHL7 | no coaccionar: el valor queda como estaba
M2 KILLED targeted by TestPrimitiveWrongJSONTypeMatchesHL7 | coaccionar e informar el error de tipo dos veces
M3 KILLED targeted by TestPrimitiveWrongJSONTypeKeepsTheSourceText | el texto de un número pasa por float64 (1.50 -> "1.5", un número grande en notación e)
M4 KILLED targeted by TestPrimitiveWrongJSONTypeKeepsTheSourceText | "true" en un boolean sin pasar a booleano
M5 KILLED targeted by TestPrimitiveWrongJSONTypeMatchesHL7 | el error de formato se reemplaza por el de tipo JSON
M6 KILLED targeted by TestPrimitiveWrongJSONTypeMatchesHL7 | Coerced siempre falsa
M7 KILLED targeted by TestPrimitiveWrongJSONTypeDecidesTheSliceByTheText | el conformer cuenta el error de tipo (un subárbol con valores coaccionados no calza)
M8 KILLED targeted by TestPrimitiveWrongJSONTypeMatchesHL7 | un borrado no gana sobre la coerción (§9.2)
M9 KILLED targeted by TestNormalizeWrongJSONTypeMarksTheFinalIndex | el índice del sobreviviente es el original y no el final
M10 KILLED targeted by TestPrimitiveWrongJSONTypeKeepsTheSourceText | "+2" no se escribe en su forma canónica (§10)
M11 KILLED targeted by TestPrimitiveWrongJSONTypeKeepsTheDecimalScale | el gemelo exacto pierde la escala de decimal (§9.1)
M12 KILLED targeted by TestADR006JSONKindCoversEveryPrimitiveOfTheCorePackage | JSONKind con integer64 -> number
M13 KILLED targeted by TestPrimitiveWrongJSONTypeMatchesHL7 | quitar la errata de regex (§11)
M14 KILLED targeted by TestNormalizeWrongJSONTypeWhenEditsFail | informar TYPE_WRONG_JSON_TYPE aun si apply falla
M15 KILLED targeted by TestPrimitiveWrongJSONTypeDroppedCompanionHasNoTypeError | settle no mira los ancestros del padre de la coerción (§12, R1-1)
E1 KILLED targeted by TestNormalizeWrongJSONTypeMarksTheFinalIndex | la marca de coerción ignora el índice (siempre -1)
E2 KILLED targeted by TestPrimitiveWrongJSONTypeMatchesHL7 | los ítems de un arreglo primitivo no se anotan
E3 KILLED targeted by TestPrimitiveWrongJSONTypeMetamorphic | un booleano escrito donde va un string no se coacciona a "true"/"false"
```

Sobrevivientes de la primera corrida y su endurecimiento (`mutations/survivors.txt`):

```
Mutaciones que sobrevivieron a los tests dirigidos en la primera corrida y el test que se endureció (esperados del plan
§1, §8.1 y §9.2, no de correr gofhir; los -before-hardening-full.log son la corrida de los paquetes completos que tampoco
las mató):
M4  "true" sin pasar a booleano: pkg/validator/primitive_wrong_json_type_test.go, TestPrimitiveWrongJSONTypeKeepsTheSourceText,
    caso nuevo c-bool-true (instances/c-bool-true.json, profiles/prof-bool-true-*.json): la invariante `active = true` se cumple
    con "active": "true" (plan §1: "true" -> true; b-active-true de HL7 fija que la entry calza). No hay corrida de HL7 de esa
    invariante.
M9  índice original en vez del final: pkg/structural/normalize_test.go, TestNormalizeWrongJSONTypeMarksTheFinalIndex.
E1  marca sin índice: el mismo test.
M14 informar aunque apply falle: pkg/structural/normalize_test.go, TestNormalizeWrongJSONTypeWhenEditsFail.
Por qué sobrevivían M9 y E1: el valor coaccionado de un tipo string siempre es compatible con el tipo, así que una marca de
más o de menos no cambia ningún issue; solo se vería en un primitivo booleano o numérico que se repite (no se midió si el core
tiene alguno) o preguntando a Normalized.Coerced, que es lo que hace el test nuevo.
```

Total: 18 mutaciones, 18 muertas.

## 6. Costo

Reproducir: `./perf.sh $S 6` (intercalado main/rama, `/usr/bin/time -l`).

```
# corridas (intercaladas main/branch), R4: ejemplos oficiales; ns = tiempo de validar todos tras el calentamiento
main run=1 ns=45941446833 rss_bytes=658358272 cpu_s=31.21 issues=61086
branch run=1 ns=41705660167 rss_bytes=689684480 cpu_s=31.66 issues=61086
main run=2 ns=28099480666 rss_bytes=743489536 cpu_s=30.03 issues=61086
branch run=2 ns=29119793375 rss_bytes=793788416 cpu_s=30 issues=61086
main run=3 ns=29419033833 rss_bytes=657637376 cpu_s=29.49 issues=61086
branch run=3 ns=42973780750 rss_bytes=624345088 cpu_s=34.54 issues=61086
main run=4 ns=30252692167 rss_bytes=721862656 cpu_s=30.41 issues=61086
branch run=4 ns=28631659584 rss_bytes=789512192 cpu_s=30.11 issues=61086
main run=5 ns=30570438041 rss_bytes=628670464 cpu_s=31.17 issues=61086
branch run=5 ns=29645510917 rss_bytes=789790720 cpu_s=30.6 issues=61086
main run=6 ns=28419684666 rss_bytes=792739840 cpu_s=30.1 issues=61086
branch run=6 ns=31489282542 rss_bytes=813268992 cpu_s=30.1 issues=61086
main: runs=6 ns_median=29835863000 ns_min=28099480666 rss_median_MiB=658.1 rss_max_MiB=756.0 cpu_user+sys_s_median=30.3 cpu_min=29.5 issues=['61086']
branch: runs=6 ns_median=30567396729 ns_min=28631659584 rss_median_MiB=753.1 rss_max_MiB=775.6 cpu_user+sys_s_median=30.4 cpu_min=30.0 issues=['61086']
branch/main: ns_median 1.025  ns_min 1.019  rss_median 1.144  cpu_median 1.003  cpu_min 1.017
```

## `make check`

