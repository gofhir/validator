# memberOf probe (#205): HL7 7.0.10 vs gofhir (main a19b5d99)

Value set: `http://hl7.org/fhir/ValueSet/allergyintolerance-clinical` (present in the embedded R4 4.0.1, R4B 4.3.0 and R5 5.0.0 cores; includes the whole CodeSystem `http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical`). Cell = `HL7/gofhir`, P=constraint passes, F=constraint fails, `*` = difference.

Keys: mo-cc = `memberOf(vs)` on the CodeableConcept; mo-coding = `coding.first().memberOf(vs)`; mo-code = `coding.code.first().memberOf(vs)`; mo-novs = `memberOf(<non-existent VS>)`.


## R4

| instance | mo-cc | mo-coding | mo-code | mo-novs | diffs |
|---|---|---|---|---|---|
| i01-right | P/F * | P/P | P/P | F/F | 1 |
| i02-nosystem | F/F | F/P * | P/P | F/F | 1 |
| i03-wrongsystem | F/F | F/F | P/P | F/F | 0 |
| i04-wrongcode | F/F | F/F | F/F | F/F | 0 |
| i05-second-matches | P/F * | F/F | F/F | F/F | 1 |
| i06-none-match | F/F | F/F | F/F | F/F | 0 |
| i07-system-nocode | F/F | P/F * | F/F | F/F | 1 |
| i08-text-only | F/F | F/F | F/F | F/F | 0 |
| i09-version | P/F * | P/P | P/P | F/F | 1 |
| i10-system-ext | F/F | F/P * | P/P | F/F | 1 |
| i11-second-no-system-matches | F/F | F/F | F/F | F/F | 0 |
| i12-resolved-inactive | P/F * | P/P | P/P | F/F | 1 |
| m1 | F/F | F/P * | P/P | F/F | 1 |
| m2 | F/F | F/F | P/P | F/F | 0 |
| m3 | F/F | F/F | F/F | F/F | 0 |

Differences r4: 8 cells in 8 instances.


### Other messages (r4)

