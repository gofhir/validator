"""Sondas de #221: claves JSON repetidas. Se escriben como texto, porque un dict de Python no repite claves."""
import os, sys
out = sys.argv[1]
P = '{"resourceType":"Patient","id":"p1",%s}'
C = {
 "gender-valid-then-bad": P % '"gender":"male","gender":"xx"',
 "gender-bad-then-valid": P % '"gender":"xx","gender":"male"',
 "gender-same": P % '"gender":"male","gender":"male"',
 "gender-triple": P % '"gender":"male","gender":"female","gender":"xx"',
 "family-dup": P % '"name":[{"family":"Doe","family":"Roe"}]',
 "birthdate-valid-then-bad": P % '"birthDate":"2000-01-01","birthDate":"2000-13-45"',
 "birthdate-bad-then-valid": P % '"birthDate":"2000-13-45","birthDate":"2000-01-01"',
 "underscore-dup": P % '"birthDate":"2000-01-01","_birthDate":{"id":"a"},"_birthDate":{"id":"b"}',
 "null-then-value": P % '"gender":null,"gender":"male"',
 "value-then-null": P % '"gender":"male","gender":null',
 "id-dup": '{"resourceType":"Patient","id":"p1","id":"p2"}',
 "rt-dup-same": '{"resourceType":"Patient","resourceType":"Patient","id":"p1"}',
 "rt-dup-diff": '{"resourceType":"Patient","resourceType":"Observation","id":"p1"}',
 "unknown-dup": P % '"foo":1,"foo":2',
 "case-differs": P % '"gender":"male","Gender":"female"',
 "escaped-same-name": P % '"gender":"male","gen\\u0064er":"xx"',
 "name-array-dup": P % '"name":[{"family":"A"}],"name":[{"family":"B"},{"family":"C"}]',
 "ext-url-dup": P % '"extension":[{"url":"http://example.org/a","url":"http://example.org/b","valueString":"x"}]',
 "ext-value-dup": P % '"extension":[{"url":"http://example.org/a","valueString":"x","valueString":"y"}]',
 "choice-two-types": P % '"extension":[{"url":"http://example.org/a","valueString":"x","valueCode":"y"}]',
 "deceased-dup": P % '"deceasedBoolean":true,"deceasedBoolean":false',
 "contained-inner-dup": P % '"contained":[{"resourceType":"Organization","id":"o","name":"A","name":"B"}],"managingOrganization":{"reference":"#o"}',
 "bundle-entry-dup": '{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"urn:uuid:11111111-1111-4111-8111-111111111111","resource":{"resourceType":"Patient","gender":"male","gender":"xx"}}]}',
 "entry-fullurl-dup": '{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"urn:uuid:11111111-1111-4111-8111-111111111111","fullUrl":"urn:uuid:22222222-2222-4222-8222-222222222222","resource":{"resourceType":"Patient"}}]}',
 "meta-profile-dup": P % '"meta":{"profile":["http://example.org/x"],"profile":["http://example.org/y"]}',
 "text-div-dup": P % '"text":{"status":"generated","div":"<div xmlns=\\"http://www.w3.org/1999/xhtml\\">a</div>","div":"<div xmlns=\\"http://www.w3.org/1999/xhtml\\">b</div>"}',
 "nested-object-dup": P % '"maritalStatus":{"coding":[{"system":"http://terminology.hl7.org/CodeSystem/v3-MaritalStatus","code":"M","code":"S"}]}',
 "dup-separated": P % '"gender":"male","active":true,"gender":"xx"',
 "control": P % '"gender":"male"',
}
for n, s in C.items():
    open(os.path.join(out, n + ".json"), "w").write(s)
print(len(C), "cases")
