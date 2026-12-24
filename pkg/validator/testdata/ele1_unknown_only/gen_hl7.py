#!/usr/bin/env python3
"""Genera hl7.json a partir de las salidas registradas de HL7 validator 7.0.8 (plan docs/plans/2026-12-10-ele1-unknown-only.md).

Uso: gen_hl7.py <evidencia> (el directorio docs/plans/evidence/2026-12-10-ele1-unknown-only)

Cada clave es «<versión>|<corpus>/<archivo>[|<perfil>]» y su valor {"status": "ok"|"crash"|"missing", "issues": [[sev, code, message-id,
expresión, texto], ...]}. Las ubicaciones y los textos son los de HL7, sin tocar. «crash» es una entrada que hace caer a HL7
(probes-codex/primitive-pairs, probes-r2/crash); «missing» es una entrada sin salida y sin motivo registrado (el test falla).
"""
import json, os, sys, shutil, glob

E = sys.argv[1]
OUT = os.path.dirname(os.path.abspath(__file__))
VERS = ['4.0.1', '4.3.0', '5.0.0']


def rows(oo):
    out = []
    for i in oo.get('issue', []):
        t = i.get('details', {}).get('text', '')
        mid = next((x.get('valueCode') or x.get('valueString') for x in i.get('extension', [])
                    if x['url'].endswith('operationoutcome-message-id')), '')
        out.append([i['severity'], i.get('code', ''), mid or '', (i.get('expression') or [''])[0], t])
    return out


def fname(oo):
    for x in oo.get('extension', []):
        if x['url'].endswith('operationoutcome-file'):
            return os.path.basename(x.get('valueString', ''))
    return None


def bundle(path):
    d = json.load(open(path))
    if d['resourceType'] == 'OperationOutcome':
        return {fname(d): rows(d)}
    return {fname(e['resource']): rows(e['resource']) for e in d.get('entry', [])}


data = {}
inputs = {}  # corpus -> dir


def add(corpus, version, per_file, indir, crash=()):
    inputs[corpus] = indir
    for f in sorted(os.listdir(indir)):
        if not f.endswith('.json'):
            continue
        k = f'{version}|{corpus}/{f}'
        if f in per_file:
            data[k] = {'status': 'ok', 'issues': per_file[f]}
        elif f in crash:
            data[k] = {'status': 'crash', 'issues': []}
        else:
            data[k] = {'status': 'missing', 'issues': []}


crash_r2 = {'parameters-resource-only-invalid.json', 'parameters-resource-only-misshapen.json'}
for v in VERS:
    add('probes', v, bundle(f'{E}/probes/hl7-{v}.json'), f'{E}/probes/in')
    add('probes-r1', v, bundle(f'{E}/probes-r1/hl7-{v}.json'), f'{E}/probes-r1/in')
    add('probes-r1-extra', v, bundle(f'{E}/probes-r1/extra/hl7-{v}.json'), f'{E}/probes-r1/extra/in')
    add('probes-r2', v, bundle(f'{E}/probes-r2/hl7-{v}.json'), f'{E}/probes-r2/in', crash_r2)
    pc = bundle(f'{E}/v4/probes-codex/set-{v}.json')
    pc['competing-choices.json'] = rows(json.load(open(f'{E}/v4/probes-codex/choice-{v}.json')))
    add('probes-codex', v, pc, f'{E}/v4/probes-codex/in', {'primitive-pairs.json'})
    add('probes-codex-v7', v, bundle(f'{E}/v7/probes-codex-v7/out/hl7-{v}.json'), f'{E}/v7/probes-codex-v7/in')
    if v == '4.0.1':
        pv = {}
        for p in glob.glob(f'{E}/v4/primitive-value/hl7-4.0.1/*.json'):
            pv[os.path.basename(p)] = rows(json.load(open(p)))
    else:
        pv = bundle(f'{E}/v7/primitive-value/hl7-{v}.json')
    add('primitive-value', v, pv, f'{E}/v4/primitive-value/in')

# probes-codex-r3: obs y params solo en R4. profile declara el perfil p-code: es la misma entrada que in-profiled/profile.json
# del manifiesto de la elección de variante (#238), que HL7 7.0.8 midió en las tres versiones con pkg-<versión>; se toman
# esas salidas y ese paquete (ig-r3).
r3 = {}
for n in ['obs', 'params']:
    r3[n + '.json'] = rows(json.load(open(f'{E}/v4/probes-codex-r3/{n}-out.json')))
inputs['probes-codex-r3'] = f'{E}/v4/probes-codex-r3/in'
for f in sorted(os.listdir(inputs['probes-codex-r3'])):
    if f in r3:
        data[f'4.0.1|probes-codex-r3/{f}'] = {'status': 'ok', 'issues': r3[f]}
CM = os.path.join(E, '..', '2026-12-20-choice-variant-selection', 'manifest')
for v in VERS:
    data[f'{v}|probes-codex-r3/profile.json'] = {'status': 'ok', 'issues': bundle(f'{CM}/hl7-profiled-{v}.json')['profile.json']}
    dst = os.path.join(OUT, 'ig-r3', v)
    os.makedirs(dst, exist_ok=True)
    for f in glob.glob(f'{CM}/pkg-{v}/package/*.json'):
        if os.path.basename(f) != 'package.json':
            shutil.copy(f, dst)

# corridas con perfil (probes-r1/profiled y v10)
for p in sorted(glob.glob(f'{E}/probes-r1/profiled/hl7-*.json')) + sorted(glob.glob(f'{E}/v10/hl7/hl7-*.json')):
    b = os.path.basename(p)[:-5]  # hl7-<v>-<caso>-<perfil>
    parts = b.split('-', 2)
    v, rest = parts[1], parts[2]
    prof = rest.rsplit('-', 1)[1]
    case = rest.rsplit('-', 1)[0]
    corpus = 'probes-r1' if '/probes-r1/' in p else 'v10'
    if corpus == 'v10':
        inputs['v10'] = f'{E}/v10/in'
    data[f'{v}|{corpus}/{case}.json|{prof}'] = {'status': 'ok', 'issues': rows(json.load(open(p)))}

for corpus, d in inputs.items():
    dst = os.path.join(OUT, 'in', corpus)
    os.makedirs(dst, exist_ok=True)
    for f in os.listdir(d):
        if f.endswith('.json'):
            shutil.copy(os.path.join(d, f), dst)

for sub, src in [('4.0.1', 'probes-r1/ig-4.0.1'), ('4.3.0', 'probes-r1/ig-4.3.0'), ('5.0.0', 'probes-r1/ig-5.0.0')]:
    dst = os.path.join(OUT, 'ig', sub)
    os.makedirs(dst, exist_ok=True)
    for f in glob.glob(f'{E}/{src}/*.json'):
        shutil.copy(f, dst)

for v in VERS:
    dst = os.path.join(OUT, 'ig-r2', v)
    os.makedirs(dst, exist_ok=True)
    for f in glob.glob(f'{E}/probes-r2/ig-{v}/*.json'):
        shutil.copy(f, dst)

json.dump(data, open(os.path.join(OUT, 'hl7.json'), 'w'), indent=0, sort_keys=True)
miss = [k for k, v in data.items() if v['status'] == 'missing']
print(len(data), 'entradas;', len(miss), 'sin salida:', miss[:20])
