package registry

import (
	"encoding/json"
	"slices"
	"sync"

	"github.com/gofhir/validator/v2/internal/versionorder"
)

// Corrections to published FHIR definitions that are wrong in the version they were published in,
// each taken from a later official publication that corrects it: a later version of the same
// definition, or a later HL7 publication that republishes the same constraint (its
// Constraint.source names the defective one) corrected. They are applied when a
// StructureDefinition is loaded, to the FHIR versions the defect is published in, and only where
// the published value is exactly the defective one: a definition that differs is left as it is.
//
// The HL7 validator corrects the same definitions in code (InstanceValidator's id checks, and
// FHIRPathExpressionFixer for the invariants below). Keeping
// them here, as data with their sources, keeps every validation phase reading the definitions alone.

const fhirTypeExtension = "http://hl7.org/fhir/StructureDefinition/structuredefinition-fhir-type"

// The FHIR versions the corrections are published in (StructureDefinition.fhirVersion).
const (
	fhirR4  = "4.0.1"
	fhirR4B = "4.3.0"
	fhirR5  = "5.0.0"
)

// The contexts of use the corrections name more than once.
const (
	elementContext        = "element" // StructureDefinition.context.type
	elementDefinitionType = "ElementDefinition"
	elementTypes          = "ElementDefinition.type"
)

// The FHIR primitive types the corrections name.
const (
	primitiveID     = "id"
	primitiveString = "string"
)

// typeErratum corrects the FHIR type an element declares through the structuredefinition-fhir-type
// extension on a FHIRPath System type, for the element at path and every element derived from it.
type typeErratum struct {
	fhirVersion string // StructureDefinition.fhirVersion the defect is published in
	path        string // the element's path, or ElementDefinition.base.path of the elements derived from it
	published   string // the defective fhir-type, corrected only if this is what is published
	corrected   string
	source      string // the official definition that corrects it
}

var typeErrata = []typeErratum{{
	// R4 types a resource's logical id as string, while the R4 specification gives it the id type
	// (resource.html: "id : id"), and R5 declares it so.
	fhirVersion: fhirR4, path: "Resource.id", published: primitiveString, corrected: primitiveID,
	source: "hl7.fhir.r5.core#5.0.0 StructureDefinition/Resource, Resource.id",
}, {
	// R5 (and R4B, below) types ElementDefinition.id as id, which no id with a slice or a choice ("Patient.deceased[x]")
	// can satisfy; the element's own definition says "any string value that does not contain spaces".
	fhirVersion: fhirR5, path: "ElementDefinition.id", published: primitiveID, corrected: primitiveString,
	source: "hl7.fhir.core 6.0.0-snapshot1 StructureDefinition/ElementDefinition, ElementDefinition.id",
}, {
	// R4B publishes the same defect as R5.
	fhirVersion: fhirR4B, path: "ElementDefinition.id", published: primitiveID, corrected: primitiveString,
	source: "hl7.fhir.core 6.0.0-snapshot1 StructureDefinition/ElementDefinition, ElementDefinition.id",
}}

// regexErratum corrects the regex a primitive type publishes on its value element (the extension
// regex of ElementDefinition.type), for the element at path and every element derived from it.
type regexErratum struct {
	fhirVersion string // StructureDefinition.fhirVersion the defect is published in
	path        string // the element's path, or ElementDefinition.base.path of the elements derived from it
	published   string // the defective regex, corrected only if this is what is published
	corrected   string
	source      string // the official definition that corrects it
}

var regexErrata = []regexErratum{{
	// R5's regex for decimal has a } too many in its exponent group, which RE2 reads as a literal,
	// so no exponent matches ("1e2"). R4 and R4B do not have it; R6 publishes it corrected.
	fhirVersion: fhirR5, path: "decimal.value",
	published: `-?(0|[1-9][0-9]{0,17})(\.[0-9]{1,17})?([eE][+-]?[0-9]{1,9}})?`,
	corrected: `-?(0|[1-9][0-9]{0,17})(\.[0-9]{1,17})?([eE][+-]?[0-9]{1,9})?`,
	source:    "hl7.fhir.r6.core#6.0.0-snapshot1 StructureDefinition/decimal, decimal.value type: extension regex",
}, {
	// R4's and R4B's regex for string and markdown rejects a form feed, which datatypes.html gives no ground to reject
	// in a string and rejects in a markdown by the same rule as the other control characters, checked apart (ADR-012).
	// R5 publishes the regex below for both. The snapshot of markdown has base.path string.value; its differential has
	// no base, so it has its own erratum.
	fhirVersion: fhirR4, path: "string.value", published: stringRegexPublished, corrected: stringRegexCorrected,
	source: stringRegexSource,
}, {
	fhirVersion: fhirR4B, path: "string.value", published: stringRegexPublished, corrected: stringRegexCorrected,
	source: stringRegexSource,
}, {
	fhirVersion: fhirR4, path: "markdown.value", published: stringRegexPublished, corrected: stringRegexCorrected,
	source: markdownRegexSource,
}, {
	fhirVersion: fhirR4B, path: "markdown.value", published: stringRegexPublished, corrected: stringRegexCorrected,
	source: markdownRegexSource,
}}

