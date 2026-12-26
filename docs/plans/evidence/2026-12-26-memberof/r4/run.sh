#!/bin/bash
# usage: run.sh <evidence dir r4>; sequential, one Java at a time
E="$1"
for v in r4:4.0.1 r4b:4.3.0 r5:5.0.0; do
  k=${v%%:*}; n=${v##*:}
  ( cd "$E/$k" && java -jar <hl7>/validator_cli-7.0.10.jar inst/*.json -version $n -ig ig -tx n/a -output hl7-raw.json > hl7-stdout.txt 2>&1 )
done
