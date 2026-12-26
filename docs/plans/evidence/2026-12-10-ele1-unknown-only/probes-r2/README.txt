Round 2 proposed HL7 7.0.8 inputs (not HL7 results)
================================================
Run every root JSON input against R4 4.0.1, R4B 4.3.0, and R5 5.0.0.
Load ig/ for the three profile-discriminator-* cases. Its profiles deliberately
inherit ele-1; measure slice membership/minimum as well as reported invariants.
Do not infer a 7.0.8 expected result from a Go mutation.

Content-accounting experiment
-----------------------------
Temporarily removed only Normalize's post-apply holder-marking loop
(pkg/structural/normalize.go:201-205), ran Go tests, then restored it byte for
byte. R4 gained these ele-1 locations across the existing 34 js_* cases:

Input                                    Additional location
js_a7_primitive_single_for_many           Patient.name[0]
js_b1_sibling_shapes                     Patient.name[0]
js_b7_primitive_array_items               Patient.name[0]
js_b9_null_minimum_and_repeats            Patient.name[0], Patient.name[1]
js_c2_single_for_many_sibling_context     Patient.name[0]
js_d2_parent_invariants                   Patient.contact[0]
js_d3_single_for_many_dropped             Observation.effectiveTiming

These seven files MUST be re-measured. a7: scalar given and array family both
drop; b1: invalid _given removes given; b7: malformed aligned items remove all
given/_given content; b9: both names lose their malformed primitive items;
c2: invalid scalar given/_given removes the name's content; d2: array name is
dropped from contact; d3: scalar event is dropped from Timing. No old ele-1
was removed by the experiment. Only d2 currently asserts the affected complete
invariant list (pkg/validator/json_shape_test.go:211-226); the other six pass.

All 34 js_* files are copied unchanged from testdata/m12-slice-scoping/probes/
to provide the complete #154-era control corpus, including source-empty cases.
The other 27 had no changed ele-1 in the R4 experiment. In particular:
- b8 retains known text/status and address/city; dropped nodes get no invariant.
- d2's extension retains url, so only contact gains ele-1, not that extension.
- d5's extension retains url; f4's name retains family; f2's surviving parent
  is a resource: they gain no ele-1.
- e1/e2/e3/e4 rely on source empties (edits.empty, normalize.go:560-566).
  Preserve those marks. Dropping other content beside a source-empty child
  must not clear the holder mark: empty-child-and-dropped-sibling is a control.
- ADR-005 replacements are distinct from drops. parameters-resource-only-invalid
  versus parameters-resource-only-misshapen measures a parent whose only child
  becomes a placeholder versus one whose child disappears.
- contentJudged(vs != nil) uses HadContent, not ContentJudged
  (validator.go:1030-1034): the profile-discriminator cases exercise conformance,
  which can change slice membership as well as the visible ele-1 multiset.

Evidence audit
--------------
Searching docs/plans/evidence for #154 and the js_d2/js_b9 case names found no
individual #154 HL7 measurements. The historical issue-order/same-a127801.md
(2026-10-26), line 41, only says the 34-file shape corpus was unchanged.
docs/plans/2026-10-11-held-resources-walker.md:132 records the old no-ele-1 rule.
The supplied extra/summary-hl7.txt measures HumanName.period:"x" in all three
versions, not these seven shapes or the profile-discriminator consequences.

Unknown-property edge matrix
----------------------------
unknown-shadow-aligned/null: deleting x leaves the map at the same array index,
even if it becomes {}; it must not drop the array slot or its primitive value.
unknown-shadow-after-drop: combine this with an earlier misshapen value; map
identity, source-path diagnosis, primitive coercion positions and both arrays
must remain consistent. unknown-twins: x and _x each have one diagnostic.

unknown-shadow-dropped-ancestor/array-item: an unknown in a shadow subtree is
visited before another property drops that subtree. Measure whether HL7 reports
the unknown at all; today's post-normalization structural phase does not see it.
settle already filters unreachable coercions (normalize.go:267-299); decide the
unknown-diagnostic survival policy from measurements, not visitation alone.

unknown-wrapped-renumbered and unknown-diagnostic-order: combine source paths
without [0], kept objects, dropped preceding array items, and interleaved shape
and unknown diagnostics. Check expressions AND line/column AND ordered issues.
Do not apply Written/WrittenResources twice to normalization diagnostics.

contained-invalid/numeric, bundle-invalid and parameters-invalid: preserve
ADR-005 placeholders and their reference/index behavior. Do not inspect the
invalid resource's x as a field of Resource, or drop the placeholder itself.
Valid nested resources must use their own resourceType definitions.

choice-case-shadow: invalid suffix/case and invalid primitive shadows are
unknown; a base-valid choice excluded by a profile must remain a known value.
extension-nested-unknown: Extension children, nested extension, and wrong choice.
later-release: version-specific Encounter.admission determination.
The supplied R1 summary already measures later-version and contained-invalid-type;
these are controls/combined cases, not claims that no such measurement exists.

Resolution implementation and exact JSON checks
----------------------------------------------
Normalize and structural validation currently share validateElement, including
resolveElementDefinition, baseChoiceType, shadowedElement and nested-resource
descent. Unknown detection is snapshot byPath/choiceTypes, not ChildrenOf:
structural.go:107-136, 188-207, 300-327, 338-352, 386-444, 581-650;
Normalize invokes this same walker at normalize.go:192.
Attach an unknown edit to its actual containing map/key, not a sibling-array
drop; retain the current resolver and core-versus-profile choice semantics.

unknown-exact-numbers: assert normalized Raw lacks x at both levels, the parsed
map agrees with Raw, and the retained literals remain 1.500e+2 and 0.0100.
Existing TestNormalizeRawKeepsNumbers covers shape drops, not unknown edits.
Reuse apply's pre-paired twins and all-or-nothing fallback (normalize.go:580-620).
If apply fails, leave unknown diagnostics to structural validation; otherwise
they must be emitted once in deterministic traversal order, at source paths, and marked as
written at merge time.

Go verification
---------------
GOFLAGS=-mod=mod GOPROXY=off; GOTMPDIR=/private/tmp/ele1-r2-tmp;
GOCACHE=/private/tmp/ele1-r2-cache. Baseline focused tests passed. The temporary
mutation failed TestJSONShape/d2_parent_invariants by adding ele-1 at contact[0].
All temporary code and test instrumentation were removed; production unchanged.
