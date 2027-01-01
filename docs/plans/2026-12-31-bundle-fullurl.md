# `Bundle.entry.fullUrl`: absolute URL and REST identity (#297)

Increment 2 of the HARM front (`2026-12-31-harm-triage.md`). Status: **v4, approved by Roberto on 2026-12-31** with the resolutions proposed for round 3 (§7), without a fourth round. Base: `15f84184` (v2.5.2); probes run at `60747a87`, which has the same code.

## 1. Problem

The two reported files carry `"fullUrl": "Patient/1"` on a resource with id `1` and get no error. `ValidateBundleFullUrls` (`pkg/reference`, `BUNDLE_FULLURL_ID_MISMATCH`)
only compares the last segment of the URL with the id. The probes show five defects in it, two of them in the opposite direction or wider than the report:

1. A relative `fullUrl` is accepted when its last segment is the id.
2. **False errors:** an absolute URL that is not RESTful gets the mismatch (`http://example.org/documents/abc`, `http://something5`, `urn:example:doc/abc`). The standard allows it.
3. **It only runs on the root Bundle.** A Bundle in an entry, in Parameters, in `contained` or in a response outcome is never checked.
4. A RESTful URL of another type with the same id (`Observation/p1` on a Patient `p1`) is accepted.
5. A RESTful URL on a resource with no id is accepted (example 2 of the original report).

`internal/bundleref` resolves references among entries. It reports nothing, so it is not why the cases escape, but it has the RESTful pattern to reuse.

## 2. Prior review

### 2.1 The standard

| Text | Where | Versions |
|---|---|---|
| "The Absolute URL for the resource." | `Bundle.entry.fullUrl`, definition | R4, R4B, R5 |
| "The fullUrl SHALL NOT disagree with the id in the resource - i.e. if the fullUrl is not a urn:uuid, the URL shall be version-independent URL consistent with the Resource.id." | definition | R4, R4B, R5 |
| "the fullURL might be a URN or an absolute URL that does not end with the logical id of the resource (Resource.id). However, but if the fullUrl does look like a RESTful server URL (e.g. meets the regex), then the 'id' portion of the fullUrl SHALL end with the Resource.id." | comment | R4, R4B, R5 |
| "The fullUrl can be an arbitrary URI and is not limited to urn:uuid, urn:oid, http, and https." | definition | R5 only |
| "each entry in a Bundle must have a fullUrl which is the identity of the resource in the entry" | bundle.html, Resource URL & Uniqueness rules | R4, R4B ("SHALL" in R5) |
| "When processing a "POST" (create), the full URL is treated as the id of the resource on the source, and is ignored" | http.html, transactions | R4, R4B, R5 |
| R4, R4B: "fullUrl can be empty on a POST" and "Results from operations might involve resources that are not identified". R5: "SHALL have a value except when: invoking a create; invoking or responding to an operation where the body is not a single identified resource; invoking or returning the results of a search or history operation" | definition | as said |
| "PUT [base]/[type]?[search parameters]" | http.html, conditional update | R4, R4B, R5 |
| "the result of a patch (PATCH) interaction is represented as an update (PUT) interaction in the history Bundle" | http.html, history | R5 (`bdl-14`) |
| "The query part of the URL (anything after ?) is ignored" when two URLs are compared | http.html, resource identity | R4, R4B, R5 |
| "the reference must include the containing resource. E.g. Observation/123#pat" | references.html, contained | R5 only |
| "one of the few cases where a resource exists without an id element" | http.html, create and conditional update | R4, R4B, R5 |
| "Patch operations may be performed as part of Batch or Transaction Operations using the FHIRPath Patch format" | http.html, patch | R4, R4B; R5 adds JSON Patch in a Binary |
| `scheme = ALPHA *( ALPHA / DIGIT / "+" / "-" / "." )`; "schemes are case-insensitive" | RFC 3986 §3.1, cited by datatypes.html#uri | the three |

