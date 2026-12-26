# Go Validator - Validation Gaps Analysis

> Gaps identified by comparing against YAFV (Node.js FHIR validator).
> Date: 2026-03-06
> Updated: 2026-07-31 (fhirpath v1.5.1, ucum/v4 v4.2.0)

## Resolved Gaps

### ~~GO-GAP-001~~: ValueSet compose.exclude — RESOLVED

`compose.exclude` is now applied after the includes (`subtractExcluded` in
`pkg/terminology/terminology.go`). Excluded codes previously passed binding validation — a false
accept, and an audit of the embedded R4 corpus found **412 of 3237 ValueSets (12.7%)** carry
exclusions.

The subtraction respects the dual-key representation of an expansion: keys are both `code` and
`system|code`, the bare form so primitive `code` elements validate without a system. A bare key
survives while any system still contributes it, so excluding one system's code does not invalidate a
code another include provides.

Exclusions over systems that cannot be enumerated locally are deliberately ignored rather than
applied imprecisely; those resolve through the terminology `Provider`/`Authority`.

---

### ~~GO-GAP-002~~: ValueSet Filter Operators — RESOLVED for every operator the base corpus uses

Audited against the embedded R4 packages (core + THO + extensions), counting only filters over
CodeSystems the registry holds:

| Operator | Base-corpus uses | Status |
| --- | --- | --- |
| `is-a` | 1505 | Implemented |
| `descendent-of` | 17 | Implemented |
| `=` | 1 | Implemented |
| `is-not-a` | 1 | Implemented |
| `not-in` | 1 | Implemented |
| `in` | 0 | Implemented (dual of `not-in`) |
| `regex` | 0 locally — 5 uses, all over `urn:iso:std:iso:3166` | Not implemented |
| `generalizes` | 0 | Not implemented |
| `exists` | 0 | Not implemented |

Two findings from the audit are worth recording:

- **`is-a` was implementing `descendent-of`.** It never added the concept named by the filter, so the
  root code of every `is-a` filter was rejected as a non-member — a false negative in each of the 1515
  `is-a` filters in the corpus.
- **Abstract roots are included, and that was corrected against the reference.** The first fix filtered
  `notSelectable`/abstract concepts out of the expansion, reasoning from the spec's "should not be used
  as a value in an instance". Comparing against HL7 `validator_cli` 6.9.12 showed that is wrong: on
  `AuditEvent.purposeOfEvent` (extensible to `v3-PurposeOfUse`, whose is-a root `PurposeOfUse` is
  notSelectable and not excluded) the reference reports nothing and we reported a binding warning.
  An expansion answers membership; "should not" is a recommendation, not a conformance rule. The filter
  was removed. Of the 521 is-a filters with an abstract root, **390 also exclude that root explicitly**,
  so `compose.exclude` keeps them out without the expansion judging selectability; the remaining 133
  were where the false positive lived.
- **`not-in` filters by property, not by code**, in the only base-corpus use: the `obligation`
  CodeSystem excludes concepts whose `not-selectable` property is `true`. A concept that omits the
  property counts as not being in the list.

`regex` and `exists` remain unimplemented on purpose. Every `regex` use in the base corpus targets
`urn:iso:std:iso:3166`, an external vocabulary that cannot be enumerated locally regardless, and
`exists` does not appear.

---

### ~~compose.include.version~~: version-aware resolution — RESOLVED

`include.version` was parsed and then ignored, and could not have been honored: the
registry indexed one version per canonical URL, so there was no second version to
select. CodeSystems and ValueSets are now indexed by `url|version` as well, and a
versioned request resolves to that exact version when it was loaded.

When it was not loaded, resolution falls back to the version held rather than resolving
nothing. That is not a shortcut — it is what the published corpus requires. An audit of
the embedded R4 packages found **441** include/exclude entries carrying a version, of
which only **3** match the CodeSystem shipped alongside them: the v2 ValueSets in
`hl7.terminology` request `2.0.0` of CodeSystems that the same package ships at `3.0.0`.
Refusing to expand on a mismatch would make **433 includes unresolvable**, turning a
systematic inconsistency in the corpus into a flood of unresolvable bindings.

The fallback is observable rather than silent: `Registry.CodeSystemVersionMatches`
reports whether a requested version is the one held, so a caller can tell an exact match
from a substitution.

Accessors: `GetCodeSystemVersion`, `GetValueSetVersion`, and `GetCodeSystem`/`GetValueSet`
which resolve a `url|version` canonical exactly when possible.

