// Package issue provides diagnostic message templates for FHIR validation.
package issue

import (
	"fmt"
	"strings"
)

// DiagnosticID identifies a specific diagnostic message.
type DiagnosticID string

// Diagnostic IDs for structural validation (M1).
const (
	DiagStructureUnknownElement DiagnosticID = "STRUCTURE_UNKNOWN_ELEMENT"
	// DiagStructureTypeNotAllowed: a value of a choice element is of a type that a definition
	// governing it does not allow (ElementDefinition.type).
	DiagStructureTypeNotAllowed DiagnosticID = "STRUCTURE_TYPE_NOT_ALLOWED"
	DiagStructureInvalidJSON    DiagnosticID = "STRUCTURE_INVALID_JSON"
	DiagStructureNoResourceType DiagnosticID = "STRUCTURE_NO_RESOURCE_TYPE"
	// DiagStructureResourceTypeWrongJSONType: resourceType is present but is not a string (json.html#resources).
	DiagStructureResourceTypeWrongJSONType DiagnosticID = "STRUCTURE_RESOURCE_TYPE_WRONG_JSON_TYPE"
	DiagStructureUnknownResource           DiagnosticID = "STRUCTURE_UNKNOWN_RESOURCE"
	DiagStructureAbstractResource          DiagnosticID = "STRUCTURE_ABSTRACT_RESOURCE"
	DiagStructureInvalidChoiceType         DiagnosticID = "STRUCTURE_INVALID_CHOICE_TYPE"
	DiagStructureChoiceMutualExclusion     DiagnosticID = "STRUCTURE_CHOICE_MUTUAL_EXCLUSION"
	DiagStructureNoType                    DiagnosticID = "STRUCTURE_NO_TYPE"
	DiagContainedDuplicateID               DiagnosticID = "CONTAINED_DUPLICATE_ID"
	// A value written otherwise than its element says (json.html): an array for an element that
	// repeats, an object for a complex type or a resource, a simple value for a primitive.
	DiagStructureArrayExpected  DiagnosticID = "STRUCTURE_ARRAY_EXPECTED"
	DiagStructureObjectExpected DiagnosticID = "STRUCTURE_OBJECT_EXPECTED"
	DiagStructureValueExpected  DiagnosticID = "STRUCTURE_VALUE_EXPECTED"
	// An element written as an empty object: an element has a value or children (ele-1), and an
	// object has content (json.html).
	DiagStructureEmptyObject DiagnosticID = "STRUCTURE_EMPTY_OBJECT"
	// Un elemento que se repite escrito como array vacío: json.html dice que una propiedad sin valores
	// se omite (los releases que lo dicen del array de un primitivo están en pkg/structural).
	DiagStructureArrayEmpty DiagnosticID = "STRUCTURE_ARRAY_EMPTY"
	// DiagStructureDuplicateProperty: un objeto JSON repite un nombre (json.html: «Property names SHALL be
	// unique»); vale el primer valor.
	DiagStructureDuplicateProperty DiagnosticID = "STRUCTURE_DUPLICATE_PROPERTY"
	// DiagStructureInvalidUTF8: un string JSON, nombre o valor, trae bytes que no son UTF-8 (json.html: «The
	// character encoding is always UTF-8»; RFC 3629 §3). Se lee cada secuencia mala como U+FFFD.
	DiagStructureInvalidUTF8 DiagnosticID = "STRUCTURE_INVALID_UTF8"
	// DiagStructureLoneSurrogate: un string JSON trae un escape \uD800-\uDFFF que no forma un par. Según
	// datatypes.html, un string es «A sequence of Unicode characters», y un surrogate no es un escalar Unicode (inferencia;
	// la severidad es decisión del usuario). Se lee como U+FFFD.
	DiagStructureLoneSurrogate DiagnosticID = "STRUCTURE_LONE_SURROGATE"
	// DiagStructureExtensionOnXMLAttribute: la sombra "_x" de un elemento que se representa como atributo XML
	// (ElementDefinition.representation = xmlAttr: Element.id, Extension.url) lleva "extension", que ese elemento no
	// admite (element.html#id; R5 extensibility.html).
	DiagStructureExtensionOnXMLAttribute DiagnosticID = "STRUCTURE_EXTENSION_ON_XML_ATTRIBUTE"
)

// Diagnostic IDs for cardinality validation (M2).
const (
	DiagCardinalityMin DiagnosticID = "CARDINALITY_MIN"
	DiagCardinalityMax DiagnosticID = "CARDINALITY_MAX"
)

