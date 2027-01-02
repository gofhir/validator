# ADR-013: a `code` has no white space but single spaces, by the Unicode meaning of white space

## Status

Accepted (2027-01-01), with the plan
[docs/plans/2027-01-01-code-white-space.md](../plans/2027-01-01-code-white-space.md) (#325).
Verified by:
- `TestCodeWhiteSpaceOneByOne`, `TestCodeWhiteSpaceByPlace`, `TestCodeWhiteSpaceInASliceByBinding`
  (`pkg/validator/code_white_space_test.go`): each white space character in each position, and the places of a value,
  in R4, R4B and R5;
- `TestCodeWhiteSpaceByAncestry`, `TestCodeWhiteSpaceFollowsTheBase`, `TestCodeWhiteSpaceAndTheRegex`,
  `TestCodeWhiteSpaceOfASinglePrimitive` (`pkg/primitive/code_white_space_test.go`);
- the comparison with the HL7 validator 7.0.11 in
  [docs/plans/evidence/2027-01-01-code-white-space/](../plans/evidence/2027-01-01-code-white-space/),
  which lists every difference, and the published codes that change.

## Context

datatypes.html says of `code`, in R4, R4B and R5: "a code is restricted to a string which has at least one character and
no leading or trailing whitespace, and where there is no whitespace other than single spaces in the contents".

The published regex is `[^\s]+(\s[^\s]+)*` in R4 and R4B and `[^\s]+( [^\s]+)*` in R5, and the specification says its
regexes are "informative, not normative". In RE2, `\s` is tab, LF, FF, CR and space: a tab inside a code passed in R4
and R4B, and U+000B, U+0085, U+00A0 and the other white space beyond ASCII passed in the three versions, at the ends
too, and as the whole value.

"Whitespace" is not defined. The same page, on the regexes, speaks of "Unicode whitespace" ("might or might not allow
Unicode whitespace to some degree depending on Unicode support in the regex engine being used").

## Decision

1. `pkg/primitive` checks, in a value written as a JSON string whose format is right, that a code has at least one
   character and that every white space character is U+0020, with a character that is not white space on each side.
2. **White space is the Unicode property `White_Space`** (25 characters). It is our reading of the page; the HL7
   validator uses the same characters. U+001C to U+001F, U+200B, U+FEFF and U+007F are not among them.
3. A code is a type that is the primitive type `code`, or derives from it through `baseDefinition`: a definition of
   `kind` `primitive-type` and `type` `code` in its ancestry. The ancestry is read only for a text that a code could not
   have, and nothing of it is cached.
4. The error is that of the format (`TYPE_INVALID_FORMAT`), once per value. The published regex, or a stricter one of a
   derived type, is still applied and is not corrected: this rule is stricter than it.
5. The length is still judged. The warning about control characters ([ADR-012](ADR-012-string-control-characters.md))
   is not given beside this error.

**From prose, so no definition carries them:** the type name `code` and the meaning of white space.

## Consequences

- Resources accepted until now can become invalid. Among the published ones, codes with a no-break space: four of the
  CodeSystem `v2-0550`, and eight of `hl7.fhir.us.dental-data-exchange`.
- Differences with HL7: a value that is only white space is an error here (the text prohibits it), and information in
  HL7 for most of those characters.
- Not judged: white space beyond RE2's `\s` in `uri`, `url` and `canonical`. The extensions of a primitive are not
  visited yet (#199).