---

### ~~GO-GAP-008~~: XHTML Structural Validation — RESOLVED (v1.14.0)

Resolved via `htmlChecks()`: fhirpath implements the function and asks the validator's HTML checker
(`pkg/constraint/htmlchecks.go`, given to each evaluation since v2.2.0) for FHIR's rules.
The `txt-1`/`txt-2` constraints from the Narrative StructureDefinition now evaluate dynamically.
Validates the narrative as XML (well-formed, a single XHTML `<div>` root, no HTML entities), its
elements and attributes against HTML 4.0 as narrative.html describes them (ADR-002), and non-empty
content.
See: #51 (Gap 4).

---

### ~~Coding checked only under a strong binding~~ — RESOLVED (v1.17.0)

Whether a `Coding`'s code exists in the system the instance names does not depend on the element's
binding, but the check lived inside binding validation, which returns early for anything weaker than
`extensible`. Since most clinical codes in FHIR are bound `example` — `Observation.code`,
`Condition.code`, `Procedure.code` — codes absent from CodeSystems we hold were silently accepted.

`ValidateCodedValue` now runs from the element traversal, driven by the element's type in the
StructureDefinition rather than by the shape of the data, and reports on the `.code` child as the
reference does. A known external vocabulary that nothing can resolve is `information` rather than a
warning: it is expected to need a terminology server, and configuring an `Authority` makes the note
disappear. See #70.

---

### ~~Coding missing half of its pair~~ — RESOLVED (v1.17.0)

A `Coding` with no `system`, or a `system` with no `code`, produced no lookup and therefore no
finding — silence standing in for a verdict. Now a missing system is a warning (the concept may
still be carried by `CodeableConcept.text`) and a system with no code is an error. Matches the
reference in severity, path and text. See #72.

---

### ~~UCUM code validity~~ — RESOLVED (v1.19.0)

An invalid UCUM code was a warning while a code absent from any other CodeSystem was an error,
so the same question got a different answer depending on the vocabulary. `system` is
`http://unitsofmeasure.org` and the code does not exist there, which is the rule made an error
in #70. Now an error, matching the reference. See #78.

---

### ~~GO-GAP-006~~: Duplicate contained id — RESOLVED (v1.19.0)

Reported as an error on the repeated occurrence, matching the reference's path exactly. The
same change fixed a worse problem: `NewContainedContext` indexed by overwriting, so a fragment
resolved to the *last* contained resource with that id, and a reference could be reported as
pointing at a disallowed type — an invented defect, while the real one went unmentioned. First
occurrence now wins. See #79.

The uniqueness rule is prose, not an invariant: no `dom-*` constraint covers it and it is not
expressible through a StructureDefinition, so it follows the precedent of the absolute-URL
check on `Extension.url`.

---

### ~~GO-GAP-007~~: Unreferenced contained resources — NOT A GAP

`dom-3` already covers this, derived from the StructureDefinition as it should be. Verified
against the reference: a contained resource referenced from nowhere is an error on both sides.
The only difference is granularity — HL7 reports `Patient.contained[0]`, we report `Patient`.

Auditing this also confirmed `dom-2`, `dom-4` and `dom-5` all evaluate correctly, same text
and severity as the reference. There was nothing to implement here, and implementing it by
hand would have duplicated a constraint the SD already provides.

---

### ~~GO-GAP-003~~: MustSupport validation — NOT A GAP, and would be wrong

`mustSupport` is an obligation on the **implementing system**, not on the instance. From
`profiling.html` §5.1.0.19: *"If true, it means that systems claiming to conform to a given
profile must 'support' the element. This is distinct from cardinality"*, and *"It is possible
to have an element with a minimum cardinality of '0', but still expect systems to support the
element."*

So warning about an absent `mustSupport` element would report a conformance failure that the
specification explicitly does not define. Verified against the reference with a profile marking
`Patient.birthDate` and `Patient.gender` as `mustSupport` and an instance carrying neither: HL7
reports nothing.

An IG-authoring tool may still want a report of which `mustSupport` elements a dataset
exercises, but that is coverage tooling, not resource validation.

---

## Deliberate Divergences from the Reference

Cases where we differ from HL7 `validator_cli` **on purpose**, because the base specification does
not support what it does. These are not gaps and should not be "fixed" without revisiting the
citations below.

### Unknown non-modifier extension: we warn, HL7 errors

