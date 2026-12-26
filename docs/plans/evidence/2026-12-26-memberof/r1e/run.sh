#!/bin/sh
# Uso: HL7_JAR=<ruta al validator_cli-7.0.10.jar> GOFHIR=<ruta al binario gofhir-validator> ./run.sh
# Corre HL7 (uno a la vez) y gofhir sobre r4, r4b y r5. Se corre desde este directorio.
set -e
for v in r4:4.0.1 r4b:4.3.0 r5:5.0.0; do
  d=${v%%:*}; ver=${v##*:}
  (cd $d && java -jar "$HL7_JAR" inst/*.json -version $ver -ig ig -tx n/a -output hl7-raw.json > hl7-stdout.txt 2>&1 || true)
  (cd $d && "$GOFHIR" -version $ver -tx n/a -package-file probe.tgz -output json inst/*.json > gofhir-raw.json 2> gofhir-stderr.txt || true)
done
