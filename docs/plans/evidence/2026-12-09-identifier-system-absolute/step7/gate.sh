#!/bin/bash
# Part 2: the MHD gate cases with main and the branch, with ihe.iti.mhd#4.2.5. Usage: gate.sh <scratch>
# Needs $S/prog/cli-{main,branch} (go build -o $S/prog/cli-<t> ./cmd/gofhir-validator in each tree).
# gate-cases/: the 5 files HL7 gives Type_Specific_Checks_DT_Identifier_System in (2026-12-04-mhd-gate-rerun) plus 3 controls.
S=${1:?scratch}; E=$(cd "$(dirname "$0")" && pwd); G=$E/gate-cases
for t in main branch; do
  for f in $G/*.json; do
    echo "== $(basename $f)"
    $S/prog/cli-$t -version 4.0.1 -package ihe.iti.mhd#4.2.5 -no-download -tx n/a -output json $f 2>/dev/null | python3 -I -c "
import sys,json
d=json.load(sys.stdin)
for r in d:
    e=[i for i in r['issues'] if i['severity']=='error']
    for i in sorted(e,key=lambda i:(i['expression'] or [''])[0]+i['diagnostics']):
        print('  ',','.join(i.get('expression') or []),'|',i['diagnostics'][:110])
    print('   errors=%d warnings=%d'%(r['errors'],r['warnings']))
"
  done > $E/gate-$t.txt
done
python3 -I - $E <<'PY'
import json,sys,re
E=sys.argv[1]
hl7=json.load(open(E+'/gate-oracle-hl7.json'))
def load(t):
    d={};cur=None
    for l in open(f'{E}/gate-{t}.txt'):
        l=l.rstrip('\n')
        if l.startswith('== '): cur=l[3:]; d[cur]=[]
        else: d[cur].append(l)
    return d
m,b=load('main'),load('branch')
rule=lambda ls:[l.split('|')[0].strip() for l in ls if 'Identifier.system must be an absolute reference' in l]
out=open(E+'/gate-summary.txt','w')
for f in sorted(b):
    name=f.replace('.json','.json')
    h=hl7.get(f,[])
    rm,rb=rule(m[f]),rule(b[f])
    ok='MATCH' if sorted(rb)==sorted(h) else 'DIFF'
    out.write(f"{f}: HL7={h} main={rm} branch={rb} {ok}\n")
out.close(); print(open(E+'/gate-summary.txt').read())
PY
