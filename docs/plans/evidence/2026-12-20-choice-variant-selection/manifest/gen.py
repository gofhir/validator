import json, os, sys
# Writes the new probes (in/, in-profiled/) and the test packages (pkg-<ver>/package). Usage: python3 -I gen.py <manifest dir>
D = sys.argv[1]
B = 'http://example.org/fhir/StructureDefinition/'
CS = 'http://example.org/fhir/CodeSystem/cs'
VS = 'http://example.org/fhir/ValueSet/vs'
DEPS = {'4.0.1': 'hl7.fhir.r4.core', '4.3.0': 'hl7.fhir.r4b.core', '5.0.0': 'hl7.fhir.r5.core'}


def w(path, obj):
    with open(os.path.join(D, path), 'w') as f:
        json.dump(obj, f, indent=1)
        f.write('\n')


def sd(id_, type_, elems, ver):
    return {'resourceType': 'StructureDefinition', 'id': id_, 'url': B + id_, 'name': id_.replace('-', '').capitalize(),
            'status': 'active', 'fhirVersion': ver, 'kind': 'resource', 'abstract': False, 'type': type_,
            'baseDefinition': 'http://hl7.org/fhir/StructureDefinition/' + type_, 'derivation': 'constraint',
            'differential': {'element': [{'id': type_, 'path': type_}] + elems}}


def cv(extra):
    e = {'id': 'Observation.component.value[x]', 'path': 'Observation.component.value[x]'}
    e.update(extra)
    return e


def profiles(ver):
    return [
        sd('p-reorder', 'Observation', [cv({'type': [{'code': 'Period'}, {'code': 'string'}]})], ver),
        sd('p-period', 'Observation', [cv({'type': [{'code': 'Period'}]})], ver),
        sd('p-card', 'Observation', [cv({'min': 1})], ver),
        sd('p-slice', 'Observation', [
            {'id': 'Observation.component', 'path': 'Observation.component',
             'slicing': {'discriminator': [{'type': 'type', 'path': 'value'}], 'rules': 'closed'}},
            {'id': 'Observation.component:str', 'path': 'Observation.component', 'sliceName': 'str', 'min': 0, 'max': '*'},
            {'id': 'Observation.component:str.value[x]', 'path': 'Observation.component.value[x]', 'type': [{'code': 'string'}]},
        ], ver),
        sd('p-pattern', 'Observation', [cv({'type': [{'code': 'CodeableConcept'}, {'code': 'string'}],
                                            'patternCodeableConcept': {'coding': [{'system': CS, 'code': 'a'}]}})], ver),
        sd('p-inv', 'Observation', [{'id': 'Observation.component', 'path': 'Observation.component', 'constraint': [{
            'key': 'cv-1', 'severity': 'error', 'human': 'A string value has fewer than 3 characters',
            'expression': 'value.ofType(string).all(length() < 3)', 'source': B + 'p-inv'}]}], ver),
        sd('p-bind', 'Observation', [cv({'type': [{'code': 'CodeableConcept'}, {'code': 'string'}],
                                         'binding': {'strength': 'required', 'valueSet': VS}})], ver),
    ]


for ver, dep in DEPS.items():
    P = f'pkg-{ver}/package'
    os.makedirs(os.path.join(D, P), exist_ok=True)
    w(f'{P}/package.json', {'name': 'example.choicevariants', 'version': '0.1.0', 'fhirVersions': [ver], 'type': 'fhir.ig',
                            'dependencies': {dep: ver}})
    for p in profiles(ver):
        w(f"{P}/StructureDefinition-{p['id']}.json", p)
    w(f'{P}/CodeSystem-cs.json', {'resourceType': 'CodeSystem', 'id': 'cs', 'url': CS, 'name': 'Cs', 'status': 'active',
                                  'content': 'complete', 'concept': [{'code': 'a', 'display': 'A'}, {'code': 'b', 'display': 'B'}]})
    w(f'{P}/ValueSet-vs.json', {'resourceType': 'ValueSet', 'id': 'vs', 'url': VS, 'name': 'Vs', 'status': 'active',
                                'compose': {'include': [{'system': CS}]}})

