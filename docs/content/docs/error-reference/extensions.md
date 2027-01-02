---
title: "Extension Errors"
linkTitle: "Extensions"
description: "Errors related to unknown, invalid, and modifier extensions."
weight: 5
---

Extension errors occur when FHIR extensions do not conform to their declared StructureDefinitions or violate the extension rules defined in the FHIR specification. Extensions are a core extensibility mechanism in FHIR, and the validator checks their URLs, contexts, values, and cardinality. Modifier extensions receive stricter treatment because they can change the meaning of the element they extend.

## Error Codes

| ID | Severity | Message |
|----|----------|---------|
| `EXTENSION_UNKNOWN` | warning | Unknown extension '{url}' |
| `EXTENSION_INVALID_CONTEXT` | error | Extension '{url}' is not allowed in context '{context}' |
| `EXTENSION_CONTEXT_INVARIANT` | error | Extension '{url}' is not allowed here: its context invariant '{expression}' does not hold |
| `EXTENSION_MISSING_URL` | error | Extension at '{path}' has no url |
| `EXTENSION_NO_VALUE` | error | Extension at '{path}' has no value[x] |
| `EXTENSION_MULTIPLE_VALUES` | error | Extension at '{path}' has multiple value[x] elements |
| `EXTENSION_WRONG_TYPE` | error | Extension '{url}' expects {expected}, got {type} |
| `EXTENSION_INVALID_URL` | error | Extension URL must be an absolute URL ({reason}): '{url}' |
| `EXTENSION_SUBEXTENSION_INVALID` | error | Sub-extension url '{url}' is not defined by the extension '{parent}' |
| `MODIFIER_EXTENSION_UNKNOWN` | error | Unknown modifier extension '{url}' |

---

## EXTENSION_UNKNOWN

An extension was found whose URL does not match any loaded StructureDefinition. The validator cannot verify the extension's structure or content. This is a warning because the extension may be valid but simply not loaded into the validator.

**Example:**

```json
{
  "resourceType": "Patient",
  "extension": [
    {
      "url": "http://example.org/fhir/StructureDefinition/custom-ext",
      "valueString": "some value"
    }
  ]
}
```

If the StructureDefinition for `http://example.org/fhir/StructureDefinition/custom-ext` is not loaded, the validator produces this warning.

**Fix:** Load the Implementation Guide or StructureDefinition that defines this extension:

```bash
gofhir-validator -ig http://example.org/fhir/ImplementationGuide/example patient.json
```

---

## EXTENSION_INVALID_CONTEXT

An extension is used on a target its definition does not allow (`StructureDefinition.context`; "Extensions SHALL only be used on a target that appears in their context list", defining-extensions.html). The target is the element that holds the extension, and the issue is reported there. What the target is comes from the definitions, not from its JSON path:

