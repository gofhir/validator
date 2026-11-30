"""Genera los casos del incremento 2c (plan docs/plans/2026-11-29-invalid-resource-2c.md §4) y sus perfiles.
Uso: mk_cases.py <testdata-dir> <hl7-work-dir>. Los casos son los mismos en R4, R4B y R5; los perfiles van sin
fhirVersion a testdata (crValidator) y empaquetados por versión para HL7."""
import json, os, sys, tarfile, io
td, work = sys.argv[1], sys.argv[2]
U = "urn:uuid:11111111-1111-4111-8111-11111111111"
B = "http://example.org/fhir/StructureDefinition/"
ORGSD = "http://hl7.org/fhir/StructureDefinition/Organization"
ORG = lambda **k: dict({"resourceType": "Organization", "name": "O"}, **k)
OBS = lambda **k: dict({"resourceType": "Observation", "status": "final", "code": {"text": "x"}}, **k)
pat = lambda **k: dict({"resourceType": "Patient", "id": "p1", "name": [{"family": "X"}]}, **k)
bun = lambda e, t="collection": {"resourceType": "Bundle", "id": "b1", "type": t, "entry": e}
div = lambda s: {"status": "generated", "div": '<div xmlns="http://www.w3.org/1999/xhtml">' + s + "</div>"}
REF = {"reference": "#c1"}
# Formas del objeto roto (json.html#resources; incremento 2a).
BROKEN = {"num": {"resourceType": 5, "id": "c1"}, "missing": {"id": "c1", "name": "O"},
          "unknown": {"resourceType": "Foo", "id": "c1"}, "empty": {"resourceType": "", "id": "c1"}}

