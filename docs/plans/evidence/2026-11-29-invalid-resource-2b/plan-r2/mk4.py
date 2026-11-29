import json, os, sys, tarfile, io
out = sys.argv[1]; U = "urn:uuid:11111111-1111-4111-8111-11111111111"
B = "http://example.org/fhir/StructureDefinition/"
BROKEN = {"resourceType": 5, "id": "c1"}
ORG = {"resourceType": "Organization", "id": "c1", "name": "O"}
def coll(*e): return {"resourceType": "Bundle", "id": "b1", "type": "collection", "entry": list(e)}
def ent(u, r=None):
    e = {"fullUrl": U + u}
    if r is not None: e["resource"] = r
    return e
def lst(prof): return {"resourceType": "List", "id": "l1", "meta": {"profile": [B + prof]}, "status": "current", "mode": "working", "entry": [{"item": {"reference": U + "0"}}]}
pat = {"resourceType": "Patient", "id": "p1", "name": [{"family": "X"}], "managingOrganization": {"reference": U + "0"}}
C = {
 "e-empty": coll(ent("0", {}), ent("1", pat)),
 "e-empty-any": coll(ent("0", {}), ent("1", lst("ir4-list-true"))),
 "inv-id-broken": coll(ent("0", BROKEN), ent("1", lst("ir4-list-id"))),
 "inv-id-valid": coll(ent("0", ORG), ent("1", lst("ir4-list-id"))),
 "inv-true-broken": coll(ent("0", BROKEN), ent("1", lst("ir4-list-true"))),
 "inv-false-broken": coll(ent("0", BROKEN), ent("1", lst("ir4-list-false"))),
 "inv-false-valid": coll(ent("0", ORG), ent("1", lst("ir4-list-false"))),
}
def sd(id, typ, base, elems):
    return {"resourceType": "StructureDefinition", "id": id, "url": B + id, "name": id.replace("-", "").title(), "status": "active",
            "kind": "resource", "abstract": typ == "Resource", "type": typ, "derivation": "constraint", "baseDefinition": base,
            "differential": {"element": elems}}
for v in ("4.0.1", "4.3.0", "5.0.0"):
    d = os.path.join(out, v, "cases"); os.makedirs(d, exist_ok=True)
    for n, c in C.items(): json.dump(c, open(os.path.join(d, n + ".json"), "w"), indent=1)
    core = {"4.0.1": "hl7.fhir.r4.core", "4.3.0": "hl7.fhir.r4b.core", "5.0.0": "hl7.fhir.r5.core"}[v]
    defs = []
    for k, expr in (("id", "id.exists()"), ("true", "true"), ("false", "false")):
        defs.append(sd("ir4-res-" + k, "Resource", "http://hl7.org/fhir/StructureDefinition/Resource",
            [{"id": "Resource", "path": "Resource", "constraint": [{"key": "irr-" + k, "severity": "error", "human": "irr-" + k, "expression": expr}]}]))
        defs.append(sd("ir4-list-" + k, "List", "http://hl7.org/fhir/StructureDefinition/List",
            [{"id": "List", "path": "List"}, {"id": "List.entry.item", "path": "List.entry.item", "type": [{"code": "Reference", "targetProfile": [B + "ir4-res-" + k]}]}]))
    files = {"package/package.json": {"name": "example.ir4", "version": "0.1.0", "fhirVersions": [v], "dependencies": {core: v}}}
    for x in defs:
        x["fhirVersion"] = v; files["package/StructureDefinition-%s.json" % x["id"]] = x
    with tarfile.open(os.path.join(out, v, "ir.tgz"), "w:gz") as t:
        for n, c in files.items():
            b = json.dumps(c, indent=1).encode(); ti = tarfile.TarInfo(n); ti.size = len(b); t.addfile(ti, io.BytesIO(b))
print(len(C))
