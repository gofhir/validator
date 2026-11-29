import json, os, sys, tarfile, io
out = sys.argv[1]; U = "urn:uuid:11111111-1111-4111-8111-11111111111"
P = "http://example.org/fhir/StructureDefinition/ir2-pat"
BROKEN = {"resourceType": 5, "id": "c1"}
ORG = {"resourceType": "Organization", "id": "c1", "name": "O"}
def pat(**k):
    return dict({"resourceType": "Patient", "id": "p1", "meta": {"profile": [P]}, "name": [{"family": "X"}]}, **k)
def bun(target, **k):
    e = [{"fullUrl": U + "1", "resource": pat(**k)}]
    if target is not None:
        e.insert(0, {"fullUrl": U + "0", **({"resource": target} if target != "none" else {})})
    return {"resourceType": "Bundle", "id": "b1", "type": "collection", "entry": e}
R = {"reference": U + "0"}
C = {
 "q-ok": bun(ORG, managingOrganization=R),
 "q-num": bun(BROKEN, managingOrganization=R),
 "q-none": bun("none", managingOrganization=R),
 "q-type-num": bun(BROKEN, managingOrganization=dict(R, type="Organization")),
 "q-gp-num": bun(BROKEN, generalPractitioner=[R]),
 "q-gp-ok": bun(ORG, generalPractitioner=[R]),
}
for v in ("4.0.1", "4.3.0", "5.0.0"):
    d = os.path.join(out, v, "cases"); os.makedirs(d, exist_ok=True)
    for n, c in C.items(): json.dump(c, open(os.path.join(d, n + ".json"), "w"), indent=1)
    core = {"4.0.1": "hl7.fhir.r4.core", "4.3.0": "hl7.fhir.r4b.core", "5.0.0": "hl7.fhir.r5.core"}[v]
    sd = {"resourceType": "StructureDefinition", "id": "ir2-pat", "url": P, "name": "Ir2Pat", "status": "active",
          "kind": "resource", "abstract": False, "type": "Patient", "fhirVersion": v, "derivation": "constraint",
          "baseDefinition": "http://hl7.org/fhir/StructureDefinition/Patient",
          "differential": {"element": [
            {"id": "Patient", "path": "Patient", "constraint": [
              {"key": "irb-1", "severity": "error", "human": "managingOrganization resolves", "expression": "managingOrganization.exists() implies managingOrganization.resolve().exists()"},
              {"key": "irb-2", "severity": "error", "human": "managingOrganization resolves to an Organization", "expression": "managingOrganization.resolve().all($this is Organization)"}]},
            {"id": "Patient.managingOrganization", "path": "Patient.managingOrganization",
             "type": [{"code": "Reference", "targetProfile": ["http://hl7.org/fhir/StructureDefinition/Organization"], "aggregation": ["bundled"]}]}]}}
    files = {"package/package.json": {"name": "example.ir2", "version": "0.1.0", "fhirVersions": [v], "dependencies": {core: v}},
             "package/StructureDefinition-ir2-pat.json": sd}
    with tarfile.open(os.path.join(out, v, "ir.tgz"), "w:gz") as t:
        for n, c in files.items():
            b = json.dumps(c, indent=1).encode(); ti = tarfile.TarInfo(n); ti.size = len(b); t.addfile(ti, io.BytesIO(b))
print(len(C))
