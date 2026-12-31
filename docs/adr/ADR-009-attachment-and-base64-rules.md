# ADR-009: the size and hash of an Attachment are judged on the whole value, and padding is part of the format of base64Binary

## Status

Accepted (2026-12-31), with the plan [docs/plans/2026-12-31-attachment-base64.md](../plans/2026-12-31-attachment-base64.md)
(#295, #298). It extends [ADR-007](ADR-007-datatype-rules-from-spec-text.md). Verified by:
- `TestAttachmentAgainstHL7` (`pkg/validator/attachment_base64_test.go`): the cases run with HL7 7.0.11 in R4, R4B and R5, with each
  difference listed;
- `TestAttachmentRulesAreInTheCorePackages`: `Attachment.data`, `hash` and `size` exist with the expected types in the three core
  packages;
- `TestTypeRulesAppliedOncePerValue`: an Attachment is judged once per value;
- `TestPaddingRuleFollowsTheDeclaredType` (`pkg/primitive`) and `internal/base64text`.

## Context

`Attachment.size` is defined as the number of bytes of the data and `Attachment.hash` as their SHA-1. No constraint in any
snapshot says so. Both rules relate two elements, so a rule of the ADR-007 table, which judges one text, cannot express them.

The specification says base64Binary is base64 as in RFC 4648. The regex R4 and R4B publish for it admits `=` in any place.

## Decision

- **`pkg/typerules` has an unexported evaluator for `Attachment`** that judges the whole value and may report both issues,
  `TYPE_ATTACHMENT_SIZE_MISMATCH` and `TYPE_ATTACHMENT_HASH_MISMATCH`, at the Attachment. The exported `Rule` and `Rules()` do
  not change.
- **Exception to "nothing hardcoded", as in ADR-007:** the names `Attachment`, `data`, `size` and `hash`, and what the last two
  mean, come from the text of the specification.
- Only the inline `data` counts, and no `url` is fetched. Bytes are compared, not texts. A size that is not an integer and a hash
  or data that are not base64 are left to the format and JSON type errors.
- **Padding (RFC 4648 §4) is checked in `pkg/primitive`**, as part of the format, for any primitive whose value element declares
  `structuredefinition-fhir-type` `base64Binary`. The issue is `TYPE_INVALID_FORMAT`.
- `internal/base64text` holds the one reading of a base64 text. It decodes by blocks, so its memory does not grow with the data.
- Where the platform refuses SHA-1 (Go's FIPS 140-only mode, `GODEBUG=fips140=only`), a hash of 20 bytes is not judged: a warning,
  `TYPE_ATTACHMENT_HASH_NOT_CHECKED` (code `not-supported`), says so. FHIR fixes the algorithm, so there is no other to use. A hash of another length is a mismatch
  there too.

## Consequences

- Resources accepted until now can get new errors.
- Differences with HL7, where the standard decides: `_size` or `_hash` with extensions and no value give no error; `"+1"` in R5
  is a size of one; a size that is not an integer and a hash that is not base64 get only their format or type error.
- Bad padding is reported wherever base64Binary appears (Binary, Signature, extensions). HL7 7.0.11 reports it only in an Attachment.
- Primitives inside the extensions of a primitive still have no format check (#313).
