# hl7diff same: baseline 4d933b04a104b47e264185d68f47a0a4a9acdac8 vs working tree

decisions: identical (15 files, 26 lines)

multimatch: identical (3 files, 9 lines)

core-probes: identical (7 files, 12 lines)

type-profile-probes: identical (47 files, 92 lines)

nested-resource-probes: identical (4 files, 6 lines)

review-probes: identical (5 files, 9 lines)

extension-probes: identical (14 files, 27 lines)

primitive-extension-probes: identical (5 files, 5 lines)

context-probes: identical (33 files, 131 lines)

context-eval-probes: identical (31 files, 55 lines)

## context-scope-probes: 160 lines differ (198 files, 371 baseline lines)

- sorted line 213
  base: {"file":"testdata/m12-slice-scoping/probes/us_r5_t1.json","severity":"error","code":"structure","messageId":"STRUCTURE_UNKNOWN_ELEMENT","expression":["Patient._id"],"diagnostics":"Unknown element '_id'","location":{"Line":4,"Column":7}}
  head: {"file":"testdata/m12-slice-scoping/probes/us_r5_t1.json","severity":"warning","code":"invariant","messageId":"CONSTRAINT_FAILED","expression":["Patient"],"diagnostics":"Constraint failed: dom-6: 'A resource should have narrative for robust management' (defined in http://hl7.org/fhir/StructureDefinition/DomainResource) (Best Practice Recommendation)","location":{"Line":1,"Column":2}}
- sorted line 214
  base: {"file":"testdata/m12-slice-scoping/probes/us_r5_t1.json","severity":"warning","code":"invariant","messageId":"CONSTRAINT_FAILED","expression":["Patient"],"diagnostics":"Constraint failed: dom-6: 'A resource should have narrative for robust management' (defined in http://hl7.org/fhir/StructureDefinition/DomainResource) (Best Practice Recommendation)","location":{"Line":1,"Column":2}}
  head: {"file":"testdata/m12-slice-scoping/probes/us_r5_t2.json","severity":"warning","code":"invariant","messageId":"CONSTRAINT_FAILED","expression":["Observation"],"diagnostics":"Constraint failed: dom-6: 'A resource should have narrative for robust management' (defined in http://hl7.org/fhir/StructureDefinition/DomainResource) (Best Practice Recommendation)","location":{"Line":1,"Column":2}}
- sorted line 215
  base: {"file":"testdata/m12-slice-scoping/probes/us_r5_t2.json","severity":"warning","code":"invariant","messageId":"CONSTRAINT_FAILED","expression":["Observation"],"diagnostics":"Constraint failed: dom-6: 'A resource should have narrative for robust management' (defined in http://hl7.org/fhir/StructureDefinition/DomainResource) (Best Practice Recommendation)","location":{"Line":1,"Column":2}}
  head: {"file":"testdata/m12-slice-scoping/probes/us_r5_t3.json","severity":"warning","code":"invariant","messageId":"CONSTRAINT_FAILED","expression":["Questionnaire"],"diagnostics":"Constraint failed: dom-6: 'A resource should have narrative for robust management' (defined in http://hl7.org/fhir/StructureDefinition/DomainResource) (Best Practice Recommendation)","location":{"Line":1,"Column":2}}
- sorted line 216
  base: {"file":"testdata/m12-slice-scoping/probes/us_r5_t3.json","severity":"warning","code":"invariant","messageId":"CONSTRAINT_FAILED","expression":["Questionnaire"],"diagnostics":"Constraint failed: dom-6: 'A resource should have narrative for robust management' (defined in http://hl7.org/fhir/StructureDefinition/DomainResource) (Best Practice Recommendation)","location":{"Line":1,"Column":2}}
  head: {"file":"testdata/m12-slice-scoping/probes/us_r5_t4.json","severity":"warning","code":"invariant","messageId":"CONSTRAINT_FAILED","expression":["Observation"],"diagnostics":"Constraint failed: dom-6: 'A resource should have narrative for robust management' (defined in http://hl7.org/fhir/StructureDefinition/DomainResource) (Best Practice Recommendation)","location":{"Line":1,"Column":2}}
