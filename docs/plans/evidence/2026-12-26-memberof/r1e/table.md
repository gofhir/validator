# memberOf probe, round 1e (#205): r1's 15 instances re-measured with `.empty()` twins, plus two fixtures. HL7 7.0.10 vs gofhir

Cell = `HL7 / gofhir`, from the pair `X` and `X.empty()`: X passes and X.empty() fails -> true; X fails and X.empty() passes -> empty; both fail -> false. `*` = difference.

Columns: cc = `memberOf(whole)` on the CodeableConcept; coding = `coding.first().memberOf(whole)`; code = `coding.code.first().memberOf(whole)`; novs = non-existent value set; cc-onetwo / coding-onetwo = `vs-onetwo` (two includes, only the first lists `active`). f1 = code+display without version vs whole; f2 = code+version.


## R4

| instance | cc | coding | code | novs | cc-onetwo | coding-onetwo | diffs |
|---|---|---|---|---|---|---|---|
| f1-code-display | false | false/true * | true | empty/false * | false | false/true * | 3 |
| f2-code-version | false | false/true * | true | empty/false * | false | false/true * | 3 |
| i01-right | true/false * | true | true | empty/false * | true/false * | true | 3 |
| i02-nosystem | false | false/true * | true | empty/false * | false | false/true * | 3 |
| i03-wrongsystem | empty/false * | empty/false * | true | empty/false * | empty/false * | empty/false * | 5 |
| i04-wrongcode | false | false | false | empty/false * | false | false | 1 |
| i05-second-matches | true/false * | empty/false * | false | empty/false * | true/false * | empty/false * | 5 |
| i06-none-match | empty/false * | empty/false * | false | empty/false * | empty/false * | empty/false * | 5 |
| i07-system-nocode | false | true/false * | empty | empty/false * | false | true/false * | 3 |
| i08-text-only | false | empty | empty | empty/false * | false | empty | 1 |
| i09-version | true/false * | true | true | empty/false * | true/false * | true | 3 |
| i10-system-ext | false | false/true * | true | empty/false * | false | false/true * | 3 |
| i11-second-no-system-matches | false | false | false | empty/false * | false | false | 1 |
| i12-resolved-inactive | true/false * | true | true | empty/false * | true/false * | true | 3 |
| m1 | false | false/true * | true | empty/false * | false | false/true * | 3 |
| m2 | empty/false * | false | true | empty/false * | empty/false * | false | 3 |
| m3 | false | false | false | empty/false * | false | false | 1 |

Differences r4: 49 cells. (Cells without `*` are the same in both.)


### Other messages (r4)

