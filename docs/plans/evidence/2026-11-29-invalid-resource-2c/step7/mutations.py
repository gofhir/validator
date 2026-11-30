"""Mutaciones del paso 7 (plan §5) sobre una sola copia del árbol: cada una se aplica, corre los tests del
incremento con -failfast, en el orden más barato, y se revierte. Uso: mutations.py <copia>"""
import json, os, subprocess, sys, time
W = sys.argv[1]
TESTS = [
 ("./pkg/validator/", "TestInvalidResource"),
 ("./pkg/structural/", "TestNormalize|TestLostResource"),
 ("./pkg/registry/", "TestDom3"),
]
R5 = json.load(open(os.path.expanduser("~/.fhir/packages/hl7.fhir.r5.core#5.0.0/package/StructureDefinition-DomainResource.json")))
R5DOM3 = next(c["expression"] for e in R5["snapshot"]["element"] for c in e.get("constraint", []) if c["key"] == "dom-3")
ERR = "pkg/registry/errata.go"; TEST = "pkg/validator/invalid_resource_2c_test.go"
CODE = {
 "M1 sin la errata": (ERR, "\tfhirVersion: fhirR4,\n\tpublished:   `contained.where((('#'", "\tfhirVersion: \"0.0\",\n\tpublished:   `contained.where((('#'"),
 "M2 la errata también en R5": (ERR, '\tsource:      "hl7.fhir.r4b.core#4.3.0 StructureDefinition/DomainResource, dom-3",\n}}',
   '\tsource:      "hl7.fhir.r4b.core#4.3.0 StructureDefinition/DomainResource, dom-3",\n}, {\n\tfhirVersion: fhirR5,\n\tpublished:   ' + json.dumps(R5DOM3) + ',\n\tcorrected:   ' + json.dumps(R5DOM3.replace("contained.where(((", "contained.where((((id.exists() and ").replace(") or descendants().where(reference", ")) or descendants().where(reference", 1)) + ',\n}}'),
 "M3 la errata con el published cambiado": (ERR, "published:   `contained.where((('#'+id in", "published:   `contained.where((('#' + id in"),
 "M4 la rama del uri devuelta a canonical": (ERR, "descendants().where(as(uri) = '#').exists()).not()", "descendants().where(as(canonical) = '#').exists()).not()"),
 "M5 el oráculo cuenta RES_ID_Missing": (TEST, 'case "resource-type", "empty-object",', 'case "res-id-missing", "resource-type", "empty-object",'),
 "M6 el oráculo no empareja huérfanos": (TEST, '\t\treturn "orphan", expr\n', '\t\treturn kind, expr\n'),
 "M7 el roto se quita, como en el 2a": ("pkg/structural/normalize.go", "\tif !slices.Contains(x.replace, i) {\n\t\tx.replace = append(x.replace, i)", "\tif !slices.Contains(x.drop, i) {\n\t\tx.drop = append(x.drop, i)"),
 "M8 el nodo calza en el slice de un tipo concreto": ("pkg/slicematch/path.go", "if declared := w.declaredResource(node.Def); declared != \"\" {", "if declared := \"\"; declared != \"\" {"),
 "M8b el nodo no calza en ningún slice": ("pkg/slicematch/path.go", "if declared := w.declaredResource(node.Def); declared != \"\" {\n\t\t\t\treturn declared", "if declared := w.declaredResource(node.Def); declared != \"\" {\n\t\t\t\treturn \"NoSuchType\""),
 "M8c conformer.check sin el tipo declarado": ("pkg/validator/slicematch.go", 'rt == "" && declared != "" && declared != profile.Type {', 'false && declared != profile.Type {'),
 "M9 la fase estructural no salta el nodo": ("pkg/structural/structural.go", "\treturn c.placeholder != nil && c.placeholder(m)", "\treturn false"),
 "M9b se salta también un {} escrito": ("pkg/structural/structural.go", "\treturn c.placeholder != nil && c.placeholder(m)", "\treturn len(m) == 0 || (c.placeholder != nil && c.placeholder(m))"),
 # Code review R1, hallazgo 2: el {} escrito en una posición que no se repite no registra su tipo declarado.
 "Ma el {} suelto sin tipo declarado": ("pkg/structural/shape.go", "\t\tif v.registry.HoldsResource(resolved.elemDef) {\n\t\t\tctx.edits.emptyResource(m, resolved.resolvedType)", "\t\tif false {\n\t\t\tctx.edits.emptyResource(m, resolved.resolvedType)"),
 # Code review R1, hallazgo 1: el test de la diferencia de NotAllowed tiene que ver lo que HL7 dice.
 "Mb el test de NotAllowed no busca": (TEST, 'if strings.Contains(is.Kind, "NotAllowed") {', 'if strings.Contains(is.Kind, "NoSuchKind") {'),
 "M10 el nodo toma el id del roto": ("pkg/structural/normalize.go", "\tnode := func() map[string]any {\n\t\tm := map[string]any{}", "\tnode := func() map[string]any {\n\t\tm := map[string]any{\"id\": \"c1\"}"),
}
def run_tests():
    for pkg, rx in TESTS:
        t0 = time.time()
        p = subprocess.run(["go", "test", pkg, "-run", rx, "-count=1", "-failfast"], cwd=W, capture_output=True, text=True)
        if p.returncode != 0:
            first = next((l.strip() for l in p.stdout.splitlines() if "--- FAIL" in l or "build failed" in l or l.startswith("#")), p.stdout.strip()[-120:])
            return f"killed by {pkg} ({first[:110]}) {time.time()-t0:.0f}s"
    return "SURVIVED"
for name, (f, old, new) in CODE.items():
    path = os.path.join(W, f); src = open(path).read()
    if src.count(old) != 1:
        print(f"{name}: SNIPPET NOT UNIQUE ({src.count(old)})", flush=True); continue
    open(path, "w").write(src.replace(old, new))
    try:
        print(f"{name}: {run_tests()}", flush=True)
    finally:
        open(path, "w").write(src)
# M11: expected.json sin un issue (el primer card-max de un caso)
path = os.path.join(W, "pkg/validator/testdata/invalid_resource_2c/expected.json"); src = open(path).read()
d = json.loads(src); case = "p-max-num-and-valid"
d[case]["4.0.1"] = [i for i in d[case]["4.0.1"] if not i["kind"].startswith("card-max")]
open(path, "w").write(json.dumps(d, indent=1, sort_keys=True) + "\n")
try:
    print(f"M11 expected.json sin un issue: {run_tests()}", flush=True)
finally:
    open(path, "w").write(src)
