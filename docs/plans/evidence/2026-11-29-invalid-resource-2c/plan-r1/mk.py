# Ronda 1, hallazgos 2 y 6: ¿HL7 cuenta el contenido roto en la cardinalidad, el slicing y count()?
import json, os, sys, tarfile, io
out = sys.argv[1]; B = "http://example.org/fhir/StructureDefinition/"
def sd(i, elems):
    return {"resourceType": "StructureDefinition", "id": i, "url": B + i, "name": i.replace("-", ""), "status": "active",
            "kind": "resource", "abstract": False, "type": "Patient", "derivation": "constraint",
            "baseDefinition": "http://hl7.org/fhir/StructureDefinition/Patient",
            "differential": {"element": [{"id": "Patient", "path": "Patient"}] + elems}}
P = [
 sd("ir2c-min", [{"id": "Patient.contained", "path": "Patient.contained", "min": 1}]),
 sd("ir2c-max", [{"id": "Patient.contained", "path": "Patient.contained", "max": "0"}]),
 sd("ir2c-count", [{"id": "Patient", "path": "Patient", "constraint": [{"key": "irc-1", "severity": "error", "human": "one contained", "expression": "contained.count() = 1"}]}]),
 sd("ir2c-slice", [{"id": "Patient.contained", "path": "Patient.contained", "slicing": {"discriminator": [{"type": "type", "path": "$this"}], "rules": "open"}},
                   {"id": "Patient.contained:org", "path": "Patient.contained", "sliceName": "org", "min": 1, "max": "1", "type": [{"code": "Organization"}]}]),
 sd("ir2c-closed", [{"id": "Patient.contained", "path": "Patient.contained", "slicing": {"discriminator": [{"type": "type", "path": "$this"}], "rules": "closed"}},
                   {"id": "Patient.contained:org", "path": "Patient.contained", "sliceName": "org", "min": 0, "max": "1", "type": [{"code": "Organization"}]}]),
]
ORG = {"resourceType": "Organization", "id": "c2", "name": "O"}
BODY = {"num": [{"resourceType": 5, "id": "c1"}], "emptyobj": [{}], "valid": [ORG], "num-and-valid": [{"resourceType": 5, "id": "c1"}, ORG]}
for v in ("4.0.1", "4.3.0", "5.0.0"):
    d = os.path.join(out, v, "cases"); os.makedirs(d, exist_ok=True)
    for p in P:
        for b, c in BODY.items():
            inst = {"resourceType": "Patient", "id": "p1", "meta": {"profile": [B + p["id"]]}, "name": [{"family": "X"}],
                    "contained": c, "managingOrganization": {"reference": "#c2"}}
            json.dump(inst, open(os.path.join(d, p["id"][5:] + "-" + b + ".json"), "w"), indent=1)
    core = {"4.0.1": "hl7.fhir.r4.core", "4.3.0": "hl7.fhir.r4b.core", "5.0.0": "hl7.fhir.r5.core"}[v]
    files = {"package/package.json": {"name": "example.ir2c", "version": "0.1.0", "fhirVersions": [v], "dependencies": {core: v}}}
    for p in P: files["package/StructureDefinition-%s.json" % p["id"]] = dict(p, fhirVersion=v)
    with tarfile.open(os.path.join(out, v, "ir.tgz"), "w:gz") as t:
        for n, c in files.items():
            bb = json.dumps(c, indent=1).encode(); ti = tarfile.TarInfo(n); ti.size = len(bb); t.addfile(ti, io.BytesIO(bb))
print(len(P) * len(BODY))
