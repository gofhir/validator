package validator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
)

// Un perfil de otro tipo que el recurso no se le aplica: se informa, y el recurso se valida contra lo demás que le
// corresponde, o contra su tipo (#255; plan 2026-12-28-profiles-of-another-type, §2 y §3). Los esperados salen de
// StructureDefinition.type («a constraint on the stated type»), de la referencia de errores (PROFILE_WRONG_TYPE) y de
// que un perfil ajeno no agrega ni quita ningún otro issue.

const (
	ptBase    = "http://example.org/StructureDefinition/pt-"
	ptPatient = ptBase + "patient" // de Patient, exige identifier
	ptObs     = ptBase + "obs"     // de Observation, exige subject
	ptDomain  = ptBase + "domain"  // de DomainResource, exige text
	ptName    = ptBase + "name"    // de HumanName, exige family
	ptBundle  = ptBase + "bundle"  // de Bundle, con un slice de entry por ptObs, obligatorio
	ptRefs    = ptBase + "refs"    // de Observation: hasMember apunta a un ptObs
	ptNotes   = ptBase + "notes"   // de Patient, con un elemento que su base no tiene
	ptOrphan  = ptBase + "orphan"  // de Patient, sin snapshot posible

	ptBad     = `{"resourceType":"Observation"META}`                                        // faltan status y code
	ptGood    = `{"resourceType":"Observation"META,"status":"final","code":{"text":"glu"}}` // cumple su tipo
	ptSubject = `{"resourceType":"Observation"META,"status":"final","code":{"text":"glu"},"subject":{"display":"a"}}`
)

var (
	ptMu         sync.Mutex
	ptValidators = map[string]*Validator{}
)

func ptDefinitions(t *testing.T, version string) Option {
	t.Helper()
	one := map[string]any{"min": 1}
	name := reqDiff(version, ptName, "1", "HumanName", cdCore+"HumanName", reqElement("HumanName.family", one))
	name["kind"] = "complex-type"
	entries := reqDiff(version, ptBundle, "1", "Bundle", cdCore+"Bundle",
		reqElement("Bundle.entry", map[string]any{"slicing": map[string]any{
			"discriminator": []any{map[string]any{"type": "profile", "path": "resource"}}, "rules": "open"}}),
		map[string]any{"id": "Bundle.entry:obs", "path": "Bundle.entry", "sliceName": "obs", "min": 1},
		map[string]any{"id": "Bundle.entry:obs.resource", "path": "Bundle.entry.resource", "min": 1,
			"type": []any{map[string]any{"code": "Observation", "profile": []any{ptObs}}}})
	return WithConformancePackage("pt.profiles", "1.0.0", reqJSON(t,
		reqDiff(version, ptPatient, "1", "Patient", cdCore+"Patient", reqElement("Patient.identifier", one)),
		reqDiff(version, ptObs, "1", "Observation", cdCore+"Observation", reqElement("Observation.subject", one)),
		reqDiff(version, ptDomain, "1", "DomainResource", cdCore+"DomainResource", reqElement("DomainResource.text", one)),
		name, entries,
		reqDiff(version, ptRefs, "1", "Observation", cdCore+"Observation", reqElement("Observation.hasMember", map[string]any{
			"type": []any{map[string]any{"code": "Reference", "targetProfile": []any{ptObs}}}})),
		reqDiff(version, ptNotes, "1", "Patient", cdCore+"Patient", reqElement("Patient.nothing", one)),
		reqDiff(version, ptOrphan, "1", "Patient", ptBase+"absent", reqElement("Patient.identifier", one)),
	))
}

