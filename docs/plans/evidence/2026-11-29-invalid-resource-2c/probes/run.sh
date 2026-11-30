#!/bin/bash
# Uso: run.sh <dir de trabajo> <binario de gofhir>. HL7 7.0.4 (un Java a la vez) y gofhir sobre las mismas sondas.
set -u; W=$1; G=$2; H=$(cd "$(dirname "$0")" && pwd)
python3 -I "$H/mk.py" "$W"
for v in 4.0.1 4.3.0 5.0.0; do
  (cd "$W/$v" && java -Duser.timezone=UTC -jar ~/tools/validator_cli.jar cases -version $v -tx n/a -no-http-access -output hl7.json > hl7.log 2>&1)
  mkdir -p "$W/$v/gof"
  for f in "$W/$v"/cases/*.json; do b=$(basename "$f" .json); "$G" -version $v -no-download -tx n/a -output json "$f" > "$W/$v/gof/$b.json" 2> "$W/$v/gof/$b.err"; done
  python3 -I "$H/cmp.py" "$W/$v" > "$H/cmp-$v.txt"; cp "$W/$v/hl7.json" "$H/hl7-$v.json"
done
