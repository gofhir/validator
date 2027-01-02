package validator

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/internal/testfhir"
	"github.com/gofhir/validator/v2/pkg/loader"
	"github.com/gofhir/validator/v2/pkg/registry"
	"github.com/gofhir/validator/v2/pkg/terminology"
)

// Plan: docs/plans/2027-01-01-element-context.md, issue #315. Extension context Element names a
// DomainResource too (defining-extensions.html: "a type of element and a expression of "Element"
// means that the extension can appear on any element and also on any DomainResource"; ADR-018).
//
// A silence proves nothing, so each resource holds two extensions at the same place: one with context
// Element, which is allowed, and one with context Patient.name, which is not.

const (
	ecExtBase  = "https://example.org/fhir/StructureDefinition/ec-"
	ecDefBase  = "http://hl7.org/fhir/StructureDefinition/"
	ecExample  = "http://example.org/fhir/StructureDefinition/"
	ecText     = `"text":{"status":"generated","div":"<div xmlns=\"http://www.w3.org/1999/xhtml\">x</div>"}`
	ecRivalURL = ecExample + "rival-patient"
)

func ecMarshal(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

func ecSD(version, url, typ, base, derivation, kind string, differential []any, extra map[string]any) map[string]any {
	sd := map[string]any{
		"resourceType": "StructureDefinition", "url": url, "name": "Ec", "status": "active", "fhirVersion": version,
		"kind": kind, "abstract": false, "type": typ, "baseDefinition": base, "derivation": derivation,
		"differential": map[string]any{"element": differential},
	}
	for k, v := range extra {
		sd[k] = v
	}
	return sd
}

// ecExtension is an extension definition with a string value, the element contexts and the context
// invariants given.
func ecExtension(version, id string, contexts []string, invariants ...string) []byte {
	list := make([]any, len(contexts))
	for i, c := range contexts {
		list[i] = map[string]any{"type": "element", "expression": c}
	}
	extra := map[string]any{"context": list}
	if len(invariants) > 0 {
		extra["contextInvariant"] = invariants
	}
	return ecMarshal(ecSD(version, ecExtBase+id, "Extension", ecDefBase+"Extension", "constraint", "complex-type", []any{
		map[string]any{"id": "Extension", "path": "Extension"},
		map[string]any{"id": "Extension.url", "path": "Extension.url", "fixedUri": ecExtBase + id},
		map[string]any{"id": "Extension.value[x]", "path": "Extension.value[x]", "type": []any{map[string]any{"code": "string"}}},
	}, extra))
}

func ecExtensions(version string) [][]byte {
	return [][]byte{
		ecExtension(version, "element", []string{"Element"}),
		ecExtension(version, "name", []string{"Patient.name"}),
		ecExtension(version, "name-element", []string{"Patient.name", "Element"}),
		ecExtension(version, "element-name", []string{"Element", "Patient.name"}),
		ecExtension(version, "gendered", []string{"Element"}, "gender.exists()"),
		ecExtension(version, "observation-gendered", []string{"Observation", "Element"}, "gender.exists()"),
		ecExtension(version, "canonical", []string{"CanonicalResource"}),
	}
}

// ecCustom is a resource type of its own, a specialization of the core's base, with base's snapshot,
// one element more (note) and, when base declares none, extension.
func ecCustom(t testing.TB, version, url, typ, base string) map[string]any {
	t.Helper()
	var snapshot []any
	for _, p := range testfhir.Packages(t, version) {
		if raw, ok := p.Resources[ecDefBase+base]; ok {
			var sd struct {
				Snapshot struct {
					Element []any `json:"element"`
				} `json:"snapshot"`
			}
			if err := json.Unmarshal(raw, &sd); err != nil {
				t.Fatal(err)
			}
			snapshot = sd.Snapshot.Element
			break
		}
	}
	if snapshot == nil {
		t.Fatalf("no snapshot of %s in FHIR %s", base, version)
	}
	declared := false
	for _, e := range snapshot {
		m := e.(map[string]any)
		for _, k := range []string{"id", "path"} {
			m[k] = typ + strings.TrimPrefix(m[k].(string), base)
		}
		declared = declared || m["path"] == typ+".extension"
	}
	own := []any{}
	add := func(name, typeCode, upper string) {
		path := typ + "." + name
		own = append(own, map[string]any{"id": path, "path": path, "min": 0, "max": upper,
			"base": map[string]any{"path": path, "min": 0, "max": upper}, "type": []any{map[string]any{"code": typeCode}}})
	}
	if !declared {
		add("extension", "Extension", "*")
	}
	add("note", "string", "1")
	sd := ecSD(version, url, typ, ecDefBase+base, "specialization", "resource",
		append([]any{map[string]any{"id": typ, "path": typ}}, own...), nil)
	sd["snapshot"] = map[string]any{"element": append(snapshot, own...)}
	return sd
}

func ecProfile(version, url, typ, base string, differential ...any) []byte {
	return ecMarshal(ecSD(version, url, typ, base, "constraint", "resource",
		append([]any{map[string]any{"id": typ, "path": typ}}, differential...), nil))
}

func ecRequired(path string) map[string]any {
	return map[string]any{"id": path, "path": path, "min": 1}
}

// ecDefinitions are what a validator of the version is given: the extensions, the profiles and
// resource types of its own.
func ecDefinitions(t testing.TB, version string) [][]byte {
	t.Helper()
	slicedBundle := func(id, rules string) []byte {
		slice := func(name, profile, upper string, lower int) []any {
			return []any{
				map[string]any{"id": "Bundle.entry:" + name, "path": "Bundle.entry", "sliceName": name, "min": lower, "max": upper},
				map[string]any{"id": "Bundle.entry:" + name + ".resource", "path": "Bundle.entry.resource",
					"type": []any{map[string]any{"code": "Patient", "profile": []any{ecExample + profile}}}},
			}
		}
		entry := map[string]any{"id": "Bundle.entry", "path": "Bundle.entry", "slicing": map[string]any{
			"discriminator": []any{map[string]any{"type": "profile", "path": "resource"}}, "rules": rules}}
		differential := slices.Concat([]any{entry}, slice("a", "gender", "1", 1), slice("b", "birthdate", "*", 0))
		return ecProfile(version, ecExample+id, "Bundle", ecDefBase+"Bundle", differential...)
	}
	pinned := ecCustom(t, version, ecExample+"EcPinned", "EcPinned", "DomainResource")
	pinned["baseDefinition"] = ecDefBase + "DomainResource|" + version
	return append(ecExtensions(version),
		ecProfile(version, ecExample+"gender", "Patient", ecDefBase+"Patient", ecRequired("Patient.gender")),
		ecProfile(version, ecExample+"birthdate", "Patient", ecDefBase+"Patient", ecRequired("Patient.birthDate")),
		slicedBundle("closed", "closed"), slicedBundle("open", "open"),
		ecMarshal(ecCustom(t, version, ecExample+"EcDomain", "EcDomain", "DomainResource")),
		ecMarshal(ecCustom(t, version, ecExample+"EcResource", "EcResource", "Resource")),
		ecMarshal(pinned),
	)
}

// ecExts writes the extensions named, each with a string value.
func ecExts(ids ...string) string {
	list := make([]string, len(ids))
	for i, id := range ids {
		list[i] = `{"url":"` + ecExtBase + id + `","valueString":"v"}`
	}
	return `"extension":[` + strings.Join(list, ",") + `]`
}

// ecIssues are the errors of body, as "<message ID> <extension> @ <location>"; the context errors
// name the extension they are about.
func ecIssues(t *testing.T, v *Validator, body string, contextOnly bool) []string {
	t.Helper()
	res, err := v.Validate(checkedCtx(t), []byte(body))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, is := range res.Issues {
		aboutContext := is.MessageID == "EXTENSION_INVALID_CONTEXT" || is.MessageID == "EXTENSION_CONTEXT_INVARIANT"
		if is.Severity != "error" || contextOnly && !aboutContext {
			continue
		}
		s := is.MessageID
		if _, rest, ok := strings.Cut(is.Diagnostics, ecExtBase); ok && aboutContext {
			id, _, _ := strings.Cut(rest, "'")
			s += " " + id
		}
		got = append(got, s+" @ "+strings.Join(is.Expression, ","))
	}
	slices.Sort(got)
	return got
}

func ecCheck(t *testing.T, got []string, want ...string) {
	t.Helper()
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func ecNotAllowed(id, at string) string { return "EXTENSION_INVALID_CONTEXT " + id + " @ " + at }

func ecInvariant(id, at string) string { return "EXTENSION_CONTEXT_INVARIANT " + id + " @ " + at }

func TestElementContextOnResources(t *testing.T) {
	const gender = `"gender":"male",`
	patient := func(rest string) string { return `{"resourceType":"Patient",` + ecText + `,` + rest + `}` }
	both := func(id string) string { return ecExts(id, "name") }
	observation := func(contained string) string {
		return `{"resourceType":"Observation",` + ecText + `,"status":"final","code":{"text":"x"},"contained":[` + contained +
			`],"subject":{"reference":"#p"}}`
	}
	for _, version := range crVersions {
		t.Run(version, func(t *testing.T) {
			v := crValidator(t, version, ecDefinitions(t, version)...)
			custom := func(typ, rest string) string {
				text := ecText + `,`
				if typ == "EcResource" {
					text = ""
				}
				return `{"resourceType":"` + typ + `",` + text + rest + `,"note":"x"}`
			}
			for _, c := range []struct {
				name, body string
				want       []string
			}{
				{"Element at the root", patient(both("element")), []string{ecNotAllowed("name", "Patient")}},
				{"Patient.name and Element", patient(both("name-element")), []string{ecNotAllowed("name", "Patient")}},
				{"Element and Patient.name", patient(both("element-name")), []string{ecNotAllowed("name", "Patient")}},
				{"invariant that holds", patient(gender + both("gendered")), []string{ecNotAllowed("name", "Patient")}},
				{"invariant that does not", patient(both("gendered")),
					[]string{ecInvariant("gendered", "Patient"), ecNotAllowed("name", "Patient")}},
				{"another type and Element, invariant that holds", patient(gender + both("observation-gendered")),
					[]string{ecNotAllowed("name", "Patient")}},
				{"another type and Element, invariant that does not", patient(both("observation-gendered")),
					[]string{ecInvariant("observation-gendered", "Patient"), ecNotAllowed("name", "Patient")}},
				{"with a profile", patient(gender + `"meta":{"profile":["` + ecExample + `gender"]},` + both("element")),
					[]string{ecNotAllowed("name", "Patient")}},
				{"contained", observation(`{"resourceType":"Patient","id":"p",` + both("element") + `}`),
					[]string{ecNotAllowed("name", "Observation.contained[0]")}},
				{"a Bundle entry", `{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"http://example.org/Patient/1",` +
					`"resource":` + patient(`"id":"1",`+both("element")) + `}]}`,
					[]string{ecNotAllowed("name", "Bundle.entry[0].resource")}},
				{"a type of its own on DomainResource", custom("EcDomain", both("element")), []string{ecNotAllowed("name", "EcDomain")}},
				{"on DomainResource with its version", custom("EcPinned", both("element")), []string{ecNotAllowed("name", "EcPinned")}},
				{"on Resource only, which is not a DomainResource", custom("EcResource", both("element")),
					[]string{ecNotAllowed("element", "EcResource"), ecNotAllowed("name", "EcResource")}},
			} {
				t.Run(c.name, func(t *testing.T) {
					ecCheck(t, ecIssues(t, v, c.body, true), c.want...)
				})
			}

			// A type of its own is structurally valid: the only errors are the contexts'.
			t.Run("a type of its own has no other error", func(t *testing.T) {
				ecCheck(t, ecIssues(t, v, custom("EcResource", both("element")), false),
					ecNotAllowed("element", "EcResource"), ecNotAllowed("name", "EcResource"))
			})

			// Contexts of use are checked in modifierExtension too, beside its other checks. The two
			// extensions there are not defined as modifiers: that placement is an error of its own,
			// which is not judged yet (#331).
			t.Run("modifierExtension", func(t *testing.T) {
				body := patient(strings.Replace(ecExts("element", "name", "unknown"), `"extension"`, `"modifierExtension"`, 1))
				ecCheck(t, ecIssues(t, v, body, false),
					ecNotAllowed("name", "Patient"), "MODIFIER_EXTENSION_UNKNOWN @ Patient.modifierExtension[2]")
			})

			// The message lists Element last, after the ancestors and the interfaces.
			t.Run("the names of the target", func(t *testing.T) {
				// R5's Resource derives from Base, and its ValueSet declares MetadataResource too.
				patientNames := "Patient, DomainResource, Resource, Element"
				valueSetNames := "ValueSet, DomainResource, Resource, CanonicalResource, Element"
				if version == "5.0.0" {
					patientNames = "Patient, DomainResource, Resource, Base, Element"
					valueSetNames = "ValueSet, DomainResource, Resource, Base, MetadataResource, CanonicalResource, Element"
				}
				valueSet := `{"resourceType":"ValueSet",` + ecText + `,"status":"draft",` + ecExts("name") + `}`
				for body, names := range map[string]string{patient(ecExts("name")): patientNames, valueSet: valueSetNames} {
					res, err := v.Validate(checkedCtx(t), []byte(body))
					if err != nil {
						t.Fatal(err)
					}
					want := "Extension '" + ecExtBase + "name' is not allowed in context '" + names + "'"
					var got []string
					for _, is := range res.Issues {
						if is.Severity == "error" {
							got = append(got, is.Diagnostics)
						}
					}
					ecCheck(t, got, want)
				}
			})
		})
	}
}

// Slices by profile: a conformance check decides with the same rule as the validation, so a valid
// extension with context Element leaves a Bundle's errors as they are without it.
func TestElementContextInSliceConformance(t *testing.T) {
	const gender, birthDate = `"gender":"male",`, `"birthDate":"1975-01-01",`
	bundle := func(profile string, patients ...string) string {
		entries := make([]string, len(patients))
		for i, p := range patients {
			id := string(rune('0' + i))
			entries[i] = `{"fullUrl":"http://example.org/Patient/` + id + `","resource":{"resourceType":"Patient","id":"` + id +
				`",` + ecText + `,` + p + `}}`
		}
		return `{"resourceType":"Bundle","meta":{"profile":["` + ecExample + profile + `"]},"type":"collection","entry":[` +
			strings.Join(entries, ",") + `]}`
	}
	const (
		noMatch  = "SLICING_NO_MATCH @ Bundle.entry"
		aMissing = "SLICING_CARDINALITY_MIN @ Bundle.entry:a"
		aTooMany = "SLICING_CARDINALITY_MAX @ Bundle.entry:a"
		multiple = "SLICING_MULTIPLE_MATCH @ Bundle.entry[0]"
	)
	entry0 := ecNotAllowed("name", "Bundle.entry[0].resource")
	entry1 := ecNotAllowed("name", "Bundle.entry[1].resource")
	for _, version := range crVersions {
		t.Run(version, func(t *testing.T) {
			v := crValidator(t, version, ecDefinitions(t, version)...)
			for _, c := range []struct {
				name, profile string
				patients      []string
				want          []string
			}{
				{"closed, in a", "closed", []string{gender}, nil},
				{"closed, one in each", "closed", []string{gender, birthDate}, nil},
				{"closed, conforms to a and b", "closed", []string{gender + birthDate}, []string{multiple}},
				{"closed, the second conforms to neither", "closed", []string{gender, ""}, []string{noMatch + "[1]"}},
				{"open, in a", "open", []string{gender}, nil},
				{"open, two in a", "open", []string{gender, gender}, []string{aTooMany}},
			} {
				t.Run(c.name, func(t *testing.T) {
					with, without := make([]string, len(c.patients)), make([]string, len(c.patients))
					for i, p := range c.patients {
						body := `"active":true,` + p
						with[i], without[i] = body+ecExts("element"), strings.TrimSuffix(body, ",")
					}
					ecCheck(t, ecIssues(t, v, bundle(c.profile, with...), false), c.want...)
					ecCheck(t, ecIssues(t, v, bundle(c.profile, without...), false), c.want...)
				})
			}

			// The extension that is not allowed stays an error, and keeps its entry out of the slice.
			for _, c := range []struct {
				name, profile string
				patients      []string
				want          []string
			}{
				{"closed, both extensions", "closed", []string{gender + ecExts("element", "name")},
					[]string{entry0, noMatch + "[0]", aMissing}},
				{"closed, only Patient.name", "closed", []string{gender + ecExts("name")}, []string{entry0, noMatch + "[0]", aMissing}},
				{"open, only Patient.name", "open", []string{gender + ecExts("name")}, []string{entry0, aMissing}},
				{"closed, both in both entries", "closed",
					[]string{gender + ecExts("element", "name"), birthDate + ecExts("element", "name")},
					[]string{entry0, entry1, noMatch + "[0]", noMatch + "[1]", aMissing}},
				// The invariant is judged, which the context error hid.
				{"closed, invariant that does not hold", "closed", []string{birthDate + `"meta":{"profile":["` + ecExample + `birthdate"]},` +
					ecExts("gendered")}, []string{ecInvariant("gendered", "Bundle.entry[0].resource"), noMatch + "[0]", aMissing}},
			} {
				t.Run(c.name, func(t *testing.T) {
					ecCheck(t, ecIssues(t, v, bundle(c.profile, c.patients...), false), c.want...)
				})
			}
		})
	}
}

// ecRivalPatient is another definition of the type Patient, on Resource only.
func ecRivalPatient(t testing.TB, version string) []byte {
	return ecMarshal(ecCustom(t, version, ecRivalURL, "Patient", "Resource"))
}

// ecLogicalPatient is a logical model of the type Patient.
func ecLogicalPatient(version string) []byte {
	return ecMarshal(ecSD(version, ecExample+"logical-patient", "Patient", ecDefBase+"Element", "specialization", "logical",
		[]any{map[string]any{"id": "Patient", "path": "Patient", "min": 0, "max": "*"},
			map[string]any{"id": "Patient.x", "path": "Patient.x", "min": 0, "max": "1", "type": []any{map[string]any{"code": "string"}}}}, nil))
}

// ecResolver resolves every canonical to one definition.
type ecResolver []byte

func (r ecResolver) ResolveProfile(context.Context, string, string) ([]byte, error) { return r, nil }

// The definition selected for the resource is the one its contexts are checked with, whatever the
// validation loads afterwards: here another version of the core's Patient, which the resolver gives
// for meta.profile.
func TestElementContextWithTheDefinitionSelected(t *testing.T) {
	const version = "4.0.1"
	later := ecCustom(t, version, ecDefBase+"Patient", "Patient", "Resource")
	later["version"] = "9.9.9"
	v, err := New(WithVersion(version), WithConformanceResources(ecExtensions(version)),
		WithProfileResolver(ecResolver(ecMarshal(later))))
	if err != nil {
		t.Fatal(err)
	}
	body := `{"resourceType":"Patient",` + ecText + `,"meta":{"profile":["` + ecDefBase + `Patient|9.9.9"]},` +
		ecExts("element", "name") + `}`
	ecCheck(t, ecIssues(t, v, body, true), ecNotAllowed("name", "Patient"))
	if sd := v.Registry().GetByURL(ecDefBase + "Patient"); sd == nil || sd.Version != "9.9.9" {
		t.Fatalf("the resolver's definition was not loaded: %v", sd)
	}
}

// The contexts of use are checked with the definition the validation selected, so the order of
// meta.profile does not matter, nor the order the definitions of a type were loaded in.
func TestElementContextWithRivalDefinitions(t *testing.T) {
	const version = "4.0.1"
	core, rival := ecExample+"gender", ecExample+"on-rival"
	defs := append(ecExtensions(version),
		ecProfile(version, core, "Patient", ecDefBase+"Patient", ecRequired("Patient.gender")),
		ecProfile(version, rival, "Patient", ecRivalURL))
	body := func(profiles ...string) string {
		return `{"resourceType":"Patient",` + ecText + `,"gender":"male","meta":{"profile":["` + strings.Join(profiles, `","`) +
			`"]},` + ecExts("element", "name") + `}`
	}

	// The rival loaded before and after the core: the embeddedBase hook gives New the packages.
	for _, order := range []string{"rival first", "rival last", "logical model first"} {
		t.Run(order, func(t *testing.T) {
			hook := embeddedBase
			embeddedBase = func(string) ([]*loader.Package, *registry.Registry, *terminology.Registry, error) {
				pkgs := testfhir.Packages(t, version)
				added := &loader.Package{Name: "test.rival", Version: "1.0.0", Resources: map[string]json.RawMessage{}}
				if order == "logical model first" {
					added.Resources[ecExample+"logical-patient"] = ecLogicalPatient(version)
				} else {
					added.Resources[ecRivalURL] = ecRivalPatient(t, version)
				}
				if order == "rival last" {
					pkgs = append(pkgs, added)
				} else {
					pkgs = append([]*loader.Package{added}, pkgs...)
				}
				return pkgs, nil, testfhir.Terminology(t, version), nil
			}
			t.Cleanup(func() { embeddedBase = hook })
			given := defs
			if order == "logical model first" {
				given = ecExtensions(version)
			}
			v, err := New(WithVersion(version), WithConformanceResources(given))
			if err != nil {
				t.Fatal(err)
			}

			root := `{"resourceType":"Patient",` + ecText + `,` + ecExts("element", "name") + `}`
			ecCheck(t, ecIssues(t, v, root, true), ecNotAllowed("name", "Patient"))
			if order == "logical model first" {
				// Other phases look the type up by name: the held Patient is no resource to them, and
				// its contexts are not checked. Not this rule's to change.
				contained := `{"resourceType":"Observation",` + ecText + `,"status":"final","code":{"text":"x"},"contained":[` +
					`{"resourceType":"Patient","id":"p",` + ecExts("element", "name") + `}],"subject":{"reference":"#p"}}`
				got := ecIssues(t, v, contained, false)
				if !slices.Contains(got, "STRUCTURE_UNKNOWN_RESOURCE @ Observation.contained[0]") ||
					slices.ContainsFunc(got, func(s string) bool { return strings.HasPrefix(s, "EXTENSION_") }) {
					t.Errorf("contained: %q", got)
				}
				entry := `{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"http://example.org/Patient/1","resource":` +
					`{"resourceType":"Patient","id":"1",` + ecExts("element", "name") + `}}]}`
				got = ecIssues(t, v, entry, false)
				if !slices.Contains(got, "STRUCTURE_UNKNOWN_RESOURCE @ Bundle.entry[0].resource") ||
					slices.ContainsFunc(got, func(s string) bool { return strings.HasPrefix(s, "EXTENSION_") }) {
					t.Errorf("entry: %q", got)
				}
				return
			}
			for _, profiles := range [][]string{{core, rival}, {rival, core}} {
				ecCheck(t, ecIssues(t, v, body(profiles...), true), ecNotAllowed("name", "Patient"))
			}
		})
	}
}