| Validator | plain extension | modifierExtension |
| --- | --- | --- |
| ours | warning | error |
| HL7 | error | error |

Verified with a definition-less extension on a neutral domain (a URL under `example.org` or
`acme.com` triggers a second, separate HL7 rule — see below):

```text
HL7:   Error @ Patient.extension[0]  The extension http://miclinica.cl/... could not be found
                                     so is not allowed here
ours:  WARN  [extension] Unknown extension 'http://miclinica.cl/...'
```

The base specification does not support raising this to an error for plain extensions. From
`extensibility.html` §2.5.0, with the normative keywords as published:

- "Applications **SHOULD** ignore extensions that they do not recognize if they are not 'modifier' extensions"
- "The structure definitions for the extension **SHOULD** be available to consumers of an instance."
- "Implementations **SHALL** ensure that they do not process data containing unrecognized modifier extensions."

And from the base `Element.extension` definition: "There can be no stigma associated with the use of
extensions by any application, project, or standard."

So the only thing an unresolvable plain extension transgresses is a `SHOULD` — reported as a
warning, per the usual mapping — while unrecognized *modifier* extensions transgress a `SHALL` and
are an error. The distinction already in `pkg/extension/extension.go` is calibrated to exactly those
two normative levels. `validation.html` says nothing about unresolvable definitions either way.

Worth noting that the reference is not self-consistent here: an unresolvable **CodeSystem** is a
warning there, an unresolvable **extension** an error, though in both cases the validator merely
lacks a definition. We treat both as warnings.

### `Extension.url` that is not a URL: same verdict, different diagnostic

Not a divergence in outcome — both validators reject — but the reason differs, which matters when
comparing outputs side by side.

| input | ours | HL7 `validator_cli` 6.9.12 |
| --- | --- | --- |
| `urn:oid:1.2.3.4.5` | error: not a URL (a URN is not a URL) | error: "could not be found so is not allowed here" |
| `ex:createdAt` | error: not a URL (an opaque URI is not a URL) | error: same, "could not be found" |
| `http://unknown.example/x` | **warning**: unknown extension | error: "could not be found" (the divergence above) |

We check the form first, because §2.5.0.1 constrains it directly: *"The url SHALL be a URL, not a
URN (e.g. not an OID or a UUID)"*. HL7's `Utilities.isAbsoluteUrl` accepts any scheme, URNs
included, so it never reaches a format complaint and reports the resolution failure instead.

The two only part company on an input nobody ships: an extension whose definition **is** loaded
under a `urn:` canonical would be an error here and valid there. Swept over the packages this
validator actually embeds (`pkg/specs/{r4,r4b,r5}`: the three cores, `uv.extensions` r4 and r5, THO
r4 and r5) — 29 572 JSON files, 2 079 Extension StructureDefinition canonicals, **zero** rejected by
the rule. The 9 extension urls in instances that the rule would reject (`code`, `lang`, `display`,
`content`, `member`, …) are all children of complex extensions, which never reach the check.

One case the sweep cannot speak for: IGs loaded at runtime through a `ProfileResolver`. An extension
defined there under a `urn:` canonical is now a hard error before resolution is even attempted, with
no opt-out. Nothing in the shipped corpus does this, and §2.5.0.1 says such a canonical is not
conformant, but the failure would be abrupt for whoever hits it.

Worth stating because the rule is an approximation in one direction too: requiring a hierarchical
part (`//`) also rejects absolute-but-opaque URLs such as `mailto:` or `tag:`. Those are URLs by
RFC 3986 and the specification does not name them; zero occurrences in the same corpus.

### Unanchored `matches()` in FHIR's own invariants: we evaluate as published, HL7 anchors

FHIRPath defines two functions: `matches(regex)` is true when the pattern is found **within** the
value, `matchesFull(regex)` when it matches the **entire** value. The official conformance suite
fixes this, in both the R4 and R5 corpora, with HL7's own test names carrying the distinction:

```text
testMatchesWithinUrl2      '…/FHIR-ModelInfo|4.0.1'.matches('Library')      => true
testMatchesFullWithinUrl3  same value and pattern, .matchesFull('Library')  => false
```

FHIR's published invariants are written as though `matches()` were anchored, so many are weaker
than their authors intended: **32 of 37** patterns in the R4 corpus are unanchored, including
`eld-19`, `eld-20`, and the `[A-Z]([A-Za-z0-9_]){0,254}` identifier constraint shared by 30
canonical resources. A `StructureDefinition` declaring
`"path": "Patient has spaces, and #bad chars!"` satisfies `eld-19`, because `Patient` is found
within it.

