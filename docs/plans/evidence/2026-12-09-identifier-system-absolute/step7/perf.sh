#!/bin/bash
# Part 4b: RSS and total time of the branch against main over the R4 examples, interleaved runs. Uso: perf.sh <scratch step7> [corridas]
# Requiere $S/prog/{main,branch} (built by run.sh) y $S/lists/list-r4.txt. Each run validates the ~5300 R4 examples after a warm-up.
S=${1:?scratch}; N=${2:-4}; E=$(cd "$(dirname "$0")" && pwd)
: > $S/perf-raw.txt
for i in $(seq 1 $N); do
  for t in main branch; do
    /usr/bin/time -l $S/prog/$t perf $S/lists/list-r4.txt > $S/perf-out.tmp 2> $S/perf-time.tmp
    ns=$(awk '/^total ns=/{sub("total ns=","");print}' $S/perf-out.tmp)
    rss=$(awk '/maximum resident set size/{print $1}' $S/perf-time.tmp)
    cpu=$(awk '/ real /{print $3+$5}' $S/perf-time.tmp)
    issues=$(awk '/^r4 /{for(i=1;i<=NF;i++) if($i ~ /^issues=/){sub("issues=","",$i);print $i}}' $S/perf-out.tmp)
    echo "$t run=$i ns=$ns rss_bytes=$rss cpu_s=$cpu issues=$issues" >> $S/perf-raw.txt
  done
done
python3 -I - $S/perf-raw.txt > $E/perf.txt <<'PY'
import sys, statistics, collections
rows=collections.defaultdict(list)
raw=[l.strip() for l in open(sys.argv[1])]
print('# interleaved runs main/branch, R4 official examples; ns = time to validate them all after the warm-up')
for l in raw: print(l)
for t in ('main','branch'):
    xs=[dict(p.split('=') for p in l.split()[1:]) for l in raw if l.startswith(t+' ')]
    ns=[int(x['ns']) for x in xs]; rss=[int(x['rss_bytes']) for x in xs]; cpu=[float(x['cpu_s']) for x in xs]
    rows[t]=(ns,rss,{x['issues'] for x in xs},cpu)
    print(f"{t}: runs={len(ns)} ns_median={int(statistics.median(ns))} ns_min={min(ns)} rss_median_MiB={statistics.median(rss)/2**20:.1f} rss_max_MiB={max(rss)/2**20:.1f} cpu_user+sys_s_median={statistics.median(cpu):.1f} cpu_min={min(cpu):.1f} issues={sorted(rows[t][2])}")
m,b=rows['main'],rows['branch']
print(f"branch/main: ns_median {statistics.median(b[0])/statistics.median(m[0]):.3f}  ns_min {min(b[0])/min(m[0]):.3f}  rss_median {statistics.median(b[1])/statistics.median(m[1]):.3f}  cpu_median {statistics.median(b[3])/statistics.median(m[3]):.3f}  cpu_min {min(b[3])/min(m[3]):.3f}")
PY
cat $E/perf.txt
