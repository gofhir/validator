#!/usr/bin/env python3
# Genera README.md de step7/ desde las salidas de los scripts (ninguna cifra a mano). Uso: readme.py [check.txt]
import os, re, sys, glob
H = os.path.dirname(os.path.abspath(__file__))
rd = lambda p: open(os.path.join(H, p)).read().rstrip('\n') if os.path.exists(os.path.join(H, p)) else '(falta: ' + p + ')'
check = sys.argv[1] if len(sys.argv) > 1 else None

out = []
w = out.append
w('# Paso 7: datos variados y mutaciones (plan 2026-12-07-primitive-wrong-json-type)\n')
w('Generado por `readme.py` desde las salidas de los scripts de este directorio. Las rutas son relativas a este directorio;')
w('`S` es el scratchpad (`.../scratchpad/step7`) con `main/` (git archive de HEAD), `branch/` (rsync del worktree) y `prog/`.\n')

w('## 1. Equivalencia con main en los ejemplos oficiales (plan §3)\n')
w('Reproducir: `./equiv.sh $S` (compila `program/main.go` en `main` y en la rama, vuelca los issues por archivo de R4, R4B y R5).\n')
w('```\n' + rd('counts.txt') + '\n```\n')
w('SHA-256 de los volcados (`dumps.sha256`):\n')
w('```\n' + rd('dumps.sha256') + '\n```\n')
w('Diferencias (`diff-files.txt`, `<` solo en main, `>` solo en la rama):\n')
w('```\n' + rd('diff-files.txt') + '\n```\n')

w('Clasificación: la única diferencia es `Observation-decimal.json` en R5, donde main informaba `TYPE_INVALID_FORMAT` para los decimales `1e+16` y `-1e+245` (valores numéricos del ejemplo oficial, que HL7 acepta) por la `}` de más de la regex de `decimal` en R5; la errata de `pkg/registry/errata.go` (plan §11) la corrige. Ningún ejemplo oficial tiene un primitivo mal tipado: `TYPE_WRONG_JSON_TYPE` es 0 en main y en la rama (columna `TYPE_WRONG_JSON_TYPE` de `counts.txt`).\n')
w('## 2. Casos de la puerta (plan §3)\n')
w('Reproducir: `./gate.sh $S` (CLI de cada árbol, `-package ihe.iti.mhd#4.2.5`, solo errores).\n')
w('main:\n```\n' + rd('gate-main.txt') + '\n```\nrama:\n```\n' + rd('gate-branch.txt') + '\n```\n')

w('Lectura: en `mut-type-000` y `-004` la rama da solo el error de tipo (sin `SLICING_NO_MATCH` ni `SLICING_CARDINALITY_MIN`, como HL7). En `mut-type-013` HL7 da `NotSlice` porque `Identifier.system` relativo rompe `DT_Identifier_System`; gofhir no tiene esa regla (ni con el valor bien tipado), así que la rama no da ni `DT_Identifier_System` ni el `NotSlice` que se sigue de él: el criterio de §3 «con `DT_Identifier_System` donde HL7 lo da» no se cumple, por una regla ajena al incremento.\n')
w('## 3. Metamórficos (plan §4.4)\n')
w('Reproducir: `go test ./pkg/validator/ -run \'MetamorphicKeyOrder|MetamorphicUnknownExtension|PrimitiveWrongJSONTypeMetamorphic\' -count=1 -v`\n')
w('```\n' + rd('metamorphic.txt') + '\n```\n')

w('## 4. Fuzz (plan §4.6)\n')
w('Reproducir: `./fuzz.sh 120` (desde el worktree; `PWFUZZ_VERSION` fija la versión).\n')
w('```\n' + rd('fuzz-summary.txt') + '\n```\n')
for v in ('4.0.1', '4.3.0', '5.0.0'):
    p = os.path.join(H, f'fuzz-{v}.log')
    if os.path.exists(p):
        last = [l for l in open(p).read().splitlines() if l.startswith('fuzz: elapsed')]
        w(f'- {v}: `{last[-1] if last else "?"}`')
w('')

w('## 5. Mutaciones (plan §5 y rondas)\n')
w('Reproducir: `python3 run.py <worktree> $S [Mnn ...]` (copia en `$S/mut-copy`; parche y log por mutación en `mutations/`).\n')
w('```\n' + rd('mutations/result.txt') + '\n```\n')
res = rd('mutations/result.txt').splitlines()
w('Sobrevivientes de la primera corrida y su endurecimiento (`mutations/survivors.txt`):\n\n```\n' + rd('mutations/survivors.txt') + '\n```\n')
killed = sum(1 for l in res if ' KILLED' in l)
w(f'Total: {len(res)} mutaciones, {killed} muertas.\n')

w('## 6. Costo\n')
w('Reproducir: `./perf.sh $S 6` (intercalado main/rama, `/usr/bin/time -l`).\n')
w('```\n' + rd('perf.txt') + '\n```\n')

w('## `make check`\n')
if check and os.path.exists(check):
    t = open(check).read().splitlines()
    w('Reproducir: `GOTOOLCHAIN=go1.25.13 make check` en el worktree. Últimas líneas:\n')
    w('```\n' + '\n'.join(t[-25:]) + '\n```\n')
    tp = check.replace('check.txt', 'check-tests.txt')
    if os.path.exists(tp):
        t2 = open(tp).read().splitlines()
        w('Pruebas del `make check` ejecutadas aparte (`go test -race -short ./...` y `DoesNotAllocate`), porque el lint corta `make`:\n')
        w('```\n' + '\n'.join(l for l in t2 if not l.startswith('ok') ) + '\n```\n')
        w(f"Paquetes `ok`: {sum(1 for l in t2 if l.startswith('ok'))}\n")
open(os.path.join(H, 'README.md'), 'w').write('\n'.join(out) + '\n')
print('README.md written')
