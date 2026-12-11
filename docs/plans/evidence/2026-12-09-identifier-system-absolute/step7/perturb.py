# Makes, from each sampled example, a copy whose first Identifier with a system and one more (seeded) get a system
# value from a fixed list of edge values, so that the rule has something to fire on (the official examples hold none).
import json, random, sys, os
S, SEED = sys.argv[1], 20261210
VALUES=['local','','HTTP://example.org/x','ftp://example.org/x','urn:','mailto:a@b.org','2.16.840.1.113883.4.1','#loc',' https://example.org/x','https://example.org/ok','urn:oid:1.2.3','http:']
def idents(o, acc):
    if isinstance(o, dict):
        for k,v in o.items():
            if k in ('identifier','masterIdentifier','valueIdentifier'):
                for x in (v if isinstance(v,list) else [v]):
                    if isinstance(x,dict) and isinstance(x.get('system'),str): acc.append(x)
            idents(v, acc)
    elif isinstance(o, list):
        for v in o: idents(v, acc)
rows=[]
for v in ('r4','r4b','r5'):
    d=f'{S}/perturbed/{v}'; os.makedirs(d, exist_ok=True)
    out=[]
    for f in [l.strip() for l in open(f'{S}/lists/sample-{v}.txt') if l.strip()]:
        doc=json.load(open(f,encoding='utf-8')); acc=[]; idents(doc,acc)
        rnd=random.Random(f'{SEED}{os.path.basename(f)}')
        picks=[acc[0]]+([rnd.choice(acc)] if len(acc)>1 else [])
        for x in picks: x['system']=rnd.choice(VALUES)
        p=f'{d}/{os.path.basename(f)}'
        json.dump(doc,open(p,'w',encoding='utf-8'),ensure_ascii=False)
        out.append(p)
    open(f'{S}/lists/perturbed-{v}.txt','w').write('\n'.join(out)+'\n'); rows.append(f'{v} perturbed={len(out)}')
print('\n'.join(rows))
