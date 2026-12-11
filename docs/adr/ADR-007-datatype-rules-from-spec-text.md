# ADR-007: las reglas de un tipo de dato que salen del texto de la especificación viven en una tabla, en `pkg/typerules`

## Estado

Aceptado (10-12-2026), con el plan [docs/plans/2026-12-09-identifier-system-absolute.md](../plans/2026-12-09-identifier-system-absolute.md)
(grupo 09 de la puerta de adopción de mhd y el caso `mut-type-013`). Lo verifican:
- `TestIdentifierSystemAbsolute*` (`pkg/validator/identifier_system_absolute_test.go`): las sondas medidas con HL7 7.0.8 en R4, R4B y R5;
- `TestTypeRulesTableIsInTheCorePackages` (`pkg/validator/typerules_test.go`): cada tipo de la tabla existe en el paquete core de
  R4, R4B y R5 y tiene el elemento que la regla juzga;
- `TestTypeRulesAppliedOncePerValue`: la regla se aplica una vez por valor dentro de un recorrido.

## Contexto

Algunas reglas de un tipo de dato están en la prosa de la especificación y en ninguna definición computable. La primera:
`Identifier.system`. R5 (`datatypes.html#Identifier`) dice «an absolute URL»; R4 y R4B dicen solo «a URL», y no hay ninguna
constraint en el snapshot. El validador de HL7 la aplica en las tres versiones con un criterio de prefijos: el texto del `system`,
tal cual (sin recortar, sin normalizar mayúsculas), debe empezar con `urn:`, `http:` o `https:`; si no, da un error
(`Type_Specific_Checks_DT_Identifier_System`, `code-invalid`) en el Identifier, no en `system`. Medido (`probes`, `probes-r1`,
`probes-r2` y `probes-v4` de la evidencia del plan): `ftp:`, `mailto:`, `HTTP:` y `urn` sin dos puntos lo dan; `urn:`, `http:`,
`https:` y `https://` no; el texto con escape JSON se compara decodificado.

## Decisión

- **`pkg/typerules` es el único lugar** de estas reglas: un recorrido por los valores de la instancia (modelado sobre el de
  binding: extensiones de un primitivo, definición propia de una extensión, capas) y una tabla de reglas por tipo (`Rule`: el tipo,
  la propiedad que juzga, el ID del issue y la función que juzga el texto). La regla se asocia por **nombre exacto del tipo core**
  (`ruleOf`): el código de tipo de un valor (`cv.TypeCode`) es siempre un nombre de tipo core, el del elemento o el que nombra una
  propiedad de elección, nunca el de un perfil; por eso no se hereda por `baseDefinition`. La búsqueda por derivación se probó y
  se quitó por código muerto (plan 2026-12-09, §18 y §18.1).
- **Excepción a «nada hardcodeado»:** el nombre del tipo (`Identifier`), el nombre de la propiedad (`system`) y los tres prefijos
  salen de la prosa de la especificación y de las sondas de HL7, no de una definición. Esta decisión los cubre; la tabla es lo único
  que los nombra, y el test de inventario falla si un tipo o una propiedad dejan de existir en un paquete core.
- **Se aplica en R4 y R4B** aunque digan solo «a URL», como HL7 (decisión del usuario, 09-12-2026). El criterio es el de HL7
  y no el de RFC 3986: `ftp:` y `mailto:` dan error.
- **La regla se aplica a los valores que están debajo del valor comprobado, nunca al valor mismo** (`validateAgainstProfile`):
  es lo que mide HL7 en un discriminador `profile` y en la entry de un Bundle. La validación que informa arranca del recurso, así
  que informa todos sus Identifier, desde la definición core del tipo real del recurso, no del perfil pedido.
- Un `system` que no es un string (null, arreglo, objeto) no da la regla: es del error de forma.
- Un tipo nuevo se agrega a la tabla con su evidencia de HL7 y su prueba.

## Consecuencias

- La conformidad de un tipo de dato por alternativas de perfil (`profileOnly`) no cuenta la regla: pérdida conocida, fijada por
  un test, para un incremento aparte.
- Un recorrido más por recurso; el costo medido con `benchstat` es tiempo +3,3 % a +4,6 % (cota inferior del IC 95 % > 1,016) y allocs/op dentro de
  +1 % (+0,32 % a +0,93 %). El usuario lo aceptó el 10-12-2026; fusionar los recorridos (binding, UCUM y reglas de tipo) es un
  incremento aparte. Plan §18.1 y §18.2; evidencia `docs/plans/evidence/2026-12-09-identifier-system-absolute/step7/opt-cost-gate.txt`.