- **Absolute:** the definition's own words, with no SHALL. No invariant says it.
- **Id:** an explicit SHALL, limited to URLs that look RESTful. The comment settles what the definition leaves open, so defect 2 is against the text.
- **Type: no sentence names it.** It follows from what the URL is: `[base]/Observation/p1` is the address of an Observation (http.html, `[base]/[type]/[id]`), so it is not "the identity of" a Patient.
- **No id: no sentence says it either.** "SHALL end with the Resource.id" cannot hold without an id. http.html exempts create and conditional update.
- The RESTful regex is given with "e.g.". The published one admits no `_`, `~`, `@` or `[` in the base. The R5 one also admits a `#fragment` at the end.
- **The R5 text contradicts itself once:** its JSON Patch example (http.html) has `"fullUrl": "Patient/1"`. An example does not override the element's definition. HL7 rejects it.

### 2.2 HL7 validator 7.0.11 (run, and `BundleValidator.java`, `BaseValidator.java`, `Utilities.java` read)

212 probes per version, 211 comparable: [probes.md](evidence/2026-12-31-bundle-fullurl/probes.md). All at the entry, code `invalid`, in every position a Bundle can take:

- `BUNDLE_ENTRY_URL_ABSOLUTE`, `BUNDLE_ENTRY_URL_MATCHES_NO_ID` and `BUNDLE_ENTRY_URL_MATCHES_TYPE_ID` (type and id). At most one of them per entry.
- "Absolute" is `Utilities.isAbsoluteUrl`: a lowercase scheme of letters, digits, `_`, `[`, `]`, then something without spaces. So it rejects `HTTP://…`, `URN:UUID:…` and `ms-app:x`, which RFC 3986 allows, and accepts `my_app:x`, which it does not.
- "RESTful" is the published regex, widened with `_` in the base, with the resource types of the version loaded. With a query, a fragment or a final slash it is not RESTful.
- **It rejects a valid PATCH entry:** the resource there is the patch (Parameters or Binary), and HL7 asks it for the id of the resource it patches.
- `urn:uuid:` and `urn:oid:` that are badly formed get an error from the check of every `uri`, not from the Bundle's (§3.2).
- It crashes on a `fullUrl` with only extensions (`NullPointerException` in `idStatusForEntry`).

### 2.3 gofhir/server (frozen)

`internal/service/bundle_fullurl.go` accepts `Type/id` on purpose, and rejects every scheme but http, https, `urn:uuid` and `urn:oid`. Both are against §2.1: discarded.

### 2.4 Published data (the draft rule simulated by `probes/examples.py`)

| Source | fullUrls | Draft rule | Today |
|---|---|---|---|
| Official examples R4, R4B, R5 | 13694, 5111, 4552 | 18 other id in each version | the same 18 |
| 119 installed packages (791 Bundles) | 490609 | **5 relative, 1 without id**, 28733 other id | the same 28733, plus **1116 that go away** |
| `fhir-test-cases` (local clone, `dbfe4517`): 68 JSON cases with a fullUrl | not counted | 7 cases flagged | 5, of which 3 are false |

- Official examples: **no new error**. The 18 are errors in HL7 too (run in the three versions).
- New: `/Medication/uscore-med2` in US Core 3.0.0 to 4.0.0, and a history entry in HRex 1.0.0. One of each kind was run with HL7: same error.
- Measured with the rule of v1. The rule of v3 gives the same findings over the same packages and the official examples; five packages installed since then add none new.
- The 1116 are HL7 Terminology Provenance entries whose URL ends in more than 64 characters, which no FHIR id can have. By HL7's code they are not RESTful; none was run.
- `fhir-test-cases`: against HL7's stored outcomes, the rule flags **the same 7 cases with the same number of errors**. The 3 false errors are `http://something5` with id `obs1`.

## 3. Decision

**D1. Absolute.** A non-empty `fullUrl` must start with an RFC 3986 scheme, `:` and at least one more character: RFC 3986 lets the path be empty, but a scheme alone is "the identity of the resource" of none, and HL7 rejects it too.
Whether the rest is a valid URI (`http://` without a host, a wrong `%zz`) belongs to the type `uri`, not to this rule (§3.2). The scheme's case is free, as in #272. New ID `BUNDLE_FULLURL_NOT_ABSOLUTE`:
"fullUrl '{fullUrl}' is not an absolute URL". It applies to every entry, with or without resource, whatever the Bundle type or method.

