# HL7 7.0.10 `-tx n/a`: removed codes, lockedDate, URI-style versions (#248, round 2)

Cell = `memberOf` (true/false/empty) \| binding messages (`ok` = none; Mn = message in the legend; [e]/[w] severity in legend).


## R4 — group A

| ValueSet | d-v1 | d-v2 | d-nover | a-v1 | a-v2 |
|---|---|---|---|---|---|
| rm-whole-nover | false \| M1 M2 | false \| M3 M2 | false \| M3 M2 | true \| M1 | true \| ok |
| rm-enum-nover | false \| M1 M4 | false \| M3 M4 | false \| M3 M4 | false \| M1 M5 | false \| M5 |
| rm-locked | false \| M1 M6 | false \| M3 M6 | false \| M3 M6 | true \| M1 | true \| ok |

## R4 — group B

| ValueSet | a-20240101 | a-20250101 | a-nover |
|---|---|---|---|
| uri-ed | true \| ok | true \| ok | empty \| M7 |
| uri-exact | true \| ok | false \| M8 M9 | true \| ok |

## R4B — group A

| ValueSet | d-v1 | d-v2 | d-nover | a-v1 | a-v2 |
|---|---|---|---|---|---|
| rm-whole-nover | false \| M1 M2 | false \| M3 M2 | false \| M3 M2 | true \| M1 | true \| ok |
| rm-enum-nover | false \| M1 M4 | false \| M3 M4 | false \| M3 M4 | false \| M1 M5 | false \| M5 |
| rm-locked | false \| M1 M6 | false \| M3 M6 | false \| M3 M6 | true \| M1 | true \| ok |

## R4B — group B

| ValueSet | a-20240101 | a-20250101 | a-nover |
|---|---|---|---|
| uri-ed | true \| ok | true \| ok | empty \| M7 |
| uri-exact | true \| ok | false \| M8 M9 | true \| ok |

## R5 — group A

| ValueSet | d-v1 | d-v2 | d-nover | a-v1 | a-v2 |
|---|---|---|---|---|---|
| rm-whole-nover | false \| M1 M2 | false \| M3 M2 | false \| M3 M2 | true \| M1 | true \| ok |
| rm-enum-nover | false \| M1 M4 | false \| M3 M4 | false \| M3 M4 | false \| M1 M5 | false \| M5 |
| rm-locked | false \| M1 M6 | false \| M3 M6 | false \| M3 M6 | true \| M1 | true \| ok |

## R5 — group B

| ValueSet | a-20240101 | a-20250101 | a-nover |
|---|---|---|---|
| uri-ed | true \| ok | true \| ok | empty \| M7 |
| uri-exact | true \| ok | false \| M8 M9 | true \| ok |

## Differences across FHIR versions


Total cells differing: 0

## Message legend

- **M1** [w] The code system '…/CodeSystem/cs-rm' version '2' for the versionless include in the ValueSet include is different to the one in the value ('1')
- **M2** [e] None of the codings provided are in the value set 'Vsrmwholenover' (…/ValueSet/vs-rm-whole-nover), and a coding from this value set is required) (codes = …/CodeSystem/cs-rm#d)
- **M3** [e] Unknown code 'd' in the CodeSystem '…/CodeSystem/cs-rm' version '2'
- **M4** [e] None of the codings provided are in the value set 'Vsrmenumnover' (…/ValueSet/vs-rm-enum-nover), and a coding from this value set is required) (codes = …/CodeSystem/cs-rm#d)
- **M5** [e] None of the codings provided are in the value set 'Vsrmenumnover' (…/ValueSet/vs-rm-enum-nover), and a coding from this value set is required) (codes = …/CodeSystem/cs-rm#a)
- **M6** [e] None of the codings provided are in the value set 'Vsrmlocked' (…/ValueSet/vs-rm-locked), and a coding from this value set is required) (codes = …/CodeSystem/cs-rm#d)
- **M7** [w] A definition for CodeSystem '…/CodeSystem/cs-uri' version 'http://example.org/ed/1' could not be found, so the code cannot be validated. Valid versions: http://example.org/ed/1/version/20240101 or http://example.org/ed/1/version/20250101
- **M8** [e] The code system '…/CodeSystem/cs-uri' version 'http://example.org/ed/1/version/20240101' in the ValueSet include is different to the one in the value ('http://example.org/ed/1/version/20250101')
- **M9** [e] None of the codings provided are in the value set 'Vsuriexact' (…/ValueSet/vs-uri-exact), and a coding from this value set is required) (codes = …/CodeSystem/cs-uri#a)
