#!/bin/bash
# Parte 2: casos de la puerta (plan §3) con main y la rama, con ihe.iti.mhd#4.2.5. Uso: gate.sh <scratch step7>
# Requiere los CLI de $S/prog (cli-main, cli-branch): go build -o $S/prog/cli-<t> ./cmd/gofhir-validator en cada árbol.
S=${1:?scratch}; E=$(cd "$(dirname "$0")" && pwd); G=$E/../probes/gate-cases
for t in main branch; do
  for f in $G/*.json; do
    echo "== $(basename $f)"
    $S/prog/cli-$t -version 4.0.1 -package ihe.iti.mhd#4.2.5 -no-download -tx n/a -output json $f 2>/dev/null | python3 -c "
import sys,json
d=json.load(sys.stdin)
for r in d:
    e=[i for i in r['issues'] if i['severity']=='error']
    for i in sorted(e,key=lambda i:(i['expression'] or [''])[0]+i['diagnostics']):
        print('  ',','.join(i.get('expression') or []),'|',i['diagnostics'][:150])
    print('   errors=%d warnings=%d'%(r['errors'],r['warnings']))
"
  done > $E/gate-$t.txt
done
echo '--- main'; cat $E/gate-main.txt; echo '--- branch'; cat $E/gate-branch.txt
