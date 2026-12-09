#!/usr/bin/env python3
# Paso 7 (plan §5 y rondas 1 a 3): mutaciones del incremento «primitivo con el tipo JSON equivocado».
# Cada mutación es una edición mínima en una COPIA del worktree (nunca en el worktree); se guarda como parche, se corren
# primero los tests dirigidos y, si sobrevive, los paquetes completos.
# Uso: run.py <worktree> <scratch step7> [Mnn ...]    (sin nombres: todas)
# Salida: mutations/<M>.patch, <M>.log, <M>-full.log (si sobrevivió) y mutations/result.txt (una línea por mutación).
import os, re, shutil, subprocess, sys, difflib

W = os.path.abspath(sys.argv[1])
S = os.path.abspath(sys.argv[2])
only = sys.argv[3:]
HERE = os.path.dirname(os.path.abspath(__file__))
OUT = os.path.join(HERE, 'mutations')
COPY = os.path.join(S, 'mut-copy')
os.makedirs(OUT, exist_ok=True)

RUN = r'PrimitiveWrongJSONType|NormalizeWrongJSONType|ADR006|JSONKind|ValidateSinglePrimitive|RegexErrat|DecimalRegex'
PKGS = ['./pkg/validator/', './pkg/structural/', './pkg/primitive/', './pkg/registry/']

SHAPE = 'pkg/structural/shape.go'
NORM = 'pkg/structural/normalize.go'
PRIM = 'pkg/primitive/primitive.go'
KIND = 'pkg/primitive/jsonkind.go'
ERR = 'pkg/registry/errata.go'
SLICE = 'pkg/validator/slicematch.go'

REPORT = 'n.Issues.AddErrorWithID(issue.DiagTypeWrongJSONType, map[string]any{"expected": c.kind}, c.path)'

CONFORMER_HELPER = '''

// coercedIn dice si algún valor del subárbol v fue coaccionado (mutación M7: el conformer cuenta el error de tipo).
func coercedIn(n interface {
	Coerced(map[string]any, string, int) bool
}, v any) bool {
	m, ok := v.(map[string]any)
	if !ok {
		return false
	}
	for k, x := range m {
		if arr, ok := x.([]any); ok {
			for i, it := range arr {
				if n.Coerced(m, k, i) || coercedIn(n, it) {
					return true
				}
			}
			continue
		}
		if n.Coerced(m, k, -1) || coercedIn(n, x) {
			return true
		}
	}
	return false
}
'''

