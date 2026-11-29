import json, os, sys, tarfile, io
out = sys.argv[1]; U = "urn:uuid:11111111-1111-4111-8111-11111111111"
B = "http://example.org/fhir/StructureDefinition/"
BROKEN = {"resourceType": 5, "id": "c1"}
ORG = {"resourceType": "Organization", "id": "c1", "name": "O"}
def pat(prof=True, **k):
    p = {"resourceType": "Patient", "id": "p1", "name": [{"family": "X"}]}
    if prof: p["meta"] = {"profile": [B + "ir3-pat"]}
    return dict(p, **k)
R = lambda n="0": {"reference": U + n}
def coll(*e): return {"resourceType": "Bundle", "id": "b1", "type": "collection", "entry": list(e)}
def ent(u, r=None, **k):
    e = {"fullUrl": U + u} if u is not None else {}
    if r is not None: e["resource"] = r
    e.update(k); return e
C = {
 # semántica de resolve() (irb-1..irb-5 del perfil ir3-pat)
 "r-num": coll(ent("0", BROKEN), ent("1", pat(managingOrganization=R()))),
 "r-ok": coll(ent("0", ORG), ent("1", pat(managingOrganization=R()))),
 "r-none": coll(ent("0"), ent("1", pat(managingOrganization=R()))),
 # fullUrl duplicado
 "dup-broken-valid": coll(ent("0", BROKEN), ent("0", ORG), ent("1", pat(managingOrganization=R()))),
 "dup-valid-broken": coll(ent("0", ORG), ent("0", BROKEN), ent("1", pat(managingOrganization=R()))),
 "dup-broken-broken": coll(ent("0", BROKEN), ent("0", {"id": "c2"}), ent("1", pat(managingOrganization=R()))),
 "ver-broken": coll(ent("0", BROKEN), ent("1", pat(managingOrganization={"reference": U + "0/_history/1"}))),
 # anidado: destino roto en el Bundle interno, válido en el externo
 "nest-inner-broken": coll(ent("0", ORG), ent("2", {"resourceType": "Bundle", "id": "b2", "type": "collection",
        "entry": [ent("0", BROKEN), ent("1", pat(managingOrganization=R()))]})),
 # transacciones
 "tx-post": {"resourceType": "Bundle", "id": "b1", "type": "transaction", "entry": [
        ent("0", BROKEN, request={"method": "POST", "url": "Organization"}),
        ent("1", pat(managingOrganization=R()), request={"method": "POST", "url": "Patient"})]},
 "tx-put-rel": {"resourceType": "Bundle", "id": "b1", "type": "transaction", "entry": [
        {"fullUrl": "http://example.org/fhir/Organization/c1", "resource": BROKEN, "request": {"method": "PUT", "url": "Organization/c1"}},
        {"fullUrl": "http://example.org/fhir/Patient/p1", "resource": pat(managingOrganization={"reference": "Organization/c1"}), "request": {"method": "PUT", "url": "Patient/p1"}}]},
 "tx-nofullurl": {"resourceType": "Bundle", "id": "b1", "type": "transaction", "entry": [
        {"resource": BROKEN, "request": {"method": "POST", "url": "Organization"}},
        ent("1", pat(managingOrganization=R()), request={"method": "POST", "url": "Patient"})]},
 # origen dentro de Parameters y de un contenido
 "from-params": coll(ent("0", BROKEN), ent("1", {"resourceType": "Parameters", "id": "pp",
        "parameter": [{"name": "p", "resource": pat(prof=False, managingOrganization=R())}]})),
 "from-contained": coll(ent("0", BROKEN), ent("1", pat(prof=False,
        contained=[{"resourceType": "PractitionerRole", "id": "pr", "organization": R()}],
        generalPractitioner=[{"reference": "#pr"}]))),
 # perfil derivado de Resource como targetProfile (ir3-list: item -> ir3-res; ir3-list-core: item -> Resource)
 "res-profile-broken": coll(ent("0", BROKEN), ent("1", {"resourceType": "List", "id": "l1", "meta": {"profile": [B + "ir3-list"]},
        "status": "current", "mode": "working", "entry": [{"item": R()}]})),
 "res-profile-valid": coll(ent("0", ORG), ent("1", {"resourceType": "List", "id": "l1", "meta": {"profile": [B + "ir3-list"]},
        "status": "current", "mode": "working", "entry": [{"item": R()}]})),
 "res-core-broken": coll(ent("0", BROKEN), ent("1", {"resourceType": "List", "id": "l1", "meta": {"profile": [B + "ir3-list-core"]},
        "status": "current", "mode": "working", "entry": [{"item": R()}]})),
 # singleton de un elemento que se repite: contained escrito como objeto
 "single-contained": pat(prof=False, contained={"resourceType": 5, "id": "c1"}),
 "single-contained-ok": pat(prof=False, contained={"resourceType": "Organization", "id": "c1"}, managingOrganization={"reference": "#c1"}),
}
def sd(id, typ, base, elems):
    return {"resourceType": "StructureDefinition", "id": id, "url": B + id, "name": id.replace("-", "").title(), "status": "active",
            "kind": "resource", "abstract": typ == "Resource", "type": typ, "derivation": "constraint", "baseDefinition": base,
            "differential": {"element": elems}}
