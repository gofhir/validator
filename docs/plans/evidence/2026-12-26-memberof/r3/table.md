# memberOf probe, round 3 (#205): known-not-enumerable vs unknown system vs unresolved VS. HL7 7.0.10 (-tx n/a) vs gofhir (-tx n/a)

Cell = `HL7 / gofhir`, derived from `X` and `X.empty()` (X passes, X.empty() fails -> true; X fails, X.empty() passes -> empty; both fail -> false; both pass -> `empty`). `*` = difference.

VS: cond = core `condition-code` (SNOMED: is-a 404684003 filter + concept 160245001); allergy = core `allergyintolerance-clinical`; obs = core `observation-codes` (all LOINC); nonex = `http://example.org/fhir/ValueSet/does-not-exist`. cc = memberOf on the CodeableConcept; cd = `coding.first().memberOf`. Instances: i1 SNOMED 38341003; i2 LOINC 8867-4; i3 example.org/other|x; i4 CC [SNOMED 38341003, allergy active]; i5 CC [example.org x, allergy active]; i6 SNOMED 73211009 (the gofhir unit test case); i7 SNOMED 160245001 (enumerated in condition-code).


## R4

| instance | cc-cond | cc-allergy | cc-obs | cc-nonex | cd-cond | cd-allergy | cd-obs | cd-nonex | diffs |
|---|---|---|---|---|---|---|---|---|---|
| i1-snomed | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | 8 |
| i2-loinc | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | 8 |
| i3-unknown | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | 8 |
| i4-cc-snomed-allergy | empty/false * | true/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | 8 |
| i5-cc-unknown-allergy | empty/false * | true/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | 8 |
| i6-snomed-73211009 | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | 8 |
| i7-snomed-enumerated | empty/false * | empty/false * | empty/false * | empty/false * | empty/true * | empty/false * | empty/false * | empty/false * | 8 |

Differences r4: 56 cells. (Cells without `*` are the same in both.)


### Other messages (r4)

