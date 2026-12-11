# Picks, per version, the example files that hold an Identifier with a system (an object under identifier,
# masterIdentifier, valueIdentifier or an assigner-like Reference.identifier) and samples N of them with a fixed seed.
# Also reports how many hold a system that is not absolute (the rule's trigger) by the HL7 criterion.
import json, random, sys
S, E, N, SEED = sys.argv[1], sys.argv[2], int(sys.argv[3]), 20261210
KEYS={'identifier','masterIdentifier','valueIdentifier','subscriberId'}
def walk(o, acc):
    if isinstance(o, dict):
        for k,v in o.items():
            if k in ('identifier','masterIdentifier','valueIdentifier'):
                for x in (v if isinstance(v,list) else [v]):
                    if isinstance(x,dict) and isinstance(x.get('system'),str): acc.append(x['system'])
            walk(v, acc)
    elif isinstance(o, list):
        for v in o: walk(v, acc)
rows=[]
for v in ('r4','r4b','r5'):
    files=[l.strip() for l in open(f'{S}/lists/list-{v}.txt') if l.strip()]
    cand=[]; local=[]
    for f in files:
        try: d=json.load(open(f,encoding='utf-8'))
        except Exception: continue
        acc=[]; walk(d,acc)
        if acc:
            cand.append(f)
            if any(not s.startswith(('urn:','http:','https:')) for s in acc): local.append(f)
    rnd=random.Random(SEED); pick=sorted(rnd.sample(cand,min(N,len(cand))))
    # local ones are always included (they are where the rule could fire)
    pick=sorted(set(pick)|set(local))
    open(f'{S}/lists/sample-{v}.txt','w').write('\n'.join(pick)+'\n')
    rows.append(f"{v} files={len(files)} with_identifier_system={len(cand)} with_local_system={len(local)} sampled={len(pick)} seed={SEED}")
open(E+'/sample.txt','w').write('\n'.join(rows)+'\n'); print('\n'.join(rows))
