# HL7 7.0.10 `-tx n/a`: ValueSet membership with CodeSystem versions (#248)

Cell = `memberOf` (true/false/empty) and, after `|`, the binding verdict: `ok` = no binding message; otherwise message keys (e/w = severity).

Keys: NV = "None of the codings provided are in the value set 'X' …, and a coding from this value set is required"; VD = "The code system … version 'V' in the ValueSet include is different to the one in the value ('W')"; VDV = same with "for the versionless include" (include has no version, Coding has a version differing from the loaded one); NDEF = "A definition for CodeSystem … version 'W' could not be found, so the code cannot be validated. Valid versions: …"; UC = "Unknown code 'c' in the CodeSystem … version 'V'".


## R4 — IG both

| ValueSet | v1a | v2a | v1c | v2c | v3a | a-nover | c-nover |
|---|---|---|---|---|---|---|---|
| pin1 | true \| ok | false \| NV(e) VD(e) | false \| NV(e) UC(e) | false \| NV(e) VD(e) | empty \| NDEF(w) VD(e) | true \| ok | false \| NV(e) UC(e) |
| pin2c | false \| NV(e) VD(e) | false \| NV(e) | false \| NV(e) UC(e) VD(e) | true \| ok | empty \| NDEF(w) VD(e) | false \| NV(e) | true \| ok |
| nover | true \| VDV(w) | true \| ok | false \| NV(e) UC(e) VDV(w) | false \| NV(e) | empty \| NDEF(w) VDV(w) | true \| ok | false \| NV(e) |
| star | empty \| NDEF(w) VD(e) | empty \| NDEF(w) VD(e) | empty \| NDEF(w) UC(e) VD(e) | empty \| NDEF(w) VD(e) | empty \| NDEF(w) VD(e) | empty \| NDEF(w) | empty \| NDEF(w) |
| star-excl1 | empty \| NDEF(w) VD(e) | empty \| NDEF(w) VD(e) | empty \| NDEF(w) UC(e) VD(e) | empty \| NDEF(w) VD(e) | empty \| NDEF(w) VD(e) | empty \| NDEF(w) | empty \| NDEF(w) |
| whole1 | true \| ok | false \| NV(e) VD(e) | false \| NV(e) UC(e) | false \| NV(e) VD(e) | empty \| NDEF(w) VD(e) | true \| ok | false \| NV(e) UC(e) |
| whole-nover | true \| VDV(w) | true \| ok | true \| NV(e) UC(e) VDV(w) | true \| ok | empty \| NDEF(w) VDV(w) | true \| ok | true \| ok |
| excl-nover | empty \| NDEF(w) VD(e) | empty \| NDEF(w) VD(e) | empty \| NDEF(w) UC(e) VD(e) | empty \| NDEF(w) VD(e) | empty \| NDEF(w) VD(e) | empty \| NDEF(w) | empty \| NDEF(w) |
| two-ed | true \| ok | true \| NV(e) | false \| NV(e) UC(e) | true \| ok | false \| NDEF(w) NV(e) | false \| NV(e) | false \| NV(e) |

## R4B — IG both

| ValueSet | v1a | v2a | v1c | v2c | v3a | a-nover | c-nover |
|---|---|---|---|---|---|---|---|
| pin1 | true \| ok | false \| NV(e) VD(e) | false \| NV(e) UC(e) | false \| NV(e) VD(e) | empty \| NDEF(w) VD(e) | true \| ok | false \| NV(e) UC(e) |
| pin2c | false \| NV(e) VD(e) | false \| NV(e) | false \| NV(e) UC(e) VD(e) | true \| ok | empty \| NDEF(w) VD(e) | false \| NV(e) | true \| ok |
| nover | true \| VDV(w) | true \| ok | false \| NV(e) UC(e) VDV(w) | false \| NV(e) | empty \| NDEF(w) VDV(w) | true \| ok | false \| NV(e) |
| star | empty \| NDEF(w) VD(e) | empty \| NDEF(w) VD(e) | empty \| NDEF(w) UC(e) VD(e) | empty \| NDEF(w) VD(e) | empty \| NDEF(w) VD(e) | empty \| NDEF(w) | empty \| NDEF(w) |
| star-excl1 | empty \| NDEF(w) VD(e) | empty \| NDEF(w) VD(e) | empty \| NDEF(w) UC(e) VD(e) | empty \| NDEF(w) VD(e) | empty \| NDEF(w) VD(e) | empty \| NDEF(w) | empty \| NDEF(w) |
| whole1 | true \| ok | false \| NV(e) VD(e) | false \| NV(e) UC(e) | false \| NV(e) VD(e) | empty \| NDEF(w) VD(e) | true \| ok | false \| NV(e) UC(e) |
| whole-nover | true \| VDV(w) | true \| ok | true \| NV(e) UC(e) VDV(w) | true \| ok | empty \| NDEF(w) VDV(w) | true \| ok | true \| ok |
| excl-nover | empty \| NDEF(w) VD(e) | empty \| NDEF(w) VD(e) | empty \| NDEF(w) UC(e) VD(e) | empty \| NDEF(w) VD(e) | empty \| NDEF(w) VD(e) | empty \| NDEF(w) | empty \| NDEF(w) |
| two-ed | true \| ok | true \| NV(e) | false \| NV(e) UC(e) | true \| ok | false \| NDEF(w) NV(e) | false \| NV(e) | false \| NV(e) |

