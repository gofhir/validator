import json,sys,os,re
# Resumen por sonda: HL7 (bundle de salida de validator_cli) y gofhir (lista JSON por archivo).
P=sys.argv[1]
SKIP=('dom-6','narrative','Best Practice','Unknown extension','has not been checked','Example URL','UUIDs','fullUrl')
def hl7(v):
    d=json.load(open(f'{P}/hl7-{v}.json'))
    out={}
    for e in d.get('entry',[]):
        oo=e['resource']; f=None
        for x in oo.get('extension',[]):
            if x['url'].endswith('operationoutcome-file'): f=x.get('valueString')
        f=os.path.basename(f or '?')
        out[f]=[(i['severity'],(i.get('expression') or [''])[0],i.get('details',{}).get('text','')) for i in oo.get('issue',[]) if i['severity'] in('error','warning') and not any(s in i.get('details',{}).get('text','') for s in SKIP)]
    return out
for v in ['4.0.1','4.3.0','5.0.0']:
    h=hl7(v)
    print('=====',v)
    for f in sorted(os.listdir(f'{P}/in')):
        print('==',f)
        for s,e,t in h.get(f,[('?','','NO HL7 OUTPUT')]): print('   HL7  ',s,'|',e,'|',t[:110])
