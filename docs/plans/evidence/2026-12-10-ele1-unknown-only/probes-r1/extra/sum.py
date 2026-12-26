import json,sys,os
# Resumen completo por sonda (sin truncar): severidad, code, message-id, expresión y texto. Uso: sum.py <dir>
P=sys.argv[1]
SKIP=('dom-6','Best Practice')
for v in ['4.0.1','4.3.0','5.0.0']:
    d=json.load(open(f'{P}/hl7-{v}.json'))
    out={}
    for e in d.get('entry',[]):
        oo=e['resource']; f='?'
        for x in oo.get('extension',[]):
            if x['url'].endswith('operationoutcome-file'): f=os.path.basename(x.get('valueString'))
        rows=[]
        for i in oo.get('issue',[]):
            t=i.get('details',{}).get('text','')
            if any(s in t for s in SKIP) or i['severity']=='information': continue
            mid=next((x.get('valueCode') or x.get('valueString') for x in i.get('extension',[]) if x['url'].endswith('operationoutcome-message-id')),'')
            rows.append(f"{i['severity']} | {i.get('code')} | {mid} | {(i.get('expression') or [''])[0]} | {t}")
        out[f]=rows
    print('=====',v)
    for f in sorted(os.listdir(f'{P}/in')):
        print('==',f)
        for r in out.get(f,['NO HL7 OUTPUT']): print('   ',r)