## R5 — IG both

| ValueSet | v1a | v2a | v1c | v2c | v3a | a-nover | c-nover |
|---|---|---|---|---|---|---|---|
| pin1 | true \| ok | false \| NV(e) VD(e) | false \| NV(e) UC(e) | false \| NV(e) VD(e) | empty \| NDEF(w) VD(e) | true \| ok | false \| NV(e) UC(e) |
| pin2c | false \| NV(e) VD(e) | false \| NV(e) | false \| NV(e) UC(e) VD(e) | true \| ok | empty \| NDEF(w) VD(e) | false \| NV(e) | true \| ok |
| nover | true \| VDV(w) | true \| ok | false \| NV(e) UC(e) VDV(w) | false \| NV(e) | empty \| NDEF(w) VDV(w) | true \| ok | false \| NV(e) |
| star | empty \| NDEF(w) VD(e) | empty \| NDEF(w) VD(e) | empty \| NDEF(w) UC(e) VD(e) | empty \| NDEF(w) VD(e) | empty \| NDEF(w) VD(e) | empty \| NDEF(w) | empty \| NDEF(w) |
| star-excl1 | empty \| NDEF(w) VD(e) | empty \| NDEF(w) VD(e) | empty \| NDEF(w) UC(e) VD(e) | empty \| NDEF(w) VD(e) | empty \| NDEF(w) VD(e) | empty \| NDEF(w) | empty \| NDEF(w) |
| whole1 | true \| ok | false \| NV(e) VD(e) | false \| NV(e) UC(e) | false \| NV(e) VD(e) | empty \| NDEF(w) VD(e) | true \| ok | false \| NV(e) UC(e) |
| whole-nover | true \| VDV(w) | true \| ok | true \| NV(e) UC(e) VDV(w) | true \| ok | empty \| NDEF(w) VDV(w) | true \| ok | true \| ok |
| excl-nover | empty \| NDEF(w) VD(e) | empty \| NDEF(w) VD(e) | empty \| NDEF(w) UC(e) VD(e) | empty \| NDEF(w) VD(e) | empty \| NDEF(w) VD(e) | empty \| NDEF(w) | empty \| NDEF(w) |
| two-ed | true \| ok | true \| NV(e) | false \| NV(e) UC(e) | true \| ok | false \| NDEF(w) NV(e) | false \| NV(e) | false \| NV(e) |

## R4 — IG only-v1

| ValueSet | v1a | v2a | v1c | v2c | v3a | a-nover | c-nover |
|---|---|---|---|---|---|---|---|
| pin1 | true \| ok | empty \| NDEF(w) VD(e) | - | - | - | true \| ok | - |
| nover | true \| ok | empty \| NDEF(w) VDV(w) | - | - | - | true \| ok | - |
| star | empty \| NDEF(w) VD(e) | empty \| NDEF(w) VD(e) | - | - | - | empty \| NDEF(w) | - |
| star-excl1 | empty \| NDEF(w) VD(e) | empty \| NDEF(w) VD(e) | - | - | - | empty \| NDEF(w) | - |
| whole-nover | true \| ok | empty \| NDEF(w) VDV(w) | - | - | - | true \| ok | - |

## R4B — IG only-v1

| ValueSet | v1a | v2a | v1c | v2c | v3a | a-nover | c-nover |
|---|---|---|---|---|---|---|---|
| pin1 | true \| ok | empty \| NDEF(w) VD(e) | - | - | - | true \| ok | - |
| nover | true \| ok | empty \| NDEF(w) VDV(w) | - | - | - | true \| ok | - |
| star | empty \| NDEF(w) VD(e) | empty \| NDEF(w) VD(e) | - | - | - | empty \| NDEF(w) | - |
| star-excl1 | empty \| NDEF(w) VD(e) | empty \| NDEF(w) VD(e) | - | - | - | empty \| NDEF(w) | - |
| whole-nover | true \| ok | empty \| NDEF(w) VDV(w) | - | - | - | true \| ok | - |

## R5 — IG only-v1

| ValueSet | v1a | v2a | v1c | v2c | v3a | a-nover | c-nover |
|---|---|---|---|---|---|---|---|
| pin1 | true \| ok | empty \| NDEF(w) VD(e) | - | - | - | true \| ok | - |
| nover | true \| ok | empty \| NDEF(w) VDV(w) | - | - | - | true \| ok | - |
| star | empty \| NDEF(w) VD(e) | empty \| NDEF(w) VD(e) | - | - | - | empty \| NDEF(w) | - |
| star-excl1 | empty \| NDEF(w) VD(e) | empty \| NDEF(w) VD(e) | - | - | - | empty \| NDEF(w) | - |
| whole-nover | true \| ok | empty \| NDEF(w) VDV(w) | - | - | - | true \| ok | - |

## Differences across FHIR versions


Total cells differing: 0

