# Slices decided by the id or the extensions of a primitive (#320)

First part of #296, in its own issue and PR, as Roberto approved on 2026-12-31: test 9 of that plan slices by the extension of an item with no value.

## Problem

A discriminator that names the `id` or an extension of a primitive (`extension` on `Patient.name.given`, `family.extension('…').value` on `Patient.name`) is decided as if the primitive had neither. Older than #296.

## Basis

- A discriminator path is a restricted FHIRPath statement: element selections, `extension(url)`, `resolve()` and `ofType()` (profiling.html#discriminator, R4, R4B and R5). `exists`: "The slices are differentiated by the presence or absence of the nominated element" (R4, R4B).
- "a FHIR primitive is not a primitive in an implementation language […] primitives are both primitives and elements with children" (fhirpath.html, R4), with `Patient.name.given.extension` as an example.
- In JSON those children are in the `_x` property, item by item (json.html#primitive).

**HL7 7.0.11, run:** 92 probes in each version: 10 closed slicings by 8 forms of the value, and two with two items for each slicing of `given`. At v2.5.3 the verdict differs in 39, the same ones in the three versions: 27 valid resources rejected and 12 invalid ones accepted. With the correction, in 5: two items with the same `id`, which HL7 reports as a duplicate and this library does not see, because it does not visit the id of a primitive (#199).

**Published data:** of 21186 definitions with a snapshot in the package cache (terminology packages left out), none has a discriminator that crosses the id or the extensions of a primitive. But the rules of a slice for the children of a primitive are now checked too, whatever the discriminator, and published profiles have such rules: one of SHC Vaccination 0.6.2 prohibits the id of a `valueString`. An instance that breaks one gets a new error.

## Decision

`pkg/slicematch/path.go`: the steps that select a child (`name` and `extension`) look for it in the value if it is an object and, for a primitive, in its `_x` sibling, which the walk already carries (`registry.PrimitiveValue.Ext`). `resolve()` does not change: a Reference is never a primitive.

Other places, found by the code review, treated a primitive as if it had no children:

- `pkg/slicing/tree.go`, `checkMember`: the children of a primitive in a slice are checked against the slice's rules for them, not only when the slice declares a profile of its type. Without this, a value now in its slice would pass without the extension the slice requires, where it was an error before for being in no slice.
- `pkg/slicing/slicing.go`, `checkChildren`: the same for a primitive that is a child of the element in the slice, such as `family` in a slice of `name`.
- Both take the children from `Registry.PrimitiveObject`: the id and the extensions of the `_x` sibling, and the value under the name that the type defines for it, `string.value`, as the cardinality phase already does for an element with no slice.
- `pkg/slicematch/slicematch.go`, `profileConforms`: a primitive with only an id or extensions is there, so a discriminator by `profile` judges it.

No type or element name in the code. No ADR: it is what the standard says.

## Tests

`TestSliceByTheChildrenOfAPrimitive` (`pkg/validator`): 12 closed slicings by 8 forms of the value, an id at the second of two items, and a name sliced by the extensions of the names in it, in R4, R4B and R5. `TestMembersOfASliceOfPrimitives`: the rules of a slice for the children of its members, direct or one level down, and slices by the profile of the primitive, from 96 more probes in R4 and R4B and 108 in R5. The verdicts are HL7's, but for the two differences below. Without the correction both fail in the three.

**Mutations:** 10, all detected: each of the two steps reading only the value, the sibling of the first item for every item, members and their children checked only with a type profile or only with children, the value left out of the children or given also as the id, and the `profile` discriminator asking for a value or accepting every primitive with none.

## Code review

Round 1 (Codex), 6 findings. Accepted: the children of the members (high) and the discriminator by `profile` (medium), above. Not changed:

- `exists` of `value` on a primitive: HL7 rejects every probe too, for another reason.
- A `patternHumanName` with `_family` and a discriminator `family.id`: HL7 cannot evaluate it either.
- An item whose definition is a `contentReference` to a primitive: older, and no published definition has one.
- `extension(a).extension(b)` with the relative url of a nested extension: older, and the same outside primitives. For its own issue.

## Exit criterion

The test; mutations; `make check`; `make compare-baseline BASE=f3d58f1d` identical; code review with no finding of medium severity or higher in this change.

Round 2 (Codex), 6 findings. Accepted: a primitive below the member (high), the value as a child (high), a test with a profile that rejects (medium) and the sentence on published results (low), above. Not changed:

- `mustHaveValue` of R5 (high): no phase checks it, in a slice or out of it, so a value replaced by an extension was rejected only when no slice took it. For its own issue.
- The minimum of the element and the one of its slice reported both (medium): HL7 reports both, and so does this library for an element that is not a primitive (`contact.telecom`, 1 and 2).

Round 3 (Codex, the last one), 2 findings, both confirmed and both older than this change. Measured with 28 files in R4 and in R5, the same results in both, with 2.5.3, this change and HL7 7.0.11:

- A constraint on the `value` of a primitive is not evaluated (high). It is the same without slices (`Patient.name.given.value`), and for a pattern. HL7 evaluates neither, in a slice or out of it. 2.5.3 rejected such a value in a slice only because no slice took it. A constraint on the slice itself (`given:a`) is evaluated. For its own issue.
- `@default` in a closed slicing gives "cannot be evaluated" (medium). HL7 gives it too. For its own issue.

## Differences from HL7 7.0.11

A rule for the `value` of a primitive in a slice: HL7 always counts none, so it rejects a value that is there where `value` has a minimum of 1, and accepts it where it has a maximum of 0. `string.value` is "The actual value" (R4, string), so it is counted here.

Older, and for its own issue: a discriminator by `profile` does not apply what the profile says of `value` to the value (`pkg/validator/slicematch.go`, `checkPrimitive`), as HL7.
