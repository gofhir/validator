# ADR-010: `Bundle.entry.fullUrl` is an absolute URL, and a RESTful one identifies the entry's resource

## Status

Accepted (2026-12-31), with the plan [docs/plans/2026-12-31-bundle-fullurl.md](../plans/2026-12-31-bundle-fullurl.md) (#297).
Verified by:
- `TestBundleFullURLAgainstHL7` (`pkg/validator/bundle_fullurl_test.go`): the probes run with HL7 7.0.11 in R4, R4B and R5, with
  each difference listed;
- `TestBundleFullURLNamesExist`: the elements and codes named below exist in the three core packages;
- `TestBundleFullURLInSliceByProfile`, `TestBundleFullURLReportedOnce`, `TestBundleFullURLRoles`;
- `TestRESTful` and `FuzzRESTful` (`internal/bundleref`).

## Context

The definition of `Bundle.entry.fullUrl` says it is "The Absolute URL for the resource", that it "SHALL NOT disagree with the id
in the resource", and in its comment that, if it "does look like a RESTful server URL", "the 'id' portion of the fullUrl SHALL end
with the Resource.id". No invariant of any snapshot says it. The check until now compared the last segment of any URL with the id,
in the root Bundle only.

## Decision

`pkg/reference` checks the entries of every Bundle a resource is or holds, and reports at most one of these at
`<bundle>.entry[i]`, severity error:

- `BUNDLE_FULLURL_NOT_ABSOLUTE`: the fullUrl does not start with a scheme (RFC 3986 §3.1, any case), `:` and one more
  character. Whether the rest is a valid URI belongs to the type `uri`.
- `BUNDLE_FULLURL_ID_MISMATCH`: the URL is the RESTful address of a resource of another type, or of another id than the one the
  resource has.
- `BUNDLE_FULLURL_NO_ID`: it is the address of a resource of the right type, and the resource has no id.

A URL is RESTful when it is http or https, has a host and, without its query and `/_history/[vid]`, ends in `/[type]/[id]`, with
any base. The type is one a resource can have (`Registry.ResourceDefinition`), and the id has 1 to 64 characters of those of an
id. Encoded unreserved characters are decoded first (RFC 3986 §6.2.2.2). A URL with a fragment, or with whitespace, is not judged.

In a transaction or a batch the entry's resource is what is sent: with `PATCH` it is the patch, so identity is not checked;
with `POST`, and with a `PUT` to `[type]?[search parameters]`, a missing id is not reported.

**Exception to "nothing hardcoded"** (from prose, so no definition carries the rule): the names `resourceType`, `type`, `entry`, `fullUrl`, `resource`,
`id`, `request`, `method`, `url`,
the types of Bundle `transaction` and `batch`, the methods `PATCH`, `POST` and `PUT`, the schemes http and https, the shape
`[type]/[id]`, and the exemptions above. Resource types are not hardcoded.

## Consequences

- Resources accepted until now can get new errors: a relative fullUrl, an address of another type, a RESTful address on a
  resource without id, and any of them in a Bundle that is not the root. Errors on absolute URLs that are not RESTful go away.
- Differences with HL7, where the standard decides: schemes follow RFC 3986; a RESTful URL may have any base, and its query is
  ignored; a PATCH entry and a create or conditional update without id are valid; a fullUrl with `/_history/` and the right id
  gets `bdl-8` only; a canonical `url` equal to a fullUrl is not compared with the id.
- With a slice whose discriminator is a profile, these errors of a nested Bundle make it not match, as in HL7.
- The resources a root holds are now checked, references included, also when the root's profile has a snapshot with no root element.
- `reference.ValidateBundleFullUrls` stays, deprecated: it has no registry.
- Not judged here: an absent fullUrl; badly formed `urn:uuid:` and `urn:oid:`; URIs that are not valid.
