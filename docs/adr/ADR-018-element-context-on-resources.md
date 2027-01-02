# ADR-018: extension context `Element` also names a DomainResource

## Status

Accepted (2027-01-01), with the plan
[docs/plans/2027-01-01-element-context.md](../plans/2027-01-01-element-context.md) (#315). It replaces decision B-D2,
by which `Element` named no resource. Verified by:
- `TestElementContextOnResources`, `TestElementContextInSliceConformance`, `TestElementContextWithRivalDefinitions`,
  `TestElementContextWithTheDefinitionSelected` (`pkg/validator/element_context_test.go`);
- `TestContextErrataOfTheReleaseUse` (`pkg/validator/context_errata_test.go`),
  `TestContextErrataOnlyOnThePublishedDefinition` and `TestErrataCrossVersionAgainstSource` (`pkg/registry/`);
- `TestElementContextsWithWhateverLoadsFirst`, `TestElementNamesResourcesOnly`, `TestElementContextWithTheDefinitionGiven`,
  `TestElementContextWhileTheSnapshotIsGenerated` (with `-race`)
  (`pkg/extension/element_context_test.go`);
- the comparison with the HL7 validator 7.0.11 in
  [docs/plans/evidence/2027-01-01-element-context/](../plans/evidence/2027-01-01-element-context/), which lists every
  difference.

## Context

"Extensions SHALL only be used on a target that appears in their context list" (defining-extensions.html, R4, R4B and
R5). The R6 ballot (6.0.0-ballot3) adds: "By convention, and for legacy reasons, a type of element and a expression of
"Element" means that the extension can appear on any element and also on any DomainResource".

R4, R4B and R5 have no such sentence. In R4 and R4B the specification's own definitions and examples use extensions
whose context is `Element` at the root of a resource, thousands of times. R5 publishes no such use; no rule of any of
the three releases says `Element` leaves out a resource, and the HL7 validator accepts it in all three.

## Decision

1. An element context `Element` also names **the root of a resource whose definition is of kind `resource` and derives
   from `http://hl7.org/fhir/StructureDefinition/DomainResource`** through `baseDefinition`, read as a canonical. A
   resource that derives only from `Resource` is not named, even if it declares `extension`. It is listed last among
   the target's names.
2. The definition is the one the validator selects for the resource's type (`Registry.RootResourceDefinition`: HL7's
   canonical url, then the type's name). For the resource validated it is the one it was normalized against, which
   travels to the extension phase (`extension.Data.Definition`). No profile of `meta.profile` is followed: the phase
   runs once, and a definition derived from the first profile would depend on their order. A resource held
   (contained, a Bundle entry) or checked for a slice's conformance has only its type's name.
3. At a resource's root the ancestors and the interfaces come from that definition too, not from the first definition
   loaded of the type's name.

4. R4 and R4B use three extensions of theirs on targets their definitions leave out: `structuredefinition-fhir-type`
   on `ElementDefinition.type`, `structuredefinition-normative-version` on canonical resources and on elements, and,
   in R4B, `elementdefinition-bindingName` on `OperationDefinition.parameter.binding`. Those contexts are added to the
   published ones (ADR-004), never in place of them.

## Consequences

- Extensions with context `Element` on a resource are no longer `EXTENSION_INVALID_CONTEXT`; their context invariants
  are now evaluated there, and slices by profile that the error kept resources out of now see them.
- The same definition decides every context at a resource's root: with a logical model or another definition of a type
  loaded before the core, contexts are still checked, where some were not.
- `Base` is not covered by the sentence above, and R4 and R4B define no such type: it names no target there, while the
  HL7 validator accepts it everywhere. In R5 it names a target by ancestry.
- Not changed: other phases look types up by name, so with a logical model of a resource's type loaded before the core,
  a held resource of that type is `STRUCTURE_UNKNOWN_RESOURCE` and its contexts are not checked.
- Not changed: an extension defined as a modifier and used in `extension`, or a regular one used in
  `modifierExtension`, is not reported, while the HL7 validator reports both (#331).
- Not changed: a context limited by `version-specific-use` is read as if it applied to every release.
