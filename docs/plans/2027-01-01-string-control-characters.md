# Control characters in a string (#323)

Increment of the HARM front. Status: **v4, approved by Roberto on 2027-01-01** after 3 adversarial rounds (§6). Base: `dc5ef0b1` (#324).

## 1. Problem
In R4 and R4B a form feed in a `string` or `markdown` is an error (`TYPE_INVALID_FORMAT`): for `string` no rule supports it. No other control character is reported, in any version, not even in `markdown`, where R4 and R4B prohibit them.

## 2. Prior review
### 2.1 The standard
| Text | Where | Versions |
|---|---|---|
| "Strings SHOULD not contain Unicode character points below 32, except for u0009 (horizontal tab), u0010 (carriage return) and u0013 (line feed)" | datatypes.html, string | R4, R4B; R5 the same with u000D and u000A |
| "Markdown content SHALL NOT contain Unicode character points below 32, except for…" the same three | datatypes.html, markdown | R4, R4B |
| "Markdown is a string, and subject to the same rules (e.g. length limit, valid characters)" | datatypes.html, markdown | R5; R4 and R4B without "valid characters" |
| "a code is restricted to a string which…" | datatypes.html, code | the three |
| "The regexes are provided to assist with tooling, but are informative, not normative"; "The regexes `[\r\n\t\u0020-\uFFFF]*` are better expressions of the constraints on string" | datatypes.html, Issues with the specified regexes | the three |

- R4's "u0010" and "u0013" are decimal numbers written as code points; the names in parentheses, and R5, say CR and LF. That the names and not the numbers are meant is our reading.
- The published definitions have the regex `[ \r\n\t\S]+` in R4 and R4B, `^[\s\S]+$` in R5, for both types. The page of R4 and R4B prints another one for markdown, `\s*(\S|\s)*`, which accepts a form feed.

### 2.2 HL7 7.0.11 (run, 61 probes in each version, `hl7-*.json`)
A warning, code `invalid`, `UNICODE_XML_BAD_CHARS`, for each value of any primitive type with such a character, markdown included, naming all of them. It is the same in the three versions. Its JSON reader rejects the short escapes `\f` and `\b`, so the probes write `\u000c` and `\u0008`. A string that is only a form feed gets an information about white space and no warning.

### 2.3 This library
`regexErrata` (`pkg/registry/errata.go`) already corrects a published regex from a later official publication. `maxLengthOf` walks the types that derive from `string`. In RE2 `\s` has no U+000B, so only the form feed fails the R4 regex.

### 2.4 Published data
`scan.py`, 334,313 JSON files of the installed packages: 8 values, all U+0019 (a badly encoded apostrophe) in `ValueSet.description`, a markdown, of four ValueSets of `us.cdc.phinvads` 0.7.0 and 0.12.0. Each would be an error, and the standard supports it.

## 3. Design
1. **Two regex errata for R4 and two for R4B**, `string.value` and `markdown.value`: `[ \r\n\t\S]+` becomes `^[\s\S]+$`, source `hl7.fhir.r5.core#5.0.0`. Nothing else changes: an empty string still fails. Both snapshots of markdown have `base.path` `string.value`, so the erratum of string reaches them; its differential has no base path and needs its own. `code` and `id` have that base path too, and are kept by the exact published text.
2. **One check** beside `validateLength`, on a value whose format is right and that was not coerced: a character below U+0020 other than tab, LF and CR. It applies to `string` and every type that derives from it by `baseDefinition` (`markdown`, `code`, `id`); `uri`, `base64Binary` and `xhtml` do not derive from it.
3. **Severity.** The rule is that of the **nearest definition of `markdown` in the type's ancestry** (itself included), by the release that definition was written for, not by that of the derived type nor of the validation: if it states no `fhirVersion`, the version it was loaded for, which the errata already keep (`errataVersion`, read through a new method of the registry). With neither, no rule is known to prohibit it: a warning. R4 or R4B, `4.0.0` included: **error**, `TYPE_MARKDOWN_CONTROL_CHARACTER`. Any other type, and a markdown of R5 or later: **warning**, `TYPE_STRING_CONTROL_CHARACTER`. Both code `invalid`, at the value, once per value, naming each different character in order ("U+0001, U+000C"). With `StrictMode` the warning is an error, as every warning.
4. The value is also checked for length; both issues can be given, in `ValidateSinglePrimitive` too, which today stops at the first and must evaluate both. It returns false only if **it** added an error: not for a warning, nor for an error that the result already had. Order: characters, then length.
   The characters are named in ascending order, each once. The type's ancestry is resolved as `maxLengthOf` does, with its protection from cycles and **nothing cached**, and only for a value that has such a character.
5. **ADR-012:** the names `string` and `markdown`, the range and the severities come from prose.

**Out of scope, issues to propose:** white space in a `code` other than single spaces: **a known false acceptance**, #325, the next increment (R4 and R4B accept tab, LF, FF and CR by their regex; the three accept U+000B, by RE2; HL7 gives an error); such characters in `uri` and in `xhtml` (not well-formed XML); U+000B in a `uri` (RE2's `\s`). The extensions of a primitive come with #199.

## 4. Tests first (R4, R4B, R5; expected from §2.1)
- Each of the 32 characters below U+0020, with U+0020, U+007F, U+0085 and U+2028 as controls, in `string`, `markdown`, `code`, `id`: 29 characters reported in string and markdown, with the severity of §3.3. In `id`, only the format error. In `code`, the tests say by version what the regex lets through: `a\u000cb` gets the warning in R4 and R4B and the format error in R5; `a\u000bb` the warning in the three. They are marked as the known false acceptance of §3, not as conformance.
- Two characters in one value: one issue, both named; only a form feed; an item of an array; contained; extension `valueString`, `valueMarkdown`; `Annotation.text`; `HumanName.id` with U+0001 (one warning in R4, where it is a string; one format error in R4B and R5), `Resource.id` and `ElementDefinition.id`, whose types are corrected; a wrong JSON type; over the length too; the empty string still an error.
- Errata: the regex of string and markdown in the differential and in the snapshot, parsed and raw, each asserted; a snapshot generated from them; a stricter regex is not touched. A derived type whose own path is `custom.value` and that matches only by `base.path` is corrected, parsed and raw.
- Ancestry: a type derived from `markdown` (a specialization), already used **with an offending value** (a clean one does not read the ancestry), whose base is then replaced; an R5 type derived from R4's markdown (error) and the reverse (warning); a markdown of 4.0.0; one without `fhirVersion`, in a validator of each version, and **loaded under R4 in a registry that then changes to R5** (still an error); one with no version at all (a warning); a pinned base; a cycle; concurrent validation with `-race`. Apart, a `type.profile` of markdown, which is a constraint.
- Strict mode: valid becomes invalid. `ValidateSinglePrimitive`: the returned value and the exact issues for a warning only, the same with an unrelated error already in the result (true), a markdown error, and **an R4 markdown** too long and with a control character: both issues, in order, and false, also through `Validate`. `U+000C U+0001 U+000C` gives one issue, "U+0001, U+000C".
- HL7: `hl7diff` drops warnings before it compares, so a family is not enough. A script compares the saved outcomes with this library by probe, path, severity, ID and count, warnings included, against a list of declared differences, and fails on any other: error for markdown in R4 and R4B, nothing for `uri` and `xhtml`, a warning for only a form feed; HL7's extra warning beside a format error (`code` with a form feed in R5, `HumanName.id` in R4B and R5); HL7's white space error for `code` in the three; HL7's warning in the extensions of a primitive, until #199. Each by version and place.

**Mutations:** tab, LF or CR reported; limit 31 or 33; only the form feed; markdown as warning in R4; as error in R5; markdown's check also in string; derived types skipped; `uri` judged; only the first character named; one issue per character; coerced values judged; one erratum missing; the errata applied to `code`; the erratum of markdown's differential missing; the second check skipped after the first fails; order of appearance; a repeated character named twice; the ancestry cached; the release of the derived type, or of the validation, instead of markdown's; `base.path` ignored by the errata; the return value taken from the whole result.

## 5. Exit criterion
Tests and mutations above; `make check`; `compare-baseline`: exactly the values of `scan.txt` whose package is in `corpus.json`, written before coding, and none other; the 270 HARM cases unchanged; time and allocations of a Patient and of a large Bundle; ADR, error reference (English and Spanish), release notes.

## 6. Adversarial reviews
**Round 1** (Codex), all accepted: 1 `code` and white space (§3, §4); 2 the markdown erratum could be deleted unseen (§3.1, §4); 3 `Element.id` by position; 4 ancestry, not only the leaf; 5 `ValidateSinglePrimitive` stopped at the first issue; 6 the population of the baseline.

**Round 2** (Codex): 2 release of a markdown in a mixed ancestry, 3 `base.path` unproved, 4 the returned value, 5 the list of differences with HL7: **accepted.** 1 (high), a definition that is not FHIR's with the path `string.value` and the same regex would be corrected too: the fact is right and **the change is rejected.** Every erratum is chosen by release, path and the exact published text (`errata.go`); the definition would need to be called `string` and copy the regex letter by letter, and the effect is that a form feed gets a warning and not an error. The promise of §4 that said otherwise is removed.

**Round 3** (Codex), all accepted: 1 the erratum also reaches a type that matches by `base.path` alone, whatever its name: that is wanted, since such an element inherits `string.value` and repeats its regex letter by letter (this corrects the reason given in round 2, whose decision stays); 2 `hl7diff` drops warnings; 3 the version of a definition without one, after the registry changes; 4 the release of the combined case.
**Not verified:** HL7's master; HAPI and Firely.

## 7. Code review
**Round 1** (Codex, which could not run Go). Accepted and fixed: 4 `compare.py` accepted another resource, another message and other characters; 5 no test had two markdowns in one ancestry; 6 a comment named a caller that does not exist. True and older than this change: 1 a `contentReference` straight to a primitive is not checked, and 2 nor is the `id` of a primitive, both in the plan of #199; 3 a definition without version, loaded before the registry has one, gets the errata when its snapshot is generated and not in its differential: its own issue, for every erratum.

**Round 2** (Codex): nothing of medium or higher severity in the Go change. Two more ways to deceive `compare.py`, accepted and fixed: the characters are now those of the value at the path of the issue, and a message that is not recognized never equals a known one.

**Round 3** (Codex): nothing of medium or higher severity. The review converged.

**Checked besides the tests:** of the 26,453 JSON files of `FHIR/fhir-test-cases`, the five with such a character change, as designed; the eight values of §2.4 give the error in R4 and R4B and the warning in R5; memory and allocations of a Patient and of a Bundle of 16,000 entries do not change. `make check` passes and `make compare-baseline` against `dc5ef0b1` is identical.