CODE = {'text': 'test'}


def obs(id_, comps, profile=None, extra=None):
    o = {'resourceType': 'Observation', 'id': id_}
    if profile:
        o['meta'] = {'profile': [B + profile]}
    o.update({'status': 'final', 'code': CODE})
    if comps is not None:
        o['component'] = comps
    if extra:
        o.update(extra)
    return o


def comp(**vals):
    c = {'code': CODE}
    c.update(vals)
    return c


PER = {'start': '2020-01-01'}
CC = lambda code: {'coding': [{'system': CS, 'code': code}]}
QTY = {'value': 1}

# a, b: profile reorders the types / forbids the base winner
w('in-profiled/reorder.json', obs('reorder', [comp(valueString='a', valuePeriod=PER), comp(valuePeriod=PER, valueString='a')], 'p-reorder'))
w('in-profiled/forbid-winner.json', obs('forbid-winner', [comp(valueString='a', valuePeriod=PER), comp(valuePeriod=PER, valueString='a')], 'p-period'))

# d: per-phase pairs, sole violation on the loser, then on the winner
w('in-profiled/pcard-loser.json', obs('card-loser', [comp(valueString='a', valuePeriod=None)], 'p-card'))
w('in-profiled/pcard-winner.json', obs('card-winner', [comp(valueString=None, valuePeriod=PER)], 'p-card'))
w('in-profiled/slice-loser.json', obs('slice-loser', [comp(valueString='a', valuePeriod=PER)], 'p-slice'))
w('in-profiled/slice-winner.json', obs('slice-winner', [comp(valueQuantity=QTY, valueString='a')], 'p-slice'))
w('in-profiled/pattern-loser.json', obs('pattern-loser', [comp(valueCodeableConcept=CC('a'), valueString='z')], 'p-pattern'))
w('in-profiled/pattern-winner.json', obs('pattern-winner', [comp(valueCodeableConcept=CC('b'), valueString='a')], 'p-pattern'))
w('in-profiled/inv-loser.json', obs('inv-loser', [comp(valueQuantity=QTY, valueString='long')], 'p-inv'))
w('in-profiled/inv-winner.json', obs('inv-winner', [comp(valueString='long', valuePeriod=PER)], 'p-inv'))
w('in-profiled/bind-loser.json', obs('bind-loser', [comp(valueCodeableConcept=CC('a'), valueString='zzz')], 'p-bind'))
w('in-profiled/bind-winner.json', obs('bind-winner', [comp(valueCodeableConcept=CC('zzz'), valueString='a')], 'p-bind'))


def qr(id_, ew):
    return {'resourceType': 'Questionnaire', 'id': id_, 'status': 'draft', 'item': [
        {'linkId': 'q', 'type': 'boolean'},
        {'linkId': 'x', 'type': 'string', 'enableWhen': [dict({'question': 'q', 'operator': '='}, **ew)]}]}


w('in/card-loser.json', qr('card-loser', {'answerBoolean': True, 'answerString': None}))
w('in/card-winner.json', qr('card-winner', {'answerBoolean': None, 'answerString': 'x'}))

# c: Reference vs CodeableReference
REF = {'reference': 'Patient/p1'}
CR = {'reference': {'reference': 'Patient/p1'}}
w('in/refcr-ext.json', {'resourceType': 'Patient', 'id': 'refcr-ext', 'extension': [
    {'url': 'http://example.org/ext', 'valueReference': REF, 'valueCodeableReference': CR},
    {'url': 'http://example.org/ext', 'valueCodeableReference': CR, 'valueReference': REF}]})
