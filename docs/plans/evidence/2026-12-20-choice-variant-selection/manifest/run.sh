#!/usr/bin/env bash
# Runs HL7 7.0.8 on in/ (no package), in-profiled/ (with pkg-<ver>) and in-crash/ (alone, it aborts the run),
# one Java at a time. Usage: run.sh [versions...]
set -uo pipefail
cd "$(dirname "$0")"
JAR=~/tools/validator_cli-7.0.8.jar
VERS=${*:-4.0.1 4.3.0 5.0.0}
hl7() { until ! pgrep -x java >/dev/null; do sleep 10; done; java -jar "$JAR" "$@"; }
for v in $VERS; do
  hl7 in -version "$v" -tx n/a -output "hl7-$v.json" > "logs/hl7-$v.log" 2>&1
  hl7 in-profiled -version "$v" -tx n/a -ig "pkg-$v/package" -output "hl7-profiled-$v.json" > "logs/hl7-profiled-$v.log" 2>&1
  hl7 in-crash -version "$v" -tx n/a -output "hl7-crash-$v.json" > "logs/hl7-crash-$v.log" 2>&1
done
