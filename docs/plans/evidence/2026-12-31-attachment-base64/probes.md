## att-badpad
  HL7: Error @ A The base64 content in the data element is not valid base64: Input byte array has incorrect ending byte at 8
  GV: -
  GV 5.0.0: erro Value 'aGVsbG8=d29ybGQ=' does not match expected format for type base64Binary @A.data
## att-badpad2
  HL7: Error @ A The base64 content in the data element is not valid base64: Input byte array has incorrect ending byte at 4
  GV: -
  GV 5.0.0: erro Value 'QQ==QQ==' does not match expected format for type base64Binary @A.data
## att-both
  HL7: Error @ A Stated Attachment Size 99 does not match actual attachment size 11 // Error @ A The hash of the data did not match the data (stated: 'EfatjsUqKYSrqv18O1FlA3hcIHI=', actual: 'Kq5sNclPz7QV2+lfQIuc6R7oRu0=')
  GV: -
## att-data-url
  HL7: Error @ A Stated Attachment Size 99 does not match actual attachment size 11
  GV: -
## att-ext-data
  HL7: -
  GV: -
## att-hash-badpad
  HL7: Error @ A The base64 content in the hash element is not valid base64: Input byte array has incorrect ending byte at 8
  GV: -
  GV 5.0.0: erro Value 'aGVsbG8=d29ybGQ=' does not match expected format for type base64Binary @A.hash
## att-hash-hex
  HL7: Error @ A The hash of the data did not match the data (stated: '2aae6c35c94fcfb415dbe95f408b9ce91ee846ed', actual: 'Kq5sNclPz7QV2+lfQIuc6R7oRu0=')
  GV: -
## att-hash-short
  HL7: Error @ A The hash of the data did not match the data (stated: 'QUJD', actual: 'Kq5sNclPz7QV2+lfQIuc6R7oRu0=')
  GV: -
## att-hash-ws
  HL7: Warning @ A.hash Base64 encoded values SHOULD not contain any whitespace (per RFC 4648). Note that non-validating readers are encouraged to accept whitespace anyway
  HL7 5.0.0: Warning @ A.hash Base64 encoded content does not include any whitespace or line feeds (per the FHIR specification and RFC 4648). Readers should ignore whitespace, but it 
  GV: erro Value 'Kq5sNclPz7 QV2+lfQIuc6R7oRu0=' does not match expected format for type base64Binary @A.hash
## att-hash
  HL7: Error @ A The hash of the data did not match the data (stated: 'EfatjsUqKYSrqv18O1FlA3hcIHI=', actual: 'Kq5sNclPz7QV2+lfQIuc6R7oRu0=')
  GV: -
## att-nbsp
  HL7: Error @ A The base64 content in the data element is not valid base64: Illegal base64 character -60 // Warning @ A.data Base64 encoded values SHOULD not contain any whitespace (per RFC 4648). Note that non-validating readers are encouraged to accept whitespace anyway
  HL7 5.0.0: Error @ A The base64 content in the data element is not valid base64: Illegal base64 character -60 // Warning @ A.data Base64 encoded content does not include any whitespace or line feeds (per the FHIR specification and RFC 4648). Readers should ignore whitespace, but it 
  GV: erro Value 'aGVs bG8g' does not match expected format for type base64Binary @A.data
## att-noncanon
  HL7: -
  GV: -
## att-none
  HL7: -
  GV: -
## att-nopad
  HL7: Error @ A.data The value 'QQ' is not a valid Base64 value
  GV: erro Value 'QQ' does not match expected format for type base64Binary @A.data
## att-ok
  HL7: -
  GV: -
## att-pad-mid1
  HL7: Error @ A The base64 content in the data element is not valid base64: Last unit does not have enough valid bits
  GV: -
  GV 5.0.0: erro Value 'Q=Q=' does not match expected format for type base64Binary @A.data
## att-pad3
  HL7: Error @ A The base64 content in the data element is not valid base64: Last unit does not have enough valid bits
  GV: -
  GV 5.0.0: erro Value 'Q===' does not match expected format for type base64Binary @A.data
## att-pad4
  HL7: Error @ A The base64 content in the data element is not valid base64: Input byte array has wrong 4-byte ending unit
  GV: -
  GV 5.0.0: erro Value '====' does not match expected format for type base64Binary @A.data
## att-size
  HL7: Error @ A Stated Attachment Size 99 does not match actual attachment size 11
  GV: -
## att-size0
  HL7: Error @ A Stated Attachment Size 0 does not match actual attachment size 11
  GV: -