// The regex of string and markdown as R4 and R4B publish it, and as R5 does.
const (
	stringRegexPublished = `[ \r\n\t\S]+`
	stringRegexCorrected = `^[\s\S]+$`
	stringRegexSource    = "hl7.fhir.r5.core#5.0.0 StructureDefinition/string, string.value type: extension regex"
	markdownRegexSource  = "hl7.fhir.r5.core#5.0.0 StructureDefinition/markdown, markdown.value type: extension regex"
)

// constraintErratum corrects a constraint expression that is wrong as published. The constraint is
// named by its Constraint.source (from) or, where the version does not publish sources, by the
// element it is defined on (path), which names every element derived from it too (base.path).
type constraintErratum struct {
	fhirVersion string // StructureDefinition.fhirVersion the defect is published in
	from        string // Constraint.source of the constraint
	path        string // the element's path, or ElementDefinition.base.path of the elements derived from it
	key         string
	published   string // the defective expression, corrected only if this is what is published
	corrected   string
	source      string // the official definition that corrects it
}

var constraintErrata = []constraintErratum{{
	// R5's eld-11 quotes a string with double quotes, which is not FHIRPath.
	fhirVersion: fhirR5, from: "http://hl7.org/fhir/StructureDefinition/ElementDefinition", key: "eld-11",
	published: `binding.empty() or type.code.empty() or type.code.contains(":") or type.select((code = 'code') or (code = 'Coding') or (code='CodeableConcept') or (code = 'Quantity') or (code = 'string') or (code = 'uri') or (code = 'Duration')).exists()`,
	corrected: `binding.empty() or type.code.empty() or type.code.contains(':') or type.select((code = 'code') or (code = 'Coding') or (code='CodeableConcept') or (code = 'Quantity') or (code = 'string') or (code = 'uri') or (code = 'Duration')).exists()`,
	source:    "hl7.fhir.core 6.0.0-snapshot1 StructureDefinition/ElementDefinition, eld-11",
}, {
	// R4's que-7 tests the answer against System.Boolean, which no FHIR boolean is
	// (fhirpath.html#types: a FHIR primitive is of its FHIR type), so it fails on every enableWhen
	// with operator 'exists'. R4B and R5 test it against the FHIR type boolean.
	fhirVersion: fhirR4, path: "Questionnaire.item.enableWhen", key: "que-7",
	published: `operator = 'exists' implies (answer is Boolean)`,
	corrected: `operator = 'exists' implies (answer is boolean)`,
	source:    "hl7.fhir.r4b.core#4.3.0 StructureDefinition/Questionnaire, que-7",
}, {
	// R4's ref-1 is empty on a reference with no reference element (a logical reference, an
	// identifier or display only), so it fails where it should not apply. R5 applies it only
	// where there is a reference, and lets a contained resource refer to its container with '#'
	// (references.html#contained), which R4B already does.
	fhirVersion: fhirR4, path: "Reference", key: "ref-1",
	published: `reference.startsWith('#').not() or (reference.substring(1).trace('url') in %rootResource.contained.id.trace('ids'))`,
	corrected: refOneCorrected,
	source:    "hl7.fhir.r5.core#5.0.0 StructureDefinition/Reference, ref-1",
}, {
	// R4B's ref-1 has the same defect. R5 wraps it, unchanged, in reference.exists() implies.
	fhirVersion: fhirR4B, from: "http://hl7.org/fhir/StructureDefinition/Reference", key: "ref-1",
	published: `reference.startsWith('#').not() or (reference.substring(1).trace('url') in %rootResource.contained.id.trace('ids')) or (reference='#' and %rootResource!=%resource)`,
	corrected: refOneCorrected,
	source:    "hl7.fhir.r5.core#5.0.0 StructureDefinition/Reference, ref-1",
}, {
	// R4's bdl-8 is empty on an entry with no fullUrl. R4B applies it only where there is one.
	fhirVersion: fhirR4, path: "Bundle.entry", key: "bdl-8",
	published: `fullUrl.contains('/_history/').not()`,
	corrected: `fullUrl.exists() implies fullUrl.contains('/_history/').not()`,
	source:    "hl7.fhir.r4b.core#4.3.0 StructureDefinition/Bundle, bdl-8",
}, {
	// R4's ras-2 is empty on a prediction with no probability. R4B applies it only where there is
	// a decimal one.
	fhirVersion: fhirR4, path: "RiskAssessment.prediction", key: "ras-2",
	published: `probability is decimal implies (probability as decimal) <= 100`,
	corrected: `probability.exists($this is decimal) implies (probability as decimal) <= 100`,
	source:    "hl7.fhir.r4b.core#4.3.0 StructureDefinition/RiskAssessment, ras-2",
}, {
	// US Core 5.0.1 and 6.1.0 write pd-1 as telecom or endpoint, which takes the telecoms and the
	// endpoints as booleans: two telecoms are no boolean. US Core 9.0.0 tests their existence. The
	// profile does not publish the constraint's source, so it is named by the element it is defined
	// on, which names every profile that derives from it (QI-Core's publishes the same).
	fhirVersion: fhirR4, path: "PractitionerRole", key: "pd-1",
	published: `telecom or endpoint`,
	corrected: `telecom.exists() or endpoint.exists()`,
	source:    "hl7.fhir.us.core#9.0.0 StructureDefinition/us-core-practitionerrole, pd-1",
}, {
	// us-core-13 on the same profile has the same defect: healthcareService and location repeat,
	// and two of them are no boolean. US Core 9.0.0 tests their existence.
	fhirVersion: fhirR4, path: "PractitionerRole", key: "us-core-13",
	published: `practitioner or organization or healthcareService or location`,
	corrected: `practitioner.exists() or organization.exists() or healthcareService.exists() or location.exists()`,
	source:    "hl7.fhir.us.core#9.0.0 StructureDefinition/us-core-practitionerrole, us-core-13",
}, {
	// The vital signs profile's vs-1 tests the precision of effective[x] as a dateTime, "if
	// Observation.effective[x] is dateTime", but on any other type (a Period) $this as dateTime is
	// empty, so it fails. R4, R4B and R5 publish it so. US Core 9.0.0 republishes the profile's
	// constraint (source vitalsigns) corrected to apply only to a dateTime, as AU Core 2.0.0 and
	// mCODE 4.0.0 do. R4 publishes no source, so it is named by its element; R4B and R5 do.
	fhirVersion: fhirR4, path: "Observation.effective[x]", key: "vs-1",
	published: vsOnePublished, corrected: vsOneCorrected, source: vsOneSource,
}, {
	fhirVersion: fhirR4B, from: vitalSigns, key: "vs-1",
	published: vsOnePublished, corrected: vsOneCorrected, source: vsOneSource,
}, {
	fhirVersion: fhirR5, from: vitalSigns, key: "vs-1",
	published: vsOnePublished, corrected: vsOneCorrected, source: vsOneSource,
}, {
	// R4's que-12 asks for enableBehavior from three enableWhen on, while its rule is "if there are
	// more than one enableWhen". R4B and R5 count from two.
	fhirVersion: fhirR4, path: "Questionnaire.item", key: "que-12",
	published: `enableWhen.count() > 2 implies enableBehavior.exists()`,
	corrected: `enableWhen.count() > 1 implies enableBehavior.exists()`,
	source:    "hl7.fhir.r4b.core#4.3.0 StructureDefinition/Questionnaire, que-12",
}, {
	// R4's and R4B's tim-9 test when, which repeats, with in, which takes one item: several when
	// with an offset cannot be evaluated. R5 tests each when.
	fhirVersion: fhirR4, path: "Timing.repeat", key: "tim-9",
	published: timNinePublished,
	corrected: timNineCorrected,
	source:    "hl7.fhir.r5.core#5.0.0 StructureDefinition/Timing, tim-9",
}, {
	fhirVersion: fhirR4B, path: "Timing.repeat", key: "tim-9",
	published: timNinePublished,
	corrected: timNineCorrected,
	source:    "hl7.fhir.r5.core#5.0.0 StructureDefinition/Timing, tim-9",
}, {
	// R4's con-3 compares each category, a CodeableConcept, with the string 'problem-list-item',
	// which no CodeableConcept equals, so it asks every Condition with no clinicalStatus for one.
	// R4B tests the category's coding.
	fhirVersion: fhirR4, path: "Condition", key: "con-3",
	published: `clinicalStatus.exists() or verificationStatus.coding.where(system='http://terminology.hl7.org/CodeSystem/condition-ver-status' and code = 'entered-in-error').exists() or category.select($this='problem-list-item').empty()`,
	corrected: `verificationStatus.empty().not() and verificationStatus.coding.where(system='http://terminology.hl7.org/CodeSystem/condition-ver-status' and code='entered-in-error').exists().not() and category.coding.where(system='http://terminology.hl7.org/CodeSystem/condition-category' and code='problem-list-item').exists() implies clinicalStatus.empty().not()`,
	source:    "hl7.fhir.r4b.core#4.3.0 StructureDefinition/Condition, con-3",
}}