- sorted line 217
  base: {"file":"testdata/m12-slice-scoping/probes/us_r5_t4.json","severity":"warning","code":"invariant","messageId":"CONSTRAINT_FAILED","expression":["Observation"],"diagnostics":"Constraint failed: dom-6: 'A resource should have narrative for robust management' (defined in http://hl7.org/fhir/StructureDefinition/DomainResource) (Best Practice Recommendation)","location":{"Line":1,"Column":2}}
  head: {"file":"testdata/m12-slice-scoping/probes/us_r5_x1.json","severity":"error","code":"extension","messageId":"EXTENSION_CONTEXT_INVARIANT","expression":["Observation.valueQuantity"],"diagnostics":"Extension 'https://example.org/fhir/StructureDefinition/v-x1' is not allowed here: its context invariant 'value.toString() = '1.5'' does not hold","location":{"Line":13,"Column":17}}
- sorted line 218
  base: {"file":"testdata/m12-slice-scoping/probes/us_r5_x1.json","severity":"error","code":"extension","messageId":"EXTENSION_CONTEXT_INVARIANT","expression":["Observation.valueQuantity"],"diagnostics":"Extension 'https://example.org/fhir/StructureDefinition/v-x1' is not allowed here: its context invariant 'value.toString() = '1.5'' does not hold","location":{"Line":13,"Column":17}}
  head: {"file":"testdata/m12-slice-scoping/probes/us_r5_x1.json","severity":"error","code":"extension","messageId":"EXTENSION_INVALID_CONTEXT","expression":["Observation"],"diagnostics":"Extension 'https://example.org/fhir/StructureDefinition/v-x2' is not allowed in context 'Observation, DomainResource, Resource'","location":{"Line":1,"Column":2}}
- sorted line 219
  base: {"file":"testdata/m12-slice-scoping/probes/us_r5_x1.json","severity":"error","code":"extension","messageId":"EXTENSION_INVALID_CONTEXT","expression":["Observation"],"diagnostics":"Extension 'https://example.org/fhir/StructureDefinition/v-x2' is not allowed in context 'Observation, DomainResource, Resource'","location":{"Line":1,"Column":2}}
  head: {"file":"testdata/m12-slice-scoping/probes/us_r5_x1.json","severity":"warning","code":"invariant","messageId":"CONSTRAINT_FAILED","expression":["Observation"],"diagnostics":"Constraint failed: dom-6: 'A resource should have narrative for robust management' (defined in http://hl7.org/fhir/StructureDefinition/DomainResource) (Best Practice Recommendation)","location":{"Line":1,"Column":2}}
- sorted line 220
  base: {"file":"testdata/m12-slice-scoping/probes/us_r5_x1.json","severity":"warning","code":"invariant","messageId":"CONSTRAINT_FAILED","expression":["Observation"],"diagnostics":"Constraint failed: dom-6: 'A resource should have narrative for robust management' (defined in http://hl7.org/fhir/StructureDefinition/DomainResource) (Best Practice Recommendation)","location":{"Line":1,"Column":2}}
  head: {"file":"testdata/m12-slice-scoping/probes/us_r5_x3.json","severity":"error","code":"extension","messageId":"EXTENSION_CONTEXT_INVARIANT","expression":["Patient.birthDate"],"diagnostics":"Extension 'https://example.org/fhir/StructureDefinition/v-x3' is not allowed here: its context invariant '$this is string' does not hold","location":{"Line":3,"Column":14}}
- sorted line 221
  base: {"file":"testdata/m12-slice-scoping/probes/us_r5_x3.json","severity":"error","code":"extension","messageId":"EXTENSION_CONTEXT_INVARIANT","expression":["Patient.birthDate"],"diagnostics":"Extension 'https://example.org/fhir/StructureDefinition/v-x3' is not allowed here: its context invariant '$this is string' does not hold","location":{"Line":3,"Column":14}}
  head: {"file":"testdata/m12-slice-scoping/probes/us_r5_x3.json","severity":"error","code":"extension","messageId":"EXTENSION_CONTEXT_INVARIANT","expression":["Patient.deceasedBoolean"],"diagnostics":"Extension 'https://example.org/fhir/StructureDefinition/v-x4' is not allowed here: its context invariant '$this is string' does not hold","location":{"Line":11,"Column":20}}