- an `element` context names an element id. The target matches the id of the element it instantiates and the element that one is based on (`Patient.text` is based on `DomainResource.text`), the element a contentReference points to, the root of its type and of each of the type's ancestors (`HumanName`, `Element`; `Patient`, `DomainResource`, `Resource`), and its path from the resource through the data types it is in (`Patient.name.given`). A context does not cover the elements under its target: `Patient` allows the resource's root, not `Patient.name`. `Element` also names the root of a resource that derives from `DomainResource` (defining-extensions.html in the R6 ballot: "a type of element and a expression of "Element" means that the extension can appear on any element and also on any DomainResource"; ADR-018), not of one that derives only from `Resource` (`Bundle`). The definition of the resource's type that the validation selected is used, whatever `meta.profile` says. `Base` names no resource in R4 and R4B, which define no such type (the HL7 validator allows it everywhere). A resource is also named by the interfaces its type implements: those its definition declares (R5: `CanonicalResource`, `MetadataResource`; the HL7 validator 6.10.4 does not match `MetadataResource` on R5's ValueSet, which declares it); in R4 and R4B, which declare none, `CanonicalResource` names the resources references.html lists as canonical, and `MetadataResource`, a logical model no resource derives from, names none, as in the HL7 validator; R4 and R4B use `structuredefinition-fhir-type`, `structuredefinition-normative-version` and, in R4B, `elementdefinition-bindingName` on targets their definitions leave out; those contexts are added to the published ones (ADR-004).
- an `extension` context names the extension that holds it: its url, whatever version the context pins, or `url#code` for a sub-extension of a complex extension;
- a `fhirpath` context selects the target: the expression is evaluated from the root of the resource the target is in (a contained resource's own root, with its container as `%rootResource`), and the target must be one of the nodes it returns. The same node, not an equal one: `Patient.name.where(use = 'official')` allows `Patient.name[0]` when that name is official, and not `Patient.contact[0].name`, however alike. An expression that returns no element, such as a boolean, allows no target;
- a definition with no context allows no target.

The context names the issue lists are the target's.

**Example:**

An extension defined with context `Patient` used on an Observation:

```json
{
  "resourceType": "Observation",
  "extension": [
    {
      "url": "http://example.org/fhir/StructureDefinition/patient-only-ext",
      "valueString": "not allowed here"
    }
  ]
}
```

**Fix:** Use the extension only in the contexts declared in its StructureDefinition, or update the extension definition to include the desired context.


---

## EXTENSION_CONTEXT_INVARIANT

An extension is used on a target its context allows, but one of its definition's context invariants (`StructureDefinition.contextInvariant`) does not hold. A context invariant is "a rule that is executed on the element that contains the extension when it is present" (defining-extensions.html): it is evaluated on the target, as a profile's invariant is: on a primitive, with its id and extensions; with `%rootResource` the container of a contained resource, and `resolve()` finding a fragment reference (`#id`) among the resources the target's resource contains, and any other reference among the entries of the innermost Bundle that holds it, then of the Bundles that hold that one. Its result is read as a boolean as the HL7 validator reads it: a single boolean is its value, nothing is false, and anything else is true. The issue is reported at the target, once, for the first invariant that does not hold.

**Example:** an extension for `Patient` with the context invariant `gender.exists()`, on a Patient with no gender.

---

## EXTENSION_MISSING_URL

An extension element was found that does not contain a `url` property. Every extension in FHIR must have a URL that identifies its definition.

**Example -- invalid resource:**

```json
{
  "resourceType": "Patient",
  "extension": [
    {
      "valueString": "missing url"
    }
  ]
}
```

**Fix:** Add the `url` property:

```json
{
  "resourceType": "Patient",
  "extension": [
    {
      "url": "http://example.org/fhir/StructureDefinition/my-ext",
      "valueString": "has url now"
    }
  ]
}
```

---

## EXTENSION_NO_VALUE

A simple extension (one without nested sub-extensions) has no `value[x]` element. Simple extensions must carry a value unless they are complex extensions with sub-extensions.

**Example -- invalid resource:**

```json
{
  "resourceType": "Patient",
  "extension": [
    {
      "url": "http://example.org/fhir/StructureDefinition/simple-ext"
    }
  ]
}
```

**Fix:** Add the appropriate value element:

```json
{
  "resourceType": "Patient",
  "extension": [
    {
      "url": "http://example.org/fhir/StructureDefinition/simple-ext",
      "valueString": "the value"
    }
  ]
}
```

{{< callout type="info" >}}
Complex extensions (those with nested `extension` elements) do not have a `value[x]` -- they carry their data in sub-extensions instead. This error only applies to simple extensions.
{{< /callout >}}

---

## EXTENSION_MULTIPLE_VALUES

An extension contains more than one `value[x]` element. Each extension can have at most one value.

**Example -- invalid resource:**

```json
{
  "resourceType": "Patient",
  "extension": [
    {
      "url": "http://example.org/fhir/StructureDefinition/my-ext",
      "valueString": "first",
      "valueInteger": 42
    }
  ]
}
```

**Fix:** Use only one `value[x]` element per extension:

```json
{
  "resourceType": "Patient",
  "extension": [
    {
      "url": "http://example.org/fhir/StructureDefinition/my-ext",
      "valueString": "first"
    }
  ]
}
```

---

## EXTENSION_WRONG_TYPE

The value type of the extension does not match the type declared in its StructureDefinition. For example, the extension definition specifies `valueCodeableConcept` but the resource provides `valueString`.

**Example:**

```json
{
  "resourceType": "Patient",
  "extension": [
    {
      "url": "http://hl7.org/fhir/StructureDefinition/patient-religion",
      "valueString": "Christian"
    }
  ]
}
```

If the extension definition declares the value type as `CodeableConcept`, providing a `valueString` is not valid.

**Fix:** Use the correct value type as declared in the StructureDefinition:

```json
{
  "resourceType": "Patient",
  "extension": [
    {
      "url": "http://hl7.org/fhir/StructureDefinition/patient-religion",
      "valueCodeableConcept": {
        "coding": [
          {
            "system": "http://terminology.hl7.org/CodeSystem/v3-ReligiousAffiliation",
            "code": "1013",
            "display": "Christian"
          }
        ]
      }
    }
  ]
}
```

---

## EXTENSION_INVALID_URL

The extension URL is not an absolute URL. Per FHIR R4 §2.5.0.1: *"The url SHALL be a URL, not a URN (e.g. not an OID or a UUID), and it SHALL be the canonical URL of a StructureDefinition that defines the extension."* Relative references and URNs are both rejected.

Note the bar is an absolute **URL**, not merely an absolute URI: `urn:uuid:…` and `ex:createdAt` are valid absolute URIs under RFC 3986, and neither is accepted here, because the specification names URNs as the case to exclude.

Child extensions inside a complex extension are the documented exception (*"Except for child extensions defined within complex extensions, the URL SHALL be an absolute URL"*): a relative url is resolved by name against the parent's definition, and one the parent does not declare is `EXTENSION_SUBEXTENSION_INVALID`.

**Example -- invalid resource:**

```json
{
  "resourceType": "Patient",
  "extension": [
    {
      "url": "my-custom-extension",
      "valueString": "bad"
    }
  ]
}
```

The URL `my-custom-extension` is a relative reference, not an absolute URL. `urn:oid:1.2.3.4.5` would be rejected too, for being a URN.

**Fix:** Use the full absolute URL:

```json
{
  "resourceType": "Patient",
  "extension": [
    {
      "url": "http://example.org/fhir/StructureDefinition/my-custom-extension",
      "valueString": "good"
    }
  ]
}
```

{{< callout type="info" >}}
This validation enforces a FHIR specification prose rule (§2.5.0.1). The `Extension.url` element in the StructureDefinition is typed as `System.String` without a regex constraint, so this check cannot be derived from the SD alone.

An extension whose URL is well-formed but whose definition cannot be resolved is a *different* case: that one only transgresses a `SHOULD` and is reported as a warning, not an error. See `docs/VALIDATION-GAPS.md`.
{{< /callout >}}

---

## EXTENSION_SUBEXTENSION_INVALID

A complex extension holds a part whose relative `url` its definition does not declare. The parts of a complex extension are *"local/relative to the reference to the extension definition"* (extensibility.html): a relative `url` can only name a part the definition declares, so one it does not declare has no meaning. The HL7 validator reports the same error (`Extension_EXT_SubExtension_Invalid`).

A part with an absolute `url` is an extension defined separately, which a complex extension may also hold: it is validated against its own definition, like any extension.

**Example -- invalid resource:**

```json
{
  "resourceType": "Patient",
  "extension": [{
    "url": "http://hl7.org/fhir/StructureDefinition/patient-nationality",
    "extension": [{"url": "nope", "valueString": "x"}]
  }]
}
```

`patient-nationality` declares the parts `code` and `period`; `nope` is neither.

**Fix:** Use a part the definition declares, or an extension defined separately, with its absolute URL.

---

## MODIFIER_EXTENSION_UNKNOWN

A modifier extension was found whose URL does not match any loaded StructureDefinition. Unlike regular unknown extensions (which produce warnings), unknown modifier extensions produce **errors** because modifier extensions can change the meaning of the containing element. Processing a resource with an unrecognized modifier extension is unsafe.

**Example:**

```json
{
  "resourceType": "Patient",
  "modifierExtension": [
    {
      "url": "http://example.org/fhir/StructureDefinition/unknown-modifier",
      "valueBoolean": true
    }
  ]
}
```

**Fix:** Load the StructureDefinition that defines this modifier extension, or remove the modifier extension if it is not needed.

{{< callout type="warning" >}}
Modifier extensions are treated more strictly than regular extensions because they can alter the meaning of the resource or element. An unknown modifier extension always produces an error, while an unknown regular extension produces only a warning.
{{< /callout >}}
