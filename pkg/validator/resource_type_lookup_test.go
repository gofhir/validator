package validator

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/gofhir/validator/v2/pkg/constraint"
	"github.com/gofhir/validator/v2/pkg/extension"
	"github.com/gofhir/validator/v2/pkg/fixedpattern"
	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/primitive"
	"github.com/gofhir/validator/v2/pkg/walker"
)

// El tipo de un recurso se busca por su nombre (#288; plan docs/plans/2026-12-30-resource-type-lookup.md). Los
// esperados salen del plan y de la especificación (json.html#resources; StructureDefinition.abstract: «abstract types
// will never be exchanged between systems»). Las consecuencias de un objeto que no es un recurso (bdl-5, bdl-3a,
// inv-1) son las que HL7 7.0.4 da con un nombre desconocido (testdata/invalid_resource/expected.json).

const (
	rtUnknown  = "STRUCTURE_UNKNOWN_RESOURCE"
	rtAbstract = "STRUCTURE_ABSTRACT_RESOURCE"
	rtSnapshot = "PROFILE_SNAPSHOT_FAILED"

	rtBase         = "http://example.org/StructureDefinition/"
	rtVisitProfile = rtBase + "visit-required-marker"
	rtBareProfile  = rtBase + "bare-required-marker"
	rtExtension    = rtBase + "patient-only"
)

// rtDef es una definición con su snapshot (sin él si elements es nil): la raíz del tipo y los elementos dados.
func rtDef(version, url, typ, kind, derivation, base string, elements ...map[string]any) map[string]any {
	def := map[string]any{
		"resourceType": "StructureDefinition", "url": url, "name": "X", "status": "active", "version": "1.0.0",
		"fhirVersion": version, "kind": kind, "abstract": false, "type": typ, "baseDefinition": base,
		"differential": map[string]any{"element": []any{reqElement(typ, nil)}},
	}
	if derivation != "" {
		def["derivation"] = derivation
	}
	if elements != nil {
		def["snapshot"] = map[string]any{"element": append([]any{rtElement(typ, 0, "*", "")}, rtAny(elements)...)}
	}
	return def
}

func rtAny(elements []map[string]any) []any {
	out := make([]any, len(elements))
	for i, e := range elements {
		out[i] = e
	}
	return out
}

func rtElement(path string, minCard int, maxCard, code string) map[string]any {
	e := map[string]any{
		"id": path, "path": path, "min": minCard, "max": maxCard, "definition": "x",
		"base": map[string]any{"path": path, "min": 0, "max": maxCard},
	}
	if code != "" {
		e["type"] = []any{map[string]any{"code": code}}
	}
	return e
}

// rtResource es la definición de un tipo de recurso propio, o un perfil suyo, con id, meta y marker.
func rtResource(version, url, typ, derivation string, markerMin int, snapshot bool) map[string]any {
	base := cdCore + "DomainResource"
	if derivation == "constraint" {
		base = rtBase + typ
		if typ == "Bare" {
			base = cdCore + typ
		}
	}
	var elements []map[string]any
	if snapshot {
		elements = []map[string]any{
			rtElement(typ+".id", 0, "1", "id"),
			rtElement(typ+".meta", 0, "1", "Meta"),
			rtElement(typ+".marker", markerMin, "1", "string"),
		}
	}
	return rtDef(version, url, typ, "resource", derivation, base, elements...)
}

