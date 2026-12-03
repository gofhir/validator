package registry

import (
	"bytes"
	"context"
	"testing"
)

// bomResolver devuelve los bytes que tiene, sin tocarlos.
type bomResolver struct{ data []byte }

func (b bomResolver) ResolveProfile(context.Context, string, string) ([]byte, error) {
	return b.data, nil
}

// Un perfil que un resolvedor devuelve con un BOM al inicio se decodifica (RFC 8259 §8.1: un parser puede
// ignorar un BOM al inicio de un texto JSON; HL7 7.0.8 carga el perfil con BOM, probes/summary-hl7.txt).
func TestResolverProfileWithBOM(t *testing.T) {
	const url = "http://example.org/fhir/StructureDefinition/lp-bom"
	body := []byte(`{"resourceType":"StructureDefinition","id":"lp-bom","url":"` + url + `","name":"lpbom",` +
		`"status":"active","kind":"resource","abstract":false,"type":"Patient",` +
		`"baseDefinition":"http://hl7.org/fhir/StructureDefinition/Patient","derivation":"constraint"}`)
	r := New()
	r.SetResolver(bomResolver{data: append([]byte{0xEF, 0xBB, 0xBF}, body...)})
	sd := r.ResolveByCanonical(context.Background(), url, "")
	if sd == nil {
		t.Fatal("a profile the resolver returns with a BOM was not resolved")
	}
	if sd.URL != url {
		t.Errorf("URL = %q, want %q", sd.URL, url)
	}
	if raw := sd.raw; !bytes.Equal(raw, body) {
		t.Errorf("raw = %q, want the profile without the BOM", raw)
	}
}
