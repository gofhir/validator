#!/usr/bin/env python3
"""Writes the inputs of #304 to OUT/{big,small,ig}. usage: gen.py OUT
Texts at the limit of string.value (N = 1048576 characters) are over 1 MB each: they are generated, never kept.
"""
import json, os, sys
N = 1048576
out = sys.argv[1]
for d in ('big', 'small', 'ig'): os.makedirs(f'{out}/{d}', exist_ok=True)
def w(d, name, r, ascii=False):
    with open(f'{out}/{d}/{name}.json', 'w', encoding='utf-8') as f: json.dump(r, f, ensure_ascii=ascii)
def pat(**k): return {'resourceType': 'Patient', 'id': 'p', **k}
def fam(t): return pat(name=[{'family': t}])
def ext(**v): return pat(extension=[{'url': 'http://example.org/e', **v}])
E1 = '\U0001F600'
a = lambda n: 'a' * n
# 1. unit and boundary, on Patient.name.family (string)
for n in (-1, 0, 1): w('big', f'string-ascii-{N+n}', fam(a(N + n)))
for n in (0, 1): w('big', f'string-2byte-{N+n}', fam('ñ' * (N + n)))
for n in (N // 2, N // 2 + 1, N, N + 1): w('big', f'string-astral-{n}', fam(E1 * n))
w('big', f'string-astral-escaped-{N//2+1}', fam(E1 * (N // 2 + 1)), ascii=True)
w('big', f'string-combining-{N+1}', fam('e\u0301' * (N // 2) + 'a'))
w('big', f'string-trailing-space-{N+1}', fam(a(N) + ' '))
# 2. types
w('big', 'type-string', ext(valueString=a(N + 1)))
w('big', 'type-markdown', ext(valueMarkdown=a(N + 1)))
w('big', 'type-markdown-N', ext(valueMarkdown=a(N)))
w('big', 'type-code', ext(valueCode=a(N + 1)))
w('big', 'type-id', ext(valueId=a(N + 1)))
w('big', 'type-uri', ext(valueUri='http://example.net/' + a(N)))
w('big', 'type-url', ext(valueUrl='http://example.net/' + a(N)))
w('big', 'type-canonical', ext(valueCanonical='http://example.net/' + a(N)))
w('big', 'type-oid', ext(valueOid='urn:oid:1.3.6' + '.1' * (N // 2)))
w('big', 'type-base64', ext(valueBase64Binary=a(N + 4)))
w('big', 'type-xhtml', pat(text={'status': 'generated', 'div': '<div xmlns="http://www.w3.org/1999/xhtml">' + a(N + 1) + '</div>'}))
# 3. positions of an element id
pos = {'longitude': 3.24, 'latitude': 3.24}
for n in (-1, 0, 1): w('big', f'eid-backbone-{N+n}', {'resourceType': 'Location', 'id': 'l', 'position': {'id': a(N + n), **pos}})
w('big', 'eid-datatype', pat(name=[{'id': a(N + 1), 'family': 'x'}]))
w('big', 'eid-extension', pat(extension=[{'id': a(N + 1), 'url': 'http://example.org/e', 'valueString': 'x'}]))
w('big', 'eid-primitive', pat(birthDate='2000-01-01', _birthDate={'id': a(N + 1)}))
w('big', 'rid', {'resourceType': 'Patient', 'id': a(N + 1)})
# 4. positions of a string
w('big', 'pos-array', pat(name=[{'given': ['x', a(N + 1)]}]))
w('big', 'pos-contained', pat(contained=[{'resourceType': 'Patient', 'id': 'c', 'name': [{'family': a(N + 1)}]}], link=[{'other': {'reference': '#c'}, 'type': 'seealso'}]))
w('big', 'pos-bundle', {'resourceType': 'Bundle', 'type': 'collection', 'entry': [{'fullUrl': 'urn:uuid:53fefa32-fcbb-4ff8-8a92-55ee120877b7', 'resource': {'resourceType': 'Patient', 'name': [{'family': a(N + 1)}]}}]})
w('big', 'pos-contentref', {'resourceType': 'Questionnaire', 'status': 'draft', 'item': [{'linkId': '1', 'type': 'group', 'item': [{'linkId': '2', 'type': 'group', 'text': 'x', 'item': [{'linkId': '3', 'type': 'display', 'text': a(N + 1)}]}]}]})
w('big', 'pos-primitive-ext', pat(birthDate='2000-01-01', _birthDate={'extension': [{'url': 'http://example.org/e', 'valueString': a(N + 1)}]}))
w('big', 'pos-nested-ext', pat(extension=[{'url': 'http://example.org/e', 'extension': [{'url': 'x', 'valueString': a(N + 1)}]}]))
w('big', 'pos-parameters', {'resourceType': 'Parameters', 'parameter': [{'name': 'x', 'valueString': a(N + 1)}]})
w('big', 'two-values', pat(name=[{'family': a(N + 1), 'given': [a(N + 1)]}]))
# 5. the type of an element id: "a_b" is a string and is no id
w('small', 'id-type-backbone', {'resourceType': 'Location', 'id': 'l', 'position': {'id': 'a_b', **pos}})
w('small', 'id-type-datatype', pat(name=[{'id': 'a_b', 'family': 'x'}]))
w('small', 'id-type-extension', pat(extension=[{'id': 'a_b', 'url': 'http://example.org/e', 'valueString': 'x'}]))
w('small', 'id-type-datatype-65', pat(name=[{'id': a(65), 'family': 'x'}]))
w('small', 'id-type-backbone-65', {'resourceType': 'Location', 'id': 'l', 'position': {'id': a(65), **pos}})
# 6. maxLength in a profile
P = 'http://example.net/StructureDefinition/lim'
def prof(name, elems):
    r = {'resourceType': 'StructureDefinition', 'id': name, 'url': f'{P}-{name}', 'name': name.replace('-', '_').upper(), 'status': 'active', 'fhirVersion': os.environ.get('V', '4.0.1'), 'kind': 'resource', 'abstract': False, 'type': 'Patient', 'baseDefinition': 'http://hl7.org/fhir/StructureDefinition/Patient', 'derivation': 'constraint', 'differential': {'element': [{'id': 'Patient', 'path': 'Patient'}] + elems}}
    w('ig', name, r)
prof('family3', [{'id': 'Patient.name.family', 'path': 'Patient.name.family', 'maxLength': 3}])
prof('familybig', [{'id': 'Patient.name.family', 'path': 'Patient.name.family', 'maxLength': 2 * N}])
m = lambda n: {'meta': {'profile': [f'{P}-{n}']}}
for k, t in (('3', 'Abc'), ('4', 'Abcd'), ('astral-2cp-3u', E1 + 'a'), ('astral-3cp-4u', E1 + 'ab')): w('small', f'prof-family3-{k}', pat(**m('family3'), name=[{'family': t}]))
w('big', f'prof-familybig-{N+1}', pat(**m('familybig'), name=[{'family': a(N + 1)}]))
