package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/gofhir/validator/v2/pkg/validator"
)

// Plan docs/plans/2026-12-02-json-bom.md (v3), §2.2 y §4: un archivo con BOM inicial, y la misma entrada por stdin,
// se validan igual que sin él (RFC 8259 §8.1). El CLI no tiene su propia regla: pasa por Validator.Validate.
func TestBOMFileAndStdinValidateLikeWithoutBOM(t *testing.T) {
	v, err := validator.New(validator.WithVersion("4.0.1"))
	if err != nil {
		t.Fatal(err)
	}
	bom := []byte{0xEF, 0xBB, 0xBF}
	dir := t.TempDir()
	for name, body := range map[string]string{
		"clean": `{"resourceType":"Patient","id":"p1","gender":"male"}`,
		"error": `{"resourceType":"Patient","id":"p1","gender":"x"}`,
	} {
		plain := filepath.Join(dir, name+".json")
		withBOM := filepath.Join(dir, name+"-bom.json")
		if err := os.WriteFile(plain, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(withBOM, append(append([]byte{}, bom...), body...), 0o600); err != nil {
			t.Fatal(err)
		}
		cfg := &Config{Output: OutputJSON, Quiet: true}

		want, wantErrs := validateFile(v, plain, cfg)
		got, gotErrs := validateFile(v, withBOM, cfg)
		sameOutput(t, name+" file", want, got, wantErrs, gotErrs)
		if name == "error" && !wantErrs {
			t.Fatalf("the baseline %s must have errors", name)
		}
		if name == "clean" && (want.Errors != 0 || !want.Valid) {
			t.Fatalf("the baseline %s must be valid: %+v", name, want)
		}

		// stdin: se reemplaza os.Stdin por el archivo.
		for _, in := range []struct{ label, path string }{{"plain", plain}, {"BOM", withBOM}} {
			f, err := os.Open(in.path)
			if err != nil {
				t.Fatal(err)
			}
			old := os.Stdin
			os.Stdin = f
			outs, hasErrs := processFiles(v, &Config{Files: []string{"-"}, Output: OutputJSON, Quiet: true})
			os.Stdin = old
			f.Close()
			if len(outs) != 1 {
				t.Fatalf("%d outputs from stdin", len(outs))
			}
			sameOutput(t, name+" stdin "+in.label, want, outs[0], wantErrs, hasErrs)
		}
	}
}

// sameOutput compara dos salidas sin el nombre del recurso ni la duración.
func sameOutput(t *testing.T, label string, want, got ValidationOutput, wantErrs, gotErrs bool) {
	t.Helper()
	want.Resource, got.Resource, want.Duration, got.Duration = "", "", "", ""
	if wantErrs != gotErrs || !reflect.DeepEqual(want, got) {
		t.Errorf("%s: differs from the file without a BOM\n got: %+v (errors %v)\nwant: %+v (errors %v)", label, got, gotErrs, want, wantErrs)
	}
}
