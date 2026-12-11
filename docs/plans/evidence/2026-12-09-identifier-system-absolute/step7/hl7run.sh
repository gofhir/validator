#!/bin/bash
# HL7 7.0.8 over the sampled files (originals and perturbed), one Java at a time, many files per invocation.
S=${1:?scratch}
for kind in sample perturbed; do
  for v in r4 r4b r5; do
    case $v in r4) ver=4.0.1;; r4b) ver=4.3.0;; r5) ver=5.0.0;; esac
    until ! pgrep -x java >/dev/null; do sleep 10; done
    java -jar ~/tools/validator_cli-7.0.8.jar $(cat $S/lists/$kind-$v.txt) -version $ver -tx n/a -no-http-access -output $S/hl7-$kind-$v.json > $S/hl7-$kind-$v.log 2>&1
  done
done
touch $S/hl7-DONE
