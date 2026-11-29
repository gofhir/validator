"""Genera los casos del incremento 2b (plan docs/plans/2026-11-29-invalid-resource-2b.md §4) y los perfiles.
Uso: mk_cases.py <testdata-dir> <hl7-work-dir>. Los casos son los mismos en R4, R4B y R5; los perfiles van sin
fhirVersion a testdata (crValidator) y empaquetados por versión para HL7."""
import json, os, sys, tarfile, io, copy
td, work = sys.argv[1], sys.argv[2]
U = "urn:uuid:11111111-1111-4111-8111-11111111111"
B = "http://example.org/fhir/StructureDefinition/"
REST = "http://example.org/fhir/"
FORMS = {"missing": None, "num": 5, "obj": {"a": 1}, "empty": "", "unknown": "Foo", "emptyobj": "{}"}
def broken(kind):
    if kind == "emptyobj": return {}
    r = {} if kind == "missing" else {"resourceType": FORMS[kind]}
    r["id"] = "c1"; return r
ORG = {"resourceType": "Organization", "id": "c1", "name": "O"}
def pat(prof=None, **k):
    p = {"resourceType": "Patient", "id": "p1", "name": [{"family": "X"}]}
    if prof: p["meta"] = {"profile": [B + prof]}
    p.update(k); return p
def lst(prof=None):
    l = {"resourceType": "List", "id": "l1", "status": "current", "mode": "working", "entry": [{"item": {"reference": U + "0"}}]}
    if prof: l["meta"] = {"profile": [B + prof]}
    return l
R = {"reference": U + "0"}
def coll(*e, typ="collection"): return {"resourceType": "Bundle", "id": "b1", "type": typ, "entry": list(e)}
def ent(u, r="none", **k):
    e = {} if u is None else {"fullUrl": (U + u) if not u.startswith("http") else u}
    if not (isinstance(r, str) and r == "none"): e["resource"] = copy.deepcopy(r)
    e.update(k); return e
C = {}
for f in FORMS:
    C[f"f-urn-{f}"] = coll(ent("0", broken(f)), ent("1", pat(managingOrganization=R)))
    C[f"f-rel-{f}"] = coll(ent(REST + "Organization/c1", broken(f)), ent(REST + "Patient/p1", pat(managingOrganization={"reference": "Organization/c1"})))
    C[f"f-any-{f}"] = coll(ent("0", broken(f)), ent("1", lst()))
    C[f"f-prof-{f}"] = coll(ent("0", broken(f)), ent("1", pat("ir2b-pat", managingOrganization=R)))
NUM = broken("num")
C.update({
 "c-ok": coll(ent("0", ORG), ent("1", pat("ir2b-pat", managingOrganization=R))),
 "c-none": coll(ent("0"), ent("1", pat("ir2b-pat", managingOrganization=R))),
 "c-none-plain": coll(ent("0"), ent("1", pat(managingOrganization=R))),
 "gp-num": coll(ent("0", NUM), ent("1", pat(generalPractitioner=[R]))),
 "type-num": coll(ent("0", NUM), ent("1", pat(managingOrganization=dict(R, type="Organization")))),
 "dup-broken-valid": coll(ent("0", NUM), ent("0", ORG), ent("1", pat("ir2b-pat", managingOrganization=R))),
 "dup-valid-broken": coll(ent("0", ORG), ent("0", NUM), ent("1", pat("ir2b-pat", managingOrganization=R))),
 "dup-broken-broken": coll(ent("0", NUM), ent("0", {"id": "c2"}), ent("1", pat("ir2b-pat", managingOrganization=R))),
 "dup-valid-valid": coll(ent("0", ORG), ent("0", dict(ORG, id="c2")), ent("1", pat("ir2b-pat", managingOrganization=R))),
 "ver-broken": coll(ent("0", NUM), ent("1", pat(managingOrganization={"reference": U + "0/_history/1"}))),
 "nest-inner-broken": coll(ent("0", ORG), ent("2", {"resourceType": "Bundle", "id": "b2", "type": "collection",
        "entry": [ent("0", NUM), ent("1", pat("ir2b-pat", managingOrganization=R))]})),
 "nest-in-params": {"resourceType": "Parameters", "id": "pp", "parameter": [{"name": "b", "resource": coll(ent("0", NUM), ent("1", pat(managingOrganization=R)))}]},
 "tx-post": coll(ent("0", NUM, request={"method": "POST", "url": "Organization"}),
        ent("1", pat("ir2b-pat", managingOrganization=R), request={"method": "POST", "url": "Patient"}), typ="transaction"),
 "batch-post": coll(ent("0", NUM, request={"method": "POST", "url": "Organization"}),
        ent("1", pat(managingOrganization=R), request={"method": "POST", "url": "Patient"}), typ="batch"),
 "tx-put-rel": coll(ent(REST + "Organization/c1", NUM, request={"method": "PUT", "url": "Organization/c1"}),
        ent(REST + "Patient/p1", pat(managingOrganization={"reference": "Organization/c1"}), request={"method": "PUT", "url": "Patient/p1"}), typ="transaction"),
 "tx-nofullurl": coll(ent(None, NUM, request={"method": "POST", "url": "Organization"}),
        ent("1", pat(managingOrganization=R), request={"method": "POST", "url": "Patient"}), typ="transaction"),
 "from-params": coll(ent("0", NUM), ent("1", {"resourceType": "Parameters", "id": "pp", "parameter": [{"name": "p", "resource": pat(managingOrganization=R)}]})),
 "from-contained": coll(ent("0", NUM), ent("1", pat(contained=[{"resourceType": "PractitionerRole", "id": "pr", "organization": R}],
        generalPractitioner=[{"reference": "#pr"}]))),
 "res-meta-broken": coll(ent("0", NUM), ent("1", lst("ir2b-list-meta"))),
 "res-meta-valid": coll(ent("0", ORG), ent("1", lst("ir2b-list-meta"))),
 "res-core-broken": coll(ent("0", NUM), ent("1", lst("ir2b-list-core"))),
 "neg-array": coll(ent("0", [ORG]), ent("1", pat(managingOrganization=R))),
})
for k in ("id", "true", "false"):
    C[f"inv-{k}-broken"] = coll(ent("0", NUM), ent("1", lst(f"ir2b-list-{k}")))
    C[f"inv-{k}-valid"] = coll(ent("0", ORG), ent("1", lst(f"ir2b-list-{k}")))
