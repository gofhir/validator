package fixedpattern

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/internal/testfhir"
	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/loader"
)

// Plan docs/plans/2026-12-18-unknown-key-resolver.md (v4 = §6.1), paso 5: pruebas en rojo antes del código.
//
// La clave JSON `value[x]` no es el nombre de un elemento: formats.html#choice dice que en JSON el nombre lleva el
// tipo (`valueString`), y ElementDefinition.path separa los segmentos con un punto, así que una clave con punto
// (`component.value[x]`) tampoco lo es. HL7 7.0.8 las informa como `Unrecognized property`
// (docs/plans/evidence/2026-12-18-unknown-key-resolver/probes/summary-hl7.txt) y no las compara con ningún valor
// fijo. Hoy resolveElementDef las halla por coincidencia exacta con la ruta del choice y compara su valor con el
// fijo; el guard compartido de §6.1 lo impide. Tampoco con la sombra `_` delante.
func TestValidateUnknownKeyNotCompared(t *testing.T) {
	const obs = `{"resourceType":"Observation","status":"final","code":{"text":"x"},`
	for _, tc := range []struct {
		name, profile, members string
	}{
		{"value[x] at the fixed choice", fixedRestricted, `"value[x]":"bad"`},
		{"value[x] at component", fixedComponent, `"component":[{"code":{"text":"c"},"value[x]":"bad"}]`},
		{"dotted path to the fixed choice", fixedComponent, `"component.value[x]":"bad"`},
		{"shadow of value[x]", fixedRestricted, `"_value[x]":{"id":"bad"}`},
	} {
		for _, version := range []string{"4.0.1", "4.3.0", "5.0.0"} {
			t.Run(version+"/"+tc.name, func(t *testing.T) {
				reg := testfhir.Registry(t, version)
				pkg, err := loader.NewLoader("").LoadFromResources([][]byte{[]byte(tc.profile)})
				if err != nil {
					t.Fatal(err)
				}
				if err := reg.LoadFromPackages([]*loader.Package{pkg}); err != nil {
					t.Fatal(err)
				}
				var head struct {
					URL string `json:"url"`
				}
				if err := json.Unmarshal([]byte(tc.profile), &head); err != nil {
					t.Fatal(err)
				}
				sd := reg.GetByURL(head.URL)
				if err := reg.EnsureSnapshot(context.Background(), sd); err != nil {
					t.Fatal(err)
				}
				result := issue.NewResult()
				New(reg).Validate([]byte(obs+tc.members+`}`), sd, result)
				got := make([]string, 0, len(result.Issues))
				for _, is := range result.Issues {
					got = append(got, strings.Join(is.Expression, ","))
				}
				if len(got) != 0 {
					t.Errorf("fixed/pattern issues at %v, want none (the key is not an element)", got)
				}
			})
		}
	}
}
