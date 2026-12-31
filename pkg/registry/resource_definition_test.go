package registry

import (
	"slices"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/loader"
)

// D1 y D8 (plan 2026-12-30-resource-type-lookup) sobre todos los tipos de cada versión: son de recurso los de
// kind resource que no son abstractos, y no lo es ningún otro nombre ni el de un perfil. Los abstractos de cada
// versión son los del plan.
func TestResourceDefinitionOfEveryType(t *testing.T) {
	abstracts := []string{"DomainResource", "Resource"}
	for version, abstract := range map[string][]string{
		"4.0.1": abstracts,
		"4.3.0": abstracts,
		"5.0.0": {"CanonicalResource", "DomainResource", "MetadataResource", "Resource"},
	} {
		t.Run(version, func(t *testing.T) {
			packages, err := loader.NewLoader("").LoadVersion(version)
			if err != nil {
				t.Fatal(err)
			}
			reg := New()
			if err := reg.LoadFromPackages(packages); err != nil {
				t.Fatal(err)
			}
			var recognized int
			var rejected []string
			for _, name := range reg.AllTypes() {
				sd := reg.GetByType(name)
				want := ResourceOK
				switch {
				case sd.Kind != KindResource:
					want = ResourceUnknown
				case sd.Abstract:
					want = ResourceAbstract
					rejected = append(rejected, name)
				default:
					recognized++
				}
				checkResourceName(t, reg, name, want, sd)
			}
			slices.Sort(rejected)
			if !slices.Equal(rejected, abstract) || recognized < 100 {
				t.Errorf("abstract resources %v, want %v; %d concrete", rejected, abstract, recognized)
			}
			var profiles int
			for _, sd := range reg.all {
				name := sd.URL[strings.LastIndex(sd.URL, "/")+1:]
				if sd.Derivation == DerivationConstraint && reg.GetByType(name) == nil {
					profiles++
					checkResourceName(t, reg, name, ResourceUnknown, nil)
				}
			}
			if profiles == 0 {
				t.Error("no profile name checked")
			}
			checkResourceName(t, reg, "", ResourceUnknown, nil)
		})
	}
}

// checkResourceName comprueba las dos búsquedas de name y el predicado; sd es la definición de un nombre aceptado.
func checkResourceName(t *testing.T, reg *Registry, name string, want ResourceRejection, sd *StructureDefinition) {
	t.Helper()
	if want != ResourceOK {
		sd = nil
	}
	got, why := reg.ResourceDefinition(name)
	root, _, rootWhy := reg.RootResourceDefinition(name)
	if got != sd || root != sd || why != want || rootWhy != want {
		t.Errorf("%q: by name %v, at the root %v, want %v", name, why, rootWhy, want)
	}
	if reg.IsResource(map[string]any{"resourceType": name}) != (want == ResourceOK) {
		t.Errorf("%q: IsResource", name)
	}
}
