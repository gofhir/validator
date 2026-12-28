// Package loader handles loading FHIR packages from the NPM cache,
// local .tgz files, or remote URLs.
package loader

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/gofhir/validator/v2/internal/jsonsource"
)

// manifestFile es el manifiesto de la carpeta del paquete.
const manifestFile = "package.json"

// DefaultPackagePath returns the default FHIR package cache path.
func DefaultPackagePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".fhir", "packages")
}

// PackageRef represents a reference to a FHIR package.
type PackageRef struct {
	Name    string
	Version string
}

// String returns the package spec in "name#version" format.
func (p PackageRef) String() string {
	return fmt.Sprintf("%s#%s", p.Name, p.Version)
}

// Package represents a loaded FHIR package.
type Package struct {
	Name         string
	Version      string
	Path         string
	FHIRVersion  string
	FHIRVersions []string                   // the manifest's fhirVersions: the FHIR versions the package is for
	Type         string                     // the manifest's type: "fhir.core" (or "Core") for a core package
	Canonical    string                     // the manifest's canonical: the base of the URLs the package publishes
	Dependencies map[string]string          // the packages it depends on, name to version
	Resources    map[string]json.RawMessage // URL or resourceType/id, or example/resourceType/id for the example folder's -> raw JSON (see EachResource)
	// Deferred are resources read only when needed (see OpenPackage).
	Deferred []DeferredResource
	// Unreadable son los archivos del paquete que el loader no pudo leer o que no son un recurso FHIR
	// (JSON roto, un U+FEFF fuera del inicio, un nombre repetido, sin resourceType...), en el orden en que
	// se leyeron. No incluye los diferidos.
	Unreadable []UnreadableResource
}

// UnreadableResource es un archivo de un paquete que el loader no pudo leer como un recurso FHIR.
type UnreadableResource struct {
	Name string // el archivo dentro del paquete ("package/..."), o "resource[i]" para recursos dados en memoria
	Err  error  // la causa del rechazo; nunca nula
}

// PackageManifest represents the package.json of a FHIR NPM package.
type PackageManifest struct {
	Name         string            `json:"name"`
	Version      string            `json:"version"`
	Type         string            `json:"type,omitempty"`
	Canonical    string            `json:"canonical,omitempty"`
	FHIRVersion  string            `json:"fhirVersion,omitempty"`
	FHIRVersions []string          `json:"fhirVersions,omitempty"`
	Dependencies map[string]string `json:"dependencies,omitempty"`
}

// IsCore reports whether the manifest is a FHIR core package's: its type is "fhir.core", or "Core"
// in older packages (the NPM package specification).
func (m *PackageManifest) IsCore() bool { return isCoreType(m.Type) }

// IsFor reports whether the package is written for the FHIR version given; see
// [PackageManifest.IsFor].
func (p *Package) IsFor(fhirVersion string) bool {
	return p.FHIRVersion == fhirVersion || slices.Contains(p.FHIRVersions, fhirVersion)
}

// IsCore reports whether the package is a FHIR core package; see [PackageManifest.IsCore].
func (p *Package) IsCore() bool { return isCoreType(p.Type) }

func isCoreType(t string) bool {
	return strings.EqualFold(t, "fhir.core") || strings.EqualFold(t, "core")
}

// IsFor reports whether the package is written for the FHIR version given.
func (m *PackageManifest) IsFor(fhirVersion string) bool {
	return m.FHIRVersion == fhirVersion || slices.Contains(m.FHIRVersions, fhirVersion)
}

// DefaultPackages maps FHIR versions to their default package configurations.
// Based on latest stable versions as of January 2025.
var DefaultPackages = map[string][]PackageRef{
	fhirR4: {
		{Name: "hl7.fhir.r4.core", Version: fhirR4},
		{Name: "hl7.terminology.r4", Version: "7.0.1"},
		{Name: "hl7.fhir.uv.extensions.r4", Version: "5.2.0"},
	},
	fhirR4B: {
		{Name: "hl7.fhir.r4b.core", Version: fhirR4B},
		{Name: "hl7.terminology.r4", Version: "7.0.1"},
		// R4B has no stable extensions package, use R4 as fallback
		{Name: "hl7.fhir.uv.extensions.r4", Version: "5.2.0"},
	},
	"5.0.0": {
		{Name: "hl7.fhir.r5.core", Version: "5.0.0"},
		{Name: "hl7.terminology.r5", Version: "7.0.1"},
		{Name: "hl7.fhir.uv.extensions.r5", Version: "5.2.0"},
	},
}

// Loader loads FHIR packages from the NPM cache.
type Loader struct {
	basePath string
}

