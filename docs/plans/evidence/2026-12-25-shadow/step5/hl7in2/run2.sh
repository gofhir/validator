#!/bin/bash
cd "$(dirname "$0")"
rm -rf sel; mkdir sel
for v in 4.0.1 4.3.0 5.0.0; do
  mkdir -p sel/$v; cp $v/bare-ids.json $v/inv-res-with.json $v/inv-res-without.json sel/$v/
  java -jar ~/tools/validator_cli-7.0.10.jar sel/$v/*.json -version $v -tx n/a -ig ig-bare-ids-$v.json -ig ig-patient-id-ext-$v.json -output sel-$v.out.json > sel-$v.log 2>&1
done
echo done > sel.done
