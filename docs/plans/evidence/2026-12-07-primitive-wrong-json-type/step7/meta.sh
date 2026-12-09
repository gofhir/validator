#!/bin/bash
# Parte 3: metamórficos (desde el worktree). Escribe metamorphic.txt con el conteo por test.
E=$(cd "$(dirname "$0")" && pwd); cd "$E/../../../../.."
go test ./pkg/validator/ -run 'MetamorphicKeyOrder|MetamorphicUnknownExtension|PrimitiveWrongJSONTypeMetamorphic' -count=1 -v > $E/metamorphic.raw 2>&1
python3 - $E/metamorphic.raw > $E/metamorphic.txt <<'PY'
import re,sys,collections
c=collections.Counter(); t=open(sys.argv[1]).read()
for l in t.splitlines():
    m=re.match(r'\s*--- (PASS|FAIL|SKIP): (Test\w+)/',l)
    if m: c[(m.group(2),m.group(1))]+=1
for (n,r),k in sorted(c.items()): print(f'{n}: {r} x{k}')
print(t.strip().splitlines()[-1])
PY
rm -f $E/metamorphic.raw; cat $E/metamorphic.txt