// NewLoader creates a new Loader with the given base path.
func NewLoader(basePath string) *Loader {
	if basePath == "" {
		basePath = DefaultPackagePath()
	}
	return &Loader{basePath: basePath}
}

// BasePath returns the base path for packages.
func (l *Loader) BasePath() string {
	return l.basePath
}

// LoadPackage loads a specific package by name and version.
func (l *Loader) LoadPackage(name, version string) (*Package, error) {
	pkgDir := filepath.Join(l.basePath, fmt.Sprintf("%s#%s", name, version))

	// Check if package directory exists
	if _, err := os.Stat(pkgDir); os.IsNotExist(err) {
		return nil, fmt.Errorf("package %s#%s not found at %s", name, version, pkgDir)
	}

	// Load package manifest
	manifestPath := filepath.Join(pkgDir, "package", "package.json")
	manifestData, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read package manifest: %w", err)
	}

	var manifest PackageManifest
	if err := json.Unmarshal(manifestData, &manifest); err != nil {
		return nil, fmt.Errorf("failed to parse package manifest: %w", err)
	}

	pkg := &Package{
		Name:         name,
		Version:      version,
		Path:         pkgDir,
		FHIRVersion:  manifest.FHIRVersion,
		FHIRVersions: manifest.FHIRVersions,
		Type:         manifest.Type,
		Canonical:    manifest.Canonical,
		Dependencies: manifest.Dependencies,
		Resources:    make(map[string]json.RawMessage),
	}

	// Load all JSON resources from package directory
	packageDir := filepath.Join(pkgDir, "package")
	entries, err := os.ReadDir(packageDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read package directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		if entry.Name() == manifestFile || entry.Name() == indexFile {
			continue
		}

		name := "package/" + entry.Name()
		data, err := os.ReadFile(filepath.Join(packageDir, entry.Name())) //nolint:gosec // G304: un archivo de la carpeta del paquete
		if err != nil {
			pkg.Unreadable = append(pkg.Unreadable, UnreadableResource{Name: name, Err: err})
			continue
		}
		pkg.addResource(name, data)
	}
	pkg.loadExamples(filepath.Join(packageDir, exampleFolder))

	return pkg, nil
}

// LoadPackageRef loads a package from a PackageRef.
func (l *Loader) LoadPackageRef(ref PackageRef) (*Package, error) {
	return l.LoadPackage(ref.Name, ref.Version)
}

// LoadVersion loads all default packages for a specific FHIR version.
func (l *Loader) LoadVersion(version string) ([]*Package, error) {
	refs, ok := DefaultPackages[version]
	if !ok {
		return nil, fmt.Errorf("unknown FHIR version: %s (supported: 4.0.1, 4.3.0, 5.0.0)", version)
	}

	packages := make([]*Package, 0, len(refs))
	var loadErrors []string

	for _, ref := range refs {
		pkg, err := l.LoadPackageRef(ref)
		if err != nil {
			// Core package is required, others are optional
			if strings.Contains(ref.Name, ".core") {
				return nil, fmt.Errorf("failed to load core package: %w", err)
			}
			loadErrors = append(loadErrors, fmt.Sprintf("%s: %v", ref.String(), err))
			continue
		}
		packages = append(packages, pkg)
	}

	if len(loadErrors) > 0 {
		// Log warnings for optional packages that failed to load
		// In production, this should use a proper logger
		for _, e := range loadErrors {
			fmt.Fprintf(os.Stderr, "Warning: %s\n", e)
		}
	}

	return packages, nil
}

// ListPackages returns all available packages in the cache.
func (l *Loader) ListPackages() ([]string, error) {
	entries, err := os.ReadDir(l.basePath)
	if err != nil {
		return nil, err
	}

	var packages []string
	for _, entry := range entries {
		if entry.IsDir() && strings.Contains(entry.Name(), "#") {
			packages = append(packages, entry.Name())
		}
	}
	return packages, nil
}

// ParsePackageSpec parses "name#version" into separate components.
func ParsePackageSpec(spec string) (name, version string) {
	parts := strings.SplitN(spec, "#", 2)
	if len(parts) == 2 {
		return parts[0], parts[1]
	}
	return spec, ""
}

// LoadFromTgz loads a FHIR package from a local .tgz file.
// The package is extracted to a temporary directory and loaded.
func (l *Loader) LoadFromTgz(tgzPath string) (*Package, error) {
	// Open the .tgz file
	file, err := os.Open(tgzPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open tgz file: %w", err)
	}
	defer func() {
		_ = file.Close()
	}()

	return l.loadFromTgzReader(file, tgzPath)
}