- sorted line 222
  base: {"file":"testdata/m12-slice-scoping/probes/us_r5_x3.json","severity":"error","code":"extension","messageId":"EXTENSION_CONTEXT_INVARIANT","expression":["Patient.deceasedBoolean"],"diagnostics":"Extension 'https://example.org/fhir/StructureDefinition/v-x4' is not allowed here: its context invariant '$this is string' does not hold","location":{"Line":11,"Column":20}}
  head: {"file":"testdata/m12-slice-scoping/probes/us_r5_x3.json","severity":"warning","code":"invariant","messageId":"CONSTRAINT_FAILED","expression":["Patient"],"diagnostics":"Constraint failed: dom-6: 'A resource should have narrative for robust management' (defined in http://hl7.org/fhir/StructureDefinition/DomainResource) (Best Practice Recommendation)","location":{"Line":1,"Column":2}}
- sorted line 223
  base: {"file":"testdata/m12-slice-scoping/probes/us_r5_x3.json","severity":"warning","code":"invariant","messageId":"CONSTRAINT_FAILED","expression":["Patient"],"diagnostics":"Constraint failed: dom-6: 'A resource should have narrative for robust management' (defined in http://hl7.org/fhir/StructureDefinition/DomainResource) (Best Practice Recommendation)","location":{"Line":1,"Column":2}}
  head: {"file":"testdata/m12-slice-scoping/probes/us_s01_valuehn.json","severity":"warning","code":"extension","messageId":"EXTENSION_UNKNOWN","expression":["Patient.extension[0]"],"diagnostics":"Unknown extension 'http://ex.org/unk'","location":{"Line":5,"Column":3}}
- sorted line 224
  base: {"file":"testdata/m12-slice-scoping/probes/us_s01_valuehn.json","severity":"warning","code":"extension","messageId":"EXTENSION_UNKNOWN","expression":["Patient.extension[0]"],"diagnostics":"Unknown extension 'http://ex.org/unk'","location":{"Line":5,"Column":3}}
  head: {"file":"testdata/m12-slice-scoping/probes/us_s01_valuehn.json","severity":"warning","code":"invariant","messageId":"CONSTRAINT_FAILED","expression":["Patient"],"diagnostics":"Constraint failed: dom-6: 'A resource should have narrative for robust management' (defined in http://hl7.org/fhir/StructureDefinition/DomainResource) (Best Practice Recommendation)","location":{"Line":1,"Column":2}}
- sorted line 225
  base: {"file":"testdata/m12-slice-scoping/probes/us_s01_valuehn.json","severity":"warning","code":"invariant","messageId":"CONSTRAINT_FAILED","expression":["Patient"],"diagnostics":"Constraint failed: dom-6: 'A resource should have narrative for robust management' (defined in http://hl7.org/fhir/StructureDefinition/DomainResource) (Best Practice Recommendation)","location":{"Line":1,"Column":2}}
  head: {"file":"testdata/m12-slice-scoping/probes/us_s01b_valuehn_contained.json","severity":"warning","code":"extension","messageId":"EXTENSION_UNKNOWN","expression":["Observation.contained[0].extension[0]"],"diagnostics":"Unknown extension 'http://ex.org/unk'","location":{"Line":15,"Column":5}}
- sorted line 226
  base: {"file":"testdata/m12-slice-scoping/probes/us_s01b_valuehn_contained.json","severity":"warning","code":"extension","messageId":"EXTENSION_UNKNOWN","expression":["Observation.contained[0].extension[0]"],"diagnostics":"Unknown extension 'http://ex.org/unk'","location":{"Line":15,"Column":5}}
  head: {"file":"testdata/m12-slice-scoping/probes/us_s01b_valuehn_contained.json","severity":"warning","code":"invariant","messageId":"CONSTRAINT_FAILED","expression":["Observation"],"diagnostics":"Constraint failed: dom-6: 'A resource should have narrative for robust management' (defined in http://hl7.org/fhir/StructureDefinition/DomainResource) (Best Practice Recommendation)","location":{"Line":1,"Column":2}}