w('in/refcr-params.json', {'resourceType': 'Parameters', 'id': 'refcr-params', 'parameter': [
    {'name': 'a', 'valueReference': REF, 'valueCodeableReference': CR},
    {'name': 'b', 'valueCodeableReference': CR, 'valueReference': REF}]})

# e: nested choices under a winning and under a discarded outer branch
INNER = {'url': 'http://example.org/inner', 'valueBoolean': True, 'valueString': 'x'}
CCX = {'coding': [{'extension': [INNER], 'system': CS, 'code': 'a'}]}
w('in/nested-choice.json', obs('nested-choice', [
    comp(valueCodeableConcept=CCX, valueString='loser'),
    comp(valueQuantity=QTY, valueCodeableConcept=CCX)]))

# f: extension within extension under an indexed primitive shadow; two _given items that lose the same key
NEST = {'extension': [{'url': 'http://example.org/outer', 'extension': [{'url': 'inner', 'valueBoolean': True, 'valueString': 'x'}]}]}
w('in/given-multi.json', {'resourceType': 'Patient', 'id': 'given-multi', 'name': [{'given': ['A', 'B'], '_given': [NEST, NEST]}]})
NEST2 = {'extension': [{'url': 'http://example.org/outer', 'extension': [{'url': 'inner', 'valueBoolean': True, 'valueInteger': 1}]}]}
w('in/given-multi-distinct.json', {'resourceType': 'Patient', 'id': 'given-multi-distinct', 'name': [{'given': ['A', 'B'], '_given': [NEST, NEST2]}]})

# g: unequal value/shadow arrays with null padding
FLAT = {'extension': [{'url': 'http://example.org/e', 'valueBoolean': True, 'valueString': 'x'}]}
w('in/shadow-padding.json', {'resourceType': 'Patient', 'id': 'shadow-padding', 'name': [
    {'given': ['A', 'B', 'C'], '_given': [None, FLAT]},
    {'given': ['A'], '_given': [None, FLAT]},
    {'given': [None, 'B'], '_given': [FLAT, None]}]})

# h: three variants, wrapped object, unknown suffix, shadow-only winner
w('in/three-variants.json', obs('three-variants', [comp(valuePeriod=PER, valueBoolean=True, valueString='a')]))
w('in/wrapped.json', obs('wrapped', None, extra={'component': comp(valueString='a', valuePeriod=PER)}))
w('in/unknown-suffix.json', obs('unknown-suffix', [comp(valueFoo='a', valueString='a'), comp(valueFoo='a', valuePeriod=PER, valueString='a')]))
w('in/shadow-winner.json', obs('shadow-winner', [comp(_valueString={'id': 's'}, valueBoolean=True, _valueBoolean={'id': 'b'})]))

# i: Bundle entry, contained, Parameters.parameter.resource
OI = lambda id_: obs(id_, [comp(valueString='a', valuePeriod=PER)])
w('in/bundle-entry.json', {'resourceType': 'Bundle', 'id': 'bundle-entry', 'type': 'collection',
                           'entry': [{'fullUrl': 'http://example.org/fhir/Observation/o1', 'resource': OI('o1')}]})
w('in/contained.json', {'resourceType': 'Observation', 'id': 'contained', 'contained': [OI('o1')], 'status': 'final',
                        'code': CODE, 'hasMember': [{'reference': '#o1'}]})
w('in/params-resource.json', {'resourceType': 'Parameters', 'id': 'params-resource', 'parameter': [{'name': 'r', 'resource': OI('o1')}]})

# j: a discarded value split across lines (key on one line, value on the next)
with open(os.path.join(D, 'in/split-value.json'), 'w') as f:
    f.write('''{
  "resourceType": "Observation",
  "id": "split-value",
  "status": "final",
  "code": {"text": "test"},
  "component": [{
    "code": {"text": "test"},
    "valueString": "a",
    "valuePeriod":
      {
        "start": "2020-01-01"
      },
    "valueBoolean":
      true
  }]
}
''')
