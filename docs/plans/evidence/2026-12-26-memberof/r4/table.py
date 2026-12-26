import json,re,os,sys
E=sys.argv[1]
VS=['pin1','star-excl1','pin2c']
cols=[f'{t}-{k}' for t in ('cc','cd') for k in VS]
def parse(path):
    res={}
    for e in json.load(open(path))['entry']:
        oo=e['resource'];f=[x['valueString'] for x in oo['extension'] if x['url'].endswith('operationoutcome-file')][0]
        n=os.path.basename(f)[:-5];s=res.setdefault(n,(set(),[]))
        for i in oo['issue']:
            t=i['details']['text'];m=re.search(r'Constraint failed: (mo-[a-z0-9-]+):',t)
            if m: s[0].add(m.group(1))
            elif not any(x in t for x in('dom-6','should have a performer','effective[x]')): s[1].append(f"{i['severity']}: {t}")
    return res
def val(fails,c):
    x=f'mo-{c}' not in fails; e=f'mo-{c}-e' not in fails
    if x and not e: return 'true'
    if x and e: return 'empty'
    return 'empty' if e else 'false'
out=["# memberOf probe, round 4 (#205): HL7 7.0.10, versioned CodeSystem\n","Cell = HL7 result derived from `X` and `X.empty()`: X passes & X.empty() fails → true; X fails & X.empty() passes → empty; both fail → false; both pass → empty (an empty result counts as a pass).\n","CodeSystem `http://example.org/fhir/CodeSystem/cs-ver` (complete): v1 = {a,b}, v2 = {a,b,c}. vs-pin1 = include v1 [a]; vs-star-excl1 = include `*` [a] exclude v1 [a]; vs-pin2c = include v2 [c]. cc = `memberOf` on the CodeableConcept; cd = `coding.first().memberOf`.\n"]
vals={}
for v in ['r4','r4b','r5']:
    h=parse(f'{E}/{v}/hl7-raw.json')
    out.append(f"\n## {v.upper()}\n\n| instance | "+" | ".join(cols)+" |\n|---|"+"---|"*len(cols))
    for n in sorted(h):
        row=[val(h[n][0],c) for c in cols]; vals.setdefault(n,{})[v]=row
        out.append(f"| {n} | "+" | ".join(row)+" |")
    out.append(f"\n### Other messages ({v})\n\n| instance | HL7 |\n|---|---|")
    for n in sorted(h):
        out.append(f"| {n} | {' ; '.join(sorted(set(h[n][1]))) or '-'} |")
d=[n for n in vals if not (vals[n]['r4']==vals[n]['r4b']==vals[n]['r5'])]
out.append(f"\n## Differences across R4/R4B/R5 (constraint cells)\n\nInstances differing: {d or 'none'}\n")
open(f'{E}/table.md','w').write("\n".join(out).replace(os.path.abspath(E),'.').replace('~','~')+"\n")
