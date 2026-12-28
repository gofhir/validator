# #255, cuarto PR: paquetes y perfiles que se piden y no se pueden usar

## 1. Revisión previa (28-12-2026, `161f6bcb`)

Medido con el CLI (R4, `-tx n/a`) sobre un Patient limpio, y con HL7 7.0.10.

| Se pide | gofhir | HL7 7.0.10 |
|---|---|---|
| Paquete que no existe (`-package a#1.0.0`) | aviso en el log, válido, salida 0 | no valida: «Unable to resolve package id», salida 1 |
| Paquete sin versión (`-package a`, `-base-package a`) | se descarta sin aviso, válido, salida 0 | busca la última; si no existe, no valida, salida 1 |
| `.tgz` que no existe | aviso en el log, válido, salida 0 | no valida, salida 1 |
| `.tgz` dañado | aviso en el log, válido, salida 0 | no valida: «Input is not in the .gz format», salida 1 |
| URL inaccesible | aviso en el log, válido, salida 0 | sin medir |
| Core de otra versión de FHIR (`-package hl7.fhir.r5.core#5.0.0`) | aviso en el log, válido, salida 0 | no valida: «Parameters are inconsistent», salida 1 |
| Paquete base que no existe, versión de FHIR desconocida | `New` devuelve un error, salida 1 | sin medir |
| Perfil desconocido | advertencia, válido contra el tipo base, salida 0 | no valida: «Unable to find definitions at URL», salida 1 |
| Perfil con una versión que no está | advertencia, válido, salida 0 | no valida, salida 1 (falla al armar la URL con `\|`) |
| Perfil de otro tipo | inválido, salida 1 | inválido, salida 1 |
| Perfil desconocido solo en `meta.profile` | advertencia, válido, salida 0 | informativo, válido, salida 0 |

**Código:** `New` registra con `logger.Warn` y sigue ante cada paquete que falla; `buildOptions` ignora un `-package` sin `#`;
`reportProfilesNotFound` no distingue el perfil pedido del declarado en `meta.profile`; `explicitProfiles` descarta la versión.

**Especificación** (`OperationDefinition/Resource-validate`, parámetro `profile`, igual en R4, R4B y R5): «If a profile is nominated,
and the server cannot validate against the nominated profile, it SHALL return an error». Sobre los paquetes no dice nada: ahí
la referencia es HL7.

**`gofhir/server`** (congelado) pasa paquetes con `WithPackageData` y `WithPackagePath`, y perfiles por llamada con
`ValidateWithCanonicalProfile`; ya trata el error de `validator.New`.

## 2. Decidido por Roberto (28-12-2026)

Error por defecto, sin opción nueva; salida 2 en el CLI cuando no se pudo validar; dos PR: primero paquetes, después perfiles.

## 3. Plan del PR de paquetes (v2, después de la ronda adversarial)

**Contrato:** `validator.New` devuelve un error si no puede cargar un paquete que se le pidió.

1. **Qué es pedido:** `WithPackage`, `WithPackageTgz`, `WithPackageURL`, `WithPackageData`, `WithConformanceResources` y
   `WithConformancePackage`. También cuando el paquete es el core de otra versión de FHIR.
2. **Qué sigue como aviso:** una dependencia que falta (no se pidió directamente) y un archivo ilegible dentro de un paquete que sí
   carga, que HL7 también ignora (`2026-12-02-loader-unreadable`).
3. **El error** nombra cada paquete que falló y su causa, todos juntos (`errors.Join`), y conserva la causa para `errors.Is`. No se
   cargan las dependencias ni se construyen los registros si falló alguno. `WithBasePackages` ya falla hoy y no cambia.
4. **Un paquete que ya está cargado** en la misma versión, como uno de los incluidos en el binario, se da por cumplido antes de
   buscarlo en la caché o la red: con la caché vacía hoy solo da un aviso, y pasaría a ser un error sin motivo.
5. **Credenciales:** de la URL de un paquete, los errores, el log y `Package.Path` muestran solo esquema, host y ruta, nunca el usuario,
   la contraseña ni la query. Hoy se escriben en el log.
