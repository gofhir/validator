# Ronda 2, hallazgos 3 y 4: slices de tipo Resource, por perfil y por exists; count(), exists() y empty() del nodo.
import json, os, sys, tarfile, io
out = sys.argv[1]; B = "http://example.org/fhir/StructureDefinition/"; ORG = "http://hl7.org/fhir/StructureDefinition/Organization"
def sd(i, root, elems):
    return {"resourceType": "StructureDefinition", "id": i, "url": B + i, "name": i.replace("-", ""), "status": "active",
            "kind": "resource", "abstract": False, "type": "Patient", "derivation": "constraint",
            "baseDefinition": "http://hl7.org/fhir/StructureDefinition/Patient",
            "differential": {"element": [dict({"id": "Patient", "path": "Patient"}, **root)] + elems}}
inv = lambda k, e: {"constraint": [{"key": k, "severity": "error", "human": e, "expression": e, "source": B + "ir2c-" + k}]}
sl = lambda disc, slice_: [{"id": "Patient.contained", "path": "Patient.contained", "slicing": {"discriminator": [disc], "rules": "closed"}},
                           dict({"id": "Patient.contained:s", "path": "Patient.contained", "sliceName": "s", "min": 1, "max": "1"}, **slice_)]
P = [
 sd("ir2c-count1", inv("count1", "contained.count() = 1"), []),
 sd("ir2c-count2", inv("count2", "contained.count() = 2"), []),
 sd("ir2c-exists", inv("exists", "contained.exists()"), []),
 sd("ir2c-empty", inv("empty", "contained.empty()"), []),
 sd("ir2c-sres", {}, sl({"type": "type", "path": "$this"}, {"type": [{"code": "Resource"}]})),
 sd("ir2c-sprof", {}, sl({"type": "profile", "path": "$this"}, {"type": [{"code": "Resource", "profile": [ORG]}]})),
 sd("ir2c-sexist", {}, sl({"type": "exists", "path": "id"}, {}) + [{"id": "Patient.contained:s.id", "path": "Patient.contained.id", "max": "0"}]),
]
O = {"resourceType": "Organization", "id": "c2", "name": "O"}
BODY = {"num": [{"resourceType": 5, "id": "c1"}], "missing": [{"id": "c1", "name": "O"}], "valid": [O], "num-and-valid": [{"resourceType": 5, "id": "c1"}, O], "two-valid": [O, dict(O, id="c3")]}
for v in ("4.0.1", "4.3.0", "5.0.0"):
    d = os.path.join(out, v, "cases"); os.makedirs(d, exist_ok=True)
    for p in P:
        for b, c in BODY.items():
            refs = [{"reference": "#" + x["id"]} for x in c if isinstance(x.get("resourceType"), str)]
            inst = {"resourceType": "Patient", "id": "p1", "meta": {"profile": [B + p["id"]]}, "name": [{"family": "X"}], "contained": c}
            if refs: inst["generalPractitioner"] = refs
            json.dump(inst, open(os.path.join(d, p["id"][5:] + "-" + b + ".json"), "w"), indent=1)
    core = {"4.0.1": "hl7.fhir.r4.core", "4.3.0": "hl7.fhir.r4b.core", "5.0.0": "hl7.fhir.r5.core"}[v]
    files = {"package/package.json": {"name": "example.ir2c3", "version": "0.1.0", "fhirVersions": [v], "dependencies": {core: v}}}
    for p in P: files["package/StructureDefinition-%s.json" % p["id"]] = dict(p, fhirVersion=v)
    with tarfile.open(os.path.join(out, v, "ir.tgz"), "w:gz") as t:
        for n, c in files.items():
            bb = json.dumps(c, indent=1).encode(); ti = tarfile.TarInfo(n); ti.size = len(bb); t.addfile(ti, io.BytesIO(bb))
print(len(P) * len(BODY))
