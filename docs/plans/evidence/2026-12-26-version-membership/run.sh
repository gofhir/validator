#!/bin/bash
# usage: run.sh <evidence dir>; sequential, one Java at a time
E="$1"
# Regenera las entradas (instancias e IG) antes de expandir inst/*.json: la evidencia guardada se recortó.
python3 "$(dirname "$0")/gen.py" "$E" || exit $?
for v in r4:4.0.1 r4b:4.3.0 r5:5.0.0; do
 k=${v%%:*}; n=${v##*:}
 for ig in both only-v1; do
  ( cd "$E/$k/$ig" && java -jar "$HL7_JAR" inst/*.json -version $n -ig ig -tx n/a -output hl7-raw.json > hl7-stdout.txt 2>&1 )
 done
done
