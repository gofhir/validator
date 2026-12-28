package validator

import (
	"compress/gzip"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/gofhir/validator/v2/internal/testfhir"
	"github.com/gofhir/validator/v2/pkg/issue"
)

// Un paquete que se pide y no se puede cargar es un error de New (#255; plan 2026-12-28, §3 y §4).

// tgzOf es un .tgz con los archivos dados.
func tgzOf(t *testing.T, files map[string]string) []byte {
	t.Helper()
	p := make(map[string][]byte, len(files))
	for name, data := range files {
		p[name] = []byte(data)
	}
	return tarGz(t, p)
}

func writeFile(t *testing.T, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// newRequested construye un validador con los paquetes base falsos de dependencyCache y las opciones
// dadas.
func newRequested(cache string, opts ...Option) (*Validator, error) {
	return New(append([]Option{WithVersion("4.0.1"), WithPackagePath(cache),
		WithBasePackages(PackageSpec{Name: "acme.core", Version: "4.0.1"})}, opts...)...)
}

func TestRequestedPackageFailures(t *testing.T) {
	captureLog(t)
	cache := dependencyCache(t)
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	notTgz := writeFile(t, "plain.tgz", []byte("not an archive"))
	noManifest := tgzOf(t, map[string]string{"package/x.json": `{"resourceType":"Basic"}`})
	r5 := testPackage{"acme.core.r5", "5.0.0", "Core", "5.0.0", nil}.tgz(t)
	missing := filepath.Join(t.TempDir(), "absent.tgz")

	for _, c := range []struct {
		name   string
		option Option
		want   []string // en el texto del error
		cause  error
	}{
		{"package not in the cache", WithPackage("acme.absent", "1.0.0"),
			[]string{"acme.absent#1.0.0", "is not in the package cache"}, nil},
		{"tgz that does not exist", WithPackageTgz(missing), []string{missing}, fs.ErrNotExist},
		{"tgz that is not one", WithPackageTgz(notTgz), []string{notTgz, "gzip"}, gzip.ErrHeader},
		{"tgz without package.json", WithPackageData(noManifest), []string{"data[0]", "package.json not found"}, nil},
		{"data that is not a tgz", WithPackageData([]byte("not an archive")), []string{"data[0]", "gzip"}, gzip.ErrHeader},
		{"URL that answers 404", WithPackageURL(server.URL + "/absent.tgz"),
			[]string{server.URL + "/absent.tgz", "HTTP 404"}, nil},
		{"core of another version from the cache", WithPackage("acme.core.r5", "5.0.0"),
			[]string{"acme.core.r5#5.0.0", "core package of another FHIR version"}, nil},
		{"core of another version from data", WithPackageData(r5),
			[]string{"acme.core.r5#5.0.0", "core package of another FHIR version"}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			v, err := newRequested(cache, c.option)
			if err == nil {
				t.Fatal("no error")
			}
			if v != nil {
				t.Error("a validator is returned with the error")
			}
			for _, w := range c.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("error %q does not contain %q", err, w)
				}
			}
			if c.cause != nil && !errors.Is(err, c.cause) {
				t.Errorf("error %q is not %v", err, c.cause)
			}
		})
	}
}

// El error nombra todos los paquetes que fallan y conserva sus causas, sin buscar lo que piden los que sí cargan.
func TestAllRequestedFailuresAreReported(t *testing.T) {
	log := captureLog(t)
	cache := dependencyCache(t)
	missing := filepath.Join(t.TempDir(), "absent.tgz")
	whole := testPackage{"acme.cut", "1.0.0", "IG", "4.0.1", nil}.tgz(t)
	damaged := writeFile(t, "damaged.tgz", whole[:len(whole)/2])

	_, err := newRequested(cache, WithPackage("acme.ig", "1.0.0"), WithPackageTgz(missing),
		WithPackageTgz(damaged), WithPackage("acme.core.r5", "5.0.0"))
	if err == nil {
		t.Fatal("no error")
	}
	for _, w := range []string{missing, damaged, "acme.core.r5#5.0.0"} {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("error %q does not name %q", err, w)
		}
	}
	for _, cause := range []error{os.ErrNotExist, io.ErrUnexpectedEOF} {
		if !errors.Is(err, cause) {
			t.Errorf("error %q is not %v", err, cause)
		}
	}
	if strings.Contains(log.String(), "Dependency") {
		t.Errorf("dependencies were looked for:\n%s", log)
	}
}

