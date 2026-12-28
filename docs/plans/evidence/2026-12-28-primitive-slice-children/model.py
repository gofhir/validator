"""Writes, for each FHIR version, a logical model whose elements refer to an integer, plain and sliced, and its
instances: model.py <out-dir>. Validated with -profile http://example.org/StructureDefinition/<model>."""
import json, os, sys

B = "http://example.org/StructureDefinition/"
def el(id, **k): return {"id": id, "path": id.split(":")[0], "min": 0, "max": "*", "short": "x", "definition": "x", **k}

for v in ("4.0.1", "4.3.0", "5.0.0"):
    d = os.path.join(sys.argv[1], v)
    os.makedirs(d + "/defs", exist_ok=True)
    parent = "Base" if v == "5.0.0" else "Element"
    common = {"resourceType": "StructureDefinition", "version": "1", "status": "active", "fhirVersion": v, "kind": "logical", "abstract": False, "type": B + "Readings"}
    base = {**common, "id": "Readings", "url": B + "Readings", "name": "Readings", "derivation": "specialization",
        "baseDefinition": "http://hl7.org/fhir/StructureDefinition/" + parent, "differential": {"element": [el("Readings"),
            el("Readings.sample", type=[{"code": "integer"}]), el("Readings.repeat", contentReference="#Readings.sample"),
            el("Readings.chain", contentReference="#Readings.repeat")]}}
    sliced = {**common, "id": "Sliced", "url": B + "Sliced", "name": "Sliced", "derivation": "constraint", "baseDefinition": B + "Readings",
        "differential": {"element": [{"id": "Readings", "path": "Readings"},
            {"id": "Readings.repeat", "path": "Readings.repeat", "slicing": {"rules": "open", "discriminator": [{"type": "value", "path": "$this"}]}},
            {"id": "Readings.repeat:one", "path": "Readings.repeat", "sliceName": "one", "min": 0, "max": "*", "fixedInteger": 1}]}}
    for x in (base, sliced): json.dump(x, open(f"{d}/defs/{x['id']}.json", "w"))
    for name, key in (("repeat", "repeat"), ("chain", "chain")):
        for ok, value in (("bad", 1.5), ("ok", 2)):
            json.dump({"resourceType": B + "Readings", key: [value]}, open(f"{d}/{name}-{ok}.json", "w"))
