#!/bin/bash
# Part 4: cost gate (plan §9.4). main vs branch, the four workloads, -count=10 interleaved (one run of each per round),
# benchstat for ns/op and allocs/op, and the 95% CI of the time ratio by bootstrap (cost_ci.py). Usage: cost.sh <scratch> [tag, e.g. run2-]
S=${1:?scratch}; T=${2:-}; E=$(cd "$(dirname "$0")" && pwd); export IDS_IG=$S/ig-r4
: > $S/bench-main.txt; : > $S/bench-branch.txt
uptime > $E/${T}load-before.txt
for i in $(seq 1 10); do
  for t in main branch; do $S/prog/bench-$t -test.run '^$' -test.bench . -test.benchtime 1s -test.benchmem >> $S/bench-$t.txt 2>&1; done
done
uptime > $E/${T}load-after.txt
cp $S/bench-main.txt $E/${T}bench-main.txt; cp $S/bench-branch.txt $E/${T}bench-branch.txt
benchstat $E/${T}bench-main.txt $E/${T}bench-branch.txt > $E/${T}benchstat.txt 2>&1
python3 -I $E/cost_ci.py $E/${T}bench-main.txt $E/${T}bench-branch.txt > $E/${T}cost-gate.txt
cat $E/${T}cost-gate.txt
