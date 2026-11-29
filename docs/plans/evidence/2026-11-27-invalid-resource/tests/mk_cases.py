"""Genera los casos del incremento 2a (plan docs/plans/2026-11-28-invalid-resource.md §4) y los perfiles.
Uso: mk_cases.py <testdata-dir> <hl7-work-dir>. Los casos son los mismos en R4, R4B y R5; los perfiles van sin
fhirVersion a testdata (crValidator) y empaquetados por versión para HL7."""
import json, os, sys, tarfile, io
td, work = sys.argv[1], sys.argv[2]
U = "urn:uuid:11111111-1111-4111-8111-11111111111"
FORMS = {"missing": None, "num": 5, "obj": {"a": 1}, "empty": "", "unknown": "Foo"}
def broken(kind, **kw):
    r = {}
    if kind != "missing": r["resourceType"] = FORMS[kind] if kind in FORMS else kind
    r.update(kw); return r
def pat(**kw):
    p = {"resourceType": "Patient", "id": "p1", "name": [{"family": "X"}]}; p.update(kw); return p
BADORG = {"resourceType": "Organization", "id": "c2", "active": True}  # org-1: sin name ni identifier
def bundle(entries, typ="collection", **kw):
    b = {"resourceType": "Bundle", "id": "b1", "type": typ}; b.update(kw); b["entry"] = entries; return b
cases = {}
names = list(FORMS) + ["HumanName", "Resource", "DomainResource", "ActorDefinition"]
for k in names:
    cases[f"c-ref-{k}"] = pat(contained=[broken(k, id="c1", name="Org")], managingOrganization={"reference": "#c1"})
    cases[f"b-ref-{k}"] = bundle([{"fullUrl": U + "0", "resource": broken(k, id="c1", name="Org")},
                                 {"fullUrl": U + "1", "resource": pat(managingOrganization={"reference": U + "0"})}])
for k in FORMS:
    cases[f"c-orphan-{k}"] = pat(contained=[broken(k, name="Org")])
    for d in ("type", "profile"):
        cases[f"s-{d}-{k}"] = bundle([{"fullUrl": U + "0", "resource": broken(k, id="c1")}, {"fullUrl": U + "1", "resource": pat()}],
                                     meta={"profile": [f"http://example.org/fhir/StructureDefinition/ir-bundle-{d}"]})
    cases[f"pp-{k}"] = {"resourceType": "Parameters", "id": "pp", "parameter": [{"name": "a", "resource": broken(k, id="x")}]}
    cases[f"ppart-{k}"] = {"resourceType": "Parameters", "id": "pp", "parameter": [{"name": "a", "part": [{"name": "b", "resource": broken(k, id="x")}]}]}
    cases[f"oc-{k}"] = bundle([{"response": {"status": "200", "outcome": broken(k, id="x")}}], typ="transaction-response")
    cases[f"bb-{k}"] = bundle([{"fullUrl": U + "0", "resource": bundle([{"fullUrl": U + "2", "resource": broken(k, id="x")}])}])
    cases[f"ce-{k}"] = bundle([{"fullUrl": U + "0", "resource": pat(contained=[broken(k, id="c1")], managingOrganization={"reference": "#c1"})}])
    cases[f"renum-{k}"] = pat(contained=[broken(k, id="c1"), BADORG], managingOrganization={"reference": "#c2"})
    cases[f"single-{k}"] = pat(contained=broken(k, id="c1"), managingOrganization={"reference": "#c1"})
# varios quitados, orden, anidados y metamórficos
cases["two-broken"] = pat(contained=[broken("num", id="c1"), broken("missing", id="c3"), BADORG], managingOrganization={"reference": "#c2"})
cases["after-valid"] = pat(contained=[BADORG, broken("num", id="c1")], managingOrganization={"reference": "#c2"})
cases["nested-renum"] = bundle([{"fullUrl": U + "0", "resource": broken("num", id="x")},
                                {"fullUrl": U + "1", "resource": pat(contained=[broken("missing", id="c1"), BADORG], managingOrganization={"reference": "#c2"})}])
ko = {"id": "c1", "name": "Org", "resourceType": 5}
cases["keyorder-num"] = pat(contained=[ko, BADORG], managingOrganization={"reference": "#c2"})
cases["two-profiles"] = bundle([{"fullUrl": U + "0", "resource": broken("num", id="c1")}, {"fullUrl": U + "1", "resource": pat()}],
                               meta={"profile": ["http://example.org/fhir/StructureDefinition/ir-bundle-type", "http://example.org/fhir/StructureDefinition/ir-bundle-profile"]})
