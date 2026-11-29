"""Mutaciones del paso 7 (plan §5) sobre una sola copia del árbol: cada una se aplica, corre los tests del
incremento con -failfast, en el orden más barato, y se revierte. Uso: mutations.py <copia>"""
import os, subprocess, sys, time
W = sys.argv[1]
TESTS = [
 ("./internal/bundleref/", "TestIndex|TestNewClassifier"),
 ("./internal/scopeindex/", "TestAdoptEntry"),
 ("./pkg/structural/", "TestLostResource"),
 ("./pkg/constraint/", "TestResolveFromBrokenEntry"),
 ("./pkg/validator/", "TestInvalidResource"),
]
CODE = {
 "M1 LostResource siempre falso": ("pkg/structural/normalize.go", "\treturn l.typeName, ok\n}", "\treturn l.typeName, false && ok\n}"),
 "M2 el clasificador no mira los objetos que quedan": ("internal/bundleref/bundleref.go", "ok && !reg.IsResource(m) {", "ok && false && !reg.IsResource(m) {"),
 "M3 la API directa sin clasificador": ("pkg/reference/reference.go", "ctx = v.defaultClassifier(ctx)", "_ = ctx"),
 "M4 el tipo del destino es el de la URL": ("pkg/reference/reference.go", "\tif t, lost := rc.lostType(target); resolved && lost {\n", "\tif _, lost := rc.lostType(target); resolved && lost {\n\t\tt := v.extractResourceType(refStr)\n"),
 "M5 OfVersion acepta el destino vacio": ("internal/bundleref/bundleref.go", "\tif version == \"\" {\n\t\treturn true", "\tif version == \"\" || len(resource) == 0 {\n\t\treturn true"),
 "M6 Not_Local con el destino vacio": ("pkg/reference/reference.go", "if _, found := rc.urnType(refStr); !found {", "if t, found := rc.urnType(refStr); !found || t == \"\" {"),
 "M7 la agregacion sin el destino vacio": ("pkg/reference/reference.go", "if _, found := resolveTarget(refStr, rc); !fragment && found {", "if t, found := resolveTarget(refStr, rc); !fragment && found && len(t) > 0 {"),
 "M8 el destino vacio fuera de byFullURL": ("internal/bundleref/bundleref.go", "\t\t\t\tx.byFullURL[u] = append(x.byFullURL[u], target)\n", ""),
 "M9 una entry sin resource es rota": ("internal/bundleref/bundleref.go", "\t\tif m, ok := holder[key].(map[string]any); ok && !reg.IsResource(m) {", "\t\tif _, has := holder[key]; !has {\n\t\t\treturn declared(), true\n\t\t}\n\t\tif m, ok := holder[key].(map[string]any); ok && !reg.IsResource(m) {"),
 "M10 el arreglo de un elemento que no se repite es un recurso perdido": ("pkg/structural/shape.go", "\t\tv.reportShape(primitive, key, foundArray, path, result)\n\t\tctx.edits.drop(data, key, primitive)", "\t\tv.reportShape(primitive, key, foundArray, path, result)\n\t\tctx.edits.drop(data, key, primitive)\n\t\tctx.edits.lose(data, key, resolved.resolvedType)"),
 "M11 sin comprobar la conformidad del destino vacio": ("pkg/reference/reference.go", "\tif target != nil {\n\t\tv.checkTargetConformance(", "\tif len(target) > 0 {\n\t\tv.checkTargetConformance("),
 "M12 el destino vacio sin Scope": ("internal/scopeindex/scopeindex.go", "\tx.adopted[key(target)] = scope", "\t_ = scope"),
 "M13 el tipo declarado no llega a constraint": ("pkg/constraint/constraint.go", "\treturn opts.ResourceType", "\treturn \"\""),
 "M14 lostTypeOf vacio": ("pkg/validator/slicematch.go", "\ttypeName, _ := bundleref.IndexOf(ctx, scope.Container).LostType(data)\n\treturn typeName", "\t_ = bundleref.IndexOf(ctx, scope.Container)\n\treturn \"\""),
 "M15 IsResource sin el registro": ("pkg/registry/registry.go", "return name != \"\" && r.GetByType(name) != nil", "return name != \"\""),
 "M16 sin registrar el elemento que no se repite": ("pkg/structural/shape.go", "\t\tctx.edits.drop(data, key, false)\n\t\tctx.edits.lose(data, key, resolved.resolvedType)", "\t\tctx.edits.drop(data, key, false)"),
 "M17 sin registrar el que se repite escrito como objeto": ("pkg/structural/shape.go", "\t\t\t\tctx.edits.lose(data, key, resolved.resolvedType)", ""),
 "M18 tipo declarado vacio en el clasificador de la API directa": ("internal/bundleref/bundleref.go", "\t\t\treturn def.Type[0].Code", "\t\t\treturn \"\""),
 # Ronda 1 del code review: el caché de índices no depende del orden de los consumidores ni de la llamada.
 "M19 la clave del cache sin el clasificador (R1-1)": ("internal/bundleref/bundleref.go", "classifier: classifierBoxFrom(ctx)}", "classifier: nil}"),
 "M20 sin adoptar en un acierto del cache (R1-2)": ("internal/bundleref/bundleref.go", "fuera del almacén.\n\tx.offer(adopt)", "fuera del almacén.\n\tif !ok {\n\t\tx.offer(adopt)\n\t}"),
 # Ronda 2: una sola entrega por índice de Scopes.
 "M21 entrega en cada consulta (R2-1)": ("internal/bundleref/bundleref.go", "if _, done := x.served[adopt]; done {", "if _, done := x.served[adopt]; false && done {"),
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
