# memberOf probe, round 4 (#205): HL7 7.0.10, versioned CodeSystem

Cell = HL7 result derived from `X` and `X.empty()`: X passes & X.empty() fails → true; X fails & X.empty() passes → empty; both fail → false; both pass → empty (an empty result counts as a pass).

CodeSystem `http://example.org/fhir/CodeSystem/cs-ver` (complete): v1 = {a,b}, v2 = {a,b,c}. vs-pin1 = include v1 [a]; vs-star-excl1 = include `*` [a] exclude v1 [a]; vs-pin2c = include v2 [c]. cc = `memberOf` on the CodeableConcept; cd = `coding.first().memberOf`.


## R4

| instance | cc-pin1 | cc-star-excl1 | cc-pin2c | cd-pin1 | cd-star-excl1 | cd-pin2c |
|---|---|---|---|---|---|---|
| a-nosys | true | false | false | true | false | false |
| a-sys-nover | true | empty | false | true | empty | false |
| c-nosys-v2 | false | false | true | false | false | true |
| c-v1-sys | false | empty | false | false | empty | false |
| v1a-nosys | true | false | false | true | false | false |
| v1a-sys | true | empty | false | true | empty | false |
| v2a-nosys | true | false | false | true | false | false |
| v2a-sys | false | empty | false | false | empty | false |

### Other messages (r4)

| instance | HL7 |
|---|---|
| a-nosys | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| a-sys-nover | information: Reference to draft CodeSystem http://example.org/fhir/CodeSystem/cs-ver|2 |
| c-nosys-v2 | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| c-v1-sys | error: Unknown code 'c' in the CodeSystem 'http://example.org/fhir/CodeSystem/cs-ver' version '1' ; information: Reference to draft CodeSystem http://example.org/fhir/CodeSystem/cs-ver|1 |
| v1a-nosys | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| v1a-sys | information: Reference to draft CodeSystem http://example.org/fhir/CodeSystem/cs-ver|1 |
| v2a-nosys | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| v2a-sys | information: Reference to draft CodeSystem http://example.org/fhir/CodeSystem/cs-ver|2 |

## R4B

| instance | cc-pin1 | cc-star-excl1 | cc-pin2c | cd-pin1 | cd-star-excl1 | cd-pin2c |
|---|---|---|---|---|---|---|
| a-nosys | true | false | false | true | false | false |
| a-sys-nover | true | empty | false | true | empty | false |
| c-nosys-v2 | false | false | true | false | false | true |
| c-v1-sys | false | empty | false | false | empty | false |
| v1a-nosys | true | false | false | true | false | false |
| v1a-sys | true | empty | false | true | empty | false |
| v2a-nosys | true | false | false | true | false | false |
| v2a-sys | false | empty | false | false | empty | false |

### Other messages (r4b)

| instance | HL7 |
|---|---|
| a-nosys | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| a-sys-nover | information: Reference to draft CodeSystem http://example.org/fhir/CodeSystem/cs-ver|2 |
| c-nosys-v2 | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| c-v1-sys | error: Unknown code 'c' in the CodeSystem 'http://example.org/fhir/CodeSystem/cs-ver' version '1' ; information: Reference to draft CodeSystem http://example.org/fhir/CodeSystem/cs-ver|1 |
| v1a-nosys | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| v1a-sys | information: Reference to draft CodeSystem http://example.org/fhir/CodeSystem/cs-ver|1 |
| v2a-nosys | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| v2a-sys | information: Reference to draft CodeSystem http://example.org/fhir/CodeSystem/cs-ver|2 |

## R5

| instance | cc-pin1 | cc-star-excl1 | cc-pin2c | cd-pin1 | cd-star-excl1 | cd-pin2c |
|---|---|---|---|---|---|---|
| a-nosys | true | false | false | true | false | false |
| a-sys-nover | true | empty | false | true | empty | false |
| c-nosys-v2 | false | false | true | false | false | true |
| c-v1-sys | false | empty | false | false | empty | false |
| v1a-nosys | true | false | false | true | false | false |
| v1a-sys | true | empty | false | true | empty | false |
| v2a-nosys | true | false | false | true | false | false |
| v2a-sys | false | empty | false | false | empty | false |

### Other messages (r5)

| instance | HL7 |
|---|---|
| a-nosys | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| a-sys-nover | information: Reference to draft CodeSystem http://example.org/fhir/CodeSystem/cs-ver|2 |
| c-nosys-v2 | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| c-v1-sys | error: Unknown code 'c' in the CodeSystem 'http://example.org/fhir/CodeSystem/cs-ver' version '1' ; information: Reference to draft CodeSystem http://example.org/fhir/CodeSystem/cs-ver|1 |
| v1a-nosys | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| v1a-sys | information: Reference to draft CodeSystem http://example.org/fhir/CodeSystem/cs-ver|1 |
| v2a-nosys | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| v2a-sys | information: Reference to draft CodeSystem http://example.org/fhir/CodeSystem/cs-ver|2 |

## Differences across R4/R4B/R5 (constraint cells)

Instances differing: none

