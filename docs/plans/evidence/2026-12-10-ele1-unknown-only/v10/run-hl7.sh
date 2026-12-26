#!/bin/zsh
# Mide los controles de perfil que deben seguir fallando (plan v10 §16.1, §17.8, §18.5) con HL7 7.0.8.
# Un solo proceso Java a la vez. Uso: run-hl7.sh
set -u
cd "$(dirname "$0")"
R=$(cd .. && pwd)
run() { # version igdir profile-url input out
  until ! pgrep -x java >/dev/null; do sleep 10; done
  java -jar ~/tools/validator_cli-7.0.8.jar "$R/v10/in/$4.json" -version "$1" -tx n/a -no-http-access -ig "$R/$2" -profile "$3" -output "$R/v10/hl7/hl7-$1-$4-$5.json" > "$R/v10/hl7/hl7-$1-$4-$5.txt" 2>&1
}
for v in 4.0.1 4.3.0 5.0.0; do
  case $v in 4.0.1) s=r4;; 4.3.0) s=r4b;; 5.0.0) s=r5;; esac
  ig=probes-r1/ig-$v; u=http://example.org/StructureDefinition
  run $v $ig $u/probe-fixed-$s obj-identifier-unknown fixed
  run $v $ig $u/probe-fixed-$s fixed-array-control fixed
  run $v $ig $u/probe-slice-$s closed-slice-control slice
  run $v $ig $u/probe-invariant-$s invariant-control invariant
  run $v $ig $u/probe-pattern-$s unknown-twins pattern
done
echo done > "$R/v10/hl7/DONE"
