package extension

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofhir/validator/v2/internal/testfhir"
	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/loader"
	"github.com/gofhir/validator/v2/pkg/primitive"
	"github.com/gofhir/validator/v2/pkg/registry"
	"github.com/gofhir/validator/v2/pkg/terminology"
)

const (
	ecBase = "http://hl7.org/fhir/StructureDefinition/"
	ecOwn  = "http://example.org/fhir/StructureDefinition/"
)

func ecDefinition(url, typ, base, derivation, kind, extra string, elements ...string) json.RawMessage {
	return json.RawMessage(`{"resourceType":"StructureDefinition","url":"` + url + `","name":"Ec","status":"active",` +
		`"fhirVersion":"4.0.1","kind":"` + kind + `","abstract":false,"type":"` + typ + `","baseDefinition":"` + base +
		`","derivation":"` + derivation + `"` + extra + `,"snapshot":{"element":[` + strings.Join(elements, ",") + `]}}`)
}

func ecElement(path, typeCode string) string {
	if typeCode == "" {
		return `{"id":"` + path + `","path":"` + path + `","min":0,"max":"*"}`
	}
	return `{"id":"` + path + `","path":"` + path + `","min":0,"max":"*","type":[{"code":"` + typeCode + `"}]}`
}

func ecExtensionDefinition(id, expression string) json.RawMessage {
	url := ecOwn + id
	return ecDefinition(url, "Extension", ecBase+"Extension", "constraint", "complex-type",
		`,"context":[{"type":"element","expression":"`+expression+`"}]`,
		ecElement("Extension", ""), ecElement("Extension.extension", "Extension"),
		`{"id":"Extension.url","path":"Extension.url","min":1,"max":"1","fixedUri":"`+url+`","type":[{"code":"uri"}]}`,
		ecElement("Extension.value[x]", "string"))
}

// ecRival is a definition of a core type, on Resource only, at its own url, written for another
// release, whose list of canonical resources does not name it.
func ecRival(typ string) json.RawMessage {
	return json.RawMessage(strings.Replace(string(ecDefinition(ecOwn+"rival-"+typ, typ, ecBase+"Resource", "specialization", "resource", "",
		ecElement(typ, ""), ecElement(typ+".extension", "Extension"), ecElement(typ+".contained", "Resource"))),
		`"fhirVersion":"4.0.1"`, `"fhirVersion":"5.0.0"`, 1))
}

