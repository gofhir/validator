package loader

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// Una causa de conexión se muestra con su propio texto, no con el de un transporte que la envuelva con la URL.
func TestRequestFailureShowsOnlyTheConnectionError(t *testing.T) {
	connection := &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("connection refused")}
	err := requestFailure(&url.Error{Op: "Get", URL: "http://host/?token=fake-token",
		Err: fmt.Errorf("GET http://host/?token=fake-token: %w", connection)})
	if err.Error() != "dial tcp: connection refused" || !errors.Is(err, connection) {
		t.Errorf("error %q, want the connection's text and cause", err)
	}
}

// De la URL de un paquete cargado, Package.Path guarda solo esquema, host y ruta: nunca el usuario, la
// contraseña ni la query, que pueden ser credenciales (#255).
func TestLoadFromURLPathHasNoSecrets(t *testing.T) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	manifest := []byte(`{"name":"acme.url","version":"1.0.0"}`)
	if err := tw.WriteHeader(&tar.Header{Name: "package/package.json", Mode: 0o600, Size: int64(len(manifest))}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(manifest); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	var query string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.RawQuery
		_, _ = w.Write(buf.Bytes())
	}))
	defer server.Close()

	address := strings.Replace(server.URL, "://", "://fake-user:fake-password@", 1) + "/a.tgz?token=fake-token#frag"
	pkg, err := NewLoader(t.TempDir()).LoadFromURL(address)
	if err != nil {
		t.Fatal(err)
	}
	if want := server.URL + "/a.tgz"; pkg.Path != want {
		t.Errorf("path %q, want %q", pkg.Path, want)
	}
	if query != "token=fake-token" {
		t.Errorf("query sent %q", query)
	}
}