6. **CLI:** si `New` falla, salida 2 (hoy 1) y el mensaje en stderr. `-package` y `-base-package` sin `nombre#versión` son una
   opción incorrecta, igual que `#1`, `a#` y `a#b#c`: salida 2 con el valor en el mensaje. En `-ig`, `-package`, `-base-package`,
   `-package-file` y `-package-url`: repetir la opción acumula (hoy la última borra las anteriores sin aviso), y se quitan los
   espacios y los elementos vacíos de la lista (`a#1.0.0,`).
7. **Documentación** en inglés y español: códigos de salida (2: no se pudo validar), las opciones de paquetes, y lo que se
   escribió en #279 sobre los avisos de carga, que pasa a hablar solo de dependencias y archivos ilegibles. El script de CI
   conserva la salida 2 en vez de convertirla en 1.

**No cambia:** un paquete pedido dos veces se carga una vez; `-package a#latest`, que se busca con ese nombre; un archivo de
entrada que falta sigue dando 1.

**Fuera de alcance:** resolver un paquete sin versión a la última, como HL7; perfiles pedidos (PR siguiente).

**Impacto:** cambia el comportamiento por defecto. Las notas de la versión deben decirlo, y se avisa a `gofhir/server`.

## 4. Tests y criterio de salida

1. Por cada opción de §3.1, su fallo propio: no existe, no es un `.tgz`, sin `package.json`, HTTP 404, core de otra versión. El error
   nombra el paquete y su causa, y no hay validador. En R4, R4B y R5 lo que depende de la versión (el core y los incluidos).
2. Un archivo que no existe y un `.tgz` dañado a la vez: el error nombra los dos y `errors.Is` encuentra `os.ErrNotExist` y
   `io.ErrUnexpectedEOF` o el error de gzip.
3. Los casos de §3.2 siguen creando el validador, con su aviso. `TestOtherCoreGivenIsNotLoaded` pasa a esperar un error; su
   equivalente como dependencia queda igual.
4. Un paquete incluido en el binario, pedido por su nombre con la caché vacía: funciona, sin ninguna petición a la red.
5. Un paquete correcto se carga y su perfil se aplica; pedido dos veces, también.
6. Ni el usuario, ni la contraseña, ni la query aparecen en el error, en stderr ni en el log, con URL inaccesible, mal formada, 404 y
   contenido inválido.
7. CLI: salida 2, nada en stdout y el paquete en stderr; los valores mal formados; opciones repetidas antes y después del archivo;
   espacios y elementos vacíos.
8. El script de CI, ejecutado: 0, 1 y 2.
9. Mutaciones: volver a un aviso en cada opción, informar solo el primero, fallar por una dependencia, salida 1, no mirar los ya
   cargados, mostrar la URL completa, quedarse con la última opción repetida.
10. Sin red real: `httptest`. Corpus idéntico (`corpusrun` propaga el error de `New`, así que un paquete que faltara se vería) y
    `make check`.

## 5. Ronda adversarial del plan (Codex, 28-12-2026)

Cuatro hallazgos altos, tres medios y uno bajo, contrastados con el programa actual.
- **Aceptados:** opciones repetidas y valores mal formados (§3.6); paquete ya incluido (§3.4); credenciales en la URL (§3.5);
  errores unidos con su causa (§4.2); inicialización fallida en el script de CI (§3.7); el test del core de otra versión (§4.3).
- **Rechazados:**
  - Comprobar la versión de FHIR de un core dado con `WithBasePackages`: ahí el paquete sí se carga, porque quien lo da reemplaza la base a
    propósito. Nada se pierde en silencio.
  - Error cuando ningún archivo de un paquete es legible: HL7 ignora los archivos ilegibles y ya se informan uno por uno. Un perfil
    pedido que falte por eso será un error en el PR siguiente.
  - Descargar una sola vez una URL repetida: es costo, no un resultado equivocado.

## 6. Implementación (28-12-2026)

- Código: `loadRequested` (`pkg/validator/requested.go`), `addedPackages`, `LoadFromURL` (`pkg/loader`) y las opciones de lista del CLI
  (`listFlag`). Ninguna API exportada nueva.