// rtDefs son las definiciones propias, en dos paquetes: el perfil sin derivation de Gadget se carga antes que su tipo.
func rtDefs(t *testing.T, version string) (first, second [][]byte) {
	t.Helper()
	element := cdCore + "Element"
	fixed := rtElement("Widget.code", 0, "1", "string")
	fixed["fixedString"] = "A"
	constrained := rtElement("Extension.url", 1, "1", "uri")
	constrained["fixedUri"] = rtExtension
	ext := rtDef(version, rtExtension, "Extension", "complex-type", "constraint", cdCore+"Extension",
		constrained, rtElement("Extension.value[x]", 0, "1", "string"))
	ext["context"] = []any{map[string]any{"type": "element", "expression": "Patient"}}

	first = reqJSON(t, rtResource(version, rtBase+"gadget-profile", "Gadget", "", 1, true))
	second = reqJSON(t,
		rtResource(version, rtBase+"Visit", "Visit", "specialization", 0, true),
		rtResource(version, rtVisitProfile, "Visit", "constraint", 1, true),
		rtResource(version, rtBase+"Draft", "Draft", "specialization", 0, false),
		rtResource(version, cdCore+"Bare", "Bare", "specialization", 0, false),
		rtResource(version, rtBareProfile, "Bare", "constraint", 1, true),
		rtResource(version, cdCore+"Gadget", "Gadget", "specialization", 0, true),
		rtDef(version, rtBase+"Ticket", "Ticket", "logical", "specialization", element,
			rtElement("Ticket.id", 0, "1", "id")),
		rtDef(version, rtBase+"Widget", "Widget", "complex-type", "specialization", element,
			rtElement("Widget.id", 0, "1", "id"), fixed),
		ext,
	)
	return first, second
}

var (
	rtMu         sync.Mutex
	rtValidators = map[string]*Validator{}
)

func rtValidator(t *testing.T, version string) *Validator {
	t.Helper()
	rtMu.Lock()
	defer rtMu.Unlock()
	if v := rtValidators[version]; v != nil {
		return v
	}
	first, second := rtDefs(t, version)
	v, err := New(WithVersion(version),
		WithConformancePackage("rt.first", "1.0.0", first), WithConformancePackage("rt.second", "1.0.0", second))
	if err != nil {
		t.Fatal(err)
	}
	rtValidators[version] = v
	return v
}

