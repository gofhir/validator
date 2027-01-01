# ADR-012: a control character is a warning in a `string` and an error in a markdown of R4 or R4B

## Status

Accepted (2027-01-01), with the plan
[docs/plans/2027-01-01-string-control-characters.md](../plans/2027-01-01-string-control-characters.md) (#323).
Verified by:
- `TestControlCharactersOneByOne`, `TestControlCharactersByPlace`, `TestControlCharactersInStrictMode`
  (`pkg/validator/string_control_test.go`): each character below U+0020 and the places of a value, in R4, R4B and R5;
- `TestControlCharactersByAncestry`, `TestControlCharactersFollowTheBase`, `TestControlCharactersOfASinglePrimitive`
  (`pkg/primitive/string_control_test.go`);
- `TestStringRegexErrata` and the tests beside it (`pkg/registry/errata_string_test.go`);
- the comparison with the HL7 validator 7.0.11 in
  [docs/plans/evidence/2027-01-01-string-control-characters/](../plans/evidence/2027-01-01-string-control-characters/),
  which lists every difference.

## Context

datatypes.html says of `string`, in R4, R4B and R5: "Strings SHOULD not contain Unicode character points below 32,
except for u0009 (horizontal tab), u0010 (carriage return) and u0013 (line feed)" (R5 writes u000D and u000A). Of
`markdown`, R4 and R4B say "Markdown content SHALL NOT contain" the same characters, and R5 that markdown "is a string,
and subject to the same rules (e.g. length limit, valid characters)".

No definition carries these rules. The published regex of both types is `[ \r\n\t\S]+` in R4 and R4B, which rejects a
form feed and no other control character, and `^[\s\S]+$` in R5. The specification says its regexes are "informative,
not normative".

## Decision

1. **Errata.** In R4 and R4B the regex of `string.value` and `markdown.value` is replaced by the one R5 publishes for
   both, only where the published text is exactly the old one.
2. `pkg/primitive` looks, in a value written as a JSON string whose format is right, for characters below U+0020 other
   than tab, LF and CR. It judges `string` and the types that derive from it through `baseDefinition`.
3. The severity is that of the **nearest definition of `markdown` in the type's ancestry**, the type included, by the
   release that definition was written for, not that of the derived type or of the version validated. A definition that
   states no `fhirVersion` was written for the version it was loaded for; with neither, no rule is known to prohibit the
   character.
   - A markdown of R4 or R4B (4.0.0 included): error, `TYPE_MARKDOWN_CONTROL_CHARACTER`.
   - Any other type, and a markdown of another release: warning, `TYPE_STRING_CONTROL_CHARACTER`.

Both have the code `invalid`, are given once per value and name each different character in ascending order. Nothing of
the ancestry is cached, and it is read only for a value that has such a character.

**From prose, so no definition carries them:** the type names `string` and `markdown`, the range (below U+0020 but for
tab, LF and CR) and the severities. The names in parentheses (CR and LF), and R5, are read as what is meant by "u0010"
and "u0013", which as code points are other characters.

## Consequences

- Resources accepted until now can get a new warning or, for a markdown of R4 or R4B, a new error. With strict mode the
  warning is an error.
- A form feed in a `string` of R4 or R4B is no longer a format error: it is a warning.
- Known false acceptance, next increment (#325): a `code` with white space other than single spaces. Its format in R4
  and R4B admits tab, LF, FF and CR, and in the three versions U+000B, which RE2's `\s` leaves out.
- Not judged: `uri`, `base64Binary` and `xhtml`, which do not derive from `string`. The `id` and the extensions of a
  primitive (`_birthDate`) are not visited yet (#199).
