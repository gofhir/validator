#!/bin/bash
# Un solo proceso Java por vez: las versiones van en serie.
S=$1
for v in 4.0.1 4.3.0 5.0.0; do
  (cd $S/p/$v && java -Duser.timezone=UTC -jar ~/tools/validator_cli.jar cases -version $v -ig ir.tgz -tx n/a -no-http-access -output hl7.json > hl7.log 2>&1)
done
M=$S/mhd; mkdir -p $M/cases
E=~/projects/personal/opensource/go-validator-wt-registry/docs/plans/evidence/2026-11-24-mhd-gate-divergences/examples
for g in 01 02 04 11 13 03; do cp $E/$g-*.json $M/cases/; done
(cd $M && java -Duser.timezone=UTC -jar ~/tools/validator_cli.jar cases -version 4.0.1 -ig ihe.iti.mhd#4.2.5 -tx n/a -no-http-access -output hl7.json > hl7.log 2>&1)
echo done
