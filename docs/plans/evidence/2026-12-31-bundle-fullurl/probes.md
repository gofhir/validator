# Probes of #297

212 inputs, the same in R4, R4B and R5, written by `probes/make.py`. HL7 7.0.11 (`-tx n/a`) and gofhir `60747a87`, run by `probes/run.sh`; table by `probes/table.py`. Only errors are shown, as `what@path` with the path inside the
Bundle; where the versions differ, each result names its versions. `a-ext-only` makes HL7 crash and was left out of its run.

- `ABS`, `NOID`, `TYPEID`, `REQ`, `CANON`: HL7's `BUNDLE_ENTRY_URL_ABSOLUTE`, `…_MATCHES_NO_ID`, `…_MATCHES_TYPE_ID`, `BUNDLE_BUNDLE_ENTRY_FULLURL_REQUIRED`, `Bundle_BUNDLE_Entry_MismatchIdUrl`.
- `MISMATCH`: `BUNDLE_FULLURL_ID_MISMATCH` of this library. `bdl-…`, `ele-1`: invariants. In quotes: any other error, cut.

Other evidence in `probes/`: `examples.txt` and `igs.txt` (published packages, `examples.py` and `igs.py`), `testcases.txt` (HL7's stored outcomes, `testcases.py`), `published/` (HL7 on flagged published files),
`profile/` (a Bundle under a slice decided by a profile, HL7 only), `uri/` (UUID and OID in other elements, both validators); the last three have inputs by `make2.py` and are read with `show.py`.

## The rule of the plan against HL7

Of 211 comparable probes, 177 are equal in each version. The others, with the reason:

| Probe | value | HL7 | Draft rule | Versions | Reason |
|---|---|---|---|---|---|
| a-rel-host-port-dots | `example.org:8080/fhir/Patient/p1` | ABS@entry[0] | - | R4, R4B, R5 | RFC 3986 scheme |
| a-scheme-hyphen | `ms-app:thing` | ABS@entry[0] | - | R4, R4B, R5 | RFC 3986 scheme |
| a-scheme-plus | `svn+ssh://example.org/p1` | ABS@entry[0] | - | R4, R4B, R5 | RFC 3986 scheme |
| a-scheme-dot | `a.b:thing` | ABS@entry[0] | - | R4, R4B, R5 | RFC 3986 scheme |
| a-scheme-underscore | `my_app:thing` | - | ABS@entry[0] | R4, R4B, R5 | RFC 3986 scheme |
| a-windows | `C:/dir/p1` | ABS@entry[0] | - | R4, R4B, R5 | RFC 3986 scheme (`C`) |
| a-uuid-URN | `URN:UUID:53fefa32-fcbb-4ff8-8a92-55ee120877b7` | ABS@entry[0] | - | R4, R4B, R5 | scheme's case |
| a-uuid-URNlower | `URN:uuid:53fefa32-fcbb-4ff8-8a92-55ee120877b7` | ABS@entry[0] | - | R4, R4B, R5 | scheme's case |
| a-oid-URN | `URN:OID:1.2.3` | ABS@entry[0] | - | R4, R4B, R5 | scheme's case |
| a-rest-hosttype | `http://Patient/p9` | TYPEID@entry[0] | - | R4, R4B, R5 | the host is not a type |
| a-rest-base-tilde | `http://example.org/~me/Patient/p9` | - | TYPEID@entry[0] | R4, R4B, R5 | any base |
| a-rest-base-ipv6 | `http://[::1]/fhir/Patient/p9` | - | TYPEID@entry[0] | R4, R4B, R5 | any base |
| a-rest-base-user | `http://me@example.org/fhir/Patient/p9` | - | TYPEID@entry[0] | R4, R4B, R5 | any base |
| a-nonrest-query | `http://example.org/fhir/Patient/p9?x=1` | - | TYPEID@entry[0] | R4, R4B, R5 | the query is ignored (http.html) |
| a-upper-HTTP-ok | `HTTP://example.org/fhir/Patient/p1` | ABS@entry[0] | - | R4, R4B, R5 | scheme's case |
| a-upper-HTTP-otherid | `HTTP://example.org/fhir/Patient/p9` | ABS@entry[0] | TYPEID@entry[0] | R4, R4B, R5 | scheme's case |
| a-upper-Https-otherid | `Https://example.org/fhir/Patient/p9` | ABS@entry[0] | TYPEID@entry[0] | R4, R4B, R5 | scheme's case |
| a-upper-HTTP-nonrest | `HTTP://example.org/documents/abc` | ABS@entry[0] | - | R4, R4B, R5 | scheme's case |
| a-upper-FTP | `FTP://example.org/x` | ABS@entry[0] | - | R4, R4B, R5 | scheme's case |
| a-upper-mixed-custom | `myApp:thing` | ABS@entry[0] | - | R4, R4B, R5 | scheme's case |
| a-hist-ok | `http://example.org/fhir/Patient/p1/_history/1` | TYPEID@entry[0] | - | R4, R4B, R5 | the id is the right one; `bdl-8` speaks of the version |
| a-space-inside | `http://example.org/fhir/Patient/p 1` | ABS@entry[0] | - | R4, R4B, R5 | format of `uri`, reported by its type |
| a-space-nonrest | `http://example.org/a b` | ABS@entry[0] | - | R4, R4B, R5 | format of `uri`, reported by its type |
| b-noid-post-rest | `no id, transaction POST` | NOID@entry[0] | - | R4, R4B, R5 | create |
| b-notype | `no resourceType` | NOID@entry[0] | - | R4, R4B, R5 | the missing type is reported alone |
| e-patch-transaction-parameters | `PATCH, REST url, parameters` | NOID@entry[0] | - | R4, R4B, R5 | the resource is the patch |
| e-patch-batch-parameters | `PATCH, REST url, parameters` | NOID@entry[0] | - | R4, R4B, R5 | the resource is the patch |
| e-patch-transaction-binary | `PATCH, REST url, binary` | NOID@entry[0] | - | R4, R4B, R5 | the resource is the patch |
| e-patch-batch-binary | `PATCH, REST url, binary` | NOID@entry[0] | - | R4, R4B, R5 | the resource is the patch |
| e-patch-transaction-parameters-id | `PATCH, REST url, parameters-id` | TYPEID@entry[0] | - | R4, R4B, R5 | the resource is the patch |
| e-patch-batch-parameters-id | `PATCH, REST url, parameters-id` | TYPEID@entry[0] | - | R4, R4B, R5 | the resource is the patch |
| e-patch-transaction-binary-sameid | `PATCH, REST url, binary-sameid` | TYPEID@entry[0] | - | R4, R4B, R5 | the resource is the patch |
| e-patch-batch-binary-sameid | `PATCH, REST url, binary-sameid` | TYPEID@entry[0] | - | R4, R4B, R5 | the resource is the patch |
| e-put-conditional-noid | `conditional PUT, REST url, no id` | NOID@entry[0] | - | R4, R4B, R5 | conditional update |

## Probes of round 3 (HL7 7.0.11, the same in the three versions)

The entry holds a Patient with id `p1`, or without id in the four of `PUT` (a transaction, `fullUrl` `http://example.org/fhir/Patient/p1`).

| Probe | value | HL7 | This plan | Reason |
|---|---|---|---|---|
| e-pct-other | `http://example.org/fhir/Patient/p%39` | - | TYPEID@entry[0] | `%39` is `9` (RFC 3986 §2.3) |
| e-pct-same | `http://example.org/fhir/Patient/p%31` | - | - | |
| e-pct-slash | `http://example.org/fhir/Patient/p1%2Fx` | - | - | |
| e-pct-type | `http://example.org/fhir/%4Fbservation/p1` | - | TYPEID@entry[0] | `%4F` is `O` |
| e-put-dot | `PUT ./Patient?identifier=x` | NOID@entry[0] | - | conditional update |
| e-put-slash | `PUT Patient/?identifier=x` | NOID@entry[0] | - | conditional update |
| e-put-abs | `PUT http://example.org/fhir/Patient?identifier=x` | NOID@entry[0] | - | conditional update |
| e-put-ordinary | `PUT Patient/p1?_format=json` | NOID@entry[0] | NOID@entry[0] | |

## All the probes

| Probe | fullUrl or what it shows | HL7 7.0.11 | gofhir 60747a87 |
|---|---|---|---|
| a-rel-type-id | `Patient/p1` | ABS@entry[0] | - |
| a-rel-type-otherid | `Patient/p9` | ABS@entry[0] | MISMATCH@entry[0] |
| a-rel-id | `p1` | ABS@entry[0] | - |
| a-rel-path | `/fhir/Patient/p1` | ABS@entry[0] | - |
| a-rel-network | `//example.org/fhir/Patient/p1` | ABS@entry[0] | - |
| a-rel-noscheme | `example.org/fhir/Patient/p1` | ABS@entry[0] | - |
| a-rel-port | `localhost:8080/fhir/Patient/p1` | - | - |
| a-rel-host-port-dots | `example.org:8080/fhir/Patient/p1` | ABS@entry[0] | - |
| a-rel-fragment | `#p1` | ABS@entry[0] | - |
| a-rel-query | `Patient?identifier=1` | ABS@entry[0] | - |
| a-rel-colon-late | `Patient/a:b` | ABS@entry[0] | MISMATCH@entry[0] |
| a-rel-history | `Patient/p1/_history/1` | ABS@entry[0]; bdl-8@entry[0] | bdl-8@entry[0] |
| a-rel-dots | `../Patient/p1` | ABS@entry[0] | - |
| a-colon-only | `:` | ABS@entry[0] | - |
| a-colon-first | `:x` | ABS@entry[0] | - |
| a-http-only | `http:` | ABS@entry[0] | - |
| a-http-slashes | `http://` | - | - |
| a-http-noslashes | `http:Patient/p1` | - | - |
| a-http-oneslash | `http:/example.org/fhir/Patient/p1` | - | - |
| a-http-emptyhost | `http:///fhir/Patient/p1` | - | - |
| a-urn-only | `urn:` | ABS@entry[0] | - |
| a-scheme-only | `foo:` | ABS@entry[0] | - |
| a-scheme-digit | `1x:y` | ABS@entry[0] | - |
| a-scheme-custom | `myapp:thing` | - | - |
| a-scheme-hyphen | `ms-app:thing` | ABS@entry[0] | - |
| a-scheme-plus | `svn+ssh://example.org/p1` | ABS@entry[0] | - |
| a-scheme-dot | `a.b:thing` | ABS@entry[0] | - |
| a-scheme-underscore | `my_app:thing` | - | - |
| a-windows | `C:/dir/p1` | ABS@entry[0] | - |
| a-windows-lower | `c:/dir/p1` | - | - |
| a-uuid-ok | `urn:uuid:53fefa32-fcbb-4ff8-8a92-55ee120877b7` | - | - |
| a-uuid-upperhex | `urn:uuid:53FEFA32-FCBB-4FF8-8A92-55EE120877B7` | "UUIDs must be valid and lowercase (53FEFA32-FCBB-4FF8-8A92-55EE120877B7)"@entry[0].fullUrl | - |
| a-uuid-bad | `urn:uuid:p1` | "UUIDs must be valid and lowercase (p1)"@entry[0].fullUrl | - |
| a-uuid-bad-other | `urn:uuid:zz` | "UUIDs must be valid and lowercase (zz)"@entry[0].fullUrl | - |
| a-uuid-empty | `urn:uuid:` | "UUIDs must be valid and lowercase ()"@entry[0].fullUrl | - |
| a-uuid-short | `urn:uuid:53fefa32-fcbb-4ff8-8a92-55ee120877b` | "UUIDs must be valid and lowercase (53fefa32-fcbb-4ff8-8a92-55ee120877b)"@entry[0].fullUrl | - |
| a-uuid-slash | `urn:uuid:a/b` | "UUIDs must be valid and lowercase (a/b)"@entry[0].fullUrl | - |
| a-uuid-NID | `urn:UUID:53fefa32-fcbb-4ff8-8a92-55ee120877b7` | - | - |
| a-uuid-URN | `URN:UUID:53fefa32-fcbb-4ff8-8a92-55ee120877b7` | ABS@entry[0] | - |
| a-uuid-URNlower | `URN:uuid:53fefa32-fcbb-4ff8-8a92-55ee120877b7` | ABS@entry[0] | - |
| a-oid-ok | `urn:oid:1.2.840.113619` | - | - |
| a-oid-bad | `urn:oid:abc` | "OIDs must be valid (abc)"@entry[0].fullUrl | - |
| a-oid-leadzero | `urn:oid:1.02.3` | "OIDs must be valid (1.02.3)"@entry[0].fullUrl | - |
| a-oid-single | `urn:oid:1` | "OIDs must be valid (1)"@entry[0].fullUrl | - |
| a-oid-first3 | `urn:oid:3.1` | "OIDs must be valid (3.1)"@entry[0].fullUrl | - |
| a-oid-URN | `URN:OID:1.2.3` | ABS@entry[0] | - |
| a-oid-empty | `urn:oid:` | "OIDs must be valid ()"@entry[0].fullUrl | - |
| a-urn-other | `urn:isbn:0451450523` | - | - |
| a-urn-other-slash | `urn:example:doc/abc` | - | MISMATCH@entry[0] |
| a-urn-other-rest | `urn:example:Patient/p9` | - | MISMATCH@entry[0] |
| a-urn-nonid | `urn:foo` | - | - |
| a-rest-ok | `http://example.org/fhir/Patient/p1` | - | - |
| a-rest-otherid | `http://example.org/fhir/Patient/p9` | TYPEID@entry[0] | MISMATCH@entry[0] |
| a-rest-othertype | `http://example.org/fhir/Observation/p1` | TYPEID@entry[0] | - |
| a-rest-othertype-otherid | `http://example.org/fhir/Observation/p9` | TYPEID@entry[0] | MISMATCH@entry[0] |
| a-rest-idcase | `http://example.org/fhir/Patient/P1` | TYPEID@entry[0] | MISMATCH@entry[0] |
| a-rest-nobase | `http://example.org/Patient/p9` | TYPEID@entry[0] | MISMATCH@entry[0] |
| a-rest-hosttype | `http://Patient/p9` | TYPEID@entry[0] | MISMATCH@entry[0] |
| a-rest-https | `https://example.org/fhir/Patient/p9` | TYPEID@entry[0] | MISMATCH@entry[0] |
| a-rest-port | `http://example.org:8080/fhir/Patient/p9` | TYPEID@entry[0] | MISMATCH@entry[0] |
| a-rest-idsuffix | `http://example.org/fhir/Patient/xp1` | TYPEID@entry[0] | MISMATCH@entry[0] |
| a-rest-longid | `http://example.org/fhir/Patient/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa` | - | MISMATCH@entry[0] |
| a-rest-id64 | `http://example.org/fhir/Patient/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa` | TYPEID@entry[0] | MISMATCH@entry[0] |
| a-rest-nested | `http://example.org/fhir/Patient/p1/Observation/p9` | TYPEID@entry[0] | MISMATCH@entry[0] |
| a-rest-doubleslash | `http://example.org//Patient/p9` | TYPEID@entry[0] | MISMATCH@entry[0] |
| a-rest-base-underscore | `http://example.org/my_base/Patient/p9` | TYPEID@entry[0] | MISMATCH@entry[0] |
| a-rest-base-tilde | `http://example.org/~me/Patient/p9` | - | MISMATCH@entry[0] |
| a-rest-base-pct | `http://example.org/a%20b/Patient/p9` | TYPEID@entry[0] | MISMATCH@entry[0] |
| a-rest-base-dollar | `http://example.org/$x/Patient/p9` | TYPEID@entry[0] | MISMATCH@entry[0] |
| a-rest-base-ipv6 | `http://[::1]/fhir/Patient/p9` | - | MISMATCH@entry[0] |
| a-rest-base-user | `http://me@example.org/fhir/Patient/p9` | - | MISMATCH@entry[0] |
| a-rest-id-underscore | `http://example.org/fhir/Patient/p_9` | - | MISMATCH@entry[0] |
| a-rest-id-pct | `http://example.org/fhir/Patient/p%31` | - | MISMATCH@entry[0] |
| a-nonrest-other | `http://example.org/documents/abc` | - | MISMATCH@entry[0] |
| a-nonrest-same | `http://example.org/documents/p1` | - | - |
| a-nonrest-host | `http://example.org` | - | MISMATCH@entry[0] |
| a-nonrest-hostslash | `http://example.org/` | - | - |
| a-nonrest-typeonly | `http://example.org/fhir/Patient` | - | MISMATCH@entry[0] |
| a-nonrest-lowertype | `http://example.org/fhir/patient/p9` | - | MISMATCH@entry[0] |
| a-nonrest-unknowntype | `http://example.org/fhir/Widget/p9` | - | MISMATCH@entry[0] |
| a-nonrest-trailslash | `http://example.org/fhir/Patient/p9/` | - | - |
| a-nonrest-trailslash-same | `http://example.org/fhir/Patient/p1/` | - | - |
| a-nonrest-query | `http://example.org/fhir/Patient/p9?x=1` | - | MISMATCH@entry[0] |
| a-nonrest-query-same | `http://example.org/fhir/Patient/p1?x=1` | - | MISMATCH@entry[0] |
| a-nonrest-queryid | `http://example.org/get?id=p1` | - | MISMATCH@entry[0] |
| a-nonrest-op | `http://example.org/fhir/Patient/p1/$everything` | - | MISMATCH@entry[0] |
| a-frag-same | `http://example.org/fhir/Patient/p1#x` | - | MISMATCH@entry[0] |
| a-frag-other | `http://example.org/fhir/Patient/p9#x` | - | MISMATCH@entry[0] |
| a-frag-nonrest | `http://example.org/doc#p1` | - | MISMATCH@entry[0] |
| a-type-r4only | `http://example.org/fhir/DeviceUseStatement/p9` | R4,R4B: TYPEID@entry[0] / R5: - | MISMATCH@entry[0] |
| a-type-r5only | `http://example.org/fhir/DeviceUsage/p9` | R4,R4B: - / R5: TYPEID@entry[0] | MISMATCH@entry[0] |
| a-upper-HTTP-ok | `HTTP://example.org/fhir/Patient/p1` | ABS@entry[0] | - |
| a-upper-HTTP-otherid | `HTTP://example.org/fhir/Patient/p9` | ABS@entry[0] | MISMATCH@entry[0] |
| a-upper-Https-otherid | `Https://example.org/fhir/Patient/p9` | ABS@entry[0] | MISMATCH@entry[0] |
| a-upper-HTTP-nonrest | `HTTP://example.org/documents/abc` | ABS@entry[0] | MISMATCH@entry[0] |
| a-upper-FTP | `FTP://example.org/x` | ABS@entry[0] | MISMATCH@entry[0] |
| a-upper-mixed-custom | `myApp:thing` | ABS@entry[0] | - |
| a-ftp-rest | `ftp://example.org/Patient/p9` | - | MISMATCH@entry[0] |
| a-file | `file:///tmp/Patient/p1` | - | - |
| a-mailto | `mailto:a@example.org` | - | - |
| a-tag | `tag:example.org,2020:abc` | - | - |
| a-cid | `cid:part1@example.org` | - | - |
| a-hist-ok | `http://example.org/fhir/Patient/p1/_history/1` | TYPEID@entry[0]; bdl-8@entry[0] | bdl-8@entry[0] |
| a-hist-otherid | `http://example.org/fhir/Patient/p9/_history/1` | TYPEID@entry[0]; bdl-8@entry[0] | MISMATCH@entry[0]; bdl-8@entry[0] |
| a-hist-nonrest | `http://example.org/documents/abc/_history/1` | bdl-8@entry[0] | MISMATCH@entry[0]; bdl-8@entry[0] |
| a-hist-novid | `http://example.org/fhir/Patient/p1/_history` | - | MISMATCH@entry[0] |
| a-hist-novid-slash | `http://example.org/fhir/Patient/p1/_history/` | bdl-8@entry[0] | bdl-8@entry[0] |
| a-hist-idnamed | `http://example.org/_history/Patient/p1` | bdl-8@entry[0] | MISMATCH@entry[0]; bdl-8@entry[0] |
| a-space-inside | `http://example.org/fhir/Patient/p 1` | "URI values cannot have whitespace('http://example.org/fhir/Patient/p 1')"@entry[0].fullUrl; ABS@entry[0] | "Value 'http://example.org/fhir/Patient/p 1' does not match expected format for type uri"@entry[0].fullUrl; MISMATCH@entry[0] |
| a-space-lead | ` http://example.org/fhir/Patient/p1` | "URI values cannot have whitespace(' http://example.org/fhir/Patient/p1')"@entry[0].fullUrl; ABS@entry[0] | "Value ' http://example.org/fhir/Patient/p1' does not match expected format for type uri"@entry[0].fullUrl |
| a-space-nonrest | `http://example.org/a b` | "URI values cannot have whitespace('http://example.org/a b')"@entry[0].fullUrl; ABS@entry[0] | "Value 'http://example.org/a b' does not match expected format for type uri"@entry[0].fullUrl; MISMATCH@entry[0] |
| a-empty | `` | R4,R5: "value cannot be empty"@entry[0].fullUrl; ele-1@entry[0].fullUrl / R4B: "value cannot be empty"@entry[0].fullUrl; ele-1@entry[0].fullUrl; ele-1@entry[0].fullUrl | - |
| a-number | `5` | "Error parsing JSON: the primitive value must be a string"@entry[0].fullUrl; ABS@entry[0] | "Error parsing JSON: the primitive value must be a string"@entry[0].fullUrl |
| a-nonascii | `http://example.org/documentos/ñandú` | - | MISMATCH@entry[0] |
| a-badpct | `http://example.org/%zz` | - | MISMATCH@entry[0] |
| a-pipe | `http://example.org/x¦1` | - | MISMATCH@entry[0] |
| a-ext-only | `only _fullUrl` | CRASH | bdl-8@entry[0] |
| b-noid-collection-rest | `no id, collection` | NOID@entry[0] | - |
| b-noid-post-rest | `no id, transaction POST` | NOID@entry[0] | - |
| b-noid-put-rest | `no id, transaction PUT` | NOID@entry[0] | - |
| b-noid-collection-nonrest | `no id, collection` | - | - |
| b-noid-post-nonrest | `no id, transaction POST` | - | - |
| b-noid-put-nonrest | `no id, transaction PUT` | - | - |
| b-noid-collection-uuid | `no id, collection` | - | - |
| b-noid-post-uuid | `no id, transaction POST` | - | - |
| b-noid-put-uuid | `no id, transaction PUT` | - | - |
| b-noid-collection-oid | `no id, collection` | "OIDs must be valid (1.2.3)"@entry[0].fullUrl | - |
| b-noid-post-oid | `no id, transaction POST` | "OIDs must be valid (1.2.3)"@entry[0].fullUrl | - |
| b-noid-put-oid | `no id, transaction PUT` | "OIDs must be valid (1.2.3)"@entry[0].fullUrl | - |
| b-noid-collection-urnother | `no id, collection` | - | - |
| b-noid-post-urnother | `no id, transaction POST` | - | - |
| b-noid-put-urnother | `no id, transaction PUT` | - | - |
| b-noid-collection-custom | `no id, collection` | - | - |
| b-noid-post-custom | `no id, transaction POST` | - | - |
| b-noid-put-custom | `no id, transaction PUT` | - | - |
| b-noid-collection-rel | `no id, collection` | ABS@entry[0] | - |
| b-noid-post-rel | `no id, transaction POST` | ABS@entry[0] | - |
| b-noid-put-rel | `no id, transaction PUT` | ABS@entry[0] | - |
| b-noid-collection-none | `no id, collection` | R4,R4B: REQ@entry[0] / R5: REQ@entry[0]; bdl-15@Bundle | bdl-15@Bundle |
| b-noid-post-none | `no id, transaction POST` | - | - |
| b-noid-put-none | `no id, transaction PUT` | - | - |
| b-delete-transaction-rest | `DELETE, no resource` | - | - |
| b-delete-history-rest | `DELETE, no resource` | - | - |
| b-response-rest | `response only` | - | - |
| b-delete-transaction-rel | `DELETE, no resource` | ABS@entry[0] | - |
| b-delete-history-rel | `DELETE, no resource` | ABS@entry[0] | - |
| b-response-rel | `response only` | ABS@entry[0] | - |
| b-delete-transaction-none | `DELETE, no resource` | - | - |
| b-delete-history-none | `DELETE, no resource` | R4,R4B: REQ@entry[0] / R5: REQ@entry[0]; bdl-15@Bundle | bdl-15@Bundle |
| b-response-none | `response only` | - | - |
| b-delete-transaction-uuid | `DELETE, no resource` | - | - |
| b-delete-history-uuid | `DELETE, no resource` | - | - |
| b-response-uuid | `response only` | - | - |
| b-post-otherid | `POST, REST url with another id` | TYPEID@entry[0] | MISMATCH@entry[0] |
| b-put-otherid | `PUT, REST url with another id` | TYPEID@entry[0] | MISMATCH@entry[0] |
| b-post-rel | `POST, relative` | ABS@entry[0] | - |
| b-extid | `id with only an extension` | "Extensions are not allowed on Resource.id ('http://hl7.org/fhir/StructureDefinition/data-a"@entry[0].resource.id; "Invalid Resource id: Invalid Characters ('null')"@entry[0].resource.id; NOID@entry[0] | - |
| b-numid | `id is the JSON number 5` | "Error parsing JSON: the primitive value must be a string"@entry[0].resource.id | "Error parsing JSON: the primitive value must be a string"@entry[0].resource.id |
| b-numid-otherid | `id is the JSON number 5, url 6` | "Error parsing JSON: the primitive value must be a string"@entry[0].resource.id; TYPEID@entry[0] | "Error parsing JSON: the primitive value must be a string"@entry[0].resource.id; MISMATCH@entry[0] |
| b-badtype | `unknown resourceType` | R4,R4B: "Contained resource does not appear to be a FHIR resource (unknown name 'Widget')"@entry[0].resource; RES_ID_MISSING@entry[0].resource; bdl-5@entry[0] / R5: "Contained resource does not appear to be a FHIR resource (unknown name 'Widget')"@entry[0].resource; RES_ID_MISSING@entry[0].resource; bdl-3a@Bundle; bdl-5@entry[0] | R4,R4B: "Unknown resourceType 'Widget'"@entry[0].resource; bdl-5@entry[0] / R5: "Unknown resourceType 'Widget'"@entry[0].resource; bdl-3a@Bundle; bdl-5@entry[0] |
| b-notype | `no resourceType` | R4,R4B: "Unable to find resourceType property"@entry[0].resource; NOID@entry[0]; RES_ID_MISSING@entry[0].resource; bdl-5@entry[0] / R5: "Unable to find resourceType property"@entry[0].resource; NOID@entry[0]; RES_ID_MISSING@entry[0].resource; bdl-3a@Bundle; bdl-5@entry[0] | R4,R4B: "Missing 'resourceType' property"@entry[0].resource; bdl-5@entry[0] / R5: "Missing 'resourceType' property"@entry[0].resource; bdl-3a@Bundle; bdl-5@entry[0] |
| b-canonical-same | `canonical url == fullUrl, not REST, another id` | CANON@entry[0] | MISMATCH@entry[0] |
| b-canonical-rest | `canonical url == fullUrl, REST, same id` | - | - |
| c-none-collection | `no fullUrl` | R4,R4B: REQ@entry[0] / R5: REQ@entry[0]; bdl-15@Bundle | bdl-15@Bundle |
| c-rel-collection | `relative fullUrl` | ABS@entry[0] | - |
| c-none-searchset | `no fullUrl` | R4,R4B: "Example URLs are not allowed in this context (http://example.org/fhir/Patient)"@link[0].url; REQ@entry[0] / R5: "Example URLs are not allowed in this context (http://example.org/fhir/Patient)"@link[0].url; REQ@entry[0]; bdl-15@Bundle | bdl-15@Bundle |
| c-rel-searchset | `relative fullUrl` | "Example URLs are not allowed in this context (http://example.org/fhir/Patient)"@link[0].url; ABS@entry[0] | - |
| c-none-document | `no fullUrl` | R4,R4B: "Example URLs are not allowed in this context (http://example.org/ids)"@identifier.system; REQ@entry[0] / R5: "Example URLs are not allowed in this context (http://example.org/ids)"@identifier.system; REQ@entry[0]; bdl-15@Bundle | bdl-15@Bundle |
| c-rel-document | `relative fullUrl` | "Example URLs are not allowed in this context (http://example.org/ids)"@identifier.system; ABS@entry[0] | - |
| c-none-message | `no fullUrl` | R4,R4B: "Example URLs are not allowed in this context (http://example.org/e)"@entry[0].resource.event.ofType(uri); "Example URLs are not allowed in this context (http://example.org/s)"@entry[0].resource.source.endpoint; REQ@entry[0] / R5: "MessageHeader.event[x]: minimum required = 1, but only found 0 (from http://hl7.org/fhir/S"@entry[0].resource; "Unrecognized property 'endpoint'"@entry[0].resource.source; "Unrecognized property 'eventUri'"@entry[0].resource; REQ@entry[0]; bdl-15@Bundle; ele-1@entry[0].resource.source | R4,R4B: bdl-15@Bundle / R5: "Minimum cardinality of 'Bundle.entry[0].resource.event[x]' is 1, but found 0"@entry[0].resource.event[x]; "Unknown element 'endpoint'"@entry[0].resource.source.endpoint; "Unknown element 'eventUri'"@entry[0].resource.eventUri; bdl-15@Bundle; ele-1@entry[0].resource.source |
| c-rel-message | `relative fullUrl` | R4,R4B: "Example URLs are not allowed in this context (http://example.org/e)"@entry[0].resource.event.ofType(uri); "Example URLs are not allowed in this context (http://example.org/s)"@entry[0].resource.source.endpoint; ABS@entry[0] / R5: "MessageHeader.event[x]: minimum required = 1, but only found 0 (from http://hl7.org/fhir/S"@entry[0].resource; "Unrecognized property 'endpoint'"@entry[0].resource.source; "Unrecognized property 'eventUri'"@entry[0].resource; ABS@entry[0]; ele-1@entry[0].resource.source | R4,R4B: - / R5: "Minimum cardinality of 'Bundle.entry[0].resource.event[x]' is 1, but found 0"@entry[0].resource.event[x]; "Unknown element 'endpoint'"@entry[0].resource.source.endpoint; "Unknown element 'eventUri'"@entry[0].resource.eventUri; ele-1@entry[0].resource.source |
| c-none-history-PUT | `no fullUrl` | R4,R4B: REQ@entry[0] / R5: REQ@entry[0]; bdl-15@Bundle | bdl-15@Bundle |
| c-rel-history-PUT | `relative fullUrl` | ABS@entry[0] | - |
| c-none-history-POST | `no fullUrl` | REQ@entry[0] | - |
| c-rel-history-POST | `relative fullUrl` | ABS@entry[0] | - |
| c-none-transaction-PUT | `no fullUrl` | - | - |
| c-rel-transaction-PUT | `relative fullUrl` | ABS@entry[0] | - |
| c-none-transaction-POST | `no fullUrl` | - | - |
| c-rel-transaction-POST | `relative fullUrl` | ABS@entry[0] | - |
| c-none-transaction-response | `no fullUrl` | - | - |
| c-rel-transaction-response | `relative fullUrl` | ABS@entry[0] | - |
| c-none-batch-PUT | `no fullUrl` | - | - |
| c-rel-batch-PUT | `relative fullUrl` | ABS@entry[0] | - |
| c-none-batch-POST | `no fullUrl` | - | - |
| c-rel-batch-POST | `relative fullUrl` | ABS@entry[0] | - |
| c-none-batch-response | `no fullUrl` | - | - |
| c-rel-batch-response | `relative fullUrl` | ABS@entry[0] | - |
| c-searchset-outcome-none | `outcome with no id and no fullUrl` | R4,R4B: "Example URLs are not allowed in this context (http://example.org/fhir/Patient)"@link[0].url; REQ@entry[0] / R5: "Example URLs are not allowed in this context (http://example.org/fhir/Patient)"@link[0].url; REQ@entry[0]; bdl-15@Bundle | bdl-15@Bundle |
| c-notype | `Bundle.type null` | R4,R4B: "Bundle.type: minimum required = 1, but only found 0 (from http://hl7.org/fhir/StructureDef"@Bundle; ABS@entry[0]; bdl-10@Bundle; bdl-11@Bundle; bdl-12@Bundle; bdl-3@Bundle; bdl-4@Bundle; bdl-9@Bundle / R5: "Bundle.type: minimum required = 1, but only found 0 (from http://hl7.org/fhir/StructureDef"@Bundle; ABS@entry[0]; bdl-10@Bundle; bdl-11@Bundle; bdl-12@Bundle; bdl-13@Bundle; bdl-14@Bundle; bdl-18@Bundle; bdl-3b@Bundle; bdl-3c@Bundle; bdl-3d@Bundle; bdl-9@Bundle | R4,R4B: "Minimum cardinality of 'Bundle.type' is 1, but found 0"@type; bdl-10@Bundle; bdl-11@Bundle; bdl-12@Bundle; bdl-3@Bundle; bdl-4@Bundle; bdl-9@Bundle / R5: "Minimum cardinality of 'Bundle.type' is 1, but found 0"@type; bdl-10@Bundle; bdl-11@Bundle; bdl-12@Bundle; bdl-13@Bundle; bdl-14@Bundle; bdl-18@Bundle; bdl-3b@Bundle; bdl-3c@Bundle; bdl-3d@Bundle; bdl-9@Bundle |
| d-entry | `Bundle in Bundle.entry` | ABS@entry[0].resource.entry[0]; TYPEID@entry[0].resource.entry[1] | - |
| d-entry2 | `two levels` | ABS@entry[0].resource.entry[0].resource.entry[0]; TYPEID@entry[0].resource.entry[0].resource.entry[1] | - |
| d-parameters | `Bundle in Parameters` | ABS@Parameters.parameter[0].resource.entry[0]; TYPEID@Parameters.parameter[0].resource.entry[1] | - |
| d-parameters-part | `Bundle in a part` | ABS@Parameters.parameter[0].part[0].resource.entry[0]; TYPEID@Parameters.parameter[0].part[0].resource.entry[1] | - |
| d-entry-parameters | `Bundle in Parameters in a Bundle` | ABS@entry[0].resource.parameter[0].resource.entry[0]; TYPEID@entry[0].resource.parameter[0].resource.entry[1] | - |
| d-contained | `Bundle contained` | ABS@List.contained[0].entry[0]; TYPEID@List.contained[0].entry[1] | - |
| d-outcome | `Bundle in entry.response.outcome` | ABS@entry[0].response.outcome.entry[0]; TYPEID@entry[0].response.outcome.entry[1] | - |
| d-third | `only the third entry is wrong` | ABS@entry[2] | - |
| d-both-rules | `relative, other id, repeated` | ABS@entry[0]; ABS@entry[1]; bdl-7@Bundle | MISMATCH@entry[0]; MISMATCH@entry[1]; bdl-7@Bundle |
| d-metaprofile | `declares the core profile` | ABS@entry[0]; TYPEID@entry[1] | MISMATCH@entry[1] |
| e-patch-transaction-parameters | `PATCH, REST url, parameters` | NOID@entry[0] | - |
| e-patch-batch-parameters | `PATCH, REST url, parameters` | NOID@entry[0] | - |
| e-patch-transaction-binary | `PATCH, REST url, binary` | NOID@entry[0] | - |
| e-patch-batch-binary | `PATCH, REST url, binary` | NOID@entry[0] | - |
| e-patch-transaction-parameters-id | `PATCH, REST url, parameters-id` | TYPEID@entry[0] | MISMATCH@entry[0] |
| e-patch-batch-parameters-id | `PATCH, REST url, parameters-id` | TYPEID@entry[0] | MISMATCH@entry[0] |
| e-patch-transaction-binary-sameid | `PATCH, REST url, binary-sameid` | TYPEID@entry[0] | - |
| e-patch-batch-binary-sameid | `PATCH, REST url, binary-sameid` | TYPEID@entry[0] | - |
| e-put-conditional-noid | `conditional PUT, REST url, no id` | NOID@entry[0] | - |
| e-history-post-noid | `history POST, REST url, no id` | NOID@entry[0] | - |
| e-response-noid | `batch-response, REST url, no id` | NOID@entry[0] | - |
| e-patch-rel | `R5 http.html example, relative` | ABS@entry[0] | - |
| e-history-get-noid | `as the HRex 1.0.0 example` | R4,R4B: NOID@entry[0] / R5: NOID@entry[0]; bdl-3b@Bundle | R4,R4B: - / R5: bdl-3b@Bundle |
