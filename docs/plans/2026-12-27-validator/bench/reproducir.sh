#!/usr/bin/env bash
# Ejecutar con bash desde cualquier directorio. Todo se construye en una carpeta temporal.
set -euo pipefail
src=$(cd "$(dirname "$0")" && pwd)
work=$(mktemp -d)
echo "Directorio de trabajo y resultados $work"
cp -R "$src"/. "$work"/
cd "$work"
cp cross.go.txt cross.go
export DOTNET_CLI_TELEMETRY_OPTOUT=1 DOTNET_PROCESSOR_COUNT=4 GOMAXPROCS=4
git clone https://github.com/gofhir/validator.git v
git -C v checkout --detach 69ccb0e784e47a561f74eaf41558edb723d01173
(cd v && go mod download && go mod verify && go build -o ../cross-go ../cross.go)
mkdir -p jhome/.fhir/packages
for f in v/pkg/specs/r4/*.tgz; do
  name=$(basename "$f" .tgz)
  dir=jhome/.fhir/packages/${name%-*}#${name##*-}
  mkdir -p "$dir"
  tar xzf "$f" -C "$dir"
done
curl -fsSL https://packages.fhir.org/hl7.fhir.xver-extensions/0.1.0 -o xver.tgz
mkdir -p jhome/.fhir/packages/hl7.fhir.xver-extensions#0.1.0
echo "f3bb9fa2083402e88a02b41f433655274e8a1cca563211c8f7ba6fd0badf537a  xver.tgz" | shasum -a 256 -c -
tar xzf xver.tgz -C jhome/.fhir/packages/hl7.fhir.xver-extensions#0.1.0
curl -fsSL https://github.com/hapifhir/org.hl7.fhir.core/releases/download/6.9.12/validator_cli.jar -o hl7.jar
echo "0e53ab1d1a6f1e35f505255c0b8ce10a35fcf27e6e96b503640f784cd07e5ad6  hl7.jar" | shasum -a 256 -c -
m=https://repo.maven.apache.org/maven2
for name in hapi-fhir-caching-api hapi-fhir-caching-caffeine hapi-fhir-converter hapi-fhir-structures-r4 hapi-fhir-structures-r5 hapi-fhir-validation hapi-fhir-validation-resources-r4; do
  curl -fsSL "$m/ca/uhn/hapi/fhir/$name/8.10.0/$name-8.10.0.jar" -o "lab/$name-8.10.0.jar"
done
curl -fsSL "$m/com/github/ben-manes/caffeine/caffeine/3.2.3/caffeine-3.2.3.jar" -o lab/caffeine-3.2.3.jar
shasum -a 256 -c jars.sha256
dotnet restore lab/firely --locked-mode
dotnet build lab/firely --no-restore -c Release
bash cross.sh
python3 resumen.py