// Diagnostic IDs for binding validation (M7).
const (
	DiagBindingRequired           DiagnosticID = "BINDING_REQUIRED"
	DiagBindingExtensible         DiagnosticID = "BINDING_EXTENSIBLE"
	DiagBindingExtensibleOther    DiagnosticID = "BINDING_EXTENSIBLE_OTHER_SYSTEM"
	DiagBindingExtensibleUnknown  DiagnosticID = "BINDING_EXTENSIBLE_UNKNOWN_SYSTEM"
	DiagBindingUnresolved         DiagnosticID = "BINDING_UNRESOLVED"
	DiagBindingExtensibleNoCoding DiagnosticID = "BINDING_EXTENSIBLE_NO_CODING"
	// DiagHolderProfileNotFound: a profile an element's type.profile names for the resource it holds
	// does not resolve.
	DiagHolderProfileNotFound DiagnosticID = "HOLDER_PROFILE_NOT_FOUND"
	// DiagHolderProfileNoMatch: a held resource conforms to none of the profiles its element allows
	// for it (alternatives).
	DiagHolderProfileNoMatch DiagnosticID = "HOLDER_PROFILE_NO_MATCH"
	// DiagHolderProfileMultipleMatches: a held resource conforms to more than one of the profiles its
	// element allows for it (alternatives).
	DiagHolderProfileMultipleMatches DiagnosticID = "HOLDER_PROFILE_MULTIPLE_MATCHES"
	// DiagProfileNoMatch: a value conforms to none of the profiles its element's type declares for it
	// (ElementDefinition.type.profile, alternatives).
	DiagProfileNoMatch DiagnosticID = "PROFILE_NO_MATCH"
	// DiagProfileMultipleMatches: a value conforms to more than one of the profiles its element's type
	// declares for it (alternatives).
	DiagProfileMultipleMatches DiagnosticID = "PROFILE_MULTIPLE_MATCHES"
	// DiagBindingRequiredNoCoding: none of a CodeableConcept's codings is in the value set of its
	// required binding.
	DiagBindingRequiredNoCoding DiagnosticID = "BINDING_REQUIRED_NO_CODING"
	DiagBindingDisplayMismatch  DiagnosticID = "BINDING_DISPLAY_MISMATCH"
	DiagBindingTextOnlyWarning  DiagnosticID = "BINDING_TEXT_ONLY_WARNING"
	// DiagBindingRequiredNoCode: a CodeableConcept under a required binding carries no code at all
	// (only text, or no coding with a code), so it cannot be from the value set.
	DiagBindingRequiredNoCode   DiagnosticID = "BINDING_REQUIRED_NO_CODE"
	DiagBindingCannotValidate   DiagnosticID = "BINDING_CANNOT_VALIDATE"
	DiagBindingValueSetNotFound DiagnosticID = "BINDING_VALUESET_NOT_FOUND"
	DiagCodeNotInCodeSystem     DiagnosticID = "CODE_NOT_IN_CODESYSTEM"
	DiagCodeSystemNotFound      DiagnosticID = "CODESYSTEM_NOT_FOUND"
	// DiagCodeSystemURIInvalid: a Coding's system, no CodeSystem's, is not a valid code system
	// URI (a build.fhir.org URL, one in HL7's namespace HL7 does not publish, a value set's URL).
	DiagCodeSystemURIInvalid DiagnosticID = "CODESYSTEM_URI_INVALID"
	// DiagCodeSystemExampleContent: a Coding's CodeSystem has example content only, which cannot tell
	// whether its code is right.
	DiagCodeSystemExampleContent DiagnosticID = "CODESYSTEM_EXAMPLE_CONTENT"
	// DiagCodingNoCodeInConcept: a CodeableConcept's coding names a known code system and no code.
	DiagCodingNoCodeInConcept DiagnosticID = "CODING_NO_CODE_IN_CONCEPT"
	// DiagCodeSystemNoCodes: the CodeSystem includes none of its codes (content not-present), so
	// a code cannot be checked against it.
	DiagCodeSystemNoCodes DiagnosticID = "CODESYSTEM_NO_CODES"
	// DiagCodeSystemVersionNotFound: a Coding names a version of a known CodeSystem that is not
	// loaded, so its code cannot be checked in that version.
	DiagCodeSystemVersionNotFound DiagnosticID = "CODESYSTEM_VERSION_NOT_FOUND"
	// DiagCodeNotInPartialCodeSystem: the code is not among those a CodeSystem that includes only
	// some of its codes (content fragment or example) includes, so it may still be one of its codes.
	DiagCodeNotInPartialCodeSystem DiagnosticID = "CODE_NOT_IN_PARTIAL_CODESYSTEM"
	DiagCodingNoSystem             DiagnosticID = "CODING_NO_SYSTEM"
	// DiagCodingNoCode was a Coding with a system and no code, which Coding.code (0..1) allows.
	//
	// Deprecated: no longer reported; a required binding reports DiagBindingRequiredNoCode.
	DiagCodingNoCode DiagnosticID = "CODING_NO_CODE"
)

// Diagnostic IDs for extension validation (M8).
const (
	DiagExtensionNoURL            DiagnosticID = "EXTENSION_NO_URL"
	DiagExtensionUnknown          DiagnosticID = "EXTENSION_UNKNOWN"
	DiagModifierExtensionUnknown  DiagnosticID = "MODIFIER_EXTENSION_UNKNOWN"
	DiagExtensionInvalidContext   DiagnosticID = "EXTENSION_INVALID_CONTEXT"
	DiagExtensionContextInvariant DiagnosticID = "EXTENSION_CONTEXT_INVARIANT"
	DiagExtensionValueRequired    DiagnosticID = "EXTENSION_VALUE_REQUIRED"
	DiagExtensionValueNotAllowed  DiagnosticID = "EXTENSION_VALUE_NOT_ALLOWED"
	// DiagExtensionSubExtensionInvalid: a complex extension holds an extension whose relative url
	// names no part its definition declares.
	DiagExtensionSubExtensionInvalid DiagnosticID = "EXTENSION_SUBEXTENSION_INVALID"
	// Deprecated: no longer reported. A part of a complex extension its definition does not declare
	// is DiagExtensionSubExtensionInvalid when its url is relative, and is validated as any
	// extension when it is absolute.
	DiagExtensionNestedUnknown DiagnosticID = "EXTENSION_NESTED_UNKNOWN"
	DiagExtensionInvalidURL    DiagnosticID = "EXTENSION_INVALID_URL"
)

// Diagnostic IDs for reference validation (M9).
const (
	DiagReferenceInvalidFormat     DiagnosticID = "REFERENCE_INVALID_FORMAT"
	DiagReferenceInvalidTarget     DiagnosticID = "REFERENCE_INVALID_TARGET"
	DiagReferenceTypeMismatch      DiagnosticID = "REFERENCE_TYPE_MISMATCH"
	DiagReferenceNotInBundle       DiagnosticID = "REFERENCE_NOT_IN_BUNDLE"
	DiagReferenceContainedNotFound DiagnosticID = "REFERENCE_CONTAINED_NOT_FOUND"
	DiagReferenceAggregationMode   DiagnosticID = "REFERENCE_AGGREGATION_MODE"
	// DiagReferenceContainerNotFound: "#", the reference a contained resource makes to the resource
	// that contains it, made from a resource that is not contained.
	DiagReferenceContainerNotFound DiagnosticID = "REFERENCE_CONTAINER_NOT_FOUND"
	// DiagReferenceRelativeNoFullURL: a relative reference made in a Bundle entry that must have a
	// fullUrl and has none, which leaves it no base.
	DiagReferenceRelativeNoFullURL DiagnosticID = "REFERENCE_RELATIVE_NO_FULLURL"
	// DiagReferenceTargetProfile: the resource a reference resolves to conforms to none of the
	// profiles of its type its element allows (ElementDefinition.type.targetProfile).
	DiagReferenceTargetProfile DiagnosticID = "REFERENCE_TARGET_PROFILE"
	// DiagReferenceMultipleMatches: several entries of the Bundle match a reference
	// (bundle.html#references: "it is ambiguous which is correct").
	DiagReferenceMultipleMatches DiagnosticID = "REFERENCE_MULTIPLE_MATCHES"
)