def sd(id, typ, elems):
    return {"resourceType": "StructureDefinition", "id": id, "url": B + id, "name": id.replace("-", "").title(), "status": "active",
            "kind": "resource", "abstract": typ == "Resource", "type": typ, "derivation": "constraint",
            "baseDefinition": "http://hl7.org/fhir/StructureDefinition/" + typ, "differential": {"element": elems}}
cons = [("irb-1", "managingOrganization.exists() implies managingOrganization.resolve().exists()"),
        ("irb-2", "managingOrganization.resolve().all($this is Organization)"),
        ("irb-3", "managingOrganization.resolve().count() = 0"),
        ("irb-4", "managingOrganization.resolve().empty()"),
        ("irb-5", "managingOrganization.resolve().all(false)")]
defs = [sd("ir2b-pat", "Patient", [
            {"id": "Patient", "path": "Patient", "constraint": [{"key": k, "severity": "error", "human": k, "expression": e} for k, e in cons]},
            {"id": "Patient.managingOrganization", "path": "Patient.managingOrganization",
             "type": [{"code": "Reference", "targetProfile": ["http://hl7.org/fhir/StructureDefinition/Organization"], "aggregation": ["bundled"]}]}]),
        sd("ir2b-res-meta", "Resource", [{"id": "Resource", "path": "Resource"}, {"id": "Resource.meta", "path": "Resource.meta", "min": 1}])]
item = lambda tp: [{"id": "List", "path": "List"}, {"id": "List.entry.item", "path": "List.entry.item", "type": [{"code": "Reference", "targetProfile": [tp]}]}]
defs += [sd("ir2b-list-meta", "List", item(B + "ir2b-res-meta")), sd("ir2b-list-core", "List", item("http://hl7.org/fhir/StructureDefinition/Resource"))]
for k, expr in (("id", "id.exists()"), ("true", "true"), ("false", "false")):
    defs.append(sd(f"ir2b-res-{k}", "Resource", [{"id": "Resource", "path": "Resource", "constraint": [{"key": f"irr-{k}", "severity": "error", "human": f"irr-{k}", "expression": expr}]}]))
    defs.append(sd(f"ir2b-list-{k}", "List", item(B + f"ir2b-res-{k}")))
os.makedirs(os.path.join(td, "cases"), exist_ok=True); os.makedirs(os.path.join(td, "profiles"), exist_ok=True)
for n, c in C.items():
    json.dump(c, open(os.path.join(td, "cases", n + ".json"), "w"), indent=1)
for x in defs:
    json.dump(x, open(os.path.join(td, "profiles", x["id"] + ".json"), "w"), indent=1)
for v in ("4.0.1", "4.3.0", "5.0.0"):
    os.makedirs(os.path.join(work, v), exist_ok=True)
    core = {"4.0.1": "hl7.fhir.r4.core", "4.3.0": "hl7.fhir.r4b.core", "5.0.0": "hl7.fhir.r5.core"}[v]
    files = {"package/package.json": {"name": "example.ir2b", "version": "0.1.0", "fhirVersions": [v], "dependencies": {core: v}}}
    for x in defs:
        files["package/StructureDefinition-%s.json" % x["id"]] = dict(x, fhirVersion=v)
    with tarfile.open(os.path.join(work, v, "ir.tgz"), "w:gz") as t:
        for n, c in files.items():
            b = json.dumps(c, indent=1).encode(); ti = tarfile.TarInfo(n); ti.size = len(b); t.addfile(ti, io.BytesIO(b))
print(len(C), "cases,", len(defs), "profiles")
