# Plan: `Identifier.system` debe ser absoluto (09-12-2026)

Incremento del frente mhd. Viene del grupo 09 de la puerta del 011 (`DT_Identifier_System`, 5) y del caso `mut-type-013`.
La revisión previa está en [evidence/2026-12-09-identifier-system-absolute/prior-review.md](evidence/2026-12-09-identifier-system-absolute/prior-review.md).

## 1. Alcance

Todo Identifier de la instancia cuyo `system` tenga texto que no empieza con `urn:`, `http:` o `https:` (en minúsculas) da un
error en la ruta del Identifier: «Identifier.system must be an absolute reference, not a local reference». Vale en R4, R4B y R5.

- **Dónde:** en cualquier posición del Identifier:
  - un elemento o un ítem de un arreglo;
  - `Reference.identifier`;
  - `valueIdentifier` de una extensión (y de un modificador);
  - un recurso contenido y una entry de un Bundle;
  - un Identifier dentro de otro (`assigner.identifier`).
- **El texto:**
  - es el valor de `system` tal cual, incluido el que deja la coerción de #235 (`"system": 42` → `"42"`, que da el error,
    como en HL7);
  - un `system` ausente, o con solo `_system`, no da nada;
  - un `system` con espacios ya da un error de formato de `uri`. Sobre la regla en ese caso, ver §2.4.
- **Lo que decidió el usuario (09-12):**
  - el criterio de HL7 y no el de RFC 3986, así que `ftp:`, `mailto:` y `HTTP:` en mayúsculas dan error;
  - en las tres versiones, como HL7, aunque R4 y R4B dicen solo «a URL»;
  - la regla de `urn:ietf:rfc:3986` (`value` debe ser una URI completa) queda en un incremento aparte.
- **Fuera de alcance:**
  - otras reglas por tipo que HL7 tiene y gofhir no: UUID de `urn:uuid:`, `Attachment`, `urn:ietf`;
  - el resto de la puerta.

## 2. Diseño

1. **Un paquete nuevo, `pkg/typerules`.** Es para reglas de un tipo de dato que ninguna definición trae de forma computable y
   que salen del texto de la especificación, cada una con su ADR.
   - Hace un solo recorrido por los valores de la instancia, igual que `ucumvalidator` (`elementvalues.Of`,
     `registry.ChildrenOf`, capas, `WalkAllContext` para los recursos que contiene, `DropRepeated` entre capas).
   - Lleva una tabla de reglas por tipo base, con la derivación resuelta como `derivesFromQuantity` (cacheada).
   - **A diferencia de UCUM, sigue bajando dentro del valor:** un Identifier contiene `assigner`, que contiene otro
     Identifier.
2. **La primera regla es `Identifier`:** la función `localSystem(system string) bool` y una constante con los tres prefijos.
   El ADR-007 los cita y lleva la evidencia de HL7. El ID del issue es nuevo, `TYPE_IDENTIFIER_SYSTEM_NOT_ABSOLUTE`, y se suma
   a `internal/tools/hl7diff/families.json` con el de HL7 (`Type_Specific_Checks_DT_Identifier_System`).