- `WithConformanceResources` y `WithConformancePackage` no pueden fallar hoy: un recurso ilegible se avisa, no se rechaza (§5). Pasan
  por el mismo camino, sin test de fallo.
- **Mutaciones:** 34 sobre el código final, caen todas. «Dar por cumplido un paquete incluido solo por el nombre» sobrevivía y se agregó el test.
- **Documentación, además del plan:** `implementation-guides` y `troubleshooting` usaban una opción `-profile` que no existe y pasaban
  paquetes a `-ig`; un script de `output-formats` daba éxito cuando no se había validado nada. Los scripts se ejecutaron en los tres casos
  (0, 1 y 2).
- **Encontrado y no corregido aquí:** la documentación promete la variable `FHIR_PACKAGE_PATH`, que ningún código lee; el usuario de una URL
  dada a `-package-registry` puede aparecer en un error de red.

## 7. Code review (Codex)

**Ronda 1:** dos altos, cuatro medios y uno bajo, todos verificados y aceptados.
1. (Alto) Una redirección con una `Location` mal formada llegaba entera al error, con su query. Reproducido. De un fallo de la petición
   solo se muestran las causas de conexión y de certificado, que nombran el host; las demás dicen «request failed» y conservan la causa
   en `Unwrap`.
2. (Alto) Un core que declara FHIR 5.0.0 y tiene versión de paquete 4.0.1 se cargaba en R4. La versión del paquete cuenta solo si el
   manifiesto no declara ninguna, como el core de R4.
3. (Medio) Un paquete dado como archivo, URL o memoria y pedido también por su nombre era un error si no estaba en la caché. Ya no.
4. (Medio) Un `.tgz` sin el final del gzip se cargaba. Ahora es un error; lo que siga al gzip se ignora.
5. (Medio) El script de directorio de `output-formats` convertía 2 en 1.
6. (Medio) Tres ejemplos más, en cada idioma, pasaban paquetes a `-ig`, y `result` y `comparison` describían el comportamiento
   anterior.
7. (Bajo) El test de las opciones repetidas llega ahora hasta la configuración del validador.

**Ronda 2 (sobre lo corregido):** un alto, dos medios y dos bajos.
1. (Alto, aceptado) Un transporte propio que envuelva el error de conexión con la URL la mostraba: ahora sale el texto del error de
   conexión, no el de quien lo envuelve.
2. (Medio, aceptado) `1.0.x` no reconocía una versión dada como archivo, y un paquete dado se buscaba igual en el registro. Lo dado se
   carga primero y se compara con `loader.Satisfies`, como las dependencias. El orden de los paquetes no cambia.
3. (Medio, rechazado) Un `.tgz` con 1 a 9 bytes de más después del gzip es un error: `compress/gzip` no los distingue de un gzip
   cortado. El relleno real va en bloques (512 bytes o más) y se acepta. Leer hasta el final no agrega un riesgo de tamaño: el tar ya se lee
   entero sin límite.
4. (Bajo, aceptado) El test de las opciones usa valores propios de cada una.
5. (Bajo, aceptado) El script de directorio nombra el archivo que no se pudo validar.

**Ronda 3 (solo esas correcciones):** confirmadas, sin hallazgos medios ni altos. Converge. Queda uno bajo, que no se corrige: el mismo
archivo pedido dos veces, si falta, se nombra dos veces en el error.

## 8. Cierre (28-12-2026)

- **Verificación:** lint limpio y los 31 paquetes con tests pasan con `-race`, pero no en una sola corrida: con la máquina cargada (~30),
  `pkg/registry` y `pkg/validator` llegaban al límite de 10 min de `make check`. Corridos aparte, pasan: `pkg/registry` con `-short`,
  como `make check`, y `pkg/validator` en las dos partes del CI. La CPU de `TestTypeProfilesOf` es la misma en `161f6bcb` y en la rama.
- `make compare-baseline BASE=161f6bcb`: idéntico. Después solo cambió un test.
- **Queda de #255:** perfiles pedidos que no se pueden usar, y DELETE con un id inválido.
