# Every published code the rule rejects, and in which versions that is a change (changes_in; empty: an error already), found by the type the core definitions give each element.
#     python3 -I codes.py <fhir package cache> <fhir-test-cases clone> <repository> > published-codes.jsonl
#
# Each line is a value that the rule rejects: changes_in lists the versions whose verdict changes (none: it is an error
# already), and compare_baseline the groups of make compare-baseline in which it does.
import json, os, re, sys, glob

PACKAGES, CASES, REPO = sys.argv[1:4]
CORES = {'4.0.1': 'hl7.fhir.r4.core#4.0.1', '4.3.0': 'hl7.fhir.r4b.core#4.3.0', '5.0.0': 'hl7.fhir.r5.core#5.0.0'}
# Unicode White_Space.
WS = set('\t\n\x0b\x0c\r \x85\xa0\u1680\u2028\u2029\u202f\u205f\u3000') | {chr(c) for c in range(0x2000, 0x200b)}
RE2S = r'[ \t\n\f\r]'
OLD = {v: re.compile(r'[^ \t\n\f\r]+(%s[^ \t\n\f\r]+)*' % (' ' if v == '5.0.0' else RE2S)) for v in CORES}


def new_ok(s):
    return s != '' and not any(c in WS and c != ' ' for c in s) and s[0] != ' ' and s[-1] != ' ' and '  ' not in s


defs, names = {}, set()
for ver, d in CORES.items():
    types = {}
    for f in glob.glob(f'{PACKAGES}/{d}/package/StructureDefinition-*.json'):
        sd = json.load(open(f, encoding='utf-8-sig'))
        if sd['kind'] not in ('resource', 'complex-type', 'primitive-type') or sd.get('derivation') == 'constraint':
            continue
        els = {e['path']: e for e in sd['snapshot']['element']}
        kids = {}
        for p, e in els.items():
            if '.' in p:
                parent, name = p.rsplit('.', 1)
                kids.setdefault(parent, {})[name] = e
                if any(t.get('code') == 'code' for t in e.get('type', [])):
                    names.add(name)
        types[sd['type']] = (sd, els, kids)
    derived = [t for t, (sd, _, _) in types.items() if sd['kind'] == 'primitive-type' and sd.get('baseDefinition', '').endswith('/code')]
    assert not derived, derived
    defs[ver] = types


def suspicious(o):
    if isinstance(o, dict):
        for k, v in o.items():
            if k in names or k.endswith('Code'):
                if any(isinstance(x, str) and not new_ok(x) for x in (v if isinstance(v, list) else [v])):
                    return True
            if suspicious(v):
                return True
    elif isinstance(o, list):
        return any(suspicious(v) for v in o)
    return False


def walk(types, typ, at, obj, path, hits, shadow):
    """obj is the object at element path `at` of type `typ`."""
    _, els, kids = types[typ]
    children = kids.get(at, {})
    for key, val in obj.items():
        # The discriminator of a resource is no element; ExampleScenario.instance.resourceType (R4, R4B) is one.
        if key == 'fhir_comments' or key == 'resourceType' and key not in children:
            continue
        name, isShadow = (key[1:], True) if key.startswith('_') else (key, shadow)
        el, code = children.get(name), None
        if el is None:
            for n, e in children.items():
                if n.endswith('[x]') and name.startswith(n[:-3]):
                    suffix = name[len(n) - 3:]
                    for t in e.get('type', []):
                        if t['code'][:1].upper() + t['code'][1:] == suffix:
                            el, code = e, t['code']
        if el is None:
            continue
        if code is None and el.get('type'):
            code = el['type'][0]['code']
        for i, item in enumerate(val if isinstance(val, list) else [val]):
            p = f'{path}.{name}' + (f'[{i}]' if isinstance(val, list) else '')
            if key.startswith('_'):
                if isinstance(item, dict) and 'extension' in item:
                    walk(types, 'Element', 'Element', item, p, hits, True)
                continue
            ref = el.get('contentReference')
            if ref:
                if isinstance(item, dict):
                    walk(types, typ, ref.split('#')[-1], item, p, hits, isShadow)
            elif isinstance(item, str):
                if code == 'code' and not new_ok(item):
                    hits.append((p, item, isShadow))
            elif isinstance(item, dict):
                if code in ('BackboneElement', 'Element') and el['path'] in kids:
                    walk(types, typ, el['path'], item, p, hits, isShadow)
                elif code in ('Resource', 'DomainResource'):
                    rt = item.get('resourceType')
                    if rt in types:
                        walk(types, rt, rt, item, p, hits, isShadow)
                elif code in types:
                    walk(types, code, code, item, p, hits, isShadow)