// Diagnostic IDs for Bundle validation.
const (
	DiagBundleFullURLMismatch DiagnosticID = "BUNDLE_FULLURL_ID_MISMATCH"
	// DiagBundleFullURLNotAbsolute: Bundle.entry.fullUrl is not an absolute URL.
	DiagBundleFullURLNotAbsolute DiagnosticID = "BUNDLE_FULLURL_NOT_ABSOLUTE"
	// DiagBundleFullURLNoID: a RESTful fullUrl names an id, and the entry's resource has none.
	DiagBundleFullURLNoID DiagnosticID = "BUNDLE_FULLURL_NO_ID"
)

// Diagnostic IDs for constraint validation (M10).
const (
	DiagConstraintFailed       DiagnosticID = "CONSTRAINT_FAILED"
	DiagConstraintCompileError DiagnosticID = "CONSTRAINT_COMPILE_ERROR"
	// DiagConstraintEvalError is reported only when evaluation stops at the validator's own time
	// limit. Any other evaluation error is DiagConstraintFailed, at the constraint's severity, as
	// in the HL7 validator.
	DiagConstraintEvalError DiagnosticID = "CONSTRAINT_EVAL_ERROR"
)

// Diagnostic IDs for slicing validation.
const (
	DiagSlicingNoMatch        DiagnosticID = "SLICING_NO_MATCH"
	DiagSlicingCardinalityMin DiagnosticID = "SLICING_CARDINALITY_MIN"
	DiagSlicingCardinalityMax DiagnosticID = "SLICING_CARDINALITY_MAX"
	// DiagSlicingMultipleMatch: an element matches more than one slice (plan A, decision D-1).
	DiagSlicingMultipleMatch DiagnosticID = "SLICING_MULTIPLE_MATCH"
	// DiagSlicingCannotEvaluate: a discriminator could not be evaluated for a slice, e.g. its
	// profile could not be resolved (decisions D-2, D-3); the slice does not match.
	DiagSlicingCannotEvaluate DiagnosticID = "SLICING_CANNOT_BE_EVALUATED"
	// DiagSlicingMembershipUnknown: a required-binding discriminator could not be decided because
	// ValueSet membership is unknown (decision D-6); the slice does not match.
	DiagSlicingMembershipUnknown DiagnosticID = "SLICING_MEMBERSHIP_UNKNOWN"
	// DiagSlicingOrder: an element of an ordered slicing comes after one of a later slice (D-4).
	DiagSlicingOrder DiagnosticID = "SLICING_ORDER"
	// DiagSlicingOpenAtEnd: an element in no slice comes before one in a slice, where the slicing
	// allows other content only at the end (D-5).
	DiagSlicingOpenAtEnd DiagnosticID = "SLICING_OPEN_AT_END"
)

// Diagnostic IDs for $validate mode validation.
const (
	DiagModeUpdateRequiresID DiagnosticID = "MODE_UPDATE_REQUIRES_ID"
	DiagModeDeleteRequiresID DiagnosticID = "MODE_DELETE_REQUIRES_ID"
)

// Diagnostic IDs for UCUM validation.
const (
	DiagUCUMInvalidCode DiagnosticID = "UCUM_INVALID_CODE"
)

// IDs de diagnóstico de las reglas de un tipo de dato que salen del texto de la especificación (ADR-007).
const (
	DiagTypeIdentifierSystemNotAbsolute DiagnosticID = "TYPE_IDENTIFIER_SYSTEM_NOT_ABSOLUTE"
	DiagTypeAttachmentSizeMismatch      DiagnosticID = "TYPE_ATTACHMENT_SIZE_MISMATCH"
	DiagTypeAttachmentHashMismatch      DiagnosticID = "TYPE_ATTACHMENT_HASH_MISMATCH"
	DiagTypeAttachmentHashNotChecked    DiagnosticID = "TYPE_ATTACHMENT_HASH_NOT_CHECKED"
)

// Diagnostic IDs for the URIs the specification requires to be absolute (ADR-015).
const (
	DiagValueSetSystemNotAbsolute DiagnosticID = "VALUESET_SYSTEM_NOT_ABSOLUTE"
	DiagCanonicalURLNotAbsolute   DiagnosticID = "CANONICAL_URL_NOT_ABSOLUTE"
)

