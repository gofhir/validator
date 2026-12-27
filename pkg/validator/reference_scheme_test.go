package validator

import (
	"context"
	"slices"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
)

// El esquema de una referencia absoluta se lee sin distinguir mayúsculas (RFC 3986 §3.1); el tipo y el id, sí
// (references.html#literal). HL7 7.0.10 acepta igual HTTPS://, Http:// y https:// fuera de un Bundle, en R4, R4B y
// R5. Un tipo de destino no permitido da el mismo error con cualquier esquema: HL7, sin un servidor que resuelva la
// referencia, no lo comprueba.
func TestAbsoluteReferenceSchemeCase(t *testing.T) {
	subject := func(typ, more, ref string) string {
		return `{"resourceType":"` + typ + `",` + more + `"code":{"text":"x"},"subject":{"reference":"` + ref + `"}}`
	}
	const final = `"status":"final",`
	invalidTarget, invalidFormat := string(issue.DiagReferenceInvalidTarget), string(issue.DiagReferenceInvalidFormat)
	for _, version := range layerVersions {
		v := layerValidator(t, version) // the shared one: loading a validator is this test's whole cost
		for _, scheme := range []string{"https", "HTTPS", "http", "HTTP", "Http", "hTTps"} {
			base := scheme + "://mpi.example.org/"
			for _, c := range []struct {
				name, data string
				want       []string
			}{
				{"any target", subject("Basic", "", base+"Patient/p1"), nil},
				{"allowed target", subject("Observation", final, base+"fhir/Patient/p1"), nil},
				{"allowed target with a version", subject("Observation", final, base+"fhir/Patient/p1/_history/2"), nil},
				{"disallowed target", subject("Observation", final, base+"Encounter/p1"), []string{invalidTarget}},
				{"disallowed target with a version", subject("Observation", final, base+"Encounter/p1/_history/2"), []string{invalidTarget}},
				// HL7 lo rechaza: toma por relativa una URL cuyo esquema no está en minúsculas, contra RFC 3986
				{"in a Bundle", `{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"https://example.org/Basic/b1","resource":` +
					subject("Basic", `"id":"b1",`, base+"Patient/p1") + `}]}`, nil},
				{"history in uppercase", subject("Basic", "", base+"Patient/p1/_HISTORY/2"), []string{invalidFormat}},
				{"type in lowercase", subject("Observation", final, base+"encounter/p1"), nil}, // names no type
			} {
				t.Run(version+"/"+scheme+"/"+c.name, func(t *testing.T) { schemeWant(t, v, c.data, c.want) })
			}
		}
		for _, ref := range []string{"FTP://mpi.example.org/Patient/p1", "XHTTPS://mpi.example.org/Patient/p1", "HTTPS:/mpi.example.org/Patient/p1", "http\u017f://mpi.example.org/Patient/p1"} {
			t.Run(version+"/"+ref, func(t *testing.T) {
				schemeWant(t, v, subject("Basic", "", ref), []string{invalidFormat})
			})
		}
	}
}

// schemeWant compara los códigos de los errores de data.
func schemeWant(t *testing.T, v *Validator, data string, want []string) {
	t.Helper()
	res, err := v.Validate(context.Background(), []byte(data))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, is := range res.Issues {
		if is.Severity == issue.SeverityError || is.Severity == issue.SeverityFatal {
			got = append(got, is.MessageID)
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("errors %v, want %v", got, want)
	}
}
