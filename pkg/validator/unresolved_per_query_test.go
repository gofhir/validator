package validator

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gofhir/validator/v2/pkg/terminology"
)

const (
	perQuerySystem  = "http://example.org/CodeSystem/u247"
	perQueryVS      = "http://example.org/ValueSet/u247"
	perQueryConcept = "http://example.org/StructureDefinition/u247-concept"
	perQueryCode    = "http://example.org/StructureDefinition/u247-code"
)

// perQueryAuthority decide por code: en el value set del perfil, "und" (o todo, con missing)
// queda sin decidir y "bad" es inválido; el de administrative-gender rechaza "und". El resto
// es válido.
type perQueryAuthority struct{ missing bool }

func (a *perQueryAuthority) ResolveCodeInValueSet(_ context.Context, _, code, valueSetURL string, _ terminology.LookupOptions) (terminology.CodeResult, error) {
	res := terminology.Valid
	switch {
	case valueSetURL == perQueryVS && (a.missing || code == "und"):
		res = terminology.Unresolved
	case valueSetURL == perQueryVS && code == "bad",
		strings.HasPrefix(valueSetURL, "http://hl7.org/fhir/ValueSet/administrative-gender") && code == "und":
		res = terminology.Invalid
	}
	return terminology.CodeResult{Resolution: res}, nil
}

func (a *perQueryAuthority) ResolveCodeInCodeSystem(context.Context, string, string, terminology.LookupOptions) (terminology.CodeResult, error) {
	return terminology.CodeResult{Resolution: terminology.Valid}, nil
}

func (a *perQueryAuthority) Supports(context.Context, string) bool { return true }

// perQueryProfile es un perfil de Patient que liga dos elementos, required, a perQueryVS.
func perQueryProfile(url, name, first, second string) []byte {
	element := func(path string) string {
		return `{"id":"` + path + `","path":"` + path + `","binding":{"strength":"required","valueSet":"` + perQueryVS + `"}}`
	}
	return []byte(`{"resourceType":"StructureDefinition","url":"` + url + `","name":"` + name + `","status":"active",
		"kind":"resource","abstract":false,"type":"Patient","derivation":"constraint",
		"baseDefinition":"http://hl7.org/fhir/StructureDefinition/Patient",
		"differential":{"element":[{"id":"Patient","path":"Patient"},` + element(first) + `,` + element(second) + `]}}`)
}

// Un code sin decidir no quita el error de otro elemento, ni el del binding base.
func TestUnresolvedCodeDoesNotHideAnotherVerdict(t *testing.T) {
	concept := func(code string) string {
		return `{"coding":[{"system":"` + perQuerySystem + `","code":"` + code + `"}]}`
	}
	concepts := func(marital, contact string) string {
		return `{"resourceType":"Patient","maritalStatus":` + concept(marital) +
			`,"contact":[{"name":{"family":"x"},"relationship":[` + concept(contact) + `]}]}`
	}
	codes := func(gender, contact string) string {
		return `{"resourceType":"Patient","gender":"` + gender + `","contact":[{"name":{"family":"x"},"gender":"` + contact + `"}]}`
	}
	for _, version := range []string{"4.0.1", "4.3.0", "5.0.0"} {
		t.Run(version, func(t *testing.T) {
			auth := &perQueryAuthority{}
			v, err := New(WithVersion(version), WithTerminologyAuthority(auth), WithConformanceResources([][]byte{
				perQueryProfile(perQueryConcept, "U247Concept", "Patient.maritalStatus", "Patient.contact.relationship"),
				perQueryProfile(perQueryCode, "U247Code", "Patient.gender", "Patient.contact.gender"),
			}))
			if err != nil {
				t.Fatal(err)
			}
			check := func(t *testing.T, profile, resource string, want ...string) {
				t.Helper()
				res, err := v.Validate(context.Background(), []byte(resource), ValidateWithProfile(profile))
				if err != nil {
					t.Fatal(err)
				}
				var got []string
				for _, is := range res.Issues {
					if strings.HasPrefix(is.MessageID, "BINDING_") {
						got = append(got, string(is.Severity)+" "+is.MessageID+" @ "+strings.Join(is.Expression, ","))
					}
				}
				slices.Sort(got)
				slices.Sort(want)
				if !slices.Equal(got, want) {
					t.Errorf("%s\ngot  %q\nwant %q", resource, got, want)
				}
			}
			// fresh vacía la caché y fija un TTL que no vence durante el caso.
			fresh := func(missing bool) {
				auth.missing = missing
				v.TerminologyRegistry().SetUnresolvedCacheTTL(time.Hour)
			}

			// (a) "invalid, then undecided" es un control: ya pasa en main.
			t.Run("undecided, then invalid", func(t *testing.T) {
				fresh(false)
				check(t, perQueryConcept, concepts("und", "bad"),
					"information BINDING_UNRESOLVED @ Patient.maritalStatus",
					"error BINDING_REQUIRED_NO_CODING @ Patient.contact[0].relationship[0]")
			})
			t.Run("invalid, then undecided", func(t *testing.T) {
				fresh(false)
				check(t, perQueryConcept, concepts("bad", "und"),
					"error BINDING_REQUIRED_NO_CODING @ Patient.maritalStatus",
					"information BINDING_UNRESOLVED @ Patient.contact[0].relationship[0]")
			})
			// (b) Control: ya pasa en main.
			t.Run("value set of the profile missing", func(t *testing.T) {
				fresh(true)
				check(t, perQueryCode, `{"resourceType":"Patient","gender":"und"}`,
					"information BINDING_UNRESOLVED @ Patient.gender",
					"error BINDING_REQUIRED @ Patient.gender")
			})
			// (c) El error del base ya sale en main en los tres casos; con "und" primero, main
			// además deja "male" sin decidir por la caché.
			t.Run("valid, then undecided", func(t *testing.T) {
				fresh(false)
				check(t, perQueryCode, codes("male", "und"),
					"information BINDING_UNRESOLVED @ Patient.contact[0].gender",
					"error BINDING_REQUIRED @ Patient.contact[0].gender")
			})
			t.Run("undecided, then valid", func(t *testing.T) {
				fresh(false)
				check(t, perQueryCode, codes("und", "male"),
					"information BINDING_UNRESOLVED @ Patient.gender",
					"error BINDING_REQUIRED @ Patient.gender")
			})
			t.Run("valid in an earlier validation", func(t *testing.T) {
				fresh(false)
				check(t, perQueryCode, `{"resourceType":"Patient","gender":"male"}`)
				check(t, perQueryCode, `{"resourceType":"Patient","gender":"und"}`,
					"information BINDING_UNRESOLVED @ Patient.gender",
					"error BINDING_REQUIRED @ Patient.gender")
			})
		})
	}
}