// Diagnostic IDs for primitive type validation (M3).
const (
	DiagTypeInvalidBoolean     DiagnosticID = "TYPE_INVALID_BOOLEAN"
	DiagTypeInvalidInteger     DiagnosticID = "TYPE_INVALID_INTEGER"
	DiagTypeInvalidDecimal     DiagnosticID = "TYPE_INVALID_DECIMAL"
	DiagTypeInvalidString      DiagnosticID = "TYPE_INVALID_STRING"
	DiagTypeInvalidDate        DiagnosticID = "TYPE_INVALID_DATE"
	DiagTypeInvalidDateTime    DiagnosticID = "TYPE_INVALID_DATETIME"
	DiagTypeInvalidTime        DiagnosticID = "TYPE_INVALID_TIME"
	DiagTypeInvalidInstant     DiagnosticID = "TYPE_INVALID_INSTANT"
	DiagTypeInvalidURI         DiagnosticID = "TYPE_INVALID_URI"
	DiagTypeInvalidURL         DiagnosticID = "TYPE_INVALID_URL"
	DiagTypeInvalidUUID        DiagnosticID = "TYPE_INVALID_UUID"
	DiagTypeInvalidOID         DiagnosticID = "TYPE_INVALID_OID"
	DiagTypeInvalidID          DiagnosticID = "TYPE_INVALID_ID"
	DiagTypeInvalidCode        DiagnosticID = "TYPE_INVALID_CODE"
	DiagTypeInvalidBase64      DiagnosticID = "TYPE_INVALID_BASE64"
	DiagTypeInvalidPositiveInt DiagnosticID = "TYPE_INVALID_POSITIVE_INT"
	DiagTypeInvalidUnsignedInt DiagnosticID = "TYPE_INVALID_UNSIGNED_INT"
	DiagTypeWrongJSONType      DiagnosticID = "TYPE_WRONG_JSON_TYPE"
	DiagTypeInvalidFormat      DiagnosticID = "TYPE_INVALID_FORMAT"
	// DiagTypeStringTooLong: a text has more characters than the maxLength of its primitive type.
	DiagTypeStringTooLong DiagnosticID = "TYPE_STRING_TOO_LONG"
	// DiagTypeStringControlCharacter: a string, or a type that derives from it, has a character below U+0020 other
	// than tab, LF and CR, which it should not (ADR-012).
	DiagTypeStringControlCharacter DiagnosticID = "TYPE_STRING_CONTROL_CHARACTER"
	// DiagTypeMarkdownControlCharacter: the same in a markdown of R4 or R4B, which shall not have one.
	DiagTypeMarkdownControlCharacter DiagnosticID = "TYPE_MARKDOWN_CONTROL_CHARACTER"
	// DiagTypeProfileNotFound: the one profile an element's type declares (type.profile) is not
	// loaded, not in the version it pins, or has no snapshot, so the value cannot be checked
	// against it.
	DiagTypeProfileNotFound DiagnosticID = "TYPE_PROFILE_NOT_FOUND"
	// DiagProfileNotFound: a profile a resource declares (meta.profile), or is asked to be validated
	// against, does not resolve: no definition has its url, or none has the version it pins
	// (references.html#canonical). The resource is not checked against it.
	DiagProfileNotFound DiagnosticID = "PROFILE_NOT_FOUND"
	// DiagProfileWrongType: a profile the resource declares, or is asked to be validated against,
	// constrains another type than the resource's (StructureDefinition.type), so it is not applied.
	DiagProfileWrongType DiagnosticID = "PROFILE_WRONG_TYPE"
	// DiagProfileSnapshotFailed: a profile the resource is validated against resolves, but its
	// snapshot cannot be generated from its differential, so the resource is not validated against it.
	DiagProfileSnapshotFailed DiagnosticID = "PROFILE_SNAPSHOT_FAILED"
	// DiagProfileDifferentialIgnored: an element of a profile's differential names nothing its base
	// has, so its snapshot leaves it out.
	DiagProfileDifferentialIgnored DiagnosticID = "PROFILE_DIFFERENTIAL_IGNORED"

	// Fixed and pattern values (ElementDefinition.fixed[x], pattern[x]), reported at the element of
	// the value that differs.
	//
	// DiagFixedValueMismatch: a primitive differs from the fixed or pattern value's.
	DiagFixedValueMismatch DiagnosticID = "FIXED_VALUE_MISMATCH"
	// DiagFixedValueMissing: an element the fixed or pattern value has is missing.
	DiagFixedValueMissing DiagnosticID = "FIXED_VALUE_MISSING"
	// DiagFixedValueExtra: an element a fixed value does not have is present ("missing
	// elements/attributes must also be missing").
	DiagFixedValueExtra DiagnosticID = "FIXED_VALUE_EXTRA"
	// DiagPatternItemUnmatched: an item of a pattern's array matches no item of the value's.
	DiagPatternItemUnmatched DiagnosticID = "PATTERN_ITEM_UNMATCHED"
)

// DiagnosticTemplate defines the structure for a diagnostic message.
type DiagnosticTemplate struct {
	ID       DiagnosticID
	Severity Severity
	Code     Code
	Template string
}

