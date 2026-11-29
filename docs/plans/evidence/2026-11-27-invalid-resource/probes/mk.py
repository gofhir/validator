import json, os, sys, tarfile, io
out = sys.argv[1]
U = "urn:uuid:"
ids = ["11111111-1111-4111-8111-11111111111%d" % i for i in range(10)]
def pat(extra=None):
    p = {"resourceType": "Patient", "id": "p1", "name": [{"family": "X"}]}
    if extra: p.update(extra)
    return p
BROKEN = {"missing": None, "num": 5, "empty": "", "obj": {"a": 1}, "unknown": "Foo"}
def broken(kind, rid="c1"):
    r = {"id": rid, "name": "Org"}
    if BROKEN[kind] is not None or kind != "missing":
        if kind != "missing": r["resourceType"] = BROKEN[kind]
    return r
cases = {}
for k in BROKEN:
    # contenido roto referenciado desde el contenedor
    cases[f"c-ref-{k}"] = pat({"contained": [broken(k)], "managingOrganization": {"reference": "#c1"}})
    # contenido roto sin referencia y sin id
    b = broken(k); b.pop("id")
    cases[f"c-orphan-{k}"] = pat({"contained": [b]})
    # entry rota referenciada desde otra entry
    cases[f"b-ref-{k}"] = {"resourceType": "Bundle", "id": "b1", "type": "collection", "entry": [
        {"fullUrl": U + ids[0], "resource": broken(k)},
        {"fullUrl": U + ids[1], "resource": pat({"managingOrganization": {"reference": U + ids[0]}})}]}
    # entry rota con el perfil de Bundle con slicing (type y profile)
    for disc in ("type", "profile"):
        cases[f"s-{disc}-{k}"] = {"resourceType": "Bundle", "id": "b1", "type": "collection",
            "meta": {"profile": [f"http://example.org/fhir/StructureDefinition/ir-bundle-{disc}"]},
            "entry": [{"fullUrl": U + ids[0], "resource": broken(k)},
                      {"fullUrl": U + ids[1], "resource": pat()}]}
# entry sin resource (bdl-5 en su forma pura) y entry con resource vacío
cases["b-noresource"] = {"resourceType": "Bundle", "id": "b1", "type": "collection", "entry": [{"fullUrl": U + ids[0]}]}
cases["b-emptyresource"] = {"resourceType": "Bundle", "id": "b1", "type": "collection", "entry": [{"fullUrl": U + ids[0], "resource": {}}]}
for v in ("4.0.1", "4.3.0", "5.0.0"):
    d = os.path.join(out, v, "cases"); os.makedirs(d, exist_ok=True)
    for n, c in cases.items():
        json.dump(c, open(os.path.join(d, n + ".json"), "w"), indent=1)
    core = {"4.0.1": "hl7.fhir.r4.core", "4.3.0": "hl7.fhir.r4b.core", "5.0.0": "hl7.fhir.r5.core"}[v]
    files = {"package/package.json": {"name": "example.ir", "version": "0.1.0", "fhirVersions": [v], "dependencies": {core: v}}}
    files["package/StructureDefinition-ir-pat.json"] = {"resourceType": "StructureDefinition", "id": "ir-pat",
        "url": "http://example.org/fhir/StructureDefinition/ir-pat", "name": "IrPat", "status": "active", "kind": "resource",
        "abstract": False, "type": "Patient", "fhirVersion": v, "derivation": "constraint",
        "baseDefinition": "http://hl7.org/fhir/StructureDefinition/Patient",
        "differential": {"element": [{"id": "Patient", "path": "Patient"}, {"id": "Patient.name", "path": "Patient.name", "min": 1}]}}
    for disc in ("type", "profile"):
        sl = {"id": "Bundle.entry:pat", "path": "Bundle.entry", "sliceName": "pat", "min": 0, "max": "*"}
        res = {"id": "Bundle.entry:pat.resource", "path": "Bundle.entry.resource", "min": 1,
               "type": [{"code": "Patient"} if disc == "type" else {"code": "Patient", "profile": ["http://example.org/fhir/StructureDefinition/ir-pat"]}]}
        files[f"package/StructureDefinition-ir-bundle-{disc}.json"] = {"resourceType": "StructureDefinition", "id": f"ir-bundle-{disc}",
            "url": f"http://example.org/fhir/StructureDefinition/ir-bundle-{disc}", "name": f"IrBundle{disc.title()}", "status": "active",
            "kind": "resource", "abstract": False, "type": "Bundle", "fhirVersion": v, "derivation": "constraint",
            "baseDefinition": "http://hl7.org/fhir/StructureDefinition/Bundle",
            "differential": {"element": [{"id": "Bundle", "path": "Bundle"},
                {"id": "Bundle.entry", "path": "Bundle.entry", "slicing": {"discriminator": [{"type": disc, "path": "resource"}], "rules": "closed"}},
                sl, res]}}
    tgz = os.path.join(out, v, "ir.tgz")
    with tarfile.open(tgz, "w:gz") as t:
        for n, c in files.items():
            b = json.dumps(c, indent=1).encode(); ti = tarfile.TarInfo(n); ti.size = len(b); t.addfile(ti, io.BytesIO(b))
    print(v, len(cases))
