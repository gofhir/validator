# memberOf probe, round 2 (#205): HL7 7.0.10 vs gofhir

Cell = `HL7 / gofhir`, derived from the pair `X` and `X.empty()`: X passes and X.empty() fails → true; X fails and X.empty() passes → empty; both fail → false; both pass → empty too (the engine counts an empty result as a pass, so X.empty() is true; the `(pass,pass)` case is marked `empty` and counted separately in the notes). `*` = difference.

VS kinds: whole = `http://hl7.org/fhir/ValueSet/allergyintolerance-clinical` (whole CodeSystem); enum = `vs-enum` (one include, concepts active/inactive); two = `vs-two` (active from allergyintolerance-clinical + active from condition-clinical). cc = `memberOf` on the CodeableConcept; cd = `coding.first().memberOf`.


## R4

| instance | cc-whole | cc-enum | cc-two | cd-whole | cd-enum | cd-two | diffs |
|---|---|---|---|---|---|---|---|
| n1-nosys-active | false | true/false * | false | false/true * | true | false/true * | 3 |
| n2-nosys-active-ver | false | true/false * | false | false/true * | true | false/true * | 3 |
| n3-nosys-display | false | false | false | true/false * | true/false * | true/false * | 3 |
| n4-sys-nocode | false | false | false | true/false * | true/false * | true/false * | 3 |
| n5-sys-nocode-display | false | false | false | true/false * | true/false * | true/false * | 3 |
| n6-control | true/false * | true/false * | true/false * | true | true | true | 3 |
| n7-second-nosys | empty/false * | true/false * | empty/false * | empty/false * | empty/false * | empty/false * | 6 |
| n8-condition-active | false | false | true/false * | false | false | true | 1 |

Differences r4: 25 cells. (Cells without `*` are the same in both.)


### Other messages (r4)

| instance | HL7 | gofhir |
|---|---|---|
| n1-nosys-active | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| n2-nosys-active-ver | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| n3-nosys-display | warning: Coding has neither a system nor a code, so it cannot be validated. A system and a code should be provided | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| n4-sys-nocode | warning: No code provided for CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.1' | warning: No code is provided for the code system 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' |
| n5-sys-nocode-display | warning: No code provided for CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.1' | warning: No code is provided for the code system 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' |
| n6-control | - | - |
| n7-second-nosys | error: Example URLs are not allowed in this context (http://example.org/other) ; warning: A definition for CodeSystem 'http://example.org/other' could not be found, so the code cannot be validated ; warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided | warning: CodeSystem is unknown and can't be validated: http://example.org/other for 'x' ; warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| n8-condition-active | - | - |

## R4B

| instance | cc-whole | cc-enum | cc-two | cd-whole | cd-enum | cd-two | diffs |
|---|---|---|---|---|---|---|---|
| n1-nosys-active | false | true/false * | false | false/true * | true | false/true * | 3 |
| n2-nosys-active-ver | false | true/false * | false | false/true * | true | false/true * | 3 |
| n3-nosys-display | false | false | false | true/false * | true/false * | true/false * | 3 |
| n4-sys-nocode | false | false | false | true/false * | true/false * | true/false * | 3 |
| n5-sys-nocode-display | false | false | false | true/false * | true/false * | true/false * | 3 |
| n6-control | true/false * | true/false * | true/false * | true | true | true | 3 |
| n7-second-nosys | empty/false * | true/false * | empty/false * | empty/false * | empty/false * | empty/false * | 6 |
| n8-condition-active | false | false | true/false * | false | false | true | 1 |

Differences r4b: 25 cells. (Cells without `*` are the same in both.)


### Other messages (r4b)

| instance | HL7 | gofhir |
|---|---|---|
| n1-nosys-active | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| n2-nosys-active-ver | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| n3-nosys-display | warning: Coding has neither a system nor a code, so it cannot be validated. A system and a code should be provided | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| n4-sys-nocode | warning: No code provided for CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.1' | warning: No code is provided for the code system 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' |
| n5-sys-nocode-display | warning: No code provided for CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.1' | warning: No code is provided for the code system 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' |
| n6-control | - | - |
| n7-second-nosys | error: Example URLs are not allowed in this context (http://example.org/other) ; warning: A definition for CodeSystem 'http://example.org/other' could not be found, so the code cannot be validated ; warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided | warning: CodeSystem is unknown and can't be validated: http://example.org/other for 'x' ; warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| n8-condition-active | - | - |

## R5

| instance | cc-whole | cc-enum | cc-two | cd-whole | cd-enum | cd-two | diffs |
|---|---|---|---|---|---|---|---|
| n1-nosys-active | false | true/false * | false | false/true * | true | false/true * | 3 |
| n2-nosys-active-ver | false | true/false * | false | false/true * | true | false/true * | 3 |
| n3-nosys-display | false | false | false | true/false * | true/false * | true/false * | 3 |
| n4-sys-nocode | false | false | false | true/false * | true/false * | true/false * | 3 |
| n5-sys-nocode-display | false | false | false | true/false * | true/false * | true/false * | 3 |
| n6-control | true/false * | true/false * | true/false * | true | true | true | 3 |
| n7-second-nosys | empty/false * | true/false * | empty/false * | empty/false * | empty/false * | empty/false * | 6 |
| n8-condition-active | false | false | true/false * | false | false | true | 1 |

Differences r5: 25 cells. (Cells without `*` are the same in both.)


### Other messages (r5)

| instance | HL7 | gofhir |
|---|---|---|
| n1-nosys-active | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| n2-nosys-active-ver | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| n3-nosys-display | warning: Coding has neither a system nor a code, so it cannot be validated. A system and a code should be provided ; warning: Constraint failed: cod-1: 'A Coding SHOULD NOT have a display unless a code is also present.  Computation on Coding.display alone is generally unsafe.  Consider using CodeableConcept.text' (defined in http://hl7.org/fhir/StructureDefinition/Coding) | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided ; warning: Constraint failed: cod-1: 'A Coding SHOULD NOT have a display unless a code is also present.  Computation on Coding.display alone is generally unsafe.  Consider using CodeableConcept.text' (defined in http://hl7.org/fhir/StructureDefinition/Coding) (Best Practice Recommendation) |
| n4-sys-nocode | warning: No code provided for CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.1' | warning: No code is provided for the code system 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' |
| n5-sys-nocode-display | warning: Constraint failed: cod-1: 'A Coding SHOULD NOT have a display unless a code is also present.  Computation on Coding.display alone is generally unsafe.  Consider using CodeableConcept.text' (defined in http://hl7.org/fhir/StructureDefinition/Coding) ; warning: No code provided for CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.1' | warning: Constraint failed: cod-1: 'A Coding SHOULD NOT have a display unless a code is also present.  Computation on Coding.display alone is generally unsafe.  Consider using CodeableConcept.text' (defined in http://hl7.org/fhir/StructureDefinition/Coding) (Best Practice Recommendation) ; warning: No code is provided for the code system 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' |
| n6-control | - | - |
| n7-second-nosys | error: Example URLs are not allowed in this context (http://example.org/other) ; warning: A definition for CodeSystem 'http://example.org/other' could not be found, so the code cannot be validated ; warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided | warning: CodeSystem is unknown and can't be validated: http://example.org/other for 'x' ; warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| n8-condition-active | - | - |