C = {
 # --- contenidos válidos: cómo se refiere un contenido (references.html#contained; dom-3)
 "v-ref": pat(contained=[ORG(id="c1")], managingOrganization=REF),
 "v-orphan": pat(contained=[ORG(id="c1")]),
 "v-orphan-second": pat(contained=[ORG(id="c1"), ORG(id="c2")], managingOrganization=REF),
 "v-noid": pat(contained=[ORG()]),
 "v-noid-two": pat(contained=[ORG(), ORG()]),
 "v-noid-and-ref": pat(contained=[ORG(), ORG(id="c1")], managingOrganization=REF),
 "v-noid-to-container": pat(contained=[OBS(subject={"reference": "#"})]),
 "v-id-to-container": pat(contained=[OBS(id="c1", subject={"reference": "#"})]),
 "v-noid-canonical-to-container": {"resourceType": "Questionnaire", "id": "q1", "status": "draft", "url": "http://example.org/Questionnaire/q1",
   "contained": [{"resourceType": "Questionnaire", "status": "draft", "derivedFrom": ["#"]}]},
 "v-id-canonical-to-container": {"resourceType": "Questionnaire", "id": "q1", "status": "draft", "url": "http://example.org/Questionnaire/q1",
   "contained": [{"resourceType": "Questionnaire", "id": "c1", "status": "draft", "derivedFrom": ["#"]}]},
 "v-noid-uri-to-container": pat(contained=[ORG(implicitRules="#")]),
 "v-id-uri-to-container": pat(contained=[ORG(id="c1", implicitRules="#")]),
 "v-narrative-a": pat(text=div('<a href="#c1">O</a>'), contained=[ORG(id="c1")]),
 "v-narrative-img": pat(text=div('<img src="#c1"/>'), contained=[ORG(id="c1")]),
 "v-uri": pat(implicitRules="#c1", contained=[ORG(id="c1")]),
 "v-canonical": {"resourceType": "Questionnaire", "id": "q1", "status": "draft",
   "contained": [{"resourceType": "ValueSet", "id": "c1", "status": "draft", "compose": {"include": [{"system": "http://example.org/cs", "concept": [{"code": "a"}]}]}}],
   "item": [{"linkId": "1", "type": "choice", "answerValueSet": "#c1"}]},
 "v-sibling": pat(contained=[ORG(id="c1"), ORG(id="c2", partOf=REF)], managingOrganization={"reference": "#c2"}),
 "v-sibling-chain-orphan": pat(contained=[ORG(id="c1"), ORG(id="c2", partOf=REF)]),
 "v-sibling-cycle": pat(contained=[ORG(id="c1", partOf={"reference": "#c2"}), ORG(id="c2", partOf=REF)]),
 "v-dup-id": pat(contained=[ORG(id="c1"), ORG(id="c1")], managingOrganization=REF),
 "v-in-entry-orphan": bun([{"fullUrl": U + "0", "resource": pat(contained=[ORG(id="c1")])}]),
 "v-in-entry-noid": bun([{"fullUrl": U + "0", "resource": pat(contained=[ORG()], managingOrganization={"reference": "#"})}]),
 "v-in-entry-noid-orphan": bun([{"fullUrl": U + "0", "resource": pat(contained=[ORG()])}]),
 "v-in-transaction-noid-orphan": bun([{"fullUrl": U + "0", "resource": pat(contained=[ORG()]),
   "request": {"method": "POST", "url": "Patient"}}], "transaction"),
 "v-in-params-noid-orphan": {"resourceType": "Parameters", "id": "pp", "parameter": [{"name": "a", "resource": pat(contained=[ORG()])}]},
 "v-list-orphan": {"resourceType": "List", "id": "l1", "status": "current", "mode": "working", "contained": [ORG(id="c1")]},
 "v-questionnaire-noid-orphan": {"resourceType": "Questionnaire", "id": "q1", "status": "draft", "contained": [ORG()]},
 "v-contained-bundle": pat(contained=[bun([]) | {"id": "c1"}], managingOrganization=REF),
 "v-contained-params": pat(contained=[{"resourceType": "Parameters", "id": "c1"}], managingOrganization=REF),
 # --- contenidos rotos: huérfanos, referidos y junto a uno válido
 "x-num": pat(contained=[BROKEN["num"]]),
 "x-missing": pat(contained=[BROKEN["missing"]]),
 "x-empty": pat(contained=[BROKEN["empty"]]),
 "x-unknown": pat(contained=[BROKEN["unknown"]]),
 "x-emptyobj": pat(contained=[{}]),
 "x-object": pat(contained={"resourceType": 5, "id": "c1"}),
 "x-ref-missing": pat(contained=[BROKEN["missing"]], managingOrganization=REF),
 "x-ref-num": pat(contained=[BROKEN["num"]], managingOrganization=REF),
 "x-second": pat(contained=[ORG(id="c2"), BROKEN["num"]], managingOrganization={"reference": "#c2"}),
 "x-narrative": pat(text=div('<a href="#c1">O</a>'), contained=[BROKEN["num"]]),
 "x-in-entry": bun([{"fullUrl": U + "0", "resource": pat(contained=[BROKEN["num"]])}]),
 # un roto de cada forma junto a un hermano válido: cada uno se informa una sola vez (ronda 2, hallazgo 1)
 **{f"x-{k}-and-valid": pat(contained=[v, ORG(id="c2")], managingOrganization={"reference": "#c2"}) for k, v in BROKEN.items()},
 # desplazamiento de índice: roto en 0, 1 y 2; dos rotos; referencias a los que siguen
 "x-shift-0": pat(contained=[BROKEN["num"], ORG(id="c2"), ORG(id="c3")], generalPractitioner=[{"reference": "#c2"}, {"reference": "#c3"}]),
 "x-shift-1": pat(contained=[ORG(id="c2"), BROKEN["num"], ORG(id="c3")], generalPractitioner=[{"reference": "#c2"}, {"reference": "#c3"}]),
 "x-shift-2": pat(contained=[ORG(id="c2"), ORG(id="c3"), BROKEN["num"]], generalPractitioner=[{"reference": "#c2"}, {"reference": "#c3"}]),
 "x-two-broken": pat(contained=[BROKEN["num"], ORG(id="c2"), BROKEN["missing"]], managingOrganization={"reference": "#c2"}),
 # reemplazo junto a un borrado: [null, roto, válido con un valor mal escrito adentro] (ronda 2, hallazgo 2)
 "x-null-broken-valid": pat(contained=[None, BROKEN["num"], ORG(id="c3", active="yes")], managingOrganization={"reference": "#c3"}),
}