// diagnosticTemplates maps diagnostic IDs to their templates.
// Templates use {placeholder} syntax for variable substitution.
var diagnosticTemplates = map[DiagnosticID]DiagnosticTemplate{
	// Structural (M1)
	DiagStructureUnknownElement: {
		Severity: SeverityError,
		Code:     CodeStructure,
		Template: "Unknown element '{element}'",
	},
	DiagStructureTypeNotAllowed: {
		Severity: SeverityError,
		Code:     CodeStructure,
		Template: "The profile '{profile}' allows the type(s) {types} but found type {type}",
	},
	DiagStructureInvalidJSON: {
		Severity: SeverityError,
		Code:     CodeStructure,
		Template: "Invalid JSON: {error}",
	},
	DiagStructureNoResourceType: {
		Severity: SeverityError,
		Code:     CodeStructure,
		Template: "Missing 'resourceType' property",
	},
	DiagStructureResourceTypeWrongJSONType: {
		Severity: SeverityError,
		Code:     CodeStructure,
		Template: "The JSON element 'resourceType' has the wrong JSON type: {type}",
	},
	DiagContainedDuplicateID: {
		Severity: SeverityError,
		Code:     CodeInvalid,
		Template: "Duplicate ID for contained resource: {id}",
	},
	DiagStructureUnknownResource: {
		Severity: SeverityError,
		Code:     CodeStructure,
		Template: "Unknown resourceType '{type}'",
	},
	DiagStructureAbstractResource: {
		Severity: SeverityError,
		Code:     CodeStructure,
		Template: "Resource type '{type}' is abstract, so no instance can have it",
	},
	DiagStructureInvalidChoiceType: {
		Severity: SeverityError,
		Code:     CodeStructure,
		Template: "Invalid choice type '{element}' for {path}",
	},
	DiagStructureChoiceMutualExclusion: {
		Severity: SeverityError,
		Code:     CodeStructure,
		Template: "Only one variant of choice type '{basePath}[x]' is allowed, but found: {variants}",
	},
	DiagStructureNoType: {
		Severity: SeverityError,
		Code:     CodeStructure,
		Template: "StructureDefinition has no type",
	},
	DiagStructureArrayExpected: {
		Severity: SeverityError,
		Code:     CodeStructure,
		Template: "'{element}' repeats: it must be a JSON array, not {found}",
	},
	DiagStructureObjectExpected: {
		Severity: SeverityError,
		Code:     CodeStructure,
		Template: "'{element}' must be a JSON object, not {found}",
	},
	DiagStructureValueExpected: {
		Severity: SeverityError,
		Code:     CodeStructure,
		Template: "'{element}' is a primitive: it must be a simple value, not {found}",
	},
	DiagStructureEmptyObject: {
		Severity: SeverityError,
		Code:     CodeStructure,
		Template: "'{element}' is an empty object: an element must have a value or children",
	},
	DiagStructureExtensionOnXMLAttribute: {
		Severity: SeverityError,
		Code:     CodeStructure,
		Template: "Extensions are not allowed on '{element}', which is represented as an XML attribute",
	},
	DiagStructureArrayEmpty: {
		Severity: SeverityError,
		Code:     CodeStructure,
		Template: "'{element}' is an empty array: a property with no values must be omitted",
	},

	DiagStructureDuplicateProperty: {
		Severity: SeverityError,
		Code:     CodeInvalid,
		Template: "The JSON property '{name}' is a duplicate and will be ignored",
	},
	DiagStructureInvalidUTF8: {
		Severity: SeverityError,
		Code:     CodeInvalid,
		Template: "The JSON {kind} '{value}' is not valid UTF-8; its invalid bytes are read as U+FFFD",
	},
	DiagStructureLoneSurrogate: {
		Severity: SeverityError,
		Code:     CodeInvalid,
		Template: "The JSON {kind} '{value}' contains an unpaired surrogate escape; it is read as U+FFFD",
	},

	// Cardinality (M2)
	DiagCardinalityMin: {
		Severity: SeverityError,
		Code:     CodeRequired,
		Template: "Minimum cardinality of '{path}' is {min}, but found {count}",
	},
	DiagCardinalityMax: {
		Severity: SeverityError,
		Code:     CodeValue,
		Template: "Maximum cardinality of '{path}' is {max}, but found {count}",
	},

	// Primitive Types (M3)
	DiagTypeWrongJSONType: {
		Severity: SeverityError,
		Code:     CodeValue,
		Template: "Error parsing JSON: the primitive value must be a {expected}",
	},
	DiagTypeInvalidFormat: {
		Severity: SeverityError,
		Code:     CodeValue,
		Template: "Value '{value}' does not match expected format for type {type}",
	},
	DiagTypeStringTooLong: {
		Severity: SeverityError,
		Code:     CodeInvalid,
		Template: "String length {count} exceeds maximum {max}",
	},
	DiagTypeStringControlCharacter: {
		Severity: SeverityWarning,
		Code:     CodeInvalid,
		Template: "String contains control characters, which it should not: {characters}",
	},
	DiagTypeMarkdownControlCharacter: {
		Severity: SeverityError,
		Code:     CodeInvalid,
		Template: "Markdown contains control characters, which it SHALL NOT: {characters}",
	},
	DiagTypeInvalidDate: {
		Severity: SeverityError,
		Code:     CodeValue,
		Template: "Not a valid date: '{value}'",
	},
	DiagTypeInvalidDateTime: {
		Severity: SeverityError,
		Code:     CodeValue,
		Template: "Not a valid dateTime: '{value}'",
	},
	DiagTypeInvalidBoolean: {
		Severity: SeverityError,
		Code:     CodeValue,
		Template: "Error parsing JSON: the primitive value must be a boolean",
	},
	DiagTypeInvalidInteger: {
		Severity: SeverityError,
		Code:     CodeValue,
		Template: "Error parsing JSON: the primitive value must be a number",
	},
	DiagTypeInvalidString: {
		Severity: SeverityError,
		Code:     CodeValue,
		Template: "Error parsing JSON: the primitive value must be a string",
	},

	// Binding (M7)
	DiagBindingRequired: {
		Severity: SeverityError,
		Code:     CodeCodeInvalid,
		Template: "The value provided ('{code}') is not in the value set '{valueSet}' (required){detail}",
	},
	DiagBindingExtensible: {
		Severity: SeverityWarning,
		Code:     CodeCodeInvalid,
		Template: "The value provided ('{code}') is not in the value set '{valueSet}' (extensible){detail}",
	},
	// The code's system is not among those the ValueSet declares: an extensible binding permits it
	// only where the value set has no suitable code, which cannot be judged, so a warning, as HL7
	// reports it (information for a system HL7 checks on a server only).
	DiagBindingExtensibleOther: {
		Severity: SeverityWarning,
		Code:     CodeCodeInvalid,
		Template: "The value provided ('{code}') is not in the value set '{valueSet}', and comes from a system the value set does not declare (an extensible binding permits it only where the value set has no suitable code){detail}",
	},
	// Membership could not be established, so neither acceptance nor rejection
	// can be justified; reported at the same severity as a plain extensible miss.
	DiagBindingExtensibleUnknown: {
		Severity: SeverityWarning,
		Code:     CodeCodeInvalid,
		Template: "The value provided ('{code}') is not in the value set '{valueSet}' (extensible); whether its system belongs to the value set could not be determined{detail}",
	},
	DiagBindingDisplayMismatch: {
		Severity: SeverityError,
		Code:     CodeCodeInvalid,
		Template: "Display '{provided}' for code '{code}' does not match expected '{expected}'",
	},
	DiagBindingRequiredNoCode: {
		Severity: SeverityError,
		Code:     CodeCodeInvalid,
		Template: "No code provided, and a code is required from the value set '{valueSet}'",
	},
	DiagBindingTextOnlyWarning: {
		Severity: SeverityWarning,
		Code:     CodeCodeInvalid,
		Template: "No code provided, and a code should be provided from the value set '{valueSet}' (extensible)",
	},
	// Emitted when no terminology source could decide a binding. Declared at error
	// severity for UnresolvedError; under the default policy it is reported through
	// AddInfoWithID, which lowers it to information.
	DiagBindingUnresolved: {
		Severity: SeverityError,
		Code:     CodeCodeInvalid,
		Template: "The value provided ('{code}') could not be checked against value set '{valueSet}': no terminology source could resolve it{detail}",
	},
	DiagBindingCannotValidate: {
		Severity: SeverityInformation,
		Code:     CodeInformational,
		Template: "Code '{code}' in system '{system}' cannot be validated - external terminology system requires a terminology server",
	},
	DiagBindingValueSetNotFound: {
		Severity: SeverityWarning,
		Code:     CodeNotFound,
		Template: "ValueSet '{valueSet}' not found",
	},
	DiagCodeNotInCodeSystem: {
		Severity: SeverityError,
		Code:     CodeCodeInvalid,
		Template: "The code '{code}' is not valid in the CodeSystem '{system}'",
	},
	DiagCodeSystemNotFound: {
		Severity: SeverityWarning,
		Code:     CodeProcessing,
		Template: "CodeSystem is unknown and can't be validated: {system} for '{systemCode}'",
	},
	DiagCodingNoCodeInConcept: {
		Severity: SeverityWarning,
		Code:     CodeCodeInvalid,
		Template: "No code is provided for the code system '{system}'",
	},
	DiagCodeSystemExampleContent: {
		Severity: SeverityWarning,
		Code:     CodeProcessing,
		Template: "The CodeSystem '{codeSystem}' has example content only (content '{content}'), so the code '{code}' cannot be validated",
	},
	DiagCodeSystemURIInvalid: {
		Severity: SeverityError,
		Code:     CodeCodeInvalid,
		Template: "The code system URI '{system}' is not valid: {reason}",
	},
	DiagCodeSystemVersionNotFound: {
		Severity: SeverityWarning,
		Code:     CodeNotFound,
		Template: "The CodeSystem '{system}' version '{version}' is not known ({known}), so its codes cannot be validated",
	},
	DiagCodeSystemNoCodes: {
		Severity: SeverityInformation,
		Code:     CodeUnknown,
		Template: "The CodeSystem '{codeSystem}' includes none of its codes (content '{content}'), so the code '{code}' cannot be validated",
	},
	DiagCodeNotInPartialCodeSystem: {
		Severity: SeverityWarning,
		Code:     CodeCodeInvalid,
		Template: "The code '{code}' is not among the codes the CodeSystem '{codeSystem}' includes, which are only some of its codes (content '{content}'), so it cannot be validated",
	},
	DiagHolderProfileNotFound: {
		Severity: SeverityError,
		Code:     CodeNotFound,
		Template: "The profile '{url}' the element allows for the resource it holds is not found",
	},
	DiagHolderProfileNoMatch: {
		Severity: SeverityError,
		Code:     CodeStructure,
		Template: "The resource conforms to none of the profiles the element that holds it allows ({profiles})",
	},
	DiagHolderProfileMultipleMatches: {
		Severity: SeverityWarning,
		Code:     CodeInformational,
		Template: "The resource conforms to more than one of the profiles the element that holds it allows ({profiles})",
	},
	DiagProfileNoMatch: {
		Severity: SeverityError,
		Code:     CodeStructure,
		Template: "The value conforms to none of the profiles its element's type allows ({profiles})",
	},
	DiagProfileMultipleMatches: {
		Severity: SeverityWarning,
		Code:     CodeInformational,
		Template: "The value conforms to more than one of the profiles its element's type allows ({profiles})",
	},
	DiagBindingRequiredNoCoding: {
		Severity: SeverityError,
		Code:     CodeCodeInvalid,
		Template: "None of the codings provided are in the value set '{valueSet}', and a coding from this value set is required (codes = {codes})",
	},
	DiagBindingExtensibleNoCoding: {
		Severity: SeverityWarning,
		Code:     CodeProcessing,
		Template: "None of the codings provided are in the value set '{valueSet}', and a coding should come from this value set unless it has no suitable code (note that the validator cannot judge what is suitable) (codes = {codes})",
	},
	DiagCodingNoSystem: {
		Severity: SeverityWarning,
		Code:     CodeProcessing,
		Template: "Coding has no system. A code with no system has no defined meaning, and it cannot be validated. A system should be provided",
	},
	DiagCodingNoCode: {
		Severity: SeverityError,
		Code:     CodeInvalid,
		Template: "Coding has no code for system {system} and cannot be validated",
	},

	// Extension (M8)
	DiagExtensionNoURL: {
		Severity: SeverityError,
		Code:     CodeRequired,
		Template: "Extension must have a 'url' property",
	},
	DiagExtensionUnknown: {
		Severity: SeverityWarning,
		Code:     CodeExtension,
		Template: "Unknown extension '{url}'",
	},
	DiagModifierExtensionUnknown: {
		Severity: SeverityError,
		Code:     CodeExtension,
		Template: "Unknown modifier extension '{url}'",
	},
	DiagExtensionInvalidContext: {
		Severity: SeverityError,
		Code:     CodeExtension,
		Template: "Extension '{url}' is not allowed in context '{context}'",
	},
	DiagExtensionContextInvariant: {
		Severity: SeverityError,
		Code:     CodeExtension,
		Template: "Extension '{url}' is not allowed here: its context invariant '{expression}' does not hold",
	},
	DiagExtensionValueRequired: {
		Severity: SeverityError,
		Code:     CodeRequired,
		Template: "Extension '{url}' requires a value",
	},
	DiagExtensionValueNotAllowed: {
		Severity: SeverityError,
		Code:     CodeStructure,
		Template: "Extension '{url}' does not allow a value (complex extension)",
	},
	DiagExtensionSubExtensionInvalid: {
		Severity: SeverityError,
		Code:     CodeInvalid,
		Template: "Sub-extension url '{url}' is not defined by the extension '{parent}'",
	},
	DiagExtensionInvalidURL: {
		Severity: SeverityError,
		Code:     CodeValue,
		Template: "Extension URL must be an absolute URL ({reason}): '{url}'",
	},

	// Reference (M9)
	DiagReferenceInvalidFormat: {
		Severity: SeverityError,
		Code:     CodeValue,
		Template: "Invalid reference format: '{reference}'",
	},
	DiagReferenceInvalidTarget: {
		Severity: SeverityError,
		Code:     CodeValue,
		Template: "Invalid reference target type '{type}'. Allowed: {allowed}",
	},
	DiagReferenceTargetProfile: {
		Severity: SeverityError,
		Code:     CodeStructure,
		Template: "Unable to find a profile match for {reference} among choices: {profiles}",
	},
	DiagReferenceMultipleMatches: {
		Severity: SeverityError,
		Code:     CodeForbidden,
		Template: "Multiple matches in bundle for reference {reference}",
	},
	DiagReferenceTypeMismatch: {
		Severity: SeverityError,
		Code:     CodeValue,
		Template: "Reference type element '{type}' does not match reference target '{reference}'",
	},
	DiagReferenceNotInBundle: {
		Severity: SeverityWarning,
		Code:     CodeNotFound,
		Template: "URN reference is not locally contained within the bundle {reference}",
	},
	DiagReferenceContainedNotFound: {
		Severity: SeverityError,
		Code:     CodeInvalid,
		Template: "Contained resource '{id}' not found. Reference is not defined within the resource",
	},
	DiagReferenceAggregationMode: {
		Severity: SeverityError,
		Code:     CodeValue,
		Template: "Reference '{reference}' is not aggregated as the element allows: its target is not found where the aggregation modes {allowed} allow it",
	},
	DiagReferenceContainerNotFound: {
		Severity: SeverityError,
		Code:     CodeInvalid,
		Template: "The reference '#' names the resource that contains this one, but this resource is not contained",
	},
	DiagReferenceRelativeNoFullURL: {
		Severity: SeverityError,
		Code:     CodeInvalid,
		Template: "Relative reference '{reference}' is made in a Bundle entry with no fullUrl, which it resolves from",
	},

	// Bundle validation
	DiagBundleFullURLMismatch: {
		Severity: SeverityError,
		Code:     CodeValue,
		Template: "fullUrl '{fullUrl}' is not consistent with the entry's resource, of type {type} with id '{id}'",
	},
	DiagBundleFullURLNotAbsolute: {
		Severity: SeverityError,
		Code:     CodeInvalid,
		Template: "fullUrl '{fullUrl}' is not an absolute URL",
	},
	DiagBundleFullURLNoID: {
		Severity: SeverityError,
		Code:     CodeInvalid,
		Template: "fullUrl '{fullUrl}' is the URL of a {type} with an id, and the entry's resource has none",
	},

	// Slicing
	DiagSlicingNoMatch: {
		Severity: SeverityError,
		Code:     CodeStructure,
		Template: "Element does not match any defined slice (slicing rules are 'closed')",
	},
	DiagSlicingCardinalityMin: {
		Severity: SeverityError,
		Code:     CodeRequired,
		Template: "Minimum cardinality of '{path}' is {min}, but found {count}",
	},
	DiagSlicingCardinalityMax: {
		Severity: SeverityError,
		Code:     CodeBusinessRule,
		Template: "Maximum cardinality of '{path}' is {max}, but found {count}",
	},
	DiagSlicingMultipleMatch: {
		Severity: SeverityError,
		Code:     CodeStructure,
		Template: "Element matches more than one slice of '{path}': {slices}",
	},
	DiagProfileNotFound: {
		Severity: SeverityWarning,
		Code:     CodeNotFound,
		Template: "Profile '{url}' was not checked: {reason}",
	},
	DiagProfileWrongType: {
		Severity: SeverityError,
		Code:     CodeInvalid,
		Template: "Resource type '{type}' does not match profile type '{expected}' (profile '{url}')",
	},
	DiagProfileSnapshotFailed: {
		Severity: SeverityError,
		Code:     CodeStructure,
		Template: "Profile '{url}' has no snapshot, so the resource is not validated against it: {reason}",
	},
	DiagProfileDifferentialIgnored: {
		Severity: SeverityWarning,
		Code:     CodeProcessing,
		Template: "Profile '{url}': {detail}",
	},
	DiagFixedValueMismatch: {
		Severity: SeverityError,
		Code:     CodeValue,
		Template: "Value is {actual}, but the profile requires {expected}",
	},
	DiagFixedValueMissing: {
		Severity: SeverityError,
		Code:     CodeRequired,
		Template: "Missing element '{element}', which the profile requires to be {expected}",
	},
	DiagFixedValueExtra: {
		Severity: SeverityError,
		Code:     CodeValue,
		Template: "Element '{element}' is present, but the fixed value the profile requires has none",
	},
	DiagPatternItemUnmatched: {
		Severity: SeverityError,
		Code:     CodeValue,
		Template: "No item of '{element}' matches {pattern}, which the profile's pattern requires",
	},
	DiagTypeProfileNotFound: {
		Severity: SeverityError,
		Code:     CodeNotFound,
		Template: "Profile '{profile}' of type {type} cannot be used: {reason}",
	},
	DiagSlicingCannotEvaluate: {
		Severity: SeverityError,
		Code:     CodeProcessing,
		Template: "Slicing cannot be evaluated: {detail}",
	},
	DiagSlicingOrder: {
		Severity: SeverityError,
		Code:     CodeStructure,
		Template: "Element is out of order in the ordered slicing of '{path}'",
	},
	DiagSlicingOpenAtEnd: {
		Severity: SeverityError,
		Code:     CodeStructure,
		Template: "Element is in no slice of '{path}', but other content is allowed only at the end of the list",
	},
	DiagSlicingMembershipUnknown: {
		Severity: SeverityInformation,
		Code:     CodeInformational,
		Template: "Slice not matched: {detail}",
	},

	// Constraint (M10)
	DiagConstraintFailed: {
		Severity: SeverityError,
		Code:     CodeInvariant,
		Template: "{details}",
	},
	DiagConstraintCompileError: {
		Severity: SeverityError, // a warning when the constraint is a base definition's
		Code:     CodeProcessing,
		Template: "Could not compile constraint '{key}': {error}",
	},
	DiagConstraintEvalError: {
		Severity: SeverityWarning,
		Code:     CodeProcessing,
		Template: "Could not evaluate constraint '{key}': {error}",
	},

	// $validate mode
	DiagModeUpdateRequiresID: {
		Severity: SeverityError,
		Code:     CodeRequired,
		Template: "Resource id is required in 'update' mode for {resourceType}",
	},
	DiagModeDeleteRequiresID: {
		Severity: SeverityError,
		Code:     CodeRequired,
		Template: "Resource id is required in 'delete' mode for {resourceType}",
	},

	// UCUM validation.
	//
	// Es un error y no un warning: la instancia nombra http://unitsofmeasure.org como su sistema y
	// el código no existe ahí, la misma regla de DiagCodeNotInCodeSystem: un código ausente del
	// CodeSystem que la instancia declara. La referencia coincide y reporta
	// "Unknown code 'mmHg' in the CodeSystem 'http://unitsofmeasure.org'". El tipo es code-invalid
	// (CodeSystem/issue-type: el código no pudo entenderse), como lo reporta el validador HL7 7.0.4
	// con un servidor de terminología (Unknown_Code_in_Version, en R4, R4B y R5); sin servidor no
	// valida UCUM.
	DiagUCUMInvalidCode: {
		Severity: SeverityError,
		Code:     CodeCodeInvalid,
		Template: "Invalid UCUM code '{code}': {error}",
	},

	// Reglas de un tipo de dato del texto de la especificación (ADR-007). HL7: Type_Specific_Checks_DT_Identifier_System,
	// un error de code code-invalid, informado en el Identifier, no en su system.
	DiagTypeIdentifierSystemNotAbsolute: {
		Severity: SeverityError,
		Code:     CodeCodeInvalid,
		Template: "Identifier.system must be an absolute reference, not a local reference",
	},
	// The system of a ValueSet's include, exclude and expansion, and the url of a canonical resource, are
	// absolute URIs (ADR-015). HL7: VALUESET_INCLUDE_SYSTEM_ABSOLUTE(_FRAG) and
	// TYPE_SPECIFIC_CHECKS_CANONICAL_ABSOLUTE(_CONTAINED), errors of code invalid.
	DiagValueSetSystemNotAbsolute: {
		Severity: SeverityError,
		Code:     CodeInvalid,
		Template: "the system '{system}' is not an absolute URI{hint}",
	},
	DiagCanonicalURLNotAbsolute: {
		Severity: SeverityError,
		Code:     CodeInvalid,
		Template: "the url '{url}' is not an absolute URI",
	},
	// The size and hash of an Attachment against its inline data (ADR-009), reported at the Attachment with
	// the code HL7 uses: structure.
	DiagTypeAttachmentSizeMismatch: {
		Severity: SeverityError,
		Code:     CodeStructure,
		Template: "Attachment.size is {stated}, but its data has {actual} bytes",
	},
	DiagTypeAttachmentHashMismatch: {
		Severity: SeverityError,
		Code:     CodeStructure,
		Template: "Attachment.hash is '{stated}', but the SHA-1 of its data is {actual}",
	},
	// Only where the platform refuses SHA-1 (FIPS 140-only mode) and the hash is as long as one.
	DiagTypeAttachmentHashNotChecked: {
		Severity: SeverityWarning,
		Code:     CodeNotSupported,
		Template: "Attachment.hash cannot be checked: {reason}",
	},
}

