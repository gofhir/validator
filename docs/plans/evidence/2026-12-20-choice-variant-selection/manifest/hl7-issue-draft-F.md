# Borrador F: issue para hapifhir/org.hl7.fhir.core (lo publica el usuario)

Se buscaron duplicados el 20-12-2026. Está relacionado con #2806 (abierto, `check-fixed`), pero no es el mismo caso: #2806 es
un `null` en el arreglo del valor sin su `_x` («arr2» nulo, `JsonParser.java:675`, 6.9.12). Este es el `_x` de un primitivo
que repite, escrito como `null`, sin el valor («main» nulo, `JsonParser.java:624`, 7.0.8).

---

**Title:** 7.0.8: NullPointerException in JsonParser.parseChildPrimitive for a null "_x" sibling of a repeating primitive without its value

### Summary

Validating a resource whose repeating primitive element has only a `null` `_x` sibling (no `x` property) throws a
NullPointerException, and the whole run aborts instead of reporting a validation error. Related to #2806, but with a
different input and a different null variable.

### Versions

- validator_cli 7.0.8
- FHIR 4.0.1 and 5.0.0 (the fuller fixture also crashes 4.3.0)

### Reproduction

`min.json`:

```json
{"resourceType":"Patient","name":[{"_given":null}]}
```

```
java -jar validator_cli.jar min.json -version 4.0.1 -tx n/a
```

### Actual behavior

```text
org.hl7.fhir.exceptions.FHIRException: java.lang.NullPointerException: Cannot invoke "org.hl7.fhir.utilities.json.model.JsonProperty.getValue()" because "main" is null
Caused by: java.lang.NullPointerException: Cannot invoke "org.hl7.fhir.utilities.json.model.JsonProperty.getValue()" because "main" is null
	at org.hl7.fhir.services.elementmodel.JsonParser.parseChildPrimitive(JsonParser.java:624)
```

The single-valued case does not crash: `{"resourceType":"Patient","_birthDate":null}` validates normally.

### Expected behavior

A validation error, as for the other misshapen `_x` siblings. json.html (Representing primitive elements) says the `_x`
sibling of a repeating primitive is an array, aligned with the value array, and `null` there is only padding inside it.
A bare `null` in place of the array is a JSON shape error and should be reported as one, without aborting the validation.

### Probable cause

`parseChildPrimitive` takes the `_x` property (`fork`) without its value property (`main`). With a `null` fork and no
main, it calls `main.getValue()` on the repeating path before checking `main` for null.

### Proposed fix

Check `main` for null on that path, the way the single-valued path already does, and report the misshapen `_x` sibling
as a JSON shape error.

---

Evidencia:
- entrada mínima, control y logs en R4 y R5: `crash-min/` (bisección de `in-crash/primitive-pairs.json`, 196 ítems, en 7
  corridas: `crash-min/bisect.txt`);
- traza completa: `logs/hl7-crash-4.0.1.log`.