- sorted line 227
  base: {"file":"testdata/m12-slice-scoping/probes/us_s01b_valuehn_contained.json","severity":"warning","code":"invariant","messageId":"CONSTRAINT_FAILED","expression":["Observation"],"diagnostics":"Constraint failed: dom-6: 'A resource should have narrative for robust management' (defined in http://hl7.org/fhir/StructureDefinition/DomainResource) (Best Practice Recommendation)","location":{"Line":1,"Column":2}}
  head: {"file":"testdata/m12-slice-scoping/probes/us_s01b_valuehn_contained.json","severity":"warning","code":"invariant","messageId":"CONSTRAINT_FAILED","expression":["Observation.contained[0]"],"diagnostics":"Constraint failed: dom-6: 'A resource should have narrative for robust management' (defined in http://hl7.org/fhir/StructureDefinition/DomainResource) (Best Practice Recommendation)","location":{"Line":11,"Column":3}}
- sorted line 228
  base: {"file":"testdata/m12-slice-scoping/probes/us_s01b_valuehn_contained.json","severity":"warning","code":"invariant","messageId":"CONSTRAINT_FAILED","expression":["Observation.contained[0]"],"diagnostics":"Constraint failed: dom-6: 'A resource should have narrative for robust management' (defined in http://hl7.org/fhir/StructureDefinition/DomainResource) (Best Practice Recommendation)","location":{"Line":11,"Column":3}}
  head: {"file":"testdata/m12-slice-scoping/probes/us_s02_component.json","severity":"error","code":"extension","messageId":"EXTENSION_INVALID_CONTEXT","expression":["Observation.component[1].valueQuantity"],"diagnostics":"Extension 'https://example.org/fhir/StructureDefinition/q-qty' is not allowed in context 'Observation.component.value[x], Quantity, Element'","location":{"Line":17,"Column":19}}
- sorted line 229
  base: {"file":"testdata/m12-slice-scoping/probes/us_s02_component.json","severity":"error","code":"extension","messageId":"EXTENSION_INVALID_CONTEXT","expression":["Observation.component[1].valueQuantity"],"diagnostics":"Extension 'https://example.org/fhir/StructureDefinition/q-qty' is not allowed in context 'Observation.component.value[x], Quantity, Element'","location":{"Line":17,"Column":19}}
  head: {"file":"testdata/m12-slice-scoping/probes/us_s02_component.json","severity":"warning","code":"invariant","messageId":"CONSTRAINT_FAILED","expression":["Observation"],"diagnostics":"Constraint failed: dom-6: 'A resource should have narrative for robust management' (defined in http://hl7.org/fhir/StructureDefinition/DomainResource) (Best Practice Recommendation)","location":{"Line":1,"Column":2}}
- sorted line 230
  base: {"file":"testdata/m12-slice-scoping/probes/us_s02_component.json","severity":"warning","code":"invariant","messageId":"CONSTRAINT_FAILED","expression":["Observation"],"diagnostics":"Constraint failed: dom-6: 'A resource should have narrative for robust management' (defined in http://hl7.org/fhir/StructureDefinition/DomainResource) (Best Practice Recommendation)","location":{"Line":1,"Column":2}}
  head: {"file":"testdata/m12-slice-scoping/probes/us_s03_twocontained.json","severity":"error","code":"extension","messageId":"EXTENSION_CONTEXT_INVARIANT","expression":["Observation.contained[1].name[0]"],"diagnostics":"Extension 'https://example.org/fhir/StructureDefinition/q-resid' is not allowed here: its context invariant '%resource.id = 'p1'' does not hold","location":{"Line":29,"Column":5}}
- sorted line 231
  base: {"file":"testdata/m12-slice-scoping/probes/us_s03_twocontained.json","severity":"error","code":"extension","messageId":"EXTENSION_CONTEXT_INVARIANT","expression":["Observation.contained[1].name[0]"],"diagnostics":"Extension 'https://example.org/fhir/StructureDefinition/q-resid' is not allowed here: its context invariant '%resource.id = 'p1'' does not hold","location":{"Line":29,"Column":5}}
  head: {"file":"testdata/m12-slice-scoping/probes/us_s03_twocontained.json","severity":"error","code":"extension","messageId":"EXTENSION_CONTEXT_INVARIANT","expression":["Observation.contained[1].name[0].given[0]"],"diagnostics":"Extension 'https://example.org/fhir/StructureDefinition/q-cprim' is not allowed here: its context invariant 'startsWith('a')' does not hold","location":{"Line":32,"Column":7}}
