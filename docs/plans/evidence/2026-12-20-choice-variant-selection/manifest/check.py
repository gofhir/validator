import json, os, re, sys, glob
from collections import Counter
# Predicts, from the core StructureDefinitions of each release (not the profiles), which variant the plan's rule keeps
# in every object (the first type of the base ElementDefinition.type whose key is present: valueX, or _valueX when X is
# primitive) and which keys it discards, and compares that with HL7's "Unrecognized property" issues.
# Usage: python3 -I check.py <manifest dir>
P = sys.argv[1]
CORE = {'4.0.1': 'hl7.fhir.r4.core#4.0.1', '4.3.0': 'hl7.fhir.r4b.core#4.3.0', '5.0.0': 'hl7.fhir.r5.core#5.0.0'}
SETS = [('in', 'hl7-{v}.json'), ('in-profiled', 'hl7-profiled-{v}.json')]
cap = lambda t: t[0].upper() + t[1:]
isprim = lambda t: t[0].islower()


def load(v):
    sds = {}
    for f in glob.glob(os.path.expanduser(f'~/.fhir/packages/{CORE[v]}/package/StructureDefinition-*.json')):
        s = json.load(open(f))
        if s.get('derivation') == 'constraint' or s.get('kind') == 'logical':
            continue
        sds[s['type']] = {e['path']: e for e in s['snapshot']['element']}
    return sds


def walk(sds, obj, root, path, hl, out):
    """obj: JSON object; root: SD type; path: element path in that SD; hl: HL7-style expression of obj."""
    eds = sds.get(root)
    if eds is None or not isinstance(obj, dict):
        return
    kids = {p[len(path) + 1:]: e for p, e in eds.items() if p.startswith(path + '.') and '.' not in p[len(path) + 1:]}
    for name, ed in kids.items():
        if name.endswith('[x]'):
            base = name[:-3]
            types = [t['code'] for t in ed.get('type', [])]
            keys = {}
            for t in types:
                ks = [k for k in (base + cap(t), '_' + base + cap(t)) if k in obj and (not k.startswith('_') or isprim(t))]
                if ks:
                    keys[t] = ks
            if not keys:
                continue
            win = next(t for t in types if t in keys)
            lost = [k for t in types if t in keys and t != win for k in keys[t]]
            out.append({'hl': hl, 'base': base, 'win': base + cap(win), 'lost': lost, 'lost_types': [t for t in keys if t != win]})
            descend(sds, obj, base + cap(win), ed, win, root, hl, out, base + '[x]')
        else:
            t = (ed.get('type') or [{}])[0].get('code', '')
            descend(sds, obj, name, ed, t, root, hl, out)


def descend(sds, obj, key, ed, t, root, hl, out, shown=None):
    for k in (key, '_' + key):
        if k not in obj or (k.startswith('_') and not isprim(t or 'X')):
            continue
        v = obj[k]
        items = list(enumerate(v)) if isinstance(v, list) else [(None, v)]
        for i, it in items:
            h = f"{hl}.{shown or key}" + ('' if i is None or k.startswith('_') else f'[{i}]')
            if not isinstance(it, dict):
                continue
            if k.startswith('_'):
                walk(sds, it, 'Element', 'Element', h, out)
            elif 'contentReference' in ed:
                ref = ed['contentReference'].split('#')[1]
                walk(sds, it, ref.split('.')[0], ref, h, out)
            elif t in ('Resource', 'DomainResource') or (t == '' and 'resourceType' in it):
                rt = it.get('resourceType')
                walk(sds, it, rt, rt, h, out)
            elif t in ('BackboneElement', 'Element') and any(p.startswith(ed['path'] + '.') for p in sds[root]):
                walk(sds, it, root, ed['path'], h, out)
            elif not isprim(t or 'X'):
                walk(sds, it, t, t, h, out)


norm = lambda e: re.sub(r'\[\d+\]', '', re.sub(r'/\*.*?\*/', '', e))

for v in CORE:
    sds = load(v)
    print('=====', v)
    for d, outf in SETS:
        path = os.path.join(P, outf.format(v=v))
        hl7 = {}
        for e in json.load(open(path)).get('entry', []):
            oo = e['resource']
            f = os.path.basename(next(x['valueString'] for x in oo['extension'] if x['url'].endswith('operationoutcome-file')))
            hl7[f] = [((i.get('expression') or [''])[0], i['details']['text']) for i in oo.get('issue', [])]
        for f in sorted(os.listdir(os.path.join(P, d))):
            inst = json.load(open(os.path.join(P, d, f)))
            rt = inst['resourceType']
            out = []
            walk(sds, inst, rt, rt, rt, out)
            got = Counter()
            other = []
            for ex, tx in hl7.get(f, []):
                m = re.match(r"Unrecognized property '(.+)'$", tx)
                if m:
                    got[(norm(ex), m.group(1))] += 1
            exp = Counter((norm(o['hl']), k) for o in out for k in o['lost'])
            choice_keys = {k for o in out for k in o['lost']}
            extra = got - exp
            missing = exp - got
            # issues that read a discarded variant: an expression ending in the discarded key or in base.ofType(T)
            strip = lambda e: re.sub(r'/\*.*?\*/', '', e)
            read = [(ex, tx) for ex, tx in hl7.get(f, []) for o in out for t in o['lost_types']
                    if strip(ex).startswith(o['hl'] + f".{o['base']}.ofType({t})") or strip(ex).startswith(o['hl'] + f".{o['base']}{cap(t)}")]
            print(f'== {d}/{f}')
            for o in out:
                if o['lost']:
                    print(f"    keep {o['win']} at {o['hl']}; discard {', '.join(o['lost'])}")
            print(f"    HL7 unrecognized: {sorted(got.elements())}")
            if missing:
                print(f"    CONTRADICTION missing discard in HL7: {sorted(missing.elements())}")
            for (ex, k), n in extra.items():
                tag = 'CONTRADICTION extra choice discard' if k in choice_keys else 'other unrecognized (not a competing variant)'
                print(f"    {tag}: {ex} {k} x{n}")
            for ex, tx in read:
                print(f"    CONTRADICTION loser read: {ex} | {tx[:160]}")
