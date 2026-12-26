import json,re,os,sys
E=sys.argv[1]
KEYS=[('NV',r'^None of the codings provided are in the value set'),('VDV',r'for the versionless include in the ValueSet include is different'),('VD',r'in the ValueSet include is different to the one in the value'),('NDEF',r'^A definition for CodeSystem .* could not be found'),('UC',r'^Unknown code')]
def load(v,ig):
    r={}
    for e in json.load(open(f'{E}/{v}/{ig}/hl7-raw.json'))['entry']:
        oo=e['resource']
        f=[x['valueString'] for x in oo['extension'] if x['url'].endswith('operationoutcome-file')][0]
        n=os.path.basename(f)[:-5]; vs,c=n.split('__')
        fails=set();msgs=[]
        for i in oo['issue']:
            t=i['details']['text']
            m=re.match(r'Constraint failed: (mot|mof|moe):',t)
            if m: fails.add(m.group(1));continue
            if 'dom-6' in t or 'performer' in t or 'effective[x]' in t: continue
            k=next((k for k,p in KEYS if re.search(p,t)),'OTHER:'+t)
            msgs.append(f"{k}({i['severity'][0]})")
        mo='ERR' if len(fails)!=2 else ({'mot','mof','moe'}-fails).pop()
        mo={'mot':'true','mof':'false','moe':'empty'}.get(mo,mo)
        r[(vs,c)]=(mo,sorted(set(msgs)))
    return r
VSS=['pin1','pin2c','nover','star','star-excl1','whole1','whole-nover','excl-nover','two-ed']
COD=['v1a','v2a','v1c','v2c','v3a','a-nover','c-nover']
out=["# HL7 7.0.10 `-tx n/a`: ValueSet membership with CodeSystem versions (#248)\n",
"Cell = `memberOf` (true/false/empty) and, after `|`, the binding verdict: `ok` = no binding message; otherwise message keys (e/w = severity).\n",
"Keys: NV = \"None of the codings provided are in the value set 'X' …, and a coding from this value set is required\"; VD = \"The code system … version 'V' in the ValueSet include is different to the one in the value ('W')\"; VDV = same with \"for the versionless include\" (include has no version, Coding has a version differing from the loaded one); NDEF = \"A definition for CodeSystem … version 'W' could not be found, so the code cannot be validated. Valid versions: …\"; UC = \"Unknown code 'c' in the CodeSystem … version 'V'\".\n"]
data={}
for v in ['r4','r4b','r5']:
    for ig in ['both','only-v1']: data[(v,ig)]=load(v,ig)
def cell(x): return f"{x[0]} \\| {' '.join(x[1]) or 'ok'}"
for ig in ['both','only-v1']:
    for v in ['r4','r4b','r5']:
        d=data[(v,ig)]
        out.append(f"\n## {v.upper()} — IG {ig}\n\n| ValueSet | "+" | ".join(COD)+" |\n|---|"+"---|"*len(COD))
        for vs in VSS:
            row=[cell(d[(vs,c)]) if (vs,c) in d else '-' for c in COD]
            if all(x=='-' for x in row): continue
            out.append(f"| {vs} | "+" | ".join(row)+" |")
out.append("\n## Differences across FHIR versions\n")
nd=0
for ig in ['both','only-v1']:
    for k in data[('r4',ig)]:
        a,b,c=(data[(v,ig)][k] for v in ['r4','r4b','r5'])
        if not (a==b==c): nd+=1;out.append(f"- {ig} {k}: R4={cell(a)}; R4B={cell(b)}; R5={cell(c)}")
out.append(f"\nTotal cells differing: {nd}\n")
open(f'{E}/table.md','w').write("\n".join(out)+"\n")
