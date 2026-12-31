What HL7 7.0.11 gave for every case of pkg/validator/testdata/attachment_base64/cases.jsonl (`-tx n/a`, with profiles.jsonl). A version is listed only when its result differs from the one before.

## _hash
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_B64_DECODE_FAIL @Patient.photo[0] :: The base64 content in the hash element is not valid base64: Cannot invoke "String.length()" bec
## att-badpad
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_B64_DECODE_FAIL @Patient.photo[0] :: The base64 content in the data element is not valid base64: Input byte array has incorrect endi
## att-badpad2
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_B64_DECODE_FAIL @Patient.photo[0] :: The base64 content in the data element is not valid base64: Input byte array has incorrect endi
## att-both
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.photo[0] :: Stated Attachment Size 99 does not match actual attachment size 11
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_HASH_MISMATCH @Patient.photo[0] :: The hash of the data did not match the data (stated: 'EfatjsUqKYSrqv18O1FlA3hcIHI=', actual: 'K
## att-data-url
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.photo[0] :: Stated Attachment Size 99 does not match actual attachment size 11
## att-ext-data
  4.0.1
      -
## att-hash
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_HASH_MISMATCH @Patient.photo[0] :: The hash of the data did not match the data (stated: 'EfatjsUqKYSrqv18O1FlA3hcIHI=', actual: 'K
## att-hash-badpad
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_B64_DECODE_FAIL @Patient.photo[0] :: The base64 content in the hash element is not valid base64: Input byte array has incorrect endi
## att-hash-hex
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_HASH_MISMATCH @Patient.photo[0] :: The hash of the data did not match the data (stated: '2aae6c35c94fcfb415dbe95f408b9ce91ee846ed'
## att-hash-short
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_HASH_MISMATCH @Patient.photo[0] :: The hash of the data did not match the data (stated: 'QUJD', actual: 'Kq5sNclPz7QV2+lfQIuc6R7oR
## att-hash-ws
  4.0.1
      -
## att-nbsp
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_B64_DECODE_FAIL @Patient.photo[0] :: The base64 content in the data element is not valid base64: Illegal base64 character -60
## att-noncanon
  4.0.1
      -
## att-none
  4.0.1
      -
## att-nopad
  4.0.1
      erro/invalid Type_Specific_Checks_DT_Base64_Valid @Patient.photo[0].data :: The value 'QQ' is not a valid Base64 value
## att-ok
  4.0.1
      -
## att-pad-mid1
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_B64_DECODE_FAIL @Patient.photo[0] :: The base64 content in the data element is not valid base64: Last unit does not have enough vali
## att-pad3
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_B64_DECODE_FAIL @Patient.photo[0] :: The base64 content in the data element is not valid base64: Last unit does not have enough vali
## att-pad4
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_B64_DECODE_FAIL @Patient.photo[0] :: The base64 content in the data element is not valid base64: Input byte array has wrong 4-byte e
## att-size
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.photo[0] :: Stated Attachment Size 99 does not match actual attachment size 11
## att-size0
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.photo[0] :: Stated Attachment Size 0 does not match actual attachment size 11
## att-url-only
  4.0.1
      warn/structure None @Patient.photo[0] :: Error fetching the content: Attachment content cannot be checked because there was an error acc
## att-urlsafe
  4.0.1
      erro/invalid Type_Specific_Checks_DT_Base64_Valid @Patient.photo[0].data :: The value 'ab-_' is not a valid Base64 value
## att-ws-mid
  4.0.1
      -
## att-ws-odd
  4.0.1
      -
## att-ws-only
  4.0.1
      -
## att-ws-pad
  4.0.1
      -
## att-ws-tab
  4.0.1
      -
## bin-badpad
  4.0.1
      -
## bin-ok
  4.0.1
      -
## bin-ws
  4.0.1
      -
## conf-artifact-layers-size
  4.0.1
      erro/structure Validation_VAL_Profile_NoMatch @Patient.extension[0].value.ofType(RelatedArtifact) :: Unable to find a match for the specified profile among choices: https://review.gofhir.test/Stru
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.extension[0].value.ofType(RelatedArtifact).document :: Stated Attachment Size 99 does not match actual attachment size 11 (validating against https://
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.extension[0].value.ofType(RelatedArtifact).document :: Stated Attachment Size 99 does not match actual attachment size 11 (validating against https://
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.extension[0].value.ofType(RelatedArtifact).document :: Stated Attachment Size 99 does not match actual attachment size 11
## conf-below-hash
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_HASH_MISMATCH @Patient.extension[0].value.ofType(Attachment) :: The hash of the data did not match the data (stated: 'EfatjsUqKYSrqv18O1FlA3hcIHI=', actual: 'K
      erro/invalid Validation_VAL_Profile_NotSlice @Patient.extension[0] :: This element does not match any known slice defined in the profile https://review.gofhir.test/S
      erro/structure Validation_VAL_Profile_Minimum_SLICE_EXT @Patient :: Slice 'Patient.extension:loose' for extension 'https://review.gofhir.test/StructureDefinition/e
## conf-below-nopad
  4.0.1
      erro/invalid Type_Specific_Checks_DT_Base64_Valid @Patient.extension[0].value.ofType(Attachment).data :: The value 'QQ' is not a valid Base64 value
## conf-below-ok
  4.0.1
      -
## conf-below-pad
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_B64_DECODE_FAIL @Patient.extension[0].value.ofType(Attachment) :: The base64 content in the data element is not valid base64: Input byte array has incorrect endi
      erro/invalid Validation_VAL_Profile_NotSlice @Patient.extension[0] :: This element does not match any known slice defined in the profile https://review.gofhir.test/S
      erro/structure Validation_VAL_Profile_Minimum_SLICE_EXT @Patient :: Slice 'Patient.extension:loose' for extension 'https://review.gofhir.test/StructureDefinition/e
## conf-below-size
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.extension[0].value.ofType(Attachment) :: Stated Attachment Size 99 does not match actual attachment size 11
      erro/invalid Validation_VAL_Profile_NotSlice @Patient.extension[0] :: This element does not match any known slice defined in the profile https://review.gofhir.test/S
      erro/structure Validation_VAL_Profile_Minimum_SLICE_EXT @Patient :: Slice 'Patient.extension:loose' for extension 'https://review.gofhir.test/StructureDefinition/e
## conf-gate-size
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Bundle.entry[0].resource/*Patient/p*/.photo[0] :: Stated Attachment Size 99 does not match actual attachment size 11
      erro/invalid Validation_VAL_Profile_NotSlice @Bundle.entry[0] :: This element does not match any known slice defined in the profile https://review.gofhir.test/S
      erro/structure Validation_VAL_Profile_Minimum_SLICE @Bundle :: Slice 'Bundle.entry:p': a matching slice is required, but not found (from https://review.gofhir
## conf-layers-hash
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_HASH_MISMATCH @Patient.extension[0].value.ofType(Attachment) :: The hash of the data did not match the data (stated: 'EfatjsUqKYSrqv18O1FlA3hcIHI=', actual: 'K
      warn/structure Validation_VAL_Profile_MultipleMatches @Patient.extension[0].value.ofType(Attachment) :: Found multiple matching profiles among 2 choices: https://review.gofhir.test/StructureDefinitio
## conf-layers-nopad
  4.0.1
      -
## conf-layers-ok
  4.0.1
      warn/structure Validation_VAL_Profile_MultipleMatches @Patient.extension[0].value.ofType(Attachment) :: Found multiple matching profiles among 2 choices: https://review.gofhir.test/StructureDefinitio
## conf-layers-pad
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_B64_DECODE_FAIL @Patient.extension[0].value.ofType(Attachment) :: The base64 content in the data element is not valid base64: Input byte array has incorrect endi
      warn/structure Validation_VAL_Profile_MultipleMatches @Patient.extension[0].value.ofType(Attachment) :: Found multiple matching profiles among 2 choices: https://review.gofhir.test/StructureDefinitio
## conf-layers-size
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.extension[0].value.ofType(Attachment) :: Stated Attachment Size 99 does not match actual attachment size 11
      warn/structure Validation_VAL_Profile_MultipleMatches @Patient.extension[0].value.ofType(Attachment) :: Found multiple matching profiles among 2 choices: https://review.gofhir.test/StructureDefinitio
## conf-self-hash
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_HASH_MISMATCH @Patient.photo[0] :: The hash of the data did not match the data (stated: 'EfatjsUqKYSrqv18O1FlA3hcIHI=', actual: 'K
## conf-self-nopad
  4.0.1
      erro/invalid Type_Specific_Checks_DT_Base64_Valid @Patient.photo[0].data :: The value 'QQ' is not a valid Base64 value
## conf-self-ok
  4.0.1
      -
## conf-self-pad
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_B64_DECODE_FAIL @Patient.photo[0] :: The base64 content in the data element is not valid base64: Input byte array has incorrect endi
## conf-self-size
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.photo[0] :: Stated Attachment Size 99 does not match actual attachment size 11
## data-array
  4.0.1
      erro/invalid None @Patient.photo[0].data :: This property must be a simple value, not an Array (data at Patient.photo[0].data)
## data-bool
  4.0.1
      erro/invalid None @Patient.photo[0].data :: Error parsing JSON: the primitive value must be a string
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.photo[0] :: Stated Attachment Size 99 does not match actual attachment size 3
## data-both
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.photo[0] :: Stated Attachment Size 99 does not match actual attachment size 11
## data-null
  4.0.1
      erro/invalid None @Patient.photo[0].data :: This property must be a simple value, not a Null (data at Patient.photo[0].data)
## data-num-hash
  4.0.1
      erro/invalid None @Patient.photo[0].data :: Error parsing JSON: the primitive value must be a string
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_HASH_MISMATCH @Patient.photo[0] :: The hash of the data did not match the data (stated: 'QUJD', actual: 'ARWxY8+TP3LseIcAx7XJmt45E
## data-num-ok
  4.0.1
      erro/invalid None @Patient.photo[0].data :: Error parsing JSON: the primitive value must be a string
## data-num-size
  4.0.1
      erro/invalid None @Patient.photo[0].data :: Error parsing JSON: the primitive value must be a string
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.photo[0] :: Stated Attachment Size 9 does not match actual attachment size 3
## empty
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.photo[0] :: Stated Attachment Size 1 does not match actual attachment size 0
      erro/invariant http://hl7.org/fhir/StructureDefinition/Element#ele-1 @Patient.photo[0].data :: Constraint failed: ele-1: 'All FHIR elements must have a @value or children' (defined in http:/
      erro/invalid Type_Specific_Checks_DT_Primitive_NotEmpty @Patient.photo[0].data :: value cannot be empty
  4.3.0
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.photo[0] :: Stated Attachment Size 1 does not match actual attachment size 0
      erro/invariant http://hl7.org/fhir/StructureDefinition/Element#ele-1 @Patient.photo[0].data :: Constraint failed: ele-1: 'All FHIR elements must have a @value or children' (defined in http:/
      erro/invalid Type_Specific_Checks_DT_Primitive_NotEmpty @Patient.photo[0].data :: value cannot be empty
      erro/invariant http://hl7.org/fhir/StructureDefinition/Element#ele-1 @Patient.photo[0].data :: Constraint failed: ele-1: 'All FHIR elements must have a @value or children unless an empty Par
  5.0.0
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.photo[0] :: Stated Attachment Size 1 does not match actual attachment size 0
      erro/invariant http://hl7.org/fhir/StructureDefinition/Element#ele-1 @Patient.photo[0].data :: Constraint failed: ele-1: 'All FHIR elements must have a @value or children' (defined in http:/
      erro/invalid Type_Specific_Checks_DT_Primitive_NotEmpty @Patient.photo[0].data :: value cannot be empty
## ext64-badpad
  4.0.1
      -
## ext64-ok
  4.0.1
      -
## ext64-ws
  4.0.1
      -
## extatt-size
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.extension[0].value.ofType(Attachment) :: Stated Attachment Size 99 does not match actual attachment size 11
## hash-QU-size
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.photo[0] :: Stated Attachment Size 99 does not match actual attachment size 11
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_HASH_MISMATCH @Patient.photo[0] :: The hash of the data did not match the data (stated: 'QU', actual: 'Kq5sNclPz7QV2+lfQIuc6R7oRu0
      erro/invalid Type_Specific_Checks_DT_Base64_Valid @Patient.photo[0].hash :: The value 'QU' is not a valid Base64 value
## hash-empty
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_HASH_MISMATCH @Patient.photo[0] :: The hash of the data did not match the data (stated: '', actual: 'Kq5sNclPz7QV2+lfQIuc6R7oRu0='
      erro/invariant http://hl7.org/fhir/StructureDefinition/Element#ele-1 @Patient.photo[0].hash :: Constraint failed: ele-1: 'All FHIR elements must have a @value or children' (defined in http:/
      erro/invalid Type_Specific_Checks_DT_Primitive_NotEmpty @Patient.photo[0].hash :: value cannot be empty
  4.3.0
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_HASH_MISMATCH @Patient.photo[0] :: The hash of the data did not match the data (stated: '', actual: 'Kq5sNclPz7QV2+lfQIuc6R7oRu0='
      erro/invariant http://hl7.org/fhir/StructureDefinition/Element#ele-1 @Patient.photo[0].hash :: Constraint failed: ele-1: 'All FHIR elements must have a @value or children' (defined in http:/
      erro/invalid Type_Specific_Checks_DT_Primitive_NotEmpty @Patient.photo[0].hash :: value cannot be empty
      erro/invariant http://hl7.org/fhir/StructureDefinition/Element#ele-1 @Patient.photo[0].hash :: Constraint failed: ele-1: 'All FHIR elements must have a @value or children unless an empty Par
  5.0.0
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_HASH_MISMATCH @Patient.photo[0] :: The hash of the data did not match the data (stated: '', actual: 'Kq5sNclPz7QV2+lfQIuc6R7oRu0='
      erro/invariant http://hl7.org/fhir/StructureDefinition/Element#ele-1 @Patient.photo[0].hash :: Constraint failed: ele-1: 'All FHIR elements must have a @value or children' (defined in http:/
      erro/invalid Type_Specific_Checks_DT_Primitive_NotEmpty @Patient.photo[0].hash :: value cannot be empty
## hash-long
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_HASH_MISMATCH @Patient.photo[0] :: The hash of the data did not match the data (stated: 'Kq5sNclPz7QV2+lfQIuc6R7oRu0AAAAA', actual
## hash-num
  4.0.1
      erro/invalid None @Patient.photo[0].hash :: Error parsing JSON: the primitive value must be a string
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_HASH_MISMATCH @Patient.photo[0] :: The hash of the data did not match the data (stated: '1234', actual: 'bc1M4j2I4u6VaLpUbAB8Y9kTH
## hash-ws-group
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_HASH_MISMATCH @Patient.photo[0] :: The hash of the data did not match the data (stated: 'Kq5s Nclp z7QV2+lfQIuc6R7oRu0=', actual: 
## hash-ws-group-ok
  4.0.1
      -
## hash-ws-only
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_HASH_MISMATCH @Patient.photo[0] :: The hash of the data did not match the data (stated: '  ', actual: 'Kq5sNclPz7QV2+lfQIuc6R7oRu0
## int-1_0
  4.0.1
      erro/invalid Type_Specific_Checks_DT_Integer_Valid @Patient.multipleBirth.ofType(integer) :: The value '1.0' is not a valid integer
## noncanon-hash
  4.0.1
      -
## only-_data
  4.0.1
      -
## only-_hash
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_B64_DECODE_FAIL @Patient.photo[0] :: The base64 content in the hash element is not valid base64: Cannot invoke "String.length()" bec
## only-_hash-size
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_B64_DECODE_FAIL @Patient.photo[0] :: The base64 content in the hash element is not valid base64: Cannot invoke "String.length()" bec
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.photo[0] :: Stated Attachment Size 99 does not match actual attachment size 11
## only-_size
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_INVALID @Patient.photo[0] :: Stated Attachment Size null is not valid
## only-_size-hash
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_INVALID @Patient.photo[0] :: Stated Attachment Size null is not valid
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_HASH_MISMATCH @Patient.photo[0] :: The hash of the data did not match the data (stated: 'EfatjsUqKYSrqv18O1FlA3hcIHI=', actual: 'K
## pos-array
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.photo[1] :: Stated Attachment Size 99 does not match actual attachment size 11
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_HASH_MISMATCH @Patient.photo[2] :: The hash of the data did not match the data (stated: 'EfatjsUqKYSrqv18O1FlA3hcIHI=', actual: 'K
## pos-attachment-extension
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.photo[0].extension[0].value.ofType(Attachment) :: Stated Attachment Size 99 does not match actual attachment size 11
## pos-bundle
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Bundle.entry[0].resource/*Patient/null*/.photo[0] :: Stated Attachment Size 99 does not match actual attachment size 11
## pos-contained
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.contained[0]/*Practitioner/o*/.photo[0] :: Stated Attachment Size 99 does not match actual attachment size 11
## pos-ext-defined
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.extension[0].value.ofType(Attachment) :: Stated Attachment Size 99 does not match actual attachment size 11
## pos-parameters
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Parameters.parameter[0].value.ofType(Attachment) :: Stated Attachment Size 99 does not match actual attachment size 11
## pos-parameters-part
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Parameters.parameter[0].part[0].value.ofType(Attachment) :: Stated Attachment Size 99 does not match actual attachment size 11
## pos-parameters-resource
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Parameters.parameter[0].resource/*Patient/null*/.photo[0] :: Stated Attachment Size 99 does not match actual attachment size 11
## pos-primitive-extension
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.birthDate.extension[0].value.ofType(Attachment) :: Stated Attachment Size 99 does not match actual attachment size 11
## pos-single-for-array
  4.0.1
      erro/invalid None @Patient.photo :: The property photo must be a JSON Array, not an Object (at Patient)
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.photo[0] :: Stated Attachment Size 99 does not match actual attachment size 11
## pos-two-profiles
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.photo[0] :: Stated Attachment Size 99 does not match actual attachment size 11
## report-attachment-with-wrong-size
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Media.content :: Stated Attachment Size 100 does not match actual attachment size 14
  5.0.0
      MISS/  @ :: 
## sib-b64
  4.0.1
      -
## sib-bool
  4.0.1
      erro/invalid None @Patient.birthDate.extension[0].value[x] :: Error parsing JSON: the primitive value must be a boolean
      erro/invalid Type_Specific_Checks_DT_Boolean_Value @Patient.birthDate.extension[0].value.ofType(boolean) :: Boolean values must be 'true' or 'false'
## sib-code
  4.0.1
      erro/invalid Type_Specific_Checks_DT_Code_WS @Patient.birthDate.extension[0].value.ofType(code) :: The code ' a ' is not valid (whitespace rules)
## sib-date
  4.0.1
      erro/invalid Type_Specific_Checks_DT_Date_Valid @Patient.birthDate.extension[0].value.ofType(date) :: Not a valid date format: '2020-13-45'
## sig-badpad
  4.0.1
      -
## size-01
  4.0.1
      erro/invalid None @Patient.photo[0].size :: Error parsing JSON: the primitive value must be a number
      erro/invalid Type_Specific_Checks_DT_Primitive_Regex_Type @Patient.photo[0].size :: Element value '01' does not meet unsignedInt regex '[0]|([1-9][0-9]*)'
  5.0.0
      erro/invalid Type_Specific_Checks_DT_Primitive_Regex_Type @Patient.photo[0].size :: Element value '01' does not meet integer64 regex '[0]|[-+]?[1-9][0-9]*'
## size-1_0
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_INVALID @Patient.photo[0] :: Stated Attachment Size 1.0 is not valid
      erro/invalid Type_Specific_Checks_DT_Integer_Valid @Patient.photo[0].size :: The value '1.0' is not a valid integer
  5.0.0
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_INVALID @Patient.photo[0] :: Stated Attachment Size 1.0 is not valid
      erro/invalid Type_Specific_Checks_DT_Integer64_Valid @Patient.photo[0].size :: The value '1.0' is not a valid integer64
## size-1_5
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_INVALID @Patient.photo[0] :: Stated Attachment Size 1.5 is not valid
      erro/invalid Type_Specific_Checks_DT_Integer_Valid @Patient.photo[0].size :: The value '1.5' is not a valid integer
  5.0.0
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_INVALID @Patient.photo[0] :: Stated Attachment Size 1.5 is not valid
      erro/invalid Type_Specific_Checks_DT_Integer64_Valid @Patient.photo[0].size :: The value '1.5' is not a valid integer64
## size-1_5-hash
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_INVALID @Patient.photo[0] :: Stated Attachment Size 1.5 is not valid
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_HASH_MISMATCH @Patient.photo[0] :: The hash of the data did not match the data (stated: 'EfatjsUqKYSrqv18O1FlA3hcIHI=', actual: 'K
      erro/invalid Type_Specific_Checks_DT_Integer_Valid @Patient.photo[0].size :: The value '1.5' is not a valid integer
  5.0.0
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_INVALID @Patient.photo[0] :: Stated Attachment Size 1.5 is not valid
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_HASH_MISMATCH @Patient.photo[0] :: The hash of the data did not match the data (stated: 'EfatjsUqKYSrqv18O1FlA3hcIHI=', actual: 'K
      erro/invalid Type_Specific_Checks_DT_Integer64_Valid @Patient.photo[0].size :: The value '1.5' is not a valid integer64
## size-1e0
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_INVALID @Patient.photo[0] :: Stated Attachment Size 1e0 is not valid
      erro/invalid Type_Specific_Checks_DT_Integer_Valid @Patient.photo[0].size :: The value '1e0' is not a valid integer
  5.0.0
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_INVALID @Patient.photo[0] :: Stated Attachment Size 1e0 is not valid
      erro/invalid Type_Specific_Checks_DT_Integer64_Valid @Patient.photo[0].size :: The value '1e0' is not a valid integer64
## size-abc-hash
  4.0.1
      erro/invalid None @Patient.photo[0].size :: Error parsing JSON: the primitive value must be a number
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_INVALID @Patient.photo[0] :: Stated Attachment Size abc is not valid
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_HASH_MISMATCH @Patient.photo[0] :: The hash of the data did not match the data (stated: 'EfatjsUqKYSrqv18O1FlA3hcIHI=', actual: 'K
      erro/invalid Type_Specific_Checks_DT_Integer_Valid @Patient.photo[0].size :: The value 'abc' is not a valid integer
  5.0.0
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_INVALID @Patient.photo[0] :: Stated Attachment Size abc is not valid
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_HASH_MISMATCH @Patient.photo[0] :: The hash of the data did not match the data (stated: 'EfatjsUqKYSrqv18O1FlA3hcIHI=', actual: 'K
      erro/invalid Type_Specific_Checks_DT_Integer64_Valid @Patient.photo[0].size :: The value 'abc' is not a valid integer64
## size-bool
  4.0.1
      erro/invalid None @Patient.photo[0].size :: Error parsing JSON: the primitive value must be a number
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_INVALID @Patient.photo[0] :: Stated Attachment Size true is not valid
      erro/invalid Type_Specific_Checks_DT_Integer_Valid @Patient.photo[0].size :: The value 'true' is not a valid integer
  5.0.0
      erro/invalid None @Patient.photo[0].size :: Error parsing JSON: the primitive value must be a string
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_INVALID @Patient.photo[0] :: Stated Attachment Size true is not valid
      erro/invalid Type_Specific_Checks_DT_Integer64_Valid @Patient.photo[0].size :: The value 'true' is not a valid integer64
## size-both
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.photo[0] :: Stated Attachment Size 99 does not match actual attachment size 11
## size-max
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.photo[0] :: Stated Attachment Size 9,223,372,036,854,775,807 does not match actual attachment size 11
      erro/invalid Type_Specific_Checks_DT_Integer_Valid @Patient.photo[0].size :: The value '9223372036854775807' is not a valid integer
  5.0.0
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.photo[0] :: Stated Attachment Size 9,223,372,036,854,775,807 does not match actual attachment size 11
## size-min
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_INVALID @Patient.photo[0] :: Stated Attachment Size -9223372036854775808 is not valid
      erro/invalid Type_Specific_Checks_DT_Integer_Valid @Patient.photo[0].size :: The value '-9223372036854775808' is not a valid integer
  5.0.0
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_INVALID @Patient.photo[0] :: Stated Attachment Size -9223372036854775808 is not valid
## size-neg
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_INVALID @Patient.photo[0] :: Stated Attachment Size -1 is not valid
      erro/invalid Type_Specific_Checks_DT_Integer_LT0 @Patient.photo[0].size :: value is less than permitted minimum value of 0
  5.0.0
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_INVALID @Patient.photo[0] :: Stated Attachment Size -1 is not valid
## size-num
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.photo[0] :: Stated Attachment Size 7 does not match actual attachment size 1
  5.0.0
      erro/invalid None @Patient.photo[0].size :: Error parsing JSON: the primitive value must be a string
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.photo[0] :: Stated Attachment Size 7 does not match actual attachment size 1
## size-plus
  4.0.1
      erro/invalid None @Patient.photo[0].size :: Error parsing JSON: the primitive value must be a number
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_INVALID @Patient.photo[0] :: Stated Attachment Size +1 is not valid
      erro/invalid Type_Specific_Checks_DT_Integer_Valid @Patient.photo[0].size :: The value '+1' is not a valid integer
  5.0.0
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_INVALID @Patient.photo[0] :: Stated Attachment Size +1 is not valid
      erro/invalid Type_Specific_Checks_DT_Integer64_Valid @Patient.photo[0].size :: The value '+1' is not a valid integer64
## size-prec-int
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.photo[0] :: Stated Attachment Size 12 does not match actual attachment size 11
## size-str
  4.0.1
      erro/invalid None @Patient.photo[0].size :: Error parsing JSON: the primitive value must be a number
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.photo[0] :: Stated Attachment Size 7 does not match actual attachment size 1
  5.0.0
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.photo[0] :: Stated Attachment Size 7 does not match actual attachment size 1
## tc-bad-char
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_B64_DECODE_FAIL @Parameters.parameter[0].value.ofType(Attachment) :: The base64 content in the data element is not valid base64: Illegal base64 character 21
## tc-bad-length
  4.0.1
      erro/invalid Type_Specific_Checks_DT_Base64_Valid @Parameters.parameter[0].value.ofType(Attachment).data :: The value '(snip)' is not a valid Base64 value
## tc-bad-padding
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_B64_DECODE_FAIL @Parameters.parameter[0].value.ofType(Attachment) :: The base64 content in the data element is not valid base64: Input byte array has incorrect endi
## tc-clean
  4.0.1
      -
## tc-linebreaks
  4.0.1
      -
## tc-spaces
  4.0.1
      -
## tc-wrong-hash
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_HASH_MISMATCH @Parameters.parameter[0].value.ofType(Attachment) :: The hash of the data did not match the data (stated: 'LEZwlbCg5nvlH2vQD4DLIRiEbdw=', actual: '0
## tc-wrong-size
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Parameters.parameter[0].value.ofType(Attachment) :: Stated Attachment Size 999 does not match actual attachment size 116
## ws
  4.0.1
      erro/structure TYPE_SPECIFIC_CHECKS_DT_ATT_SIZE_CORRECT @Patient.photo[0] :: Stated Attachment Size 1 does not match actual attachment size 0
## ws0
  4.0.1
      -
