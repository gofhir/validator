import json,re,os,sys
E=sys.argv[1]
def load(v):
    r={}
    for e in json.load(open(f'{E}/{v}/hl7-raw.json'))['entry']:
        oo=e['resource']
        f=[x['valueString'] for x in oo['extension'] if x['url'].endswith('operationoutcome-file')][0]
        n=os.path.basename(f)[:-5]; vs,c=n.split('__')
        fails=set();msgs=[]
        for i in oo['issue']:
            t=i['details']['text']
            m=re.match(r'Constraint failed: (mot|mof|moe):',t)
            if m: fails.add(m.group(1));continue
            if 'dom-6' in t or 'performer' in t or 'effective[x]' in t: continue
            msgs.append(f"[{i['severity'][0]}] {t}")
        mo='ERR' if len(fails)!=2 else ({'mot','mof','moe'}-fails).pop()
        r[(vs,c)]=({'mot':'true','mof':'false','moe':'empty'}.get(mo,mo),msgs)
    return r
VSS=['rm-whole-nover','rm-enum-nover','rm-locked','uri-ed','uri-exact']
COD={'A':['d-v1','d-v2','d-nover','a-v1','a-v2'],'B':['a-20240101','a-20250101','a-nover']}
data={v:load(v) for v in ['r4','r4b','r5']}
msgid={};
def mid(m):
    m=m.replace('http://example.org/fhir/','…/')
    if m not in msgid: msgid[m]=f"M{len(msgid)+1}"
    return msgid[m]
def cell(x): return f"{x[0]} \\| "+(' '.join(mid(m) for m in x[1]) or 'ok')
out=["# HL7 7.0.10 `-tx n/a`: removed codes, lockedDate, URI-style versions (#248, round 2)\n","Cell = `memberOf` (true/false/empty) \\| binding messages (`ok` = none; Mn = message in the legend; [e]/[w] severity in legend).\n"]
for v in data:
    for grp,names in (('A',VSS[:3]),('B',VSS[3:])):
        out.append(f"\n## {v.upper()} — group {grp}\n\n| ValueSet | "+" | ".join(COD[grp])+" |\n|---|"+"---|"*len(COD[grp]))
        for vs in names:
            out.append(f"| {vs} | "+" | ".join(cell(data[v][(vs,c)]) for c in COD[grp])+" |")
out.append("\n## Differences across FHIR versions\n")
nd=0
for k in data['r4']:
    a,b,c=(data[v][k] for v in ['r4','r4b','r5'])
    if not (a==b==c): nd+=1;out.append(f"- {k}: R4={cell(a)}; R4B={cell(b)}; R5={cell(c)}")
out.append(f"\nTotal cells differing: {nd}\n\n## Message legend\n")
for m,i in msgid.items(): out.append(f"- **{i}** {m}")
open(f'{E}/table.md','w').write("\n".join(out)+"\n")