// choiceVariantDiscardedTemplate es el texto del descarte de una clave de un elemento de elección que no se lee porque
// otra variante es la que se conserva (formats.html#choice). Lo informa un STRUCTURE_CHOICE_MUTUAL_EXCLUSION por clave
// literal descartada, en vez del agregado de su plantilla, que lista todas las alternativas de un objeto.
const choiceVariantDiscardedTemplate = "'{discarded}' is not read: only one variant of choice type '{base}[x]' is allowed, and '{kept}' is the one read"

// AddChoiceVariantDiscarded agrega, en expression (el objeto dueño), el descarte de la clave literal discarded de
// la alternativa que no se lee del elemento de elección base[x]: kept es el nombre de la variante que se lee.
// Lleva el ID de DiagStructureChoiceMutualExclusion.
func (r *Result) AddChoiceVariantDiscarded(discarded, base, kept string, expression ...string) {
	tmpl := diagnosticTemplates[DiagStructureChoiceMutualExclusion]
	r.Issues = append(r.Issues, Issue{
		Severity:    tmpl.Severity,
		Code:        tmpl.Code,
		Diagnostics: formatTemplate(choiceVariantDiscardedTemplate, map[string]any{"discarded": discarded, "base": base, "kept": kept}),
		Expression:  expression,
		MessageID:   string(DiagStructureChoiceMutualExclusion),
	})
}