# nombre -> (descripción, [(archivo, viejo, nuevo)], [(archivo, texto a agregar al final)])
M = {
    'M1': ('no coaccionar: el valor queda como estaba',
           [(SHAPE, 'ctx.edits.pending = append(ctx.edits.pending, c)', '_ = c')], []),
    'M2': ('coaccionar e informar el error de tipo dos veces',
           [(NORM, '\t\t\t\t' + REPORT + '\n',
             '\t\t\t\t' + REPORT + '\n\t\t\t\t' + REPORT + '\n')], []),
    'M3': ('el texto de un número pasa por float64 (1.50 -> "1.5", un número grande en notación e)',
           [(NORM, 'case json.Number:\n\t\ttext = string(t)',
             'case json.Number:\n\t\tf, _ := t.Float64()\n\t\ttext = strconv.FormatFloat(f, \'g\', -1, 64)')], []),
    'M4': ('"true" en un boolean sin pasar a booleano',
           [(NORM, 'if b, err := strconv.ParseBool(text); wasString && err == nil && text == strconv.FormatBool(b) {',
             'if b, err := strconv.ParseBool(text); false && wasString && err == nil && text == strconv.FormatBool(b) {')], []),
    'M5': ('el error de formato se reemplaza por el de tipo JSON',
           [(PRIM, '\t// For string-based types, validate regex pattern\n',
             '\tif coerced && actualType != expectedType {\n'
             '\t\tresult.AddErrorWithID(issue.DiagTypeWrongJSONType, map[string]any{"expected": jsonTypeName(expectedType)}, fhirPath)\n'
             '\t\treturn\n\t}\n\t// For string-based types, validate regex pattern\n')], []),
    'M6': ('Coerced siempre falsa',
           [(NORM, 'if n == nil || parent == nil || len(n.coerced) == 0 {', 'if true {')], []),
    'M7': ('el conformer cuenta el error de tipo (un subárbol con valores coaccionados no calza)',
           [(SLICE, '\treturn result.ErrorCount() == 0\n}\n\n// lostTypeOf',
             '\treturn result.ErrorCount() == 0 && !coercedIn(normalizedIn(ctx), data)\n}\n\n// lostTypeOf')],
           [(SLICE, CONFORMER_HELPER)]),
    'M8': ('un borrado no gana sobre la coerción (§9.2)',
           [(NORM, 'if x != nil && (x.dropped || x.replaced || x.wrapped',
             'if false && x != nil && (x.dropped || x.replaced || x.wrapped')], []),
    'M9': ('el índice del sobreviviente es el original y no el final',
           [(NORM, '\t\t\tc.final -= at\n', '\t\t\tc.final -= at * 0\n')], []),
    'M10': ('"+2" no se escribe en su forma canónica (§10)',
            [(NORM, 'lit := strings.TrimPrefix(text, "+")', 'lit := text')], []),
    'M11': ('el gemelo exacto pierde la escala de decimal (§9.1)',
            [(NORM, 'c.parsedValue, c.exactValue = f, json.Number(lit)', 'c.parsedValue, c.exactValue = f, f')], []),
    'M12': ('JSONKind con integer64 -> number',
            [(KIND, '"id", "instant", "integer64", "markdown"', '"id", "instant", "markdown"'),
             (KIND, 'case typeInteger, typeDecimal, typePositiveInt, typeUnsignedInt:',
              'case typeInteger, typeDecimal, typePositiveInt, typeUnsignedInt, "integer64":')], []),
    'M13': ('quitar la errata de regex (§11)',
            [(ERR, 'for _, er := range regexErrata {', 'for _, er := range []regexErratum(nil) {')], []),
    'M14': ('informar TYPE_WRONG_JSON_TYPE aun si apply falla',
            [(NORM, '\tn.placeholders = ctx.edits.placeholders // apply los pone',
              '\tif !applied {\n\t\tfor _, c := range survivors {\n\t\t\t' + REPORT + '\n\t\t}\n\t}\n'
              '\tn.placeholders = ctx.edits.placeholders // apply los pone')], []),
    'M15': ('settle no mira los ancestros del padre de la coerción (§12, R1-1)',
            [(NORM, 'if reached != nil && !reached[reflect.ValueOf(c.parent).Pointer()] {',
              'if false && reached != nil && !reached[reflect.ValueOf(c.parent).Pointer()] {')], []),
    # adicionales (no estaban en la lista): la identidad de la marca y los ítems de un arreglo
    'E1': ('la marca de coerción ignora el índice (siempre -1)',
           [(NORM, 'n.coerced[coerceKey{reflect.ValueOf(c.parent).Pointer(), c.key, c.final}] = c.parent',
             'n.coerced[coerceKey{reflect.ValueOf(c.parent).Pointer(), c.key, -1}] = c.parent')], []),
    'E2': ('los ítems de un arreglo primitivo no se anotan',
           [(SHAPE, '\t\t\tif primitive {\n\t\t\t\tv.noteJSONKind(data, key, i, item,',
             '\t\t\tif false && primitive {\n\t\t\t\tv.noteJSONKind(data, key, i, item,')], []),
    'E3': ('un booleano escrito donde va un string no se coacciona a "true"/"false"',
           [(NORM, '\tcase bool:\n\t\ttext = strconv.FormatBool(t)', '\tcase bool:\n\t\ttext = "x"')], []),
}