def sd(i, t, root, elems):
    return {"resourceType": "StructureDefinition", "id": i, "url": B + i, "name": i.replace("-", "").capitalize(), "status": "active",
            "kind": "resource", "abstract": False, "type": t, "derivation": "constraint",
            "baseDefinition": "http://hl7.org/fhir/StructureDefinition/" + t,
            "differential": {"element": [dict({"id": t, "path": t}, **root)] + elems}}
inv = lambda k, e: {"constraint": [{"key": k, "severity": "error", "human": e, "expression": e, "source": B + "ir2c-" + k}]}
def sl(rules, disc, slice_, smin=1):
    return [{"id": "Patient.contained", "path": "Patient.contained", "slicing": {"discriminator": [disc], "rules": rules}},
            dict({"id": "Patient.contained:s", "path": "Patient.contained", "sliceName": "s", "min": smin, "max": "1"}, **slice_)]
P = {
 "min": [{"id": "Patient.contained", "path": "Patient.contained", "min": 1}],
 "max": [{"id": "Patient.contained", "path": "Patient.contained", "max": "0"}],
 "slice": sl("open", {"type": "type", "path": "$this"}, {"type": [{"code": "Organization"}]}),
 "closed": sl("closed", {"type": "type", "path": "$this"}, {"type": [{"code": "Organization"}]}, 0),
 "sres": sl("closed", {"type": "type", "path": "$this"}, {"type": [{"code": "Resource"}]}),
 "sprof": sl("closed", {"type": "profile", "path": "$this"}, {"type": [{"code": "Resource", "profile": [ORGSD]}]}),
 "idmin": [{"id": "Patient.contained.id", "path": "Patient.contained.id", "min": 1}],
 # un perfil de otro tipo sin hijos obligatorios ni invariantes que fallen en vacío: solo el tipo lo rechaza (M8c)
 "sparams": sl("closed", {"type": "profile", "path": "$this"}, {"type": [{"code": "Resource", "profile": ["http://hl7.org/fhir/StructureDefinition/Parameters"]}]}),
}
defs = [sd("ir2c-" + k, "Patient", {}, e) for k, e in P.items()]
for k, e in (("count1", "contained.count() = 1"), ("count2", "contained.count() = 2"), ("exists", "contained.exists()"), ("empty", "contained.empty()")):
    defs.append(sd("ir2c-" + k, "Patient", inv(k, e), []))
defs.append(sd("ir2c-bmin", "Bundle", {}, [{"id": "Bundle.entry.resource", "path": "Bundle.entry.resource", "min": 1}]))
defs.append(sd("ir2c-pmin", "Parameters", {}, [{"id": "Parameters.parameter.resource", "path": "Parameters.parameter.resource", "min": 1}]))

# Contenidos contra cada perfil de Patient (plan-r1/ y plan-r2/): roto, válido, roto y válido, dos válidos.
O2 = ORG(id="c2")
BODY = {"num": [BROKEN["num"]], "missing": [BROKEN["missing"]], "emptyobj": [{}], "valid": [O2],
        "num-and-valid": [BROKEN["num"], O2], "two-valid": [O2, ORG(id="c3")], "valid-and-num": [O2, BROKEN["num"]]}
for d in defs:
    if d["type"] != "Patient":
        continue
    k = d["id"][5:]
    for b, c in BODY.items():
        if k == "idmin" and b not in ("valid", "num"):
            continue
        refs = [{"reference": "#" + x["id"]} for x in c if isinstance(x.get("resourceType"), str) and x.get("resourceType") and "id" in x]
        inst = pat(meta={"profile": [B + d["id"]]}, contained=c)
        if refs:
            inst["generalPractitioner"] = refs
        C[f"p-{k}-{b}"] = inst