## att-url-only
  HL7: Warning @ A Error fetching the content: Attachment content cannot be checked because there was an error accessing http://example.org/x: Refusing to fetch from non-https U
  GV: -
## att-urlsafe
  HL7: Error @ A.data The value 'ab-_' is not a valid Base64 value
  GV: erro Value 'ab-_' does not match expected format for type base64Binary @A.data
## att-ws-mid
  HL7: Warning @ A.data Base64 encoded values SHOULD not contain any whitespace (per RFC 4648). Note that non-validating readers are encouraged to accept whitespace anyway
  HL7 5.0.0: Warning @ A.data Base64 encoded content does not include any whitespace or line feeds (per the FHIR specification and RFC 4648). Readers should ignore whitespace, but it 
  GV: -
  GV 5.0.0: erro Value 'aGVs bG8g
d29ybGQ=' does not match expected format for type base64Binary @A.data
## att-ws-odd
  HL7: Warning @ A.data Base64 encoded values SHOULD not contain any whitespace (per RFC 4648). Note that non-validating readers are encouraged to accept whitespace anyway
  HL7 5.0.0: Warning @ A.data Base64 encoded content does not include any whitespace or line feeds (per the FHIR specification and RFC 4648). Readers should ignore whitespace, but it 
  GV: erro Value 'aG VsbG8gd29ybGQ=' does not match expected format for type base64Binary @A.data
## att-ws-only
  HL7: -
  GV: erro Value '  ' does not match expected format for type base64Binary @A.data
## att-ws-pad
  HL7: Warning @ A.data Base64 encoded values SHOULD not contain any whitespace (per RFC 4648). Note that non-validating readers are encouraged to accept whitespace anyway
  HL7 5.0.0: Warning @ A.data Base64 encoded content does not include any whitespace or line feeds (per the FHIR specification and RFC 4648). Readers should ignore whitespace, but it 
  GV: erro Value 'QQ= =' does not match expected format for type base64Binary @A.data
## att-ws-tab
  HL7: Warning @ A.data Base64 encoded values SHOULD not contain any whitespace (per RFC 4648). Note that non-validating readers are encouraged to accept whitespace anyway
  HL7 5.0.0: Warning @ A.data Base64 encoded content does not include any whitespace or line feeds (per the FHIR specification and RFC 4648). Readers should ignore whitespace, but it 
  GV: -
  GV 5.0.0: erro Value '	aGVsbG8gd29ybGQ= ' does not match expected format for type base64Binary @A.data
## bin-badpad
  HL7: -
  GV: -
  GV 5.0.0: erro Value 'aGVsbG8=d29ybGQ=' does not match expected format for type base64Binary @Binary.data
## bin-ok
  HL7: -
  GV: -
## bin-ws
  HL7: Warning @ Binary.data Base64 encoded values SHOULD not contain any whitespace (per RFC 4648). Note that non-validating readers are encouraged to accept whitespace anyway
  HL7 5.0.0: Warning @ Binary.data Base64 encoded content does not include any whitespace or line feeds (per the FHIR specification and RFC 4648). Readers should ignore whitespace, bu
  GV: -
  GV 5.0.0: erro Value 'aGVs bG8g' does not match expected format for type base64Binary @Binary.data
## ext64-badpad
  HL7: -
  GV: -
  GV 5.0.0: erro Value 'aGVsbG8=d29ybGQ=' does not match expected format for type base64Binary @Patient.extension[0].valueBase64Binary
## ext64-ok
  HL7: -
  GV: -
## ext64-ws
  HL7: Warning @ Patient.extension[0].value.ofType(base64Binary) Base64 encoded values SHOULD not contain any whitespace (per RFC 4648). Note that non-validating readers are enc
  HL7 5.0.0: Warning @ Patient.extension[0].value.ofType(base64Binary) Base64 encoded content does not include any whitespace or line feeds (per the FHIR specification and RFC 4648). 
  GV: -
  GV 5.0.0: erro Value 'aGVs bG8g' does not match expected format for type base64Binary @Patient.extension[0].valueBase64Binary
## extatt-size
  HL7: Error @ Patient.extension[0].value.ofType(Attachment) Stated Attachment Size 99 does not match actual attachment size 11
  GV: -