**D2. Identity.** A URL looks RESTful when it is http or https (any case) and, has a host and, without its `/_history/…`, a path that
ends in `/[type]/[id]`: a type that a resource of the version loaded can have (`Registry.ResourceDefinition` answers `ResourceOK`; `IsResourceType` accepts the abstract ones) and an id of 1 to 64 valid characters. The rest of the base is free.
A query is removed first: "the query part of the URL (anything after ?) is ignored", so `Patient/p9?_format=json` is the address of Patient `p9`, and `Patient?identifier=p9` has no id to compare.
The encoded unreserved characters of the type and the id are decoded before both are read (RFC 3986 §2.3: such URIs are equivalent), so `Patient/p%39` is Patient `p9`; any other escape, as `%2F`, stays as it is and is not part of an id.
With a fragment the URL is not judged: `Observation/123#pat` is, in R5, the address of a contained resource, not of the Observation. Then:
- the resource must have that type, and that id if it has one: `BUNDLE_FULLURL_ID_MISMATCH`, as today, with the type in the message;
- a resource of that type with no id gets the new `BUNDLE_FULLURL_NO_ID`.

**D3. Requests.** In a transaction or batch the entry's resource is what is sent:
- PATCH: D2 does not apply, the resource is the patch;
- POST (a create, an operation or a search: none asks for an id in its body) and conditional PUT (`request.url` has a query, and its path, without dot segments (RFC 3986 §5.2.4) and without a final slash, ends in a resource type that is not itself the id of another: `Patient?identifier=x`, `Patient/?identifier=x`, `./Patient?identifier=x`, `http://host/fhir/Patient?identifier=x`): a missing id is not reported. A wrong type is.
  `PUT Patient/p1?_format=json` is an ordinary update, which http.html asks the id for, so there it is. An id that disagrees is, as today and in HL7.

Severity error, at `Bundle.entry[i]` (as today and HL7). The new IDs have code `invalid`, as HL7; the old one keeps `value`. At most one of the three per entry.

| `fullUrl` (entry with Patient `p1`) | Result | Today | HL7 |
|---|---|---|---|
| `Patient/p1`, `p1`, `/Patient/p1`, `//host/Patient/p1`, `#p1`, `Patient?x=1`, `Patient/a:b` | not absolute | none, or mismatch | same as D1 |
| `:x`, `1x:y`, `http:`, `urn:`, `foo:` | not absolute | none | same as D1 |
| `my_app:thing` | not absolute | none | **none** |
| `urn:uuid:…`, `urn:oid:…`, `urn:isbn:…`, `myapp:x`, `mailto:…`, `localhost:8080/x` | none | none | none |
| `urn:example:doc/abc`, `ftp://host/Patient/p9` | none | mismatch | none |
| `C:/x` | none | mismatch | **not absolute** |
| `ms-app:x`, `svn+ssh://…`, `URN:UUID:…`, `HTTP://…/Patient/p1` | none | none | **not absolute** |
| `HTTP://…/Patient/p9` | mismatch | mismatch | **not absolute** |
| `http://…/Patient/p1` | none | none | none |
| `…/Patient/p9`, `…/Patient/P1`, `…/Observation/p9` | mismatch | mismatch | same |
| `…/Observation/p1` | mismatch | none | same |
| `…/DeviceUsage/p9` | mismatch in R5, none in R4 and R4B | mismatch | same |
| base with `~`, `[::1]`, `user@`, then `/Patient/p9` | mismatch | mismatch | **none** |
| `…/Patient/p1#x`, `…/Patient/p9#x` | none | mismatch, both | none |
| `https://Patient/p9` (the type is the host) | none | mismatch | **mismatch** |
| `…/Resource/p9` (abstract) | none | mismatch | none in R4, **mismatch** in R5 |
| `…/documents/abc`, `…/Widget/p9`, `…/Patient?x=p9`, 65-character id | none | mismatch | none |
| `…/Patient/p9?x=1` | mismatch | mismatch | **none** |
| `…/Patient/p%39` (`p9`) | mismatch | mismatch | **none** |
| `…/Patient/p%31` (`p1`) | none | mismatch | none |
| `…/Patient/p1?x=1` | none | mismatch | none |
| `…/Patient/p9/` | none | none | none |
| `…/Patient/p1/_history/1` | `bdl-8` only | `bdl-8` | `bdl-8` and **mismatch** |
| `…/Patient/p9/_history/1` | `bdl-8` and mismatch | the same | same |
| contains a space after the scheme | format of `uri` only | format, and mismatch in some | format and **not absolute** |
| the JSON number `5` | JSON type, and not absolute (over the coerced text) | JSON type | same |
| `""`, or only `_fullUrl` | these rules do not apply | none / `bdl-8` | empty value / crash |
| absent | unchanged: `bdl-15` by type and method | | one error per entry |
| RESTful, no resource (DELETE, response only) | none | none | none |
| RESTful of its type, resource with no id | no id; none for D3's cases | none | no id, **always** |
| RESTful of another type, resource with no id | mismatch, also in D3's cases of POST and PUT | none | **no id** |
| PATCH, RESTful | none | mismatch if the patch has another id | **no id, or mismatch** |
| resource whose type does not exist or is missing | that error, and D1's if the URL is not absolute | the same | the same, and **no id** when it is missing |