3. **La fase** se registra en `ValidateAgainstProfile` como la de UCUM y se salta con `profileOnly`, así que la regla corre una
   vez por valor y no por perfil.
   - Lee la instancia ya normalizada (#235), así que ve el texto coaccionado.
   - Un Identifier que `Normalize` borró no se recorre.
4. **Con un `system` que no es URI válida** (`"http://exa mple.org"`), HL7 no da la regla y gofhir da el error de formato. Con
   el criterio de prefijos, la regla tampoco se dispara: el texto empieza con `http:`. Coincide sin un caso especial.
5. **Costo:** es un recorrido más por recurso.
   - Se mide en el paso 7 contra `main` (corridas intercaladas, ejemplos de R4).
   - Si pasa de +1 % de CPU, se vuelve al plan para unirlo al recorrido de UCUM (la misma forma de recorrer, otra regla por
     tipo). Esa unión no se hace en este incremento: es un refactor de `ucumvalidator`.

## 3. Criterio de salida

- Las 33 sondas × 3 versiones (`probes/in/`) dan el error de la regla donde HL7 lo da y en la misma ruta, y ningún error de la
  regla donde HL7 no lo da.
- Los Bundles de la puerta `mut-type-013` y los 5 del grupo 09 dan `TYPE_IDENTIFIER_SYSTEM_NOT_ABSOLUTE` donde HL7 da
  `DT_Identifier_System`.
- Los ejemplos oficiales de R4, R4B y R5 no cambian, o cada error nuevo coincide con HL7 en ese archivo.
- `make check` en verde. El costo queda medido (§2.5).

## 4. Tests (paso 5, en rojo antes del código)

1. **Sondas contra HL7:** las 33 de la revisión previa × 3 versiones, con el esperado de `probes/summary-hl7.txt`.
2. **Posiciones y anidamiento:**
   - `Organization.identifier[0].assigner.identifier`, con un Identifier dentro de otro;
   - `modifierExtension` con `valueIdentifier`;
   - un perfil que restringe `identifier` con un tipo derivado o un slice;
   - un Identifier en un tipo de dato complejo de R5 (por ejemplo `RelatedArtifact` o `Coverage.identifier`).
   
   Cada esperado sale de HL7, con sondas nuevas donde la revisión previa no tiene el caso.
3. **Una vez por valor:** dos perfiles que declaran el mismo Identifier dan un solo error.
4. **Metamórfico:** cambiar `system` a `http:` más el mismo texto quita el error y nada más.
5. **ADR-007:** un test por versión recorre los tipos del paquete core y falla si la tabla de reglas nombra un tipo que no
   existe o que no tiene `system`.

## 5. Mutaciones previstas (paso 7)

- el prefijo `urn:` falta en la constante;
- comparar sin distinguir mayúsculas;
- no bajar dentro del Identifier (se pierde `assigner.identifier`);
- no recorrer los recursos contenidos;
- correr por perfil (error duplicado);
- reportar en `.system` y no en el Identifier;
- `families.json` sin la entrada.

## 6. Regla 5 y dependencias

- **ADR-007 (nuevo): reglas por tipo de dato que salen del texto de la especificación.** Registra:
  - la primera regla y su texto en R5 (`datatypes.html#Identifier`, «an absolute URL»);
  - la decisión de aplicarla en R4 y R4B como HL7;
  - el criterio de prefijos de HL7, con las sondas como evidencia.
  
  El nombre `Identifier` en el código de producción queda cubierto por ese ADR.
- Sin dependencias nuevas.

## 7. Riesgos

- **Un recorrido más:** se mide (§2.5).
- **Falsos positivos en datos reales con `system` locales** (un OID o una ruta sin scheme): son errores también en HL7. Los
  ejemplos oficiales lo verifican.
- **Divergencia con RFC 3986** (`ftp:`): decidida por el usuario y registrada en el ADR.

## 8. Ronda 1 (Codex, 09-12-2026): 1 alta y 5 medias, todas aceptadas. Plan v2

Evidencia nueva: `evidence/…/probes-r1/`, con 32 sondas propuestas por Codex y medidas con HL7 7.0.8 × 3 versiones.
`summary-hl7.txt` es el resumen completo, sin truncar: severidad, `code`, message-id, expresión y texto. `sum.py` lo arma.

1. **Alta: un recorrido como el de UCUM no llega a todo Identifier.** Verificado: `ucumvalidator` no recorre `cv.Ext`, las
   extensiones de un primitivo. HL7 da la regla en `Patient.birthDate.extension[0].valueIdentifier` y en
   `Patient.identifier[0]._system.extension[0].valueIdentifier`. **Cambio:**
   - el recorrido se modela sobre el de binding (`pkg/binding/walk.go`): `ChildrenOf` con `instance` (la definición propia de
     una extensión, el `contentReference`, las capas), las extensiones de un primitivo y los slices;
   - la regla se aplica también al valor actual (la raíz, si es un Identifier);
   - tests explícitos: extensión de un primitivo, `_system.extension`, `modifierExtension`, `Parameters.parameter.part`, un
     recurso en un `Parameters`, `assigner.identifier`, un contenido y una entry.
   
   Aparte, como observación para después: UCUM tiene el mismo hueco con un Quantity dentro de la extensión de un primitivo.
2. **Media: `profileOnly` no hace que corra una vez por valor.** Verificado: `validator.go:820` llama a
   `validateAgainstProfile` por cada perfil raíz con `vs=nil`, y solo `dropReported` lo esconde. **Cambio:**
   - la fase corre una vez por recurso validado, fuera del bucle de perfiles, contra la definición base del tipo del recurso;
   - un perfil no cambia que un valor sea un Identifier: solo lo restringe;
   - el tipo de una extensión sale de la clave (`valueIdentifier`) o de su definición.
   
   Test: un contador de invocaciones de la regla, con un gancho de test, independiente de los issues emitidos. Lo de HL7 con
   dos perfiles está medido: un solo error (`pos-two-profiles`).
3. **Media: bordes del prefijo sin medir.** Medidos (`probes-r1`, iguales en R4, R4B y R5):
   - el texto se compara tal cual, sin recortar;
   - dan la regla `""` (además de `ele-1` y «value cannot be empty»), `" "`, `" http://…"`, `"\thttp://…"`, `"local "`,
     `"HTTPS://…"`, `"URN:oid:…"`, y `true` coaccionado a `"true"`;
   - no la dan `"urn:"`, `"http:"`, `"https:"`, `"https://"`, `"urn:oid"`, `"urn: bad"` (sí el error de espacio en blanco) ni
     `"http://example.org "`;
   - con `system` nulo, arreglo u objeto: solo el error de forma, sin la regla;
   - con `Normalize`: un objeto en lugar del arreglo (`normalize-wrap`) y un ítem reindexado (`normalize-reindex`) dan la regla
     en `identifier[0]`;
   - un contenido sin `resourceType` no la da.
   
   Todo se suma a los tests del paso 5.
4. **Media: costo poco especificado.** **Cambio:**
   - con el punto 2 corre una vez por recurso, no por perfil;
   - en el paso 6 se mide con `benchstat` (`-count=10`, ns/op y allocs/op) sobre cuatro cargas: un Patient chico, una
     Observation sin Identifier, un Bundle de 100 entries anidadas y un recurso con dos perfiles;
   - **compuerta del paso 6:** si el límite superior del intervalo de CPU pasa de +1 % en alguna carga, la implementación se
     detiene y se vuelve al plan para compartir el recorrido.
5. **Media: versiones con ejemplos que no servían.** `RelatedArtifact` no tiene un Identifier directo y `Coverage.identifier`
   ya existe en R4. **Cambio:**
   - los casos propios de R5 son `Coverage.subscriberId` y `Coverage.class.value`, medidos (`pos-r5-coverage`): la regla solo
     en R5;
   - un test por versión arma, desde los paquetes, el inventario de elementos de tipo Identifier y verifica que el recorrido
     llega a uno de cada tipo raíz con sondas generadas;
   - `ident-1` (R5) sigue siendo un warning aparte; la igualdad entre versiones se afirma solo para esta regla.
6. **Media: oráculo y contrato del diagnóstico.** **Cambio:**
   - los tests usan la salida completa de HL7 (los JSON crudos están en la evidencia): severidad `error`, `code` `code-invalid`,
     el texto completo, la ubicación normalizada (`value.ofType(Identifier)` → `valueIdentifier`) y la cantidad;
   - el ID nuevo va al catálogo (`pkg/issue/diagnostics.go`) y a `internal/tools/hl7diff/families.json` (que existe; faltaba en
     la copia de Codex porque el rsync excluía `hl7diff`);
   - el metamórfico se limita a los casos sin otros issues (`#local` además da un warning).
7. **Baja:** el ADR-007 cubre también la clave literal `system`, no solo el nombre del tipo y los prefijos. Se corrigió §7
   (`urn:oid` ya empieza con `urn:`).

Fuera de alcance, observado en las sondas: HL7 da `TYPE_SPECIFIC_CHECKS_DT_URL_EXAMPLE` («Example URLs are not allowed») en
`system` = `http://example.org`. Es otra regla.

## 9. Ronda 2 (Codex, 09-12-2026): 2 medias y 2 bajas. Plan v3

Evidencia nueva: `evidence/…/probes-r2/` (sondas de Codex, perfiles por versión en `ig-<versión>/`, `summary-hl7.txt`). HL7
7.0.8 da lo mismo en R4, R4B y R5.

1. **Media, aceptada: correr fuera del bucle de perfiles pierde la conformidad.** `slicematch.go:433` decide la conformidad con
   `validateAgainstProfile(…, vs != nil)` y su resultado privado. Medido en HL7, la regla cuenta según el contexto:
   - **Slice de una entry por el perfil de su recurso (puerta, `mut-type-013`):** sí cuenta. HL7 da `NotSlice` y
     `Minimum_SLICE`, y el único error que queda en la entry es la regla.
   - **Alternativas de perfil de un tipo** (`reference-layers`, una extensión con `valueReference` y dos perfiles vacíos de
     Reference): sí cuenta. HL7 da `Validation_VAL_Profile_NoMatch` y la regla tres veces: una por alternativa, con «(validating
     against …)», y una sin sufijo.
   - **Discriminador `profile` sobre un Identifier** (`profile-discriminator-local`, slicing cerrado con un perfil vacío): no
     cuenta. Solo da la regla, sin `NotSlice`. Con `system` absoluto no da nada.
   
   **Cambio:** se revierte §8.2. La regla es una fase dentro de `validateAgainstProfile`, en el lugar de la de UCUM, para que
   cada contexto de conformidad la vea con su política: un contexto que excluye el contenido genérico (`profileOnly`) también
   la excluye, y uno de conformidad completa la cuenta. El informe sale una vez por valor gracias a los mecanismos de todas las
   fases (`dropReported` entre perfiles raíz, `DropRepeated` entre capas). Los tres contextos de arriba son tests con el
   esperado de HL7. Si alguno no da lo de HL7 con la política existente de su contexto, se para y se vuelve al plan.
2. **Media, aceptada: una vez por recurso no es una vez por valor.** `instance_children.go:241` arma varias capas, y el mismo
   `Reference.identifier` aparece en las dos. **Cambio:**
   - dentro de un recorrido, la regla se aplica una vez por valor (un conjunto por identidad del mapa) aunque el recorrido baje
     por varias capas;
   - test con un contador de invocaciones por recorrido, en el caso de capas, en una entry de un Bundle y en un contenido.
   
   Entre perfiles raíz el trabajo se repite, como en las demás fases: la compuerta de costo lo mide (carga con dos perfiles).
3. **Baja, rechazada: extraer un recorrido compartido con binding.** La arquitectura actual le da a cada fase su propio
   recorrido (`ucumvalidator`, `binding`, `constraint`, `reference`). Extraerlo es un refactor entre fases que no pide este
   incremento. Queda como idea aparte. El recorrido nuevo sigue el de binding, con sus casos (extensiones de un primitivo,
   capas) como tests.
4. **Baja, aceptada: compuerta operativa.**
   - Medida: tiempo de pared (`ns/op`) y `allocs/op`, con `benchstat` (IC del 95 %), `-count=10` intercalado, las mismas
     cargas y la misma configuración en `main` y en la rama.
   - Falla si el límite superior de la razón pasa de +1 % en alguna de las cuatro cargas.
   - Un resultado inconcluso cuenta como falla y se repite con la máquina tranquila.

**Bordes nuevos medidos (`probes-r2`):**
- un prefijo con escape JSON (`http://…`) no da la regla: se compara el texto decodificado;
- un NBSP al inicio da la regla, y además el error de espacio en blanco;
- un carácter de ancho cero dentro del scheme da la regla;
- `"http:\nfoo"` no da la regla, pero sí el error de la regex de `uri`.

## 10. Ronda 3 (Codex, 09-12-2026): no converge, 2 medias pendientes (decisión del usuario)

Codex armó una fase de contenido mínima en una copia y reprodujo las dos divergencias:

1. **Alternativas de perfil de un tipo (`reference-layers`).** `typeChooser.Conforms` usa `profileOnly: true`
   (`slicematch.go:227`), así que una fase de contenido no rechaza ninguna alternativa. gofhir daría
   `PROFILE_MULTIPLE_MATCHES` y la regla una vez; HL7 da `NoMatch` y la regla tres veces, una por alternativa con «(validating
   against …)». Además `conformer.check` descarta sus issues privados (`slicematch.go:428`), y nada produce los diagnósticos por
   alternativa.
2. **Discriminador `profile` sobre un Identifier.** El matcher usa el conformer completo (`profileOnly` falso,
   `pkg/slicematch/slicematch.go:532`), así que la regla rechazaría el slice: `NotSlice` y el slice requerido ausente. HL7 no da
   ninguno.

El contexto (a), la entry de un Bundle por el perfil de su recurso, sí coincide: usa el conformer completo. La normalización
de #235 también es compatible.

**Causa común.** Los tres contextos que mide HL7 no se mapean a una sola política de gofhir (`profileOnly` sí o no): HL7
cuenta la regla en la conformidad de un recurso y en las alternativas de tipo, pero no en un discriminador `profile` sobre un
tipo de dato. Lo pide la cláusula de §9.1: parar y volver al plan.

## 11. Plan v4 (decisión del usuario, 10-12-2026): la regla cuenta solo en la conformidad de un recurso

El usuario eligió acotar. La regla se informa siempre y cuenta en la conformidad de un recurso, pero no en la de un tipo de
dato. Esta sección reemplaza a §9.1 y a §2.3 donde chocan.

1. **Dónde corre.** Es una fase dentro de `validateAgainstProfile`, en el lugar de la de UCUM. Lo que hace depende del
   `valueScope` (`vs`):
   - **sin `vs`** (la validación que informa, un perfil raíz): corre e informa;
   - **con `vs` de un recurso** (`vs.at == nil` y `!vs.profileOnly`, la entry de un Bundle o un contenido por el perfil de su
     recurso): corre y su error cuenta en esa conformidad. Así da el `NotSlice` de `mut-type-013`, como HL7;
   - **con `vs` de un tipo de dato** (`vs.at != nil`: un discriminador `profile` sobre un Identifier, alternativas de perfil de
     un tipo) **o `profileOnly`**: no corre. El discriminador queda como HL7, sin `NotSlice` (`profile-discriminator-local`).
   
   La condición vive en un solo lugar, con un comentario que cita §10 y las sondas.
2. **Pérdida conocida, para un incremento aparte: alternativas de perfil de un tipo** (`reference-layers`). HL7 da
   `Validation_VAL_Profile_NoMatch` y la regla una vez por alternativa («(validating against …)»). gofhir da que calzan las dos
   (`PROFILE_MULTIPLE_MATCHES`, o lo que dé hoy) y la regla una vez. Un test fija esa divergencia y falla cuando se corrija. El
   incremento aparte es «la conformidad de un tipo de dato frente a HL7: qué errores de contenido cuentan en las alternativas y
   en los discriminadores, y los diagnósticos por alternativa».
3. **El recorrido** es el de §8.1 (modelado sobre binding): extensiones de un primitivo, la definición propia de una
   extensión, capas, y la regla aplicada también al valor actual. Se aplica una vez por valor dentro de un recorrido (§9.2).
   El informe entre perfiles raíz y entre capas se deduplica con `dropReported` y `DropRepeated`, como en las demás fases.
4. **Tests (paso 5), con los esperados de HL7.** Son `probes`, `probes-r1` y `probes-r2`, × R4, R4B y R5:
   - los bordes del prefijo (§8.3 y §9);
   - todas las posiciones (§8.1);
   - R5: `Coverage.subscriberId` y `Coverage.class.value`;
   - conformidad: `mut-type-013` (y un caso mínimo armado igual: un slice de `Bundle.entry` por el perfil del recurso), con
     `NotSlice` y `Minimum_SLICE`; `profile-discriminator-local` y `-absolute`, sin `NotSlice`;
   - `reference-layers` como pérdida conocida (punto 2);
   - el contador de invocaciones por recorrido (§9.2);
   - el inventario de los paquetes (§8.5);
   - el catálogo y `families.json` (§8.6).
5. **Mutaciones (paso 7)**, las de §5 y además:
   - la regla corre también con `vs` de un tipo de dato (el discriminador da `NotSlice`);
   - no corre con `vs` de un recurso (se pierde el `NotSlice` de la puerta);
   - no se aplica a las extensiones de un primitivo;
   - sin el conjunto por identidad (el contador sube).
6. **Compuerta de costo:** como §9.4.

## 12. Tanda 2, ronda 1 (Codex, 10-12-2026): 1 alta y 1 baja, aceptadas. Plan v5

1. **Alta: la condición de §11.1 clasifica mal los discriminadores.** El matcher usa `conformer{v: v}` (`validator.go:594`,
   `pkg/slicematch/slicematch.go:532`), y solo `typeChooser` pone `at` (`slicematch.go:222`). Un discriminador `profile` sobre
   un Identifier queda con `at == nil && !profileOnly`, la regla corre y da `NotSlice`, que HL7 no da. Codex lo reprodujo en
   una copia.
   
   **Lo que mide HL7** (`evidence/…/probes-v4/`, igual en R4, R4B y R5) muestra que tampoco sirve distinguir «recurso» de
   «tipo de dato»:

   | Sonda (discriminador `profile`, slicing cerrado) | Identifier local | HL7 |
   |---|---|---|
   | `profile-discriminator-local` (sobre `identifier`) | es la raíz del valor comprobado | solo la regla, sin `NotSlice` |
   | `identifier-discriminator-nested-local` (sobre `identifier`, raíz absoluta) | `assigner.identifier`, debajo de la raíz | `NotSlice` y `Minimum_SLICE` |
   | `extension-discriminator-local` (sobre `extension`) | `valueIdentifier`, hijo | `NotSlice` y `Minimum_SLICE_EXT` |
   | `reference-discriminator-local` (sobre `generalPractitioner`) | `Reference.identifier`, hijo | `NotSlice` y `Minimum_SLICE` |
   | la entry de la puerta (`mut-type-013`, por el perfil del recurso) | dentro del recurso | `NotSlice` |

   Con un `system` absoluto, ninguna de las sondas da nada. **Regla observada:** en una comprobación de conformidad, HL7 aplica
   la regla a los Identifier que están **debajo** del valor comprobado, nunca al valor mismo. Explica los cinco casos y también
   el de las alternativas de tipo (`reference-layers`: el Identifier es hijo de la Reference).
   
   **Cambio (v5, reemplaza §11.1):**
   - la fase corre en toda llamada a `validateAgainstProfile` que no sea `profileOnly`, y aplica la regla a los valores que
     recorre por debajo del valor inicial, nunca a ese valor;
   - en la validación que informa, el valor inicial es el recurso, así que se informan todos sus Identifier;
   - no hace falta ninguna condición sobre `vs.at` ni sobre el tipo de la definición.
   
   Así coinciden con HL7 los discriminadores (los cuatro de la tabla) y la entry de la puerta. **Se mantiene la decisión del
   usuario:** `profileOnly` (las alternativas de perfil de un tipo) no cambia, y `reference-layers` sigue como pérdida conocida
   (§11.2). Esto amplía el «solo en recursos» de §11 a lo que mide HL7, sin tocar la política existente de ningún contexto.
2. **Baja: el test de la pérdida conocida.** Fija por ID, severidad, ruta normalizada y cantidad lo que da gofhir hoy en
   `reference-layers`: `PROFILE_MULTIPLE_MATCHES` en `Patient.extension[0].valueReference`, ningún NoMatch y la regla una vez.
   Excluye de forma explícita los diagnósticos ajenos (`EXTENSION_INVALID_CONTEXT`, `CONSTRAINT_FAILED`).

Tests nuevos del paso 5: las seis sondas de `probes-v4`, × 3 versiones, con sus esperados. Mutación nueva: aplicar la regla
también al valor inicial, con lo que `profile-discriminator-local` da `NotSlice`.

## 13. Tanda 2, ronda 2 (Codex, 10-12-2026): 1 media, aceptada. Plan v6

**Media: el informe se pierde si el perfil pedido es de otro tipo.** `Validate` reemplaza la definición core por los perfiles
pedidos (`validator.go:759`) sin filtrar su tipo (`:1324`). Un recorrido que arranca del árbol de esa definición no ve el
`identifier` de un Patient validado con un perfil de Identifier o de HumanName (`ValidateWithProfile`). Codex lo reprodujo en
R4, R4B y R5: un issue con el perfil de Patient, cero con los otros. Eso contradice la decisión «la regla se informa siempre».

**Cambio (v6):**
- en la validación que informa (`vs == nil`), el recorrido arranca de la definición core del tipo real del recurso, no del
  perfil pedido. El tipo de cada posición no depende de un perfil; la definición de una extensión se resuelve por su url;
- en las comprobaciones de conformidad (`vs != nil`), el recorrido sigue arrancando de la definición que se comprueba;
- se mantienen el límite «debajo del valor comprobado» (§12) y la política de `profileOnly`;
- test nuevo: un Patient con un `identifier` local, validado con un perfil de otro tipo, informa la regla una vez.

El resto del recorrido de los puntos de entrada quedó confirmado por Codex:
- las entries de un Bundle, los contenidos, las alternativas de holder y los discriminadores sobre valores complejos arrancan
  en el mapa candidato;
- un primitivo pasa su hermano `_key`, así que sus extensiones son descendientes;
- un recurso contra un perfil de tipo de dato se rechaza antes;
- no existe un punto de entrada para validar un tipo de dato suelto.

Las réplicas de Codex en una copia confirman v5 en las ocho sondas medidas por versión.

## 14. Tanda 2, ronda 3 (Codex, 10-12-2026): converge

Ninguna severidad media o mayor. Codex verificó en el código y con sondas Go temporales, en R4, R4B y R5:
- **El recorrido core no pierde ningún Identifier.** `ChildrenOf` sigue el `contentReference`, los perfiles de tipo, las
  definiciones de extensión y la base (`instance_children.go:219`, `:230`, `:256`). Una extensión sin resolver cae a Extension
  core, cuyo `valueIdentifier` se reconoce.
- **El trabajo repetido por perfil raíz** está cubierto por `dropReported`: la clave lleva el ID, la expresión y el texto, y
  esta regla no tiene excepción de cardinalidad. La compuerta de costo lo mide.
- **Los contenidos y las entries** se recorren con su propia definición (`walker.go:85`).
- **El informe y la conformidad** leen el mismo texto coaccionado.

Los recorridos core y por perfil coinciden en las seis sondas de `probes-v4`.

## 15. Aprobación (10-12-2026)

El usuario aprobó el plan v6 (§11 con §12 y §13). Paso 5: tests primero, con los esperados de HL7.

## 16. Paso 5: tests en rojo (10-12-2026)

- **Archivos:** `pkg/validator/identifier_system_absolute_test.go`, con 11 funciones en R4, R4B y R5. Los datos van en
  `testdata/identifier_system_absolute/`: 80 casos, copia byte a byte de entradas medidas en HL7 (lo verifiqué con `cmp`), y
  los perfiles de cada versión.
- **Corrida:** 217 subtests fallan por la causa correcta: falta la regla, o falta `SLICING_NO_MATCH` o
  `SLICING_CARDINALITY_MIN`. 88 pasan con derecho: son los casos que esperan «sin regla».
- **El caso de la puerta** es una reconstrucción mínima de `mut-type-013`, medida en HL7 en las tres versiones
  (`evidence/…/probes-gate/`). Al medirla salió que el control absoluto usaba `http://example.org/ids`, y HL7 lo rechaza («Example
  URLs are not allowed», lo que también da `NotSlice`). Se cambió a `https://review.gofhir.test/ids`, y con eso el control no
  da nada.
- **Quedan para el paso 6,** junto con la implementación:
  - el contador de invocaciones por recorrido (§9.2), con los casos `reference-layers`, entry de un Bundle y contenido;
  - el inventario de la tabla de reglas (§8.5).

## 17. Paso 6: implementación (10-12-2026)

Escrita por un subagente Sonnet y verificada por mí: los 217 subtests de §16 pasan, los paquetes afectados también y
`make check` termina con «0 issues».

**Archivos:**
- nuevos: `pkg/typerules/typerules.go` (el recorrido y la tabla de reglas), el ADR-007 y los tests del contador (§9.2) y del
  inventario (§8.5);
- cambiados: el catálogo (`DiagTypeIdentifierSystemNotAbsolute`), `families.json` y `validator.go`.

**Cómo queda en `validator.go`:**
- `typeRulesPhase` corre después de `ucumPhase` y no corre con `profileOnly`;
- con `vs == nil` arranca de la definición core del tipo del recurso (§13);
- `run.check` juzga solo los hijos, nunca el valor de partida (§12);
- `run.seen` lleva la identidad de cada mapa (§9.2).

**Otros cambios:**
- `num-in-uri-relative` (`primitive_wrong_json_type_test.go`) ahora ignora la regla, que dispara sobre el `"42"` coaccionado,
  como HL7. No cambia ningún esperado.
- Desvío: el subagente exportó `Validator.Observe` solo para un test. Se corrige al empezar el paso 7: queda un seam de test
  en `export_test.go`, y el test del contador pasa a `pkg/typerules`.

## 18. Paso 7: datos variados, mutaciones y costo (10-12-2026). La compuerta de costo falla

Evidencia en `evidence/…/step7/`: el `README.md` lo genera `readme.py` y `run.sh` da el orden de los pasos.

- **Fix 0:** se quitó `Observe` de la API. El test del contador está en `pkg/typerules` y su seam en `export_test.go`.
  Falla si se desactiva `seen`.
- **Ejemplos oficiales:** 0 diferencias con `main` en R4, R4B y R5. Ningún ejemplo tiene un `system` local. Por eso se
  midió contra HL7 una muestra perturbada con semilla fija (`sample.py`, `perturb.py`, `vs-hl7.txt`): 750 originales y 750
  perturbados, 0 diferencias de presencia y de ruta.
- **La puerta:** los 5 casos donde HL7 da la regla (`mut-type-013` entre ellos) coinciden en la ruta, y los 3 controles no dan
  nada.
- **Mutaciones:** 20 en total (`mutations/result.txt`). 17 las matan los tests dirigidos. M16 (un `system` que no es string
  leído como «») sobrevivió; se agregó `TestRuleJudgesOnlyAStringSystem` (sondas `s-null`, `s-array` y `s-object`), que
  la mata. Siguen vivas dos:
  - **M17** (sin la búsqueda por tipo derivado). `cv.TypeCode` siempre es el nombre del tipo core y ningún tipo core deriva
    de Identifier, así que `deriveRule` es código muerto. Se propone simplificarlo a una comparación directa con el tipo.
  - **M18** (sin `Fresh` entre capas). Es equivalente en la salida, porque `seen` ya deduplica; solo cambia el costo.
- **Metamórficas:** pasan. La única diferencia entre versiones es `pos-r5-coverage`, como se esperaba.
- **Costo (§9.4): falla.** `allocs/op` es determinista y queda sobre +1 % en las cuatro cargas: de +1,7 % a +3,5 %
  (`run1-benchstat.txt`). El intervalo del tiempo también pasa de 1,01, pero con una carga de máquina de 12 a 32.
- **Perfil** (`patient-small`, `-memprofilerate 1`, enfocado en `typerules`):
  - `elementvalues.Value.Path` explica el 56 % de las allocaciones de la fase: la ruta se arma para cada valor aunque solo
    se use al informar;
  - `elementvalues.valuesOf`, el 35 %;
  - `WalkAllContext`, el 29 % (se solapan).

La cláusula de §2.5 obliga a parar y volver al plan. Espera la decisión del usuario.

**Decisión del usuario (10-12-2026):** optimizar el recorrido sin cambiar el diseño. La ruta se arma solo al informar, no se llama a `WalkAllContext` cuando no hay recursos anidados y se borra `deriveRule`. Después se vuelve a medir con la máquina tranquila. Si sigue sobre +1 %, se pasa a unir el recorrido con el de UCUM.

### 18.1 Optimización (10-12-2026)

Cambios, todos en `pkg/typerules/typerules.go`; `internal/elementvalues` no se toca:
- **La ruta se arma solo al informar.** Se lleva una pila de segmentos (`run.path`, `itemIndex`), y el texto sale igual al de
  `ItemPath`.
- **`WalkAllContext` corre solo si hay recursos anidados.** El recorrido anota cuándo un elemento que contiene un recurso
  tiene valor.
- **Se borró `deriveRule`.** `ruleOf` compara el tipo exacto.
- **`seenSet`** guarda los primeros cuatro valores sin un mapa.
- **`bareElement`** salta un elemento de un solo tipo primitivo y sin hermano `_x`, porque no puede tener una regla ni un hijo.

Test nuevo: `TestTypeRulesReportUnderASingleValueWrittenForAnArray`.

**Verificación:**
- Los tests, `make check` (`opt-check.txt`) y las mutaciones (`mutations/opt/result.txt`) quedan en verde.
- M17 ya no aplica, porque se borró la cadena.
- Siguen vivas M18 y M24, ambas equivalentes: M18 por `seen`; M24 porque ningún otro tipo core empieza con «Ide».

**allocs/op, medido sobre el árbol final** (`-benchtime 2000x`, determinista):

| Carga | Rama/main |
|---|---|
| `patient-small` | 902/899 (+0,33 %) |
| `observation-no-identifier` | 1309/1297 (+0,93 %) |
| `bundle-100-entries` | 285399/284481 (+0,32 %) |
| `two-profiles` | 1209/1203 (+0,50 %) |

Las cuatro quedan dentro de +1 %. Lo que sobra es `elementvalues.valuesOf`: bajarlo pediría una versión iteradora de `Of`, que
no es un cambio local. La compuerta de tiempo queda pendiente hasta que la carga de la máquina baje de 4 (`opt-cost-gate.txt`).

### 18.2 Compuerta de tiempo, después de optimizar (10-12-2026): falla

Se corrió `cost.sh` con la carga de 1 minuto en 3,9 a 4,1 (`opt-cost-gate.txt`, `opt-load-*.txt`).

**Tiempo:** la razón rama/main da de 1,033 a 1,046, y la cota inferior del IC 95 % queda sobre 1,016 en las cuatro cargas.
Es un costo real, no ruido.

**Perfil de CPU** (`opt-cpu-profile.txt`; `patient-small`, `two-profiles`, `observation-no-identifier`): la fase nueva se
lleva el 3,06 % del total. Las demás:

| Fase | CPU |
|---|---|
| primitivos | 4,66 % |
| binding | 4,08 % |
| UCUM | 3,38 % |
| estructural | 2,73 % |

Unir el recorrido con otra fase ahorraría la parte compartida (`ChildrenOf`, `elementvalues.Of`).
- **El recorrido que sirve de modelo es el de binding:** baja por las extensiones de un primitivo y por las capas. El de UCUM
  salta `cv.Ext`, así que unir con él cambiaría lo que ve UCUM.
- **Pero cualquier unión choca con §13:** el informe de la regla recorre la definición core, y binding y UCUM recorren el
  perfil pedido.

Espera la decisión del usuario.

**Decisión del usuario (10-12-2026):** se acepta el costo medido (de +3,3 % a +4,6 % de tiempo; allocs dentro de +1 %). Unir los recorridos (binding, UCUM y reglas de tipo) queda como incremento aparte. Sigue el paso 8.

## 19. Paso 8: code review (Codex, 10-12-2026). Ronda 1: converge

Antes de la ronda se corrieron todas las mutaciones sobre el árbol final (`step7/mutations/final/result.txt`). Mueren 23 y
sobreviven 2, equivalentes: M18 y M24. Las anclas de M22 y M23 se movieron con `itemIndex` y se ajustaron; con eso mueren.

Codex no confirmó ningún hallazgo medio ni alto. Su verificación, en las tres versiones, cubrió:
- las rutas y el recorrido;
- las posiciones de `CodeableReference` en R5;
- validaciones concurrentes con `-race`.

Sus tests están en `evidence/…/review-r1/`.

Dejó dos hallazgos bajos, aceptados y corregidos:
1. El ADR-007 describía la herencia por `baseDefinition` y la compuerta de +1 %. Ahora describe la comparación exacta del tipo
   y el costo aceptado (§18.1, §18.2).
2. Los comentarios del código nuevo estaban en inglés. Ahora están en español; el código no cambió.

## 20. Cierre (paso 9, 10-12-2026)

- **Verificación:**
  - `make check` verde sobre el árbol final; los dos hallazgos bajos solo cambiaron comentarios y el ADR, y comparado con la
    copia revisada no cambia ninguna línea de código;
  - 0 diferencias con HL7 en 1.500 archivos (750 originales y 750 perturbados) y en los 5 casos de la puerta;
  - mutaciones: 23 muertas y 2 equivalentes.
- **ADR-007:** al día, con la comparación exacta del tipo y el costo aceptado.
- **Pérdidas conocidas, con test:** las alternativas de perfil de un tipo (`reference-layers`, §11.2).
- **Pendientes para otros incrementos:**
  - la conformidad de un tipo de dato frente a HL7 (alternativas, discriminadores y diagnósticos por alternativa);
  - unir los recorridos de binding, UCUM y reglas de tipo (costo);
  - la regla «Example URLs» de HL7, que se observó al medir la puerta.
- **Pendiente con el usuario:** commit y PR.