## tc-bad-char
  HL7: Error @ A The base64 content in the data element is not valid base64: Illegal base64 character 21 // Warning @ A.data Base64 encoded values SHOULD not contain any whitespace (per RFC 4648). Note that non-validating readers are encouraged to accept whitespace anyway
  HL7 5.0.0: Error @ A The base64 content in the data element is not valid base64: Illegal base64 character 21 // Warning @ A.data Base64 encoded content does not include any whitespace or line feeds (per the FHIR specification and RFC 4648). Readers should ignore whitespace, but it 
  GV: erro Value 'VGhpcyBpcyB0aGUgY29udGVudCBvZi!BhIHRlc3QgYXR0YW...' does not match expected format  @A.data
## tc-bad-length
  HL7: Error @ A.data The value '(snip)' is not a valid Base64 value
  GV: erro Value 'VGhpcyBpcyB0aGUgY29udGVudCBvZiBhIHRlc3QgYXR0YWN...' does not match expected format  @A.data
## tc-bad-padding
  HL7: Error @ A The base64 content in the data element is not valid base64: Input byte array has incorrect ending byte at 56 // Warning @ A.data Base64 encoded values SHOULD not contain any whitespace (per RFC 4648). Note that non-validating readers are encouraged to accept whitespace anyway
  HL7 5.0.0: Error @ A The base64 content in the data element is not valid base64: Input byte array has incorrect ending byte at 56 // Warning @ A.data Base64 encoded content does not include any whitespace or line feeds (per the FHIR specification and RFC 4648). Readers should ignore whitespace, but it 
  GV: -
  GV 5.0.0: erro Value 'VGhpcyBpcyB0aGUgY29udGVudCBvZiBhIHRlc3QgYXR0YWN...' does not match expected format  @A.data
## tc-clean
  HL7: -
  GV: -
## tc-linebreaks
  HL7: Warning @ A.data Base64 encoded values SHOULD not contain any whitespace (per RFC 4648). Note that non-validating readers are encouraged to accept whitespace anyway
  HL7 5.0.0: Warning @ A.data Base64 encoded content does not include any whitespace or line feeds (per the FHIR specification and RFC 4648). Readers should ignore whitespace, but it 
  GV: -
  GV 5.0.0: erro Value 'VGhpcyBpcyB0aGUgY29udGVudCBvZiBhIHRlc3QgYXR0YWN...' does not match expected format  @A.data
## tc-spaces
  HL7: Warning @ A.data Base64 encoded values SHOULD not contain any whitespace (per RFC 4648). Note that non-validating readers are encouraged to accept whitespace anyway
  HL7 5.0.0: Warning @ A.data Base64 encoded content does not include any whitespace or line feeds (per the FHIR specification and RFC 4648). Readers should ignore whitespace, but it 
  GV: -
  GV 5.0.0: erro Value ' VGhpcyBpcyB0aGUgY29u dGVudCBvZiBhIHRlc3Qg	YXR0...' does not match expected format  @A.data
## tc-wrong-hash
  HL7: Error @ A The hash of the data did not match the data (stated: 'LEZwlbCg5nvlH2vQD4DLIRiEbdw=', actual: '0TUjD0LsI0HVJR71SRAloD71d+o=') // Warning @ A.data Base64 encoded values SHOULD not contain any whitespace (per RFC 4648). Note that non-validating readers are encouraged to accept whitespace anyway
  HL7 5.0.0: Error @ A The hash of the data did not match the data (stated: 'LEZwlbCg5nvlH2vQD4DLIRiEbdw=', actual: '0TUjD0LsI0HVJR71SRAloD71d+o=') // Warning @ A.data Base64 encoded content does not include any whitespace or line feeds (per the FHIR specification and RFC 4648). Readers should ignore whitespace, but it 
  GV: -
  GV 5.0.0: erro Value 'VGhpcyBpcyB0aGUgY29udGVudCBvZiBhIHRlc3QgYXR0YWN...' does not match expected format  @A.data
## tc-wrong-size
  HL7: Error @ A Stated Attachment Size 999 does not match actual attachment size 116 // Warning @ A.data Base64 encoded values SHOULD not contain any whitespace (per RFC 4648). Note that non-validating readers are encouraged to accept whitespace anyway
  HL7 5.0.0: Error @ A Stated Attachment Size 999 does not match actual attachment size 116 // Warning @ A.data Base64 encoded content does not include any whitespace or line feeds (per the FHIR specification and RFC 4648). Readers should ignore whitespace, but it 
  GV: -
  GV 5.0.0: erro Value 'VGhpcyBpcyB0aGUgY29udGVudCBvZiBhIHRlc3QgYXR0YWN...' does not match expected format  @A.data
