import json,os,sys,tarfile,io
E=sys.argv[1]
AC='http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical'
P='http://example.org/fhir/StructureDefinition/obs-memberof3'
H='http://hl7.org/fhir/ValueSet/'
VSS={'cond':H+'condition-code','allergy':H+'allergyintolerance-clinical','obs':H+'observation-codes','nonex':'http://example.org/fhir/ValueSet/does-not-exist'}
vers={'r4':'4.0.1','r4b':'4.3.0','r5':'5.0.0'}
cons=[]
for t,sub in (('cc',''),('cd','coding.first().')):
    for k,u in VSS.items():
        e=f"{sub}memberOf('{u}')"
        cons.append((f'mo-{t}-{k}',e,f'{t} {k}'))
        cons.append((f'mo-{t}-{k}-e',e+'.empty()',f'{t} {k} empty'))
SN={"system":"http://snomed.info/sct","code":"38341003"}
I={
'i1-snomed':{"coding":[SN]},
'i2-loinc':{"coding":[{"system":"http://loinc.org","code":"8867-4"}]},
'i3-unknown':{"coding":[{"system":"http://example.org/other","code":"x"}]},
'i4-cc-snomed-allergy':{"coding":[SN,{"system":AC,"code":"active"}]},
'i5-cc-unknown-allergy':{"coding":[{"system":"http://example.org/other","code":"x"},{"system":AC,"code":"active"}]},
'i6-snomed-73211009':{"coding":[{"system":"http://snomed.info/sct","code":"73211009"}]},
'i7-snomed-enumerated':{"coding":[{"system":"http://snomed.info/sct","code":"160245001"}]},
}
for k,v in vers.items():
    d=f'{E}/{k}'
    os.makedirs(d+'/inst',exist_ok=True); os.makedirs(d+'/ig',exist_ok=True)
    for n,cc in I.items():
        json.dump({"resourceType":"Observation","id":n[:2],"meta":{"profile":[P]},"status":"final","code":cc,"subject":{"display":"x"}},open(f'{d}/inst/{n}.json','w'),indent=1)
    sd={"resourceType":"StructureDefinition","id":"obs-memberof3","url":P,"name":"obsmemberof3","status":"draft","fhirVersion":v,"kind":"resource","abstract":False,"type":"Observation","baseDefinition":"http://hl7.org/fhir/StructureDefinition/Observation","derivation":"constraint",
    "differential":{"element":[{"id":"Observation.code","path":"Observation.code","constraint":[{"key":a,"severity":"error","human":h,"expression":e} for a,e,h in cons]}]}}
    json.dump(sd,open(f'{d}/ig/StructureDefinition-obs-memberof3.json','w'),indent=1)
    pj=json.dumps({"name":"example.probememberof3","version":"0.1.0","fhirVersions":[v]})
    with tarfile.open(f'{d}/probe.tgz','w:gz') as t:
        for name,data in [('package/package.json',pj.encode()),('package/StructureDefinition-obs-memberof3.json',json.dumps(sd).encode())]:
            ti=tarfile.TarInfo(name);ti.size=len(data);t.addfile(ti,io.BytesIO(data))
