"""Writes, for each FHIR version, the profiles and instances of the slice cases: gen.py <out-dir> <package-cache>.
The profiles are differentials, save linkid, nested and childless: snapshots that list only some children of a slice."""
import json, os, sys

B = "http://example.org/StructureDefinition/"

def el(id, **k):
    return {"id": id, "path": ".".join(p.split(":")[0] for p in id.split(".")), **k}

def value(path): return {"slicing": {"rules": "open", "discriminator": [{"type": "value", "path": path}]}}

def code(c): return {"coding": [{"system": "http://example.org/cs", "code": c}]}

T = lambda *c: [{"code": x} for x in c]
PROFILES = {
    "par": ("Parameters", [el("Parameters.parameter", **value("name")), el("Parameters.parameter:s", sliceName="s", min=0, max="*"),
        el("Parameters.parameter:s.name", min=1, max="1", fixedString="S"), el("Parameters.parameter:s.value[x]", type=T("boolean"))]),
    "comp": ("Observation", [el("Observation.component", **value("code")), el("Observation.component:s", sliceName="s", min=0, max="*"),
        el("Observation.component:s.code", min=1, max="1", patternCodeableConcept=code("S")), el("Observation.component:s.value[x]", type=T("Quantity"))]),
    "val": ("Observation", [el("Observation.value[x]", slicing={"rules": "open", "discriminator": [{"type": "type", "path": "$this"}]}),
        el("Observation.value[x]:valueQuantity", sliceName="valueQuantity", min=0, max="1", type=T("Quantity"))]),
    "item": ("Questionnaire", [el("Questionnaire.item.item", **value("linkId")), el("Questionnaire.item.item:s", sliceName="s", min=0, max="*"),
        el("Questionnaire.item.item:s.linkId", min=1, max="1", fixedString="S")]),
}
PAR = lambda p, *ps: {"resourceType": "Parameters", "parameter": list(ps)}
OBS = lambda **k: {"resourceType": "Observation", "status": "final", "code": code("x"), **k}
QUEST = lambda i: {"resourceType": "Questionnaire", "status": "draft", "item": [{"linkId": "1", "text": "x", "type": "group", "item": [i]}]}
CASES = {
    "par-other-bad": ("par", PAR(0, {"name": "O", "valueInteger": 1.5})),
    "par-other-kind": ("par", PAR(0, {"name": "O", "valueDate": "nope"})),
    "par-other-ok": ("par", PAR(0, {"name": "O", "valueInteger": 1})),
    "par-in-bad": ("par", PAR(0, {"name": "S", "valueBoolean": "nope"})),
    "par-part-bad": ("par", PAR(0, {"name": "O", "part": [{"name": "P", "valueInteger": 1.5}]})),
    "comp-other-bad": ("comp", OBS(component=[{"code": code("O"), "valueInteger": 1.5}])),
    "comp-other-ok": ("comp", OBS(component=[{"code": code("O"), "valueInteger": 1}])),
    "comp-in-bad": ("comp", OBS(component=[{"code": code("S"), "valueQuantity": {"value": "nope"}}])),
    "val-other-bad": ("val", OBS(valueInteger=1.5)),
    "val-other-ok": ("val", OBS(valueInteger=1)),
    "val-in-bad": ("val", OBS(valueQuantity={"value": "nope"})),
    "item-other-bad": ("item", QUEST({"linkId": "9", "text": "x", "type": "string", "maxLength": 1.5})),
    "item-in-bad": ("item", QUEST({"linkId": "S", "text": "x", "type": "string", "maxLength": 1.5})),
}

ITEM = lambda id, **k: QUEST({"linkId": id, "text": "x", "type": "group", **k})
PARTIAL = {"linkid": [("linkId", "string")], "nested": [("linkId", "string"), ("item", "BackboneElement")], "childless": []}
for p in PARTIAL:
    CASES[p + "-other"] = (p, ITEM("9", maxLength=1.5))
    CASES[p + "-other-valid"] = (p, ITEM("9", maxLength=1))
    CASES[p + "-in-the-slice"] = (p, ITEM("S", maxLength=1.5))
    CASES[p + "-below-another"] = (p, ITEM("9", item=[{"linkId": "10", "text": "x", "type": "string", "maxLength": 1.5}]))
CORE = {"4.0.1": "hl7.fhir.r4.core", "4.3.0": "hl7.fhir.r4b.core", "5.0.0": "hl7.fhir.r5.core"}

for v in ("4.0.1", "4.3.0", "5.0.0"):
    d = os.path.join(sys.argv[1], v)
    os.makedirs(d + "/defs", exist_ok=True)
    os.makedirs(d + "/in", exist_ok=True)
    for name, (typ, els) in PROFILES.items():
        json.dump({"resourceType": "StructureDefinition", "id": name, "url": B + name, "version": "1", "name": name, "status": "active",
            "fhirVersion": v, "kind": "resource", "abstract": False, "type": typ, "baseDefinition": "http://hl7.org/fhir/StructureDefinition/" + typ,
            "derivation": "constraint", "differential": {"element": els}}, open(f"{d}/defs/{name}.json", "w"))
    for name, children in PARTIAL.items():
        q = json.load(open(f"{sys.argv[2]}/{CORE[v]}#{v}/package/StructureDefinition-Questionnaire.json"))
        els = q["snapshot"]["element"]
        at = next(i for i, e in enumerate(els) if e["id"] == "Questionnaire.item.item")
        els[at].update(value("linkId"))
        doc = {"short": "x", "definition": "x"}
        els[at + 1:at + 1] = [el("Questionnaire.item.item:s", sliceName="s", min=0, max="*", type=T("BackboneElement"), **doc)] + [
            el("Questionnaire.item.item:s." + n, min=0, max="*" if n == "item" else "1", type=T(c), **({"fixedString": "S"} if n == "linkId" else {}), **doc)
            for n, c in children]
        q.update(id=name, url=B + name, version="1", name=name, derivation="constraint", baseDefinition="http://hl7.org/fhir/StructureDefinition/Questionnaire")
        q.pop("text", None)
        json.dump(q, open(f"{d}/defs/{name}.json", "w"))
    for name, (profile, r) in CASES.items():
        r = json.loads(json.dumps(r))
        out = {"resourceType": r.pop("resourceType"), "meta": {"profile": [B + profile]}, **r}
        json.dump(out, open(f"{d}/in/{name}.json", "w"))
