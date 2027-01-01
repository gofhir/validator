#!/bin/bash
# usage: run.sh S OUT VERSION...   S holds bin/gv and plans/java.lock; the inputs go to OUT and are not kept.
S=$1; OUT=$2; shift 2
for v in "$@"; do
  d=$OUT/$v; V=$v python3 -I "$(dirname "$0")/gen.py" "$d"
  mkdir -p $d/pkg/package; cp $d/ig/*.json $d/pkg/package/
  echo "{\"name\":\"probe.lim\",\"version\":\"0.0.1\",\"fhirVersions\":[\"$v\"],\"dependencies\":{}}" > $d/pkg/package/package.json
  tar -C $d/pkg -czf $d/lim.tgz package
  /usr/bin/time -l $S/bin/gv -version $v -output json -package-file $d/lim.tgz $d/big/*.json $d/small/*.json > $OUT/gv-$v.json 2> $OUT/gv-$v.err
  until mkdir $S/plans/java.lock 2>/dev/null; do sleep 3; done
  /usr/bin/time -l java -Xmx3g -jar ~/tools/validator_cli-7.0.11.jar -version $v -tx n/a -ig $d/ig $d/big $d/small -output $OUT/hl7-$v.json > $OUT/hl7-$v.log 2>&1
  rmdir $S/plans/java.lock
done