// The walk alone checks contexts with the definition of the resource's type the core publishes,
// whatever was loaded first (ADR-018).
func TestElementContextsWithWhateverLoadsFirst(t *testing.T) {
	logical := ecDefinition(ecOwn+"logical-patient", "Patient", ecBase+"Element", "specialization", "logical", "",
		ecElement("Patient", ""), ecElement("Patient.x", "string"))
	extensions := []json.RawMessage{
		ecExtensionDefinition("element", "Element"), ecExtensionDefinition("name", "Patient.name"),
		ecExtensionDefinition("canonical", "CanonicalResource"),
		ecExtensionDefinition("domain", "DomainResource"),
	}
	ext := func(id string) string { return `{"url":"` + ecOwn + id + `","valueString":"v"}` }
	// Element and DomainResource are allowed on each resource, Patient.name is not.
	both := `"extension":[` + ext("element") + `,` + ext("domain") + `,` + ext("name") + `]`
	pkg := func(resources ...json.RawMessage) *loader.Package {
		p := &loader.Package{Name: "test.ec", Version: "1.0.0", Resources: map[string]json.RawMessage{}}
		for i, r := range resources {
			p.Resources[strings.Repeat("r", i+1)] = r
		}
		return p
	}
	for _, order := range []struct {
		name          string
		first, second []json.RawMessage
	}{
		{name: "the core alone"},
		{name: "a logical model first", first: []json.RawMessage{logical}},
		{name: "a logical model last", second: []json.RawMessage{logical}},
		{name: "other definitions of the types first", first: []json.RawMessage{ecRival("Patient"), ecRival("ValueSet")}},
		{name: "other definitions of the types last", second: []json.RawMessage{ecRival("Patient"), ecRival("ValueSet")}},
	} {
		t.Run(order.name, func(t *testing.T) {
			var reg *registry.Registry
			if order.first == nil {
				reg = testfhir.Registry(t, "4.0.1")
			} else {
				reg = registry.New()
				reg.SetFHIRVersion("4.0.1")
				if err := reg.LoadFromPackages(append([]*loader.Package{pkg(order.first...)}, testfhir.Packages(t, "4.0.1")...)); err != nil {
					t.Fatal(err)
				}
			}
			if err := reg.LoadFromPackages([]*loader.Package{pkg(append(order.second, extensions...)...)}); err != nil {
				t.Fatal(err)
			}
			v := New(reg, terminology.NewRegistry(), primitive.New(reg))
			for _, c := range []struct {
				name, body string
				want       []string
			}{
				{"root", `{"resourceType":"Patient",` + both + `}`, []string{ecOwn + "name @ Patient"}},
				{"contained", `{"resourceType":"Observation","contained":[{"resourceType":"Patient",` + both + `}]}`,
					[]string{ecOwn + "name @ Observation.contained[0]"}},
				{"entry", `{"resourceType":"Bundle","entry":[{"resource":{"resourceType":"Patient",` + both + `}}]}`,
					[]string{ecOwn + "name @ Bundle.entry[0].resource"}},
				{"an interface", `{"resourceType":"ValueSet","extension":[` + ext("canonical") + `,` + ext("element") + `,` + ext("domain") + `,` + ext("name") + `]}`,
					[]string{ecOwn + "name @ ValueSet"}},
			} {
				var resource map[string]any
				if err := json.Unmarshal([]byte(c.body), &resource); err != nil {
					t.Fatal(err)
				}
				sd, _, _ := reg.RootResourceDefinition(resource["resourceType"].(string))
				result := issue.NewResult()
				v.ValidateData(context.Background(), resource, sd, result)
				var got []string
				for _, is := range result.Issues {
					if is.MessageID == string(issue.DiagExtensionInvalidContext) {
						got = append(got, strings.Split(is.Diagnostics, "'")[1]+" @ "+strings.Join(is.Expression, ","))
					}
				}
				if !slices.Equal(got, c.want) {
					t.Errorf("%s: got %q, want %q", c.name, got, c.want)
				}
			}
		})
	}
}

// Element names a target only when its definition is a resource's: a logical model that derives
// from DomainResource is none.
func TestElementNamesResourcesOnly(t *testing.T) {
	reg := testfhir.Registry(t, "4.0.1")
	v := New(reg, terminology.NewRegistry(), primitive.New(reg))
	for _, tt := range []struct {
		kind, base string
		want       bool
	}{
		{"resource", ecBase + "DomainResource", true},
		{"resource", ecBase + "Resource", false},
		{"logical", ecBase + "DomainResource", false},
	} {
		var sd registry.StructureDefinition
		if err := json.Unmarshal(ecDefinition(ecOwn+"x", "X", tt.base, "specialization", tt.kind, "", ecElement("X", "")), &sd); err != nil {
			t.Fatal(err)
		}
		names := v.targetNames(target{sd: &sd, node: sd.Tree().Root(), path: "X"})
		if got := slices.Contains(names, "Element"); got != tt.want {
			t.Errorf("%s on %s: named %q", tt.kind, tt.base, names)
		}
	}
}