Bold marks the differences with HL7. In each the standard decides (§2.1), and the tests list them. `compare.md` lists each differing probe per version with its reason, and the tests compare by probe, never by their number.

### 3.1 Design

- `internal/bundleref`: `RESTful(fullURL string) (typeName, id string, ok bool)`, next to the pattern it already has. `Target` does not change.
- `pkg/reference`: one unexported function checks a Bundle's entries at a path. `ValidateDataWithBundleContext` calls it for the root and, in the walk it already makes over every held resource, once per nested Bundle
  (that walk visits a resource once per profile). The types come from `Registry.ResourceDefinition`, with `ResourceOK`.
- The call in `pkg/validator/validator.go` goes away. `ValidateBundleFullUrls` is exported and has no registry: see question 5.
- `pkg/issue`: two IDs and the message of the third. `families.json` of hl7diff: `BUNDLE_ENTRY_URL_ABSOLUTE` as its own family, and `…_NO_ID` moved to its own ID.
- **From prose, so it needs an ADR (ADR-010; the one of #304 will be ADR-011):** the names `fullUrl`, `request`, `method`, `url`, the schemes http and https, the shape `[type]/[id]`, and D3. Resource types are not hardcoded.
- **Who reports.** The walk visits a held Bundle once per profile and the root loop runs once per root profile. The rule writes to the result of each pass, as every other rule of the phase does, so that the trials of slices see it;
  the same issue twice in the final result is what the validator already removes. No "already reported" flag: it would hide the error after a trial. The cost of the repeated scan is measured, and only cached if it shows.
- **Conformance.** With a slice whose discriminator is a `profile`, HL7 counts these errors of the nested Bundle: the slice stops matching (run in R4). Today's check already runs there, so the behavior is kept.

### 3.2 Out of scope

- **An absent `fullUrl`.** Who may omit it differs between R4 and R5, and in R5 between the definition, `bdl-15` and bundle.html. This plan judges only the URL that is there. An entry with no identity whose URL is an invented URN and not a UUID
  (bundle.html: "a UUID should be used"; SHALL in R5) cannot be told from a URN that is a real identity.
- **The id of an update against `request.url`.** `PUT Patient/p1` with a Patient without id, or with another one, is wrong whatever the `fullUrl` is (http.html, update), and neither this library nor this plan checks it when the `fullUrl` is a UUID. Own issue.
- **URIs that are not valid** (`http://`, `%zz`): of the type `uri`, with the next one.
- **`urn:uuid:` and `urn:oid:` badly formed.** HL7 rejects them in any `uri` (run: `Identifier.system`, `meta.source`); this library in none. datatypes.html: "URIs must be valid", "For UUID […] use all lowercase". Own issue.
  HL7 also rejects valid short OIDs (`urn:oid:1.2.3`).
- An entry whose `fullUrl` has only extensions gets `bdl-8` here, which speaks of versions. Own issue, after checking what FHIRPath asks.
- **The same version of a resource twice**, once with a query in its `fullUrl`: today a false mismatch hides it. Uniqueness is another rule, `bdl-7`, over the literal `fullUrl`.
- `""`: HL7 reports an empty value for every primitive. Not of this element.
- A canonical `url` equal to a non-RESTful `fullUrl` (`Bundle_BUNDLE_Entry_MismatchIdUrl`): HL7 reports it and no sentence supporting it was found. Today's false mismatch hides it; after this change the case gives none.
- **#301 (search Bundles) overlaps here:** a `match` with no id. HL7 says "Search results must have ids" at the resource, whatever the URL. With a RESTful `fullUrl` both would come. The reported files use `http://nothing/nothing`, so
  this change does not touch them.

## 4. Tests, written first

Expected values come from §2.1 and the HL7 run, never from this library.

1. `internal/bundleref`: table for `RESTful`, from the published regex and the rows of §3; the positive ones assert the type and id returned, not only that they match;
   fuzz: it never panics, and a URL built from a base, a type and an id gives them back.
2. `pkg/validator`, in R4, R4B and R5: the 211 probes that HL7 finished, with its outcome as expected value (the other one crashes it), and each difference listed with its reason. Exact ID, path, severity and code.
3. The two reported files (3 and 39 errors, as HL7) and examples 1 and 2 of the report. Their LOINC display errors need a terminology server and are not expected.
4. Position (the `d-*` probes): each held Bundle reports once, at its path, also when it declares two profiles or several are requested.
5. Conformance: the `profile` probes, with the slice issues asserted, and two root profiles in both orders: one error each.
   Roles: a valid Bundle of each type with its proper first resource (document, message, searchset, collection, history, and subscription-notification in R5); transaction and batch with GET, HEAD and DELETE without a body, create,
   `$operation`, `_search`, the two PUT, and PATCH; responses with a resource, an operation's result and only a status. The history of a patch is a PUT with the resulting resource; with a literal PATCH, R5 gives `bdl-14`, and D2 applies to the resource in the three versions, as `method` there tells what happened and not what is sent. The message probe of R5 is written again with R5's elements.
6. Metamorphic: uppercase in the scheme and the order of the keys do not change the result; wrapping a Bundle in another only moves the paths.
7. The names of the ADR exist in the three core packages.

**Mutations:** only the root checked; nested Bundle reported twice; type not compared; type list fixed; a URL with a fragment judged; query or version not removed; the host taken as the type; an abstract type accepted; the missing id hiding a wrong type; `PUT Type/id?…` taken as conditional; case-sensitive scheme; an encoded id not decoded; `%2F` decoded; dot segments of `request.url` kept; id compared by suffix (`xp1`); PATCH exempt in a history; POST exempt from
the mismatch; `ftp` as RESTful; resource required for D1; the IDs swapped.

## 5. Exit criterion

- Every probe gives HL7's result or a difference listed in §3. `fhir-test-cases`: the same 7 cases as HL7.
- `make check` in green. `hl7diff` with the new families.
- `make compare-baseline BASE=15f84184`: only the differences declared in §2.4, checked by a script; R4B and R5 examples run apart, with none.
- The 270 cases of the report repeated: the 156 common acceptances stay, and only the two files of #297 change, or the plan explains it. (Not run for this draft.)
- Time and allocations of a Bundle with 16000 entries, all right and all wrong, with one profile and with two, before and after, and the time of HL7.
- ADR-010, and the error reference (English and Spanish): `BUNDLE_FULLURL_ID_MISMATCH` is not documented there today. Release notes: new errors, and errors that go away.

## 6. Decisions (Roberto, 2026-12-31: as recommended)

1. **The type in the mismatch**, with no sentence that names it? *Recommended: yes.* The URL is the address of another resource, and HL7 does it.
2. **No id: error, with the exemptions of D3?** *Recommended: yes.* Without them we would reject creates that http.html allows, as HL7 does.
3. **Uppercase and RFC schemes (`HTTP:`, `ms-app:`) accepted, `my_app:` rejected?** *Recommended: yes*, RFC 3986 and #272.
4. **RESTful wider than HL7 (any base)?** *Recommended: yes.* The text says "e.g.", and today these already get the error. The alternative, the published regex to the letter, changes with the version.
5. **`ValidateBundleFullUrls` (exported)?** *Recommended:* keep it as it is and mark it deprecated: it has no registry, so it cannot tell a type from any other name. Removing it breaks the API; the frozen server does not use it.
6. (Its publication is asked for apart.) **Open the issue for `urn:uuid` and `urn:oid` in every `uri`?** *Recommended: yes*, apart.

## 7. Adversarial review

**Round 1 (Codex, 2026-12-31): 2 high, 5 medium, 1 low.** The quotes were checked again at hl7.org.

| # | Finding | Resolution |
|---|---|---|
| 1 (high) | A PUT with a query is not always conditional; POST is not always a create | Accepted: D3 looks at the path of `request.url`. For POST the result does not change, its reason does |
| 2 (high) | A fragment names a contained resource; a query is ignored in comparisons; the host may look like a type | Accepted for the fragment and the host. The query was rejected here and accepted in round 2 |
| 3 (medium) | Omission of `fullUrl` | Accepted as text: §2.1 and §3.2. The plan does not judge omissions |
| 4 (medium) | D1 and URI validity | Accepted: validity goes to the type `uri`; the extra character is justified in D1 |
| 5 (medium) | Abstract types; the exported function; the id's syntax from the definition | Accepted the first two. Rejected the third: the pattern `[type]/[id]` is the one references.html publishes, id included |
| 6 (medium) | Who reports with several profiles | Accepted: §3.1, tests 4 and 5. No cache unless the measure asks for it |
| 7 (medium) | Fixtures by role | Accepted: test 5 |
| 8 (low) | Impossible expectations | Accepted: rows of `C:/x` and of a missing type, tests 1 and 2 |

**Round 2 (Codex, 2026-12-31): 1 high, 5 medium.**

| # | Finding | Resolution |
|---|---|---|
| 1 (high) | `Patient/p9?_format=json` on a Patient `p1` passes, and it is the address of `p9` | Accepted: http.html says that the query is ignored, and the published regex is only an example. HL7 differs |
| 2 (medium) | The exemption of a missing id hides a wrong type | Accepted: D2 judges the type first |
| 3 (medium) | An ordinary PUT without id passes with a UUID; `Patient/?…` is conditional too | Accepted: the first is declared in §3.2, the second is in D3 |
| 4 (medium) | `IsResourceType` accepts `Resource` | Accepted: `ResourceDefinition` with `ResourceOK` |
| 5 (medium) | R5 records a patch as PUT in a history | Accepted: test 5 |
| 6 (medium) | The recorded comparison is the one of v1 | Accepted: `examples.py` has the rule of v3, and everything was generated again |

**Round 3 (Codex, 2026-12-31): 1 high, 4 medium. Not converged; Roberto approved these resolutions, without a fourth round.**

| # | Finding | Resolution |
|---|---|---|
| 1 (high) | `PUT ./Patient?identifier=x` is conditional too, and gets the error of the missing id | Accept: D3 resolves `request.url` against the root (RFC 3986 §5.2, dot segments) before it looks at the path. HL7 gives the error in every conditional PUT |
| 2 (medium) | `Patient/p%39` is `Patient/p9` (RFC 3986 §2.3) and passes | Accept: decode the encoded unreserved characters of type and id before comparing; `%2F` stays as it is |
| 3 (medium) | The same version of a resource twice, once with a query in its URL, loses the false mismatch that hid it | Declare in §3.2: uniqueness is another rule (`bdl-7`, over the literal `fullUrl`) |
| 4 (medium) | `examples.py` alone does not normalize its input as the validator does; `probes.md` still says 178 | Accept: the tests read the probes through the validator; generate `probes.md` again |
| 5 (medium) | `examples.py` takes the version from the folder's name | Accept: read it from the package's metadata |

## 8. Results (2026-12-31)

- **HL7:** the 211 probes, the 8 of round 3 and the two reported files give HL7's result or a listed difference (`TestBundleFullURLAgainstHL7`).
- **`fhir-test-cases`** (`dbfe4517`), the 471 R4 JSON files of its manifest, before and after: the same 7 files as HL7 get an error of the `fullUrl`, with the same number of them (2, 3, 3, 39, 1, 2, 1).
  Three false errors go away. No other file changes. The list of the 270 cases of the report is not published, so that exact set was not repeated.
- **Mutations:** 67 of 67 caught ([mutations.md](evidence/2026-12-31-bundle-fullurl/mutations.md)).
- **`compare-baseline`** against `563b71b3`: the message of the mismatch changes (18 in the R4 examples, 2 in US Core), and probes of this repository get new errors: 9 whose entry has another type or no id.
- **Cost:** 16000 entries, the same allocations as before; the check takes 0.09 s of a 52 s CPU profile. The time of HL7 and the case of two profiles were not measured.
- **`make check`:** passes on the final code.

## 9. Code review

**Round 1 (Codex, 2026-12-31): 1 high, 5 medium, 2 low.**

| # | Finding | Resolution |
|---|---|---|
| 1 (high) | A conditional PUT whose `request.url` has an encoded type, a host or an empty segment gets the missing id; one whose `?` is in a fragment does not | Accepted: `request.url` is resolved with `net/url` (RFC 3986 §5.2) instead of `path.Clean`. Four cases |
| 2 (medium) | `Patient/p9/_history/`, with no version, gets the mismatch | Accepted: `/_history/` is removed only before a well formed version. One case |
| 3 (medium) | A space in the base gives the mismatch besides the format of `uri` | Accepted: a URL with whitespace is not judged, as §3 says. Two cases |
| 4 (medium) | A profile whose snapshot has no root element hides the check of the root Bundle | Accepted: the check comes first, whatever the definition. `TestBundleFullURLWithUnusableProfile` |
| 5 (medium) | Called directly, `pkg/reference` skips a `fullUrl` that is a number, and takes a numeric `id` as absent | Rejected: the JSON is normalized before the phases, and the rest of the package reads its strings the same way (`NewContainedContext`). Through the validator both are right |
| 6 (medium) | Three defects that no test sees: a digit in the scheme, `~` in an id, `bdl-8` lost | Accepted: three cases, and the fuzz test decides with the published pattern, not with the function it tests |
| 7 (low) | The document of the roles is not valid | Accepted: every Bundle of the roles must now have no error at all, which also showed a searchset of R5 without its self link |
| 8 (low) | The ADR does not list `entry`, `type`, `resource` and `id` | Accepted |

**Round 2 (Codex, 2026-12-31): 3 medium, 1 low.** The corrections of round 1 were confirmed in the three versions, and so was the rejection of its finding 5.

| # | Finding | Resolution |
|---|---|---|
| 1 (medium) | `%2F` in `request.url` is taken as a segment boundary | Accepted: the path is split before it is decoded. Two cases |
| 2 (medium) | `/_history/%31` is not seen as a version | Accepted: the version is decoded as the type and the id are |
| 3 (medium) | With a profile that has no root element, the Bundles that the root holds are not checked | Accepted: the resources that the root holds are walked whatever its definition, as each has its own. Their references are now checked in that case too |
| 4 (low) | A vertical tab or a no-break space in the base is judged | Accepted: any whitespace |

Two defects that no test saw, an empty query (`Patient?`) and a `~` in a version, have their cases.

**Round 3 (Codex, 2026-12-31): 3 medium, 2 low. Not converged; Roberto approved these resolutions, without a fourth round.** The corrections of round 2 were confirmed in the three versions.

| # | Finding | Resolution |
|---|---|---|
| 1 (medium) | An encoded dot segment in `request.url` (`Patient/%2E?identifier=x`) is not removed | Accepted, with 2: decode the unreserved characters of the whole URL first (RFC 3986 §6.2.2.2), once, instead of part by part |
| 2 (medium) | `/%5Fhistory/1` is not seen as a version | Accepted, with 1 |
| 3 (medium) | `ValidateDataWithBundleContext`, called directly with a definition without snapshot, does not walk the held resources | Rejected: it returned there before this change too, and the validator gives no such definition to it; through the validator both errors are reported |
| 4 (low) | Calling the deprecated helper besides `ValidateData` reports the mismatch twice | Accepted: say it in the deprecation note |
| 5 (low) | The ADR does not mention the references now checked under a profile with no root; `NO_ID` does not list PATCH in the error reference | Accepted |