counts = {'files': 0, 'unreadable': 0, 'no_definition': []}


def scan(root, label, ver, f):
    counts['files'] += 1
    try:
        o = json.loads(open(f, 'rb').read().decode('utf-8-sig'))
    except Exception:
        counts['unreadable'] += 1
        return
    if not suspicious(o):
        return
    rt = o.get('resourceType') if isinstance(o, dict) else None
    found = {}
    for v in ([ver] if ver in CORES else list(CORES)):
        if rt not in defs[v]:
            continue
        hits = []
        walk(defs[v], rt, rt, o, rt, hits, False)
        for path, value, shadow in hits:
            vs = found.setdefault((path, value, shadow), [])
            if OLD[v].fullmatch(value):
                vs.append(v)
    if not any(rt in defs[v] for v in CORES):
        counts['no_definition'].append(f'{label}/{os.path.relpath(f, root)}')
    groups = BASELINE.get(os.path.realpath(f), [])
    for (path, value, shadow), vs in found.items():
        print(json.dumps({'compare_baseline': sorted({g for g, v in groups if v in vs and not shadow}),
                          'source': label, 'file': os.path.relpath(f, root), 'changes_in': vs, 'declared': ver,
                          'path': path, 'value': value, 'reached': not shadow}))


def baseline_files():
    """The files `make compare-baseline` validates, each with the group and the version that validates it."""
    out = {}
    manifest = json.load(open(f'{REPO}/testdata/m12-slice-scoping/corpus.json'))
    for g in manifest['groups']:
        files = [f for pattern in g.get('files', []) for f in glob.glob(f'{REPO}/{pattern}')]
        left_out = {e['file'] for e in g.get('exclude', [])}
        for p in g.get('examplesOf', []):
            d = f"{PACKAGES}/{p}/{g.get('examplesDir') or 'package/example'}"
            files += [f for f in glob.glob(f'{d}/*.json') if os.path.basename(f) not in left_out and not f.endswith('/package.json')]
        for f in files:
            out.setdefault(os.path.realpath(f), []).append((g['name'], g.get('version') or '4.0.1'))
    return out


BASELINE = baseline_files()


def package_version(d):
    try:
        m = json.load(open(f'{d}/package/package.json', encoding='utf-8-sig'))
    except Exception:
        return None
    for v in (m.get('fhirVersions') or m.get('fhir-version-list') or []):
        for known in CORES:
            if v.split('.')[:2] == known.split('.')[:2]:
                return known
        return v
    return None


def tree(root, label, version_of):
    for r, dirs, fs in os.walk(root):
        dirs[:] = sorted(x for x in dirs if x not in ('.git', '.cache') and 'snomed' not in x.lower() and x != 'terminology')
        for x in sorted(fs):
            if x.endswith('.json'):
                f = os.path.join(r, x)
                scan(root, label, version_of(os.path.relpath(f, root)), f)


versions = {d: package_version(f'{PACKAGES}/{d}') for d in os.listdir(PACKAGES) if os.path.isdir(f'{PACKAGES}/{d}')}
tree(PACKAGES, 'packages', lambda rel: versions.get(rel.split('/')[0]))
folders = {'r4': '4.0.1', 'r4b': '4.3.0', 'r5': '5.0.0', 'r3': '3.0'}
tree(CASES, 'fhir-test-cases', lambda rel: folders.get(rel.split('/')[0]))
tree(f'{REPO}/testdata', 'testdata', lambda rel: None)
print(json.dumps({k: (len(v) if isinstance(v, list) else v) for k, v in counts.items()}), file=sys.stderr)
for x in counts['no_definition']:
    print('no definition: ' + x, file=sys.stderr)
