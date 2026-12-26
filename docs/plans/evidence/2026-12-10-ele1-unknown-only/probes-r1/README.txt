Proposed round-1 HL7 probes; no HL7 execution was performed.
Run each in/*.json with HL7 validator_cli 7.0.8, -tx n/a, for 4.0.1, 4.3.0, 5.0.0.
Archive complete OperationOutcomes and exact commands, not just ele-1 counts.
These are questions/predictions to verify, NOT measured expected outcomes.

Check every unknown-only Element/BackboneElement for unrecognized-property + ele-1,
with no parser empty-object diagnostic. Record paths, multiplicity, texts, severity,
and all other issues; R4B has two expressions for ele-1. Record whether nested content
under an unknown property is visited (should not manufacture recognized descendants).
Record id-only alongside id-and-unknown; id alone does not satisfy ele-1.
For primitive siblings, compare with and without the primitive value, including aligned
arrays: unknown shadow content must not delete a valid primitive value or misalign indices.
Check extension/modifierExtension with and without url: url cardinality, ext-1, ele-1,
unknown/context diagnostics. A recognized extension with an unknown URL is not an unknown
JSON property and must remain; its modifier semantics must not be silently discarded.
contained-invalid-type must retain ADR-005 placeholder/reference behavior, not treat
resourceType as an unknown element. contained-valid-type and bundle cover nested resources.
choice-wrong-suffix and choice-valid-and-wrong: valueFoo is unknown, valueString recognized;
check choice exclusivity and ext-1, not just ele-1.
later-version: Encounter.admission is R5 content, unknown in R4/R4B;
confirm release definitions and observe whether unknown admission.x produces ele-1 in R5 (status vocabulary also differs).
fhir_comments is not declared in R4 JSON/model; do not infer that R4 supports it from
older-release implementations. Check whether HL7 nevertheless tolerates it, at both root
and element level. comments-only/comments-known test the element level; comments-root tests root.
unknown-plus-empty and unknown-plus-misshapen: check source-content bookkeeping interactions,
including all diagnostic pairs and duplicate counts.
binding: unknown x next to a valid Coding must not alter binding or CodeSystem checks.
reference-unknown-subtree: no reference resolution should be triggered inside x; retain
recognized reference diagnostics and compare them before/after unknown removal.

Load the corresponding profiles/*-{r4,r4b,r5}.json using -ig and select its canonical URL
with -profile. First establish that HL7 accepts/generates the differential snapshot.
Use invariant-known-unknown with invariant profile: probe-1 should pass after unknown
removal; compare local children() with equivalent %resource.name.children() expression.
Use pattern-known-unknown with pattern profile: subset pattern should keep matching.
Use fixed-and-slice with fixed and slice profiles separately: determine fixed equality,
$this value discriminator membership, and closed-slicing/cardinality outcomes after x
is ignored. Also repeat slice as a pattern discriminator and profile discriminator;
the latter invokes full validation and can change when unknown errors are removed.
Add unknown x to each target of reference/profile conformance probes, not just its source.
For each pair archive baseline without x too. No no-change requirement should override HL7.

Cost coverage: add no-edit baseline and unknown-heavy wide/deep objects with large unknown
subtrees; record ns/op, B/op, allocs/op, retained-memory behavior, and byte-for-byte number
literal preservation in normalized Raw. Verify unknown diagnostics survive remapping after
preceding array item drops; never emit both written and normalized unknown diagnostics.

observe.go.txt and gofhir-observed.txt are baseline diagnostic evidence ONLY, not test oracles.
Run: GOFLAGS=-mod=mod GOPROXY=off GOTMPDIR=/private/tmp/ele1-r1-tmp GOCACHE=/private/tmp/ele1-r1-cache go run /private/tmp/ele1-r1.go