// addedConstraint adds a constraint a version publishes in prose only, as a later version states it
// as an invariant, to the element at path and every element derived from it, where the element has
// no constraint with its key.
type addedConstraint struct {
	fhirVersion string // StructureDefinition.fhirVersion that states the rule in prose only
	path        string // the element's path, or ElementDefinition.base.path of the elements derived from it
	constraint  Constraint
	source      string // the official definition that states it as an invariant
}

var addedConstraints = []addedConstraint{{
	// R4 states in prose that every entry has a fullUrl but a transaction's or a batch's
	// (bundle.html#bundle-unique: "Except for transactions and batches, each entry in a Bundle must
	// have a fullUrl"; Bundle.entry.fullUrl: "can be empty on a POST"), with no invariant. R5 states
	// it as bdl-15.
	fhirVersion: fhirR4, path: "Bundle", constraint: bdlFifteen, source: bdlFifteenSource,
}, {
	// R4B states it as R4 does.
	fhirVersion: fhirR4B, path: "Bundle", constraint: bdlFifteen, source: bdlFifteenSource,
}}

// bdl-15 as R5 publishes it.
var bdlFifteen = Constraint{
	Key:        "bdl-15",
	Severity:   "error",
	Human:      "Bundle resources where type is not transaction, transaction-response, batch, or batch-response or when the request is a POST SHALL have Bundle.entry.fullUrl populated",
	Expression: "type='transaction' or type='transaction-response' or type='batch' or type='batch-response' or entry.all(fullUrl.exists() or request.method='POST')",
	Source:     "http://hl7.org/fhir/StructureDefinition/Bundle",
}

