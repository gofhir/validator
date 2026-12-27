java -XX:ActiveProcessorCount=4 -Xmx2g -cp "hl7.jar:$(echo lab/*.jar|tr ' ' ':')" Hapi.java "$@"
