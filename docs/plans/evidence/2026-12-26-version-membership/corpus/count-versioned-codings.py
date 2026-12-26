import json,glob,sys,os,collections
def walk(o,acc):
    if isinstance(o,dict):
        if 'system' in o and 'version' in o and isinstance(o['version'],str) and ('code' in o or 'display' in o):
            acc.append((o['system'],o['version'],o.get('code')))
        for v in o.values(): walk(v,acc)
    elif isinstance(o,list):
        for v in o: walk(v,acc)
for label,pat in [('probes+instances','testdata/m12-slice-scoping/**/*.json'),
 ('r4 examples',os.path.expanduser('~/.fhir/packages/hl7.fhir.r4.examples#4.0.1/package/*.json')),
 ('r4b examples',os.path.expanduser('~/.fhir/packages/hl7.fhir.r4b.examples#4.3.0/package/*.json')),
 ('r5 examples',os.path.expanduser('~/.fhir/packages/hl7.fhir.r5.examples#5.0.0/package/*.json'))]:
    acc=[];files=0;hit=0
    for f in glob.glob(pat,recursive=True):
        if 'packages/' in f and label.startswith('probes'): continue
        try: d=json.load(open(f))
        except Exception: continue
        files+=1;a=[];walk(d,a);acc+=a;hit+=bool(a)
    c=collections.Counter((s,v) for s,v,_ in acc)
    print(label,'files',files,'with versioned coding',hit,'codings',len(acc))
    for k,n in c.most_common(6): print('  ',k,n)