// Un paquete incluido en el binario, pedido en su versión, se da por cumplido sin caché ni red.
func TestRequestedEmbeddedPackages(t *testing.T) {
	for _, version := range []string{"4.0.1", "4.3.0", "5.0.0"} {
		t.Run(version, func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				http.NotFound(w, r)
			}))
			defer server.Close()
			opts := []Option{WithVersion(version), WithPackagePath(t.TempDir())}
			for _, pkg := range testfhir.Packages(t, version) {
				opts = append(opts, WithPackage(pkg.Name, pkg.Version))
			}
			log := captureLog(t)
			// Sin registro de paquetes y con él: en ninguno hace falta buscar nada.
			for _, extra := range [][]Option{nil, {WithPackageRegistry(server.URL)}} {
				if _, err := New(append(slices.Clone(opts), extra...)...); err != nil {
					t.Fatal(err)
				}
			}
			if n := requests.Load(); n != 0 || log.Len() != 0 {
				t.Errorf("%d requests to the registry, log:\n%s", n, log)
			}
		})
	}
}

// Un paquete incluido en el binario, pedido en otra versión, no es el incluido: si no está, es un error.
func TestRequestedOtherVersionOfAnEmbeddedPackage(t *testing.T) {
	captureLog(t)
	for _, version := range []string{"4.0.1", "4.3.0", "5.0.0"} {
		t.Run(version, func(t *testing.T) {
			name := testfhir.Packages(t, version)[1].Name
			_, err := New(WithVersion(version), WithPackagePath(t.TempDir()), WithPackage(name, "0.0.1"))
			if err == nil || !strings.Contains(err.Error(), name+"#0.0.1") {
				t.Errorf("error %v, want one naming %s#0.0.1", err, name)
			}
		})
	}
}

// El core de otra versión es un error en cada versión validada.
func TestRequestedOtherCorePerVersion(t *testing.T) {
	captureLog(t)
	for version, other := range map[string]string{"4.0.1": "5.0.0", "4.3.0": "4.0.1", "5.0.0": "4.3.0"} {
		t.Run(version, func(t *testing.T) {
			data := testPackage{"acme.other.core", other, "fhir.core", other, nil}.tgz(t)
			_, err := New(WithVersion(version), WithPackageData(data))
			if err == nil || !strings.Contains(err.Error(), "acme.other.core#"+other) {
				t.Errorf("error %v, want one naming acme.other.core#%s", err, other)
			}
		})
	}
}

// Un core que declara otra versión de FHIR no pasa por tener la versión validada como versión del paquete; uno que no
// declara ninguna, como el de R4, se reconoce por ella.
func TestRequestedCoreVersionMetadata(t *testing.T) {
	captureLog(t)
	core := func(version string, declared string) []byte {
		return tgzOf(t, map[string]string{"package/package.json": `{"name":"acme.other.core","version":"` + version + `","type":"fhir.core"` + declared + `}`})
	}
	if _, err := New(WithVersion("4.0.1"), WithPackageData(core("4.0.1", `,"fhirVersions":["5.0.0"]`))); err == nil {
		t.Error("a core package that declares FHIR 5.0.0 is loaded for 4.0.1")
	}
	if _, err := New(WithVersion("4.0.1"), WithPackageData(core("4.0.1", ""))); err != nil {
		t.Errorf("a core package that declares no FHIR version: %v", err)
	}
}

// Un paquete pedido por su nombre que también se da como archivo está: no hace falta en la caché. En otra versión, sí.
func TestRequestedPackageSuppliedAsData(t *testing.T) {
	captureLog(t)
	cache := dependencyCache(t)
	data := testPackage{"acme.supplied", "1.0.0", "IG", "4.0.1", nil}.tgz(t)
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		http.NotFound(w, r)
	}))
	defer server.Close()
	for _, version := range []string{"1.0.0", "1.0.x"} {
		if _, err := newRequested(cache, WithPackage("acme.supplied", version), WithPackageData(data), WithPackageRegistry(server.URL)); err != nil {
			t.Error(err)
		}
	}
	if n := requests.Load(); n != 0 {
		t.Errorf("%d requests to the registry for a package supplied", n)
	}
	twice := slices.Repeat([]Option{WithPackage("acme.supplied", "2.0.0")}, 2)
	_, err := newRequested(cache, append(twice, WithPackageData(data))...)
	if err == nil || strings.Count(err.Error(), "acme.supplied#2.0.0") != 1 {
		t.Errorf("error %v, want one naming acme.supplied#2.0.0 once", err)
	}
}

// Un .tgz al que le falta el final del gzip está dañado aunque su tar se lea entero; lo que siga al gzip se ignora.
func TestRequestedTgzEnd(t *testing.T) {
	captureLog(t)
	cache := dependencyCache(t)
	data := testPackage{"acme.end", "1.0.0", "IG", "4.0.1", nil}.tgz(t)
	if _, err := newRequested(cache, WithPackageData(data[:len(data)-8])); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("without the gzip trailer: error %v, want %v", err, io.ErrUnexpectedEOF)
	}
	if _, err := newRequested(cache, WithPackageData(append(slices.Clone(data), make([]byte, 512)...))); err != nil {
		t.Errorf("with padding after the gzip: %v", err)
	}
}

