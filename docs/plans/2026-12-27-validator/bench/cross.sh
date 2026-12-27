set -eu
export GOMAXPROCS=4 DOTNET_PROCESSOR_COUNT=4
mkdir -p cross
for i in 1 2 3; do
 case "$i" in
  1) names='short patient leap'; engines='go hl7 firely hapi';;
  2) names='leap short patient'; engines='hapi firely hl7 go';;
  3) names='patient leap short'; engines='firely go hapi hl7';;
 esac
 for e in $engines; do
   echo "$e $i"
   dest="cross/$e$i.txt"
   case "$e" in
    go) ./cross-go $names >"$dest" 2>&1;;
    hl7) java -Duser.home="$PWD/jhome" -XX:ActiveProcessorCount=4 -Xmx2g -cp hl7.jar Direct.java $names >"$dest" 2>&1;;
    hapi) bash hapi.sh $names >"$dest" 2>&1;;
    firely) dotnet lab/firely/bin/Release/net8.0/Fire.dll $names >"$dest" 2>&1;;
   esac
   test "$(grep -c '^time ' "$dest")" = 3
 done
done
