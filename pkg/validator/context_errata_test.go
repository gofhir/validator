package validator

import (
	"testing"

	"github.com/gofhir/validator/v2/internal/testfhir"
	"github.com/gofhir/validator/v2/pkg/loader"
	"github.com/gofhir/validator/v2/pkg/registry"
	"github.com/gofhir/validator/v2/pkg/terminology"
)

// Plan: docs/plans/2027-01-01-element-context.md §4, ADR-004. R4 and R4B use three extensions of
// theirs on targets their definitions leave out. Each resource holds, beside the extension, one
// with context Patient.name, which no position here allows.

// ecCoreOnly validates R4 with the core package alone: the embedded extensions package publishes
// later definitions of these extensions.
func ecCoreOnly(t *testing.T, version string, defs [][]byte) *Validator {
	t.Helper()
	hook := embeddedBase
	embeddedBase = func(string) ([]*loader.Package, *registry.Registry, *terminology.Registry, error) {
		var core []*loader.Package
		for _, p := range testfhir.Packages(t, version) {
			if p.Name == "hl7.fhir.r4.core" {
				core = append(core, p)
			}
		}
		return core, nil, nil, nil
	}
	defer func() { embeddedBase = hook }()
	v, err := New(WithVersion(version), WithConformanceResources(defs))
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestContextErrataOfTheReleaseUse(t *testing.T) {
	const (
		core    = "http://hl7.org/fhir/StructureDefinition/"
		element = "StructureDefinition.differential.element[1]"
		param   = "OperationDefinition.parameter[0].binding"
	)
	// exts writes the core extension and the one no position allows.
	exts := func(id, value string) string {
		return `"extension":[{"url":"` + core + id + `",` + value + `},{"url":"` + ecExtBase + `name","valueString":"v"}]`
	}
	fhirType := exts("structuredefinition-fhir-type", `"valueUrl":"string"`)
	normative := exts("structuredefinition-normative-version", `"valueCode":"4.0.0"`)
	bindingName := exts("elementdefinition-bindingName", `"valueString":"X"`)
	definition := func(rootExtension, elementMembers string) string {
		return `{"resourceType":"StructureDefinition",` + ecText + rootExtension +
			`,"url":"http://example.org/StructureDefinition/x","name":"X","status":"draft","kind":"resource","abstract":false,` +
			`"type":"Patient","baseDefinition":"` + core + `Patient","derivation":"constraint","differential":{"element":[` +
			`{"id":"Patient","path":"Patient"},{"id":"Patient.active","path":"Patient.active",` + elementMembers + `}]}}`
	}
	operation := `{"resourceType":"OperationDefinition",` + ecText + `,"name":"X","status":"draft","kind":"operation","code":"x",` +
		`"system":true,"type":false,"instance":false,"parameter":[{"name":"p","use":"in","min":0,"max":"1","type":"code",` +
		`"binding":{"strength":"example","valueSet":"http://example.org/vs",` + bindingName + `}}]}`
	for _, version := range []string{"4.0.1", "4.3.0"} {
		t.Run(version, func(t *testing.T) {
			var v *Validator
			if version == "4.0.1" {
				v = ecCoreOnly(t, version, ecExtensions(version))
			} else {
				v = crValidator(t, version, ecDefinitions(t, version)...)
			}
			for _, c := range []struct {
				name, body, at string
				allowed        bool
			}{
				{"fhir-type on a type", definition("", `"type":[{"code":"boolean",`+fhirType+`}]`), element + ".type[0]", true},
				{"fhir-type on a type's code, as published", definition("", `"type":[{"code":"boolean","_code":{`+fhirType+`}}]`),
					element + ".type[0].code", true},
				{"fhir-type elsewhere", definition("", `"_short":{`+fhirType+`}`), element + ".short", false},
				{"normative-version on a StructureDefinition, as published", definition(","+normative, `"min":0`), "StructureDefinition", true},
				{"normative-version on another canonical resource",
					`{"resourceType":"ValueSet",` + ecText + `,"status":"draft",` + normative + `}`, "ValueSet", true},
				{"normative-version on an element", definition("", normative), element, true},
				{"normative-version on a resource that is not canonical", `{"resourceType":"Patient",` + ecText + `,` + normative + `}`,
					"Patient", false},
				{"bindingName on an element's binding, as published",
					definition("", `"binding":{"strength":"example","valueSet":"http://example.org/vs",`+bindingName+`}`), element + ".binding", true},
				{"bindingName on an operation parameter's binding", operation, param, version == "4.3.0"},
				{"bindingName elsewhere", definition("", bindingName), element, false},
			} {
				t.Run(c.name, func(t *testing.T) {
					want := []string{ecNotAllowed("name", c.at)}
					if !c.allowed {
						want = append(want, "EXTENSION_INVALID_CONTEXT @ "+c.at)
					}
					ecCheck(t, ecIssues(t, v, c.body, true), want...)
				})
			}
		})
	}
}