const bdlFifteenSource = "hl7.fhir.r5.core#5.0.0 StructureDefinition/Bundle, bdl-15"

// refOneCorrected is R5's ref-1, which applies only where there is a reference.
const refOneCorrected = `reference.exists()  implies (reference.startsWith('#').not() or (reference.substring(1).trace('url') in %rootResource.contained.id.trace('ids')) or (reference='#' and %rootResource!=%resource))`

// vs-1 as the vital signs profiles publish it, and as US Core 9.0.0 republishes it, corrected.
const (
	vsOnePublished = `($this as dateTime).toString().length() >= 8`
	vsOneCorrected = `$this is dateTime implies $this.toString().length() >= 10`
	vsOneSource    = "hl7.fhir.us.core#9.0.0 StructureDefinition/us-core-vital-signs, vs-1 (source: vitalsigns)"
	vitalSigns     = "http://hl7.org/fhir/StructureDefinition/vitalsigns"
)

const (
	timNinePublished = `offset.empty() or (when.exists() and ((when in ('C' | 'CM' | 'CD' | 'CV')).not()))`
	timNineCorrected = `offset.empty() or (when.exists() and when.select($this in ('C' | 'CM' | 'CD' | 'CV')).allFalse())`
)

// expressionErratum corrects an expression wherever a definition of fhirVersion publishes it as a
// constraint, whatever its key and element: one rule published on many resources.
type expressionErratum struct {
	fhirVersion string
	published   string // the defective expression
	corrected   string
	source      string // the official definition that corrects it
}