// FormatDiagnostic formats a diagnostic message with the given parameters.
func FormatDiagnostic(id DiagnosticID, params map[string]any) string {
	tmpl, ok := diagnosticTemplates[id]
	if !ok {
		return string(id)
	}
	return formatTemplate(tmpl.Template, params)
}

// GetDiagnosticTemplate returns the template for a diagnostic ID.
func GetDiagnosticTemplate(id DiagnosticID) (DiagnosticTemplate, bool) {
	tmpl, ok := diagnosticTemplates[id]
	if ok {
		tmpl.ID = id
	}
	return tmpl, ok
}

// formatTemplate replaces {placeholder} with values from params.
//
// En una sola pasada sobre la plantilla: un valor que contiene un marcador (un código literal
// "{valueSet}") se escribe tal cual, sin volver a reemplazarlo, y el resultado no depende del orden
// de los parámetros (#174). Un marcador sin parámetro queda como está.
func formatTemplate(template string, params map[string]any) string {
	if !strings.Contains(template, "{") {
		return template
	}
	var b strings.Builder
	b.Grow(len(template))
	rest := template
	for {
		open := strings.IndexByte(rest, '{')
		if open < 0 {
			b.WriteString(rest)
			return b.String()
		}
		closing := strings.IndexByte(rest[open:], '}')
		if closing < 0 {
			b.WriteString(rest)
			return b.String()
		}
		closing += open
		value, ok := params[rest[open+1:closing]]
		if !ok {
			b.WriteString(rest[:open+1])
			rest = rest[open+1:]
			continue
		}
		b.WriteString(rest[:open])
		fmt.Fprint(&b, value)
		rest = rest[closing+1:]
	}
}

