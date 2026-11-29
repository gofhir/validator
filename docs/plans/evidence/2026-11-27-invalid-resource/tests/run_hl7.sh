#!/bin/bash
# Corre HL7 7.0.4 sobre los casos, una versión por vez (un solo proceso Java). Uso: run_hl7.sh <testdata> <work>
set -e
TD=$(cd "$1" && pwd); W=$(cd "$2" && pwd)
for v in 4.0.1 4.3.0 5.0.0; do
  (cd "$W/$v" && java -Duser.timezone=UTC -jar ~/tools/validator_cli.jar "$TD/cases" -version $v -ig ir.tgz -tx n/a -no-http-access -output hl7.json > hl7.log 2>&1)
done
