#!/usr/bin/env python3
"""Markdown table of both validators. usage: table.py RUN_DIR"""
import json, re, sys, os
R = sys.argv[1]; V = ('4.0.1', '4.3.0', '5.0.0'); H, G = {}, {}
NOISE = re.compile(r'dom-6|example\.org/e|No code|example\.org')
# short the 1 MB texts that messages repeat
def sh(s): return re.sub(r'([^ ]{12})[^ ]{60,}', r'\1…', s)[:130]
for v in V:
    H[v], G[v] = {}, {}
    if not os.path.exists(f'{R}/hl7-{v}.json'): continue
    b = json.load(open(f'{R}/hl7-{v}.json'))
    for oo in [e['resource'] for e in b['entry']] if b['resourceType'] == 'Bundle' else [b]:
        f = next(x['valueString'] for x in oo['extension'] if x['url'].endswith('operationoutcome-file'))
        rows = []
        for i in oo.get('issue', []):
            if i['severity'] == 'information' or NOISE.search(i['details']['text'][:3000]): continue
            mid = next((x.get('valueCode') or x.get('valueString') for x in i.get('extension', []) if 'message-id' in x['url']), '?')
            rows.append(f"{i['severity']}/{i['code']} {mid} @{(i.get('expression') or ['?'])[0]}")
        H[v][os.path.basename(f)[:-5]] = sorted(set(rows))
    for x in json.load(open(f'{R}/gv-{v}.json')):
        G[v][os.path.basename(x['resource'])[:-5]] = sorted({f"{i['severity']}/{i['code']} {sh(i['diagnostics'])} @{(i.get('expression') or ['?'])[0]}" for i in x.get('issues') or [] if i['severity'] != 'information' and not NOISE.search(i['diagnostics'])})
print('| Probe | Version | HL7 7.0.11 | This library |\n|---|---|---|---|')
for n in sorted(set().union(*H.values(), *G.values())):
    groups = {}
    for v in V: 
        if H[v]: groups.setdefault((tuple(H[v].get(n, ['MISSING'])), tuple(G[v].get(n, ['MISSING']))), []).append(v)
    for (h, g), vs in groups.items():
        print(f"| {n} | {'all' if len(vs) == 3 else ', '.join(vs)} | {'<br>'.join(h) or '-'} | {'<br>'.join(x.replace('|', '/') for x in g) or '-'} |")