func rtValidate(t *testing.T, v *Validator, resource string, opts ...ValidateOption) *issue.Result {
	t.Helper()
	res, err := v.Validate(context.Background(), []byte(resource), opts...)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// rtShort describe un issue: severidad, id (o clave de la invariante) y ruta.
func rtShort(is issue.Issue) string {
	id := is.MessageID
	if k := irKind(is); strings.HasPrefix(k, "constraint:") {
		id = k
	}
	return fmt.Sprintf("%s %s @%s", is.Severity, id, strings.Join(is.Expression, ","))
}

// rtErrors son los errores de res, ordenados.
func rtErrors(res *issue.Result) []string {
	var out []string
	for _, is := range res.Issues {
		if is.Severity == issue.SeverityError || is.Severity == issue.SeverityFatal {
			out = append(out, rtShort(is))
		}
	}
	slices.Sort(out)
	return out
}

// rtAboutType son los issues de res sobre el tipo de un recurso: todos los de la fase estructural y el de D6.
func rtAboutType(res *issue.Result) []string {
	var out []string
	for _, is := range res.Issues {
		if is.MessageID == rtSnapshot || strings.HasPrefix(is.MessageID, "STRUCTURE_") {
			out = append(out, rtShort(is))
		}
	}
	return out
}

// rtPositions son las posiciones de un recurso: el documento, la ruta del recurso y, cuando el objeto no es un
// recurso, los demás errores que eso da.
var rtPositions = []struct {
	name, document, path string
	also                 func(version string) []string
}{
	{"root", `%s`, "", nil},
	{"entry", `{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"urn:uuid:11111111-1111-4111-8111-111111111111","resource":%s}]}`,
		"Bundle.entry[0].resource", func(version string) []string {
			out := []string{"error constraint:bdl-5 @Bundle.entry[0]"}
			if version == "5.0.0" {
				out = append(out, "error constraint:bdl-3a @Bundle")
			}
			return out
		}},
	{"contained", `{"resourceType":"Patient","contained":[%s]}`, "Patient.contained[0]", nil},
	{"parameter", `{"resourceType":"Parameters","parameter":[{"name":"a","resource":%s}]}`, "Parameters.parameter[0].resource",
		func(string) []string { return []string{"error constraint:inv-1 @Parameters.parameter[0]"} }},
	{"outcome", `{"resourceType":"Bundle","type":"transaction-response","entry":[{"response":{"status":"200","outcome":%s}}]}`,
		"Bundle.entry[0].response.outcome", nil},
}

// rtNames es el id que da cada nombre como tipo de un recurso; "" si lo es. MetadataResource es lógico en R4, no está en
// R4B y es abstract en R5.
func rtNames(version string) map[string]string {
	names := map[string]string{
		"Patient": "", "Visit": "",
		"vitalsigns": rtUnknown, "gadget-profile": rtUnknown,
		"Resource": rtAbstract, "DomainResource": rtAbstract,
		"HumanName": rtUnknown, "string": rtUnknown, "Element": rtUnknown,
		"Nope": rtUnknown, "Ticket": rtUnknown,
		"MetadataResource": rtUnknown,
	}
	if version == "5.0.0" {
		names["MetadataResource"] = rtAbstract
	}
	return names
}

func TestResourceTypeByPosition(t *testing.T) {
	for _, version := range crVersions {
		v := rtValidator(t, version)
		if v.Registry().GetByURL(cdCore+"vitalsigns") == nil {
			t.Fatalf("%s: no core profile vitalsigns", version)
		}
		for _, p := range rtPositions {
			for name, id := range rtNames(version) {
				t.Run(version+"/"+p.name+"/"+name, func(t *testing.T) {
					res := rtValidate(t, v, fmt.Sprintf(p.document, `{"resourceType":"`+name+`","id":"x"}`))
					if id == "" {
						if got := rtAboutType(res); len(got) != 0 {
							t.Errorf("got %q, want none", got)
						}
						// Nada refiere al recurso contenido: dom-3 (references.html#contained).
						var want []string
						if p.name == "contained" {
							want = []string{"error constraint:dom-3 @Patient"}
						}
						if got := rtErrors(res); !slices.Equal(got, want) {
							t.Errorf("got %q, want %q", got, want)
						}
						return
					}
					want := []string{"error " + id + " @" + p.path}
					if p.also != nil {
						want = append(want, p.also(version)...)
					}
					slices.Sort(want)
					if got := rtErrors(res); !slices.Equal(got, want) {
						t.Errorf("got  %q\nwant %q", got, want)
					}
					if got := rtAboutType(res); len(got) != 1 {
						t.Errorf("reported %q, want one issue about the type", got)
					}
					// El texto de un abstract no dice que el tipo sea desconocido (D3).
					for _, is := range res.Issues {
						if is.MessageID == rtAbstract && is.Diagnostics != "Resource type '"+name+"' is abstract, so no instance can have it" {
							t.Errorf("text %q", is.Diagnostics)
						}
					}
				})
			}
		}
	}
}

// D4: los hijos de un objeto rechazado no se validan.
func TestRejectedResourceTypeHidesItsChildren(t *testing.T) {
	for _, version := range crVersions {
		v := rtValidator(t, version)
		for _, name := range []string{"DomainResource", "HumanName", "Nope"} {
			res := rtValidate(t, v, `{"resourceType":"Patient","contained":[{"resourceType":"`+name+`","family":5,"text":5}]}`)
			id := rtNames(version)[name]
			if got, want := rtErrors(res), []string{"error " + id + " @Patient.contained[0]"}; !slices.Equal(got, want) {
				t.Errorf("%s/%s: got %q, want %q", version, name, got, want)
			}
		}
	}
}

// El tipo propio se valida igual en la raíz y en una entry: su contenido y su perfil.
func TestCustomResourceTypeContent(t *testing.T) {
	entry := rtPositions[1].document
	for _, version := range crVersions {
		v := rtValidator(t, version)
		for _, c := range []struct{ name, resource, id, path string }{
			{"wrong JSON type", `{"resourceType":"Visit","marker":5}`, "error TYPE_WRONG_JSON_TYPE", ".marker"},
			{"declared profile", `{"resourceType":"Visit","meta":{"profile":["` + rtVisitProfile + `"]}}`, "error CARDINALITY_MIN", ".marker"},
		} {
			for _, p := range []struct{ document, root string }{{"%s", "Visit"}, {entry, "Bundle.entry[0].resource"}} {
				res := rtValidate(t, v, fmt.Sprintf(p.document, c.resource))
				if got, want := rtErrors(res), []string{c.id + " @" + p.root + c.path}; !slices.Equal(got, want) {
					t.Errorf("%s/%s at %s: got %q, want %q", version, c.name, p.root, got, want)
				}
			}
		}
	}
}

// D6: un tipo encontrado por nombre sin snapshot publicado da un solo error, antes y después de generarlo.
func TestResourceTypeWithoutPublishedSnapshot(t *testing.T) {
	const want = "error " + rtSnapshot + " @Draft"
	for _, version := range crVersions {
		v := rtValidator(t, version)
		sd := v.Registry().GetByType("Draft")
		check := func(when string) {
			t.Helper()
			res := rtValidate(t, v, `{"resourceType":"Draft","marker":5}`)
			if len(res.Issues) != 1 || rtShort(res.Issues[0]) != want || !strings.Contains(res.Issues[0].Diagnostics, "'"+rtBase+"Draft'") {
				t.Errorf("%s %s: got %v, want only %q", version, when, res.Issues, want)
			}
		}
		check("before")
		if err := v.Registry().EnsureSnapshot(context.Background(), sd); err != nil || !sd.SnapshotGenerated() {
			t.Fatalf("%s: snapshot not generated: %v", version, err)
		}
		check("after")
	}
}

// D8: la definición que la raíz encuentra por la URL de HL7 se usa como hasta ahora.
func TestRootDefinitionByHL7URL(t *testing.T) {
	for _, version := range crVersions {
		v := rtValidator(t, version)
		for resource, want := range map[string][]string{
			`{"resourceType":"Bare","marker":"a"}`: nil,
			`{"resourceType":"Bare"}`:              {"error CARDINALITY_MIN @Bare.marker"},
		} {
			res := rtValidate(t, v, resource, ValidateWithProfile(rtBareProfile))
			if got := rtErrors(res); !slices.Equal(got, want) {
				t.Errorf("%s: %s: got %q, want %q", version, resource, got, want)
			}
		}
		if got := v.Registry().GetByType("Gadget").URL; got != rtBase+"gadget-profile" {
			t.Fatalf("%s: the type index holds %s, not the profile loaded first", version, got)
		}
		if got := rtErrors(rtValidate(t, v, `{"resourceType":"Gadget"}`)); len(got) != 0 {
			t.Errorf("%s: the rules of the profile apply at the root: %q", version, got)
		}
	}
}

// D8: la raíz que se encontró por la URL de HL7 se sigue comprobando en todas las fases aunque el índice de tipos tenga
// otra definición, abstract, cargada antes (extension.html: el contexto dice dónde se puede usar una extensión).
func TestRootExtensionContextWithAnotherDefinition(t *testing.T) {
	for _, version := range crVersions {
		trip := func(url string, abstract bool) map[string]any {
			def := rtDef(version, url, "Trip", "resource", "specialization", cdCore+"DomainResource",
				rtElement("Trip.extension", 0, "*", "Extension"))
			def["abstract"] = abstract
			return def
		}
		_, defs := rtDefs(t, version)
		v, err := New(WithVersion(version),
			WithConformancePackage("rt.first", "1.0.0", reqJSON(t, trip(rtBase+"Trip", true))),
			WithConformancePackage("rt.second", "1.0.0", append(defs, reqJSON(t, trip(cdCore+"Trip", false))...)))
		if err != nil {
			t.Fatal(err)
		}
		if !v.Registry().GetByType("Trip").Abstract {
			t.Fatalf("%s: the type index does not hold the abstract definition", version)
		}
		res := rtValidate(t, v, `{"resourceType":"Trip","extension":[{"url":"`+rtExtension+`","valueString":"a"}]}`)
		if got, want := rtErrors(res), []string{"error EXTENSION_INVALID_CONTEXT @Trip"}; !slices.Equal(got, want) {
			t.Errorf("%s: got %q, want %q", version, got, want)
		}
	}
}

// Un elemento «contained» que no es de tipo recurso no tiene recursos: su resourceType es un dato (Box.part.contained).
func TestContainedElementOfAnotherType(t *testing.T) {
	for _, version := range crVersions {
		v := crValidator(t, version, reqJSON(t, rtDef(version, cdCore+"Box", "Box", "resource", "specialization", cdCore+"DomainResource",
			rtElement("Box.part", 0, "1", "BackboneElement"),
			rtElement("Box.part.contained", 0, "*", "BackboneElement"),
			rtElement("Box.part.contained.resourceType", 1, "1", "code")))...)
		for _, name := range []string{"Resource", "HumanName", "Nope", "Patient"} {
			res := rtValidate(t, v, `{"resourceType":"Box","part":{"contained":[{"resourceType":"`+name+`"}]}}`)
			if got := rtErrors(res); len(got) != 0 {
				t.Errorf("%s/%s: got %q, want no errors", version, name, got)
			}
		}
	}
}

// Un «contained» definido con una contentReference a un elemento con recursos los tiene: sus ids no se repiten
// (references.html#contained).
func TestContainedElementByContentReference(t *testing.T) {
	for _, version := range crVersions {
		field := rtElement("Box.contained", 0, "*", "")
		field["contentReference"] = cdCore + "DomainResource#DomainResource.contained"
		v := crValidator(t, version, reqJSON(t,
			rtDef(version, cdCore+"Box", "Box", "resource", "specialization", cdCore+"DomainResource", field))...)
		res := rtValidate(t, v, `{"resourceType":"Box","contained":[{"resourceType":"Patient","id":"x"},{"resourceType":"Patient","id":"x"}]}`)
		if got, want := rtErrors(res), []string{"error CONTAINED_DUPLICATE_ID @Box.contained[1]"}; !slices.Equal(got, want) {
			t.Errorf("%s: got %q, want %q", version, got, want)
		}
	}
}

// D4: los perfiles que declara un objeto rechazado no se aplican, tampoco donde Normalize no lo reemplaza porque la
// definición del tipo de la raíz no tiene snapshot.
func TestRejectedResourceTypeHidesItsProfiles(t *testing.T) {
	const profile = rtBase + "name-needs-family"
	for _, version := range crVersions {
		name := treeProfile(profile, "complex-type", "HumanName", cdCore+"HumanName", map[string]any{
			"id": "HumanName", "path": "HumanName", "constraint": []any{treeConstraint("hn-1", "family.exists()")}})
		v := crValidator(t, version, append(reqJSON(t,
			rtResource(version, cdCore+"Bare", "Bare", "specialization", 0, false),
			rtDef(version, rtBareProfile, "Bare", "resource", "constraint", cdCore+"Bare", rtElement("Bare.held", 0, "1", "Resource"))), name)...)
		for _, typ := range []string{"HumanName", "Nope"} {
			for _, declared := range []string{profile, cdCore + "Element"} {
				res := rtValidate(t, v, `{"resourceType":"Bare","held":{"resourceType":"`+typ+`","meta":{"profile":["`+declared+`"]}}}`,
					ValidateWithProfile(rtBareProfile))
				if got, want := rtErrors(res), []string{"error " + rtUnknown + " @Bare.held"}; !slices.Equal(got, want) {
					t.Errorf("%s/%s/%s: got %q, want %q", version, typ, declared, got, want)
				}
			}
		}
	}
}

// Delete: solo cuenta el tipo de la raíz.
func TestDeleteResourceType(t *testing.T) {
	for _, version := range crVersions {
		v := rtValidator(t, version)
		del := ValidateWithMode(ValidateModeDelete)
		for name, id := range rtNames(version) {
			var want []string
			if id != "" {
				want = []string{"error " + id + " @"}
			}
			res := rtValidate(t, v, `{"resourceType":"`+name+`","id":"x"}`, del)
			if got := rtErrors(res); !slices.Equal(got, want) || len(res.Issues) != len(want) {
				t.Errorf("%s/%s: got %v, want %q", version, name, res.Issues, want)
			}
		}
		res := rtValidate(t, v, `{"resourceType":"Draft","id":"x"}`, del)
		if got, want := rtErrors(res), []string{"error " + rtSnapshot + " @Draft"}; !slices.Equal(got, want) {
			t.Errorf("%s/Draft: got %q, want %q", version, got, want)
		}
		contained := `{"resourceType":"Patient","id":"x","contained":[{"resourceType":"Resource"},{"resourceType":"Nope"}]}`
		if res := rtValidate(t, v, contained, del); len(res.Issues) != 0 {
			t.Errorf("%s: delete looks at what is contained: %v", version, res.Issues)
		}
		for _, opt := range []ValidateOption{ValidateWithProfile(reqMissing), ValidateWithIG("rt.missing#1.0.0")} {
			result, err := v.Validate(context.Background(), []byte(`{"resourceType":"Resource","id":"x"}`), del, opt)
			assertRefused(t, result, err)
		}
	}
}

// Quien lee por su cuenta un recurso contenido trata un tipo abstract y un tipo de dato como un nombre desconocido.
func TestDirectConsumersOfARejectedType(t *testing.T) {
	ctx := context.Background()
	for _, version := range crVersions {
		v := rtValidator(t, version)
		reg := v.Registry()
		patient := reg.GetByType("Patient")
		for _, name := range []string{"Nope", "HumanName", "Resource", "DomainResource", "Widget"} {
			t.Run(version+"/"+name, func(t *testing.T) {
				document := `{"resourceType":"Patient","contained":[{"resourceType":"` + name + `","id":"c","code":"B",` +
					`"extension":[{"url":"` + rtExtension + `","valueString":"a"}],` +
					`"contained":[{"resourceType":"Organization","id":"o"}]}]}`
				var data map[string]any
				if err := json.Unmarshal([]byte(document), &data); err != nil {
					t.Fatal(err)
				}

				if found := walker.Discover(ctx, reg, patient, data, "Patient").Resources; len(found) != 0 {
					t.Errorf("walker: discovered %s (%d)", found[0].ResourceType, len(found))
				}

				fixed := issue.NewResult()
				fixedpattern.New(reg).ValidateData(data, patient, fixed)
				if len(fixed.Issues) != 0 {
					t.Errorf("fixedpattern: %v", fixed.Issues)
				}

				contexts := issue.NewResult()
				extension.New(reg, v.TerminologyRegistry(), primitive.New(reg)).ValidateData(ctx, data, patient, contexts)
				for _, is := range contexts.Issues {
					if is.MessageID == string(issue.DiagExtensionInvalidContext) {
						t.Errorf("extension: %v", rtShort(is))
					}
				}

				invariants := issue.NewResult()
				constraint.New(reg, v.TerminologyRegistry()).Validate(ctx, []byte(document), patient, nil, invariants)
				for _, is := range invariants.Issues {
					if slices.ContainsFunc(is.Expression, func(e string) bool { return strings.HasPrefix(e, "Patient.contained[0]") }) {
						t.Errorf("constraint: %v %s", rtShort(is), is.Diagnostics)
					}
				}
			})
		}
	}
}
