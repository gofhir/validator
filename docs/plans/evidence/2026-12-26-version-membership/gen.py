import json,os,sys
E=sys.argv[1]
CS='http://example.org/fhir/CodeSystem/cs-ver'
vers={'r4':'4.0.1','r4b':'4.3.0','r5':'5.0.0'}
def inc(v=None,codes=None):
    i={'system':CS}
    if v: i['version']=v
    if codes: i['concept']=[{'code':c} for c in codes]
    return i
VS={
'pin1':([inc('1',['a'])],[]),
'pin2c':([inc('2',['c'])],[]),
'nover':([inc(None,['a'])],[]),
'star':([inc('*',['a'])],[]),
'star-excl1':([inc('*',['a'])],[inc('1',['a'])]),
'whole1':([inc('1')],[]),
'whole-nover':([inc(None)],[]),
'excl-nover':([inc('*',['a'])],[inc(None,['a'])]),
'two-ed':([inc('1',['a']),inc('2',['c'])],[]),
}
COD={'v1a':('1','a'),'v2a':('2','a'),'v1c':('1','c'),'v2c':('2','c'),'v3a':('3','a'),'a-nover':(None,'a'),'c-nover':(None,'c')}
ONLY1={'pin1','nover','star','whole-nover','star-excl1'}
ONLYC={'v1a','v2a','a-nover'}
def vsurl(n): return f'http://example.org/fhir/ValueSet/vs-{n}'
def purl(n): return f'http://example.org/fhir/StructureDefinition/obs-{n}'
for k,fv in vers.items():
  for ig in ['both','only-v1']:
    d=f'{E}/{k}/{ig}'; os.makedirs(d+'/inst',exist_ok=True); os.makedirs(d+'/ig',exist_ok=True)
    def w(p,o): json.dump(o,open(p,'w'),indent=1)
    cs=lambda ver,codes:{"resourceType":"CodeSystem","id":f"cs-ver-{ver}","url":CS,"version":ver,"name":"CsVer"+ver,"status":"active","content":"complete","caseSensitive":True,"concept":[{"code":c} for c in codes]}
    w(d+'/ig/CodeSystem-cs-ver-1.json',cs('1',['a','b']))
    if ig=='both': w(d+'/ig/CodeSystem-cs-ver-2.json',cs('2',['a','b','c']))
    for n,(i,e) in VS.items():
        comp={'include':i}
        if e: comp['exclude']=e
        w(f'{d}/ig/ValueSet-vs-{n}.json',{"resourceType":"ValueSet","id":"vs-"+n,"url":vsurl(n),"name":"Vs"+n.replace('-',''),"status":"active","compose":comp})
        u=vsurl(n)
        cons=[('mot',f"coding.first().memberOf('{u}') = true",'memberOf true'),('mof',f"coding.first().memberOf('{u}') = false",'memberOf false'),('moe',f"coding.first().memberOf('{u}').empty()",'memberOf empty')]
        sd={"resourceType":"StructureDefinition","id":"obs-"+n,"url":purl(n),"name":"Obs"+n.replace('-',''),"status":"draft","fhirVersion":fv,"kind":"resource","abstract":False,"type":"Observation","baseDefinition":"http://hl7.org/fhir/StructureDefinition/Observation","derivation":"constraint",
         "differential":{"element":[{"id":"Observation.code","path":"Observation.code","constraint":[{"key":a,"severity":"error","human":h,"expression":x} for a,x,h in cons],"binding":{"strength":"required","valueSet":u}}]}}
        w(f'{d}/ig/StructureDefinition-obs-{n}.json',sd)
        if ig=='only-v1' and n not in ONLY1: continue
        for cn,(cv,cc) in COD.items():
            if ig=='only-v1' and cn not in ONLYC: continue
            c={'system':CS,'code':cc}
            if cv: c['version']=cv
            w(f'{d}/inst/{n}__{cn}.json',{"resourceType":"Observation","id":f"{n}--{cn}","meta":{"profile":[purl(n)]},"status":"final","code":{"coding":[c]},"subject":{"display":"x"}})