var expressionErrata = []expressionErratum{{
	// R4 publishes the rule that a canonical resource's name is computer friendly as
	// name.matches(...) on 30 resources (csd-0, vsd-0, que-0, lib-0, ...), which is empty, so
	// fails, where the resource has no name, which they all allow. R4B applies it where there is a
	// name; vsd-0 is published there with name.exists() twice, so the source is csd-0.
	fhirVersion: fhirR4,
	published:   `name.matches('[A-Z]([A-Za-z0-9_]){0,254}')`,
	corrected:   `name.exists() implies name.matches('[A-Z]([A-Za-z0-9_]){0,254}')`,
	source:      "hl7.fhir.r4b.core#4.3.0 StructureDefinition/CodeSystem, csd-0",
}, {
	// R4 publishes dom-3 (a contained resource must be referred to from the container) in a form that lets a
	// contained resource with no id pass as referred to: without id.exists(), '#'+id is empty and the whole
	// test is empty, not false. Its last branch repeats the canonical one where the uri one goes, so a uri
	// equal to '#', a reference to the container, does not count. R4B applies both. The rule is published
	// on every resource, and the snapshots of R4 spell its source four ways, so it is corrected by its
	// expression. R5 publishes the R4 form again: no later release corrects it (plan 2c, section 2.4).
	fhirVersion: fhirR4,
	published:   `contained.where((('#'+id in (%resource.descendants().reference | %resource.descendants().as(canonical) | %resource.descendants().as(uri) | %resource.descendants().as(url))) or descendants().where(reference = '#').exists() or descendants().where(as(canonical) = '#').exists() or descendants().where(as(canonical) = '#').exists()).not()).trace('unmatched', id).empty()`,
	corrected:   `contained.where(((id.exists() and ('#'+id in (%resource.descendants().reference | %resource.descendants().as(canonical) | %resource.descendants().as(uri) | %resource.descendants().as(url)))) or descendants().where(reference = '#').exists() or descendants().where(as(canonical) = '#').exists() or descendants().where(as(uri) = '#').exists()).not()).trace('unmatched', id).empty()`,
	source:      "hl7.fhir.r4b.core#4.3.0 StructureDefinition/DomainResource, dom-3",
}}

// contextErratum adds a context of use to an extension whose published contexts leave out a target
// the specification itself uses it on. One is only ever added: none published is replaced.
type contextErratum struct {
	fhirVersion string           // StructureDefinition.fhirVersion the defect is published in
	url         string           // the extension's canonical url
	published   []string         // its element contexts as published, corrected only if exactly these, none qualified
	add         ExtensionContext // the context the specification uses it in
	source      string           // the definitions of that version that use it there
}

// regexPublished are the element contexts regex is published with: Questionnaire.item and
// ElementDefinition, which leave out ElementDefinition.type.
var regexPublished = []string{"Questionnaire.item", elementDefinitionType}

var contextErrata = []contextErratum{{
	// R4 puts regex on ElementDefinition.type of each primitive type's value element (19 elements:
	// string.value, boolean.value, ...), a target its own contexts do not name. The HL7 validator
	// accepts it there, and only there.
	fhirVersion: fhirR4, url: regexExtension, published: regexPublished,
	add:    regexOnType,
	source: "hl7.fhir.r4.core#4.0.1 StructureDefinition/string, string.value type: extension regex",
}, {
	fhirVersion: fhirR4B, url: regexExtension, published: regexPublished,
	add:    regexOnType,
	source: "hl7.fhir.r4b.core#4.3.0 StructureDefinition/string, string.value type: extension regex",
}, {
	fhirVersion: fhirR5, url: regexExtension, published: regexPublished,
	add:    regexOnType,
	source: "hl7.fhir.r5.core#5.0.0 StructureDefinition/string, string.value type: extension regex",
}, {
	// The extensions below are used by the resources of R4 and R4B on targets their definitions
	// leave out; hl7.fhir.uv.extensions.r4#5.2.0 publishes each added context.
	//
	// fhir-type is on ElementDefinition.type, as in Element.id's, and not on its code, in each
	// release's own StructureDefinitions.
	fhirVersion: fhirR4, url: fhirTypeExtension, published: fhirTypePublished,
	add:    ExtensionContext{Type: elementContext, Expression: elementTypes},
	source: "hl7.fhir.r4.core#4.0.1 StructureDefinition/Element, Element.id type: extension structuredefinition-fhir-type",
}, {
	fhirVersion: fhirR4B, url: fhirTypeExtension, published: fhirTypePublished,
	add:    ExtensionContext{Type: elementContext, Expression: elementTypes},
	source: "hl7.fhir.r4b.core#4.3.0 StructureDefinition/Element, Element.id type: extension structuredefinition-fhir-type",
}, {
	// normative-version is on the root of CodeSystems and ValueSets, among other canonical
	// resources, and on elements of StructureDefinitions.
	fhirVersion: fhirR4, url: normativeVersionExtension, published: normativeVersionPublished,
	add:    ExtensionContext{Type: elementContext, Expression: canonicalResourceInterface},
	source: "hl7.fhir.r4.core#4.0.1 ValueSet/administrative-gender, ValueSet: extension structuredefinition-normative-version",
}, {
	fhirVersion: fhirR4, url: normativeVersionExtension, published: normativeVersionPublished,
	add:    ExtensionContext{Type: elementContext, Expression: elementDefinitionType},
	source: "hl7.fhir.r4.core#4.0.1 StructureDefinition/Address, Address: extension structuredefinition-normative-version",
}, {
	fhirVersion: fhirR4B, url: normativeVersionExtension, published: normativeVersionPublished,
	add:    ExtensionContext{Type: elementContext, Expression: canonicalResourceInterface},
	source: "hl7.fhir.r4b.core#4.3.0 ValueSet/administrative-gender, ValueSet: extension structuredefinition-normative-version",
}, {
	fhirVersion: fhirR4B, url: normativeVersionExtension, published: normativeVersionPublished,
	add:    ExtensionContext{Type: elementContext, Expression: elementDefinitionType},
	source: "hl7.fhir.r4b.core#4.3.0 StructureDefinition/Address, Address: extension structuredefinition-normative-version",
}, {
	// R4B's operation definitions put bindingName on a parameter's binding; R4's do not.
	fhirVersion: fhirR4B, url: bindingNameExtension, published: []string{"ElementDefinition.binding"},
	add: ExtensionContext{Type: elementContext, Expression: "OperationDefinition.parameter.binding"},
	source: "hl7.fhir.r4b.core#4.3.0 OperationDefinition/Resource-validate, " +
		"OperationDefinition.parameter.binding: extension elementdefinition-bindingName",
}}

