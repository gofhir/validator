# Attachment size and hash, and base64 padding (#295, #298)

Increment 1 of [the HARM front](2026-12-31-harm-triage.md). Status: **v4 approved by Roberto on 2026-12-31, after the three adversarial rounds (§6) and with no fourth one.** Tests written first (§7). Base: `15f84184` (v2.5.2).

## 1. Problem

An Attachment whose `size` or `hash` disagrees with its inline `data` gets no error, in any version (#295). A base64 text with padding in the
middle (`aGVsbG8=d29ybGQ=`) gets none in R4 and R4B (#298).

## 2. Prior review

### 2.1 The standard

| Text | Where | Versions |
|---|---|---|
| "The number of bytes of data that make up this attachment (before base64 encoding, if that is done)" | `Attachment.size`, definition | R4, R4B, R5 |
| "The number of bytes is redundant if the data is provided as a base64binary, but is useful if the data is provided as a url reference" | `Attachment.size`, comment | R4, R4B, R5 |
| "The calculated hash of the data using SHA-1. Represented using base64." | `Attachment.hash`, definition | R4, R4B, R5 |
| "The hash is calculated on the data prior to base64 encoding, if the data is based64 encoded" | `Attachment.hash`, comment | R4, R4B, R5 |
| "A stream of bytes, base64 encoded (RFC 4648)" | datatypes.html, base64Binary | R4, R4B, R5 |
| "base64Binary content does not include any whitespace or line feeds, but reading applications should ignore whitespace characters" | datatypes.html, base64Binary | R5 only |

- `size` is an unsignedInt in R4 and R4B (a JSON number) and an integer64 in R5 (a JSON string). `hash` and `data` are base64Binary in the three.
- The regex of `base64Binary.value` in R4 and R4B, `(\s*([0-9a-zA-Z\+/=]){4}\s*)+`, admits `=` in any place. That of R5,
  `(?:[A-Za-z0-9+/]{4})*(?:[A-Za-z0-9+/]{2}==|[A-Za-z0-9+/]{3}=)?`, admits it only at the end. The rule itself is that of RFC 4648 §4, which the three cite:
  padding only completes the last group, with one or two `=`. No sentence of FHIR speaks of padding.
- No sentence says "SHALL match": both rules follow from what the element *is*. A `size` that is not the number of bytes is a false statement.

### 2.2 HL7 validator, 7.0.11 (run, and its `InstanceValidator.java` read)

42 probes per version, in R4, R4B and R5: [probes.md](evidence/2026-12-31-attachment-base64/probes.md) (`GV` is this library at `60747a87`; `dom-6`,
the errors about the unknown probe extension and all information messages left out).

- `checkAttachment`: an error on the Attachment, not on `size` or `hash`, one for each. Both can come together.
- Only the inline `data` counts when there is one, even with a `url`. Without `data` it fetches the `url` (the CLI refuses `http:`: a warning).
- Whitespace in `data` or `hash` does not count for the bytes, and gives a warning.
- A `hash` in hexadecimal, or of another length, is a mismatch.
- If `data` does not decode there is no size or hash error.
- It accepts non-zero trailing bits (`QR==`).
- **Padding in the middle is only reported in an Attachment** (`data` and `hash`). In `Binary.data` and `valueBase64Binary` HL7 says nothing, because its
  general base64 check only counts characters. That is a gap in HL7, not a rule: RFC 4648 is cited for the type, not for Attachment.

### 2.3 gofhir/server (frozen)

`internal/attachsec/walker.go` reads `size` and `hash` for its attachment policy and never compares them with the data. Nothing to take.

### 2.4 Published data

Over the official examples and the installed guides (us-core, ch-core, cql, crmi), 135 Attachment-like objects with inline data: no `size` disagrees, and **one `hash`
does**: `DiagnosticReport-example-pgx` in R4 and R4B carries it in hexadecimal. HL7 7.0.11 gives the same error on it, run in both versions. No text has bad padding.

## 3. Decision

**D1. Padding is part of the format of base64Binary**, in `pkg/primitive`, next to the date rules that a regex cannot check either. It applies wherever the
type appears (Attachment, Binary, Signature, extensions) and in the three versions. The issue is the one of the format, `TYPE_INVALID_FORMAT`, at the
primitive: the one R5 already gives for the same text. One error per value, as today.
- It asks, ignoring whitespace: `=` only as the last one or two characters, and a length that is a multiple of 4. Trailing bits are not judged (RFC 4648
  §3.5: decoders MAY reject; HL7 accepts).
- It never accepts what the published regex rejects. What today gets an error keeps it.
- The type is read from the definition: the value element of `base64Binary` declares `structuredefinition-fhir-type = base64Binary` in the three core
  packages (`registry.DeclaredFHIRType`). It is a new kind of the cached format, next to the date kinds, so a plain string never pays for it.
- Not an erratum (ADR-004): R5's regex does not admit whitespace, which R4's does, so no published text can replace the defective one.

**D2. Size and hash are two rules of `pkg/typerules`** (ADR-007), reported at the Attachment, as HL7:
- `TYPE_ATTACHMENT_SIZE_MISMATCH`: "Attachment.size is {stated}, but its data has {actual} bytes"
- `TYPE_ATTACHMENT_HASH_MISMATCH`: "Attachment.hash is '{stated}', but the SHA-1 of its data is {actual}"
- Both are errors with code `structure`, the one HL7 uses (`IssueType.STRUCTURE`).

**D3. What is compared.** The bytes that `data` decodes to, ignoring whitespace in it and in `hash`. Bytes are compared, never texts: `hash` may end in non-zero trailing
bits and be the same digest (HL7 accepts it).

`size` and `hash` are judged apart: what stops one comparison never stops the other. The columns say what each row alone causes.

| Case | Size and hash rules | Error of another rule |
|---|---|---|
| No `data`, or only `_data`, with or without `url` | do not apply: the library makes no network request | |
| `data` is `""` or only whitespace | apply, over 0 bytes, as HL7 | format in the three for whitespace, in R4 and R4B for `""`; in R5 `""` gives none today (§3.2) |
| `data` is not valid base64 | do not apply | format |
| `data` or `hash` is a JSON number or boolean | apply to the text it is coerced to, as HL7 | JSON type |
| `size` is an integer, of any sign and magnitude, `"+1"` in R5 included | mismatch if it is not the number of bytes | R4 and R4B: `-1` also fails its format |
| `size` is `1.0` or `1e0` in R4 and R4B | compared as the number 1: mismatch unless the data has one byte | none today (§3.2) |
| `size` is not an integer | size does not apply, hash does | format or JSON type |
| `hash` is valid base64 but not 20 bytes long | mismatch, without decoding it | |
| `hash` is not valid base64 (`"QU"`) | hash does not apply, size does | format |
| `_size` or `_hash` with extensions and no value | that one does not apply, the other does | **none: the resource is valid** |

- The rules read the map after normalization, where a coerced value already has the JSON type of its element: `size` is a number in R4 and R4B, a string in R5.
- A number is compared as parsed (`float64`): `1.00000000000000001` counts as 1. Every size that rounding could hide is one that is not an integer, which is
  the gap of §3.2; no count of bytes in memory reaches 2^53. A string beyond int64 is a mismatch.
- **Differences with HL7, where the standard decides:** HL7 gives an error for only `_size` ("Stated Attachment Size null is not valid") and only `_hash`; json.html lets a primitive
  have extensions and no value. HL7 rejects `"+1"` in R5, which the published integer64 regex admits. Here the three give no error.
  For a `hash` that is not valid base64 HL7 adds a mismatch to the format error; here only the second is given, since there is no digest to compare. The tests list these four as exceptions to HL7's result.
- HL7 calls a negative R5 `size` "not valid"; here it is a mismatch, with the same severity and place. The stated text is truncated in the message, as in the other diagnostics.

**D4. Cost.** The number of bytes comes from the length and the padding, without decoding. SHA-1 is computed only when there is a `hash`, decoding by blocks
into a fixed buffer: the content is never held whole.

### 3.1 Design

- New `internal/base64text`: `Size(s string) (n int64, ok bool)`, which checks alphabet, length and padding ignoring whitespace; and `SHA1(s string) ([20]byte, error)`. `primitive`
  and `typerules` use them.
- "Whitespace" is what `\s` matches in the published regex, as this library compiles it: tab, line feed, form feed, carriage return and space.
- `typerules.Rule` and `Rules()` are exported and do not change: a rule there judges one text. The Attachment is judged by an unexported evaluator, which
  sees the whole value and gives both issues. `check` calls it by type name, once per value like the table.

### 3.2 Out of scope

- Fetching the `url` to check it; the `maxSize` extension, which HL7 also checks.
- Whitespace: HL7 warns in the three versions; this library is silent in R4 and R4B where the regex admits it, and gives an error in R5 and in R4 inside a
  group (`aG VsbG8=`). The behavior stays; to be proposed as its own issue, since R5 says that readers should ignore it.
- **Two gaps found while planning, both older than this change and wider than base64**, published as #313 and #314:
  - no primitive in an extension of a primitive has its format checked (#313; `_birthDate.extension[0].valueDate` = `2020-13-45`: HL7 error, none here). Padding
    there is missed for the same reason. The size and hash rules do reach it;
  - a JSON number `1.0` or `1e0` passes as an integer in the types written as a JSON number (integer, unsignedInt, positiveInt), in the three versions; the
    integer64 of R5 does report it (`multipleBirthInteger: 1.0`: HL7 error, none here).
- An empty `data` in R5, which HL7 reports as an empty value.
- Conformance to a profile follows ADR-007 and does not change: the rule counts for an Attachment *under* the value checked (a slice whose discriminator is a `profile` may
  stop matching), not for the value itself, and not for the alternatives of a type's `profile` (`profileOnly`, a known loss).

## 4. Tests, written first

Expected values come from §2.1 and the HL7 run, never from running this library.

1. `internal/base64text`: table (RFC 4648 §10 vectors, padding in each position, whitespace, one character outside the alphabet), and a fuzz test against
   `encoding/base64` over the text without whitespace: same validity, length and SHA-1.
2. `pkg/validator`, in R4, R4B and R5 with embedded packages: the 42 probes of §2.2, with the outcome of HL7 as expected value and each difference listed with its reason.
3. The files behind the reports in #295 and #298 as test data: records 3, 4 and 5 of the HARM manifest, plus the correct ones next to them.
4. Position: Attachment in an array, in an extension, in an extension of a primitive, in a contained resource, in a Bundle entry, in `Parameters`, under a
   `contentReference`, and with a profile requested. One error each, at the right path.
   Conformance, with the slice issues asserted as well as the mismatches: the Attachment itself, a value that contains it, and `profileOnly` alternatives. The
   expected values come from HL7, run with those profiles. Also the number of evaluations per value across layers.
5. Every row of the table in D3, in the three versions, with exact ID, path, severity and code; the trailing-bits pair (`QR==`, `…HBt=`); integer64 limits.
   A string type without the declaration never gets the padding rule, and a primitive with another name that declares base64Binary does.
6. Metamorphic: rewriting `data` with line breaks does not change the size and hash result; reordering keys does not either.
7. An inventory test in `pkg/typerules` covers `size`, `hash` and `data` in the three core packages.

**Varied data:** the official examples of the three versions, before and after: the only new error allowed is the hash of `example-pgx` in R4 and R4B. The 45 cases of
the report: records 3, 4 and 5 now fail, and no other changes unless the plan explains it.

**Mutations:** padding accepted in the middle; three `=` accepted; size off by the padding; hash of the encoded text; whitespace counted; only the first rule of a
type applied; rule applied twice; url taken as content; string size ignored in R5; hash compared
as text; the two issue IDs swapped; negative or overflowing size ignored.

## 5. Exit criterion

- Every probe gives HL7's result or a difference listed in §3.
- `make check` in green, also with an empty HOME. `hl7diff`: one family per new ID, against `TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT` and `…_ATT_HASH_MISMATCH`.
- `make compare-baseline BASE=15f84184`: it ends in a difference, and a script checks that the added lines are exactly the declared ones (`-expect` only rewrites
  fields of existing lines, it cannot declare a new one): the hash error of the R4 `example-pgx`, plus any other line checked against HL7
  one by one and recorded here. Its manifest has the core examples only for R4: those of R4B and R5 run apart, before and after, with the CLI, and the
  only change allowed is `example-pgx` in R4B.
- Benchmarks: no measurable change in a resource without attachments; for one with 10 MB of data and a hash, time and memory reported, and the evaluator measured
  apart from JSON parsing: its allocations do not grow with the content. The same resource is timed with HL7, as NUCLEO.md §10 asks.
- ADR-009 (in English, extends ADR-007), and the error reference: the English page and its Spanish translation, which the site publishes side by side. No new dependency (`crypto/sha1`, standard library).
- Release notes: these are new errors on resources accepted until now.

## 6. Adversarial rounds

**Round 1 (Codex, 2026-12-31): 3 high, 4 medium.** Checked by running each one: [probes-r1.md](evidence/2026-12-31-attachment-base64/probes-r1.md).

| # | Finding | Resolution |
|---|---|---|
| 1 | Padding missed in an extension of a primitive | Confirmed, for every primitive type and not only base64: out of scope, own issue (§3.2) |
| 2 | A correct hash can have another text; bound an oversized hash | Accepted: D3 |
| 3 | `1.0` and `1e0` as size; signs and limits | Confirmed for every integer: the spelling is out of scope, own issue. Signs and overflow accepted: D3 |
| 4 | Empty and whitespace-only data without an expected value | Accepted: D3's table |
| 5 | The definition does declare the type | Accepted: D1. v1 said the opposite, wrongly |
| 6 | Extending the exported `Rule` breaks its callers | Accepted: §3.1 |
| 7 | hl7diff families, expected baseline differences, allocations, HL7 timing | Accepted: §5 |

**Round 2 (Codex, 2026-12-31): 5 medium, 1 low.** Checked by running them: [probes-r2.md](evidence/2026-12-31-attachment-base64/probes-r2.md).

| # | Finding | Resolution |
|---|---|---|
| 1 | Only `_size` or `_hash`, and `"+1"` in R5, are valid and HL7 rejects them | Accepted: D3 |
| 2 | A coerced `data` cannot be told from a string | Accepted the problem, not the change: HL7 judges the coerced text, so D3 does too and nothing has to be told apart |
| 3 | The integer gap does not cover integer64; rounding | Accepted: §3.2 and D3 |
| 4 | The profile exclusion was overstated | Accepted: §3.2 and test 4 |
| 5 | The baseline has no R4B examples | Accepted: §5 |
| 6 | Spanish documentation | Rejected: the site publishes each page in both languages, and leaving one out would make them disagree |

**Round 3 (Codex, 2026-12-31), the last one allowed: 3 medium, 1 low.** It found no valid resource that the rules would reject. The three medium ones are gaps in the text of D3, not in the
design; v4 corrects them, and no reviewer has read v4.

| # | Finding | Resolution |
|---|---|---|
| 1 | The `1.0` row said "no mismatch" whatever the data | Accepted: D3 |
| 2 | Size and hash have to be decided apart; whitespace-only in R5 fails its format | Accepted: D3 |
| 3 | HL7 adds a hash mismatch when the hash is not valid base64 | Accepted: a listed exception in D3 |
| 4 | Spanish page of the error reference | Updated too (Roberto, 2026-12-31) |

## 7. Tests, and what they added to the plan

Written on 2026-12-31, before any production code, and red only for what is missing. `pkg/validator/testdata/attachment_base64/cases.jsonl` keeps, next to each input, the messages HL7 7.0.11 gave for it;
the expected values are derived from them, and `abDifferences` in the test lists each difference with its reason. The new runs (positions, profiles, more rows of D3) showed:

- HL7 has a third message, `TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_INVALID`: a negative size, or one that is not an integer. The first is the mismatch of D3. For the second HL7 adds it to the
  format error; here only the format error is given. The hl7diff family of the size has both messages.
- With a `profile` discriminator, the size and hash of the Attachment itself do not count and those below it do, as ADR-007 says. HL7 7.0.11 gives the same.
- Bad padding is a format error, and in conformance it does what `"QQ"` does today in each context. HL7 does not decide the two alike: on the Attachment itself neither counts; below it the
  padding counts and `"QQ"` does not. That is the conformance of primitives, older than this change.
- With two profiles for the type of a value, HL7 gives no error for `"QQ"`; here it is given.
- With two profiles for the type of a value that contains a wrong Attachment, HL7 finds that neither matches and this library that both do: the known loss of ADR-007 (`profileOnly`),
  fixed by `TestAttachmentKnownLossTypeProfileAlternatives`.

## 8. Results (2026-12-31)

- **HL7:** every case gives its result or a listed difference ([hl7-cases.md](evidence/2026-12-31-attachment-base64/hl7-cases.md)).
- **Mutations:** 54 of 54 caught (31 before the code review) ([mutations.md](evidence/2026-12-31-attachment-base64/mutations.md)). One survived at first, the rule applied twice: no case reached an Attachment through two layers.
  `attachment-below-layers` was added for it.
- **Official examples**, all of R4, R4B and R5, before and after with `corpusrun`: one new line in R4 and one in R4B, the hash of `DiagnosticReport-example-pgx`. None in R5.
- **The 45 reported cases:** only the four of #295 and #298 change, each with the expected error.
- **Cost** (`BenchmarkAttachment`, 6 runs each, `benchstat`): no measurable difference without attachments (p = 0.39). With 10 MB of data, size and hash, 519 ms before and 550 ms after (+6 %), with no
  more memory. Apart from JSON parsing, the size of 10 MB takes 2.5 ms with no allocation, and the SHA-1 16 ms with 24 bytes. HL7 7.0.11 took 0.56 s to validate the same resource once, after
  4.2 s of loading; its run is a first, cold one, so the two are not directly comparable.
- **`make check`:** passes, run again after the corrections of round 3. The tests with an empty HOME passed before the code review.
- **`make compare-baseline BASE=15f84184`:** every suite identical but `r4-core-examples`, where one line is added and none removed: the hash of `DiagnosticReport-example-pgx`. The report counts 8993
  lines because it compares by position; the two outputs were compared as sets.

## 9. Code review

**Round 1 (Codex, 2026-12-31): 1 high, 4 medium, 5 low.** Each one was checked by running it.

| # | Severity | Finding | Resolution |
|---|---|---|---|
| 1 | high | With `GODEBUG=fips140=only`, `crypto/sha1` panics | Accepted: a warning, `TYPE_ATTACHMENT_HASH_NOT_CHECKED`, instead of a panic (ADR-009) |
| 2 | medium | An element with a `contentReference` to an Attachment gets neither rule | Not of this change: `Identifier.system` is lost in the same way on main. No definition in the packages of this machine refers to an Attachment or to a primitive. To be proposed as an issue, with 3 |
| 3 | medium | An element with a `contentReference` to a primitive demands an object | As 2: a `boolean` does the same on main |
| 4 | medium | A size beyond int64, as a string, is copied | Accepted, though the JSON already holds that text: it is compared without copying |
| 5 | medium | A size decoded as `int`, `int64` or `json.Number` is not judged | Accepted: the structural and primitive phases admit them |
| 6 | low | Two root profiles compute the SHA-1 twice | Rejected: each profile is a walk of its own, for every rule. It costs 16 ms for each 10 MB |
| 7 | low | The corrected examples of the error reference fail `att-1` | Accepted: `contentType` added, both languages |
| 8 | low | The comparison with HL7 does not notice another error on a valid resource | Accepted: the cases that are valid by the text must have no error |
| 9 | low | A comment this change edits is in Spanish | Accepted |
| 10 | low | `CHANGELOG.md` has no entry | Rejected: release-please writes it (`git log -- CHANGELOG.md`); the notes go in the release |

**Round 2 (Codex, 2026-12-31): 3 medium, 3 low.** Two mutations of its own survived.

| # | Severity | Finding | Resolution |
|---|---|---|---|
| 1 | medium | Two valid cases with profiles give `EXTENSION_INVALID_CONTEXT` and the comparison does not say so | Accepted: the context of the test's extensions was `Element`, and they are used on Patient; now `DomainResource`, and both cases must have no error |
| 2 | medium | `float32` and a `json.Number` beyond float64 are not judged | Accepted: every Go type of number is |
| 3 | medium | In FIPS 140-only mode a hash that has not 20 bytes gets a warning, and it is wrong whatever the data is | Accepted: the mismatch, without the digest, which cannot be computed |
| 4 | low | The same Go map twice in `photo` is reported once | Rejected: no JSON text decodes to that, and the walk tells values by their identity (ADR-007) |
| 5 | low | Tests and benchmark that compute SHA-1 themselves panic in FIPS 140-only mode | Rejected: that mode has its own tests, and no run of the suite uses it |
| 6 | low | §3.1 had the old signature of `SHA1` | Accepted |
| - | mutation | `"+1"` rejected in R5; the code of the warning | Accepted: both are asserted now |

**Round 3 (Codex, 2026-12-31): 1 medium, 2 low.** Not converged; Roberto approved correcting them without a fourth round.

| # | Severity | Finding | Resolution |
|---|---|---|---|
| 1 | medium | A `json.Number` with a fraction or an exponent is judged through `float64`, which may round it to another integer or to infinity | Accepted: it is read exactly, digit by digit |
| 2 | low | An infinite Go float is a mismatch | Accepted: it is no JSON number, so it is not judged |
| 3 | low | The error reference does not say that the warning is only for hashes of 20 bytes | Accepted, in both languages |
