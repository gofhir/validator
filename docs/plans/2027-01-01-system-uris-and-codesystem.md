# System URIs, canonical identity (#303), supplements and property types (#302)

Increment of the HARM front (`2026-12-31-harm-triage.md`). Status: **v4 approved; increment A implemented** (2027-01-01, [ADR-015](../adr/ADR-015-absolute-system-uris.md)); B and C pending. Base of the plan: `f3d58f1d` (v2.5.3); of A: `fa530592`. Evidence of A: [evidence/2027-01-01-system-uris-and-codesystem/](evidence/2027-01-01-system-uris-and-codesystem/).

**Three increments**, one PR each. **A goes first** (it adds the hook that C uses); B and C do not depend on each other:
1. **A, #303:** `include.system` and the `url` of a canonical resource are absolute.
2. **B, #303:** a `urn:uuid:` or `urn:oid:` is well formed, in every `uri`. Its reach is every resource. **It waits for #199**: today no format is checked in the extensions of a primitive. B does not solve it.
3. **C, #302:** the CodeSystem rules.

Each finding belongs to one increment, by its ID, and no rule of one changes another's. So the expected set of a PR is the filter of the hand-written findings by what is merged.

## 1. Problem
On 2.5.3 the six reported files still get no error, in R4, R4B and R5. HL7 7.0.11 (`-tx n/a`), the same errors in the three versions:

| File | HL7 errors | Closed by |
|---|---|---|
| `vs-canonical-bad-2` | `include.system` `#c1` | A |
| `vs-canonical-bad` | `include.system` `#c1`; `url` `ValueSet/vs-canonical-bad`; contained `url` `c1` | A |
| `vs-canonical-urn` | `include.system` `#f3b2…` (its two UUIDs are right) | A |
| `vs-canonical-urn-bad` | `include.system`; two UUIDs of 35 characters | A, B |
| `supplement-cs` | `supplements` with content `complete` | C |
| `cs-bad-props` | 7: two types, code and URI repeated, a code of another property, two values of the wrong type | C, 3 of 7 (§3.3) |

HL7's stored outcome of `supplement-cs` has one more error, a code that is not in LOINC: it needs a terminology server.

## 2. Prior review

### 2.1 The standard
| Text | Where | Versions |
|---|---|---|
| "An absolute URI which is the code system from which the selected codes come from." | `ValueSet.compose.include.system`, definition | R4, R4B, R5 |
| "An absolute URI which is the code system in which the code for this item in the expansion is defined." | `ValueSet.expansion.contains.system` | the three |
| "An absolute URI that is used to identify this value set when it is referenced…" | `ValueSet.url`, and the same for the other canonical resources but `MessageDefinition`: its `url` maps to `Definition.url` (workflow), "An absolute URL that…" in R4 and R4B, "An absolute URI that…" in R5 | the three |
| "An absolute URI that is used to identify this contract when it is referenced…; also called its canonical identifier" | `Contract.url`, requirements | the three |
| "An absolute URI that is used to identify this Composition when it is referenced…; also called its canonical identifier" | `Composition.url`, definition | R5, the only one that has it |
| "Canonical identifier for this study resource, represented as a globally unique URI." | `ResearchStudy.url`, definition | R5, the only one that has it |
| "This is an absolute URI that is a reference to ValueSet.url." | `ValueSet.compose.include.valueSet`, definition | the three |
| "canonical URLs are never relative - they are either absolute URIs, or fragment identifiers" | datatypes.html, canonical | **R5 only** |
| "URIs can be absolute or relative" | datatypes.html, uri | the three |
| "UUIDs in URIs SHALL also be represented in lowercase"; "URIs must be valid" | datatypes.html, id and uri | the three |
| `urn:uuid:[0-9a-f]{8}-…`, `urn:oid:[0-2](\.(0\|[1-9][0-9]*))+` | regex in the StructureDefinitions `uuid` and `oid` | the three |
| "The CodeSystem.supplements element SHALL have a value" when content is supplement | codesystem.html, Code System Supplements | the three; an invariant (`csd-4`) only in R5 |
| "The canonical URL of the code system that this code system supplement is adding designations and properties to." | `CodeSystem.supplements`, definition | the three |
| complete: "All the concepts defined by the code system are included"; supplement: "The resource doesn't define any new concepts; it just provides additional designations and properties to another code system." | codesystem-content-mode | the three |
| "Property type is boolean" (`inactive`, `notSelectable`), "Property type is dateTime" (`deprecated`), "The property type will be 'code'" (`parent`, `child`) | CodeSystem `concept-properties` of the core package, definition of each concept | the three |
| "the following basic property URIs are defined", each with its type: `…#notSelectable : boolean` | codesystem.html, Concept Status (R4, R4B), Defined Concept Properties (R5) | 6 URIs in R4 and R4B, 12 in R5 |
| "The type of the property value." | `CodeSystem.property.type`, definition | the three |