| instance | HL7 | gofhir |
|---|---|---|
| i01-right | - | - |
| i02-nosystem | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided @ Observation.code.coding[0] | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided @ Observation.code.coding[0] |
| i03-wrongsystem | error: Example URLs are not allowed in this context (http://example.org/other) @ Observation.code.coding[0].system ; warning: A definition for CodeSystem 'http://example.org/other' could not be found, so the code cannot be validated @ Observation.code.coding[0].system | warning: CodeSystem is unknown and can't be validated: http://example.org/other for 'active' @ Observation.code.coding[0].system |
| i04-wrongcode | error: Unknown code 'bogus' in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.1' @ Observation.code.coding[0].code | error: The code 'bogus' is not valid in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' @ Observation.code.coding[0].code |
| i05-second-matches | error: Example URLs are not allowed in this context (http://example.org/other) @ Observation.code.coding[0].system ; warning: A definition for CodeSystem 'http://example.org/other' could not be found, so the code cannot be validated @ Observation.code.coding[0].system | warning: CodeSystem is unknown and can't be validated: http://example.org/other for 'x' @ Observation.code.coding[0].system |
| i06-none-match | error: Example URLs are not allowed in this context (http://example.org/other) @ Observation.code.coding[0].system ; error: Unknown code 'bogus' in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.1' @ Observation.code.coding[1].code ; warning: A definition for CodeSystem 'http://example.org/other' could not be found, so the code cannot be validated @ Observation.code.coding[0].system | error: The code 'bogus' is not valid in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' @ Observation.code.coding[1].code ; warning: CodeSystem is unknown and can't be validated: http://example.org/other for 'x' @ Observation.code.coding[0].system |
| i07-system-nocode | warning: No code provided for CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.1' @ Observation.code.coding[0] | warning: No code is provided for the code system 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' @ Observation.code.coding[0].code |
| i08-text-only | - | - |
| i09-version | - | warning: The CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.0' is not known (versions known: 4.0.1, 1.0.1), so its codes cannot be validated @ Observation.code.coding[0].system |
| i10-system-ext | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided @ Observation.code.coding[0] | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided @ Observation.code.coding[0] |
| i11-second-no-system-matches | error: Unknown code 'bogus' in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.1' @ Observation.code.coding[0].code ; warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided @ Observation.code.coding[1] | error: The code 'bogus' is not valid in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' @ Observation.code.coding[0].code ; warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided @ Observation.code.coding[1] |
| i12-resolved-inactive | - | - |
| m1 | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided @ Observation.code.coding[0] | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided @ Observation.code.coding[0] |
| m2 | warning: A definition for CodeSystem 'http://hl7.org/fhir/ValueSet/allergyintolerance-clinical' could not be found, so the code cannot be validated @ Observation.code.coding[0].system | warning: CodeSystem is unknown and can't be validated: http://hl7.org/fhir/ValueSet/allergyintolerance-clinical for 'active' @ Observation.code.coding[0].system |
| m3 | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided @ Observation.code.coding[0] | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided @ Observation.code.coding[0] |

## R4B

| instance | mo-cc | mo-coding | mo-code | mo-novs | diffs |
|---|---|---|---|---|---|
| i01-right | P/F * | P/P | P/P | F/F | 1 |
| i02-nosystem | F/F | F/P * | P/P | F/F | 1 |
| i03-wrongsystem | F/F | F/F | P/P | F/F | 0 |
| i04-wrongcode | F/F | F/F | F/F | F/F | 0 |
| i05-second-matches | P/F * | F/F | F/F | F/F | 1 |
| i06-none-match | F/F | F/F | F/F | F/F | 0 |
| i07-system-nocode | F/F | P/F * | F/F | F/F | 1 |
| i08-text-only | F/F | F/F | F/F | F/F | 0 |
| i09-version | P/F * | P/P | P/P | F/F | 1 |
| i10-system-ext | F/F | F/P * | P/P | F/F | 1 |
| i11-second-no-system-matches | F/F | F/F | F/F | F/F | 0 |
| i12-resolved-inactive | P/F * | P/P | P/P | F/F | 1 |
| m1 | F/F | F/P * | P/P | F/F | 1 |
| m2 | F/F | F/F | P/P | F/F | 0 |
| m3 | F/F | F/F | F/F | F/F | 0 |

Differences r4b: 8 cells in 8 instances.


### Other messages (r4b)

| instance | HL7 | gofhir |
|---|---|---|
| i01-right | - | - |
| i02-nosystem | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided @ Observation.code.coding[0] | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided @ Observation.code.coding[0] |
| i03-wrongsystem | error: Example URLs are not allowed in this context (http://example.org/other) @ Observation.code.coding[0].system ; warning: A definition for CodeSystem 'http://example.org/other' could not be found, so the code cannot be validated @ Observation.code.coding[0].system | warning: CodeSystem is unknown and can't be validated: http://example.org/other for 'active' @ Observation.code.coding[0].system |
| i04-wrongcode | error: Unknown code 'bogus' in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.1' @ Observation.code.coding[0].code | error: The code 'bogus' is not valid in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' @ Observation.code.coding[0].code |
| i05-second-matches | error: Example URLs are not allowed in this context (http://example.org/other) @ Observation.code.coding[0].system ; warning: A definition for CodeSystem 'http://example.org/other' could not be found, so the code cannot be validated @ Observation.code.coding[0].system | warning: CodeSystem is unknown and can't be validated: http://example.org/other for 'x' @ Observation.code.coding[0].system |
| i06-none-match | error: Example URLs are not allowed in this context (http://example.org/other) @ Observation.code.coding[0].system ; error: Unknown code 'bogus' in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.1' @ Observation.code.coding[1].code ; warning: A definition for CodeSystem 'http://example.org/other' could not be found, so the code cannot be validated @ Observation.code.coding[0].system | error: The code 'bogus' is not valid in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' @ Observation.code.coding[1].code ; warning: CodeSystem is unknown and can't be validated: http://example.org/other for 'x' @ Observation.code.coding[0].system |
| i07-system-nocode | warning: No code provided for CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.1' @ Observation.code.coding[0] | warning: No code is provided for the code system 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' @ Observation.code.coding[0].code |
| i08-text-only | - | - |
| i09-version | - | warning: The CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.0' is not known (versions known: 4.3.0, 1.0.1), so its codes cannot be validated @ Observation.code.coding[0].system |
| i10-system-ext | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided @ Observation.code.coding[0] | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided @ Observation.code.coding[0] |
| i11-second-no-system-matches | error: Unknown code 'bogus' in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.1' @ Observation.code.coding[0].code ; warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided @ Observation.code.coding[1] | error: The code 'bogus' is not valid in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' @ Observation.code.coding[0].code ; warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided @ Observation.code.coding[1] |
| i12-resolved-inactive | - | - |
| m1 | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided @ Observation.code.coding[0] | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided @ Observation.code.coding[0] |
| m2 | warning: A definition for CodeSystem 'http://hl7.org/fhir/ValueSet/allergyintolerance-clinical' could not be found, so the code cannot be validated @ Observation.code.coding[0].system | warning: CodeSystem is unknown and can't be validated: http://hl7.org/fhir/ValueSet/allergyintolerance-clinical for 'active' @ Observation.code.coding[0].system |
| m3 | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided @ Observation.code.coding[0] | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided @ Observation.code.coding[0] |

## R5

| instance | mo-cc | mo-coding | mo-code | mo-novs | diffs |
|---|---|---|---|---|---|
| i01-right | P/F * | P/P | P/P | F/F | 1 |
| i02-nosystem | F/F | F/P * | P/P | F/F | 1 |
| i03-wrongsystem | F/F | F/F | P/P | F/F | 0 |
| i04-wrongcode | F/F | F/F | F/F | F/F | 0 |
| i05-second-matches | P/F * | F/F | F/F | F/F | 1 |
| i06-none-match | F/F | F/F | F/F | F/F | 0 |
| i07-system-nocode | F/F | P/F * | F/F | F/F | 1 |
| i08-text-only | F/F | F/F | F/F | F/F | 0 |
| i09-version | P/F * | P/P | P/P | F/F | 1 |
| i10-system-ext | F/F | F/P * | P/P | F/F | 1 |
| i11-second-no-system-matches | F/F | F/F | F/F | F/F | 0 |
| i12-resolved-inactive | P/F * | P/P | P/P | F/F | 1 |
| m1 | F/F | F/P * | P/P | F/F | 1 |
| m2 | F/F | F/F | P/P | F/F | 0 |
| m3 | F/F | F/F | F/F | F/F | 0 |

Differences r5: 8 cells in 8 instances.


### Other messages (r5)

| instance | HL7 | gofhir |
|---|---|---|
| i01-right | - | - |
| i02-nosystem | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided @ Observation.code.coding[0] | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided @ Observation.code.coding[0] |
| i03-wrongsystem | error: Example URLs are not allowed in this context (http://example.org/other) @ Observation.code.coding[0].system ; warning: A definition for CodeSystem 'http://example.org/other' could not be found, so the code cannot be validated @ Observation.code.coding[0].system | warning: CodeSystem is unknown and can't be validated: http://example.org/other for 'active' @ Observation.code.coding[0].system |
| i04-wrongcode | error: Unknown code 'bogus' in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.1' @ Observation.code.coding[0].code | error: The code 'bogus' is not valid in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' @ Observation.code.coding[0].code |
| i05-second-matches | error: Example URLs are not allowed in this context (http://example.org/other) @ Observation.code.coding[0].system ; warning: A definition for CodeSystem 'http://example.org/other' could not be found, so the code cannot be validated @ Observation.code.coding[0].system | warning: CodeSystem is unknown and can't be validated: http://example.org/other for 'x' @ Observation.code.coding[0].system |
| i06-none-match | error: Example URLs are not allowed in this context (http://example.org/other) @ Observation.code.coding[0].system ; error: Unknown code 'bogus' in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.1' @ Observation.code.coding[1].code ; warning: A definition for CodeSystem 'http://example.org/other' could not be found, so the code cannot be validated @ Observation.code.coding[0].system | error: The code 'bogus' is not valid in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' @ Observation.code.coding[1].code ; warning: CodeSystem is unknown and can't be validated: http://example.org/other for 'x' @ Observation.code.coding[0].system |
| i07-system-nocode | warning: No code provided for CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.1' @ Observation.code.coding[0] | warning: No code is provided for the code system 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' @ Observation.code.coding[0].code |
| i08-text-only | - | - |
| i09-version | - | warning: The CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.0' is not known (versions known: 1.0.1), so its codes cannot be validated @ Observation.code.coding[0].system |
| i10-system-ext | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided @ Observation.code.coding[0] | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided @ Observation.code.coding[0] |
| i11-second-no-system-matches | error: Unknown code 'bogus' in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.1' @ Observation.code.coding[0].code ; warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided @ Observation.code.coding[1] | error: The code 'bogus' is not valid in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' @ Observation.code.coding[0].code ; warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided @ Observation.code.coding[1] |
| i12-resolved-inactive | - | - |
| m1 | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided @ Observation.code.coding[0] | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided @ Observation.code.coding[0] |
| m2 | warning: A definition for CodeSystem 'http://hl7.org/fhir/ValueSet/allergyintolerance-clinical' could not be found, so the code cannot be validated @ Observation.code.coding[0].system | warning: CodeSystem is unknown and can't be validated: http://hl7.org/fhir/ValueSet/allergyintolerance-clinical for 'active' @ Observation.code.coding[0].system |
| m3 | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided @ Observation.code.coding[0] | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided @ Observation.code.coding[0] |