// LoadFromURL loads a FHIR package from a remote URL pointing to a .tgz file.
// The package is downloaded to a temporary location and loaded. Its errors and the package's Path
// show the URL's scheme, host and path only: the rest of it may carry credentials.
func (l *Loader) LoadFromURL(rawURL string) (*Package, error) {
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		// La URL no se puede separar de sus credenciales: no se muestra nada de ella.
		return nil, &hiddenURLError{message: "invalid package URL", cause: withoutURL(err)}
	}
	shown := (&url.URL{Scheme: u.Scheme, Host: u.Host, Path: u.Path, RawPath: u.RawPath}).String()
	pkg, err := l.download(rawURL, shown)
	if err != nil {
		return nil, fmt.Errorf("failed to load package from %s: %w", shown, err)
	}
	return pkg, nil
}

// hiddenURLError es un error sobre una URL que no se muestra: su texto no la lleva, y Unwrap da la causa.
type hiddenURLError struct {
	message string
	cause   error
}

func (e *hiddenURLError) Error() string { return e.message }

func (e *hiddenURLError) Unwrap() error { return e.cause }

// withoutURL es la causa de un *url.Error, cuyo texto repite la URL con su query; cualquier otro error
// queda igual.
func withoutURL(err error) error {
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return urlErr.Err
	}
	return err
}

// requestFailure es la causa de un error de http.Client que se puede mostrar. Solo se muestran las de la conexión, que
// nombran el host: otras repiten la cabecera Location de una redirección, que puede ser una URL firmada.
func requestFailure(err error) error {
	cause := withoutURL(err)
	var connection *net.OpError
	var certificate *tls.CertificateVerificationError
	message := "request failed"
	switch { // el texto del error propio, no el de quien lo envuelva
	case errors.As(cause, &connection):
		message = connection.Error()
	case errors.As(cause, &certificate):
		message = certificate.Error()
	}
	return &hiddenURLError{message: message, cause: cause}
}

// download descarga y carga el paquete de rawURL; source es la URL que se puede mostrar.
func (l *Loader) download(rawURL, source string) (*Package, error) {
	// Download the .tgz file
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, rawURL, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", withoutURL(err))
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to download package: %w", requestFailure(err))
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to download package: HTTP %d", resp.StatusCode)
	}

	return l.loadFromTgzReader(resp.Body, source)
}

// loadFromTgzReader loads a package from a gzipped tar reader.
func (l *Loader) loadFromTgzReader(reader io.Reader, source string) (*Package, error) {
	// Create gzip reader
	gzReader, err := gzip.NewReader(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to create gzip reader: %w", err)
	}
	defer func() {
		_ = gzReader.Close()
	}()

	// Create tar reader
	tarReader := tar.NewReader(gzReader)

	pkg := &Package{
		Resources: make(map[string]json.RawMessage),
	}

	var manifestData []byte

	// Extract and process files
	for {
		header, err := tarReader.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to read tar entry: %w", err)
		}

		// Skip directories
		if header.Typeflag == tar.TypeDir {
			continue
		}

		// Normalize path (remove leading "package/" if present)
		name := strings.TrimPrefix(strings.TrimPrefix(header.Name, "./"), "package/")

		// Skip non-JSON files (except package.json)
		if !strings.HasSuffix(name, ".json") {
			continue
		}

		// Read file content
		data, err := io.ReadAll(tarReader)
		if err != nil {
			if name != manifestFile && name != indexFile {
				pkg.Unreadable = append(pkg.Unreadable, UnreadableResource{Name: "package/" + name, Err: err})
			}
			continue
		}

		// Handle package.json specially
		if name == manifestFile {
			manifestData = data
			continue
		}
		pkg.addTgzFile(name, data)
	}

	// El fin del tar no es el del gzip: se lee hasta el final para comprobar su suma. Lo que siga al gzip y no sea otro
	// se ignora, como hacen gzip y tar.
	if _, err := io.Copy(io.Discard, gzReader); err != nil && !errors.Is(err, gzip.ErrHeader) { //nolint:gosec // G110: el paquete ya se leyó entero
		return nil, fmt.Errorf("failed to read gzip data: %w", err)
	}

	// Parse manifest
	if manifestData == nil {
		return nil, fmt.Errorf("package.json not found in %s", source)
	}

	var manifest PackageManifest
	if err := json.Unmarshal(manifestData, &manifest); err != nil {
		return nil, fmt.Errorf("failed to parse package manifest: %w", err)
	}

	pkg.Name = manifest.Name
	pkg.Version = manifest.Version
	pkg.FHIRVersion = manifest.FHIRVersion
	pkg.FHIRVersions = manifest.FHIRVersions
	pkg.Type = manifest.Type
	pkg.Canonical = manifest.Canonical
	pkg.Dependencies = manifest.Dependencies
	pkg.Path = source

	return pkg, nil
}

