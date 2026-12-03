package loader

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Los archivos de testdata/unreadable son las sondas de docs/plans/evidence/2026-12-02-loader-unreadable/probes
// (bytes tal como los genera mk.py). Lo que se espera de cada una sale de HL7 7.0.8 (summary-hl7.txt: ignora, con
// «ignored due to error», sd-broken, sd-dup-url y los x-*) y de las normas:
//   - RFC 8259 §8.1: un BOM al inicio se puede ignorar; en otra posición no es JSON válido (U+FEFF entre
//     tokens). HL7 quita todo U+FEFF y carga sd-bom-inside; gofhir lo rechaza a propósito (diferencia declarada).
//   - RFC 8259 §2: el texto vacío o solo el BOM no es un texto JSON; json.html: «Property names SHALL be unique».
//   - Un recurso es un objeto con resourceType string (json.html): null, arreglo, escalar, {}, resourceType
//     nulo o numérico no lo son.

const probeDir = "testdata/unreadable"

// readableProbe es un archivo que se lee: el id y la url que tiene el archivo (vacíos si no tiene ese miembro,
// con los nombres exactos: «Property names are case-sensitive», json.html) y el id con que lo nombra el índice.
type readableProbe struct{ id, url, index string }

const probeURLBase = "http://example.org/fhir/StructureDefinition/"

func lqProbe(stem string, hasID, hasURL bool) readableProbe {
	p := readableProbe{index: stem}
	if hasID {
		p.id = stem
	}
	if hasURL {
		p.url = probeURLBase + stem
	}
	return p
}

// readableProbes son los archivos que se leen; unreadableProbes los que no. Los lq-* son las sondas de
// probes2 (docs/plans/2026-12-02-loader-unreadable.md, §13.2, columna v4): ilegibles lq-rt-case, lq-id-null,
// lq-url-null, lq-id-object, lq-id-number, lq-url-number, lq-rt-empty, lq-dup-nested y lq-dup-escaped; el resto
// se lee, y de lq-id-case (ID), lq-url-case (URL) y lq-dup-case (url y URL) solo cuenta el miembro exacto.
var (
	readableProbes = map[string]readableProbe{
		"sd-plain.json":         {id: "lp-plain", url: probeURLBase + "lp-plain", index: "lp-plain"},
		"sd-bom.json":           {id: "lp-bom", url: probeURLBase + "lp-bom", index: "lp-bom"},
		"sd-bom-in-string.json": {id: "lp-bom-in-string", url: probeURLBase + "lp-bom-in-string", index: "lp-bom-in-string"},
		"lq-plain.json":         lqProbe("lq-plain", true, true),
		"lq-no-id.json":         lqProbe("lq-no-id", false, true),
		"lq-id-case.json":       lqProbe("lq-id-case", false, true),  // «ID» no es «id»
		"lq-url-case.json":      lqProbe("lq-url-case", true, false), // «URL» no es «url»
		"lq-dup-case.json":      lqProbe("lq-dup-case", true, true),  // «url» y «URL» son dos nombres
		"lq-rt-escaped.json":    lqProbe("lq-rt-escaped", true, true),
		"lq-url-escaped.json":   lqProbe("lq-url-escaped", true, true),
	}
	unreadableProbes = []string{
		"sd-broken.json", "sd-bom-inside.json", "sd-dup-url.json", "x-empty.json", "x-bom-only.json",
		"x-null.json", "x-array.json", "x-scalar.json", "x-obj-empty.json", "x-rt-null.json", "x-rt-number.json",
		"lq-rt-case.json", "lq-id-null.json", "lq-url-null.json", "lq-id-object.json", "lq-id-number.json",
		"lq-url-number.json", "lq-rt-empty.json", "lq-dup-nested.json", "lq-dup-escaped.json",
	}
)

func probeFiles(t *testing.T) map[string][]byte {
	t.Helper()
	files := map[string][]byte{}
	for name := range readableProbes {
		files[name] = readProbe(t, name)
	}
	for _, name := range unreadableProbes {
		files[name] = readProbe(t, name)
	}
	return files
}