def sh(cmd, cwd, log=None, timeout=3600):
    p = subprocess.run(cmd, cwd=cwd, shell=True, capture_output=True, text=True, timeout=timeout,
                       env=dict(os.environ, GOFLAGS='-mod=mod' if False else ''))
    out = p.stdout + p.stderr
    if log:
        open(log, 'w').write(out)
    return p.returncode, out


def restore(files):
    for f in files:
        shutil.copy2(os.path.join(W, f), os.path.join(COPY, f))


def verdict(rc, out):
    if rc == 0:
        return 'pass', ''
    if '[build failed]' in out or 'build failed' in out or re.search(r'\.go:\d+:\d+: ', out) and '--- FAIL' not in out and 'FAIL\t' not in out:
        return 'build', ''
    fails = re.findall(r'--- FAIL: (\S+)', out)
    top = [f for f in fails if '/' not in f]
    return 'fail', (top[0] if top else (fails[0] if fails else 'panic/timeout'))


def main():
    os.makedirs(COPY, exist_ok=True)
    sh(f"rsync -a --delete --exclude .git --exclude corpusrun --exclude hl7diff --exclude zstep7 '{W}/' '{COPY}/'", S)
    lines = []
    res_path = os.path.join(OUT, 'result.txt')
    prev = {}
    if only and os.path.exists(res_path):
        for l in open(res_path):
            prev[l.split()[0]] = l.rstrip('\n')
    # línea base: el árbol sin mutar pasa los tests dirigidos
    rc, out = sh(f"go test {' '.join(PKGS)} -run '{RUN}' -failfast -count=1", COPY, os.path.join(OUT, 'baseline.log'))
    if rc != 0:
        sys.exit('the unmutated copy fails the targeted tests: see mutations/baseline.log')
    for name, (desc, edits, appends) in M.items():
        if only and name not in only:
            continue
        files = sorted({f for f, _, _ in edits} | {f for f, _ in appends})
        restore(files)
        for f in files:
            src = open(os.path.join(COPY, f), encoding='utf-8').read()
            new = src
            for ff, old, rep in edits:
                if ff != f:
                    continue
                if new.count(old) != 1:
                    sys.exit(f'{name}: the text to mutate occurs {new.count(old)} times in {f}: {old!r}')
                new = new.replace(old, rep)
            for ff, add in appends:
                if ff == f:
                    new += add
            open(os.path.join(COPY, f), 'w', encoding='utf-8').write(new)
        # parche (contra el worktree)
        patch = ''
        for f in files:
            a = open(os.path.join(W, f), encoding='utf-8').read().splitlines(keepends=True)
            b = open(os.path.join(COPY, f), encoding='utf-8').read().splitlines(keepends=True)
            patch += ''.join(difflib.unified_diff(a, b, 'a/' + f, 'b/' + f))
        open(os.path.join(OUT, name + '.patch'), 'w').write(patch)
        rc, out = sh(f"go test {' '.join(PKGS)} -run '{RUN}' -failfast -count=1", COPY, os.path.join(OUT, name + '.log'))
        v, first = verdict(rc, out)
        if v == 'fail':
            line = f'{name} KILLED targeted by {first} | {desc}'
        elif v == 'build':
            line = f'{name} INVALID (does not compile) | {desc}'
        else:
            rc2, out2 = sh(f"go test {' '.join(PKGS)} -short -count=1 -failfast", COPY, os.path.join(OUT, name + '-full.log'))
            v2, first2 = verdict(rc2, out2)
            line = (f'{name} KILLED only by the full packages ({first2}) | {desc}' if v2 == 'fail'
                    else f'{name} SURVIVED targeted and full | {desc}')
        restore(files)
        prev[name] = line
        print(line, flush=True)
    with open(res_path, 'w') as fh:
        for name in M:
            if name in prev:
                fh.write(prev[name] + '\n')


main()
