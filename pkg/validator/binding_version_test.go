package validator

import (
	"context"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gofhir/validator/v2/pkg/terminology"
)

const (
	bvExtension = "http://example.org/StructureDefinition/bv-ext"
	bvObs       = "http://example.org/StructureDefinition/bv-obs"
	bvConcept   = "http://example.org/StructureDefinition/bv-concept"
	bvAllergy   = "http://example.org/StructureDefinition/bv-allergy"
	bvSlice     = "http://example.org/StructureDefinition/bv-slice"
)

// bvAuthority responde a perQueryVS con answer(versión) y a los demás value sets con base. Registra cada
// versión con que se preguntó por perQueryVS.
type bvAuthority struct {
	mu       sync.Mutex
	answer   func(version string) terminology.Resolution
	base     terminology.Resolution
	versions map[string]bool
}

func (a *bvAuthority) ResolveCodeInValueSet(_ context.Context, _, _, valueSetURL string, opts terminology.LookupOptions) (terminology.CodeResult, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if valueSetURL != perQueryVS {
		return terminology.CodeResult{Resolution: a.base}, nil
	}
	a.versions[opts.SystemVersion] = true
	return terminology.CodeResult{Resolution: a.answer(opts.SystemVersion)}, nil
}

func (a *bvAuthority) ResolveCodeInCodeSystem(context.Context, string, string, terminology.LookupOptions) (terminology.CodeResult, error) {
	return terminology.CodeResult{Resolution: terminology.Valid}, nil
}

func (a *bvAuthority) Supports(context.Context, string) bool { return true }

// bvProfile es un perfil por differential sobre el recurso base typ.
func bvProfile(url, name, typ, elements string) []byte {
	return []byte(`{"resourceType":"StructureDefinition","url":"` + url + `","name":"` + name + `","status":"active",
		"kind":"resource","abstract":false,"type":"` + typ + `","derivation":"constraint",
		"baseDefinition":"http://hl7.org/fhir/StructureDefinition/` + typ + `",
		"differential":{"element":[{"id":"` + typ + `","path":"` + typ + `"},` + elements + `]}}`)
}

func bvResources() [][]byte {
	required := `"binding":{"strength":"required","valueSet":"` + perQueryVS + `"}`
	memberOf := func(key string) string {
		return `"constraint":[{"key":"` + key + `","severity":"error","human":"m","expression":"memberOf('` + perQueryVS + `')"}]`
	}
	extension := `{"resourceType":"StructureDefinition","url":"` + bvExtension + `","name":"BvExt","status":"active",
		"kind":"complex-type","abstract":false,"type":"Extension","derivation":"constraint",
		"baseDefinition":"http://hl7.org/fhir/StructureDefinition/Extension",
		"context":[{"type":"element","expression":"Observation"}],
		"snapshot":{"element":[{"id":"Extension","path":"Extension","min":0,"max":"1"},
		{"id":"Extension.url","path":"Extension.url","min":1,"max":"1","type":[{"code":"uri"}],"fixedUri":"` + bvExtension + `"},
		{"id":"Extension.value[x]","path":"Extension.value[x]","min":1,"max":"1","type":[{"code":"Coding"}],` +
		required + `,` + memberOf("mv") + `}]}}`
	// Una versión 1 del sistema cargada aquí: con una Authority no desvía las demás a la evaluación local.
	codeSystem := `{"resourceType":"CodeSystem","url":"` + perQuerySystem + `","version":"1","status":"active",
		"content":"complete","concept":[{"code":"a"}]}`
	return [][]byte{
		[]byte(extension),
		[]byte(codeSystem),
		bvProfile(bvObs, "BvObs", "Observation",
			`{"id":"Observation.code","path":"Observation.code",`+required+`,`+memberOf("mc")+`}`),
		perQueryProfile(bvConcept, "BvConcept", "Patient.maritalStatus", "Patient.contact.relationship"),
		bvProfile(bvAllergy, "BvAllergy", "AllergyIntolerance",
			`{"id":"AllergyIntolerance.clinicalStatus","path":"AllergyIntolerance.clinicalStatus",`+required+`}`),
		bvProfile(bvSlice, "BvSlice", "Observation",
			`{"id":"Observation.category","path":"Observation.category",
				"slicing":{"discriminator":[{"type":"value","path":"$this"}],"rules":"open"}},
			{"id":"Observation.category:s","path":"Observation.category","sliceName":"s","max":"1",`+required+`}`),
	}
}