- **A fragment is a relative reference** (RFC 3986 §4.2, §4.4). `#c1` is allowed in a `canonical` that points to a contained resource (references.html), not in `include.system`, which is a `uri` with its own definition.
- **Supplements with another content: no sentence forbids it**, and no invariant does, not even in the current build. It follows from the two definitions: the element exists for "this code system supplement", and the code for that is `supplement`. See question 3.
- **Repeated property code: no rule makes it an error.** `csd-1` says "all the codes SHALL be unique" of the concepts only. No invariant of R4, R4B, R5 nor the current build speaks of properties. But `concept.property.code` is "A code that is a reference to CodeSystem.property.code", and with two it is ambiguous: a basis for a warning.
- **Repeated property URI: no basis at all.** The `uri` is a "Reference to the formal meaning of the property"; two local codes with one meaning contradict nothing.
- The pages give `date` for three properties. `CodeSystem.property.type` has no `date`, so `dateTime`, as in HL7 and THO. The R5 page gives `comment : code` and describes it as "A string that provides additional detail". THO 7.5.0 says `string`.

### 2.2 HL7 validator (7.0.11 run; source read at master `328ce48ea1`)
- **A:** `VALUESET_INCLUDE_SYSTEM_ABSOLUTE` (and `…_FRAG`) at `compose.include[i]` and `compose.exclude[i]`; `TYPE_SPECIFIC_CHECKS_CANONICAL_ABSOLUTE` and `…_CONTAINED` at `url`. Error, `invalid`, in a Bundle, in Parameters and contained too.
  `url` is checked in canonical resources only: `Device.url`, `Contract.url`, `Composition.url` and `ResearchStudy.url` may be relative. `expansion.contains.system` is not checked.
  "Absolute" is `Utilities.isAbsoluteUrl`, which rejects `HTTP://…` and `ms-app:x` and accepts `my_app:x`, against RFC 3986 §3.1 (already recorded for #297).
- **B:** `Type_Specific_Checks_DT_UUID_Valid` and `…_OID_Valid` at any `uri`, `url` or `canonical`, without its `#…` and `|version`. Not in `Reference.reference` (a string). It also rejects `urn:oid:1.2.3`, which the regex of `oid` accepts, `urn:uuid:…?+r` and `…?=q`, valid in RFC 8141 §2, and `uuid:x` and `oid:…`, for which no rule was found.
- **C:** all `business-rule`. Error: content that is not `supplement` (at `content`); no `supplements` (two errors, at the root and at `content`, and in R5 `csd-4` besides); a wrong type for a standard URI, a repeated code, a repeated URI (at the second `property[i]`); a value of another type than its property's (at `concept[i].property[j]`, nested too). A `type` that is no code of the list (`bogus`) counts as any other for both. Of two `value[x]` it keeps the first in the order of the types, whatever the order in the file.
  Also errors, **with no rule found:** the repeated code and URI, `…#deprecated` ("Unknown CodeSystem Property", though the three core packages define it), a standard URI with the code of another property ("will usually create confusion"), and `caseSensitive` in a supplement (its own message says SHOULD NOT).
  Warnings: a standard code without its URI, and its type; a value whose property is not declared.

### 2.3 This library
Three readings of "absolute" exist:

| Where | Rule | Kept |
|---|---|---|
| `pkg/reference/fullurl.go:89`, `isAbsolute` (ADR-010) | RFC 3986 scheme, any case, `:` and one more character | its scheme is the one to reuse (§3.4) |
| `pkg/extension/extension.go:317`, `absoluteURLDefect`, with its own `isValidURIScheme` | a URL, not a URN ("The url SHALL be a URL, not a URN") | yes, another rule; it shares the scheme |
| `pkg/typerules/typerules.go:34`, `absolutePrefixes` (ADR-007) | `urn:`, `http:`, `https:`, for `Identifier.system` | yes, decided by Roberto on 2026-12-09 |

- **`Coding.system` has no such check.** `uriProblems` (`pkg/binding/codesystem_severity.go`) judges known namespaces only; a relative system is just "unknown". HL7 gives an error where no binding checks the Coding (§3.5).
- Canonical resources: `Registry.IsCanonicalResource` (`registry.go:1198`), from `structuredefinition-implements` in R5 and from the list of references.html in R4 and R4B.
- `pkg/typerules` walks the root and each held resource by the core definition. **The walk is repeated for each profile** (`validator.go:778`) and `dropReported` hides the copies. It also runs in a full conformance check of a slice; only `profileOnly` skips it (`:1124`). `firstExtensionCheck` (`:1049`) is the precedent for doing something once.
- `pkg/primitive` checks formats, but in no extension of a primitive (#199, #313). It already adds to the regex what it cannot say (dates, base64 padding): `formatOfType`.
- Two `value[x]` together: the structural phase reports them and `Normalize` keeps one, by the order of the element's types (ADR-008, `elementvalues.Selection`). The rules of C see only that one.
- `pkg/registry/errata.go:205`, `addedConstraints`: adds to R4 and R4B an invariant that R5 publishes for a rule they have in prose (`bdl-15`). **`csd-4` is the same case.** A supplement without `supplements` passes today in R4 and R4B.

### 2.4 Published data (the rules simulated, not the library)
The rules were simulated in Python and checked, probe by probe, against findings written by hand from §3 (358 probes). The scan covered the 164 installed packages of R4 (136), R4B (2) and R5 (26), **each against the core definitions of its version**; `uri` also where the definition says it by `structuredefinition-fhir-type` (`Extension.url`). R2B, R3 and R6 are left out.

| Rule | Checked: R4 / R4B / R5 | Findings |
|---|---|---|
| A, `url` of a canonical resource | 229964 / 9303 / 67086 | **0** |
| A, `Contract.url`, `Composition.url`, `ResearchStudy.url` | none published / none / 1, a ResearchStudy | **0** |
| A, `include.system`, `exclude.system` | 204235 / 2475 / 39073 | 3 / 3 / 3: `example-hierarchical` (`#hacked`), R5 `security-role-type`; each in core, examples and `Bundle-valuesets` |
| A, `contains.system` | 16073874 / 104 / 2796 | **0** |
| B, URN in an element of the `uri` family | 348092 / 4083 / 55509 | 11 / 0 / 0, in 9 files: below |
| C1, C2: 35 supplements; C3: 15943 standard URIs | 25898 / 1625 / 13928 CodeSystems | **0** |
| C4, repeated code (warning) | 35920 / 270 / 19474 | 3 / 0 / 0: `Laterality` in R4's `snomedct` |
| C5, type of a value | 1325506 / 456 / 484602 | 30 / 0 / 8, all `v3-ActCode` (THO 3.1.0 to 6.0.2, and a copy) |

- **No finding and no count changed from v3**, scan and cases repeated with the rules corrected. No published `Extension.url` is such a URN.
- B: `CapabilityStatement-example` (core and examples) and `TerminologyCapabilities-example` (uppercase UUID); `Library-zika…` (`urn:oid:X.Y.Z`, twice); `ValueSet-list-item-flag` and `Bundle-valueset-expansions` (`urn:oid:…|4.0.1` in a `uri`); `no.basis`, one; `phinvads`, three in two files.
- HL7 gives the same error on the files of A and B that were run; not run: `v3-ActCode`, the R4B copies and the Bundles.
- `fhir-test-cases`, 1584 JSON cases of the three versions (16 could not be read as JSON): errors in 9, the six reported and `url-value-qr`, `contained-canonical-bad`, `-bad-2`. **HL7's stored outcome has each of them too.**

## 3. Decision

### 3.1 A: absolute
- **A1.** `system` of `ValueSet.compose.include` and `.exclude` starts with an RFC 3986 scheme and `:`. What follows may be empty (§3, `path-empty`; RFC 6068 §2 makes `mailto:` valid): whether it fits its scheme is another rule. New ID `VALUESET_SYSTEM_NOT_ABSOLUTE`, error, `invalid`, at `include[i]` as HL7:
  "the system '{system}' is not an absolute URI"; for a fragment it adds "a contained code system is named by its url".
- **A2.** The same for `expansion.contains.system`, at any depth. The sentence is the same; HL7 does not report it (question 2).
- **A3.** The same for `url` of a canonical resource, of a Contract and, in R5, of a Composition and a ResearchStudy, contained or not. For `MessageDefinition` the basis is the mapping, not a sentence of its own; for ResearchStudy, "canonical identifier" and "globally unique", which a relative reference is not. New ID `CANONICAL_URL_NOT_ABSOLUTE`, error, `invalid`, at `url`.

| Value | Result | HL7 |
|---|---|---|
| `#c1`, `c1`, `CodeSystem/c1`, `/c1`, `//h/c1`, `?x=http://a`, `:x`, `1x:y` | error | same |
| `http://…`, `ftp://…`, `urn:uuid:…`, `urn:oid:…`, `urn:isbn:…`, `http://…#y` | none | same |
| `HTTP://…`, `ms-app:x`, `C:/x`, `URN:UUID:…`, `mailto:`, `foo:`, `http:` | none | **error** |
| `my_app:x` | error | **none** |
| a relative `Contract.url`, `Composition.url` or `ResearchStudy.url` | error | **none** |
| `Device.url`, `include.valueSet` `#in`, only `_system` or `_url` | none | same |

### 3.2 B: URNs of UUID and OID
A value of a primitive type that is `uri` or derives from it (`baseDefinition`), when it starts with `urn:uuid:` or `urn:oid:` in any case, must match the regex **of the type `uuid` or `oid` of the version loaded**. Before, these are removed, in this order: `#…`; `|…`, in a `canonical` only; and the components of RFC 8141 §2, `?+r` and then `?=q`. The first ends at the first `?=` (§2.3.1), and **neither may be empty** (`pchar *( pchar / "/" / "?" )`). The prefix is put in lowercase (RFC 8141 §3.1). So `…?junk`, `…?=`, `…?+`, `…?+r?=`, `…/x`, and `…|1` in a `uri` are errors, as in HL7.
Issue: `TYPE_INVALID_FORMAT` at the value, one per value, with its code `value` (HL7: `invalid`). `Reference.reference` and `Identifier.value` are strings and are not touched. In the extensions of a primitive it works once #199 is merged, with no code of B.

**Effect to announce:** `"fullUrl": "urn:uuid:patient-1"`, common in examples, becomes an error, as in HL7. Several test fixtures here use such values; those that are not about it change.

### 3.3 C: CodeSystem
- **C1.** `supplements` and `content` both with a value, and `content` is another code than `supplement`: `CODESYSTEM_SUPPLEMENT_CONTENT`, error, at `content`. With no content, or only an extension on it, nothing contradicts: cardinality and binding speak. **In all of C** three things are told apart: the element is present (also by `_x`), its primitive has a value, and the choice has a type.
- **C2.** `csd-4` added to R4 and R4B by `addedConstraints`, as R5 publishes it. Its code is `invariant`. It asks for `supplements.exists()`, so an element with only an extension or an `id` satisfies it. But the prose says "SHALL have a value" in the three versions: that element gets **one error of its own**, `CODESYSTEM_SUPPLEMENT_NO_VALUE`, `business-rule`, at `supplements`. An absent element gets `csd-4` only. HL7 gives two errors in its own words in both cases.
- **C3.** A `property` whose `uri` is a standard one with another `type`: `CODESYSTEM_PROPERTY_TYPE`, error, at `property[i]`. A `type` with no value is no mismatch; any other text is, also one that is no code of the list (`bogus`), whose own error is the binding's. HL7 does the same.
- **C4.** A `code` already used by a previous property (exact text): `CODESYSTEM_PROPERTY_DUPLICATE`, **warning**, at the second. A repeated `uri`: nothing. With `WithStrictMode` every warning is an error (`validator.go:811`), so this one too, also in R4's own `snomedct`; the release notes say it.
- **C5.** A value whose type is none of those declared for its code: `CODESYSTEM_PROPERTY_VALUE_TYPE`, error, at `concept[i].property[j]`. No rule says which of two declarations counts, so either serves; if one has no value, nothing is judged. A declared `bogus` matches no value, as in HL7. Of two `value[x]`, the one that `Normalize` keeps is judged, so their order in the file changes nothing; a property that is no variant (`valueDate`) is not a value. `_valueBoolean` has a type as `valueBoolean` does.

C1, C3, C4, C5 and the error of C2 are `business-rule`, as HL7. `cs-bad-props` gets 3 of HL7's 7 errors (two types, the value of `synonym`) and a warning. The other four, repeated code, repeated URI, the code `inactive`, and a value judged by the first of two declarations, have no rule.

**The types (C3)** are a table, one for every version, because a URI means the same in all. Each row cites its source:
- the `concept-properties` resource (the three): `inactive`, `notSelectable` boolean; `deprecated` dateTime; `parent`, `child` code; also, in R5, `deprecationDate` dateTime;
- codesystem.html (the three): `status` code; `retirementDate`, `deprecationDate` dateTime;
- codesystem.html, R5 only: `partOf`, `synonym` code; `effectiveDate` dateTime; `itemWeight` decimal; `comment` string or code, because the page contradicts itself.
`#deprecated` and `#deprecationDate` are two URIs. The resource gives the types in prose, not as data, so they cannot be read from it.
THO publishes them as data since 7.5.0 (`dataType` in the CodeSystem `concept-properties`), but not in the 7.0.1 this library embeds nor in any older one installed. When it is updated, the table can go (question 6).

### 3.4 Design
- `internal/uri` (new), shared with increment A of #305: `HasScheme` (RFC 3986 §3.1 and `:`), for A here and for `Coding.system`. `fullUrl` keeps ADR-010's extra character on top of it, and `pkg/extension` its own rule. `Identifier.system` stays as it is.
- `pkg/typerules`: `run.resource` calls one unexported function with the resource, its type and path: A3 by `IsCanonicalResource` or the names Contract, Composition and ResearchStudy (the last two have a `url` only in R5); the ValueSet and CodeSystem rules by type.
  **Once per resource:** the validation that reports runs them in the first profile's walk only, by a mark in the context as `firstExtensionCheck` does. That walk starts from the core definition, so it does not depend on which profile is first. A full conformance check has its own mark and still runs them; `profileOnly` does not.
- `pkg/primitive`: a value of the `uri` family that starts as such a URN asks `formatOfType("uuid")` or `("oid")` at that moment. Each format keeps its own cache entry, which is renewed when its definition is replaced (`primitive.go:642-658`); **nothing of them is kept in `uri`'s**, whose entry would not notice. No pattern of a UUID or an OID is written in the code; the grammar of the components is, with its RFC. `pkg/issue` gets the new IDs, and `families.json` pairs them with HL7's.
- **ADR** (next free number), from prose: the names `ValueSet`, `compose`, `include`, `exclude`, `expansion`, `contains`, `system`, `url`, `Contract`, `Composition`, `ResearchStudy`, `CodeSystem`, `content`, `supplements`, `property`, `concept`, `uri`, `code`, `type`; the code `supplement`; the two URN prefixes; the table of C3.

### 3.5 Out of scope
- **A relative `Coding.system`:** increment A of the plan of #305 owns it. Its row for `http:` (error) changes with `HasScheme`; HL7 accepts that value there.
- **A relative `canonical`** (`derivedFrom`, `include.valueSet`, `supplements`). R5's text forbids it for every `canonical`; **for `include.valueSet` the three versions already ask for "an absolute URI"**, so the rule is not new there. It is left for one rule over the type, with its fragments, and not because it lacks a basis. HL7 rejects it in the three, also in R4's own `CapabilityStatement-example`. Own issue.
- Other elements whose definition says "An absolute URI": `ConceptMap.group.source` and `target`, `StructureDefinition.mapping.uri`. HL7 has no such check in what was read.
- A supplement with the `url` of its base ("SHALL never appear in a Coding.system"), and codes that the base does not have ("cannot define any new CodeSystem.concept.code"; needs the base loaded and complete). Not in #302. Own issues.
- No rule found, not proposed (§2.2): a repeated property `uri`; `caseSensitive` in a supplement; a standard URI with another property's code; `uuid:x`; OIDs of few arcs; a relative `property.uri`.
- In HL7, not asked: a `parent` that is not a code of the system (error); and as warnings, a standard code with no URI; a value with no property declared. The second has a basis ("A code that is a reference to CodeSystem.property.code") but would give 243546 warnings on published data (scan of v1).

## 4. Tests, written first
Expected values from §2.1 and the HL7 run, never from this library. In R4, R4B and R5, exact ID, path, severity and code.

1. The 358 probes with the hand-written findings filtered by the increments merged, and against HL7 as multisets of family, severity, code and path, warnings included. The differences are those of the file of that stage, no more and no less, each with a reason: 903 in the three versions for A (`expected-differences-A.json` in the evidence), 1113 for AB, 715 for AC and 925 for all. What belongs to an increment not merged yet is a reason of its own. B adds to the count because its code is `value` and HL7's `invalid`. A missing probe, expectation or HL7 output is a failure, not a message.
2. The six reported files and their controls. For a contained system, the whole `vs-canonical-good`, with its `_system` extension `valueset-system` = `#c1`: no error. Without the extension: `dom-3` only, in R4 and R4B; in R5 this library gives none and HL7 does (its R5 definition of ValueSet has no `dom-3`), and the extension is unknown there. Also a right UUID, `content: supplement`, and a property with its type.
3. Position: root, Bundle entry, Parameters, contained, two levels; `include` and `exclude`; nested `contains`. With three profiles, **the count of invocations** is one per resource, not only the count of issues. A Bundle slice decided by a profile, with an invalid CodeSystem in the entry: full check and `profileOnly`, the result declared before coding.
4. A3 over every resource of each version that has a root `url`: an error if and only if references.html (R4, R4B) or its interfaces (R5) make it canonical, or it is Contract, Composition or ResearchStudy. The ones left out are listed: Device, DeviceDefinition ("network address").
5. B: every primitive type derived from `uri` in each version; `fullUrl`; **the extensions of a primitive** (after #199): `_birthDate.extension[0].valueUri`, an item of `_given`, nested, in `_valueString`, `_supplements`, contained, and the `url` of such an extension; a `string` with the same text gives none; `?junk`, `?+r`, `?=q`, `?+r?=q`, each of them empty, a character that is no `pchar`, `|1`, in a `uri` and in a `canonical`. `Extension.url`, root and nested. The definition of `oid` replaced after a `uri` was validated: the new regex applies. Fuzz: no panic, and a generated UUID is always accepted.
6. C: the matrix of 7 declared types by 7 values, a code declared twice, and the type `bogus` with and without a value; two `value[x]` in both orders, for each of the two declared types, with the same result; `#deprecated` with dateTime and boolean; an extension only on `content`, `supplements`, `type` and the value; `_valueBoolean` against `string`. C4 on a CodeSystem valid in the rest: valid with a warning, and an error with `WithStrictMode`. `csd-4` once in each version, code `invariant`, also in a profile of CodeSystem; with `_supplements` only, no `csd-4` and one `CODESYSTEM_SUPPLEMENT_NO_VALUE`.
7. The table of C3 against `dataType` of THO 7.5.0 (a fixture with that CodeSystem), and every name of the ADR in the three core packages. Metamorphic: the order of the keys; a Bundle only moves the paths.

**Mutations.** A: `exclude` forgotten; only the root; `#` accepted; case-sensitive scheme; `_` in a scheme; `url` of Device judged; Contract, Composition or ResearchStudy skipped; `mailto:` rejected; the rules run for each profile; contained skipped; only the first level of `contains`. B: only `uri` and not its derived types; fragment kept; `|` cut in a `uri`; any `?…` cut; an empty component accepted; the first component not ended by `?=`; uppercase accepted; prefix compared with case; `string` judged; the regexes swapped; the regex of `oid` kept with `uri`'s. C: content compared with `complete`; an absent content reported; `_supplements` ignored by `csd-4`; `_supplements` without a value accepted; an unknown declared type not judged; the value taken by the order of the file; a `type` without value taken as another; `_value[x]` ignored; `deprecated` missing from the table; `csd-4` only in R4; one wrong type in the table; duplicates compared without case; nested concepts skipped; a repeated code judged by its first declaration; C4 as an error; a repeated URI reported; the IDs swapped.

## 5. Exit criterion, per increment
- `make check` in green. Test 1 passes **for the stage of the PR** (A; then AB or AC; then ABC): the comparison fails on any difference that is not listed, in severity and count too. The reported files of the increment get an error.
- `make compare-baseline` demands zero differences and its `-expect` only rewrites fields, so it will fail here. The lines that differ must be **exactly** those of an allowlist written before coding (file, ID, path, count), compared by a script: one missing or one more fails.
- The 270 cases repeated: the 156 common acceptances stay, and each change is in the allowlist. (Not run for this draft; see the test cases in §2.4.)
- Time and allocations before and after: a Patient, a ValueSet of 10000 includes, a CodeSystem of 50000 concepts with properties, a Bundle of 16000 entries with UUIDs.
- ADR, error reference in English and Spanish, and the new errors in the release notes.

## 6. Questions for Roberto
1. **A first, then C, and B when #199 is merged?** *Recommended: yes.* C does not wait for #199. B may reject users' Bundles with invented UUIDs, and deserves its own note.
2. **`contains.system`, `Contract.url` and, in R5, `Composition.url` and `ResearchStudy.url` too, which HL7 does not check?** *Recommended: yes.* The text says "absolute URI" in the first three, "canonical identifier… globally unique" in the last, and nothing published breaks it.
3. **C1 as an error, though no sentence says it literally?** *Recommended: yes*, only with a concrete code. The two definitions contradict it, HL7 does it, no published supplement breaks it. With a warning, `supplement-cs` stays accepted.
4. **A repeated property code as a warning and a repeated URI as nothing, where HL7 gives two errors?** *Recommended: yes.* No rule supports an error, and R4's own `snomedct` has both. In strict mode the warning rejects it, as every warning does. `cs-bad-props` is rejected all the same.
5. **Accept a bare scheme (`mailto:`, `http:`), which HL7 rejects?** *Recommended: yes*, by RFC 3986, here and in #305. No published `url` or `include.system` is so.
6. **The types as a table with an ADR, or update the embedded THO to 7.5.0 or later and read `dataType`?** *Recommended: the table now*, with a test against THO.
7. **Open the own issues of §3.5** (relative `canonical`, `url` of a supplement, its codes)? *Recommended: yes.*

## 7. Not verified
- The rules were simulated in Python. Nothing was compiled, and the cost was not measured. The 270 cases were not repeated.
- HL7 was run only as 7.0.11. Its master was read, not run. On published data, only the files flagged. HAPI and Firely were not run. gofhir/server was not read. How many fixtures here B changes was not counted.
- How HL7 selects a slice whose resource breaks these rules.

## 8. Adversarial review, rounds 1 and 2
Fourteen findings, all accepted but for one part, and all in the text above: the rules once per resource; the scan by declared type and version; `csd-4` as an invariant; `#deprecated`; `Contract.url` and `ResearchStudy.url`; bare schemes and RFC 8141; the whole control; presence, value and type told apart; findings written by hand and a check of them; multisets with an allowlist; `include.valueSet`; C4 in strict mode; the formats not kept with `uri`'s. **Rejected in part:** no warning for a repeated property URI, since its definition allows two codes with one meaning (§2.1).

## 9. Adversarial review, round 3 (the last)
| # | Finding | Resolution |
|---|---|---|
| 1 | R5 `Composition.url` | **Accepted.** Read in the R5 core; of the other root `url` that are not canonical, only `Device.url` is left, a network address. §2.1, A3, scan, 2 probes; HL7 accepts a relative one (run) |
| 2 | `_supplements` without a value | **Accepted.** "SHALL have a value" in the three. Its own error, `csd-4` for absence only (C2). Two probes |
| 3 | Extensions of a primitive never reach the format check | **Accepted.** Older than this plan (#199, #313): its own increment, before B. Nine probes here |
| 4 | PR A cannot pass the final expectations | **Accepted.** Expectations and differences by stage; C independent of B (§4.1, §5) |
| 5 | The check of the simulation passes with missing probes; the comparison needs three absent files | **Accepted**, the first. **The second in part:** the three HL7 outputs exist and were missing in the copy reviewed; now it says which is missing and fails |
| 6 | The type `bogus`; the order of two `value[x]` | **Accepted.** C3 and C5 judge any concrete type, and the value that `Normalize` keeps. Both are what HL7 does (run) |
| 7 | An empty component | **Accepted.** RFC 8141 §2 and §2.3.1, read. 18 probes |

## 10. Release notes of increment A

> **Absolute URIs are now required (#303).** Resources accepted until now can become invalid.
> - `VALUESET_SYSTEM_NOT_ABSOLUTE` (error): the `system` of a `ValueSet.compose.include` or `exclude`, or of an
>   `expansion.contains`, is a relative reference, such as `CodeSystem/c1` or `#c1`.
> - `CANONICAL_URL_NOT_ABSOLUTE` (error): the `url` of a canonical resource, of a `Contract` or, in R5, of a
>   `Composition` or a `ResearchStudy` is a relative reference.
>
> Published definitions that now get an error: in R4 and R4B, `ValueSet/example-hierarchical` (`include.system`
> `#hacked`); in R5, `ValueSet/security-role-type` (`sample-security-structural-roles`). Each also in its copies (core
> and examples packages, `Bundle-valuesets`). The scan of the 164 installed packages found no relative `url`.
