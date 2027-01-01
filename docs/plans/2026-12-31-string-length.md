# Maximum length of a string (#304)

Increment 3 of the HARM front (`2026-12-31-harm-triage.md`). Roberto agreed with the recommendations of the last section's questions on 2026-12-31. Status: **v4, approved by Roberto on 2026-12-31 with the resolutions of round 3 and without a fourth round (§8).** Written on `15f84184` (v2.5.2); implemented on `f3d58f1d` (v2.5.3).

## 1. Problem

`string.value` declares `maxLength` 1048576 in R4, R4B and R5, and nothing in this library reads `ElementDefinition.maxLength` (searched in the Go code at
`15f84184`). A string of any length passes, not only an `Element.id`: names, extension values, `item.text`, in any resource.

The error reference documents `TYPE_STRING_TOO_LONG` as a **warning**, in English and Spanish. That ID does not exist in the code and nothing reports it.

## 2. Prior review

### 2.1 The standard

| Text | Where | Versions |
|---|---|---|
| "Note that strings SHALL NOT exceed 1MB (1024*1024 characters) in size" | datatypes.html, string | R4, R4B |
| "Note that strings SHALL NOT exceed 1,048,576 (1024*1024) characters in size. Because UTF-8 characters can be expressed with more than one byte, the string size may be more than 1MB" | datatypes.html, string | R5 |
| "A sequence of Unicode characters" | datatypes.html, string | R4, R4B, R5 |
| "Markdown is a string, and subject to the same rules (e.g. length limit)"; R5 adds "valid characters" | datatypes.html, markdown | R4, R4B, R5 |
| "The regex does not enforce the length limit" | datatypes.html, markdown | R4, R4B, R5 |
| "a code is restricted to a string which has at least one character and no leading or trailing whitespace…" | datatypes.html, code | R4, R4B, R5 |
| "There is no specified upper limit to the size of a binary" | datatypes.html, base64Binary | R4, R4B, R5 |
| "Indicates the maximum length in characters that is permitted to be present in conformant instances…" | `ElementDefinition.maxLength`, definition | R4, R4B, R5 |
| "Receivers are not required to reject instances that exceed the maximum length" | `ElementDefinition.maxLength`, comment | R4, R4B, R5 |
| "If the definition is a specialization, then it adds […] and the snapshot includes the inherited elements **and rules**" | `StructureDefinition.derivation`, comment | R5; R4 and R4B say only "the inherited elements" |

- **The unit is characters.** No sentence says whether that is a code point or a UTF-16 unit. Bytes are excluded, by R5's sentence and by "1024*1024 characters".
- `string.value` is the only element of the three core packages that declares `maxLength`. `markdown`, `code` and `id` derive from `string`, and the `base.path` of
  their value element is `string.value`, but their published snapshots do not repeat the limit. `uri` (with `url`, `canonical`, `oid`, `uuid`), `base64Binary` and
  `xhtml` do not derive from `string`: no sentence limits them.
- `structuredefinition-fhir-type` cannot decide this: R4 declares `string` on the value of `url`, `canonical`, `oid`, `uuid` and `xhtml`.
- **The type of an element's id** depends on the version and the place, by what the definitions declare:

| | R4 | R4B | R5 |
|---|---|---|---|
| Backbone elements (`Location.position.id`) | string | string | string |
| Data types (`HumanName.id`, `Extension.id`) | string | id | id |
| `Resource.id` | string (corrected to id here, ADR-004) | id | id |

  The definition text is the same in all: "This may be any string value that does not contain spaces". It contradicts the type `id` of R4B and R5 (§3.2).

### 2.2 HL7 validator, 7.0.11 (run, and its `InstanceValidator.java` read)

48 probes per version: [probes.md](evidence/2026-12-31-string-length/probes.md).

- An error, code `invalid`, `Type_Specific_Checks_DT_String_Length`, at the value, one for each. The limit is a constant in the code (line 3426).
- **Only for the type `string`.** `markdown` and `code` over the limit get nothing. `uri`, `url`, `canonical`, `oid`, `base64Binary` and `xhtml` get nothing about length either.
- It counts UTF-16 units, though the message says bytes: 1048576 `ñ` pass, 524289 emoji fail.
- All positions: backbone id, array, contained, Bundle entry, contentReference, nested extension, Parameters, the id and the extensions of a primitive (`_birthDate`).
- An `id` over the limit gets only the format error, and `Resource.id` its own `Resource_RES_ID_Malformed_Length`.
- A `maxLength` in a profile gives another message, `Type_Specific_Checks_DT_Primitive_Length`. A profile that declares a larger one does not loosen the limit of the type.

