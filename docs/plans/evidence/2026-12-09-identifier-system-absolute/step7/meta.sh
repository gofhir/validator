#!/bin/bash
# Part 5: metamorphic checks on the branch. Usage: meta.sh <scratch>
S=${1:?scratch}; E=$(cd "$(dirname "$0")" && pwd); C=$E/../../../../../pkg/validator/testdata/identifier_system_absolute/cases
: > $E/metamorphic.txt
for v in r4 r4b r5; do $S/prog/branch meta $v $S/lists/perturbed-$v.txt > $S/meta-$v.out & done; wait
for v in r4 r4b r5; do cat $S/meta-$v.out >> $E/metamorphic.txt; done
echo '--- same input in R4, R4B, R5 (the 80 probe cases)' >> $E/metamorphic.txt
$S/prog/branch metaver $C >> $E/metamorphic.txt
cat $E/metamorphic.txt
