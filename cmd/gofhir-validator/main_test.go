package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/loader"
	"github.com/gofhir/validator/v2/pkg/logger"
	"github.com/gofhir/validator/v2/pkg/validator"
)

func TestParseArgs(t *testing.T) {
	for _, tt := range []struct {
		name          string
		args          []string
		files         []string
		version       string
		packages      []string
		noTerminology bool
		err           string
	}{
		{name: "-tx n/a keeps the flags after it", args: []string{"-tx", "n/a", "-version", "5.0.0", "-package", "hl7.fhir.us.core#6.1.0", "p.json"},
			files: []string{"p.json"}, version: "5.0.0", packages: []string{"hl7.fhir.us.core#6.1.0"}},
		{name: "-tx n/a is no server, not no terminology", args: []string{"-tx", "n/a", "p.json"}, files: []string{"p.json"}, version: "4.0.1"},
		{name: "-tx=n/a", args: []string{"-tx=n/a", "p.json"}, files: []string{"p.json"}, version: "4.0.1"},
		{name: "-no-terminology", args: []string{"-no-terminology", "p.json"}, files: []string{"p.json"}, version: "4.0.1", noTerminology: true},
		{name: "a server is not supported", args: []string{"-tx", "http://tx.fhir.org/r4", "p.json"}, err: "not supported"},
		{name: "flags after the file, as HL7 puts them", args: []string{"p.json", "-version", "5.0.0", "q.json"},
			files: []string{"p.json", "q.json"}, version: "5.0.0"},
		{name: "stdin", args: []string{"-quiet", "-"}, files: []string{"-"}, version: "4.0.1"},
		{name: "after --, everything is a file", args: []string{"-quiet", "--", "-a.json", "-version"},
			files: []string{"-a.json", "-version"}, version: "4.0.1"},
		{name: "an unknown flag", args: []string{"-bogus", "p.json"}, err: "-bogus"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c, err := parseArgs(tt.args)
			if tt.err != "" {
				if err == nil || !strings.Contains(err.Error(), tt.err) {
					t.Fatalf("error %v, want one containing %q", err, tt.err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(c.Files, tt.files) || c.Version != tt.version || !slices.Equal(c.Packages, tt.packages) || c.NoTerminology != tt.noTerminology {
				t.Errorf("files %v version %s packages %v noTerminology %v; want %v %s %v %v",
					c.Files, c.Version, c.Packages, c.NoTerminology, tt.files, tt.version, tt.packages, tt.noTerminology)
			}
		})
	}
}

// -base-package replaces the base packages the CLI loads, each as name#version.
func TestBasePackageFlag(t *testing.T) {
	c, err := parseArgs([]string{"-base-package", "hl7.fhir.r4.core#4.0.1,hl7.terminology.r4#6.2.0", "p.json"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"hl7.fhir.r4.core#4.0.1", "hl7.terminology.r4#6.2.0"}; !slices.Equal(c.BasePackages, want) {
		t.Errorf("base packages %v, want %v", c.BasePackages, want)
	}
}

// Packages missing from the cache are downloaded from the package registry unless -no-download.
func TestDownloadFlags(t *testing.T) {
	c, err := parseArgs([]string{"p.json"})
	if err != nil {
		t.Fatal(err)
	}
	if c.Registry != loader.DefaultRegistry || c.NoDownload {
		t.Errorf("default: registry %q, no-download %v; want %s, false", c.Registry, c.NoDownload, loader.DefaultRegistry)
	}
	c, err = parseArgs([]string{"-no-download", "-package-registry", "https://example.org/packages", "p.json"})
	if err != nil {
		t.Fatal(err)
	}
	if c.Registry != "https://example.org/packages" || !c.NoDownload {
		t.Errorf("registry %q, no-download %v", c.Registry, c.NoDownload)
	}
}

// Con -strict, un warning es un error en la salida de texto y en la JSON, y el código de salida es 1; sin él, 0.
func TestStrictFlagOutputsAndExitCode(t *testing.T) {
	// Sin narrativa: su único issue es el warning de la buena práctica dom-6.
	const resource = `{"resourceType":"Patient","active":true}`
	dir := t.TempDir()
	const clean = `{"resourceType":"Patient","text":{"status":"generated","div":"<div xmlns=\"http://www.w3.org/1999/xhtml\">x</div>"}}`
	first, second, last := filepath.Join(dir, "a.json"), filepath.Join(dir, "b.json"), filepath.Join(dir, "c.json")
	for f, body := range map[string]string{first: resource, second: resource, last: clean} {
		if err := os.WriteFile(f, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	// capture corre el CLI con args y stdin, y devuelve su salida estándar y su código de salida.
	capture := func(args []string, stdin string) (string, int) {
		t.Helper()
		config, err := parseArgs(append([]string{"-quiet", "-no-terminology", "-no-download"}, args...))
		if err != nil {
			t.Fatal(err)
		}
		in, out := filepath.Join(dir, "stdin"), filepath.Join(dir, "stdout")
		if err = os.WriteFile(in, []byte(stdin), 0o600); err != nil {
			t.Fatal(err)
		}
		inFile, err := os.Open(in)
		if err != nil {
			t.Fatal(err)
		}
		defer inFile.Close()
		outFile, err := os.Create(out)
		if err != nil {
			t.Fatal(err)
		}
		defer outFile.Close()
		previousIn, previousOut := os.Stdin, os.Stdout
		os.Stdin, os.Stdout = inFile, outFile
		defer func() { os.Stdin, os.Stdout = previousIn, previousOut }()
		code := run(config)
		written, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return string(written), code
	}

	for _, c := range []struct {
		name string
		args []string
		code int
		want []string // cada uno, una vez por archivo
	}{
		{name: "text, several files", args: []string{"-strict", first, second}, code: 1,
			want: []string{"Status: INVALID", "Errors: 1, Warnings: 0, Info: 0", "ERROR [invariant]"}},
		{name: "text without -strict", args: []string{first, second}, code: 0,
			want: []string{"Status: VALID", "Errors: 0, Warnings: 1, Info: 0", "WARN  [invariant]"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, code := capture(c.args, "")
			if code != c.code {
				t.Errorf("exit code %d, want %d", code, c.code)
			}
			for _, w := range c.want {
				if strings.Count(got, w) != 2 {
					t.Errorf("want %q twice in:\n%s", w, got)
				}
			}
		})
	}

	// El último recurso es válido: el código de salida es el del conjunto.
	t.Run("JSON, stdin, a file and a clean file", func(t *testing.T) {
		got, code := capture([]string{"-strict", "-output", "json", "-", first, last}, resource)
		if code != 1 {
			t.Errorf("exit code %d, want 1", code)
		}
		// Un mapa y no ValidationOutput: un campo que falta en la salida no puede pasar por su valor cero.
		var outputs []map[string]any
		if err := json.Unmarshal([]byte(got), &outputs); err != nil {
			t.Fatalf("%v in:\n%s", err, got)
		}
		want := []struct {
			resource   string
			valid      bool
			errors     float64
			severities []string
		}{{"stdin", false, 1, []string{"error"}}, {first, false, 1, []string{"error"}}, {last, true, 0, nil}}
		if len(outputs) != len(want) {
			t.Fatalf("%d outputs, want %d:\n%s", len(outputs), len(want), got)
		}
		for i, w := range want {
			o := outputs[i]
			var severities []string
			issues, _ := o["issues"].([]any)
			for _, is := range issues {
				fields, _ := is.(map[string]any)
				severity, _ := fields["severity"].(string)
				severities = append(severities, severity)
			}
			if o["resource"] != w.resource || o["valid"] != w.valid || o["errors"] != w.errors || o["warnings"] != 0.0 || o["info"] != 0.0 ||
				!slices.Equal(severities, w.severities) {
				t.Errorf("output %d: %v, want %+v, no warnings and no information", i, o, w)
			}
		}
	})
}

// -package y -base-package sin «nombre#versión» son una opción incorrecta, y el error trae el valor.
func TestMalformedPackageFlags(t *testing.T) {
	for _, flagName := range []string{"-package", "-base-package"} {
		for _, value := range []string{"a", "#1", "a#", "a#b#c", "ok#1.0.0,a"} {
			t.Run(flagName+" "+value, func(t *testing.T) {
				_, err := parseArgs([]string{flagName, value, "p.json"})
				bad := value[strings.LastIndex(value, ",")+1:]
				if err == nil || !strings.Contains(err.Error(), flagName) || !strings.Contains(err.Error(), `"`+bad+`"`) {
					t.Errorf("error %v, want one naming %s and %q", err, flagName, bad)
				}
			})
		}
	}
}

// Repetir una opción de lista acumula, antes y después del archivo; los espacios y los elementos vacíos
// se quitan.
func TestRepeatedListFlags(t *testing.T) {
	names := []string{"ig", "package", "base-package", "package-file", "package-url"}
	args := make([]string, 0, 7*len(names))
	for _, name := range names { // valores propios de cada opción: un destino cambiado se ve
		args = append(args, "-"+name, " "+name+"-a#1 , "+name+"-b#2,", "p.json", "-"+name, name+"-c#3", "-"+name, "")
	}
	c, err := parseArgs(args)
	if err != nil {
		t.Fatal(err)
	}
	var got validator.Config
	for _, opt := range buildOptions(c) {
		opt(&got)
	}
	specs := func(packages []validator.PackageSpec) []string {
		out := make([]string, len(packages))
		for i, p := range packages {
			out[i] = p.Name + "#" + p.Version
		}
		return out
	}
	for name, values := range map[string][]string{"ig": got.Profiles, "package": specs(got.AdditionalPackages),
		"base-package": specs(got.BasePackages), "package-file": got.PackageTgzPaths, "package-url": got.PackageURLs} {
		if want := []string{name + "-a#1", name + "-b#2", name + "-c#3"}; !slices.Equal(values, want) {
			t.Errorf("-%s: %q, want %q", name, values, want)
		}
	}
}

// Si no se puede cargar un paquete pedido, la salida es 2, no hay nada en stdout y stderr lo nombra, sin
// las credenciales de su URL.
func TestUnloadablePackageExitCode(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	dir := t.TempDir()
	file := filepath.Join(dir, "p.json")
	if err := os.WriteFile(file, []byte(`{"resourceType":"Patient"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	secretURL := strings.Replace(server.URL, "://", "://fake-user:fake-password@", 1) + "/a.tgz?token=fake-token"

	for _, c := range []struct {
		name string
		args []string
		want string
	}{
		{"package", []string{"-package", "acme.absent#1.0.0"}, "acme.absent#1.0.0"},
		{"base package", []string{"-base-package", "acme.absent#1.0.0"}, "acme.absent#1.0.0"},
		{"package file", []string{"-package-file", filepath.Join(dir, "absent.tgz")}, "absent.tgz"},
		{"package URL, JSON output", []string{"-output", "json", "-package-url", secretURL}, server.URL + "/a.tgz"},
	} {
		t.Run(c.name, func(t *testing.T) {
			config, err := parseArgs(append(append([]string{"-quiet", "-no-download"}, c.args...), file))
			if err != nil {
				t.Fatal(err)
			}
			stdout, errPath := filepath.Join(dir, "stdout"), filepath.Join(dir, "stderr")
			outFile, err := os.Create(stdout)
			if err != nil {
				t.Fatal(err)
			}
			defer outFile.Close()
			errFile, err := os.Create(errPath)
			if err != nil {
				t.Fatal(err)
			}
			defer errFile.Close()
			previousOut, previousErr, previousLog := os.Stdout, os.Stderr, logger.Default()
			os.Stdout, os.Stderr = outFile, errFile
			logger.SetDefault(logger.New(errFile, logger.LevelInfo))
			code := run(config)
			os.Stdout, os.Stderr = previousOut, previousErr
			logger.SetDefault(previousLog)

			out, err := os.ReadFile(stdout)
			if err != nil {
				t.Fatal(err)
			}
			errText, err := os.ReadFile(errPath)
			if err != nil {
				t.Fatal(err)
			}
			if code != 2 || len(out) != 0 || !strings.Contains(string(errText), c.want) {
				t.Errorf("exit code %d, stdout %q, stderr:\n%s\nwant 2, nothing and %q", code, out, errText, c.want)
			}
			for _, secret := range []string{"fake-user", "fake-password", "fake-token"} {
				if strings.Contains(string(errText), secret) {
					t.Errorf("stderr shows %q:\n%s", secret, errText)
				}
			}
		})
	}
}