| instance | HL7 | gofhir |
|---|---|---|
| i1-snomed | - | - |
| i2-loinc | error: Constraint failed: vs-2: 'If there is no component or hasMember element then either a value[x] or a data absent reason must be present.' (defined in http://hl7.org/fhir/StructureDefinition/vitalsigns) ; error: Observation.category: minimum required = 1, but only found 0 (from http://hl7.org/fhir/StructureDefinition/heartrate|4.0.1) ; error: Slice 'Observation.category:VSCat': a matching slice is required, but not found (from http://hl7.org/fhir/StructureDefinition/heartrate|4.0.1). Note that other slices are allowed in addition to this required slice ; information: Could not confirm that the codes provided are from the extensible value set http://hl7.org/fhir/ValueSet/observation-vitalsignresult|4.0.1 because there is no terminology service ; information: Validate Observation against the Heart rate profile (http://hl7.org/fhir/StructureDefinition/heartrate) which is required by the FHIR specification because the LOINC code 8867-4 was found | - |
| i3-unknown | error: Example URLs are not allowed in this context (http://example.org/other) ; warning: A definition for CodeSystem 'http://example.org/other' could not be found, so the code cannot be validated | warning: CodeSystem is unknown and can't be validated: http://example.org/other for 'x' |
| i4-cc-snomed-allergy | - | - |
| i5-cc-unknown-allergy | error: Example URLs are not allowed in this context (http://example.org/other) ; warning: A definition for CodeSystem 'http://example.org/other' could not be found, so the code cannot be validated | warning: CodeSystem is unknown and can't be validated: http://example.org/other for 'x' |
| i6-snomed-73211009 | - | - |
| i7-snomed-enumerated | - | - |

## R4B

| instance | cc-cond | cc-allergy | cc-obs | cc-nonex | cd-cond | cd-allergy | cd-obs | cd-nonex | diffs |
|---|---|---|---|---|---|---|---|---|---|
| i1-snomed | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | 8 |
| i2-loinc | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | 8 |
| i3-unknown | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | 8 |
| i4-cc-snomed-allergy | empty/false * | true/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | 8 |
| i5-cc-unknown-allergy | empty/false * | true/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | 8 |
| i6-snomed-73211009 | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | 8 |
| i7-snomed-enumerated | empty/false * | empty/false * | empty/false * | empty/false * | empty/true * | empty/false * | empty/false * | empty/false * | 8 |

Differences r4b: 56 cells. (Cells without `*` are the same in both.)


### Other messages (r4b)

| instance | HL7 | gofhir |
|---|---|---|
| i1-snomed | - | - |
| i2-loinc | error: Constraint failed: vs-2: 'If there is no component or hasMember element then either a value[x] or a data absent reason must be present.' (defined in http://hl7.org/fhir/StructureDefinition/vitalsigns) ; error: Observation.category: minimum required = 1, but only found 0 (from http://hl7.org/fhir/StructureDefinition/heartrate|4.3.0) ; error: Slice 'Observation.category:VSCat': a matching slice is required, but not found (from http://hl7.org/fhir/StructureDefinition/heartrate|4.3.0). Note that other slices are allowed in addition to this required slice ; information: Could not confirm that the codes provided are from the extensible value set http://hl7.org/fhir/ValueSet/observation-vitalsignresult|4.3.0 because there is no terminology service ; information: Validate Observation against the Heart rate profile (http://hl7.org/fhir/StructureDefinition/heartrate) which is required by the FHIR specification because the LOINC code 8867-4 was found | - |
| i3-unknown | error: Example URLs are not allowed in this context (http://example.org/other) ; warning: A definition for CodeSystem 'http://example.org/other' could not be found, so the code cannot be validated | warning: CodeSystem is unknown and can't be validated: http://example.org/other for 'x' |
| i4-cc-snomed-allergy | - | - |
| i5-cc-unknown-allergy | error: Example URLs are not allowed in this context (http://example.org/other) ; warning: A definition for CodeSystem 'http://example.org/other' could not be found, so the code cannot be validated | warning: CodeSystem is unknown and can't be validated: http://example.org/other for 'x' |
| i6-snomed-73211009 | - | - |
| i7-snomed-enumerated | - | - |

## R5

| instance | cc-cond | cc-allergy | cc-obs | cc-nonex | cd-cond | cd-allergy | cd-obs | cd-nonex | diffs |
|---|---|---|---|---|---|---|---|---|---|
| i1-snomed | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | 8 |
| i2-loinc | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | 8 |
| i3-unknown | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | 8 |
| i4-cc-snomed-allergy | empty/false * | true/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | 8 |
| i5-cc-unknown-allergy | empty/false * | true/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | 8 |
| i6-snomed-73211009 | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | empty/false * | 8 |
| i7-snomed-enumerated | empty/false * | empty/false * | empty/false * | empty/false * | empty/true * | empty/false * | empty/false * | empty/false * | 8 |

Differences r5: 56 cells. (Cells without `*` are the same in both.)


### Other messages (r5)

| instance | HL7 | gofhir |
|---|---|---|
| i1-snomed | - | - |
| i2-loinc | error: Constraint failed: vs-2: 'If there is no component or hasMember element then either a value[x] or a data absent reason must be present.' (defined in http://hl7.org/fhir/StructureDefinition/vitalsigns) ; error: Observation.category: minimum required = 1, but only found 0 (from http://hl7.org/fhir/StructureDefinition/heartrate|5.0.0) ; error: Slice 'Observation.category:VSCat': a matching slice is required, but not found (from http://hl7.org/fhir/StructureDefinition/heartrate|5.0.0). Note that other slices are allowed in addition to this required slice ; information: Could not confirm that the codes provided are from the extensible value set http://hl7.org/fhir/ValueSet/observation-vitalsignresult|5.0.0 because there is no terminology service ; information: Validate Observation against the Heart rate profile (http://hl7.org/fhir/StructureDefinition/heartrate) which is required by the FHIR specification because the LOINC code 8867-4 was found | - |
| i3-unknown | error: Example URLs are not allowed in this context (http://example.org/other) ; warning: A definition for CodeSystem 'http://example.org/other' could not be found, so the code cannot be validated | warning: CodeSystem is unknown and can't be validated: http://example.org/other for 'x' |
| i4-cc-snomed-allergy | - | - |
| i5-cc-unknown-allergy | error: Example URLs are not allowed in this context (http://example.org/other) ; warning: A definition for CodeSystem 'http://example.org/other' could not be found, so the code cannot be validated | warning: CodeSystem is unknown and can't be validated: http://example.org/other for 'x' |
| i6-snomed-73211009 | - | - |
| i7-snomed-enumerated | - | - |