// The extensions, besides fhirTypeExtension and regexExtension, whose contexts of use are corrected.
const (
	normativeVersionExtension = "http://hl7.org/fhir/StructureDefinition/structuredefinition-normative-version"
	bindingNameExtension      = "http://hl7.org/fhir/StructureDefinition/elementdefinition-bindingName"
)

// The element contexts of fhirTypeExtension and normativeVersionExtension as R4 and R4B publish them.
var (
	fhirTypePublished         = []string{"ElementDefinition.type.code"}
	normativeVersionPublished = []string{structureDefinitionType}
)

const regexExtension = "http://hl7.org/fhir/StructureDefinition/regex"

// regexOnType is the context the specification uses regex in that its definition leaves out.
var regexOnType = ExtensionContext{Type: elementContext, Expression: elementTypes}

// applyErrata corrects sd: its elements, in its snapshot and its differential, and the contexts of
// use it publishes. A definition that declares no FHIR version is corrected for fallback, the
// version validated.
func applyErrata(sd *StructureDefinition, fallback string) {
	version := sd.FHIRVersion
	if version == "" {
		version = fallback
	}
	sd.errataVersion = version
	correctSnapshot(version, snapshotElements(sd))
	correctElements(version, differentialElements(sd))
	correctContexts(version, sd)
}

// correctSnapshot corrects the elements of a snapshot written for fhirVersion: the constraints the
// errata add, and those they correct.
func correctSnapshot(fhirVersion string, elems []ElementDefinition) {
	addConstraints(fhirVersion, elems)
	correctElements(fhirVersion, elems)
}

// correctPlaced corrige, con la versión del perfil que lo escribió, el elemento del diferencial ubicado en base, antes
// de la mezcla: los elementos que se generan desde él (slices, reslices, hijos desplegados) se arman desde su JSON raw,
// así que heredan el texto corregido. La errata se identifica por el elemento de la base en esa posición (su path y
// base.path), porque el diferencial puede no declarar base.path. Solo se corrige lo que escribió el perfil: la mezcla
// toma lo heredado del raw de la base, ya corregido para su propia definición.
func correctPlaced(fhirVersion string, placed, base *ElementDefinition) {
	selected := *placed
	selected.Path, selected.Base = base.Path, base.Base
	// Se corrige una copia: los slices del placed son los del diferencial del perfil.
	selected.Constraint = slices.Clone(placed.Constraint)
	selected.Type = slices.Clone(placed.Type)
	for i := range selected.Type {
		selected.Type[i].Extension = slices.Clone(selected.Type[i].Extension)
	}
	if !correctElement(fhirVersion, &selected) {
		return
	}
	selected.patchRaw()
	placed.Constraint, placed.Type, placed.raw = selected.Constraint, selected.Type, selected.raw
	placed.keepPrefixedValues()
}

