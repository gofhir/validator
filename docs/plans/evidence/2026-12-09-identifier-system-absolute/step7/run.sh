#!/bin/bash
# The order the step was run in. Usage: run.sh <scratch>   (S=<scratch>/step7-ids; run from the worktree root)
set -e
S=${1:?scratch}; E=docs/plans/evidence/2026-12-09-identifier-system-absolute/step7
mkdir -p $S/main $S/branch $S/prog $S/dumps $S/lists
git archive 0c34ef2 | tar -x -C $S/main                                   # origin/main HEAD
rsync -a --delete --exclude .git --exclude /corpusrun --exclude /hl7diff ./ $S/branch/
python3 -I $E/program/lists.py $S/lists > $E/lists.txt
for t in main branch; do
  mkdir -p $S/$t/zstep7 $S/$t/zbench; cp $E/program/main.go $S/$t/zstep7/; cp $E/program/bench_test.go $S/$t/zbench/
  (cd $S/$t && go build -o $S/prog/$t ./zstep7 && go build -o $S/prog/cli-$t ./cmd/gofhir-validator && go test -c -o $S/prog/bench-$t ./zbench)
done
for v in r4 r4b r5; do for t in main branch; do $S/prog/$t dump $v $S/lists/list-$v.txt > $S/dumps/$t-$v.txt & done; wait; done
python3 -I $E/diffs.py $S $E                                              # 1. main vs branch on the examples
python3 -I $E/sample.py $S $E 250; python3 -I $E/perturb.py $S           # samples and perturbed copies
$E/hl7run.sh $S                                                           # HL7 7.0.8, one Java at a time
for k in sample perturbed; do for v in r4 r4b r5; do $S/prog/branch dump $v $S/lists/$k-$v.txt > $S/dumps/g-$k-$v.txt; done; done
python3 -I $E/vs_hl7.py $S $E
$E/gate.sh $S                                                             # 2. gate cases (needs gate-cases/ and gate-oracle-hl7.json)
# 3. mutations, in a copy: python3 -I $E/mutations/mutations.py $S/mut $PWD $E/mutations [ids]  (MUT_TESTS='.' for the full packages)
$E/cost.sh $S                                                             # 4. cost gate
$E/perf.sh $S 5                                                           # 4b. RSS and total time, R4 examples
$E/meta.sh $S                                                             # 5. metamorphic
python3 -I $E/readme.py