**We evaluate the invariants as published.** That is the specification-correct reading, and it
follows this project's first principle — everything comes from the StructureDefinition, and
rewriting a published constraint to mean something else is the same class of move as hardcoding
one.

The consequence is a divergence from HL7's validator, which anchors and reports `eld-19` as an
error. Worth being precise about who departs from what: anchoring makes HL7's validator fail a
conformance case whose expected value the suite fixes. The defect is in the constraints, and
belongs upstream with FHIR core.

If a deployment needs to match the reference on these invariants before HL7 corrects them, the
change is a single substitution of `matchesFull` for `matches` in published expressions. It is
deliberately not implemented here, and would have to be recorded as a deviation rather than
presented as the language's behaviour.

### Example URLs in canonical positions: we say nothing, HL7 errors

HL7 additionally reports `Error @ Patient.extension[0].url — Example URLs are not allowed in this
context`, and applies it to `acme.com` as well as `example.org`.

This is an IG-publishing policy rather than a rule of the base specification — HL7 exposes it as a
toggle (`-allow-example-urls`), and the specification's own examples use these domains. Enforcing it
would fail the official FHIR example resources. Not implemented.

---

## Gaps to Address

### GO-GAP-004: No Fail-Fast Mode

**Priority**: Low
**Description**: All 9 validation phases always run to completion. For quick validation checks or large batch processing, stopping on first error could improve performance.

**What YAFV does**: `failFast` option in validator constructor.

**Implementation**: Add `WithFailFast()` option. Check issue count between phases and short-circuit if errors found.

---

### GO-GAP-005: No Issue Deduplication

**Priority**: Low — no evidence of a real duplicate yet

Restated after looking for one. On an Observation with the same invalid code in two codings
plus an invalid UCUM code, every issue came out once, each on its own path
(`code.coding[0].code`, `code.coding[1].code`, `valueQuantity.code`). Two codings that are both
wrong are two defects, not a duplicate, and collapsing them would lose which one to fix.

Worth keeping open only if a case turns up where the *same* defect at the *same* path is
reported twice. Until then there is nothing to deduplicate.

---

### GO-GAP-009: Best-Practice Constraint Severity Is Not Configurable

**Priority**: Low
**File**: `pkg/constraint/constraint.go`

Restated after verifying against the code — the previous description of this gap was wrong
in both halves.

**What is already there.** Best-practice constraints *are* recognised, just not through
`isBestPractice`. `addConstraintViolation` reads `constraint.severity` from the
ElementDefinition: a `warning` constraint is reported as a warning and labelled
"(Best Practice Recommendation)", an `error` constraint as an error. So `dom-6` already
comes out as a warning rather than an error, and the earlier claim that "all constraints
are evaluated equally" was inaccurate.

**What `isBestPractice` actually is.** Not an unfinished stub. Its comment records a
deliberate decision — *"All FHIR spec constraints are now evaluated - none are skipped"* —
taken once `dom-3` worked on fhirpath v1.0.2. It returns `false` so that nothing is
skipped, which is the intended behaviour, not a missing implementation.

**What is genuinely missing.** Only configurability. HAPI lets an operator raise or lower
best-practice severity, or ignore those constraints outright; we always follow the
severity the specification declares.

**Fix**: an option along the lines of `WithBestPracticeSeverity(error|warning|ignore)`,
applied where `addConstraintViolation` reads `constraint.severity`. Note the heuristic the
previous version of this entry proposed — expressions starting with `%` — does not identify
best-practice constraints; `constraint.severity` is what does, and it is already being
read.

---

### GO-GAP-010: Unknown Properties Are Kept, so `ele-1` Differs from HL7

A JSON property that no element names is reported as an unknown element, by us and by HL7 alike.
HL7 then drops it from the model, and judges what remains. We keep it, so the verdicts differ on
the object that holds it:

- `ele-1` on an object whose only properties are unknown: HL7 reports it, we do not (the object
  keeps its source content, and `ele-1` uses the content-judged filter);
- profile rules that read the unknown property (a fixed value, closed slicing, a slice minimum, an
  invariant that counts children): we may report them, HL7 does not read the property.

