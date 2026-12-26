import json,os,sys,tarfile,io
# r1e: las 15 instancias de r1 con gemelas `.empty()` (separan true, false y vacío), más dos fixtures de plan v4 §8.3:
#  - f1: code con display y sin version/system, contra el value set completo (`whole`);
#  - vs-onetwo: dos includes donde solo uno lista el código `active` (columnas cc-onetwo y cd-onetwo, en todas las instancias).
E=sys.argv[1]
VS='http://hl7.org/fhir/ValueSet/allergyintolerance-clinical'
SYS='http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical'
CSYS='http://terminology.hl7.org/CodeSystem/condition-clinical'
U='http://example.org/fhir/ValueSet/'
P='http://example.org/fhir/StructureDefinition/obs-memberof1e'
vers={'r4':'4.0.1','r4b':'4.3.0','r5':'5.0.0'}
def vs(i,inc):
    return {"resourceType":"ValueSet","id":i,"url":U+i,"name":i.replace('-','_'),"status":"draft","compose":{"include":inc}}
VSD=[vs('vs-onetwo',[{"system":SYS,"concept":[{"code":"active"},{"code":"inactive"}]},{"system":CSYS,"concept":[{"code":"resolved"}]}])]
base=[('mo-cc',"memberOf('%s')"%VS,'CodeableConcept itself'),
('mo-coding',"coding.first().memberOf('%s')"%VS,'coding.first()'),
('mo-code',"coding.code.first().memberOf('%s')"%VS,'coding.code.first() (bare code)'),
('mo-novs',"memberOf('http://example.org/fhir/ValueSet/does-not-exist')",'CodeableConcept vs non-existent VS'),
('mo-cc-onetwo',"memberOf('%svs-onetwo')"%U,'CodeableConcept vs two includes, one lists the code'),
('mo-coding-onetwo',"coding.first().memberOf('%svs-onetwo')"%U,'coding.first() vs two includes, one lists the code')]
cons=[]
for a,e,h in base:
    cons.append((a,e,h)); cons.append((a+'-e',e+'.empty()',h+' empty'))
I={
'm1':{"coding":[{"code":"active"}]},
'm2':{"coding":[{"system":"http://hl7.org/fhir/ValueSet/allergyintolerance-clinical","code":"active"}]},
'm3':{"coding":[{"code":"bogus"}]},
'i01-right':{"coding":[{"system":SYS,"code":"active"}]},
'i02-nosystem':{"coding":[{"code":"active"}]},
'i03-wrongsystem':{"coding":[{"system":"http://example.org/other","code":"active"}]},
'i04-wrongcode':{"coding":[{"system":SYS,"code":"bogus"}]},
'i05-second-matches':{"coding":[{"system":"http://example.org/other","code":"x"},{"system":SYS,"code":"active"}]},
'i06-none-match':{"coding":[{"system":"http://example.org/other","code":"x"},{"system":SYS,"code":"bogus"}]},
'i07-system-nocode':{"coding":[{"system":SYS}]},
'i08-text-only':{"text":"active"},
'i09-version':{"coding":[{"system":SYS,"version":"1.0.0","code":"active"}]},
'i10-system-ext':{"coding":[{"_system":{"extension":[{"url":"http://hl7.org/fhir/StructureDefinition/data-absent-reason","valueCode":"unknown"}]},"code":"active"}]},
'i11-second-no-system-matches':{"coding":[{"system":SYS,"code":"bogus"},{"code":"active"}]},
'i12-resolved-inactive':{"coding":[{"system":SYS,"code":"inactive"}]},
'f1-code-display':{"coding":[{"code":"active","display":"Active"}]},
'f2-code-version':{"coding":[{"version":"1.0.1","code":"active"}]},
}
for k,v in vers.items():
    d=f'{E}/{k}'
    os.makedirs(d+'/inst',exist_ok=True); os.makedirs(d+'/ig',exist_ok=True)
    for n,cc in I.items():
        json.dump({"resourceType":"Observation","id":n[:3].rstrip('-'),"meta":{"profile":[P]},"status":"final","code":cc,"subject":{"display":"x"}},open(f'{d}/inst/{n}.json','w'),indent=1)
    sd={"resourceType":"StructureDefinition","id":"obs-memberof1e","url":P,"name":"obsmemberof1e","status":"draft","fhirVersion":v,"kind":"resource","abstract":False,"type":"Observation","baseDefinition":"http://hl7.org/fhir/StructureDefinition/Observation","derivation":"constraint",
    "differential":{"element":[{"id":"Observation.code","path":"Observation.code","constraint":[{"key":a,"severity":"error","human":h,"expression":e} for a,e,h in cons]}]}}
    json.dump(sd,open(f'{d}/ig/StructureDefinition-obs-memberof1e.json','w'),indent=1)
    for x in VSD: json.dump(x,open(f'{d}/ig/ValueSet-{x["id"]}.json','w'),indent=1)
    pj=json.dumps({"name":"example.probememberof1e","version":"0.1.0","fhirVersions":[v]})
    with tarfile.open(f'{d}/probe.tgz','w:gz') as t:
        for name,data in [('package/package.json',pj.encode()),('package/StructureDefinition-obs-memberof1e.json',json.dumps(sd).encode())]+[(f'package/ValueSet-{x["id"]}.json',json.dumps(x).encode()) for x in VSD]:
            ti=tarfile.TarInfo(name);ti.size=len(data);t.addfile(ti,io.BytesIO(data))
