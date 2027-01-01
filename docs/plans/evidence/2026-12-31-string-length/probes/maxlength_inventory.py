# Every StructureDefinition element that declares maxLength, in every package of the FHIR cache.
import json,glob,os,sys
root=os.path.expanduser('~/.fhir/packages')
for p in sorted(os.listdir(root)):
    n=0; hits=[]
    for f in glob.glob(f'{root}/{p}/package/**/*.json',recursive=True):
        try: t=open(f,encoding='utf-8-sig').read()
        except Exception: continue
        if '"StructureDefinition"' not in t: continue
        try: d=json.loads(t)
        except Exception: continue
        if d.get('resourceType')!='StructureDefinition': continue
        n+=1
        for view in('differential','snapshot'):
            for e in d.get(view,{}).get('element',[]):
                if 'maxLength' in e: hits.append((d.get('kind'),d['url'].split('/')[-1],view,e.get('id',e['path']),e['maxLength'],[ (t.get('code') or '')[-30:] for t in e.get('type',[])]))
    if n: print(f'## {p}: {n} SD, {len(hits)} elements')
    for h in sorted(hits,key=str): print('  ',*h)