// Plan docs/plans/2026-12-26-binding-version-authority.md §10 (V2 y V5) y §11 (cambios declarados 1 y 4),
// gofhir/validator#249, en R4, R4B y R5.
//
// Ya pasan antes del cambio: en V2, la versión vacía; en V5, "value set not found" y "base
// binding, everything undecided"; en el slice, "unversioned".
func TestBindingCodingVersion(t *testing.T) {
	t.Parallel()
	for _, version := range []string{"4.0.1", "4.3.0", "5.0.0"} {
		t.Run(version, func(t *testing.T) {
			t.Parallel() // cada versión tiene su validador
			auth := &bvAuthority{}
			v, err := New(WithVersion(version), WithTerminologyAuthority(auth), WithConformanceResources(bvResources()))
			if err != nil {
				t.Fatal(err)
			}
			// check valida resource y compara los issues que keep deja pasar, sin importar el orden.
			check := func(t *testing.T, profile, resource string, keep func(severity, id, diag, path string) string, want ...string) {
				t.Helper()
				res, err := v.Validate(context.Background(), []byte(resource), ValidateWithProfile(profile))
				if err != nil {
					t.Fatal(err)
				}
				var got []string
				for _, is := range res.Issues {
					if s := keep(string(is.Severity), is.MessageID, is.Diagnostics, strings.Join(is.Expression, ",")); s != "" {
						got = append(got, s)
					}
				}
				slices.Sort(got)
				slices.Sort(want)
				if !slices.Equal(got, want) {
					t.Errorf("%s\ngot  %q\nwant %q", resource, got, want)
				}
			}
			bindings := func(severity, id, _, path string) string {
				if !strings.HasPrefix(id, "BINDING_") {
					return ""
				}
				return severity + " " + id + " @ " + path
			}
			// fresh vacía la caché y fija lo que responde la Authority.
			fresh := func(base terminology.Resolution, answer func(string) terminology.Resolution) {
				auth.base, auth.answer, auth.versions = base, answer, map[string]bool{}
				v.TerminologyRegistry().SetUnresolvedCacheTTL(time.Hour)
			}
			coding := func(codingVersion string) string {
				s := `{"system":"` + perQuerySystem + `","code":"a"`
				if codingVersion != "" {
					s += `,"version":"` + codingVersion + `"`
				}
				return s + `}`
			}

			// V2: el veredicto del binding sigue la versión y coincide con memberOf.
			for name, codingVersion := range map[string]string{
				"1": "1", "2": "2", "empty": "", "star": "*", "uri": "http://example.org/cs/version/3",
			} {
				t.Run("version "+name, func(t *testing.T) {
					fresh(terminology.Valid, func(got string) terminology.Resolution {
						if got == "2" {
							return terminology.Valid
						}
						return terminology.Invalid
					})
					var want []string
					if codingVersion != "2" {
						want = []string{
							"binding @ Observation.code", "binding @ Observation.extension[0].valueCoding",
							"constraint mc", "constraint mv",
						}
					}
					check(t, bvObs, `{"resourceType":"Observation","status":"final","code":{"coding":[`+coding(codingVersion)+
						`]},"extension":[{"url":"`+bvExtension+`","valueCoding":`+coding(codingVersion)+`}]}`,
						func(severity, id, diag, path string) string {
							switch {
							case severity != "error":
								return ""
							case strings.HasPrefix(id, "BINDING_"):
								return "binding @ " + path
							case id == "CONSTRAINT_FAILED":
								for _, key := range []string{"mc", "mv"} {
									if strings.HasPrefix(diag, "Constraint failed: "+key+":") {
										return "constraint " + key
									}
								}
							}
							return ""
						}, want...)
					if len(auth.versions) != 1 || !auth.versions[codingVersion] {
						t.Errorf("versions asked = %v, want only %q", auth.versions, codingVersion)
					}
				})
			}

			// V5: un elemento posterior con solo texto, según lo que la Authority responda sin versión.
			textAfter := `{"resourceType":"Patient","maritalStatus":{"coding":[` + coding("2") + `]},` +
				`"contact":[{"name":{"family":"x"},"relationship":[{"text":"x"}]}]}`
			undecidedVersion := func(unversioned terminology.Resolution) func(string) terminology.Resolution {
				return func(got string) terminology.Resolution {
					if got != "" {
						return terminology.Unresolved
					}
					return unversioned
				}
			}
			for name, unversioned := range map[string]terminology.Resolution{"valid": terminology.Valid, "invalid": terminology.Invalid} {
				t.Run("text only after unknown version, unversioned "+name, func(t *testing.T) {
					fresh(terminology.Valid, undecidedVersion(unversioned))
					check(t, bvConcept, textAfter, bindings,
						"information BINDING_UNRESOLVED @ Patient.maritalStatus",
						"error BINDING_REQUIRED_NO_CODE @ Patient.contact[0].relationship[0]")
				})
			}
			t.Run("value set not found", func(t *testing.T) {
				fresh(terminology.Valid, undecidedVersion(terminology.Unresolved))
				// El aviso de solo texto es del binding extensible del elemento base (walk.go).
				check(t, bvConcept, textAfter, bindings,
					"information BINDING_UNRESOLVED @ Patient.maritalStatus",
					"warning BINDING_VALUESET_NOT_FOUND @ Patient.contact[0].relationship[0]",
					"warning BINDING_TEXT_ONLY_WARNING @ Patient.contact[0].relationship[0]")
			})

			allergy := `{"resourceType":"AllergyIntolerance","patient":{"display":"x"},"clinicalStatus":{"coding":[` + coding("2") + `]}}`
			t.Run("base binding, everything undecided", func(t *testing.T) {
				fresh(terminology.Invalid, undecidedVersion(terminology.Unresolved))
				check(t, bvAllergy, allergy, bindings,
					"information BINDING_UNRESOLVED @ AllergyIntolerance.clinicalStatus",
					"error BINDING_REQUIRED_NO_CODING @ AllergyIntolerance.clinicalStatus")
			})
			// §11.1: válido en su versión, no se comprueba contra el base, aunque sin versión quede sin decidir.
			t.Run("valid in its version", func(t *testing.T) {
				fresh(terminology.Invalid, func(got string) terminology.Resolution {
					if got == "2" {
						return terminology.Valid
					}
					return terminology.Unresolved
				})
				check(t, bvAllergy, allergy, bindings)
			})

			// §11.4: un slice discriminado por value set queda sin decidir cuando la versión no se decide.
			slicing := func(severity, id, _, path string) string {
				if !strings.HasPrefix(id, "SLICING_") {
					return ""
				}
				return severity + " " + id + " @ " + path
			}
			categories := func(codingVersion string) string {
				category := `{"coding":[` + coding(codingVersion) + `]}`
				return `{"resourceType":"Observation","status":"final","code":{"text":"x"},"category":[` + category + `,` + category + `]}`
			}
			t.Run("slice, unversioned", func(t *testing.T) {
				fresh(terminology.Valid, undecidedVersion(terminology.Valid))
				check(t, bvSlice, categories(""), slicing, "error SLICING_CARDINALITY_MAX @ Observation.category:s")
			})
			t.Run("slice, unknown version", func(t *testing.T) {
				fresh(terminology.Valid, undecidedVersion(terminology.Valid))
				check(t, bvSlice, categories("2"), slicing,
					"information SLICING_MEMBERSHIP_UNKNOWN @ Observation.category[0]",
					"information SLICING_MEMBERSHIP_UNKNOWN @ Observation.category[1]")
			})
		})
	}
}
