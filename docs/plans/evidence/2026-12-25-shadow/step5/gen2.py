import json, os, sys
S = sys.argv[1]
EX = "https://example.org/fhir/StructureDefinition/"
DAR = {"url":"http://hl7.org/fhir/StructureDefinition/data-absent-reason","valueCode":"unknown"}
BAD = {"url":EX+"bad-ext","valueString":"v"}
def sh(*e): return {"extension": list(e)}
def prof(n): return {"profile":[EX+n]}
C = {
 "inv-name-with": {"resourceType":"Patient","meta":prof("name-id-ext"),"name":[{"id":"n1","_id":sh(DAR),"family":"F"}]},
 "inv-name-without": {"resourceType":"Patient","meta":prof("name-id-ext"),"name":[{"id":"n1","family":"F"}]},
 "inv-res-with": {"resourceType":"Patient","meta":prof("patient-id-ext"),"id":"p1","_id":sh(DAR)},
 "inv-res-without": {"resourceType":"Patient","meta":prof("patient-id-ext"),"id":"p1"},
 "bad-control": {"resourceType":"Patient","active":True,"_active":sh(BAD)},
 "bad-resid": {"resourceType":"Patient","id":"p1","_id":sh(BAD)},
 "bad-elemid": {"resourceType":"Patient","name":[{"id":"n1","_id":sh(BAD),"family":"F"}]},
 "bad-url": {"resourceType":"Patient","extension":[{"url":"http://hl7.org/fhir/StructureDefinition/patient-birthPlace","_url":sh(BAD),"valueAddress":{"city":"X"}}]},
 "bare-ids": {"resourceType":"Patient","meta":prof("patient-bare-ids"),"id":"p1","_id":sh(DAR),"name":[{"id":"n1","_id":sh(DAR),"family":"F"}],"contact":[{"id":"c1","_id":sh(DAR),"name":{"text":"x"}}]},
 "nested-ext": {"resourceType":"Patient","extension":[{"url":EX+"nested-ext","extension":[{"url":"inner","_url":sh(DAR),"valueString":"x"}]}]},
}
for v in ("4.0.1","4.3.0","5.0.0"):
    d=f"{S}/hl7in2/{v}"; os.makedirs(d, exist_ok=True)
    for n,j in C.items(): json.dump(j, open(f"{d}/{n}.json","w"))