### 2.3 gofhir/server (frozen)

It validates with this library (v2.1.0 in its `go.mod`) and has no check of its own. Nothing to take.

### 2.4 Published data

Over the package cache of this machine (323,659 resources, the official examples of the three versions included), 77 values exceed 1048576 characters: 67 are
`text.div` and 10 are base64 data. **No value of any other element reaches 200,000.** The rule gives no new error on them; applied to `xhtml` or `base64Binary` it would give 77.

Profiles that declare `maxLength` on an element do exist: au-base 6.0.0 (13 identifier profiles), four KBV packages and logical models of SDC. ch-core, IPS, CL core and others
only carry `string.value`'s own limit unfolded in their snapshots. See [published/](evidence/2026-12-31-string-length/published.md).

### 2.5 The paused increment on value limits

`2026-11-17-element-value-limits.md` (commit `a84bb8b0`, not merged) already plans `maxLength`, `minValue[x]` and `maxValue[x]` **on the elements of a profile**. It
leaves `<type>.value` of the base types out, which is exactly this issue. It was paused until the walk descended through every definition that governs a value; that is
in `main` since `999576ea` (#223). Two of Roberto's decisions of 2026-11-18 apply here: **D1**, `maxLength` binds every primitive; **D2**, code points are counted.

## 3. Decision

**D1. The limit of a primitive type is part of what its definition asks of its text**, read from `<type>.value`. It belongs to `pkg/primitive`, next to the regex, and reaches the values whose text that phase checks today: every primitive but `boolean`, whose two values no length can restrict in practice. No number and no type name in the code.

**D2. A type inherits the limit of the primitive types it derives from**, through `baseDefinition`, and the smallest one counts. `markdown`, `code` and `id` get the one of
`string`; the types that do not derive from it get none. The text says so for markdown and for code. A derived type can only tighten it.

**D3. Characters are code points** (Roberto's D2 of 2026-11-18). It never rejects a text that has at most 1048576 characters under either reading. No release says "code point" for the limit: it is this project's reading of "characters" and "a sequence of Unicode characters". Combining marks and whitespace count, also at the end; nothing is normalized or trimmed.

**D4. An error**, because of "SHALL NOT exceed", with HL7's code, `invalid`: `TYPE_STRING_TOO_LONG`, "String length {count} exceeds maximum {max}". It is the documented ID and text; its documented severity was wrong.
The comment "receivers are not required to reject" is about what a receiver does, not about the instance being conformant.

**D5. One error per value, and the format goes first.** The length is judged only if the format passes, so no message of today changes.

| Case (N = 1048576) | Result | HL7 |
|---|---|---|
| `string` of N-1 or N characters, ASCII or not | valid | same, except the next row |
| `string` of at most N characters whose UTF-16 units are more than N: N-1 letters and one emoji are enough | **valid** | error: it counts UTF-16 units |
| `string` of N+1 characters | too long | same |
| `markdown` or `code` of N+1 | **too long** | nothing |
| `uri`, `url`, `canonical`, `oid`, `uuid`, `base64Binary`, `xhtml` | no limit | same (`uuid` read in its code, not run) |
| `id` of N+1; `Resource.id` | format error only, as today | same |
| `Element.id` of N+1 | by the type its definition declares: string, too long; id, format error as today | same |
| N+1 in `_birthDate.id` or in an extension of `_birthDate` | **nothing** (§3.2) | error |
| N+1 with a profile that declares a larger `maxLength` | too long | same |
| Text more than N+1 in two elements | one error each | same |
| A JSON number or boolean where a string goes | JSON type error; no length: only a value written as a JSON string has one | not run |

**D6. Cost.** The number of bytes is never less than that of characters: a text of at most N bytes passes with one comparison (0.4 ns against 167 ns of the regex that already runs).
Beyond that, counting takes 0.3 ms per MB of ASCII and 2 ms for 4 MB of emoji, without allocations. The regex over the same text already costs 5 to 10 ms.

### 3.1 Design

- `pkg/registry`: a method on `ElementDefinition` that reads `maxLength` from its raw JSON, as `GetFixed` does. Not a struct field: a malformed `maxLength` in a guide would then make
  the whole definition fail to load. An absent or unreadable value is no limit, and neither is 0, as in HL7 (`InstanceValidator`: `context.getMaxLength() == 0 ||`). The paused increment reuses it.
- **What a type declares by itself** is in its `differential`: the element `<type>.value`. In the three core packages the only one is `string`'s. A generated snapshot copies the limit of the base it had then, so it is read only from a definition that has no differential.
- `pkg/primitive`: after the format passes, the limit is the smallest one declared by the type's definition and the ones it derives from, each found with `ResolveCanonical` on `baseDefinition`, which honors a pinned version. A cycle, or a base that is not loaded, ends the walk: the limits found until there apply.
- **Only a value written as a JSON string is judged.** The text of a number or a boolean is written by this library, not by the instance.
- A definition with no differential is read by its snapshot: what it holds is what the definition says, whatever base it was copied from.
- **Nothing inherited is cached.** The walk runs over the definitions in use at that moment, so one loaded, reloaded or pinned later needs no invalidation. `formatOfType` and its cache do not change. What each definition declares is fixed and may be kept with it.
  The walk is one lookup for each definition from the type to its last base (two or three in R4 and R4B, five or six in R5), and one more that finds no base; its cost is measured, without allocations up to eight definitions, and only if a whole validation shows it is a cache considered, as a new decision.
- `pkg/issue`: the ID and its template. `internal/tools/hl7diff/families.json`: a family with `Type_Specific_Checks_DT_String_Length`, placed before
  the one with `Type_Specific_Checks_DT_*`: the tool takes the first family that matches.
- The error reference, both languages: severity, the types it covers, the unit.
- **ADR-011** for what comes only from prose: a character is a code point; `markdown` and `code` have the limit though their published snapshots do not show it.

### 3.2 Out of scope

- **`maxLength` declared by a profile on an element** (`Patient.name.family`): the paused increment. Its precondition is met.
- **`maxLength` in a profile of the primitive type itself** (`string.value` in a profile of `string` that `type.profile` names, as the fixture `ps-max`): the same increment. A test fixes that loading such a profile does not change the limit of an ordinary `string`.
- **The format of `code` in R4 and R4B admits a tab** and the text does not ("no whitespace other than single spaces"); the regex published there is what this library applies, and R5's rejects it. So N+1 characters with one tab between two words are too long in R4 and R4B, and only a format error in R5.
- **The `id` and extensions of a primitive** (`_birthDate`): the primitive phase does not visit them (#199, #313). The rule reaches them when that is fixed; a test records the gap.
- **`Element.id` in R4B and R5**: `name[0].id = "a_b"` is an error here and in HL7, because the definition says `id`, while its own text admits any string without spaces. Not reported
  anywhere that I found. To be proposed as its own issue.
- An element id with spaces, which that same text excludes: not probed.
- **A base given by a partial version of R5** (`string|5.0`) is not resolved here, for any rule that reads a base: the limit is lost with it. Known gap, to be proposed as its own issue.
- **A `contentReference` straight to a primitive element**: no format is checked there today, so no length either. No published definition has one. It goes in the issue already proposed for that gap.
- Values given as Go types that JSON decoding does not produce (`[]map[string]any`, a named string): `ValidateData` reads decoded JSON (`map[string]any`, `[]any`, `string`, `float64` or `json.Number`, `bool`). Older than this, of every rule.
- The limit on the size of the whole document; the `maxSize` extension; the ranges of the numeric types.

## 4. Tests, written first

The expected verdicts of 2 to 5 come from §2.1 and the HL7 run, never from running this library. Item 1 and the ID, the walk and the cycles are tests of this design.
That 524289 emoji are valid is this project's decision (D3), not a sentence of the standard, and HL7 rejects them.
The type of each `id` is read from the definition of its version, not assumed.

1. `pkg/primitive`, with small definitions made for the test (`maxLength` 3), so the table is cheap: 2, 3 and 4 characters in ASCII, `ñ`, `€`, emoji, combining marks and an escaped surrogate pair;
   a derived type with no limit, with a smaller and with a larger one; a base with another limit loaded before and after the derived type is used and its snapshot generated, both tighter and looser; a base pinned to a version, with another one loaded; a pinned version that is not loaded; a base loaded after the derived type is used, and one
   with only a differential; a type that derives from no limited type but declares `string` as its FHIR type; a cycle of bases; `maxLength` absent, or not an integer.
2. An inventory over the three embedded packages: `string`, `markdown`, `code` and `id` have 1048576, and every other primitive type none.
3. `pkg/validator`, R4, R4B and R5, texts built in memory: N-1, N and N+1 on `Location.position.id` (the case of the report, whose 1.2 MB file is not added), 2-byte and astral texts at the boundary, `markdown` and
   `code`, N-1 letters and one emoji, N letters and a trailing space, N letters and a lone surrogate (its encoding error and also too long, as U+FFFD is one character) and N-1 with an escaped pair (valid), `uri`, base64 and narrative over N with no error, and the positions of §2.2. Exact ID, path, severity and code. The differences with HL7 are listed with their reason.
4. `valueId` and `Resource.id` of N+1 keep only their format error.
5. Metamorphic: the same text written with `\u` escapes gives the same result; reordering keys too.

Every long text is built once per package and shared. Added time and memory are measured; if they exceed 1 s, fewer combinations run at real size, since item 1 covers the logic.

**Varied data:** the official examples of the three versions, before and after: no difference. The 45 cases of the report: only `resource-invalid-eid-2` changes.

**Mutations:** `<` for `<=`; bytes counted; UTF-16 units counted; bases not followed; the largest limit taken; limit read from `structuredefinition-fhir-type` (hits `url` and `xhtml` in R4); length judged before the format;
warning for error; the limit read from the generated snapshot; the pinned version ignored; the walk ended at the first base; the bytes shortcut inverted.

## 5. Exit criterion

- Every probe gives HL7's result in length and format, or a difference listed in §3. HL7's other issues are not compared: a trailing space also gets its warning `Type_Specific_Checks_DT_String_WS`.
- **Done first, as its own commit:** the type that a profile leaves to its base (§8, round 3, finding 1), with its tests in the three versions and its own comparison with the baseline.
- `make check` in green. `make compare-baseline BASE=f3d58f1d` with no difference; the examples of R4B and R5, run apart, also none. `hl7diff` with its family.
- Benchmarks, separately: the walk of a derived type, the count over N, and a whole validation of ordinary resources with many `code` values: no measurable change in the last. One resource with a 1 MB string timed here and in HL7.
- ADR-011 and the error reference in both languages. No new dependency.
- Release notes: new errors, and the documented warning is an error.

## 6. Questions for Roberto

He agreed with the recommendation of each on 2026-12-31.

1. **Do `markdown` and `code` have the limit, though HL7 does not check it?** Recommended: yes. For markdown the text is literal; for code it follows from "restricted to a string". No published value changes.
2. **Code points, as you decided on 2026-11-18?** Recommended: keep it, declared as a difference with HL7. It shows in a text of at most 1048576 characters that has some outside the basic plane and more than 1048576 UTF-16 units.
3. **Code `invalid`, as HL7, or `value`, as the format errors here, or `too-long`?** Recommended: `invalid`, as the Attachment rules follow HL7's code.
4. **Resume the paused increment for the `maxLength` of profiles?** Recommended: yes, as its own increment after this front. That gap affects published guides (au-base, KBV), and this issue does not.
5. **Publish two issues**: the type of `Element.id` in R4B and R5 (here), and `markdown` over the limit (HL7)? Recommended: yes, with your approval of each text.

## 7. Not verified

- The cost of the walk. `uuid` and coerced values over the limit in HL7.
- The benchmarks of D6 are of the isolated check, not of the library.
- The published data are the packages installed on this machine, not all the guides that exist.

## 8. Adversarial review

**Round 1 (Codex, 2026-12-31): 5 medium, 1 low.** It found no valid resource that the rule rejects under the reading of D3.

| # | Finding | Resolution |
|---|---|---|
| 1 (medium) | A profile of `string` with its own `maxLength` is a second gap | Accepted: §3.2 and a test |
| 2 (medium) | One emoji is enough to differ from HL7 | Accepted: the threshold in §3 and §6 was wrong |
| 3 (medium) | Go types other than decoded JSON; lone surrogates and escaped pairs | Accepted: §3.2 and test 3 |
| 4 (medium) | A tab in `code` depends on the version; the type of `id` too; trailing whitespace counts | Accepted: §3.2, D3 and tests. `Location.position.id = "a b"` was already in §3.2 |
| 5 (medium) | Mark which expectations are of the standard and which of the design | Accepted: §4 |
| 6 (low) | Measure the lookup, the count and the whole validation apart | Accepted: §5 |

**Round 2 (Codex, 2026-12-31): 8 medium.**

| # | Finding | Resolution |
|---|---|---|
| 1, 2, 3 | The cache can keep the limit of a base that was reloaded, pinned, or not loaded yet; a generated snapshot copies it | Accepted by removing the cause: what each type declares is read from its differential and nothing inherited is cached (§3.1, test 1) |
| 4 | A `contentReference` to a primitive is not checked | Accepted: declared in §3.2 |
| 5 | `boolean` does not go through the check of the text | Accepted: D1 says it |
| 6 | Only a tab inside the code reaches the length | Accepted: §3.2 |
| 7 | The 524289 emoji are valid by D3, not by the standard | Accepted: §4 |
| 8 | HL7 gives another warning for a trailing space | Accepted: §5 |

**Round 3 (Codex, 2026-12-31): 1 high, 3 medium. Not converged; Roberto approved these resolutions, without a fourth round.** It measured the walk apart in R4: 39 ns for `string`, 68 ns for `code`, no allocations.

| # | Finding | Resolution |
|---|---|---|
| 1 (high) | A profile that repeats an element as `System.String` without its FHIR type: the primitive phase takes it as `string` (`FHIRTypeOf`), when the base says `uri` or `id` | Accepted: read the type with `Registry.ResolveTypeCode`, as other phases do. Older than this (the format of such an `id` is not checked today), so it is the first commit, with its own tests in the three versions and its own comparison with the baseline |
| 2 (medium) | A definition with only a snapshot may carry a limit copied from a base that changed later | Accepted as text: with no differential, the snapshot is what the definition says, and its limit holds |
| 3 (medium) | `string|5.0`, a partial version of R5, is not resolved, and the limit is lost | Declared in §3.2: it is the known gap of partial versions, of every rule that reads a base |
| 4 (medium) | A JSON number is checked over a text this library writes (`1.2` as `1.200000`) | Accepted: the limit is judged only over values written as JSON strings; numbers and booleans have none. No published type of number declares one |

## 9. Results (2027-01-01)

- **Varied data, before (`f3d58f1d`) and after:** the 45 cases of the report change only in `resource-invalid-eid-2` (`String length 1257306 exceeds maximum 1048576`). The official examples give the same lines: 2842 files of R4B and 2824 of R5. `make compare-baseline BASE=f3d58f1d`: identical. It was run once for the two commits: a difference of the first would remain in the sum, as the second only adds the new issue.
- **`make check`, by parts,** because the packages do not fit in Go's limit of 10 minutes when the machine is loaded: lint without findings, and every package with `-race -short`. One failure, `TestDiscriminatorCyclesStayBounded`, which limits a time to 10 s and took 12 s with a load above 100. Run alone it takes 2 to 7 s, with and without the change, with 0.3 % more instructions (333 against 332 billion).
- **Mutations:** 33, of which the tests detect 31. The other two, in `typeOf`, change no result: they remove conditions that only avoid asking `ResolveTypeCode` what is already known.
- **HL7** was asked to apply the limit to `markdown` too (hapifhir/org.hl7.fhir.core#3021); its maintainer answered that the fix is right (hapifhir/org.hl7.fhir.core#3022).

**Code review, round 1 (Codex): 1 high, 4 medium, 4 low.**

| # | Finding | Resolution |
|---|---|---|
| 1 (high) | Definitions loaded between two lookups of one walk can mix two generations | Rejected: every rule reads definitions with separate lookups (`Registry.inBaseChain`, `formatOfType`), so no validation that overlaps a load is atomic. Not of this change |
| 2, 3 (medium) | A base, or a primitive type, loaded without a snapshot gives no inherited type and no format until one is generated | Older than this change: `inBaseChain` and `valueformat.Element` read only snapshots. To be proposed as its own issue |
| 4 (medium) | `maxLength` 0 should forbid every text | Rejected: HL7 takes it as no limit, and no primitive value is empty. Written in the ADR |
| 5 (medium) | The test of the backbone `id` never checked it: the fixture had `base.max` 1 | Accepted: fixture corrected, and a mutation shows it |
| 6 (low) | No test of `fixed[x]` and `pattern[x]` beside `maxLength` | Accepted: `TestMaxLengthBesideFixedAndPattern` |
| 7, 8 (low) | The number of lookups, and what `TestStringLength` runs in R4B and R5 | Accepted: text corrected |
| 9 (low) | No release notes | They go in the release pull request |

**Round 2 (Codex): converged.** Nothing of medium severity or higher; one low, the lookup that finds no base, corrected in §3.1.