An attempt to drop unknown properties in `Normalize` (#239) was closed without merging after six
adversarial plan rounds in two series. Each one found a path where the deletion would remove a
property main keeps, for example a profile published under a core resource URL, a spoofed core
package, `_valueQuantity` without `valueQuantity`, or provenance lost below a primitive shadow.
"Unknown" depends on how the registry resolves definitions, and callers can extend the registry.
The record is in [`plans/2026-12-10-ele1-unknown-only.md`](plans/2026-12-10-ele1-unknown-only.md),
§24 to §29.

**Fix**: decide "unknown" from definitions the registry cannot be made to replace (the embedded
core, sealed at load), and carry that provenance through every descent before any property is
removed.

### GO-GAP-011: `memberOf()` Differs from HL7 in Seven Declared Cases

`memberOf()` follows HL7 validator 7.0.10 wherever the spec allows. The measurements are three-valued: true, false, or
empty, told apart with `.empty()` twins. They cover R4, R4B and R5 and are recorded in
[`plans/2026-12-26-memberof.md`](plans/2026-12-26-memberof.md). The cases that differ on purpose are these:

- **D1.** A Coding with no `code`, evaluated directly. We answer false and HL7 answers true. No concept is named.
- **D2.** A SNOMED CT code that a ValueSet enumerates in its `compose`. We answer true from the enumeration. HL7 answers
  empty without a terminology server.
- **D3.** A code system that no include of a fully resolved ValueSet names. We answer false. HL7 answers empty with
  `-tx n/a`.
- **D4.** A Coding with no `system`, carrying a version different from the version of the only include. We do not infer
  the system, so we answer false. HL7 ignores the version and answers true.
- **D5.** A Coding with a system against an include `*` with a versioned exclude. We answer by the spec. HL7 answers
  empty. An exclude pinned to another loaded version does not remove the Coding's code. This holds whether or not the
  Coding's own version is loaded.
- **D6.** A Coding with its own version v, against an include pinned to a loaded version w ≠ v, when v is not loaded.
  The pinned include does not select the Coding, so we answer false. HL7 answers empty: it cannot find version v.
  The required binding reports the code as not in the ValueSet, as it already did. See gofhir/validator#248 and
  [`plans/2026-12-26-version-membership.md`](plans/2026-12-26-version-membership.md) §8.
- **D7.** A ValueSet with one include per loaded version, where the code is listed only in the include of the other
  version. We answer false. HL7 answers true in `memberOf()` but reports the code as not in the ValueSet in the binding,
  contradicting itself.

Open dependencies:
- A bare `{"code": x}` cannot be told apart from a code-only Coding until gofhir/fhirpath#294 is fixed.
- One code's Unresolved answer from an Authority hides other codes of the same ValueSet: gofhir/validator#247.

---

## Implementation Priority

```text
No conformance work is outstanding on our side.

What remains is ergonomics, neither of which changes a verdict:
  GO-GAP-004: Fail-fast mode
  GO-GAP-009: Configurable best-practice severity

Open only if evidence appears:
  GO-GAP-005: Issue deduplication - no real duplicate found yet

Nothing is blocked in gofhir/fhirpath any more. Every engine finding is closed
(see docs/plans/2026-07-30-fhirpath-engine-gaps.md):
  ref-1                              type-name shadowing        (fhirpath v1.4.0)
  age-1 cnt-3 dis-1 drt-1 ras-1      %ucum undefined            (fhirpath v1.5.1)
  rng-2                              Quantity comparison        (fhirpath v1.5.1)
  eld-19 eld-20                      ReDoS guard false positive (fhirpath v1.5.2)
  R5 sdf-24 sdf-25                   substring panic            (fhirpath v1.6.0)

Awaiting HL7, not the engine:
  eld-19 eld-20 + 30 canonical *-0   invariants use matches() where they meant matchesFull(),
                                     so they pass on any value containing an acceptable
                                     substring. A defect in the published constraints; we
                                     evaluate them as written. To be co-filed against FHIR core.
  R4B sdf-24 sdf-25                  $this.length() on an object; HL7 fixed it in R5
  R5 eld-11                          double-quoted string literal, invalid in FHIRPath
```

Done: GO-GAP-001 (`compose.exclude`), GO-GAP-002 (filter operators) and version-aware
resolution — see Resolved Gaps above.

> Every entry below "Gaps to Address" was verified against the code on 2026-07-30. GO-GAP-003
> through GO-GAP-007 are real and unimplemented; GO-GAP-009 was restated, since its previous
> description claimed behaviour that already works. Verifying beats trusting this file: two
> entries had drifted into claiming the opposite of what the code did.
