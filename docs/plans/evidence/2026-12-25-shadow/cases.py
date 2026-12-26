import json, os, sys
S = sys.argv[1]
DAR = {"url":"http://hl7.org/fhir/StructureDefinition/data-absent-reason","valueCode":"unknown"}
X = {"url":"http://example.org/x","valueString":"A"}
def sh(*e): return {"extension": list(e)}
C = {
 "res-root":        {"resourceType":"Patient","id":"p1","_id":sh(DAR),"active":True},
 "res-root-noval":  {"resourceType":"Patient","_id":sh(DAR),"active":True},
 "res-root-empty":  {"resourceType":"Patient","id":"p1","_id":{},"active":True},
 "res-root-array":  {"resourceType":"Patient","id":"p1","_id":[sh(DAR)],"active":True},
 "res-root-unk":    {"resourceType":"Patient","id":"p1","_id":{"zz":1},"active":True},
 "res-root-idonly": {"resourceType":"Patient","id":"p1","_id":{"id":"i1"},"active":True},
 "res-root-unkext": {"resourceType":"Patient","id":"p1","_id":sh(X),"active":True},
 "res-contained":   {"resourceType":"Patient","contained":[{"resourceType":"Basic","id":"b1","_id":sh(DAR),"code":{"text":"t"}}],"link":[{"other":{"reference":"#b1"},"type":"seealso"}]},
 "res-bundle":      {"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"urn:uuid:9b1e3f4a-0000-4000-8000-000000000001","resource":{"resourceType":"Patient","id":"p1","_id":sh(DAR)}}]},
 "bb-id":           {"resourceType":"Patient","contact":[{"id":"c1","_id":sh(DAR),"gender":"male"}]},
 "dt-id":           {"resourceType":"Patient","name":[{"id":"n1","_id":sh(DAR),"family":"F"}]},
 "dt-id-noval":     {"resourceType":"Patient","name":[{"_id":sh(DAR),"family":"F"}]},
 "ext-url":         {"resourceType":"Patient","extension":[{"url":"http://hl7.org/fhir/StructureDefinition/patient-birthPlace","_url":sh(DAR),"valueAddress":{"city":"X"}}]},
 "ext-id":          {"resourceType":"Patient","extension":[{"id":"e1","_id":sh(DAR),"url":"http://hl7.org/fhir/StructureDefinition/patient-birthPlace","valueAddress":{"city":"X"}}]},
 "ctl-active":      {"resourceType":"Patient","active":True,"_active":sh(DAR)},
 "ctl-root":        {"resourceType":"Patient","id":"p1","active":True},
}
cases=[]
for v in ("4.0.1","4.3.0","5.0.0"):
    os.makedirs(f"{S}/in/{v}", exist_ok=True)
    for n, j in C.items():
        cases.append({"ver":v,"path":"shadow","variant":n,"json":json.dumps(j)})
        open(f"{S}/in/{v}/{n}.json","w").write(json.dumps(j))
json.dump(cases, open(f"{S}/cases.json","w")); print(len(cases))