- sorted line 232
  base: {"file":"testdata/m12-slice-scoping/probes/us_s03_twocontained.json","severity":"error","code":"extension","messageId":"EXTENSION_CONTEXT_INVARIANT","expression":["Observation.contained[1].name[0].given[0]"],"diagnostics":"Extension 'https://example.org/fhir/StructureDefinition/q-cprim' is not allowed here: its context invariant 'startsWith('a')' does not hold","location":{"Line":32,"Column":7}}
  head: {"file":"testdata/m12-slice-scoping/probes/us_s03_twocontained.json","severity":"warning","code":"invariant","messageId":"CONSTRAINT_FAILED","expression":["Observation"],"diagnostics":"Constraint failed: dom-6: 'A resource should have narrative for robust management' (defined in http://hl7.org/fhir/StructureDefinition/DomainResource) (Best Practice Recommendation)","location":{"Line":1,"Column":2}}

interface-probes: identical (9 files, 35 lines)

interface-probes-r5: identical (16 files, 20 lines)

interface-probes-r4b: identical (9 files, 36 lines)

constraint-probes: identical (81 files, 162 lines)

invariant-probes: identical (61 files, 107 lines)

fixedpattern-probes: identical (50 files, 86 lines)

target-probes: identical (71 files, 104 lines)

nested-slicing-probes: identical (18 files, 24 lines)

json-shape-probes: identical (34 files, 103 lines)

binding-probes: identical (5 files, 10 lines)

binding-walk-probes: identical (14 files, 32 lines)

extension-walk-probes: identical (20 files, 42 lines)

binding-profile-probes: identical (10 files, 19 lines)

valueset-membership-probes: identical (43 files, 52 lines)

holder-profile-probes: identical (50 files, 93 lines)

reference-walk-probes: identical (56 files, 137 lines)

package-example-cpg-probes: identical (4 files, 10 lines)

package-example-cql-probes: identical (2 files, 3 lines)

unknown-codesystem-probes: identical (521 files, 1035 lines)

fullurl-probes: identical (48 files, 135 lines)

fullurl-probes-r4b: identical (1 files, 3 lines)

fullurl-probes-r5: identical (4 files, 8 lines)

held-resource-probes: identical (39 files, 147 lines)

choice-variant-probes: identical (27 files, 44 lines)

content-reference-probes: identical (32 files, 68 lines)

content-reference-probes-r4b: identical (32 files, 68 lines)

content-reference-probes-r5: identical (33 files, 44 lines)

empty-array-probes: identical (37 files, 95 lines)

empty-array-probes-r4b: identical (37 files, 103 lines)

empty-array-probes-r5: identical (37 files, 87 lines)

resolve-probes: identical (19 files, 31 lines)

resource-element-probes: identical (6 files, 17 lines)

canonical-probes: identical (17 files, 19 lines)

r5-probes: identical (8 files, 12 lines)

r4b-probes: identical (1 files, 1 lines)

narrative-ucum-probes: identical (49 files, 82 lines)

narrative-ucum-probes-r4b: identical (49 files, 82 lines)

narrative-ucum-probes-r5: identical (49 files, 82 lines)

deqm-probes: identical (15 files, 66 lines)

deqm-examples: identical (108 files, 453 lines)

uscore-probes: identical (7 files, 18 lines)

uscore-examples: identical (183 files, 409 lines)

ips: identical (44 files, 88 lines)

mcode-examples: identical (179 files, 471 lines)

aucore-examples: identical (65 files, 131 lines)

chcore-examples: identical (48 files, 76 lines)

clcore-examples: identical (20 files, 24 lines)

r4-core-examples: identical (5301 files, 55362 lines)

coding-no-system-probes: identical (12 files, 39 lines)

coding-no-system-probes-r4b: identical (12 files, 39 lines)

coding-no-system-probes-r5: identical (6 files, 17 lines)

**DIFFERENT**