# regresión de C1 (plan §9): un valor mal escrito sí renumera
cases["prim-meta"] = {"resourceType": "Patient", "id": "p1", "birthDate": "2000-01-01", "_birthDate": {"extension": [7, {"url": "http://example.org/x"}]}}
cases["prim-plain"] = {"resourceType": "Patient", "id": "p1", "extension": [7, {"url": "http://example.org/x"}]}
# un valor mal escrito y un recurso roto en el mismo arreglo: HL7 renumbera solo el primero (paso 7)
cases["mix-prim-first"] = pat(contained=[5, broken("num", id="c1"), BADORG], managingOrganization={"reference": "#c2"})
cases["mix-res-first"] = pat(contained=[broken("num", id="c1"), 5, BADORG], managingOrganization={"reference": "#c2"})
cases["mix-interleaved"] = pat(contained=[5, broken("num", id="c1"), 5, BADORG], managingOrganization={"reference": "#c2"})  # code review R1
cases["b-noresource"] = bundle([{"fullUrl": U + "0"}])
cases["b-emptyresource"] = bundle([{"fullUrl": U + "0", "resource": {}}])
os.makedirs(os.path.join(td, "cases"), exist_ok=True); os.makedirs(os.path.join(td, "profiles"), exist_ok=True)
for n, c in cases.items():
    with open(os.path.join(td, "cases", n + ".json"), "w") as f: json.dump(c, f, indent=1); f.write("\n")
def sds(v):
    out = {"ir-pat": {"resourceType": "StructureDefinition", "id": "ir-pat", "url": "http://example.org/fhir/StructureDefinition/ir-pat",
        "name": "IrPat", "status": "active", "kind": "resource", "abstract": False, "type": "Patient", "derivation": "constraint",
        "baseDefinition": "http://hl7.org/fhir/StructureDefinition/Patient",
        "differential": {"element": [{"id": "Patient", "path": "Patient"}, {"id": "Patient.name", "path": "Patient.name", "min": 1}]}}}
    for d in ("type", "profile"):
        t = {"code": "Patient"} if d == "type" else {"code": "Patient", "profile": ["http://example.org/fhir/StructureDefinition/ir-pat"]}
        out[f"ir-bundle-{d}"] = {"resourceType": "StructureDefinition", "id": f"ir-bundle-{d}", "url": f"http://example.org/fhir/StructureDefinition/ir-bundle-{d}",
            "name": f"IrBundle{d.title()}", "status": "active", "kind": "resource", "abstract": False, "type": "Bundle", "derivation": "constraint",
            "baseDefinition": "http://hl7.org/fhir/StructureDefinition/Bundle",
            "differential": {"element": [{"id": "Bundle", "path": "Bundle"},
                {"id": "Bundle.entry", "path": "Bundle.entry", "slicing": {"discriminator": [{"type": d, "path": "resource"}], "rules": "closed"}},
                {"id": "Bundle.entry:pat", "path": "Bundle.entry", "sliceName": "pat", "min": 0, "max": "*"},
                {"id": "Bundle.entry:pat.resource", "path": "Bundle.entry.resource", "min": 1, "type": [t]}]}}
    if v:
        for s in out.values(): s["fhirVersion"] = v
    return out
for n, s in sds(None).items():
    with open(os.path.join(td, "profiles", n + ".json"), "w") as f: json.dump(s, f, indent=1); f.write("\n")
core = {"4.0.1": "hl7.fhir.r4.core", "4.3.0": "hl7.fhir.r4b.core", "5.0.0": "hl7.fhir.r5.core"}
for v in core:
    d = os.path.join(work, v); os.makedirs(d, exist_ok=True)
    files = {"package/package.json": {"name": "example.ir", "version": "0.1.0", "fhirVersions": [v], "dependencies": {core[v]: v}}}
    for n, s in sds(v).items(): files[f"package/StructureDefinition-{n}.json"] = s
    with tarfile.open(os.path.join(d, "ir.tgz"), "w:gz") as t:
        for n, c in files.items():
            b = json.dumps(c, indent=1).encode(); ti = tarfile.TarInfo(n); ti.size = len(b); t.addfile(ti, io.BytesIO(b))
print(len(cases), "cases")
