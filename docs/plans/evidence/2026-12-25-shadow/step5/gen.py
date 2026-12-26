import json, os, sys
S = sys.argv[1]
DAR = {"url":"http://hl7.org/fhir/StructureDefinition/data-absent-reason","valueCode":"unknown"}
CTX = "https://example.org/fhir/StructureDefinition/ctx-id"
QP = "https://example.org/fhir/StructureDefinition/obs-qonly"
def sh(*e): return {"extension": list(e)}
C = {
 "shadow-in-shadow": {"resourceType":"Patient","active":True,"_active":{"id":"a1","_id":sh(DAR)}},
 "parameters-resource-empty": {"resourceType":"Parameters","parameter":[{"name":"p","resource":{"resourceType":"Patient","id":"p1","_id":{}}}]},
 "parameters-resource-ok": {"resourceType":"Parameters","parameter":[{"name":"p","resource":{"resourceType":"Patient","id":"p1","_id":sh(DAR)}}]},
 "obs-valueString-shadow": {"resourceType":"Observation","status":"final","code":{"text":"x"},"valueString":"a","_valueString":sh(DAR)},
 "obs-valueQuantity-shadow": {"resourceType":"Observation","status":"final","code":{"text":"x"},"valueQuantity":{"value":1},"_valueQuantity":{"id":"x"}},
 "ctxid-contact": {"resourceType":"Patient","contact":[{"id":"c1","_id":sh({"url":CTX,"valueString":"v"}),"name":{"text":"x"}}]},
 "ctxid-name": {"resourceType":"Patient","name":[{"id":"n1","_id":sh({"url":CTX,"valueString":"v"}),"family":"F"}]},
 "obs-q-profile-valueString": {"resourceType":"Observation","meta":{"profile":[QP]},"status":"final","code":{"text":"x"},"valueString":"a","_valueString":sh(DAR)},
 "obs-q-profile-control": {"resourceType":"Observation","meta":{"profile":[QP]},"status":"final","code":{"text":"x"},"valueString":"a"},
}
for v in ("4.0.1","4.3.0","5.0.0"):
    d=f"{S}/hl7in/{v}"; os.makedirs(d, exist_ok=True)
    for n,j in C.items(): json.dump(j, open(f"{d}/{n}.json","w"))
    ext = {"resourceType":"StructureDefinition","url":CTX,"name":"CtxId","status":"active","fhirVersion":v,"kind":"complex-type","abstract":False,"type":"Extension",
      "baseDefinition":"http://hl7.org/fhir/StructureDefinition/Extension","derivation":"constraint",
      "context":[{"type":"element","expression":"id"}],
      "differential":{"element":[{"id":"Extension","path":"Extension"},{"id":"Extension.url","path":"Extension.url","fixedUri":CTX}]}}
    qp = {"resourceType":"StructureDefinition","url":QP,"name":"ObsQOnly","status":"active","fhirVersion":v,"kind":"resource","abstract":False,"type":"Observation",
      "baseDefinition":"http://hl7.org/fhir/StructureDefinition/Observation","derivation":"constraint",
      "differential":{"element":[{"id":"Observation","path":"Observation"},{"id":"Observation.value[x]","path":"Observation.value[x]","type":[{"code":"Quantity"}]}]}}
    json.dump(ext, open(f"{S}/hl7in/ig-ctx-{v}.json","w")); json.dump(qp, open(f"{S}/hl7in/ig-qp-{v}.json","w"))