C["p-idmin-noid"] = pat(meta={"profile": [B + "ir2c-idmin"]}, contained=[OBS(subject={"reference": "#"})])
# Posiciones que no se repiten (plan-r1/mk2.py)
basic = {"resourceType": "Basic", "id": "c1", "code": {"text": "x"}}
for b, r in (("num", BROKEN["num"]), ("missing", BROKEN["missing"]), ("valid", basic)):
    C[f"p-bmin-{b}"] = {"resourceType": "Bundle", "id": "b1", "meta": {"profile": [B + "ir2c-bmin"]}, "type": "collection", "entry": [{"fullUrl": U + "0", "resource": r}]}
    C[f"p-pmin-{b}"] = {"resourceType": "Parameters", "id": "pp", "meta": {"profile": [B + "ir2c-pmin"]}, "parameter": [{"name": "a", "resource": r}]}

# Rebanadas por perfil en una posición que no se repite (code review R1, hallazgo 2): cerradas, con la rebanada s de
# perfil Parameters (sin hijos obligatorios: solo el tipo decide), en Parameters.parameter y Bundle.entry.
PSD = "http://hl7.org/fhir/StructureDefinition/Parameters"
def slr(t, el):
    return sd("ir2c-" + t.lower()[0] + "sl", t, {}, [
        {"id": f"{t}.{el}", "path": f"{t}.{el}", "slicing": {"discriminator": [{"type": "profile", "path": "resource"}], "rules": "closed"}},
        {"id": f"{t}.{el}:s", "path": f"{t}.{el}", "sliceName": "s", "min": 1, "max": "1"},
        {"id": f"{t}.{el}:s.resource", "path": f"{t}.{el}.resource", "min": 1, "type": [{"code": "Resource", "profile": [PSD]}]}])
defs += [slr("Parameters", "parameter"), slr("Bundle", "entry")]
params = {"resourceType": "Parameters", "id": "c1"}
for b, r in (("num", BROKEN["num"]), ("missing", BROKEN["missing"]), ("emptyobj", {}), ("valid", basic), ("valid-params", params)):
    C[f"p-bsl-{b}"] = {"resourceType": "Bundle", "id": "b1", "meta": {"profile": [B + "ir2c-bsl"]}, "type": "collection", "entry": [{"fullUrl": U + "0", "resource": r}]}
    C[f"p-psl-{b}"] = {"resourceType": "Parameters", "id": "pp", "meta": {"profile": [B + "ir2c-psl"]}, "parameter": [{"name": "a", "resource": r}]}

os.makedirs(os.path.join(td, "cases"), exist_ok=True); os.makedirs(os.path.join(td, "profiles"), exist_ok=True)
for n, c in C.items():
    json.dump(c, open(os.path.join(td, "cases", n + ".json"), "w"), indent=1)
for x in defs:
    json.dump(x, open(os.path.join(td, "profiles", x["id"] + ".json"), "w"), indent=1)
for v in ("4.0.1", "4.3.0", "5.0.0"):
    os.makedirs(os.path.join(work, v), exist_ok=True)
    core = {"4.0.1": "hl7.fhir.r4.core", "4.3.0": "hl7.fhir.r4b.core", "5.0.0": "hl7.fhir.r5.core"}[v]
    files = {"package/package.json": {"name": "example.ir2c", "version": "0.1.0", "fhirVersions": [v], "dependencies": {core: v}}}
    for x in defs:
        files["package/StructureDefinition-%s.json" % x["id"]] = dict(x, fhirVersion=v)
    with tarfile.open(os.path.join(work, v, "ir.tgz"), "w:gz") as t:
        for n, c in files.items():
            b = json.dumps(c, indent=1).encode(); ti = tarfile.TarInfo(n); ti.size = len(b); t.addfile(ti, io.BytesIO(b))
print(len(C), "cases,", len(defs), "profiles")
