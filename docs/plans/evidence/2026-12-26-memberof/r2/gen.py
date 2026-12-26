import json,os,sys,tarfile,io
E=sys.argv[1]
SYS='http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical'
CSYS='http://terminology.hl7.org/CodeSystem/condition-clinical'
P='http://example.org/fhir/StructureDefinition/obs-memberof2'
U='http://example.org/fhir/ValueSet/'
VSS={'whole':'http://hl7.org/fhir/ValueSet/allergyintolerance-clinical','enum':U+'vs-enum','two':U+'vs-two'}
vers={'r4':'4.0.1','r4b':'4.3.0','r5':'5.0.0'}
def vs(i,inc):
    return {"resourceType":"ValueSet","id":i,"url":U+i,"name":i.replace('-','_'),"status":"draft","compose":{"include":inc}}
VSD=[vs('vs-enum',[{"system":SYS,"concept":[{"code":"active"},{"code":"inactive"}]}]),
     vs('vs-two',[{"system":SYS,"concept":[{"code":"active"}]},{"system":CSYS,"concept":[{"code":"active"}]}])]
cons=[]
for t,sub in (('cc',''),('cd','coding.first().')):
    for k,u in VSS.items():
        e=f"{sub}memberOf('{u}')"
        cons.append((f'mo-{t}-{k}',e,f'{t} {k}'))
        cons.append((f'mo-{t}-{k}-e',e+'.empty()',f'{t} {k} empty'))
I={
'n1-nosys-active':{"coding":[{"code":"active"}]},
'n2-nosys-active-ver':{"coding":[{"version":"1.0.1","code":"active"}]},
'n3-nosys-display':{"coding":[{"display":"Active"}]},
'n4-sys-nocode':{"coding":[{"system":SYS}]},
'n5-sys-nocode-display':{"coding":[{"system":SYS,"display":"Active"}]},
'n6-control':{"coding":[{"system":SYS,"code":"active"}]},
'n7-second-nosys':{"coding":[{"system":"http://example.org/other","code":"x"},{"code":"active"}]},
'n8-condition-active':{"coding":[{"system":CSYS,"code":"active"}]},
}
for k,v in vers.items():
    d=f'{E}/{k}'
    os.makedirs(d+'/inst',exist_ok=True); os.makedirs(d+'/ig',exist_ok=True)
    for n,cc in I.items():
        json.dump({"resourceType":"Observation","id":n[:2],"meta":{"profile":[P]},"status":"final","code":cc,"subject":{"display":"x"}},open(f'{d}/inst/{n}.json','w'),indent=1)
    sd={"resourceType":"StructureDefinition","id":"obs-memberof2","url":P,"name":"obsmemberof2","status":"draft","fhirVersion":v,"kind":"resource","abstract":False,"type":"Observation","baseDefinition":"http://hl7.org/fhir/StructureDefinition/Observation","derivation":"constraint",
    "differential":{"element":[{"id":"Observation.code","path":"Observation.code","constraint":[{"key":a,"severity":"error","human":h,"expression":e} for a,e,h in cons]}]}}
    json.dump(sd,open(f'{d}/ig/StructureDefinition-obs-memberof2.json','w'),indent=1)
    for x in VSD: json.dump(x,open(f'{d}/ig/ValueSet-{x["id"]}.json','w'),indent=1)
    pj=json.dumps({"name":"example.probememberof2","version":"0.1.0","fhirVersions":[v]})
    with tarfile.open(f'{d}/probe.tgz','w:gz') as t:
        for name,data in [('package/package.json',pj.encode()),('package/StructureDefinition-obs-memberof2.json',json.dumps(sd).encode())]+[(f'package/ValueSet-{x["id"]}.json',json.dumps(x).encode()) for x in VSD]:
            ti=tarfile.TarInfo(name);ti.size=len(data);t.addfile(ti,io.BytesIO(data))