| instance | HL7 | gofhir |
|---|---|---|
| f1-code-display | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| f2-code-version | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| i01-right | - | - |
| i02-nosystem | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| i03-wrongsystem | error: Example URLs are not allowed in this context (http://example.org/other) ; warning: A definition for CodeSystem 'http://example.org/other' could not be found, so the code cannot be validated | warning: CodeSystem is unknown and can't be validated: http://example.org/other for 'active' |
| i04-wrongcode | error: Unknown code 'bogus' in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.1' | error: The code 'bogus' is not valid in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' |
| i05-second-matches | error: Example URLs are not allowed in this context (http://example.org/other) ; warning: A definition for CodeSystem 'http://example.org/other' could not be found, so the code cannot be validated | warning: CodeSystem is unknown and can't be validated: http://example.org/other for 'x' |
| i06-none-match | error: Example URLs are not allowed in this context (http://example.org/other) ; error: Unknown code 'bogus' in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.1' ; warning: A definition for CodeSystem 'http://example.org/other' could not be found, so the code cannot be validated | error: The code 'bogus' is not valid in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' ; warning: CodeSystem is unknown and can't be validated: http://example.org/other for 'x' |
| i07-system-nocode | warning: No code provided for CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.1' | warning: No code is provided for the code system 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' |
| i08-text-only | - | - |
| i09-version | - | warning: The CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.0' is not known (versions known: 4.0.1, 1.0.1), so its codes cannot be validated |
| i10-system-ext | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| i11-second-no-system-matches | error: Unknown code 'bogus' in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.1' ; warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided | error: The code 'bogus' is not valid in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' ; warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| i12-resolved-inactive | - | - |
| m1 | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| m2 | warning: A definition for CodeSystem 'http://hl7.org/fhir/ValueSet/allergyintolerance-clinical' could not be found, so the code cannot be validated | warning: CodeSystem is unknown and can't be validated: http://hl7.org/fhir/ValueSet/allergyintolerance-clinical for 'active' |
| m3 | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |

## R4B

| instance | cc | coding | code | novs | cc-onetwo | coding-onetwo | diffs |
|---|---|---|---|---|---|---|---|
| f1-code-display | false | false/true * | true | empty/false * | false | false/true * | 3 |
| f2-code-version | false | false/true * | true | empty/false * | false | false/true * | 3 |
| i01-right | true/false * | true | true | empty/false * | true/false * | true | 3 |
| i02-nosystem | false | false/true * | true | empty/false * | false | false/true * | 3 |
| i03-wrongsystem | empty/false * | empty/false * | true | empty/false * | empty/false * | empty/false * | 5 |
| i04-wrongcode | false | false | false | empty/false * | false | false | 1 |
| i05-second-matches | true/false * | empty/false * | false | empty/false * | true/false * | empty/false * | 5 |
| i06-none-match | empty/false * | empty/false * | false | empty/false * | empty/false * | empty/false * | 5 |
| i07-system-nocode | false | true/false * | empty | empty/false * | false | true/false * | 3 |
| i08-text-only | false | empty | empty | empty/false * | false | empty | 1 |
| i09-version | true/false * | true | true | empty/false * | true/false * | true | 3 |
| i10-system-ext | false | false/true * | true | empty/false * | false | false/true * | 3 |
| i11-second-no-system-matches | false | false | false | empty/false * | false | false | 1 |
| i12-resolved-inactive | true/false * | true | true | empty/false * | true/false * | true | 3 |
| m1 | false | false/true * | true | empty/false * | false | false/true * | 3 |
| m2 | empty/false * | false | true | empty/false * | empty/false * | false | 3 |
| m3 | false | false | false | empty/false * | false | false | 1 |

Differences r4b: 49 cells. (Cells without `*` are the same in both.)


### Other messages (r4b)

| instance | HL7 | gofhir |
|---|---|---|
| f1-code-display | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| f2-code-version | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| i01-right | - | - |
| i02-nosystem | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| i03-wrongsystem | error: Example URLs are not allowed in this context (http://example.org/other) ; warning: A definition for CodeSystem 'http://example.org/other' could not be found, so the code cannot be validated | warning: CodeSystem is unknown and can't be validated: http://example.org/other for 'active' |
| i04-wrongcode | error: Unknown code 'bogus' in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.1' | error: The code 'bogus' is not valid in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' |
| i05-second-matches | error: Example URLs are not allowed in this context (http://example.org/other) ; warning: A definition for CodeSystem 'http://example.org/other' could not be found, so the code cannot be validated | warning: CodeSystem is unknown and can't be validated: http://example.org/other for 'x' |
| i06-none-match | error: Example URLs are not allowed in this context (http://example.org/other) ; error: Unknown code 'bogus' in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.1' ; warning: A definition for CodeSystem 'http://example.org/other' could not be found, so the code cannot be validated | error: The code 'bogus' is not valid in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' ; warning: CodeSystem is unknown and can't be validated: http://example.org/other for 'x' |
| i07-system-nocode | warning: No code provided for CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.1' | warning: No code is provided for the code system 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' |
| i08-text-only | - | - |
| i09-version | - | warning: The CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.0' is not known (versions known: 4.3.0, 1.0.1), so its codes cannot be validated |
| i10-system-ext | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| i11-second-no-system-matches | error: Unknown code 'bogus' in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.1' ; warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided | error: The code 'bogus' is not valid in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' ; warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| i12-resolved-inactive | - | - |
| m1 | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| m2 | warning: A definition for CodeSystem 'http://hl7.org/fhir/ValueSet/allergyintolerance-clinical' could not be found, so the code cannot be validated | warning: CodeSystem is unknown and can't be validated: http://hl7.org/fhir/ValueSet/allergyintolerance-clinical for 'active' |
| m3 | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |

## R5

| instance | cc | coding | code | novs | cc-onetwo | coding-onetwo | diffs |
|---|---|---|---|---|---|---|---|
| f1-code-display | false | false/true * | true | empty/false * | false | false/true * | 3 |
| f2-code-version | false | false/true * | true | empty/false * | false | false/true * | 3 |
| i01-right | true/false * | true | true | empty/false * | true/false * | true | 3 |
| i02-nosystem | false | false/true * | true | empty/false * | false | false/true * | 3 |
| i03-wrongsystem | empty/false * | empty/false * | true | empty/false * | empty/false * | empty/false * | 5 |
| i04-wrongcode | false | false | false | empty/false * | false | false | 1 |
| i05-second-matches | true/false * | empty/false * | false | empty/false * | true/false * | empty/false * | 5 |
| i06-none-match | empty/false * | empty/false * | false | empty/false * | empty/false * | empty/false * | 5 |
| i07-system-nocode | false | true/false * | empty | empty/false * | false | true/false * | 3 |
| i08-text-only | false | empty | empty | empty/false * | false | empty | 1 |
| i09-version | true/false * | true | true | empty/false * | true/false * | true | 3 |
| i10-system-ext | false | false/true * | true | empty/false * | false | false/true * | 3 |
| i11-second-no-system-matches | false | false | false | empty/false * | false | false | 1 |
| i12-resolved-inactive | true/false * | true | true | empty/false * | true/false * | true | 3 |
| m1 | false | false/true * | true | empty/false * | false | false/true * | 3 |
| m2 | empty/false * | false | true | empty/false * | empty/false * | false | 3 |
| m3 | false | false | false | empty/false * | false | false | 1 |

Differences r5: 49 cells. (Cells without `*` are the same in both.)


### Other messages (r5)

| instance | HL7 | gofhir |
|---|---|---|
| f1-code-display | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| f2-code-version | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| i01-right | - | - |
| i02-nosystem | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| i03-wrongsystem | error: Example URLs are not allowed in this context (http://example.org/other) ; warning: A definition for CodeSystem 'http://example.org/other' could not be found, so the code cannot be validated | warning: CodeSystem is unknown and can't be validated: http://example.org/other for 'active' |
| i04-wrongcode | error: Unknown code 'bogus' in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.1' | error: The code 'bogus' is not valid in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' |
| i05-second-matches | error: Example URLs are not allowed in this context (http://example.org/other) ; warning: A definition for CodeSystem 'http://example.org/other' could not be found, so the code cannot be validated | warning: CodeSystem is unknown and can't be validated: http://example.org/other for 'x' |
| i06-none-match | error: Example URLs are not allowed in this context (http://example.org/other) ; error: Unknown code 'bogus' in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.1' ; warning: A definition for CodeSystem 'http://example.org/other' could not be found, so the code cannot be validated | error: The code 'bogus' is not valid in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' ; warning: CodeSystem is unknown and can't be validated: http://example.org/other for 'x' |
| i07-system-nocode | warning: No code provided for CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.1' | warning: No code is provided for the code system 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' |
| i08-text-only | - | - |
| i09-version | - | warning: The CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.0' is not known (versions known: 1.0.1), so its codes cannot be validated |
| i10-system-ext | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| i11-second-no-system-matches | error: Unknown code 'bogus' in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' version '1.0.1' ; warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided | error: The code 'bogus' is not valid in the CodeSystem 'http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical' ; warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| i12-resolved-inactive | - | - |
| m1 | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
| m2 | warning: A definition for CodeSystem 'http://hl7.org/fhir/ValueSet/allergyintolerance-clinical' could not be found, so the code cannot be validated | warning: CodeSystem is unknown and can't be validated: http://hl7.org/fhir/ValueSet/allergyintolerance-clinical for 'active' |
| m3 | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided | warning: Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided |
