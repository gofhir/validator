# Increment A against HL7 7.0.11

Output of `compare.py <gofhir-validator binary> <work dir>`, on the findings of the families of #303 and #302 only: other rules (the `dom-3` of R5 on the contained control, plan section 4) are not compared. The other differences, of other increments and of what the plan does not ask, are counted in `expected-differences-A.json`.

Probes: 358 in each of 3 versions; findings in both: 113; differences: 903

| Only in | Reason | Finding | R4 / R4B / R5 | Probes |
|---|---|---|---|---|
| HL7 | RFC 3986 3.1: it has a scheme | ABS-SYS error | 8 / 8 / 8 | f-include-scheme, i-sys-dash, i-sys-drive, i-sys-schemeonly, i-sys-upper, m-sys-bare, m-sys-http, m-sys-mailto |
| HL7 | RFC 3986 3.1: it has a scheme | ABS-URL error | 8 / 8 / 8 | f-url-scheme, i-url-dash, i-url-drive, i-url-schemeonly, i-url-upper, m-url-bare, m-url-http, m-url-mailto |
| HL7 | RFC 3986 3.1: it has a scheme, which HL7 does not recognise (`URN:`), on a `canonical` | ABS-CANON error | 2 / 2 / 2 | f-canonical-scheme, q-can-upperurn |
| HL7 | own issue: relative `canonical` | ABS-CANON error | 3 / 3 / 3 | i-valueset-path, s-relative, u-reldef |
| library | "An absolute URI": HL7 does not check `contains.system` | ABS-SYS error | 1 / 1 / 1 | i-contains-bare |
| library | RFC 3986 3.1: no `_` in a scheme | ABS-SYS error | 1 / 1 / 1 | i-sys-under |
| library | RFC 3986 3.1: no `_` in a scheme | ABS-URL error | 1 / 1 / 1 | i-url-under |
| library | canonical identifier: HL7 does not check it | ABS-URL error | 3 / 3 / 5 | e-study-rel, k-contract-bare, k-contract-rel, u-contract-path, y-comp-rel |
