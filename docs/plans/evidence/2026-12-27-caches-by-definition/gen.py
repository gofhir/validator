"""Writes, for one FHIR version, profiles whose published snapshot has elements the type lacks, and instances of them.
usage: gen.py <core package dir> <fhir version> <out dir>"""
import copy, json, os, sys
core, version, out = sys.argv[1:4]
EX = "http://example.org/StructureDefinition/"
def load(name): return json.load(open(f"{core}/StructureDefinition-{name}.json"))
def element(path, code="string", **more):
    return {"id": path, "path": path, "short": "x", "definition": "x", "min": 0, "max": "1",
            "base": {"path": path, "min": 0, "max": "1"}, "type": [{"code": code}], **more}
def profile(name, base, elements, typ=None):
    return {"resourceType": "StructureDefinition", "id": name, "url": EX + name, "version": "1", "name": name, "status": "active",
            "fhirVersion": version, "kind": "resource", "abstract": False, "type": typ or base["type"], "baseDefinition": base["url"],
            "derivation": "constraint", "snapshot": {"element": elements},
            "differential": {"element": [{"id": base["type"], "path": base["type"]}]}}
def after(elements, path, new):
    r = []
    last = max(i for i, e in enumerate(elements) if e["path"] == path or e["path"].startswith(path + "."))
    for i, e in enumerate(elements):
        r.append(e)
        if i == last: r += new
    return r
patient, quest, obs, domain = (load(n) for n in ("Patient", "Questionnaire", "Observation", "DomainResource"))
P = after(patient["snapshot"]["element"], "Patient.birthDate", [element("Patient.ghost")])
P = after(P, "Patient.contact", [element("Patient.contact.ghost")])
P = after(P, "Patient.link", [element("Patient.box", "BackboneElement"), element("Patient.box.a")])
defs = {"ghost": profile("ghost", patient, P), "plain": profile("plain", patient, patient["snapshot"]["element"])}
# Questionnaire.item.item unfolded once: its children are the item's, and one the type lacks.
Q = copy.deepcopy(quest["snapshot"]["element"])
kids = [e for e in Q if e["path"].startswith("Questionnaire.item.")]
unfolded = []
for e in kids:
    e = copy.deepcopy(e)
    e["id"] = e["id"].replace("Questionnaire.item", "Questionnaire.item.item", 1)
    e["path"] = e["path"].replace("Questionnaire.item", "Questionnaire.item.item", 1)
    unfolded.append(e)
for e in Q:
    if e["path"] == "Questionnaire.item.item":
        e.pop("contentReference"); e["type"] = [{"code": "BackboneElement"}]
Q = after(Q, "Questionnaire.item.item", unfolded + [element("Questionnaire.item.item.ghost")])
defs["unfold"] = profile("unfold", quest, Q)
defs["domain"] = profile("domain", domain, domain["snapshot"]["element"] + [element("DomainResource.active", "boolean"), element("DomainResource.ghost")])
defs["domainmin"] = profile("domainmin", domain, [dict(e, min=1) if e["path"] == "DomainResource.language" else e for e in domain["snapshot"]["element"]] + [element("DomainResource.active", "boolean")])
defs["obs"] = profile("obs", obs, after(obs["snapshot"]["element"], "Observation.component", [element("Observation.ghost")]))
# A profile that leaves a choice element out, one with an element the type lacks under a recursive item, and one that
# makes a complex element a primitive.
defs["novalue"] = profile("novalue", obs, [e for e in obs["snapshot"]["element"] if e["path"] != "Observation.value[x]"])
defs["recursive"] = profile("recursive", quest, after(quest["snapshot"]["element"], "Questionnaire.item", [element("Questionnaire.item.ghost")]))
R = copy.deepcopy(patient["snapshot"]["element"])
for e in R:
    if e["path"] == "Patient.maritalStatus": e["type"] = [{"code": "string"}]
defs["retyped"] = profile("retyped", patient, R)
# A profile of a base type whose contained resources must conform to another, and one that slices a recursive element.
defs["reqlang"] = profile("reqlang", patient, [dict(e, min=1) if e["path"] == "Patient.language" else e for e in patient["snapshot"]["element"]])
defs["holder"] = profile("holder", domain, [dict(e, type=[{"code": "Resource", "profile": [EX + "reqlang"]}])
                                            if e["path"] == "DomainResource.contained" else e for e in domain["snapshot"]["element"]])
L = []
for e in quest["snapshot"]["element"]:
    if e["path"] != "Questionnaire.item.item":
        L.append(e)
        continue
    L.append(dict(e, slicing={"rules": "open", "discriminator": [{"type": "value", "path": "linkId"}]}))
    for k in [e] + kids:  # the slice, with every child of the item
        c = copy.deepcopy(k)
        for f in ("id", "path"): c[f] = c[f].replace("Questionnaire.item", "Questionnaire.item.item", 1) if k is not e else c[f]
        c["id"] = c["id"].replace("Questionnaire.item.item", "Questionnaire.item.item:s", 1)
        if k is e:
            c.pop("contentReference"); c.update(sliceName="s", type=[{"code": "BackboneElement"}])
        if c["path"] == "Questionnaire.item.item.linkId": c["fixedString"] = "S"
        if c["path"] == "Questionnaire.item.item.prefix": continue  # one the slice leaves out
        L.append(c)