func ptNew(t *testing.T, version string, opts ...Option) *Validator {
	t.Helper()
	v, err := New(slices.Concat([]Option{WithVersion(version), ptDefinitions(t, version)}, opts)...)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func ptValidator(t *testing.T, version string) *Validator {
	t.Helper()
	ptMu.Lock()
	defer ptMu.Unlock()
	if ptValidators[version] == nil {
		ptValidators[version] = ptNew(t, version)
	}
	return ptValidators[version]
}

// ptDeclare escribe en resource, donde dice META, un meta.profile con profiles; sin ninguno, no escribe meta.
func ptDeclare(resource string, profiles ...string) string {
	meta := ""
	if len(profiles) > 0 {
		list, _ := json.Marshal(profiles) //nolint:errchkjson // textos
		meta = `,"meta":{"profile":` + string(list) + `}`
	}
	return strings.Replace(resource, "META", meta, 1)
}

// ptDescribe son los issues de una validación, ordenados.
func ptDescribe(issues []issue.Issue) []string {
	out := make([]string, 0, len(issues))
	for i := range issues {
		is := &issues[i]
		out = append(out, fmt.Sprintf("%s %s %s @%s: %s", is.Severity, is.Code, is.MessageID, strings.Join(is.Expression, ","), is.Diagnostics))
	}
	slices.Sort(out)
	return out
}

// ptWrong es el issue de un perfil de tipo typ informado en at para un recurso de tipo rt.
func ptWrong(at, rt, typ, profile string) string {
	return fmt.Sprintf("error invalid PROFILE_WRONG_TYPE @%s: Resource type '%s' does not match profile type '%s' (profile '%s')", at, rt, typ, profile)
}

func ptIssues(t *testing.T, v *Validator, resource string, opts ...ValidateOption) []string {
	t.Helper()
	result, err := v.Validate(context.Background(), []byte(resource), opts...)
	if err != nil {
		t.Fatal(err)
	}
	return ptDescribe(result.Issues)
}

// ptCompare comprueba que got sea base más extra, exactamente.
func ptCompare(t *testing.T, got, base []string, extra ...string) {
	t.Helper()
	want := slices.Concat(base, extra)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("got\n  %s\nwant\n  %s", strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
}

// Los issues de referencia no son vacíos: a ptBad le faltan status y code, y ptGood no tiene errores.
func TestProfileTypeBaselines(t *testing.T) {
	for _, version := range reqVersions {
		v := ptValidator(t, version)
		for resource, want := range map[string]int{ptBad: 2, ptGood: 0, ptSubject: 0} {
			result, err := v.Validate(context.Background(), []byte(ptDeclare(resource)))
			if err != nil {
				t.Fatal(err)
			}
			if result.ErrorCount() != want {
				t.Errorf("%s: %d errors, want %d:%s", version, result.ErrorCount(), want, strictDescribe(result.Issues))
			}
		}
	}
}

var ptForeign = []struct{ name, profile, typ string }{
	{"profile of another resource", ptPatient, "Patient"},
	{"pinned", ptPatient + "|1", "Patient"},
	{"another resource", cdCore + "Patient", "Patient"},
	{"profile of an ancestor", ptDomain, "DomainResource"},
	{"datatype", ptName, "HumanName"},
	{"elements its base lacks", ptNotes, "Patient"},
}

func TestRequestedProfileOfAnotherType(t *testing.T) {
	forms := []struct {
		name string
		ask  func(version, profile string) (*Validator, []ValidateOption)
	}{
		{"WithProfile", func(version, p string) (*Validator, []ValidateOption) { return ptNew(t, version, WithProfile(p)), nil }},
		{"ValidateWithProfile", func(version, p string) (*Validator, []ValidateOption) {
			return ptValidator(t, version), []ValidateOption{ValidateWithProfile(p)}
		}},
		{"ValidateWithCanonicalProfile", func(version, p string) (*Validator, []ValidateOption) {
			return ptValidator(t, version), []ValidateOption{ValidateWithCanonicalProfile(p)}
		}},
	}
	for _, version := range reqVersions {
		for _, form := range forms {
			for _, c := range ptForeign {
				t.Run(version+"/"+form.name+"/"+c.name, func(t *testing.T) {
					v, opts := form.ask(version, c.profile)
					for _, resource := range []string{ptBad, ptGood} {
						base := ptIssues(t, ptValidator(t, version), ptDeclare(resource))
						ptCompare(t, ptIssues(t, v, ptDeclare(resource), opts...), base, ptWrong("Observation", "Observation", c.typ, c.profile))
					}
				})
			}
		}
	}
}

func TestDeclaredProfileOfAnotherType(t *testing.T) {
	for _, version := range reqVersions {
		v := ptValidator(t, version)
		for _, c := range ptForeign {
			t.Run(version+"/"+c.name, func(t *testing.T) {
				for _, resource := range []string{ptBad, ptGood} {
					base := ptIssues(t, v, ptDeclare(resource))
					ptCompare(t, ptIssues(t, v, ptDeclare(resource, c.profile)), base,
						ptWrong("Observation.meta.profile[0]", "Observation", c.typ, c.profile))
				}
			})
		}
		// Los elementos de Patient que Practitioner también tiene no lo hacen un Practitioner.
		t.Run(version+"/only shared elements", func(t *testing.T) {
			const patient = `{"resourceType":"Patient"META,"active":true}`
			ptCompare(t, ptIssues(t, v, ptDeclare(patient, cdCore+"Practitioner")), ptIssues(t, v, ptDeclare(patient)),
				ptWrong("Patient.meta.profile[0]", "Patient", "Practitioner", cdCore+"Practitioner"))
		})
	}
}

// El recurso sí es de los tipos de los que deriva, y la definición del suyo incluye sus reglas.
func TestBaseDefinitionOfAnAncestor(t *testing.T) {
	for _, version := range reqVersions {
		v := ptValidator(t, version)
		for _, ancestor := range []string{"DomainResource", "Resource"} {
			t.Run(version+"/"+ancestor, func(t *testing.T) {
				url := cdCore + ancestor
				for _, resource := range []string{ptBad, ptGood} {
					base := ptIssues(t, v, ptDeclare(resource))
					ptCompare(t, ptIssues(t, v, ptDeclare(resource), ValidateWithProfile(url)), base)
					ptCompare(t, ptIssues(t, v, ptDeclare(resource, url)), base)
				}
				inBundle := func(profiles ...string) string {
					return `{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"http://example.org/Observation/1","resource":` +
						ptDeclare(ptGood, profiles...) + `}]}`
				}
				ptCompare(t, ptIssues(t, v, inBundle(url)), ptIssues(t, v, inBundle()))
				// Bundle no es un DomainResource (bundle.html): deriva de Resource.
				if ancestor == "DomainResource" {
					const bundle = `{"resourceType":"Bundle"META,"type":"collection"}`
					ptCompare(t, ptIssues(t, v, ptDeclare(bundle, url)), ptIssues(t, v, ptDeclare(bundle)),
						ptWrong("Bundle.meta.profile[0]", "Bundle", ancestor, url))
				}
			})
		}
	}
}

// Con un perfil del tipo y otro ajeno, el del tipo se aplica, en cualquier orden y venga de donde venga.
func TestProfileOfAnotherTypeWithOneOfTheType(t *testing.T) {
	for _, version := range reqVersions {
		t.Run(version, func(t *testing.T) {
			v := ptValidator(t, version)
			own := ptIssues(t, v, ptDeclare(ptGood, ptObs))
			if !slices.ContainsFunc(own, func(s string) bool { return strings.Contains(s, "CARDINALITY_MIN @Observation.subject") }) {
				t.Fatalf("the profile of the type is not applied: %v", own)
			}
			declared := func(i int, p string) string {
				return ptWrong(fmt.Sprintf("Observation.meta.profile[%d]", i), "Observation", "Patient", p)
			}
			requested := ptWrong("Observation", "Observation", "Patient", ptPatient)
			ask := ValidateWithProfile(ptPatient)

			ptCompare(t, ptIssues(t, v, ptDeclare(ptGood, ptPatient, ptObs)), own, declared(0, ptPatient))
			ptCompare(t, ptIssues(t, v, ptDeclare(ptGood, ptObs, ptPatient)), own, declared(1, ptPatient))
			// Cada declaración se informa en su entrada, también repetida o con su versión.
			ptCompare(t, ptIssues(t, v, ptDeclare(ptGood, ptPatient, ptObs, ptPatient+"|1", ptPatient)), own,
				declared(0, ptPatient), declared(2, ptPatient+"|1"), declared(3, ptPatient))
			ptCompare(t, ptIssues(t, v, ptDeclare(ptGood, ptObs), ask), own, requested)
			// Pedido dos veces, un informe; pedido y declarado, uno en cada lugar.
			ptCompare(t, ptIssues(t, v, ptDeclare(ptGood, ptObs), slices.Repeat([]ValidateOption{ask}, 2)...), own, requested)
			ptCompare(t, ptIssues(t, v, ptDeclare(ptGood, ptObs, ptPatient), ask), own, requested, declared(1, ptPatient))
			// Dos ajenos distintos.
			ptCompare(t, ptIssues(t, v, ptDeclare(ptGood, ptObs), ask, ValidateWithProfile(ptName)), own, requested,
				ptWrong("Observation", "Observation", "HumanName", ptName))
		})
	}
}

// Los recursos que otro contiene siguen la misma regla, con un solo informe.
func TestNestedProfileOfAnotherType(t *testing.T) {
	for _, version := range reqVersions {
		v := ptValidator(t, version)
		for _, c := range []struct{ name, outer, at string }{
			{"contained", `{"resourceType":"Observation","status":"final","code":{"text":"x"},"hasMember":[{"reference":"#c"}],` +
				`"contained":[INNER]}`, "Observation.contained[0]"},
			{"entry", `{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"http://example.org/Observation/c","resource":INNER}]}`,
				"Bundle.entry[0].resource"},
			{"parameter", `{"resourceType":"Parameters","parameter":[{"name":"p","resource":INNER}]}`, "Parameters.parameter[0].resource"},
		} {
			for _, f := range ptForeign {
				t.Run(version+"/"+c.name+"/"+f.name, func(t *testing.T) {
					for _, resource := range []string{ptBad, ptGood} {
						inner := func(profiles ...string) string {
							return strings.Replace(c.outer, "INNER",
								strings.Replace(ptDeclare(resource, profiles...), `"Observation"`, `"Observation","id":"c"`, 1), 1)
						}
						ptCompare(t, ptIssues(t, v, inner(f.profile)), ptIssues(t, v, inner()),
							ptWrong(c.at+".meta.profile[0]", "Observation", f.typ, f.profile))
					}
				})
			}
		}
		// Cada declaración en su entrada, junto a una del tipo, que se aplica; una ajena no necesita snapshot.
		t.Run(version+"/several", func(t *testing.T) {
			in := func(profiles ...string) []string {
				return ptIssues(t, v, `{"resourceType":"Parameters","parameter":[{"name":"p","resource":`+ptDeclare(ptGood, profiles...)+`}]}`)
			}
			wrong := func(i int, p string) string {
				return ptWrong(fmt.Sprintf("Parameters.parameter[0].resource.meta.profile[%d]", i), "Observation", "Patient", p)
			}
			ptCompare(t, in(ptPatient, ptObs, ptPatient, ptPatient+"|1", ptOrphan), in(ptObs),
				wrong(0, ptPatient), wrong(2, ptPatient), wrong(3, ptPatient+"|1"), wrong(4, ptOrphan))
		})
		// Un Bundle con un perfil de Patient, aunque su primera entrada lo sea: se validan él y todas sus entradas.
		t.Run(version+"/bundle", func(t *testing.T) {
			const bundle = `{"resourceType":"Bundle"META,"type":"collection","entry":[` +
				`{"fullUrl":"http://example.org/Patient/p","resource":{"resourceType":"Patient","id":"p","active":true}},` +
				`{"fullUrl":"http://example.org/Observation/o","resource":{"resourceType":"Observation","id":"o"}}]}`
			base := ptIssues(t, v, ptDeclare(bundle))
			if !slices.ContainsFunc(base, func(s string) bool { return strings.Contains(s, "@Bundle.entry[1].resource.status") }) {
				t.Fatalf("the second entry is not validated: %v", base)
			}
			ptCompare(t, ptIssues(t, v, ptDeclare(bundle, ptPatient)), base, ptWrong("Bundle.meta.profile[0]", "Bundle", "Patient", ptPatient))
			ptCompare(t, ptIssues(t, v, ptDeclare(bundle), ValidateWithProfile(ptPatient)), base, ptWrong("Bundle", "Bundle", "Patient", ptPatient))
		})
	}
}

// La declaración ajena de un candidato no decide el slice ni el destino de una referencia; la de un recurso que
// contiene, sí: es un error de lo que contiene, como cualquier otro.
func TestProfileOfAnotherTypeInACandidate(t *testing.T) {
	contained := func(profiles ...string) string {
		return `{"resourceType":"Observation","id":"o","status":"final","code":{"text":"x"},"subject":{"reference":"#p"},` +
			`"contained":[` + ptDeclare(`{"resourceType":"Patient","id":"p"META,"active":true}`, profiles...) + `]}`
	}
	own := func(profiles ...string) string {
		return strings.Replace(ptDeclare(ptSubject, profiles...), `"Observation"`, `"Observation","id":"o"`, 1)
	}
	for _, version := range reqVersions {
		v := ptValidator(t, version)
		for _, c := range []struct{ name, outer, at string }{
			{"slice", `{"resourceType":"Bundle","meta":{"profile":["` + ptBundle + `"]},"type":"collection",` +
				`"entry":[{"fullUrl":"http://example.org/Observation/o","resource":INNER}]}`, "Bundle.entry[0].resource"},
			{"reference", `{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"http://example.org/Observation/o","resource":INNER},` +
				`{"fullUrl":"http://example.org/Observation/r","resource":{"resourceType":"Observation","id":"r","meta":{"profile":["` + ptRefs + `"]},` +
				`"status":"final","code":{"text":"x"},"hasMember":[{"reference":"http://example.org/Observation/o"}]}}]}`, "Bundle.entry[0].resource"},
		} {
			t.Run(version+"/"+c.name, func(t *testing.T) {
				in := func(inner string) []string { return ptIssues(t, v, strings.Replace(c.outer, "INNER", inner, 1)) }
				base := in(own())
				if slices.ContainsFunc(base, func(s string) bool { return strings.HasPrefix(s, "error") }) {
					t.Fatalf("the candidate does not match: %v", base)
				}
				ptCompare(t, in(own(ptPatient)), base, ptWrong(c.at+".meta.profile[0]", "Observation", "Patient", ptPatient))

				wrong := ptWrong(c.at+".contained[0].meta.profile[0]", "Patient", "Observation", ptObs)
				got := in(contained(ptObs))
				n := 0
				for _, s := range got {
					if s == wrong {
						n++
					}
				}
				unmatched := slices.ContainsFunc(got, func(s string) bool { return strings.HasPrefix(s, "error") && s != wrong })
				if n != 1 || !unmatched {
					t.Errorf("want one %q and the candidate unmatched, got\n  %s", wrong, strings.Join(got, "\n  "))
				}
			})
		}
	}
}

// Lo que no depende del contenido no cambia: un perfil que no se puede usar es un error antes que este, y en DELETE no
// se valida el contenido.
func TestProfileOfAnotherTypePrecedence(t *testing.T) {
	for _, version := range reqVersions {
		t.Run(version, func(t *testing.T) {
			v := ptValidator(t, version)
			for _, unusable := range []string{ptBase + "missing", ptOrphan} {
				result, err := v.Validate(context.Background(), []byte(ptDeclare(ptGood)), ValidateWithProfile(ptPatient), ValidateWithProfile(unusable))
				if !errors.Is(err, ErrRequestedProfile) || result != nil || strings.Contains(err.Error(), ptPatient) {
					t.Errorf("%s: result %v, error %v", unusable, result, err)
				}
			}
			if err := v.CheckProfiles(context.Background(), ValidateWithProfile(ptPatient)); err != nil {
				t.Errorf("CheckProfiles knows no resource: %v", err)
			}
			const id = `{"resourceType":"Observation","id":"x"}`
			ptCompare(t, ptIssues(t, v, id, ValidateWithProfile(ptPatient), ValidateWithMode(ValidateModeDelete)),
				ptIssues(t, v, id, ValidateWithMode(ValidateModeDelete)))
			// Uno declarado de otro tipo no se aplica: da igual que no tenga snapshot posible.
			ptCompare(t, ptIssues(t, v, ptDeclare(ptGood, ptOrphan)), ptIssues(t, v, ptDeclare(ptGood)),
				ptWrong("Observation.meta.profile[0]", "Observation", "Patient", ptOrphan))
		})
	}
}

// Las estadísticas cuentan solo los perfiles contra los que se valida.
func TestStatsWithProfileOfAnotherType(t *testing.T) {
	for _, version := range reqVersions {
		for _, c := range []struct {
			name, resource, url string
			custom              bool
		}{
			{"only foreign", ptDeclare(ptGood, ptPatient), cdCore + "Observation", false},
			{"foreign first", ptDeclare(ptGood, ptPatient, ptObs), ptObs, true},
			{"ancestor", ptDeclare(ptGood, cdCore+"DomainResource"), cdCore + "Observation", false},
		} {
			t.Run(version+"/"+c.name, func(t *testing.T) {
				result, err := ptValidator(t, version).Validate(context.Background(), []byte(c.resource))
				if err != nil {
					t.Fatal(err)
				}
				if result.Stats.ProfileURL != c.url || result.Stats.IsCustomProfile != c.custom {
					t.Errorf("stats: %s, custom %t; want %s, %t", result.Stats.ProfileURL, result.Stats.IsCustomProfile, c.url, c.custom)
				}
			})
		}
	}
}

// ptFlaky es un resolvedor que no encuentra el perfil la primera vez que se lo piden, y después sí.
type ptFlaky struct {
	mu    sync.Mutex
	asked int
	data  []byte
}

func (r *ptFlaky) ResolveProfile(context.Context, string, string) ([]byte, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.asked++
	if r.asked == 1 {
		return nil, nil
	}
	return r.data, nil
}

// Un perfil declarado dos veces que el resolvedor externo encuentra solo la segunda: cada informe va en su entrada.
func TestProfileOfAnotherTypeFoundLater(t *testing.T) {
	const late = ptBase + "late"
	for _, version := range crVersions {
		t.Run(version, func(t *testing.T) {
			data := reqJSON(t, reqDiff(version, late, "1", "Patient", cdCore+"Patient"))[0]
			v := ptNew(t, version, WithProfileResolver(&ptFlaky{data: data}))
			var got []string
			result, err := v.Validate(context.Background(), []byte(ptDeclare(ptGood, late, late)))
			if err != nil {
				t.Fatal(err)
			}
			for i := range result.Issues {
				if is := &result.Issues[i]; strings.HasPrefix(is.MessageID, "PROFILE_") {
					got = append(got, is.MessageID+" @"+strings.Join(is.Expression, ","))
				}
			}
			want := []string{"PROFILE_NOT_FOUND @Observation.meta.profile[0]", "PROFILE_WRONG_TYPE @Observation.meta.profile[1]"}
			if !slices.Equal(got, want) {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
}

// Otra versión de la definición de un ancestro no es aquella de la que el tipo deriva: sus reglas no están en las del
// tipo, y aceptarla en silencio las daría por comprobadas.
func TestAnotherVersionOfAnAncestor(t *testing.T) {
	const domain = cdCore + "DomainResource"
	for _, version := range crVersions {
		old := cdCoreDefinition(version, "DomainResource")
		old["version"] = "0.1"
		v := ptNew(t, version, WithConformancePackage("pt.old", "0.1", reqJSON(t, old)))
		own := ptIssues(t, v, ptDeclare(ptBad))
		if len(own) == 0 {
			t.Fatal("the resource has no issues of its own")
		}
		t.Run(version+"/requested", func(t *testing.T) {
			ptCompare(t, ptIssues(t, v, ptDeclare(ptBad), ValidateWithProfile(domain+"|0.1")), own,
				ptWrong("Observation", "Observation", "DomainResource", domain+"|0.1"))
			for _, same := range []string{domain, domain + "|" + version} {
				ptCompare(t, ptIssues(t, v, ptDeclare(ptBad), ValidateWithProfile(same)), own)
			}
		})
		t.Run(version+"/declared", func(t *testing.T) {
			ptCompare(t, ptIssues(t, v, ptDeclare(ptBad, domain, domain+"|0.1", domain+"|"+version)), own,
				ptWrong("Observation.meta.profile[1]", "Observation", "DomainResource", domain+"|0.1"))
		})
		t.Run(version+"/nested", func(t *testing.T) {
			in := func(profiles ...string) []string {
				return ptIssues(t, v, `{"resourceType":"Parameters","parameter":[{"name":"p","resource":`+ptDeclare(ptBad, profiles...)+`}]}`)
			}
			// Con meta en los dos: un recurso que solo tiene resourceType no cuenta como presente en inv-1 de Parameters.
			ptCompare(t, in(domain, domain+"|0.1"), in(cdCore+"Observation"),
				ptWrong("Parameters.parameter[0].resource.meta.profile[1]", "Observation", "DomainResource", domain+"|0.1"))
		})
	}
}
