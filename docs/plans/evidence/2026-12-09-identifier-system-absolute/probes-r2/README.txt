Proposed round-2 probes; no HL7 results are claimed. Load ig/ with HL7 7.0.8 and run in/ for R4, R4B and R5 (adapt fhirVersion for each run).

profile-discriminator-{local,absolute}: closed Patient.identifier slicing uses an unconstrained Identifier profile. Record all issues and slice selection. In Go also call conformer{profileOnly:false} directly on each Identifier against identifier-loose; the local value must participate in the new type-rule decision if full conformance includes this rule. Verify profileOnly:true separately; type alternatives deliberately ignore generic content errors.

reference-layers: an Extension defines two matching Reference type profiles. Both Reference layers expose the SAME identifier object. HL7 issue count should be measured; Go must additionally count rule invocations, since issue de-duplication can hide repeated work. The counter should be one for this Identifier in the reporting pass, while traversal may visit several governing layers. Repeat with this Patient in Bundle.entry and contained and with two root profiles.

Boundary probes are unmeasured: a JSON-escaped ASCII prefix, a zero-width character inside a scheme, NBSP before a scheme, and newline after an accepted prefix. Preserve raw lexical spelling for escaped-prefix.json. Compare only the Identifier-system diagnostic, recording other issues separately.

Also retain regressions for profile-narrowed valueIdentifier, URL-resolved IG extensions, slices on contained resources and Bundle entries. A legal profile cannot introduce a new JSON element; do not assume profile-only reachability without a concrete counterexample.
