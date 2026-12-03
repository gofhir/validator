package registry

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"testing"

	"github.com/gofhir/validator/v2/pkg/loader"
)

// Dos ejemplos sin id, con la misma url y distinta version, llegan los dos al registro (el loader los guarda
// por su archivo, no por su url: docs/plans/2026-12-02-loader-unreadable.md, §14.1 punto 6), y cada versión se
// resuelve por su canonical con versión (references.html#canonical), en los dos órdenes de inserción.
func TestExamplesWithoutIDResolveEachVersion(t *testing.T) {
	const url = "http://example.org/fhir/StructureDefinition/shared"
	sd := func(version string) []byte {
		return []byte(`{"resourceType":"StructureDefinition","url":"` + url + `","version":"` + version + `","name":"V` + version +
			`","status":"active","kind":"resource","abstract":false,"type":"Patient",` +
			`"baseDefinition":"http://hl7.org/fhir/StructureDefinition/Patient","derivation":"constraint"}`)
	}
	for _, order := range [][2]string{{"a.json", "b.json"}, {"b.json", "a.json"}} {
		t.Run("v1 in "+order[0], func(t *testing.T) {
			var buf bytes.Buffer
			gz := gzip.NewWriter(&buf)
			tw := tar.NewWriter(gz)
			add := func(name string, data []byte) {
				if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o600, Size: int64(len(data))}); err != nil {
					t.Fatal(err)
				}
				if _, err := tw.Write(data); err != nil {
					t.Fatal(err)
				}
			}
			add("package/package.json", []byte(`{"name":"acme","version":"1.0.0","fhirVersions":["4.0.1"]}`))
			files := map[string][]byte{order[0]: sd("1"), order[1]: sd("2")}
			for _, name := range []string{"a.json", "b.json"} { // el orden del archivo es el de los nombres
				add("package/example/"+name, files[name])
			}
			if err := tw.Close(); err != nil {
				t.Fatal(err)
			}
			if err := gz.Close(); err != nil {
				t.Fatal(err)
			}
			pkg, err := loader.NewLoader(t.TempDir()).LoadFromTgzData(buf.Bytes())
			if err != nil {
				t.Fatal(err)
			}
			r := New()
			if err := r.LoadFromPackages([]*loader.Package{pkg}); err != nil {
				t.Fatal(err)
			}
			for _, version := range []string{"1", "2"} {
				got := r.GetByCanonical(url, version)
				if got == nil {
					t.Fatalf("version %s of %s was not resolved: an example with no id was dropped", version, url)
				}
				if got.Version != version {
					t.Errorf("GetByCanonical(%q, %q).Version = %q", url, version, got.Version)
				}
			}
		})
	}
}
