# Harmattan's report: 45 cases that HL7 rejects and gofhir accepts (#295 to #310)

Comparison by Ifeanyi Ikechukwu ([comment in #253](https://github.com/gofhir/validator/issues/253#issuecomment-8254233701)): 270 R4 cases of `FHIR/fhir-test-cases`
at `7565d478`, against the stored HL7 results. 156 accepted by both, 69 rejected by both, 45 that only HL7 rejects and **none that only gofhir rejects**.

**Checked (2026-12-31):** at `60747a87` the 45 still get no error. The HL7 errors were read in `validator/outcomes/java` of that commit. Neither the run of the 270
nor the one with HL7 7.0.11, the version the report used, was repeated.

## Order

One increment at a time, each with its plan and its PR.

| # | Issues | What | Basis read |
|---|---|---|---|
| 1 | #295, #298 | `size` and `hash` of an Attachment, padding in the middle of base64 | `Attachment.size`: "The number of bytes of data that make up this attachment (before base64 encoding, if that is done)"; `hash`: "calculated on the data prior to base64 encoding". datatypes.html cites RFC 4648; the regex of R4 and R4B admits `=` anywhere, that of R5 does not |
| 2 | #297 | `Bundle.entry.fullUrl` | "The Absolute URL for the resource"; "if the fullUrl does look like a RESTful server URL […] the 'id' portion of the fullUrl SHALL end with the Resource.id" |
| 3 | #304 | Maximum length of a string | `string.value` has `maxLength` 1048576 in the three versions; "1MB (1024*1024 characters)" in R4, characters in R5 too. No code that reads `maxLength` was found: it is probably missing for every string, not only `Element.id` |
| 4 | #296 | A position empty in both a repeated primitive and its `_x` | json.html only says that nulls align the arrays; R4 adds that "objects and arrays are never empty". The rule is not written for this case: decided in the plan |
| 5 | #303, #302 | Absolute URIs in ValueSet; CodeSystem supplements and properties | `compose.include.system`: "An absolute URI"; `ValueSet.url`: "An absolute URI". The rest is still to be read |
| 6 | #305, #300, #307, #301, #299 | P2 that may need a fix | To be evaluated. The report itself found no R4 rule for the repeated relation of #301 |
| 7 | #306, #309, #308, #310 | External terminology, extensions not loaded, signatures: mostly deciding and documenting | The report counts 11 of the 45 that depend on a code list or an extension that is not loaded |
