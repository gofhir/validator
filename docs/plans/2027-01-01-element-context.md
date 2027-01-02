# Extension context `Element` on a resource (#315), and three core contexts that leave out a target

Status: **approved with its recommended answers; increments A and B implemented** ([ADR-018](../adr/ADR-018-element-context-on-resources.md)). The three adversarial rounds ended **without convergence**; the findings of the third are accepted and in this text, which nobody reviewed again (§8). Written against `8388dc5d`; HL7 validator 7.0.11, `-tx n/a`. The probes compared with HL7 are in [evidence/2027-01-01-element-context/](evidence/2027-01-01-element-context/).

**Increment A (#315):** context `element: Element` also allows the root of a DomainResource. **Increment B:** three R4 and R4B definitions get the contexts that the release itself uses and they leave out. **Second commit of the same PR:** in this version it only adds contexts, with the mechanism of ADR-004, and shares A's measurement. Both were prototyped with `go build -overlay` before the implementation. "Run" below means those prototypes.

## 1. Problem

An extension with context `Element` at a resource root gets `EXTENSION_INVALID_CONTEXT`, in R4, R4B and R5. `CodigoPaises` of `hl7.fhir.cl.clcore#1.9.2` on a Patient fails only for this ([probe](evidence/2027-01-01-element-context/probes-315/clcore.json)); HL7 gives no error. In R4B, 1,931 of the 2,840 files of `hl7.fhir.r4b.examples#4.3.0` get a context error.

## 2. Prior review

### 2.1 The standard, by release

| | Text | Where |
|---|---|---|
| E1 | "Extensions SHALL only be used on a target that appears in their context list" | defining-extensions.html; R4, R4B, R5 |
| E2 | "Formal Element Id for the element … If there is no #, the Element id is one defined in the base specification" | same |
| E3 | "**By convention, and for legacy reasons, a type of element and a expression of "Element" means that the extension can appear on any element and also on any DomainResource**" | 6.0.0-ballot3 and ballot4; **not in R4, R4B, R5** |

- **R4 and R4B, strong.** Definitions with context exactly `Element` are at a resource root 26,713 times in R4's core and examples and 16,717 in R4B's, and 13 times in published guides. The page of standards-status says "Use Context: Any".
- **R5, weaker.** No sentence and **no published use**. Four definitions of its extensions package list `Element` *and* `Resource`, which would be redundant. In favour: E3 says "legacy", E1 and E2 are those of R4, and HL7 accepts. Accepted in R5 too, because no release has a rule that says `Element` leaves out a resource.

### 2.2 HL7

`InstanceValidator.checkExtensionContext` allows `Element`, `Any` and `Base` on any target. Run on 13 positions × 25 contexts × 3 releases, it differs from us only in `Element` on a resource, `Base` (§3.4) and `url#code` (B-D7, ours is right).

### 2.3 This library

- `targetNames` (`pkg/extension/context.go:470`) names a resource by its type and ancestors; `Resource` does not derive from `Element`. That was decision B-D2, taken without §2.1. **This plan reverses it.**
- **The chosen definition is lost.** `ValidateDataWith` receives it, and `checkResourceContexts` looks the type up again with `GetByType` (`extension.go:101`, `:149`), which gives the *first loaded* of that type. Ancestors and interfaces do the same (`context.go`). Run: with a logical model of type `Patient` loaded before the core, **no context is checked at the root, and nothing is reported**.
- A context error also decides slices by `profile`, and hides a false `contextInvariant` (`context.go:367`).

## 3. Increment A

### 3.1 Rule

**A target that is a resource, whose type's definition is of kind `resource` and derives from `http://hl7.org/fhir/StructureDefinition/DomainResource`, is also named `Element`.** A resource that derives only from `Resource` is not, even if it declares `extension`: E3 says DomainResource.

### 3.2 Which definition

- **Root of the resource validated:** the definition of its type that the validator already selected to normalize it (`coreSD`, `validator.go:698`), whatever `meta.profile` says. It travels in the context to `extensionData`, which puts it in a new field `extension.Data.Definition`. The extension phase runs once, with the first profile only; a definition derived from that profile would depend on the order of `meta.profile`.
- **Any resource held** (contained, Bundle entry), a resource in a slice's conformance check, and the holder in `ValidateDatatypeContexts`: only a name exists, so `RootResourceDefinition(resourceType)`, the function that also selects `coreSD`: HL7's url first, then the type. `Data.Definition` nil means this.
- No profile is ever followed to its base.
- `targetNames`: at a resource root, the ancestors, the interfaces **and** `Element` come from `t.sd`. Elsewhere, by type code as today.
- Whether the definition derives from DomainResource is taken from the walk of its ancestors, which follows `baseDefinition` with `ResolveCanonical`, so a pinned version (`…|4.0.1`) is followed, and a cycle ends. `IsDomainResource` (by name, by text) is not used.
- `Element` goes last in the names of the message: `… not allowed in context 'Patient, DomainResource, Resource, Element'`.
- Other phases also look types up by name: with the logical model first, a *contained* Patient is `STRUCTURE_UNKNOWN_RESOURCE` and is dropped before its contexts are checked. Not caused by A: **issue to propose.**

### 3.3 Resulting behaviour (run: now, A, HL7)

| Probe (`probes-315/`) | Now | A, and HL7 |
|---|---|---|
| `Element`; `Patient.name` + `Element`, both orders; CodigoPaises | `EXTENSION_INVALID_CONTEXT` | no error |
| only `Patient.name` | `EXTENSION_INVALID_CONTEXT` | the same |
| `Element`, or `Observation` + `Element`, with invariant `gender.exists()`: true / false | `EXTENSION_INVALID_CONTEXT` | none / `EXTENSION_CONTEXT_INVARIANT` |
| closed slices by profile: in a; one in each | context, `SLICING_NO_MATCH`, `SLICING_CARDINALITY_MIN` of a | no error |
| the same, conforms to a and b | the same three | `SLICING_MULTIPLE_MATCH` |
| the same, the second conforms to neither | the three, no match for both | `SLICING_NO_MATCH` of the second |
| **closed, invariant false** (`s-closed-invfails`) | `EXTENSION_INVALID_CONTEXT` `entry[0].resource`; `SLICING_NO_MATCH` `entry[0]`; `SLICING_CARDINALITY_MIN` `entry:a` | **`EXTENSION_CONTEXT_INVARIANT`** `entry[0].resource`; the other two **stay** |
| closed or open, only `Patient.name` | context and slice errors | the same |
| open, two in a | context ×2, minimum of a | `SLICING_CARDINALITY_MAX` of a |

With a valid extension, each Bundle gives the same errors as its twin without the extension (run, equal in the six of them).

### 3.4 `Base` stays out

R4 and R4B reject context `Base` everywhere; HL7 accepts it. E3 does not name it, and those releases define no such type, so E2 gives it no target. In R5 it works by ancestry. One published extension has it (`_datatype`). Recorded as a known difference.

### 3.5 Documents

ADR (next free number): the meaning of `Element`, E3, by release; it replaces B-D2. Remove the six `B-D2` entries of `testdata/m12-slice-scoping/declared-divergences.json` and its README note; the comment at the top of `context.go`; the error reference, English and Spanish; `Base` declared.

## 4. Increment B: append only

| Extension | Published, R4 and R4B | Added | The release's own use |
|---|---|---|---|
| `structuredefinition-fhir-type` | `ElementDefinition.type.code` | `ElementDefinition.type` | 1,833 in R4's core, 1,843 in R4B's |
| `structuredefinition-normative-version` | `StructureDefinition` | `CanonicalResource` | CodeSystem, ValueSet, OperationDefinition |
| the same | the same | `ElementDefinition` | 46 and 48 |
| `elementdefinition-bindingName`, **R4B only** | `ElementDefinition.binding` | `OperationDefinition.parameter.binding` | 4 in R4B; none in R4 |

- **Seven entries** of `contextErrata`; `add` stays as it is. B only removes context errors (as with A, a slice can then show what the error hid). What was published stays allowed: `type._code` keeps its extension, and a StructureDefinition root its normative-version. `uv.extensions.r4#5.2.0` publishes each added context too.
- One line of `correctContexts` changes: each entry is compared with the contexts **as published**, not with those a previous entry extended. Without that, normative-version's second entry never matches.
- **Qualified contexts.** Appending to a definition whose context has `version-specific-use` would widen it, and ADR-004 says that a definition that is not exactly the published one is not touched. So the raw `context` is read, only for a definition that already matched, and every entry must have just `type` and `expression`. Run: without the check a qualified copy accepts a ValueSet; with it, it does not. It applies to `regex` too, whose published contexts are plain.

## 5. Tests, written first

**A**
1. `TestExtensionContextOfUse`: row "(B-D2)" becomes no error. The table of #315, and `Element` on `Patient.name`, in three versions.
2. Every row of §3.3, with all its message IDs and paths, and the twins. `modifierExtension` keeps its other checks.
3. **Both assertions at the same root, always:** one extension `Element` and one `Patient.name`; exactly one context error, for the url of the second, at that path. For: root; with a profile; contained; Bundle entry; a resource on DomainResource, also with a pinned base.
4. **Order of `meta.profile`:** a profile on the core's Patient and one on a rival Patient (a specialization of `Resource` at another url), in both orders, with the rival loaded before and after the core. The same single context error in the four (run).
5. **Load order**, before and after the core: (a) a logical model of type `Patient`; (b) the rival; and a rival of type `ValueSet` for `CanonicalResource`.
   - **The walker directly** (`extension.ValidateData` on a registry): root, contained and entry, naming the rejected extension by url and path. Run: right in the five orders; today, with (a) first, it gives nothing for the three.
   - **Integration:** the root the same. With (a) first, contained and entry have their own expectation: `STRUCTURE_UNKNOWN_RESOURCE` and its consequences, **and no context error**. It changes when that issue is solved.
6. A custom resource on `Resource` that declares `extension`: still `EXTENSION_INVALID_CONTEXT` for `Element`, with no structural error.
7. CL Core: no context error; its binding error, in `address`, stays.

**B**
8. For each release and extension: the published context and each added one allow; an unrelated one rejects. In R4, `bindingName` on an OperationDefinition still rejects with the core's definition.
9. Exact copy of the definition: corrected. **Not corrected:** a qualified context; another list, order, release or url.
10. `TestErrataCrossVersionAgainstSource`: for these entries, the core embedded publishes exactly `published`, and the embedded `uv.extensions.r4-5.2.0.tgz` lists the added context; for `fhir-type` and `ElementDefinition`, the use in the core's StructureDefinitions too. It fails, and does not skip, if it cannot read them. OperationDefinitions are not embedded: that file goes in ADR-004's table, with its SHA-256.

**Mutations.** A: name given to every resource; without the kind; `GetByType` at the root, for held resources, or for the interfaces; the definition taken from the first profile, or from its base; `Data.Definition` ignored; text comparison of `baseDefinition`; no cycle guard; `Element` for elements under the root only; invariants skipped. B: each entry removed; `published` compared with the extended list; no qualifier check; release ignored.

## 6. Exit criterion

[`baseline.py`](evidence/2027-01-01-element-context/baseline.py) compares **multisets of (file, message ID, whole diagnostics, every path)**, all errors, uncut. It predicts the rows after each increment from today's rows and from the contexts published, and compares with what the program gives. It exits with an error if a row differs, if a validation fails, or if an input has no completion record or fewer issues than the record says; what B adds is built for each configuration. Only two changes are allowed: rows that go, and `, Element` at the end of the names of a DomainResource root.

`make compare-baseline BASE=origin/main` differs in the same way, for each increment. [`same.py`](evidence/2027-01-01-element-context/same.py) checks its outputs against that prediction, line by line:

    work=$(mktemp -d)   # a new one each time
    go run ./internal/tools/hl7diff same -baseline origin/main -heavy -work "$work"
    python3 -I docs/plans/evidence/2027-01-01-element-context/same.py [--increment A] "$work"

| Examples, packages | Error rows | Context rows (files): now | A | A and B |
|---|---|---|---|---|
| R4B, default | 15,207 | 14,747 (1,931) | 4,080 (777) | 28 (2) |
| R4, only the R4 core | 26,360 | 26,223 (4,384) | 7,888 (789) | 3,167 (3) |
| R4, default; with `uv.tools.r4#1.3.1` | 3,343; 3,325 | 3,190 (11); 3,188 (10) | = | = |
| R5, default | 9,281 | 25 (10) | = | = |

**Measured whole on 2027-01-02**, with the implementation, on main after #325: the five configurations are equal to the prediction. The R4 rows are 8 more than in the approved plan, before and after this change: the errors #325 adds.

- "Only the R4 core" is `-base-package hl7.fhir.r4.core#4.0.1,hl7.terminology.r4#7.0.1`. The others use the default packages: `uv.extensions.r4#5.2.0` or `.r5#5.2.0`, and `hl7.terminology` 7.0.1; Tools adds its own dependencies.
- In R4B, files with any error go from 1,960 to 972 with A and to 205 with B. The 28 rows left are `valueset-concept-comments`, which no edition allows on `CodeSystem.concept`.
- The implementation must give the same as the prototype. hl7diff: the six B-D2 divergences go, none appears. The 270 cases of HARM: none gains an error. `make check`.

## 7. Questions, approved with the recommended answers

1. **Accept the plan without a converged review?** *Recommended: yes*, with the code review looking first at §3.2, which changed last.
2. **Reverse B-D2 in the three versions?** *Recommended: yes.* R5 has less evidence, but no rule to reject.
3. **`Base` out, as a known difference?** *Recommended: yes.*
4. **B as a second commit of the same PR?** *Recommended: yes.* Without it, 777 of HL7's R4B examples still have a context error.

Not verified: HL7 on the published examples, the custom types and the load orders; hl7diff, the Go tests and the 270 cases with the prototypes; why `translation`, `cqf-*` and `standards-status-reason` rows are there.

## 8. Adversarial reviews

**Round 1** (on v1), all accepted: `Base` without convention and R5 weaker; complete lists in B (**replaced by round 2**); ancestry by name; invariants and slices; uncut counts.

**Round 2** (on v2), all accepted: the definition looked up by name; B appends and does not replace (the same 4,052 rows of R4B's examples; no `bindingName` in R4); qualified near matches, seen in the raw context; multisets with real IDs, whole text and every path.

**Round 3** (on v3): **not converged.** There is no fourth.

| | Finding | Answer |
|---|---|---|
| 1 | The definition derived from the first profile depends on the order of `meta.profile` | **Accepted.** The phase runs once (`firstExtensionCheck`). `coreSD` is passed, no profile is followed; §3.2 is simpler. Run in both orders |
| 2 | With the logical model first, contained and entry prove nothing | **Accepted.** The walker is tested directly, by url and path, and integration has its own expectation. Run |
| 3 | The driver hides failures, and B's additions depended on the order | **Accepted.** True: R4 first removed `bindingName` for R4B. Scripts corrected and run again with the final prototype |
