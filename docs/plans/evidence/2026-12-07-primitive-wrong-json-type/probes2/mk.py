"""Casos del plan §4 que la revisión previa no tenía. Se escriben como texto para controlar los literales."""
import os
d = os.path.join(os.path.dirname(__file__), "cases")
NARR = '"text":{"status":"generated","div":"<div xmlns=\\"http://www.w3.org/1999/xhtml\\">x</div>"}'
def pat(body): return '{"resourceType":"Patient","id":"p1",' + NARR + ',' + body + '}'
def obs(v): return '{"resourceType":"Observation","id":"o1",' + NARR + ',"status":"final","code":{"text":"x"},"subject":{"reference":"Patient/p1"},"effectiveDateTime":"2020-01-01","performer":[{"reference":"Practitioner/x"}],"valueQuantity":{"value":' + v + '}}'
def cov(v): return '{"resourceType":"Coverage","id":"c1",' + NARR + ',"status":"active","beneficiary":{"reference":"Patient/p1"},"payor":[{"reference":"Organization/o"}],"order":' + v + '}'
cases = {
  # decimal: escala y texto inválido
  "dec-str-150": obs('"1.50"'), "dec-num-150": obs('1.50'), "dec-str-abc": obs('"abc"'), "dec-str-exp": obs('"1e2"'),
  # integer: signo, exponente, 1.0, espacios
  "int-str-plus2": pat('"multipleBirthInteger":"+2"'), "int-num-exp": pat('"multipleBirthInteger":1e2'),
  "int-str-1dot0": pat('"multipleBirthInteger":"1.0"'), "int-str-space": pat('"multipleBirthInteger":" 2"'),
  # positiveInt
  "pos-str-2": cov('"2"'), "pos-str-0": cov('"0"'), "pos-num-0": cov('0'), "pos-str-neg": cov('"-1"'),
  # unsignedInt (R4, R4B) / integer64 (R5): Attachment.size
  "size-str-100": pat('"photo":[{"contentType":"image/png","size":"100"}]'),
  "size-num-100": pat('"photo":[{"contentType":"image/png","size":100}]'),
  "size-str-neg": pat('"photo":[{"contentType":"image/png","size":"-1"}]'),
  "size-num-big": pat('"photo":[{"contentType":"image/png","size":12345678901234567890}]'),
  # string con número: literal
  "str-num-1dot0": pat('"name":[{"family":1.0}]'), "str-num-negzero": pat('"name":[{"family":-0}]'),
  "str-num-big": pat('"name":[{"family":12345678901234567890}]'),
  # posiciones
  "pos-array-item": pat('"name":[{"family":"F","given":[42,"tail"]}]'),
  "pos-array-x": pat('"name":[{"family":"F","given":[42,"tail"],"_given":[{"id":"a"},null]}]'),
  "pos-array-bad-x": pat('"name":[{"family":"F","given":[42,"tail"],"_given":[7,null]}]'),
  "pos-array-bad-x-2": pat('"name":[{"family":"F","given":["head",42],"_given":[7,null]}]'),
  "pos-prim-x": pat('"birthDate":2020,"_birthDate":{"id":"b"}'),
  "pos-ext-known": pat('"extension":[{"url":"http://hl7.org/fhir/StructureDefinition/patient-mothersMaidenName","valueString":42}]'),
  "pos-ext-bool": pat('"extension":[{"url":"http://hl7.org/fhir/StructureDefinition/patient-disability","valueCodeableConcept":{"text":"x"}}],"active":"true"'),
  "pos-contained": pat('"contained":[{"resourceType":"Patient","id":"c","gender":42}],"link":[{"other":{"reference":"#c"},"type":"seealso"}]'),
  "pos-bundle": '{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"urn:uuid:9d0a6c5e-3a2b-4c5d-8e7f-001122334455","resource":' + pat('"gender":42') + '}]}',
  "pos-choice-bool": pat('"deceasedBoolean":"false"'),
  "pos-choice-bool-bad": pat('"deceasedBoolean":"no"'),
}
for n, c in cases.items():
    open(os.path.join(d, n + ".json"), "w").write(c)
print(len(cases))
