Round 1 proposed HL7 probes; no HL7 expected outputs have been measured.
Run in/ against HL7 validator 7.0.8 separately for 4.0.1, 4.3.0, 5.0.0,
loading ig/ through -ig. pos-r5-coverage.json is R5 only; also run in R4/R4B
as a negative control for version-dependent element types.
Retain raw OperationOutcomes, including message-id extension, severity, code,
expression and full text; do not use a truncated summary as the golden file.
Run extension cases both with and without the supplied extension definition.
The two-profile case can prove output deduplication only: instrument rule calls
in a Go test to prove once-per-value execution.
A standalone/root Identifier and a direct contentReference to Identifier need
additional Go registry fixtures (type rules run on the current node too).
Add package-derived holder inventory tests across versions, logical/abstract
root fixtures, sliced identifier and derived Identifier type fixtures.
Manifest: all exact JSON inputs are in in/; definitions to load are in ig/.
The requested ../probes-proposed directory is denied by the runtime sandbox;
this copy is staged inside the writable repository at repo/probes-proposed/.

Exact files proposed for HL7 execution:
in/normalize-drop-contained.json
in/normalize-reindex.json
in/normalize-wrap.json
in/pos-modifier-extension.json
in/pos-nested-assigner.json
in/pos-parameters-part.json
in/pos-parameters-resource.json
in/pos-primitive-extension-with-value.json
in/pos-primitive-extension.json
in/pos-r5-coverage.json
in/pos-system-extension-identifier.json
in/pos-two-profiles.json
in/s-array.json
in/s-bool.json
in/s-empty.json
in/s-http-only.json
in/s-https-only.json
in/s-https-slashes.json
in/s-leading-space-http.json
in/s-leading-space-local.json
in/s-null.json
in/s-object.json
in/s-space-only.json
in/s-system-with-extension.json
in/s-tab-http.json
in/s-trailing-space-http.json
in/s-trailing-space-local.json
in/s-upper-https.json
in/s-upper-urn-oid.json
in/s-urn-oid-no-colon.json
in/s-urn-only.json
in/s-urn-space.json
in/s-urn-uuid-no-colon.json

Exact definition files to load:
ig/StructureDefinition-review-identifier.json
ig/StructureDefinition-review-patient-a.json
ig/StructureDefinition-review-patient-b.json

Additional exact Go test files to add during implementation (not implemented here):
pkg/typerules/root_identifier_test.go: direct Identifier root, derived root.
pkg/typerules/content_reference_identifier_test.go: direct target Identifier
  (no local type on referring node), and Parameters.part recursion.
pkg/typerules/logical_abstract_test.go: package-loaded logical and abstract roots.
pkg/typerules/sliced_identifier_test.go: open slice, reslice, overlapping layers.
pkg/validator/typerules_once_test.go: count invocations across declared profiles
  and conformance checks, independent of issue deduplication.