// addTgzFile adds a file of a package's .tgz, at name within its package folder: the package
// folder's resources, and the definitions of its example folder, as a package of the cache is
// opened (OpenPackage); no other folder's.
func (p *Package) addTgzFile(name string, data []byte) {
	if dir, file := path.Split(name); dir != "" {
		if dir == exampleFolder+"/" && file != indexFile {
			p.addExample("package/"+name, data)
		}
		return
	}
	if name == indexFile {
		return
	}
	p.addResource("package/"+name, data)
}

// LoadFromTgzData loads a FHIR package from .tgz bytes in memory.
// Useful for packages embedded in the binary via //go:embed.
func (l *Loader) LoadFromTgzData(data []byte) (*Package, error) {
	return l.loadFromTgzReader(bytes.NewReader(data), "memory")
}

// LoadFromEmbeddedData loads multiple FHIR packages from embedded .tgz data.
func (l *Loader) LoadFromEmbeddedData(data [][]byte) ([]*Package, error) {
	packages := make([]*Package, 0, len(data))
	for i, d := range data {
		pkg, err := l.LoadFromTgzData(d)
		if err != nil {
			return nil, fmt.Errorf("failed to load embedded package %d: %w", i, err)
		}
		packages = append(packages, pkg)
	}
	return packages, nil
}

// LoadFromResources creates a Package from individual conformance resource JSON bytes.
// Each entry should be a valid JSON FHIR conformance resource
// (StructureDefinition, ValueSet, CodeSystem, etc.).
//
// The resulting package carries the placeholder name/version "custom"/"0.0.0".
// Use LoadFromResourcesWithMeta to preserve real IG package metadata so that
// Registry.GetProfilesByPackage and ValidateWithIG can scope by IG.
func (l *Loader) LoadFromResources(resources [][]byte) (*Package, error) {
	return l.LoadFromResourcesWithMeta("custom", "0.0.0", resources)
}

// LoadFromResourcesWithMeta is LoadFromResources with explicit package name and
// version. Use this when conformance resources originate from a known IG so that
// PackageID is preserved (e.g., "hl7.fhir.us.core#6.1.0") for IG-scoped lookups.
func (l *Loader) LoadFromResourcesWithMeta(name, version string, resources [][]byte) (*Package, error) {
	pkg := &Package{
		Name:      name,
		Version:   version,
		Path:      "memory",
		Resources: make(map[string]json.RawMessage, len(resources)),
	}

	for i, data := range resources {
		pkg.addResource(fmt.Sprintf("resource[%d]", i), data)
	}

	return pkg, nil
}

// read decide si data, el archivo name del paquete, es un recurso FHIR legible: JSON válido, un objeto,
// sin nombres repetidos (json.html: «Property names SHALL be unique»), con id y url, si están, strings
// (json.html: «properties never have null values») y con un resourceType string no vacío; es lo que HL7
// no ignora al cargar. Devuelve su identidad y sus bytes sin el BOM inicial (RFC 8259 §8.1), que son los
// que se guardan. Si no es legible, lo agrega a Unreadable.
func (p *Package) read(name string, data []byte) (jsonsource.Identity, []byte, bool) {
	data = jsonsource.TrimBOM(data)
	var id jsonsource.Identity
	var err error
	switch {
	case !json.Valid(data):
		// El error es el de Unmarshal, no el de un Decoder, que lee solo el primer valor y no ve lo que sigue.
		err = json.Unmarshal(data, new(json.RawMessage))
	case !isObject(data):
		err = errors.New("not a JSON object")
	default:
		id = jsonsource.Identify(data)
		switch {
		case id.HasDuplicate:
			err = fmt.Errorf("duplicate property name %q", id.Duplicate)
		case id.BadMember != "":
			err = fmt.Errorf("%s is not a JSON string", id.BadMember)
		case id.ResourceType == "":
			err = errors.New("no resourceType")
		}
	}
	if err != nil {
		p.Unreadable = append(p.Unreadable, UnreadableResource{Name: name, Err: err})
		return id, nil, false
	}
	return id, data, true
}

// isObject dice si el primer valor de data, que es JSON válido, es un objeto.
func isObject(data []byte) bool {
	data = bytes.TrimLeft(data, " \t\r\n")
	return len(data) > 0 && data[0] == '{'
}

// addResource lee data, el archivo name del paquete, y lo guarda por su URL y por «tipo/id»; los dos
// comparten los mismos bytes, que EachResource visita una vez.
func (p *Package) addResource(name string, data []byte) {
	id, data, ok := p.read(name, data)
	if !ok {
		return
	}
	if id.URL != "" {
		p.Resources[id.URL] = data
	}
	if id.ID != "" {
		p.Resources[id.ResourceType+"/"+id.ID] = data
	}
}
