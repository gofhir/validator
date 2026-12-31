Probes added after round 1. H is HL7 7.0.11, G is this library at 60747a87. HL7 7.0.11 stops with a NumberFormatException on size-big, so size-big and size-prec, removed from the second run together, have no HL7 result (None).

## _hash
  H 4.0.1 ['Error @ Patient.photo[0] The base64 content in the hash element is not valid base64: Cannot invoke "String.length()" because "value" is']
  G 4.0.1 []
## empty
  H 4.0.1 ['Error @ Patient.photo[0] Stated Attachment Size 1 does not match actual attachment size 0', "Error @ Patient.photo[0].data Constraint failed: ele-1: 'All FHIR elements must have a @value or children' (defined in http://hl7.org/f", 'Error @ Patient.photo[0].data value cannot be empty']
  H 4.3.0 ['Error @ Patient.photo[0] Stated Attachment Size 1 does not match actual attachment size 0', "Error @ Patient.photo[0].data Constraint failed: ele-1: 'All FHIR elements must have a @value or children' (defined in http://hl7.org/f", 'Error @ Patient.photo[0].data value cannot be empty', "Error @ Patient.photo[0].data Constraint failed: ele-1: 'All FHIR elements must have a @value or children unless an empty Parameters re"]
  H 5.0.0 ['Error @ Patient.photo[0] Stated Attachment Size 1 does not match actual attachment size 0', "Error @ Patient.photo[0].data Constraint failed: ele-1: 'All FHIR elements must have a @value or children' (defined in http://hl7.org/f", 'Error @ Patient.photo[0].data value cannot be empty']
  G 4.0.1 ["erro Value '' does not match expected format for type base64Binary"]
  G 5.0.0 []
## int-1_0
  H 4.0.1 ["Error @ Patient.multipleBirth.ofType(integer) The value '1.0' is not a valid integer"]
  G 4.0.1 []
## noncanon-hash
  H 4.0.1 []
  G 4.0.1 []
## sib-b64
  H 4.0.1 []
  G 4.0.1 []
## sib-bool
  H 4.0.1 ['Error @ Patient.birthDate.extension[0].value[x] Error parsing JSON: the primitive value must be a boolean', "Error @ Patient.birthDate.extension[0].value.ofType(boolean) Boolean values must be 'true' or 'false'"]
  G 4.0.1 ['erro Error parsing JSON: the primitive value must be a boolean']
## sib-code
  H 4.0.1 ["Error @ Patient.birthDate.extension[0].value.ofType(code) The code ' a ' is not valid (whitespace rules)"]
  G 4.0.1 []
## sib-date
  H 4.0.1 ["Error @ Patient.birthDate.extension[0].value.ofType(date) Not a valid date format: '2020-13-45'"]
  G 4.0.1 []
## size-01
  H 4.0.1 ['Error @ Patient.photo[0].size Error parsing JSON: the primitive value must be a number', "Error @ Patient.photo[0].size Element value '01' does not meet unsignedInt regex '[0]|([1-9][0-9]*)'"]
  H 5.0.0 ["Error @ Patient.photo[0].size Element value '01' does not meet integer64 regex '[0]|[-+]?[1-9][0-9]*'"]
  G 4.0.1 ['erro Error parsing JSON: the primitive value must be a number', "erro Value '01' does not match expected format for type unsignedInt"]
  G 5.0.0 ["erro Value '01' does not match expected format for type integer64"]
## size-1_0
  H 4.0.1 ['Error @ Patient.photo[0] Stated Attachment Size 1.0 is not valid', "Error @ Patient.photo[0].size The value '1.0' is not a valid integer"]
  H 5.0.0 ['Error @ Patient.photo[0] Stated Attachment Size 1.0 is not valid', "Error @ Patient.photo[0].size The value '1.0' is not a valid integer64"]
  G 4.0.1 []
  G 5.0.0 ["erro Value '1.0' does not match expected format for type integer64"]
## size-1e0
  H 4.0.1 ['Error @ Patient.photo[0] Stated Attachment Size 1e0 is not valid', "Error @ Patient.photo[0].size The value '1e0' is not a valid integer"]
  H 5.0.0 ['Error @ Patient.photo[0] Stated Attachment Size 1e0 is not valid', "Error @ Patient.photo[0].size The value '1e0' is not a valid integer64"]
  G 4.0.1 []
  G 5.0.0 ["erro Value '1e0' does not match expected format for type integer64"]
## size-big
  H 4.0.1 None
  G 4.0.1 []
## size-neg
  H 4.0.1 ['Error @ Patient.photo[0] Stated Attachment Size -1 is not valid', 'Error @ Patient.photo[0].size value is less than permitted minimum value of 0']
  H 5.0.0 ['Error @ Patient.photo[0] Stated Attachment Size -1 is not valid']
  G 4.0.1 ["erro Value '-1' does not match expected format for type unsignedInt"]
  G 5.0.0 []
## size-num
  H 4.0.1 ['Error @ Patient.photo[0] Stated Attachment Size 7 does not match actual attachment size 1']
  H 5.0.0 ['Error @ Patient.photo[0].size Error parsing JSON: the primitive value must be a string', 'Error @ Patient.photo[0] Stated Attachment Size 7 does not match actual attachment size 1']
  G 4.0.1 []
  G 5.0.0 ['erro Error parsing JSON: the primitive value must be a string']
## size-plus
  H 4.0.1 ['Error @ Patient.photo[0].size Error parsing JSON: the primitive value must be a number', 'Error @ Patient.photo[0] Stated Attachment Size +1 is not valid', "Error @ Patient.photo[0].size The value '+1' is not a valid integer"]
  H 5.0.0 ['Error @ Patient.photo[0] Stated Attachment Size +1 is not valid', "Error @ Patient.photo[0].size The value '+1' is not a valid integer64"]
  G 4.0.1 ['erro Error parsing JSON: the primitive value must be a number', "erro Value '+1' does not match expected format for type unsignedInt"]
  G 5.0.0 []
## size-prec
  H 4.0.1 None
  G 4.0.1 []
  G 5.0.0 ["erro Value '1.00000000000000001' does not match expected format for type integer64"]
## size-str
  H 4.0.1 ['Error @ Patient.photo[0].size Error parsing JSON: the primitive value must be a number', 'Error @ Patient.photo[0] Stated Attachment Size 7 does not match actual attachment size 1']
  H 5.0.0 ['Error @ Patient.photo[0] Stated Attachment Size 7 does not match actual attachment size 1']
  G 4.0.1 ['erro Error parsing JSON: the primitive value must be a number']
  G 5.0.0 []
## ws
  H 4.0.1 ['Error @ Patient.photo[0] Stated Attachment Size 1 does not match actual attachment size 0']
  G 4.0.1 ["erro Value '  ' does not match expected format for type base64Binary"]
## ws0
  H 4.0.1 []
  G 4.0.1 ["erro Value '  ' does not match expected format for type base64Binary"]