defs["sliced"] = profile("sliced", quest, L)
def res(typ, profiles, **more): return {"resourceType": typ, "meta": {"profile": [EX + p for p in profiles]}, **more}
ext = {"extension": [{"url": "http://hl7.org/fhir/StructureDefinition/data-absent-reason", "valueCode": "unknown"}]}
name = [{"family": "x"}]
o = {"status": "final", "code": {"text": "x"}}
q = {"status": "draft"}
def item(i, **more): return {"linkId": i, "text": "x", "type": "group", **more}
leaf = {"linkId": "9", "text": "x", "type": "string"}
cases = {
    "root": res("Patient", ["ghost"], ghost="x"),
    "nested": res("Patient", ["ghost"], contact=[{"name": {"text": "x"}, "ghost": "x"}]),
    "shadow-root": res("Patient", ["ghost"], _ghost=ext),
    "shadow-nested": res("Patient", ["ghost"], contact=[{"name": {"text": "x"}, "_ghost": ext}]),
    "shadow-both": res("Patient", ["ghost"], ghost="x", _ghost=ext),
    "complex": res("Patient", ["ghost"], box={"a": "x", "b": "y"}),
    "two-profiles": res("Patient", ["ghost", "plain"], ghost="x"),
    "two-profiles-back": res("Patient", ["plain", "ghost"], ghost="x"),
    "dropped-shadow": res("Patient", ["ghost"], birthDate="2020-01-01", _birthDate=[{"x": "y"}]),
    "bundle": {"resourceType": "Bundle", "type": "collection", "entry": [
        {"fullUrl": "http://example.org/Patient/1", "resource": {**res("Patient", ["ghost"], ghost="x"), "id": "1"}}]},
    "contained": {"resourceType": "Observation", **o, "subject": {"reference": "#p"},
                  "contained": [{**res("Patient", ["ghost"], ghost="x"), "id": "p"}]},
    "unfold-ok": res("Questionnaire", ["unfold"], **q, item=[item("1", item=[item("2", item=[item("3", item=[leaf])])])]),
    "unfold-ghost": res("Questionnaire", ["unfold"], **q, item=[item("1", item=[{**leaf, "ghost": "x"}])]),
    "unfold-choice": res("Questionnaire", ["unfold"], **q, item=[item("1", item=[
        {**leaf, "enableWhen": [{"question": "9", "operator": "=", "answer[x]": "x"}]}])]),
    "domain": res("Patient", ["domain"], active=True),
    "domain-own": res("Patient", ["domain"], active=True, gender="male", contact=[{"name": {"text": "x"}}]),
    "domain-ghost": res("Patient", ["domain"], ghost="x"),
    "domain-two": res("Patient", ["domain", "ghost"], ghost="x"),
    "domain-id": res("Patient", ["domain", "ghost"], id="a b"),
    "domain-min": res("Patient", ["domainmin"], active=True),
    "domain-contained": res("Patient", ["holder"], contained=[{"resourceType": "Patient", "id": "p", "active": True}],
                            link=[{"other": {"reference": "#p"}, "type": "seealso"}]),
    "domain-contained-ok": res("Patient", ["holder"], contained=[{"resourceType": "Patient", "id": "p", "language": "en"}],
                               link=[{"other": {"reference": "#p"}, "type": "seealso"}]),
    "sliced-other": res("Questionnaire", ["sliced"], **q, item=[item("1", item=[dict(leaf, prefix="a")])]),
    "sliced-other-ghost": res("Questionnaire", ["sliced"], **q, item=[item("1", item=[dict(leaf, ghost="x")])]),
    "sliced-in": res("Questionnaire", ["sliced"], **q, item=[item("1", item=[dict(leaf, linkId="S")])]),
    "domain-nested": res("Patient", ["domain"], contact=[{"name": {"text": "x"}, "ghost": "x"}]),
    "choice-literal": {**res("Observation", ["obs"]), **o, "value[x]": "x"},
    "choice-omitted": {**res("Observation", ["novalue"]), **o, "value[x]": "x"},
    "choice-omitted-two": {**res("Observation", ["novalue", "obs"]), **o, "value[x]": "x"},
    "recursive": res("Questionnaire", ["recursive"], **q, item=[item("1", item=[{**leaf, "ghost": "x"}])]),
    "retyped-shadow": res("Patient", ["retyped"], _maritalStatus=ext),
    "obs-ok": {**res("Observation", ["obs"]), **o, "valueString": "x", "component": [{"code": {"text": "x"}, "valueString": "y"}]},
}
os.makedirs(f"{out}/defs", exist_ok=True); os.makedirs(f"{out}/in", exist_ok=True)
for n, d in defs.items(): json.dump(d, open(f"{out}/defs/{n}.json", "w"))
for n, c in cases.items(): json.dump(c, open(f"{out}/in/{n}.json", "w"))