// The definition a caller gives in Data is the one the contexts at the resource's root are checked
// with; without one it is the resource's type's.
func TestElementContextWithTheDefinitionGiven(t *testing.T) {
	reg := testfhir.Registry(t, "4.0.1")
	if err := reg.LoadFromPackages([]*loader.Package{{Name: "test.ec", Version: "1.0.0", Resources: map[string]json.RawMessage{
		"rival": ecRival("Patient"), "element": ecExtensionDefinition("element", "Element"),
	}}}); err != nil {
		t.Fatal(err)
	}
	v := New(reg, terminology.NewRegistry(), primitive.New(reg))
	resource := map[string]any{"resourceType": "Patient", "extension": []any{map[string]any{"url": ecOwn + "element", "valueString": "v"}}}
	sd, _, _ := reg.RootResourceDefinition("Patient")
	for _, tt := range []struct {
		name       string
		definition *registry.StructureDefinition
		want       int
	}{
		{"none", nil, 0},
		{"one on Resource only", reg.GetByURL(ecOwn + "rival-Patient"), 1},
	} {
		result := issue.NewResult()
		v.ValidateDataWith(context.Background(), Data{Resource: resource, Definition: tt.definition}, sd, result)
		got := 0
		for _, is := range result.Issues {
			if is.MessageID == string(issue.DiagExtensionInvalidContext) {
				got++
			}
		}
		if got != tt.want {
			t.Errorf("%s: %d context errors, want %d", tt.name, got, tt.want)
		}
	}
}

// A definition given to the context check may be getting its snapshot from its differential while it
// is read: the one a caller gives in Data, at a resource's root, and a resource's type's, for a
// datatype's value. Run with -race: the readers start late, with nothing that orders them after the
// generation but what they lock themselves.
func TestElementContextWhileTheSnapshotIsGenerated(t *testing.T) {
	reg := testfhir.Registry(t, "4.0.1")
	differential := func(typ, derivation, base string) (string, json.RawMessage) {
		url := ecOwn + "differential-" + typ
		return url, json.RawMessage(`{"resourceType":"StructureDefinition","url":"` + url + `","fhirVersion":"4.0.1",` +
			`"kind":"resource","abstract":false,"type":"` + typ + `","derivation":"` + derivation + `","baseDefinition":"` + ecBase + base + `",` +
			`"differential":{"element":[{"id":"` + typ + `","path":"` + typ + `"}]}}`)
	}
	atRootURL, atRoot := differential("Patient", "constraint", "Patient")
	customURL, custom := differential("EcCustom", "specialization", "DomainResource")
	if err := reg.LoadFromPackages([]*loader.Package{{Name: "test.ec", Version: "1.0.0", Resources: map[string]json.RawMessage{
		"element": ecExtensionDefinition("element", "Element"), atRootURL: atRoot, customURL: custom,
	}}}); err != nil {
		t.Fatal(err)
	}
	v := New(reg, terminology.NewRegistry(), primitive.New(reg))
	name := map[string]any{"extension": []any{map[string]any{"url": ecOwn + "element", "valueString": "v"}}}
	patient := map[string]any{"resourceType": "Patient", "name": []any{name},
		"extension": []any{map[string]any{"url": ecOwn + "element", "valueString": "v"}}}
	var at DatatypeAt
	for _, n := range reg.GetByURL(ecBase + "Patient").Tree().Root().Children {
		if n.Def.Path == "Patient.name" {
			at = DatatypeAt{Value: name, Node: n, TypeCode: "HumanName"}
		}
	}
	humanName := reg.GetByURL(ecBase + "HumanName")

	// whileGenerating reads sd while its snapshot is generated.
	whileGenerating := func(url string, read func(sd *registry.StructureDefinition, result *issue.Result)) {
		t.Helper()
		sd := reg.GetByURL(url)
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			if err := reg.EnsureSnapshot(context.Background(), sd); err != nil {
				t.Error(err)
			}
		}()
		result := issue.NewResult()
		go func() {
			defer wg.Done()
			time.Sleep(200 * time.Millisecond)
			read(sd, result)
		}()
		wg.Wait()
		if result.ErrorCount() != 0 {
			t.Errorf("%s: %+v", url, result.Issues)
		}
	}
	whileGenerating(atRootURL, func(sd *registry.StructureDefinition, result *issue.Result) {
		v.checkContexts(context.Background(), sd, patient, "Patient", place{}, result)
	})
	custom2 := map[string]any{"resourceType": "EcCustom", "name": []any{name}}
	whileGenerating(customURL, func(_ *registry.StructureDefinition, result *issue.Result) {
		v.ValidateDatatypeContexts(context.Background(), Data{Resource: custom2}, at, humanName, result)
	})
}
