Probes added after round 2. H is HL7 7.0.11, G is this library at 60747a87. A version is listed only when its result differs from the one before.

## data-num-hash
  H 4.0.1 ['Error @ Patient.photo[0].data Error parsing JSON: the primitive value must be a string', "Error @ Patient.photo[0] The hash of the data did not match the data (stated: 'QUJD', actual: 'ARWxY8+TP3LseIcAx7XJmt45EjM=')"]
  G 4.0.1 ['erro Error parsing JSON: the primitive value must be a string']
## data-num-ok
  H 4.0.1 ['Error @ Patient.photo[0].data Error parsing JSON: the primitive value must be a string']
  G 4.0.1 ['erro Error parsing JSON: the primitive value must be a string']
## data-num-size
  H 4.0.1 ['Error @ Patient.photo[0].data Error parsing JSON: the primitive value must be a string', 'Error @ Patient.photo[0] Stated Attachment Size 9 does not match actual attachment size 3']
  G 4.0.1 ['erro Error parsing JSON: the primitive value must be a string']
## hash-num
  H 4.0.1 ['Error @ Patient.photo[0].hash Error parsing JSON: the primitive value must be a string', "Error @ Patient.photo[0] The hash of the data did not match the data (stated: '1234', actual: 'bc1M4j2I4u6VaLpUbAB8Y9kTHBs=')"]
  G 4.0.1 ['erro Error parsing JSON: the primitive value must be a string']
## only-_data
  H 4.0.1 []
  G 4.0.1 []
## only-_hash
  H 4.0.1 ['Error @ Patient.photo[0] The base64 content in the hash element is not valid base64: Cannot invoke "String.length()" because "value" is']
  G 4.0.1 []
## only-_size
  H 4.0.1 ['Error @ Patient.photo[0] Stated Attachment Size null is not valid']
  G 4.0.1 []