// patchRaw escribe en el JSON raw de e las hojas que una errata corrigió en sus campos: la expresión de cada constraint
// el valueUrl de la extensión fhir-type de cada tipo y el valueString de su extensión regex, y nada más, así que todo miembro que el modelo no conoce
// conserva su valor. Los elementos copiados de e (mezcla, despliegue, clon) se arman desde su raw y heredan la
// corrección. Las constraints que una errata agrega no se escriben: viven solo en los campos (ver addConstraints).
func (e *ElementDefinition) patchRaw() {
	m, err := rawToMap(e.raw)
	if err != nil || len(m) == 0 {
		return
	}
	var constraints []map[string]json.RawMessage
	if err := unmarshalMember(m, "constraint", &constraints); err != nil {
		return
	}
	var types []map[string]json.RawMessage
	if err := unmarshalMember(m, "type", &types); err != nil {
		return
	}
	changed := false
	for i := range min(len(e.Constraint), len(constraints)) {
		if setString(constraints[i], "expression", e.Constraint[i].Expression) {
			changed = true
		}
	}
	if changed {
		m["constraint"], _ = json.Marshal(constraints)
	}
	for i := range min(len(e.Type), len(types)) {
		var exts []map[string]json.RawMessage
		if unmarshalMember(types[i], "extension", &exts) != nil {
			return
		}
		patched := false
		for k := range min(len(e.Type[i].Extension), len(exts)) {
			x := e.Type[i].Extension[k]
			if x.URL == fhirTypeExtension && setString(exts[k], "valueUrl", x.ValueURL) {
				patched = true
			}
			if x.URL == regexExtension && x.ValueString != "" && setString(exts[k], "valueString", x.ValueString) {
				patched = true
			}
		}
		if patched {
			changed = true
			types[i]["extension"], _ = json.Marshal(exts)
			m["type"], _ = json.Marshal(types)
		}
	}
	if !changed {
		return
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return
	}
	e.raw = raw
	e.keepPrefixedValues() // la caché de fixed[x] y pattern[x] vale solo para el raw que la produjo
}

// unmarshalMember decodifica el miembro member de m en v; si el miembro no está, v queda como estaba.
func unmarshalMember(m map[string]json.RawMessage, member string, v any) error {
	data, ok := m[member]
	if !ok {
		return nil
	}
	return json.Unmarshal(data, v)
}

// setString fija el miembro string member de obj en value, y informa si lo cambió.
func setString(obj map[string]json.RawMessage, member, value string) bool {
	var current string
	data, ok := obj[member]
	if !ok && value == "" {
		// Un miembro ausente con valor vacío no cambió: no se agrega (la expresión de una constraint solo con xpath no existe).
		return false
	}
	if ok && json.Unmarshal(data, &current) == nil && current == value {
		return false
	}
	obj[member], _ = json.Marshal(value)
	return true
}

// inRelease reports whether a definition written for fhirVersion is of the release an erratum names:
// the defect is published in every version of it (4.0.0 and 4.0.1).
func inRelease(erratum, fhirVersion string) bool {
	return fhirVersion != "" && versionorder.SameRelease(erratum, fhirVersion)
}

// addConstraints adds to elements of a snapshot written for fhirVersion the constraints an erratum
// adds, where an element has none with its key. A differential states only what its definition
// changes, so it is left as published.
func addConstraints(fhirVersion string, elems []ElementDefinition) {
	for _, er := range addedConstraints {
		if !inRelease(er.fhirVersion, fhirVersion) {
			continue
		}
		for i := range elems {
			e := &elems[i]
			if elementAt(e, er.path) && !slices.ContainsFunc(e.Constraint, func(c Constraint) bool { return c.Key == er.constraint.Key }) {
				e.Constraint = append(e.Constraint, er.constraint)
			}
		}
	}
}

// inheritAddedConstraints agrega a cada elemento de snapshot las constraints que una errata agregó (iguales por clave y
// expresión a una de addedConstraints) a su elemento correspondiente de base, donde el elemento no tiene su clave. El
// elemento se busca como en stampConstraintSources: por id o, en el hijo de un slice, por el id sin el nombre del slice.
func inheritAddedConstraints(snapshot, base *Snapshot) {
	inBase := make(map[string]*ElementDefinition, len(base.Element))
	for i := range base.Element {
		inBase[base.Element[i].ID] = &base.Element[i]
	}
	for i := range snapshot.Element {
		e := &snapshot.Element[i]
		b := inBase[e.ID]
		if b == nil {
			b = inBase[sliceName.ReplaceAllString(e.ID, "")]
		}
		if b == nil {
			continue
		}
		for _, c := range b.Constraint {
			if isAddedConstraint(c) && !slices.ContainsFunc(e.Constraint, func(o Constraint) bool { return o.Key == c.Key }) {
				e.Constraint = append(e.Constraint, c)
			}
		}
	}
}

