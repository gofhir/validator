# Increment A: mutations

`mutations.py <work dir>`, from the repository root: one fault at a time through `go test -overlay`.

| Fault | Detected by | Result |
|---|---|---|
| exclude forgotten | TestSystemURIProbes | detected |
| only the root | TestSystemURIProbes | detected |
| contained skipped | TestSystemURIProbes | detected |
| fragment accepted | TestSystemURIProbes | detected |
| fragment hint dropped | TestSystemURIMessages | detected |
| upper case not a scheme | TestScheme | detected |
| underscore in a scheme | TestScheme | detected |
| digit starts a scheme | TestScheme | detected |
| empty scheme | TestScheme | detected |
| mailto: rejected | TestSystemURIProbes | detected |
| url of any resource | TestSystemURIProbes | detected |
| Contract skipped | TestSystemURIProbes | detected |
| Composition skipped | TestSystemURIProbes | detected |
| ResearchStudy skipped | TestSystemURIProbes | detected |
| canonical resources skipped | TestSystemURIProbes | detected |
| url with no element judged | TestSystemURIProbes | detected |
| contains forgotten | TestSystemURIProbes | detected |
| only the first level of contains | TestSystemURIProbes | detected |
| compose left on the path | TestSystemURIProbes | detected |
| contains item left on the path | TestSystemURIPositions | detected |
| single object skipped | TestResourceRulesSingleObjectForAnArray | detected |
| the rules run for each profile | TestSystemURIOncePerResource | detected |
| conformance check does not judge | TestSystemURIOncePerResource | detected |
| a check keeps the walk that reached it | TestSystemURIOncePerResource | detected |
| mark shared with the extensions | TestSystemURIProbes | detected |
| IDs swapped | TestSystemURIProbes | detected |

Two faults survived when first run, and got a test: "single object skipped" (the validator wraps a single object before
the rules see it, so only a direct caller of `pkg/typerules` reaches that case) and "contains item left on the path"
(no probe had two sibling `contains`).
