# White space in a code (#325)

Increment of the HARM front. Status: **v4, after three adversarial rounds (§8); approved on 2027-01-01.** Base: `8388dc5d` (#323).

## 1. Problem
A `code` may have single spaces inside and no other white space. A tab, LF, CR or form feed inside one passes in R4 and R4B. U+000B and the white space beyond ASCII (U+0085, U+00A0, U+2028 and so on) pass in the three versions, inside and at the ends, and even as the whole value.

## 2. Prior review
### 2.1 The standard
| Text | Where | Versions |
|---|---|---|
| "a code is restricted to a string which has at least one character and no leading or trailing whitespace, and where there is no whitespace other than single spaces in the contents" | datatypes.html, code | the three |
| "Primitive types other than string SHALL NOT have leading or trailing whitespace" | datatypes.html, on JSON and Turtle | the three |
| Regex `[^\s]+(\s[^\s]+)*` in R4 and R4B; `[^\s]+( [^\s]+)*` in R5 | StructureDefinition/code | |
| "The regexes … are informative, not normative"; the string regex "might or might not allow Unicode whitespace to some degree depending on Unicode support in the regex engine being used" | datatypes.html, Issues with the specified regexes | the three |

**"Whitespace" is not defined.** The last sentence uses "Unicode whitespace", so characters beyond ASCII are white space in that page too. We take the Unicode property `White_Space` (25 characters). That is our reading, and it goes in the ADR.

### 2.2 HL7 7.0.11 (run, 180 probes in each version, `hl7-*.json`, `-tx n/a`)
Error "The code '…' is not valid (whitespace rules)", the same in the three versions, for each of the 25 characters before and after the text, for the 24 that are not U+0020 inside it, and for two spaces together. U+001C to U+001F get the warning about control characters. U+200B, U+FEFF and U+007F get nothing. On master (read) its list, `Utilities.isWhitespace`, has the same 25 characters as Go's `unicode.IsSpace` (listed by running it).
**Difference:** for a value that is only white space, HL7 gives no error but an information ("This value contains only whitespace"), except for the three no-break spaces and U+0085, which get the error. The text of §2.1 prohibits all of them, so here it is an error; for the ASCII ones it already is today.

### 2.3 This library
`validateStringFormat` (`pkg/primitive/primitive.go:638`) asks three things of a text, and gives one error, `TYPE_INVALID_FORMAT`, if any fails: the regex, `temporalKind` and `paddingKind`. The last two hold what a regex does not check. For `code` there is only the regex, and in RE2 `\s` is tab, LF, FF, CR and space.

### 2.4 Published data
`scan.py`, 334,313 JSON files of the installed packages, by the name of the element (`purpose` and `name`, which are not codes in those resources, left out): 88 values. Nearly all are four codes of the CodeSystem `v2-0550` with a U+00A0 (badly encoded), repeated in `hl7.fhir.r4.core` 4.0.1, its examples and each edition of `hl7.terminology`. The others: eight codes of `hl7.fhir.us.dental-data-exchange` that end in U+00A0, one code of `us.nlm.vsac` that ends in a space (two editions; an error today), and two stored outcomes that put a text in a `valueCode`. No code has a tab, LF, CR or form feed inside. HL7 gives an error for U+00A0 too. The full list goes in the evidence, with the path of each, before coding.

## 3. Design
1. One more check of a text whose format is right (regex, dates, padding), beside those of characters and length. In a `code`: at least one character; every white space character is U+0020, with a character that is not white space on each side. The same error, ID, message and path as today (`TYPE_INVALID_FORMAT`), once per value. The empty string is refused by the published regex already; the rule states it too, so that a derived type with no regex does not lose it.
2. **Which types:** a type whose ancestry has the primitive type `code` (`kind` `primitive-type` and `type` `code`), itself included. The name alone could be that of a logical model. The FHIR type that the value element declares, which `paddingKind` reads, does not serve: R4 declares `string` for `code.value`, and R4B and R5 `code`.
3. **Nothing is cached.** `formatOfType` is remembered by the leaf definition, and a base can be loaded, or replaced, later. So the answer does not go in `typeFormat`: the text is looked at first, in one pass, and only one that a code could not have asks for the ancestry, as the control characters do. A clean text never does.
4. **No erratum for the regex of R4 and R4B:** the rule is stricter than both published regexes, and the regex stays as published, also in `FormatRegex`. A stricter regex of a derived type is still applied.
5. A `code` with such a character has the format error and no longer the warning of #323, which is given only when the format is right. U+001C to U+001F are not white space: they keep that warning. U+200B, U+FEFF and U+007F get nothing.
6. What other phases say of the same value (a required binding, for example) does not change: they receive the text as written.
7. **The length is still judged when this check fails:** it is another rule, and today its error is given for such a value. Both errors come out, in `Validate` and in `ValidateSinglePrimitive`. A value that fails the regex keeps only its format error, as today. The warning about control characters is not given beside this error: it would name the same character again.
8. **ADR-013:** the name `code` and the meaning of white space come from prose.

**Not reached, known and older than this plan:** the extensions of a primitive (`_birthDate.extension[0].valueCode`): #199, next in the order, which takes every check of a value there, this one included; its tests get a `valueCode` with U+00A0. And a primitive element defined by a `contentReference`: no value of it is checked today, whatever its type, and no published definition has one (issue to propose, already listed).

**Out of scope, issues to propose:** white space in `uri`, `url` and `canonical` beyond what RE2's `\s` has (U+000B, U+0085, U+00A0, U+2028): accepted here in the three versions; HL7 gives an error in most of them. Leading or trailing white space in a `markdown`, which the second sentence of §2.1 would prohibit if markdown is not a "string" there: not clear, to be read apart.

## 4. Tests first (R4, R4B, R5; exact issues: severity, ID, path, count)
- Each of the 25 characters inside, before, after and alone; two spaces together; the empty string. Valid: one and several single spaces. Controls: U+200B, U+FEFF, U+007F (nothing), U+001C to U+001F (the warning of #323). U+001C and U+00A0 together: one format error and no warning.
- Places: `valueCode`, an item of an array, `Coding.code`, contained, a Bundle entry, `gender` with a white space (the format error, and what the binding says today, unchanged). Only `_code`, with no value: nothing. A value coerced from a number: as today.
- A slice chosen by a binding, whose code has U+00A0: the same slice as today.
- `ValidateSinglePrimitive`: issues and returned value. A code of 1,048,576 letters and a U+00A0: both errors, each once, at the same path, by the two entry points.
- Ancestry: a type derived from `code`, with no regex, with a laxer one and with a stricter one; the same type used before its base is loaded, and after the base is replaced, in both directions; a pinned base of another release; a cycle; a logical model called `code`, which is not judged. `string`, `markdown`, `id` and `uri` are not judged.
- The tests of #323 marked as the known false acceptance of `code` change, each with its reason.
- HL7: by probe and version at the value's path, with the declared differences, as `compare.py` of #323. The 180 probes are those of §2.2; the declared differences include the values of only white space.

**Mutations:** only ASCII; only tab; U+000B left out; U+001C taken as white space; two spaces accepted; the start, or the end, not checked; the value alone, or empty, accepted; applied to `string`; derived types skipped; the name without the kind; the answer cached; the regex no longer applied; the length no longer judged; the control character warning beside the error; only in R4.

## 5. Exit criterion
- Tests and mutations; `make check`.
- Before coding, a list by file, element and value of the published codes that change, made with the type that the definitions give to each element and not with its name (`scan.py` goes by name and does not see items of arrays). That list is then cut to the input of each runner, `compare-baseline` and fhir-test-cases, and the issues added and removed, by release, path, ID and count, must be exactly those: the `v2-0550` files are expected. `compare-baseline` ends in failure when there is a difference, and its report shows only the first 20 positions of each group: so the complete outputs (`same-base.jsonl`, `same-head.jsonl`) are compared as multisets by group and file, and every issue added or removed is matched with the list.
- The evidence of #323 belongs to its commit and is not touched: its `compare.py` expects HL7's white space error that we did not give. This increment has its own.
- Time and allocations, before and after: a Patient, a Bundle of 16,000 entries, a CodeSystem of many concepts, a long text with no irregular white space, which pays one more pass, and one with line feeds, which also asks for the ancestry. No new allocation, and no more than 2% of time in the first three. The examples of R4 timed against HL7 7.0.11, as NUCLEO §10 asks.
- ADR, error reference in English and Spanish.

## 6. Question for Roberto
**White space by Unicode, or only the ASCII characters?** *Recommended: Unicode.* The page itself speaks of Unicode white space, and HL7 uses the same 25 characters.

## 7. Not verified
HAPI and Firely.

## 8. Adversarial reviews
**Round 1** (Codex), all accepted: 1 (high) the answer cached with the leaf definition would go stale (§3.3), and the name alone can be that of another definition (§3.2); 2 empty and absent values, and derived types with their own regex (§3.1, §3.4, §4); 3 the issues of the other phases and the mixed cases (§3.5, §3.6, §4); 4 a list by definition in place of an estimate (§5); 5 probes of every character (§4).

**Round 2** (Codex): 1 (high) values that no check reaches: the facts are right, and both are older gaps of every check, one of them #199; **accepted as a stated limit** (§3), not as work of this plan. 2 (medium) the format error hides the length error: the fact is right and **the change is rejected**: it is the same for every format rule today (`primitive.go:509-512`), the value has an error before and after, and a special case for one type would be the only one. Now stated (§3.7). 3 (medium) executable exit criterion: accepted (§5).

**Round 3, the last** (Codex), not converged, both accepted: 1 (medium) the rejection of round 2 does not hold: nothing needs the length error to disappear (§3.1, §3.7). 2 (medium) the baseline report is cut and compares by position (§5).
