"""Casos: un primitivo con el tipo JSON equivocado. ¿Qué valor sigue validando HL7?"""
import json, os
d = os.path.join(os.path.dirname(__file__), "cases")
P = lambda **kw: {"resourceType": "Patient", "id": "p1", "text": {"status": "generated", "div": "<div xmlns=\"http://www.w3.org/1999/xhtml\">x</div>"}, **kw}
cases = {
  # control
  "control": P(gender="male"),
  # número donde va un string: ¿se valida el texto "42"?
  "num-in-code-bad": P(gender=42),                      # "42" no está en el value set requerido
  "num-in-string": P(name=[{"family": 42}]),
  "num-in-uri-relative": P(identifier=[{"system": 42, "value": "x"}]),   # DT_Identifier_System sobre "42"
  "num-in-id-ok": P(id=42),                              # "42" es un id válido
  "num-in-date": P(birthDate=2020),                      # "2020" es una fecha válida
  "float-in-date": P(birthDate=2020.5),
  "num-in-dateTime-bad": P(deceasedDateTime=12),         # "12" no es dateTime
  # booleano donde va un string
  "bool-in-code-bad": P(gender=True),
  "bool-in-string": P(name=[{"family": True}]),
  # string donde va un booleano o un número
  "str-in-boolean-ok": P(active="true"),
  "str-in-boolean-bad": P(active="yes"),
  "str-in-integer-ok": P(multipleBirthInteger="2"),
  "str-in-integer-bad": P(multipleBirthInteger="dos"),
  "num-float-in-integer": P(multipleBirthInteger=2.5),
  "num-in-boolean": P(active=1),
  # objeto o arreglo donde va un primitivo
  "obj-in-string": P(name=[{"family": {"a": "b"}}]),
  "arr-in-single-string": P(name=[{"family": ["x"]}]),
  # FHIRPath sobre el valor coaccionado: pat-1 (contact SHALL contain name or telecom or address or organization)
  "num-in-contact-name": P(contact=[{"name": {"family": 42}}]),
  # invariante con el valor: ref-1 sobre una referencia numérica
  "num-in-reference": P(generalPractitioner=[{"reference": 42}]),
  # una extensión con valor de tipo equivocado
  "num-in-ext-valueString": P(extension=[{"url": "http://example.org/x", "valueString": 42}]),
  # dos errores en el mismo valor: ¿cuenta el formato?
  "num-negative-in-positiveInt": {"resourceType": "Observation", "id": "o1", "status": "final", "code": {"text": "x"}, "valueInteger": "-1"},
}
for n, c in cases.items():
    json.dump(c, open(os.path.join(d, n + ".json"), "w"))
print(len(cases))
