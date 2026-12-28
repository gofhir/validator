# Evidencia: definiciones con la misma URL y distinta versión

- `hl7.txt`: `validator_cli-7.0.10.jar <in> -version 4.0.1 -tx n/a -ig <defs> -profile <canonical|version>`.
- `gofhir.txt`: los mismos recursos en `97ad8379` y con un prototipo que solo cambia la clave de los índices.
- `in/`: recursos y perfiles sintéticos. `Evidence|4.3.0` y `ActivityDefinition|4.3.0` son las definiciones del paquete
  `hl7.fhir.r4b.core#4.3.0`; `evp` es un perfil que copia el snapshot de la primera, con `baseDefinition` a su versión 4.3.0.