func readProbe(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(probeDir, name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// probePath es una ruta de carga: construye el paquete con los archivos dados.
type probePath struct {
	name       string
	prefix     string // el nombre del archivo en Unreadable, antes del archivo
	exampleK   bool   // los recursos se guardan como example/tipo/id (solo por tipo/id)
	indexed    bool   // el tipo/id es el del índice
	exampleKey string // prefijo de la clave de la ruta por índice ("example/" o "")
	urlKeyed   bool   // además de tipo/id, se guarda por URL
	dangling   bool   // se puede poner un archivo ilegible (enlace roto)
	build      func(t *testing.T, files map[string][]byte, dangling bool) *Package
}

func indexOf(files map[string][]byte, dangling bool) map[string]string {
	ids := map[string]string{}
	for name := range files {
		ids[name] = strings.TrimSuffix(name, ".json")
		if probe, ok := readableProbes[name]; ok {
			ids[name] = probe.index
		}
	}
	if dangling {
		ids["dangling.json"] = "dangling"
	}
	return ids
}

func indexJSON(t *testing.T, ids map[string]string) []byte {
	t.Helper()
	type file struct {
		Filename     string `json:"filename"`
		ResourceType string `json:"resourceType"`
		ID           string `json:"id"`
	}
	index := struct {
		IndexVersion int    `json:"index-version"`
		Files        []file `json:"files"`
	}{IndexVersion: 2}
	for name, id := range ids {
		index.Files = append(index.Files, file{name, "StructureDefinition", id})
	}
	slices.SortFunc(index.Files, func(a, b file) int { return strings.Compare(a.Filename, b.Filename) })
	data, err := json.Marshal(index)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// writeFolder escribe files en dir y, con dangling, un enlace roto «dangling.json»; con indexed, su .index.json.
func writeFolder(t *testing.T, dir string, files map[string][]byte, dangling, indexed bool) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if dangling {
		if err := os.Symlink(filepath.Join(dir, "no-such-file.json"), filepath.Join(dir, "dangling.json")); err != nil {
			t.Fatal(err)
		}
	}
	if indexed {
		if err := os.WriteFile(filepath.Join(dir, indexFile), indexJSON(t, indexOf(files, dangling)), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// cachePackage escribe un paquete del caché con los archivos en package/ o en package/example/.
func cachePackage(t *testing.T, files map[string][]byte, dangling, example, indexed bool) *Loader {
	t.Helper()
	cache := t.TempDir()
	dir := filepath.Join(cache, "acme#1.0.0", "package")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	manifest := `{"name":"acme","version":"1.0.0","type":"IG","canonical":"http://example.org","fhirVersions":["4.0.1"]}`
	if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	if example {
		// El paquete tiene su índice (vacío de definiciones) para que OpenPackage lo abra por el índice.
		writeFolder(t, dir, nil, false, false)
		if err := os.WriteFile(filepath.Join(dir, indexFile), indexJSON(t, nil), 0o600); err != nil {
			t.Fatal(err)
		}
		writeFolder(t, filepath.Join(dir, exampleFolder), files, dangling, indexed)
	} else {
		writeFolder(t, dir, files, dangling, indexed)
	}
	return NewLoader(cache)
}

func mustPackage(t *testing.T) func(*Package, error) *Package {
	return func(p *Package, err error) *Package {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
}

func tgzBytes(t *testing.T, folder string, files map[string][]byte) []byte {
	t.Helper()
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
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		add("package/"+folder+name, files[name])
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func sortedNames(files map[string][]byte) []string {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

func probePaths() []probePath {
	return []probePath{
		{name: "LoadPackage", prefix: "package/", urlKeyed: true, dangling: true,
			build: func(t *testing.T, files map[string][]byte, dangling bool) *Package {
				return mustPackage(t)(cachePackage(t, files, dangling, false, false).LoadPackage("acme", "1.0.0"))
			}},
		{name: "LoadPackage examples", prefix: "package/example/", exampleK: true, dangling: true,
			build: func(t *testing.T, files map[string][]byte, dangling bool) *Package {
				return mustPackage(t)(cachePackage(t, files, dangling, true, false).LoadPackage("acme", "1.0.0"))
			}},
		{name: "OpenPackage examples without index", prefix: "package/example/", exampleK: true, dangling: true,
			build: func(t *testing.T, files map[string][]byte, dangling bool) *Package {
				return mustPackage(t)(cachePackage(t, files, dangling, true, false).OpenPackage("acme", "1.0.0"))
			}},
		{name: "OpenPackage indexed", prefix: "package/", dangling: true, indexed: true,
			build: func(t *testing.T, files map[string][]byte, dangling bool) *Package {
				return mustPackage(t)(cachePackage(t, files, dangling, false, true).OpenPackage("acme", "1.0.0"))
			}},
		{name: "OpenPackage indexed examples", prefix: "package/example/", exampleK: true, dangling: true, indexed: true, exampleKey: "example/",
			build: func(t *testing.T, files map[string][]byte, dangling bool) *Package {
				return mustPackage(t)(cachePackage(t, files, dangling, true, true).OpenPackage("acme", "1.0.0"))
			}},
		{name: "LoadFromTgzData", prefix: "package/", urlKeyed: true,
			build: func(t *testing.T, files map[string][]byte, _ bool) *Package {
				return mustPackage(t)(NewLoader(t.TempDir()).LoadFromTgzData(tgzBytes(t, "", files)))
			}},
		{name: "LoadFromTgzData examples", prefix: "package/example/", exampleK: true,
			build: func(t *testing.T, files map[string][]byte, _ bool) *Package {
				return mustPackage(t)(NewLoader(t.TempDir()).LoadFromTgzData(tgzBytes(t, "example/", files)))
			}},
		{name: "LoadFromResourcesWithMeta", prefix: "resource", urlKeyed: true,
			build: func(t *testing.T, files map[string][]byte, _ bool) *Package {
				resources := make([][]byte, 0, len(files))
				for _, name := range sortedNames(files) {
					resources = append(resources, files[name])
				}
				return mustPackage(t)(NewLoader(t.TempDir()).LoadFromResourcesWithMeta("acme", "1.0.0", resources))
			}},
	}
}

// wantName es el nombre con que Unreadable informa el archivo name: «package/…» dentro del paquete (su
// carpeta example incluida), y «resource[i]» (i, su posición en el slice, que es el orden de los nombres) en memoria.
func wantName(p probePath, files map[string][]byte, name string) string {
	if p.prefix != "resource" {
		return p.prefix + name
	}
	return "resource[" + itoa(slices.Index(sortedNames(files), name)) + "]"
}

func itoa(i int) string {
	b, _ := json.Marshal(i)
	return string(b)
}

// Cada ruta de carga guarda los legibles (el BOM recortado, el U+FEFF de un string intacto), informa los
// ilegibles con su nombre y su error, y nada más.
func TestUnreadableResourcesEveryPath(t *testing.T) {
	for _, p := range probePaths() {
		t.Run(p.name, func(t *testing.T) {
			files := probeFiles(t)
			pkg := p.build(t, files, false)

			want := map[string]bool{}
			for _, name := range unreadableProbes {
				want[wantName(p, files, name)] = true
			}
			got := map[string]bool{}
			for _, u := range pkg.Unreadable {
				if u.Err == nil {
					t.Errorf("%s: Unreadable with a nil Err", u.Name)
				}
				if got[u.Name] {
					t.Errorf("%s reported twice", u.Name)
				}
				got[u.Name] = true
			}
			for name := range want {
				if !got[name] {
					t.Errorf("%s not in Unreadable (got %v)", name, got)
				}
			}
			for name := range got {
				if !want[name] {
					t.Errorf("%s is in Unreadable, but HL7 and the RFC read it", name)
				}
			}

			wantKeys := map[string]bool{}
			for name, probe := range readableProbes {
				data := bytes.TrimPrefix(files[name], []byte{0xEF, 0xBB, 0xBF})
				var keys []string
				switch {
				case p.indexed:
					// la ruta por índice guarda por el tipo/id del índice, sea cual sea el del archivo
					keys = []string{p.exampleKey + "StructureDefinition/" + probe.index}
				case p.exampleK:
					// un ejemplo sin id con url se guarda por su archivo (plan §14.1, punto 6); sin ninguno, se descarta
					switch {
					case probe.id != "":
						keys = []string{"example/StructureDefinition/" + probe.id}
					case probe.url != "":
						keys = []string{"example/" + p.prefix + name}
					}
				default:
					if probe.id != "" {
						keys = append(keys, "StructureDefinition/"+probe.id)
					}
					if probe.url != "" && p.urlKeyed {
						keys = append(keys, probe.url)
					}
				}
				if len(keys) == 0 {
					t.Fatalf("%s: the case expects no key", name)
				}
				for _, k := range keys {
					wantKeys[k] = true
					if got := pkg.Resources[k]; !bytes.Equal(got, data) {
						t.Errorf("%s: %s stored as %q, want %q (BOM trimmed, string contents kept)", name, k, got, data)
					}
				}
			}
			for k := range pkg.Resources {
				if !wantKeys[k] {
					t.Errorf("unexpected resource %s", k)
				}
			}
			pkg.EachResource(func(_ json.RawMessage, example bool) {
				if example != p.exampleK {
					t.Errorf("EachResource marked a resource as example = %v, want %v", example, p.exampleK)
				}
			})
			visits := 0
			pkg.Each(func(json.RawMessage) { visits++ })
			if visits != len(readableProbes) {
				t.Errorf("Each visited %d resources, want %d (one per resource, whatever its keys)", visits, len(readableProbes))
			}
		})
	}
}

// Un archivo que no se puede leer (enlace roto) queda en Unreadable con su error, y la carga sigue, en cada ruta
// de archivos; openIndexed hoy aborta la carga entera.
func TestUnreadableFileCannotBeRead(t *testing.T) {
	for _, p := range probePaths() {
		if !p.dangling {
			continue
		}
		t.Run(p.name, func(t *testing.T) {
			files := map[string][]byte{"sd-plain.json": readProbe(t, "sd-plain.json")}
			pkg := p.build(t, files, true)
			if len(pkg.Unreadable) != 1 || pkg.Unreadable[0].Name != p.prefix+"dangling.json" || pkg.Unreadable[0].Err == nil {
				t.Errorf("Unreadable = %v, want only %sdangling.json with an error", pkg.Unreadable, p.prefix)
			}
			key := "StructureDefinition/lp-plain"
			if p.exampleK {
				key = "example/" + key
			}
			if pkg.Resources[key] == nil {
				t.Errorf("sd-plain was not loaded after the unreadable file: %v", keys(pkg.Resources))
			}
		})
	}
}

// Un recurso con BOM, con URL y con tipo/id, se guarda una vez (bytes compartidos entre sus dos claves): Each y
// EachResource lo visitan una sola vez.
func TestBOMResourceVisitedOnce(t *testing.T) {
	data := readProbe(t, "sd-bom.json")
	pkg, err := NewLoader(t.TempDir()).LoadFromResourcesWithMeta("acme", "1.0.0", [][]byte{data})
	if err != nil {
		t.Fatal(err)
	}
	if len(pkg.Resources) != 2 {
		t.Fatalf("keys %v, want its URL and its type/id", keys(pkg.Resources))
	}
	each, eachResource := 0, 0
	pkg.Each(func(d json.RawMessage) {
		each++
		if bytes.HasPrefix(d, []byte{0xEF, 0xBB, 0xBF}) {
			t.Error("Each gives the BOM")
		}
	})
	pkg.EachResource(func(json.RawMessage, bool) { eachResource++ })
	if each != 1 || eachResource != 1 {
		t.Errorf("Each visited %d times, EachResource %d, want once", each, eachResource)
	}
}

// El Read de un diferido con BOM devuelve los bytes sin él; un diferido ilegible no se informa (su aviso es
// un incremento aparte).
func TestDeferredReadTrimsBOM(t *testing.T) {
	vs := `{"resourceType":"ValueSet","id":"vs","url":"http://example.org/vs"}`
	files := map[string][]byte{
		"ValueSet-vs.json":     append([]byte{0xEF, 0xBB, 0xBF}, vs...),
		"ValueSet-broken.json": []byte(`{"resourceType":"ValueSet",`),
	}
	cache := t.TempDir()
	dir := filepath.Join(cache, "acme#1.0.0", "package")
	writeFolder(t, dir, files, false, false)
	manifest := `{"name":"acme","version":"1.0.0","type":"IG","canonical":"http://example.org","fhirVersions":["4.0.1"]}`
	index := `{"index-version":2,"files":[{"filename":"ValueSet-vs.json","resourceType":"ValueSet","id":"vs","url":"http://example.org/vs"},` +
		`{"filename":"ValueSet-broken.json","resourceType":"ValueSet","id":"broken","url":"http://example.org/broken"}]}`
	for name, content := range map[string]string{"package.json": manifest, indexFile: index} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	pkg, err := NewLoader(cache).OpenPackage("acme", "1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	if len(pkg.Unreadable) != 0 {
		t.Errorf("Unreadable = %v, want none: deferred resources are not reported", pkg.Unreadable)
	}
	for _, d := range pkg.Deferred {
		if d.ID != "vs" {
			continue
		}
		data, err := d.Read()
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != vs {
			t.Errorf("Read = %q, want %q", data, vs)
		}
		return
	}
	t.Fatal("deferred ValueSet/vs missing")
}

// Un archivo con un valor más después del primero ({…} {} o {…}x) no es JSON: queda ilegible con su error
// (json.Unmarshal lo da; un json.Decoder lee solo el primer valor y daría nil), en cada ruta.
func TestUnreadableTrailingValue(t *testing.T) {
	const sd = `{"resourceType":"StructureDefinition","id":"a"}`
	for _, tail := range []string{" {}", "x", " 1", "\n[]", "}", ","} {
		files := map[string][]byte{"trailing.json": []byte(sd + tail)}
		for _, p := range probePaths() {
			t.Run(p.name+" "+strings.TrimSpace(tail), func(t *testing.T) {
				pkg := p.build(t, files, false)
				if len(pkg.Unreadable) != 1 || pkg.Unreadable[0].Err == nil || pkg.Unreadable[0].Name != wantName(p, files, "trailing.json") {
					t.Fatalf("Unreadable = %v, want only %s, with an error", pkg.Unreadable, wantName(p, files, "trailing.json"))
				}
				if len(pkg.Resources) != 0 {
					t.Errorf("resources %v, want none", keys(pkg.Resources))
				}
			})
		}
	}
}

// exampleBuild arma un paquete con los archivos en su carpeta example, por las rutas de ejemplos sin índice: el
// caché (LoadPackage y OpenPackage) y el .tgz.
func exampleBuilds() map[string]func(t *testing.T, files map[string][]byte) *Package {
	return map[string]func(t *testing.T, files map[string][]byte) *Package{
		"LoadPackage": func(t *testing.T, files map[string][]byte) *Package {
			return mustPackage(t)(cachePackage(t, files, false, true, false).LoadPackage("acme", "1.0.0"))
		},
		"OpenPackage": func(t *testing.T, files map[string][]byte) *Package {
			return mustPackage(t)(cachePackage(t, files, false, true, false).OpenPackage("acme", "1.0.0"))
		},
		"LoadFromTgzData": func(t *testing.T, files map[string][]byte) *Package {
			return mustPackage(t)(NewLoader(t.TempDir()).LoadFromTgzData(tgzBytes(t, "example/", files)))
		},
	}
}

// Un ejemplo sin id pero con url se guarda por su archivo, «example/package/example/<archivo>» (plan §14.1,
// punto 6; no por su url): dos ediciones (version) de la misma url quedan las dos, en cualquier orden de inserción (el
// orden es el de los nombres de archivo). Un ejemplo con ni id ni url no tiene identidad y se descarta, sin error.
func TestExamplesWithoutIDAreKeptByFile(t *testing.T) {
	const url = "http://example.org/fhir/StructureDefinition/shared"
	v1 := []byte(`{"resourceType":"StructureDefinition","url":"` + url + `","version":"1","name":"V1"}`)
	v2 := []byte(`{"resourceType":"StructureDefinition","url":"` + url + `","version":"2","name":"V2"}`)
	bare := []byte(`{"resourceType":"StructureDefinition","name":"Bare"}`)
	for name, build := range exampleBuilds() {
		for _, order := range []struct{ first, second string }{{"a.json", "b.json"}, {"b.json", "a.json"}} {
			t.Run(name+" v1 in "+order.first, func(t *testing.T) {
				pkg := build(t, map[string][]byte{order.first: v1, order.second: v2, "bare.json": bare})
				if len(pkg.Unreadable) != 0 {
					t.Errorf("Unreadable = %v, want none", pkg.Unreadable)
				}
				want := map[string][]byte{
					"example/package/example/" + order.first:  v1,
					"example/package/example/" + order.second: v2,
				}
				for k, data := range want {
					if got := pkg.Resources[k]; !bytes.Equal(got, data) {
						t.Errorf("%s = %q, want %q", k, got, data)
					}
				}
				if len(pkg.Resources) != len(want) {
					t.Errorf("keys %v, want %d (the example with neither id nor url is dropped)", keys(pkg.Resources), len(want))
				}
				visited := 0
				pkg.EachResource(func(_ json.RawMessage, example bool) {
					visited++
					if !example {
						t.Error("EachResource did not mark an example")
					}
				})
				if visited != 2 {
					t.Errorf("EachResource visited %d, want 2", visited)
				}
			})
		}
	}
}

// Un ejemplo sin id con url «StructureDefinition/x» junto al ejemplo de id «x»: los dos quedan (la clave de
// archivo no choca con «example/tipo/id»), en los dos órdenes de inserción.
func TestExampleWithoutIDDoesNotCollideWithTypeID(t *testing.T) {
	withID := []byte(`{"resourceType":"StructureDefinition","id":"x","url":"http://example.org/x","name":"WithID"}`)
	noID := []byte(`{"resourceType":"StructureDefinition","url":"StructureDefinition/x","name":"NoID"}`)
	for name, build := range exampleBuilds() {
		for _, order := range []struct{ withID, noID string }{{"a.json", "b.json"}, {"b.json", "a.json"}} {
			t.Run(name+" id in "+order.withID, func(t *testing.T) {
				pkg := build(t, map[string][]byte{order.withID: withID, order.noID: noID})
				if got := pkg.Resources["example/StructureDefinition/x"]; !bytes.Equal(got, withID) {
					t.Errorf("example/StructureDefinition/x = %q, want the example with id x", got)
				}
				if got := pkg.Resources["example/package/example/"+order.noID]; !bytes.Equal(got, noID) {
					t.Errorf("the example with no id = %q, want %q", got, noID)
				}
				if len(pkg.Resources) != 2 {
					t.Errorf("keys %v, want the two examples", keys(pkg.Resources))
				}
				visited := 0
				pkg.EachResource(func(json.RawMessage, bool) { visited++ })
				if visited != 2 {
					t.Errorf("EachResource visited %d, want 2", visited)
				}
			})
		}
	}
}

// Un nombre vacío repetido también es un nombre repetido (json.html, R4 §2.6.2: «Property names SHALL be
// unique»), en la raíz y anidado: el recurso es ilegible aunque el nombre sea "".
func TestUnreadableEmptyNameRepeated(t *testing.T) {
	for _, src := range []string{
		`{"resourceType":"StructureDefinition","id":"e1","":1,"":2}`,
		`{"resourceType":"StructureDefinition","id":"e2","a":{"":1,"":2}}`,
	} {
		pkg, err := NewLoader("").LoadFromResources([][]byte{[]byte(src)})
		if err != nil {
			t.Fatal(err)
		}
		if len(pkg.Unreadable) != 1 || pkg.Unreadable[0].Err == nil || len(pkg.Resources) != 0 {
			t.Errorf("%s: Unreadable %v, Resources %d; want one entry with its error and no resource", src, pkg.Unreadable, len(pkg.Resources))
		}
	}
}

// Con índice, dos ejemplos sin id con la misma url y distinta version también quedan los dos, por su archivo
// (plan §14.1, punto 6; code review de v6, ronda 1, hallazgo 1).
func TestIndexedExamplesWithoutIDAreKeptByFile(t *testing.T) {
	files := map[string][]byte{
		"a.json": []byte(`{"resourceType":"StructureDefinition","url":"http://example.org/shared","version":"1"}`),
		"b.json": []byte(`{"resourceType":"StructureDefinition","url":"http://example.org/shared","version":"2"}`),
	}
	l := cachePackage(t, files, false, true, true)
	dir := filepath.Join(l.packageDir("acme", "1.0.0"), "package", "example")
	index := `{"index-version":2,"files":[` +
		`{"filename":"a.json","resourceType":"StructureDefinition","url":"http://example.org/shared","version":"1"},` +
		`{"filename":"b.json","resourceType":"StructureDefinition","url":"http://example.org/shared","version":"2"}]}`
	if err := os.WriteFile(filepath.Join(dir, indexFile), []byte(index), 0o600); err != nil {
		t.Fatal(err)
	}
	p := mustPackage(t)(l.OpenPackage("acme", "1.0.0"))
	want := []string{"example/package/example/a.json", "example/package/example/b.json"}
	if got := slices.Sorted(maps.Keys(p.Resources)); !slices.Equal(got, want) {
		t.Errorf("keys %v, want %v (Unreadable %v)", got, want, p.Unreadable)
	}
}
