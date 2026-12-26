import json,os,sys
E=sys.argv[1]
RM='http://example.org/fhir/CodeSystem/cs-rm'
UR='http://example.org/fhir/CodeSystem/cs-uri'
U1='http://example.org/ed/1/version/20240101'
U2='http://example.org/ed/1/version/20250101'
vers={'r4':'4.0.1','r4b':'4.3.0','r5':'5.0.0'}
def inc(s,v=None,codes=None):
    i={'system':s}
    if v: i['version']=v
    if codes: i['concept']=[{'code':c} for c in codes]
    return i
# name -> (compose extras, includes, system)
VS={
'rm-whole-nover':({},[inc(RM)],RM),
'rm-enum-nover':({},[inc(RM,None,['d'])],RM),
'rm-locked':({'lockedDate':'2020-01-01'},[inc(RM)],RM),
'uri-ed':({},[inc(UR,'http://example.org/ed/1',['a'])],UR),
'uri-exact':({},[inc(UR,U1,['a'])],UR),
}
COD={'rm-whole-nover':'A','rm-enum-nover':'A','rm-locked':'A','uri-ed':'B','uri-exact':'B'}
CA={'d-v1':('1','d'),'d-v2':('2','d'),'d-nover':(None,'d'),'a-v1':('1','a'),'a-v2':('2','a')}
CB={'a-20240101':(U1,'a'),'a-20250101':(U2,'a'),'a-nover':(None,'a')}
def vsurl(n): return f'http://example.org/fhir/ValueSet/vs-{n}'
def purl(n): return f'http://example.org/fhir/StructureDefinition/obs-{n}'
def cs(id_,url,ver,codes,date=None):
    o={"resourceType":"CodeSystem","id":id_,"url":url,"version":ver,"name":id_.replace('-','_'),"status":"active","content":"complete","caseSensitive":True,"concept":[{"code":c} for c in codes]}
    if date: o['date']=date
    return o
for k,fv in vers.items():
    d=f'{E}/{k}'; os.makedirs(d+'/inst',exist_ok=True); os.makedirs(d+'/ig',exist_ok=True)
    def w(p,o): json.dump(o,open(p,'w'),indent=1)
    w(d+'/ig/CodeSystem-cs-rm-1.json',cs('cs-rm-1',RM,'1',['a','b','d'],'2019-01-01'))
    w(d+'/ig/CodeSystem-cs-rm-2.json',cs('cs-rm-2',RM,'2',['a','b'],'2021-01-01'))
    w(d+'/ig/CodeSystem-cs-uri-1.json',cs('cs-uri-1',UR,U1,['a','b']))
    w(d+'/ig/CodeSystem-cs-uri-2.json',cs('cs-uri-2',UR,U2,['a','b','c']))
    for n,(extra,i,sysu) in VS.items():
        comp=dict(extra); comp['include']=i
        u=vsurl(n)
        w(f'{d}/ig/ValueSet-vs-{n}.json',{"resourceType":"ValueSet","id":"vs-"+n,"url":u,"name":"Vs"+n.replace('-',''),"status":"active","compose":comp})
        cons=[('mot',f"coding.first().memberOf('{u}') = true",'memberOf true'),('mof',f"coding.first().memberOf('{u}') = false",'memberOf false'),('moe',f"coding.first().memberOf('{u}').empty()",'memberOf empty')]
        sd={"resourceType":"StructureDefinition","id":"obs-"+n,"url":purl(n),"name":"Obs"+n.replace('-',''),"status":"draft","fhirVersion":fv,"kind":"resource","abstract":False,"type":"Observation","baseDefinition":"http://hl7.org/fhir/StructureDefinition/Observation","derivation":"constraint",
         "differential":{"element":[{"id":"Observation.code","path":"Observation.code","constraint":[{"key":a,"severity":"error","human":h,"expression":x} for a,x,h in cons],"binding":{"strength":"required","valueSet":u}}]}}
        w(f'{d}/ig/StructureDefinition-obs-{n}.json',sd)
        for cn,(cv,cc) in (CA if COD[n]=='A' else CB).items():
            c={'system':sysu,'code':cc}
            if cv: c['version']=cv
            w(f'{d}/inst/{n}__{cn}.json',{"resourceType":"Observation","id":f"{n}--{cn}","meta":{"profile":[purl(n)]},"status":"final","code":{"coding":[c]},"subject":{"display":"x"}})