for v in ("4.0.1", "4.3.0", "5.0.0"):
    d = os.path.join(out, v, "cases"); os.makedirs(d, exist_ok=True)
    for n, c in C.items(): json.dump(c, open(os.path.join(d, n + ".json"), "w"), indent=1)
    core = {"4.0.1": "hl7.fhir.r4.core", "4.3.0": "hl7.fhir.r4b.core", "5.0.0": "hl7.fhir.r5.core"}[v]
    cons = [("irb-1", "managingOrganization.exists() implies managingOrganization.resolve().exists()"),
            ("irb-2", "managingOrganization.resolve().all($this is Organization)"),
            ("irb-3", "managingOrganization.resolve().count() = 0"),
            ("irb-4", "managingOrganization.resolve().empty()"),
            ("irb-5", "managingOrganization.resolve().all(false)")]
    defs = [sd("ir3-pat", "Patient", "http://hl7.org/fhir/StructureDefinition/Patient",
               [{"id": "Patient", "path": "Patient", "constraint": [{"key": k, "severity": "error", "human": k, "expression": e} for k, e in cons]}]),
            sd("ir3-res", "Resource", "http://hl7.org/fhir/StructureDefinition/Resource",
               [{"id": "Resource", "path": "Resource"}, {"id": "Resource.meta", "path": "Resource.meta", "min": 1}]),
            sd("ir3-list", "List", "http://hl7.org/fhir/StructureDefinition/List",
               [{"id": "List", "path": "List"}, {"id": "List.entry.item", "path": "List.entry.item", "type": [{"code": "Reference", "targetProfile": [B + "ir3-res"]}]}]),
            sd("ir3-list-core", "List", "http://hl7.org/fhir/StructureDefinition/List",
               [{"id": "List", "path": "List"}, {"id": "List.entry.item", "path": "List.entry.item", "type": [{"code": "Reference", "targetProfile": ["http://hl7.org/fhir/StructureDefinition/Resource"]}]}])]
    files = {"package/package.json": {"name": "example.ir3", "version": "0.1.0", "fhirVersions": [v], "dependencies": {core: v}}}
    for x in defs:
        x["fhirVersion"] = v; files["package/StructureDefinition-%s.json" % x["id"]] = x
    with tarfile.open(os.path.join(out, v, "ir.tgz"), "w:gz") as t:
        for n, c in files.items():
            b = json.dumps(c, indent=1).encode(); ti = tarfile.TarInfo(n); ti.size = len(b); t.addfile(ti, io.BytesIO(b))
print(len(C))