// isAddedConstraint dice si c es una constraint que una errata agrega: igual por clave y expresión a una de addedConstraints.
func isAddedConstraint(c Constraint) bool {
	return slices.ContainsFunc(addedConstraints, func(er addedConstraint) bool {
		return er.constraint.Key == c.Key && er.constraint.Expression == c.Expression
	})
}

// correctContexts adds the contexts of use the errata name, where sd publishes exactly the
// defective ones, each with a type and an expression alone: a qualified context, such as one limited
// to some releases, makes it another definition. The contexts are compared as published, so a
// definition may have more than one erratum.
func correctContexts(fhirVersion string, sd *StructureDefinition) {
	published := sd.Context
	unqualified := sync.OnceValue(func() bool { return unqualifiedContexts(sd.raw) })
	for _, er := range contextErrata {
		if !inRelease(er.fhirVersion, fhirVersion) || er.url != sd.URL || len(published) != len(er.published) {
			continue
		}
		match := true
		for i, c := range published {
			if c.Type != elementContext || c.Expression != er.published[i] {
				match = false
			}
		}
		if match && unqualified() {
			sd.Context = append(sd.Context, er.add)
		}
	}
}

// unqualifiedContexts reports whether every context of use the definition in raw declares is a type
// and an expression alone.
func unqualifiedContexts(raw []byte) bool {
	var sd struct {
		Context []map[string]json.RawMessage `json:"context"`
	}
	if json.Unmarshal(raw, &sd) != nil {
		return false
	}
	return !slices.ContainsFunc(sd.Context, func(c map[string]json.RawMessage) bool { return len(c) != 2 })
}

// correctElements corrige los elementos de una definición escrita para fhirVersion, en sus campos y en su JSON raw.
func correctElements(fhirVersion string, elems []ElementDefinition) {
	if fhirVersion == "" {
		return
	}
	for i := range elems {
		if correctElement(fhirVersion, &elems[i]) {
			elems[i].patchRaw()
		}
	}
}

// correctElement corrige los campos de e, e informa si cambió alguno.
func correctElement(fhirVersion string, e *ElementDefinition) bool {
	changed := correctConstraints(fhirVersion, e)
	for _, er := range typeErrata {
		if !inRelease(er.fhirVersion, fhirVersion) || !elementAt(e, er.path) {
			continue
		}
		for t := range e.Type {
			for x := range e.Type[t].Extension {
				ext := &e.Type[t].Extension[x]
				if ext.URL == fhirTypeExtension && ext.ValueURL == er.published {
					ext.ValueURL = er.corrected
					changed = true
				}
			}
		}
	}
	for _, er := range regexErrata {
		if !inRelease(er.fhirVersion, fhirVersion) || !elementAt(e, er.path) {
			continue
		}
		for t := range e.Type {
			for x := range e.Type[t].Extension {
				ext := &e.Type[t].Extension[x]
				if ext.URL == regexExtension && ext.ValueString == er.published {
					ext.ValueString = er.corrected
					changed = true
				}
			}
		}
	}
	return changed
}

// correctConstraints corrige las constraints de e que una errata de fhirVersion nombra, por clave y
// element, o solo por expresión, e informa si corrigió alguna.
func correctConstraints(fhirVersion string, e *ElementDefinition) bool {
	changed := false
	for _, er := range constraintErrata {
		if !inRelease(er.fhirVersion, fhirVersion) {
			continue
		}
		for c := range e.Constraint {
			if cn := &e.Constraint[c]; cn.Key == er.key && er.names(e, cn) && cn.Expression == er.published {
				cn.Expression = er.corrected
				changed = true
			}
		}
	}
	for _, er := range expressionErrata {
		if !inRelease(er.fhirVersion, fhirVersion) {
			continue
		}
		for c := range e.Constraint {
			if cn := &e.Constraint[c]; cn.Expression == er.published {
				cn.Expression = er.corrected
				changed = true
			}
		}
	}
	return changed
}

// names reports whether c, a constraint of e, is the one the erratum corrects.
func (er constraintErratum) names(e *ElementDefinition, c *Constraint) bool {
	if er.from != "" {
		return c.Source == er.from
	}
	return elementAt(e, er.path)
}

// elementAt reports whether e is the element at path or derives from it.
func elementAt(e *ElementDefinition, path string) bool {
	return e.Path == path || (e.Base != nil && e.Base.Path == path)
}

func snapshotElements(sd *StructureDefinition) []ElementDefinition {
	if sd.Snapshot == nil {
		return nil
	}
	return sd.Snapshot.Element
}

func differentialElements(sd *StructureDefinition) []ElementDefinition {
	if sd.Differential == nil {
		return nil
	}
	return sd.Differential.Element
}
