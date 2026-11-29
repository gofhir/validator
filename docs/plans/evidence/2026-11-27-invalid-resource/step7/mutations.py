"""Mutaciones del paso 7 (plan §5) sobre una sola copia del árbol: cada una se aplica, corre los tests del
incremento con -failfast y se revierte. Uso: mutations.py <copia>"""
import json, os, re, subprocess, sys, time
W = sys.argv[1]
TESTS = [
 ("./pkg/validator/", "TestInvalidResource|TestResourceTypeJSONType|TestBrokenResourceTypeNeverAbortsAScopeQuery|TestResolveScopedBrokenTarget|TestScopeOfNonResourceKeepsTheCallersScope"),
 ("./pkg/structural/", "TestNormalize(DropsNonResources|DropsSingletonNonResource|NonResourceWhenEditsFail)"),
 ("./internal/scopeindex/", "TestResolveOfANonResourceIsNotAFailure|TestUnknownResourceType"),
]
CODE = {
 "M1 no se quita en contained": ("pkg/structural/shape.go", "ok && holdsResource && !v.isResource(m) {", "ok && false && holdsResource && !v.isResource(m) {"),
 "M2 no se quita en un elemento simple": ("pkg/structural/shape.go", "} else if m, ok := value.(map[string]any); ok && v.holdsNoResource(resolved, m) {", "} else if m, ok := value.(map[string]any); false && ok && v.holdsNoResource(resolved, m) {"),
 "M3 sin consultar el registro": ("pkg/structural/shape.go", 'return name != "" && v.registry.GetByType(name) != nil', 'return name != ""'),
 "M4 IsResource acepta \"\"": ("pkg/slicematch/slicematch.go", 'name, _ := m[resourceTypeKey].(string)\n\treturn name != ""', '_, ok := m[resourceTypeKey].(string)\n\treturn ok'),
 "M5 diagnostico fuera del filtro": ("pkg/structural/normalize.go", ",\n\t\t\tissue.DiagStructureNoResourceType, issue.DiagStructureResourceTypeWrongJSONType, issue.DiagStructureUnknownResource:", ":"),
 "M6 diagnostico duplicado": ("pkg/structural/normalize.go", "if applied { // else data is as written, and the structural phase reports them on it\n\t\t\t\tn.Issues.AddIssue(is)", "if applied { // else data is as written, and the structural phase reports them on it\n\t\t\t\tn.Issues.AddIssue(is)\n\t\t\t\tn.Issues.AddIssue(is)"),
 "M7 sin reescribir Expression": ("pkg/validator/validator.go", "rewriteExpressions(result, express)", "_ = express"),
 "M8 quita tambien el siguiente": ("pkg/structural/shape.go", "ctx.edits.dropResource(data, key, i, path)", "ctx.edits.dropResource(data, key, i, path)\n\t\t\tctx.edits.dropResource(data, key, i+1, path)"),
 "M9 envuelve sin quitar el contained suelto": ("pkg/structural/shape.go", "if v.holdsNoResource(resolved, m) {\n\t\t\t\tctx.edits.drop(data, key, false)", "if false && v.holdsNoResource(resolved, m) {\n\t\t\t\tctx.edits.drop(data, key, false)"),
 "M10 informa dos veces en el respaldo": ("pkg/structural/normalize.go", "if applied { // else data is as written", "if true { // else data is as written"),
 "M11 reescribe tras un valor mal escrito": ("pkg/structural/normalize.go", "return n.edits.written(path, true)", "return n.edits.written(path, false)"),
 "M12 reescribe los issues ya escritos": ("pkg/validator/validator.go", "\texpress = func(i int, path string) string {\n\t\tif asWritten.has(result.Issues[i]) {\n\t\t\treturn path\n\t\t}", "\texpress = func(i int, path string) string {\n\t\tif false && asWritten.has(result.Issues[i]) {\n\t\t\treturn path\n\t\t}"),
 "M13 hl7Index sin descontar valores": ("pkg/structural/normalize.go", "if d < written && !slices.Contains(a.resources, d) {", "if false && d < written && !slices.Contains(a.resources, d) {"),
 "M16 hl7Index compara con el indice ya descontado (R1)": ("pkg/structural/normalize.go", "\t\tif d < written && !slices.Contains(a.resources, d) {\n\t\t\tshape++", "\t\tif d < written-shape && !slices.Contains(a.resources, d) {\n\t\t\tshape++"),
}
EXP = "pkg/validator/testdata/invalid_resource/expected.json"
def tamper(version):
    def f(d):
        d["renum-num"][version] = [i for i in d["renum-num"][version] if i["kind"] != "constraint:org-1"]
    return f
def drop_case(d): del d["renum-num"]
DATA = {"M14a esperado tocado en 4.0.1": tamper("4.0.1"), "M14b esperado tocado en 4.3.0": tamper("4.3.0"),
        "M14c esperado tocado en 5.0.0": tamper("5.0.0"), "M15 caso quitado del esperado": drop_case}
env = dict(os.environ, GOFLAGS="-count=1")
def run(name):
    t0 = time.time(); killed = []
    for pkg, rx in TESTS:
        r = subprocess.run(["go", "test", pkg, "-run", rx, "-failfast"], cwd=W, env=env, capture_output=True, text=True)
        if r.returncode != 0:
            fails = sorted(set(re.findall(r"--- FAIL: (\S+)", r.stdout))) or [(r.stdout + r.stderr).strip().splitlines()[-1][:120]]
            killed.append(f"{pkg} {fails[:2]}")
    print(f"{name}: {'MUERTA' if killed else 'VIVA'} ({time.time()-t0:.0f}s) {'; '.join(killed)}", flush=True)
for name, (f, old, new) in CODE.items():
    p = os.path.join(W, f); orig = open(p).read()
    if orig.count(old) != 1: print(f"{name}: NO APLICA ({orig.count(old)})", flush=True); continue
    open(p, "w").write(orig.replace(old, new))
    try: run(name)
    finally: open(p, "w").write(orig)
for name, fn in DATA.items():
    p = os.path.join(W, EXP); orig = open(p).read(); d = json.loads(orig); fn(d)
    open(p, "w").write(json.dumps(d, indent=1, sort_keys=True))
    try: run(name)
    finally: open(p, "w").write(orig)
