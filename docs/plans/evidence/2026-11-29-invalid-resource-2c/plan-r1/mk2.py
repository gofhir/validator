# ¿HL7 cuenta para el min de un perfil el recurso roto de una posición que no se repite?
import json, os, sys, tarfile, io
out = sys.argv[1]; B = "http://example.org/fhir/StructureDefinition/"
def sd(i, t, elems):
    return {"resourceType": "StructureDefinition", "id": i, "url": B + i, "name": i.replace("-", ""), "status": "active",
            "kind": "resource", "abstract": False, "type": t, "derivation": "constraint",
            "baseDefinition": "http://hl7.org/fhir/StructureDefinition/" + t,
            "differential": {"element": [{"id": t, "path": t}] + elems}}
P = [sd("ir2c-bmin", "Bundle", [{"id": "Bundle.entry.resource", "path": "Bundle.entry.resource", "min": 1}]),
     sd("ir2c-pmin", "Parameters", [{"id": "Parameters.parameter.resource", "path": "Parameters.parameter.resource", "min": 1}])]
U = "urn:uuid:11111111-1111-4111-8111-111111111110"
C = {
 "bmin-num": {"resourceType": "Bundle", "id": "b1", "meta": {"profile": [B + "ir2c-bmin"]}, "type": "collection", "entry": [{"fullUrl": U, "resource": {"resourceType": 5, "id": "c1"}}]},
 "bmin-valid": {"resourceType": "Bundle", "id": "b1", "meta": {"profile": [B + "ir2c-bmin"]}, "type": "collection", "entry": [{"fullUrl": U, "resource": {"resourceType": "Basic", "id": "c1", "code": {"text": "x"}}}]},
 "pmin-num": {"resourceType": "Parameters", "id": "p1", "meta": {"profile": [B + "ir2c-pmin"]}, "parameter": [{"name": "a", "resource": {"resourceType": 5, "id": "c1"}}]},
 "pmin-valid": {"resourceType": "Parameters", "id": "p1", "meta": {"profile": [B + "ir2c-pmin"]}, "parameter": [{"name": "a", "resource": {"resourceType": "Basic", "id": "c1", "code": {"text": "x"}}}]},
}
for v in ("4.0.1", "4.3.0", "5.0.0"):
    d = os.path.join(out, v, "cases"); os.makedirs(d, exist_ok=True)
    for n, c in C.items(): json.dump(c, open(os.path.join(d, n + ".json"), "w"), indent=1)
    core = {"4.0.1": "hl7.fhir.r4.core", "4.3.0": "hl7.fhir.r4b.core", "5.0.0": "hl7.fhir.r5.core"}[v]
    files = {"package/package.json": {"name": "example.ir2c2", "version": "0.1.0", "fhirVersions": [v], "dependencies": {core: v}}}
    for p in P: files["package/StructureDefinition-%s.json" % p["id"]] = dict(p, fhirVersion=v)
    with tarfile.open(os.path.join(out, v, "ir.tgz"), "w:gz") as t:
        for n, c in files.items():
            bb = json.dumps(c, indent=1).encode(); ti = tarfile.TarInfo(n); ti.size = len(bb); t.addfile(ti, io.BytesIO(bb))