// AddWithID adds an issue of severity s using a diagnostic template, whatever severity the
// template gives: for a diagnostic whose severity depends on where it is reported.
func (r *Result) AddWithID(s Severity, id DiagnosticID, params map[string]any, expression ...string) {
	tmpl, ok := diagnosticTemplates[id]
	if !ok {
		r.Issues = append(r.Issues, Issue{Severity: s, Code: CodeProcessing, Diagnostics: string(id), Expression: expression})
		return
	}
	r.Issues = append(r.Issues, Issue{
		Severity:    s,
		Code:        tmpl.Code,
		Diagnostics: formatTemplate(tmpl.Template, params),
		Expression:  expression,
		MessageID:   string(id),
	})
}

// AddErrorWithID adds an error using a diagnostic template.
func (r *Result) AddErrorWithID(id DiagnosticID, params map[string]any, expression ...string) {
	tmpl, ok := diagnosticTemplates[id]
	if !ok {
		r.AddError(CodeProcessing, string(id), expression...)
		return
	}

	r.Issues = append(r.Issues, Issue{
		Severity:    tmpl.Severity,
		Code:        tmpl.Code,
		Diagnostics: formatTemplate(tmpl.Template, params),
		Expression:  expression,
		MessageID:   string(id),
	})
}

// AddWarningWithID adds a warning using a diagnostic template.
func (r *Result) AddWarningWithID(id DiagnosticID, params map[string]any, expression ...string) {
	tmpl, ok := diagnosticTemplates[id]
	if !ok {
		r.AddWarning(CodeProcessing, string(id), expression...)
		return
	}

	r.Issues = append(r.Issues, Issue{
		Severity:    SeverityWarning, // Override to warning
		Code:        tmpl.Code,
		Diagnostics: formatTemplate(tmpl.Template, params),
		Expression:  expression,
		MessageID:   string(id),
	})
}

// AddInfoWithID adds an informational message using a diagnostic template.
func (r *Result) AddInfoWithID(id DiagnosticID, params map[string]any, expression ...string) {
	tmpl, ok := diagnosticTemplates[id]
	if !ok {
		r.AddInfo(CodeInformational, string(id), expression...)
		return
	}

	r.Issues = append(r.Issues, Issue{
		Severity:    SeverityInformation, // Override to information
		Code:        tmpl.Code,
		Diagnostics: formatTemplate(tmpl.Template, params),
		Expression:  expression,
		MessageID:   string(id),
	})
}
