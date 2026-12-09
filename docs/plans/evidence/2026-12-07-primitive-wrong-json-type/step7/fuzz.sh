#!/bin/bash
# Parte 4: FuzzNormalizeWrongJSONType, 2 minutos por versión (plan §4.6). Uso: fuzz.sh [segundos por versión] (desde el worktree)
T=${1:-120}; E=$(cd "$(dirname "$0")" && pwd); cd "$E/../../../../.."
for v in 4.0.1 4.3.0 5.0.0; do
  PWFUZZ_VERSION=$v go test ./pkg/validator/ -run '^$' -fuzz '^FuzzNormalizeWrongJSONType$' -fuzztime ${T}s > $E/fuzz-$v.log 2>&1
  echo "$v exit=$? $(grep -c 'FAIL' $E/fuzz-$v.log) FAIL lines; $(tail -3 $E/fuzz-$v.log | head -1)"
done
