#!/bin/bash
cd "$(dirname "$0")"
for v in 4.0.1 4.3.0 5.0.0; do
  args=()
  for n in bad-ext bare-ids ctx-id name-id-ext nested-ext obs-qonly patient-id-ext; do args+=(-ig "ig-$n-$v.json"); done
  java -jar ~/tools/validator_cli-7.0.10.jar $v/*.json -version $v -tx n/a "${args[@]}" -output $v.out.json > $v.log 2>&1
done
echo done > all.done
