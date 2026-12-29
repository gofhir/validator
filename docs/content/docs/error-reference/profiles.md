---
title: "Profile Errors"
linkTitle: "Profiles"
description: "Errors related to profile resolution, validity, and type mismatches."
weight: 10
---

Profile errors occur when the validator cannot load, parse, or apply a StructureDefinition (profile) to a resource. Profiles are the foundation of FHIR validation -- they define what a valid resource looks like. If a profile cannot be resolved or does not match the resource type, validation cannot proceed correctly.

## Error Codes

| ID | Severity | Message |
|----|----------|---------|
| `PROFILE_NOT_FOUND` | warning | Profile '{url}' was not checked: {reason} |
| `PROFILE_INVALID` | error | Profile '{profile}' is not a valid StructureDefinition |
| `PROFILE_WRONG_TYPE` | error | Resource type '{type}' does not match profile type '{expected}' (profile '{url}') |

---

## PROFILE_NOT_FOUND

A profile the resource declares (`meta.profile`) does not resolve: no loaded StructureDefinition has its url, or none has the version it pins (`url|version`). A pinned version is used exactly, never another version of the same url (references.html#canonical). The resource is not checked against that profile; when none of the profiles it declares resolves, it is checked against its type's definition, as the HL7 validator checks it.

It is a warning at the `meta.profile` entry that declares the profile (`Patient.meta.profile[0]`, `Bundle.entry[0].resource.meta.profile[0]`), as HL7's `VALIDATION_VAL_PROFILE_UNKNOWN_ERROR`. It applies to the resource validated and to the resources it holds (Bundle entries, `contained`).

A profile **you** ask for (`-ig`, `WithProfile`, `ValidateWithProfile`, `ValidateWithCanonicalProfile`, `ValidateWithIG`) that does not resolve is not this warning: it is an error, `ErrRequestedProfile`, with no result, and the CLI exits with code `2` (see [Profiles that cannot be used](../api-reference/validator#profiles-that-cannot-be-used)).

**Common causes:**

- The Implementation Guide containing the profile is not loaded
- The profile URL has a typo
- The profile URL includes a version fragment that does not match the loaded version
- The profile has not been published or is not available in the configured registries

**Example:**

```json
{
  "resourceType": "Patient",
  "meta": { "profile": ["http://hl7.org/fhir/us/core/StructureDefinition/us-core-patient"] }
}
```

If the US Core Implementation Guide is not loaded, the validator cannot find the profile.

Validation output:

```text
WARNING: Profile 'http://hl7.org/fhir/us/core/StructureDefinition/us-core-patient' was not checked: no definition with its url is loaded
  MessageID: PROFILE_NOT_FOUND
```

**Fix:** Load the Implementation Guide that contains the profile:

```bash
gofhir-validator -package hl7.fhir.us.core#6.1.0 patient.json
```

Or programmatically:

```go
v, err := validator.New(
    validator.WithPackage("hl7.fhir.us.core", "6.1.0"),
)
```

---

## PROFILE_INVALID

The StructureDefinition was found but it is not a valid or usable profile. This can occur when:

- The StructureDefinition JSON is malformed
- Required fields are missing (e.g., no `snapshot` and no `differential`)
- The `kind` is not `resource`, `complex-type`, or `logical`
- The StructureDefinition references a base definition that cannot be resolved
- The snapshot could not be generated from the differential

**Example output:**

```text
ERROR: Profile 'http://example.org/fhir/StructureDefinition/broken-profile' is not a valid StructureDefinition
  MessageID: PROFILE_INVALID
```

**Fix:** Verify the StructureDefinition is complete and well-formed. Use the FHIR validator itself to validate the StructureDefinition resource:

```bash
gofhir-validator profile.json
```

Ensure the profile has either a `snapshot` element or a `differential` element with a resolvable `baseDefinition`.

---

## PROFILE_WRONG_TYPE

The resource's `resourceType` is not the type the profile constrains (`StructureDefinition.type`), for example a Patient validated against an Observation profile. The profile is not applied; the resource is still validated against the other profiles of its type, or else against its type's definition. A constraint on an ancestor type (`DomainResource`, `Resource`) is also of another type, since a profile cannot constrain an abstract type. The base definition of an ancestor type itself (`http://hl7.org/fhir/StructureDefinition/DomainResource`) is accepted and reports nothing: the definition of the resource's type already includes its rules. Another version of it, which the resource's type does not derive from, is of another type.

It is an error. A profile you ask for is reported once at the resource (`Patient`), however many times you ask for it; a declared one at each `meta.profile` entry that declares it (`Patient.meta.profile[0]`, `Bundle.entry[0].resource.meta.profile[0]`). The message names the profile as written, with its version.

**Example -- invalid usage:**

```bash
gofhir-validator -ig http://hl7.org/fhir/StructureDefinition/bp patient.json
```

Where `patient.json` contains:

```json
{
  "resourceType": "Patient",
  "name": [{ "family": "Smith" }]
}
```

And the blood pressure profile declares `"type": "Observation"`.

Validation output:

```text
ERROR: Resource type 'Patient' does not match profile type 'Observation' (profile 'http://hl7.org/fhir/StructureDefinition/bp')
  Path: Patient
  MessageID: PROFILE_WRONG_TYPE
```

**Fix:** Validate the resource against a profile that matches its resource type:

```bash
gofhir-validator -ig http://hl7.org/fhir/StructureDefinition/Patient patient.json
```

### Profile Declared in meta.profile

Resources can declare which profiles they claim to conform to via `meta.profile`. The validator uses these declarations to select which profiles to validate against:

```json
{
  "resourceType": "Patient",
  "meta": {
    "profile": [
      "http://hl7.org/fhir/us/core/StructureDefinition/us-core-patient"
    ]
  },
  "name": [{ "family": "Smith" }]
}
```

If a profile listed in `meta.profile` cannot be found, the validator reports a `PROFILE_NOT_FOUND` warning at that entry, and checks the resource against its type's definition. A resource held in another (a Bundle entry, `contained`) is checked against the profiles it declares the same way.

## Profile Resolution Chain

The validator resolves profiles by following the derivation chain:

```text
Custom Profile
  -> baseDefinition: US Core Patient
    -> baseDefinition: Patient
      -> baseDefinition: DomainResource
        -> baseDefinition: Resource
```

At each level, the validator merges constraints from the profile with its base. If any profile in the chain cannot be resolved, the profile has no snapshot, and the validator reports `PROFILE_SNAPSHOT_FAILED` naming the missing link.

{{< callout type="info" >}}
All validation rules come from StructureDefinitions. The validator loads the profile, resolves the full derivation chain, generates a snapshot if needed, and then validates the resource against the merged constraints. No resource-type-specific logic is hardcoded.
{{< /callout >}}
