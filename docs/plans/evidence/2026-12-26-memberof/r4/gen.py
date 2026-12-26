import json,os,sys
E=sys.argv[1]
CS='http://example.org/fhir/CodeSystem/cs-ver'
P='http://example.org/fhir/StructureDefinition/obs-memberof4'
U='http://example.org/fhir/ValueSet/'
vers={'r4':'4.0.1','r4b':'4.3.0','r5':'5.0.0'}
def vs(i,inc,exc=None):
    c={"include":inc}
    if exc: c["exclude"]=exc
    return {"resourceType":"ValueSet","id":i,"url":U+i,"name":i.replace('-','_'),"status":"draft","compose":c}
def cs(ver,codes):
    return {"resourceType":"CodeSystem","id":f"cs-ver-{ver}","url":CS,"version":ver,"name":f"cs_ver_{ver}","status":"draft","content":"complete","caseSensitive":True,
            "concept":[{"code":c,"display":c.upper()} for c in codes]}
CSD=[cs("1",["a","b"]),cs("2",["a","b","c"])]
VSD=[vs('vs-pin1',[{"system":CS,"version":"1","concept":[{"code":"a"}]}]),
     vs('vs-star-excl1',[{"system":CS,"version":"*","concept":[{"code":"a"}]}],[{"system":CS,"version":"1","concept":[{"code":"a"}]}]),
     vs('vs-pin2c',[{"system":CS,"version":"2","concept":[{"code":"c"}]}])]
VSS={'pin1':U+'vs-pin1','star-excl1':U+'vs-star-excl1','pin2c':U+'vs-pin2c'}
cons=[]
for t,sub in (('cc',''),('cd','coding.first().')):
    for k,u in VSS.items():
        e=f"{sub}memberOf('{u}')"
        cons.append((f'mo-{t}-{k}',e,f'{t} {k}'))
        cons.append((f'mo-{t}-{k}-e',e+'.empty()',f'{t} {k} empty'))
I={
'v2a-sys':{"system":CS,"version":"2","code":"a"},
'v1a-sys':{"system":CS,"version":"1","code":"a"},
'a-sys-nover':{"system":CS,"code":"a"},
'v2a-nosys':{"version":"2","code":"a","display":"A"},
'v1a-nosys':{"version":"1","code":"a","display":"A"},
'a-nosys':{"code":"a","display":"A"},
'c-v1-sys':{"system":CS,"version":"1","code":"c"},
'c-nosys-v2':{"version":"2","code":"c","display":"C"},
}
for k,v in vers.items():
    d=f'{E}/{k}'
    os.makedirs(d+'/inst',exist_ok=True); os.makedirs(d+'/ig',exist_ok=True)
    for n,c in I.items():
        json.dump({"resourceType":"Observation","id":n[:8].replace('-','x'),"meta":{"profile":[P]},"status":"final","code":{"coding":[c]},"subject":{"display":"x"}},open(f'{d}/inst/{n}.json','w'),indent=1)
    sd={"resourceType":"StructureDefinition","id":"obs-memberof4","url":P,"name":"obsmemberof4","status":"draft","fhirVersion":v,"kind":"resource","abstract":False,"type":"Observation","baseDefinition":"http://hl7.org/fhir/StructureDefinition/Observation","derivation":"constraint",
    "differential":{"element":[{"id":"Observation.code","path":"Observation.code","constraint":[{"key":a,"severity":"error","human":h,"expression":e} for a,e,h in cons]}]}}
    json.dump(sd,open(f'{d}/ig/StructureDefinition-obs-memberof4.json','w'),indent=1)
    for x in VSD+CSD: json.dump(x,open(f'{d}/ig/{x["resourceType"]}-{x["id"]}.json','w'),indent=1)