// Un paquete correcto se carga y su perfil se aplica, también pedido dos veces.
func TestRequestedPackageIsApplied(t *testing.T) {
	captureLog(t)
	profile, err := os.ReadFile(filepath.Join("..", "loader", "testdata", "unreadable", "sd-plain.json"))
	if err != nil {
		t.Fatal(err)
	}
	data := tgzOf(t, map[string]string{
		"package/package.json": `{"name":"acme.profiles","version":"1.0.0","type":"IG","fhirVersions":["4.0.1"]}`,
		"package/sd.json":      string(profile),
	})
	path := writeFile(t, "ig.tgz", data)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(data) }))
	defer server.Close()
	resource, err := os.ReadFile(filepath.Join("testdata", "unreadable", "lp-plain.json"))
	if err != nil {
		t.Fatal(err)
	}

	for name, opts := range map[string][]Option{
		"once":  {WithPackageTgz(path)},
		"twice": {WithPackageTgz(path), WithPackageTgz(path), WithPackageURL(server.URL + "/ig.tgz"), WithPackageData(data)},
	} {
		t.Run(name, func(t *testing.T) {
			v, err := New(append([]Option{WithVersion("4.0.1")}, opts...)...)
			if err != nil {
				t.Fatal(err)
			}
			result, err := v.Validate(checkedCtx(t), resource)
			if err != nil {
				t.Fatal(err)
			}
			var missing []string
			for _, is := range result.Issues {
				if is.MessageID == string(issue.DiagCardinalityMin) {
					missing = append(missing, strings.Join(is.Expression, ","))
				}
			}
			if !slices.Equal(missing, []string{"Patient.birthDate"}) {
				t.Errorf("cardinality errors %v, want the profile's one at Patient.birthDate", missing)
			}
		})
	}
}

// Ni el usuario, ni la contraseña, ni la query de la URL de un paquete aparecen en el error ni en el log.
func TestPackageURLSecretsAreNotShown(t *testing.T) {
	cache := dependencyCache(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/broken.tgz":
			_, _ = w.Write([]byte("not an archive"))
			return
		case "/redirect.tgz", "/redirect-scheme.tgz":
			location := "http://fake-user:fake-password@host/%zz?token=fake-token"
			if r.URL.Path == "/redirect-scheme.tgz" {
				location = "fake-token://fake-user:fake-password@host/a.tgz"
			}
			w.Header().Set("Location", location)
			w.WriteHeader(http.StatusFound)
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()
	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()

	withSecrets := func(base, path string) string {
		return strings.Replace(base, "://", "://fake-user:fake-password@", 1) + path + "?token=fake-token"
	}
	for name, c := range map[string]struct{ url, shown string }{
		"unreachable":      {withSecrets(closed.URL, "/a.tgz"), closed.URL + "/a.tgz"},
		"not found":        {withSecrets(server.URL, "/a.tgz"), server.URL + "/a.tgz"},
		"invalid content":  {withSecrets(server.URL, "/broken.tgz"), server.URL + "/broken.tgz"},
		"bad redirect":     {withSecrets(server.URL, "/redirect.tgz"), server.URL + "/redirect.tgz"},
		"redirect scheme":  {withSecrets(server.URL, "/redirect-scheme.tgz"), server.URL + "/redirect-scheme.tgz"},
		"invalid port":     {"http://fake-user:fake-password/x@host/a.tgz?token=fake-token", ""},
		"invalid escape":   {"http://fake-user:fake-password@host/%zz?token=fake-token", ""},
		"no scheme":        {"fake-user:fake-password@host/a.tgz?token=fake-token", ""},
		"control in query": {"http://fake-user:fake-password@host/a.tgz?token=fake-token\n", ""},
	} {
		t.Run(name, func(t *testing.T) {
			log := captureLog(t)
			_, err := newRequested(cache, WithPackageURL(c.url))
			if err == nil {
				t.Fatal("no error")
			}
			if !strings.Contains(err.Error(), c.shown) {
				t.Errorf("error %q does not name %q", err, c.shown)
			}
			for _, secret := range []string{"fake-user", "fake-password", "fake-token"} {
				if strings.Contains(err.Error(), secret) {
					t.Errorf("error %q shows %q", err, secret)
				}
				if strings.Contains(log.String(), secret) {
					t.Errorf("log shows %q:\n%s", secret, log)
				}
			}
		})
	}
}
