# ADR-011: a primitive value has at most the `maxLength` of its type and of those it derives from, in code points

## Status

Accepted (2026-12-31), with the plan [docs/plans/2026-12-31-string-length.md](../plans/2026-12-31-string-length.md) (#304).
Verified by:
- `TestStringLength` (`pkg/validator/string_length_test.go`): the cases of the plan in R4, and in R4B and R5 those that
  depend on the definitions of the version, with each difference from HL7 7.0.11 explained;
- `TestStringLengthOfThePublishedTypes` (`pkg/primitive/string_length_test.go`): which types of the three core packages
  have a limit;
- `TestStringLengthInherited`, `TestStringLengthFollowsTheBase`, `TestStringLengthPinnedBase`.

## Context

datatypes.html says that strings SHALL NOT exceed 1024*1024 characters, and that markdown "is a string, and subject to
the same rules (e.g. length limit)". Of the three core packages only `string.value` declares `maxLength`: the published
snapshots of `markdown`, `code` and `id`, which derive from `string`, do not repeat it. No sentence says what a character
is counted as.

## Decision

`pkg/primitive` reports `TYPE_STRING_TOO_LONG` (error, code `invalid`) for a value written as a JSON string, whose format
is right and which has more characters than its type allows.

- The limit of a type is the smallest `maxLength` of `<type>.value` declared by its definition and by those it derives
  from, through `baseDefinition`. A definition declares it in its differential, or in its snapshot if it has none: a
  generated snapshot copies the limit its base had then. Nothing inherited is cached. A `maxLength` that is not a
  positive integer is no limit; HL7 takes 0 as none too.
- So `markdown` and `code` have the limit of `string`, and `uri`, `base64Binary` and `xhtml`, which do not derive from
  it, have none.

**From prose, so no definition carries them:**

- **A character is a code point.** Bytes are excluded by R5's "the string size may be more than 1MB". A code point rejects
  no text that has at most 1024*1024 characters under either that reading or UTF-16 units.
- **The limit is inherited** although the published snapshots of the derived types do not show it.

No number and no type name is in the code.

## Consequences

- Resources accepted until now can get a new error: a `string`, `markdown` or `code` over 1024*1024 characters.
- Differences with HL7 7.0.11: it counts UTF-16 units, so it rejects some texts that are valid here, and it checks only
  `string`.
- Not checked: the `maxLength` that a profile declares on an element or in a profile of a primitive type; the `id` and the
  extensions of a primitive, which are not visited (#199, #313).
