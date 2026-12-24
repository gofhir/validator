import json, os, sys
# Full per-probe summary of the HL7 outputs: severity | code | message-id | expression | line:col | text.
# Information issues are left out; warnings stay. Usage: python3 -I sum.py <manifest dir>
P = sys.argv[1]
SETS = [('in', 'hl7-{v}.json'), ('in-profiled', 'hl7-profiled-{v}.json'), ('in-crash', 'hl7-crash-{v}.json')]
ext = lambda i, s, k: next((x.get(k) for x in i.get('extension', []) if x['url'].endswith(s)), '')
for v in ['4.0.1', '4.3.0', '5.0.0']:
    print('=====', v)
    for d, out in SETS:
        path = os.path.join(P, out.format(v=v))
        res = {}
        if os.path.exists(path):
            j = json.load(open(path))
            for e in j.get('entry', [j] if j.get('resourceType') == 'OperationOutcome' else []):
                oo = e['resource'] if 'resource' in e else e
                f = os.path.basename(ext(oo, 'operationoutcome-file', 'valueString') or '?')
                rows = []
                for i in oo.get('issue', []):
                    if i['severity'] == 'information':
                        continue
                    mid = ext(i, 'operationoutcome-message-id', 'valueCode') or ext(i, 'operationoutcome-message-id', 'valueString') or ''
                    lc = f"{ext(i, 'issue-line', 'valueInteger')}:{ext(i, 'issue-col', 'valueInteger')}"
                    rows.append(f"{i['severity']} | {i.get('code')} | {mid} | {(i.get('expression') or [''])[0]} | {lc} | {i.get('details', {}).get('text', '')}")
                res[f] = rows
        for f in sorted(os.listdir(os.path.join(P, d))):
            print(f'== {d}/{f}')
            for r in res.get(f, ['NO HL7 OUTPUT (the run aborted, see logs/)']):
                print('   ', r)
