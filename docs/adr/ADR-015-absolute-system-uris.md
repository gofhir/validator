# ADR-015: the system of a ValueSet and the url of a canonical resource are absolute URIs

## Status

Accepted (2027-01-01), with increment A of the plan
[docs/plans/2027-01-01-system-uris-and-codesystem.md](../plans/2027-01-01-system-uris-and-codesystem.md) (#303).
Verified by:
- `TestSystemURIProbes` and the tests beside it (`pkg/validator/system_uris_test.go`), in R4, R4B and R5: 358 probes
  with findings written from the plan, the positions of a resource, every resource type that has a `url`, slices by
  profile and repeated profiles;
- `TestScheme` (`internal/uri/uri_test.go`);
- the comparison with the HL7 validator 7.0.11 in
  [docs/plans/evidence/2027-01-01-system-uris-and-codesystem/](../plans/evidence/2027-01-01-system-uris-and-codesystem/),
  on those probes. Of HL7 it holds the findings of the families of #303 and #302 (absolute URIs, URNs and CodeSystem
  rules); of this library it counts only `VALUESET_SYSTEM_NOT_ABSOLUTE` and `CANONICAL_URL_NOT_ABSOLUTE`, and lists
  every difference between the two. So a finding of HL7 that this library gives by another rule, such as the `csd-4`
  of R5, is listed as HL7's only; and what neither family holds is not compared, such as the `dom-3` that HL7 reports
  in R5 on the contained control without its extension and this library does not, whose R5 definition of ValueSet has
  no `dom-3` (plan, section 4).

## Context

`ValueSet.compose.include.system` is "An absolute URI which is the code system from which the selected codes come
from", and `ValueSet.expansion.contains.system` is "An absolute URI which is the code system in which the code for
this item in the expansion is defined" (R4, R4B, R5; `exclude` is `include`). `url` of a canonical resource is "An
absolute URI that is used to identify this value set when it is referenced…", and the same for the others;
`MessageDefinition.url` says it through its mapping to `Definition.url`. `Contract.url`, and in R5 `Composition.url`,
are "An absolute URI … also called its canonical identifier"; `ResearchStudy.url` of R5 is the "Canonical identifier
for this study resource, represented as a globally unique URI". The element is a `uri` or `canonical`, whose type
allows relative references, so no definition carries the rule in a computable form.

A URI is absolute when it starts with a scheme (RFC 3986 §3.1: `ALPHA *( ALPHA / DIGIT / "+" / "-" / "." )` and
`:`). What follows may be empty (§3, `path-empty`). A fragment is a relative reference (§4.2, §4.4).

## Decision

1. `internal/uri.Scheme` is the one reading of a scheme. `Bundle.entry.fullUrl` asks for one more character after it
   (ADR-010), and `Extension.url` for a URL that is not a URN; `Identifier.system` keeps its own list (ADR-007).
2. `pkg/typerules` judges, once for each resource and those it holds, at any depth:
   - `system` of each `include`, `exclude` and `contains` (nested ones too) of a ValueSet:
     `VALUESET_SYSTEM_NOT_ABSOLUTE`, error, `invalid`, at the item, as HL7 locates it;
   - `url` of a canonical resource (`Registry.IsCanonicalResource`) and of a Contract, a Composition and a
     ResearchStudy, where the definition of the type has that element: `CANONICAL_URL_NOT_ABSOLUTE`, error,
     `invalid`, at `url`.
3. These rules depend on no profile. The validation that reports runs them in one of the walks it makes of a
   resource; a check of conformance (a slice's profile discriminator) runs them in full, and one of the profile alone
   does not.

**From prose, so no definition carries them:** the names `ValueSet`, `compose`, `include`, `exclude`, `expansion`,
`contains`, `system`, `url`, `Contract`, `Composition` and `ResearchStudy`.

## Consequences

- Resources accepted until now can get a new error. Of the published definitions and examples of R4, R4B and R5, the
  plan found relative systems in `example-hierarchical` (R4, R4B) and `security-role-type` (R5), and no relative `url`.
- Differences with the HL7 validator, listed in the evidence: HL7 requires `http:`, `https:`, `urn:`, `file:` and the
  like, and so rejects `HTTP:`, `mailto:` or a bare scheme, which RFC 3986 allows, and accepts `my_app:x`, which it
  does not; it does not check `contains.system`, `Contract.url`, `Composition.url` or `ResearchStudy.url`.
- Not judged: a relative `canonical` (`include.valueSet`, `supplements`, `derivedFrom`), which gets one rule over the
  type in its own increment; `Coding.system` (#305); the format of a `urn:uuid:` or `urn:oid:` (the next part of
  #303).
