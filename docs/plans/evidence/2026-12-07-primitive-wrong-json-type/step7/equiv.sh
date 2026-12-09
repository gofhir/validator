#!/bin/bash
# Parte 1: equivalencia con main en los ejemplos oficiales (plan §3). Uso: equiv.sh <scratch step7>
# Requiere en <scratch>: main/ (git archive de HEAD), branch/ (rsync del worktree), con zstep7/main.go copiado.
set -e
S=${1:?scratch}; E=$(cd "$(dirname "$0")" && pwd)
mkdir -p $S/lists $S/prog $S/dumps
python3 $E/program/lists.py $S/lists > $E/lists.txt
for t in main branch; do
  mkdir -p $S/$t/zstep7; cp $E/program/main.go $S/$t/zstep7/
  (cd $S/$t && go build -o $S/prog/$t ./zstep7)
done
for v in r4 r4b r5; do
  for t in main branch; do
    $S/prog/$t dump $v $S/lists/list-$v.txt > $S/dumps/$t-$v.txt &
  done
  wait
done
: > $E/counts.txt
( cd $S/dumps && shasum -a 256 *.txt ) > $E/dumps.sha256
for v in r4 r4b r5; do
  python3 - $S/dumps/main-$v.txt $S/dumps/branch-$v.txt $v >> $E/counts.txt <<'PY'
import sys
def load(p):
    d={}; cur=None
    for l in open(p,encoding='utf-8'):
        l=l.rstrip('\n')
        if l.startswith('## '): cur=l[3:]; d[cur]=[]
        else: d[cur].append(l)
    return d
a,b=load(sys.argv[1]),load(sys.argv[2])
diff=[k for k in a if a[k]!=b.get(k)]+[k for k in b if k not in a]
lines=sum(len(x) for x in a.values())
wrong=sum(1 for x in b.values() for l in x if 'TYPE_WRONG_JSON_TYPE' in l)
wrongm=sum(1 for x in a.values() for l in x if 'TYPE_WRONG_JSON_TYPE' in l)
print(f"{sys.argv[3]} files_main={len(a)} files_branch={len(b)} issue_lines_main={lines} different_files={len(diff)} TYPE_WRONG_JSON_TYPE main={wrongm} branch={wrong}", *diff[:20])
PY
done
cat $E/counts.txt
# Diferencias: cada archivo distinto, con sus líneas solo en main (<) y solo en la rama (>)
python3 - $S/dumps $E/diff-files.txt <<'PY'
import sys
def load(p):
    d={}; cur=None
    for l in open(p,encoding='utf-8'):
        l=l.rstrip('\n')
        if l.startswith('## '): cur=l[3:]; d[cur]=[]
        else: d[cur].append(l)
    return d
out=open(sys.argv[2],'w')
for v in ('r4','r4b','r5'):
    a,b=load(f'{sys.argv[1]}/main-{v}.txt'),load(f'{sys.argv[1]}/branch-{v}.txt')
    for k in sorted(a):
        if a[k]!=b.get(k):
            out.write(f'## {v} {k}\n')
            for l in sorted(set(a[k])-set(b[k])): out.write('< '+l+'\n')
            for l in sorted(set(b[k])-set(a[k])): out.write('> '+l+'\n')
PY
cat $E/diff-files.txt
