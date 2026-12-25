package structural

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	"github.com/gofhir/validator/v2/internal/testfhir"
	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/loader"
	"github.com/gofhir/validator/v2/pkg/registry"
)

// Plan docs/plans/2026-12-10-ele1-unknown-only.md, opción B (§19, §23.12–§23.17): lo que cuelga de un elemento con contentReference se
// sigue como en main 130aabf6: un salto, por el contentRefPath del elemento, en la misma definición; las propiedades desconocidas de
// ahí se informan (la fase estructural, sobre el modelo) y NUNCA se quitan, ni del mapa ni del gemelo exacto. El juicio de la
// referencia entre definiciones, en cadena, por slices y por nodo, queda para un incremento posterior. Las definiciones son las de
// pkg/validator/testdata/content-reference (modelos lógicos: una especialización puede definir elementos nuevos, un perfil no).

const (
	crefDir = "../validator/testdata/content-reference"
	// Los destinos de la ronda 4 del plan (r4Dir): un BackboneElement sin hijos y un elemento con dos slices cuyo `detail` difiere.
	r4Dir   = "../validator/testdata/content-reference-r4"
	r4URL   = "http://example.org/fhir/StructureDefinition/"
	crefURL = "http://example.org/fhir/StructureDefinition/cref-chain"
)

var (
	crefOnce sync.Once
	crefReg  *registry.Registry
	errCref  error
)

// latePatientURL es un perfil diferencial de Patient, sin snapshot hasta que alguien llama a EnsureSnapshot: el destino de `late`.
const latePatientURL = "http://example.org/fhir/StructureDefinition/late-patient"

// crefRegistry es el registro de todas las pruebas de contentReference (las de este archivo y las generadas), armado una vez por
// binario de test (ver newCrefRegistry). Las pruebas que lo mutan (EnsureSnapshot) trabajan sobre crefRegistry(t).Clone(), no
// sobre este: así no dependen del orden, de -shuffle ni de -count (el registro vive todo el binario). Si no se arma, todo subtest
// falla con el error, sin tocar un registro nulo.
func crefRegistry(t testing.TB) *registry.Registry {
	t.Helper()
	crefOnce.Do(func() { crefReg, errCref = newCrefRegistry(t) })
	if errCref != nil {
		t.Fatal(errCref)
	}
	if crefReg == nil {
		t.Fatal("the cref registry is not loaded")
	}
	return crefReg
}

// newCrefRegistry arma el registro de las pruebas de contentReference: un clon del núcleo R4 que testfhir carga una vez por binario
// (cargarlo cuesta casi todo lo que cuesta una prueba, diez veces más con el detector de carreras), con cref-chain y cref-model, más
// los elementos sintéticos de cref-chain (en el test, no en el JSON compartido): `dangling` y `danglingMany`, una contentReference a una definición que no está cargada y sin
// hijos propios (las demás referencias sin destino de las definiciones traen hijos propios); `viaRoot` -> #CrefChain, la raíz;
// `two` con los slices one y second, que difieren en `detail`, y `viaSecond` -> #CrefChain.two:second; y `late`, a Patient.name de
// late-patient, un perfil diferencial sin snapshot (las pruebas que le dan snapshot, EnsureSnapshot, lo hacen en un clon). Suma
// cref-gen y cref-gen2, que genera genDefinitions para las pruebas de destinos generados.
func newCrefRegistry(t testing.TB) (*registry.Registry, error) {
	t.Helper()
	l := loader.NewLoader(crefDir)
	var defs [][]byte
	for _, name := range []string{"cref-chain", "cref-model"} {
		b, err := os.ReadFile(filepath.Join(crefDir, "StructureDefinition-"+name+".json"))
		if err != nil {
			return nil, err
		}
		if name == "cref-chain" {
			var sd map[string]any
			if err := json.Unmarshal(b, &sd); err != nil {
				return nil, err
			}
			snap := sd["snapshot"].(map[string]any)
			bb := []any{map[string]any{"code": "BackboneElement"}}
			elem := func(id, path, maxCard string, extra map[string]any) map[string]any {
				e := map[string]any{"id": id, "path": path, "min": 0, "max": maxCard}
				for k, v := range extra {
					e[k] = v
				}
				return e
			}
			snap["element"] = append(snap["element"].([]any),
				elem("CrefChain.dangling", "CrefChain.dangling", "1", map[string]any{"contentReference": "http://example.org/missing#X.y"}),
				elem("CrefChain.danglingMany", "CrefChain.danglingMany", "*", map[string]any{"contentReference": "http://example.org/missing#X.y"}),
				elem("CrefChain.viaRoot", "CrefChain.viaRoot", "1", map[string]any{"contentReference": "#CrefChain"}),
				elem("CrefChain.two", "CrefChain.two", "*", map[string]any{"type": bb, "slicing": map[string]any{"rules": "open"}}),
				elem("CrefChain.two:one", "CrefChain.two", "1", map[string]any{"sliceName": "one", "type": bb}),
				elem("CrefChain.two:one.detail", "CrefChain.two.detail", "1", map[string]any{"type": []any{map[string]any{"code": "Quantity"}}}),
				elem("CrefChain.two:one.sub", "CrefChain.two.sub", "1", map[string]any{"type": bb}),
				elem("CrefChain.two:one.sub.c", "CrefChain.two.sub.c", "1", map[string]any{"type": []any{map[string]any{"code": "Quantity"}}}),
				elem("CrefChain.two:second", "CrefChain.two", "1", map[string]any{"sliceName": "second", "type": bb}),
				elem("CrefChain.two:second.detail", "CrefChain.two.detail", "1", map[string]any{"type": []any{map[string]any{"code": "HumanName"}}}),
				elem("CrefChain.two:second.sub", "CrefChain.two.sub", "1", map[string]any{"type": bb}),
				elem("CrefChain.two:second.sub.c", "CrefChain.two.sub.c", "1", map[string]any{"type": []any{map[string]any{"code": "HumanName"}}}),
				elem("CrefChain.viaSub", "CrefChain.viaSub", "1", map[string]any{"contentReference": "#CrefChain.two:second.sub"}),
				elem("CrefChain.deep", "CrefChain.deep", "1", map[string]any{"type": bb}),
				elem("CrefChain.deep.s", "CrefChain.deep.s", "*", map[string]any{"type": bb, "slicing": map[string]any{"rules": "open"}}),
				elem("CrefChain.deep.s.k", "CrefChain.deep.s.k", "1", map[string]any{"type": []any{map[string]any{"code": "Quantity"}}}),
				elem("CrefChain.deep.s:a", "CrefChain.deep.s", "1", map[string]any{"sliceName": "a", "type": bb}),
				elem("CrefChain.deep.s:a.k", "CrefChain.deep.s.k", "1", map[string]any{"type": []any{map[string]any{"code": "HumanName"}}}),
				elem("CrefChain.deep.s:a.j", "CrefChain.deep.s.j", "1", map[string]any{"type": []any{map[string]any{"code": "boolean"}}}),
				elem("CrefChain.viaDeep", "CrefChain.viaDeep", "1", map[string]any{"contentReference": "#CrefChain.deep"}),
				elem("CrefChain.viaSecond", "CrefChain.viaSecond", "1", map[string]any{"contentReference": "#CrefChain.two:second"}),
				elem("CrefChain.late", "CrefChain.late", "1", map[string]any{"contentReference": latePatientURL + "#Patient.name"}),
				// typedSliced (Quantity) con un slice one que declara unit, y viaTyped -> el elemento, no el slice: unit es de Quantity
				elem("CrefChain.typedSliced", "CrefChain.typedSliced", "*", map[string]any{"type": []any{map[string]any{"code": "Quantity"}}, "slicing": map[string]any{"rules": "open"}}),
				elem("CrefChain.typedSliced:one", "CrefChain.typedSliced", "1", map[string]any{"sliceName": "one", "type": []any{map[string]any{"code": "Quantity"}}}),
				elem("CrefChain.typedSliced:one.unit", "CrefChain.typedSliced.unit", "1", map[string]any{"type": []any{map[string]any{"code": "string"}}}),
				elem("CrefChain.viaTyped", "CrefChain.viaTyped", "1", map[string]any{"contentReference": "#CrefChain.typedSliced"}),
				// inherit declara flag; el slice bare y su reslice bare/r no tienen hijos propios y heredan los de su base
				elem("CrefChain.inherit", "CrefChain.inherit", "*", map[string]any{"type": bb, "slicing": map[string]any{"rules": "open"}}),
				elem("CrefChain.inherit.flag", "CrefChain.inherit.flag", "1", map[string]any{"type": []any{map[string]any{"code": "boolean"}}}),
				elem("CrefChain.inherit:bare", "CrefChain.inherit", "1", map[string]any{"sliceName": "bare", "type": bb, "slicing": map[string]any{"rules": "open"}}),
				elem("CrefChain.inherit:bare/r", "CrefChain.inherit", "1", map[string]any{"sliceName": "bare/r", "type": bb}),
				elem("CrefChain.viaBare", "CrefChain.viaBare", "1", map[string]any{"contentReference": "#CrefChain.inherit:bare"}),
				elem("CrefChain.viaReslice", "CrefChain.viaReslice", "1", map[string]any{"contentReference": "#CrefChain.inherit:bare/r"}),
			)
			if b, err = json.Marshal(sd); err != nil {
				return nil, err
			}
		}
		defs = append(defs, b)
	}
	defs = append(defs, []byte(`{"resourceType":"StructureDefinition","url":"`+latePatientURL+`","name":"LatePatient","status":"draft",
	"kind":"resource","abstract":false,"type":"Patient","baseDefinition":"http://hl7.org/fhir/StructureDefinition/Patient","derivation":"constraint",
	"differential":{"element":[{"id":"Patient","path":"Patient"}]}}`))
	gen, err := genDefinitions()
	if err != nil {
		return nil, err
	}
	r4, err := filepath.Glob(filepath.Join(r4Dir, "*.json"))
	if err != nil || len(r4) == 0 {
		return nil, fmt.Errorf("no definitions in %s: %w", r4Dir, err)
	}
	for _, f := range r4 {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		gen = append(gen, b)
	}
	p, err := l.LoadFromResources(append(defs, gen...))
	if err != nil {
		return nil, err
	}
	reg := testfhir.Registry(t, "4.0.1")
	if err := reg.LoadFromPackages([]*loader.Package{p}); err != nil {
		return nil, err
	}
	return reg, nil
}

// normalizeCref normaliza src, una instancia de cref-chain (sin resourceType: es un modelo lógico).
func normalizeCref(t *testing.T, src string) (map[string]any, *Normalized) {
	t.Helper()
	return normalizeCrefWith(t, New(crefRegistry(t)), src)
}

// normalizeCrefWith normaliza src con v, un Validator (y su caché) que el llamador conserva entre llamadas.
func normalizeCrefWith(t *testing.T, v *Validator, src string) (map[string]any, *Normalized) {
	t.Helper()
	sd := v.registry.GetByURL(crefURL)
	if sd == nil || sd.Snapshot == nil {
		t.Fatal("cref-chain is not loaded with a snapshot")
	}
	var data map[string]any
	if err := json.Unmarshal([]byte(src), &data); err != nil {
		t.Fatal(err)
	}
	return data, v.Normalize(data, []byte(src), sd)
}

// Nada de lo que cuelga de un elemento con contentReference se quita: ni lo que el destino de la referencia nombra, ni lo que no es de
// ningún elemento (se informa después, sobre el modelo, como en main). Normalize no informa ninguna desconocida de ahí, y el mapa y el
// gemelo exacto conservan todo lo escrito. Cada fila es una referencia distinta (cadenas, url#id, slices, reslices, ciclos, destinos
// sin cargar): la conducta es la de main en todas.
func TestNormalizeKeepsEverythingUnderAContentReference(t *testing.T) {
	for _, tt := range []struct {
		name, src string
		path      []any
	}{
		{"chain", `{"chainA":{"flag":true}}`, []any{"chainA"}},
		{"chain with an unknown", `{"chainA":{"flag":true,"zz":1}}`, []any{"chainA"}},
		{"chain into another definition", `{"chainOut":{"flag":true}}`, []any{"chainOut"}},
		{"chain into another definition with an unknown", `{"chainOut":{"flag":true,"zz":1}}`, []any{"chainOut"}},
		{"into another definition's typed element", `{"viaModel":[{"value":1}]}`, []any{"viaModel", 0}},
		{"into another definition's typed element with an unknown", `{"viaModel":[{"value":1,"zz":1}]}`, []any{"viaModel", 0}},
		{"slice target", `{"viaSlice":[{"flag":true}]}`, []any{"viaSlice", 0}},
		{"slice target with an unknown", `{"viaSlice":[{"flag":true,"zz":1}]}`, []any{"viaSlice", 0}},
		{"sliced descendant is judged by the unsliced element first", `{"viaDeep":{"s":[{"k":{"value":1}}]}}`, []any{"viaDeep", "s", 0, "k"}},
		{"final hop own children", `{"viaRoot":{"chainC":{"flag":true}}}`, []any{"viaRoot", "chainC"}},
		{"final hop own children with an unknown", `{"viaRoot":{"zz":1}}`, []any{"viaRoot"}},
		{"sibling slice target", `{"viaSecond":{"detail":{"given":["Ada"]}}}`, []any{"viaSecond", "detail"}},
		{"sibling slice target with an unknown of its type", `{"viaSecond":{"detail":{"value":1}}}`, []any{"viaSecond", "detail"}},
		{"target inside a sibling slice", `{"viaSub":{"c":{"given":["Ada"]}}}`, []any{"viaSub", "c"}},
		{"target inside a sibling slice with an unknown of its type", `{"viaSub":{"c":{"value":1}}}`, []any{"viaSub", "c"}},
		{"sliced descendant keeps a slice's child", `{"viaDeep":{"s":[{"j":true}]}}`, []any{"viaDeep", "s", 0}},
		{"typed target with a sliced child declared", `{"viaTyped":{"value":1}}`, []any{"viaTyped"}},
		{"typed target, a child of the type", `{"viaTyped":{"unit":"x"}}`, []any{"viaTyped"}},
		{"typed target with an unknown", `{"viaTyped":{"zz":1}}`, []any{"viaTyped"}},
		{"slice without children inherits", `{"viaBare":{"flag":true}}`, []any{"viaBare"}},
		{"reslice without children inherits", `{"viaReslice":{"flag":true}}`, []any{"viaReslice"}},
		{"slice without children inherits, with an unknown", `{"viaBare":{"flag":true,"zz":1}}`, []any{"viaBare"}},
		{"reslice without children inherits, with an unknown", `{"viaReslice":{"flag":true,"zz":1}}`, []any{"viaReslice"}},
		{"own children first", `{"ownFirst":{"flag":"s"}}`, []any{"ownFirst"}},
		{"own children first with an unknown", `{"ownFirst":{"flag":"s","zz":1}}`, []any{"ownFirst"}},
		{"chain stopped by own children", `{"midA":{"flag":"s"}}`, []any{"midA"}},
		{"chain stopped by own children with an unknown", `{"midA":{"flag":"s","zz":1}}`, []any{"midA"}},
		{"own children, target not loaded", `{"missingRef":{"flag":true}}`, []any{"missingRef"}},
		{"own children, target not loaded with an unknown", `{"missingRef":{"flag":true,"zz":1}}`, []any{"missingRef"}},
		{"chain of the hop limit", `{"k0":{"flag":"s"}}`, []any{"k0"}},
		{"chain of the hop limit with an unknown", `{"k0":{"flag":"s","zz":1}}`, []any{"k0"}},
		{"cycle", `{"loopA":{"flag":true,"zz":1}}`, []any{"loopA"}},
		{"unresolved without own children", `{"dangling":{"flag":true,"zz":1}}`, []any{"dangling"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			data, n := normalizeCref(t, tt.src)
			var written map[string]any
			if err := json.Unmarshal([]byte(tt.src), &written); err != nil {
				t.Fatal(err)
			}
			want := csKeys(csObject(written, tt.path...))
			owner, twin := csObject(data, tt.path...), csObject(csTwin(t, n), tt.path...)
			if owner == nil || twin == nil {
				t.Fatalf("no object at %v: parsed %v, twin %v", tt.path, owner != nil, twin != nil)
			}
			if got := csKeys(owner); !slices.Equal(got, want) {
				t.Errorf("keys in the parsed map %q, written %q", got, want)
			}
			if got := csKeys(twin); !slices.Equal(got, want) {
				t.Errorf("keys in the exact twin %q, written %q", got, want)
			}
			if got := ukIssues(n); len(got) != 0 {
				t.Errorf("Normalize reported %q: under a contentReference they are reported by the structural phase", got)
			}
		})
	}
}

// Las ejecuciones de la ronda 4 del plan, en los dos órdenes de declaración de los slices de `member` (pq: person, luego thing; qp: al
// revés; docs/plans/2026-12-10-ele1-unknown-only.md §23.15): el candidato 77331455 quitaba claves bajo la referencia que main deja, y
// lo que quitaba dependía del orden. Con la opción B no se quita nada, y la fase estructural informa lo que main informa: lo esperado
// sale de correr main 130aabf6 (pkg/validator/testdata/content_reference_main/golden.json).
//
//   - Defecto 1: viaBare es una url#id a un BackboneElement sin hijos de otra definición; `id` y `extension` salían como desconocidas
//     y se quitaban, con lo que el objeto quedaba sin contenido y daba ele-1. En main se informan y se quedan.
//   - Defecto 2: viaMember es #member, con dos slices que difieren en `detail` (Quantity y HumanName): `given` se quitaba en un orden de
//     declaración y se conservaba en el otro. En main, `given` se informa en el orden qp y no en el pq, y nunca se quita.
func TestNormalizeContentReferenceRound4(t *testing.T) {
	reg := crefRegistry(t)
	for _, tt := range []struct {
		name, url, src string
		path           []any
		reported       []string // las desconocidas que informa la fase estructural (ValidateData), como main
	}{
		{"defect 1, pq", r4URL + "cref-r4a-pq", `{"viaBare":{"id":"a","extension":[{"url":"http://e"}],"zz":1}}`, []any{"viaBare"},
			[]string{"CrefR4APQ.viaBare.extension", "CrefR4APQ.viaBare.id", "CrefR4APQ.viaBare.zz"}},
		{"defect 1, qp", r4URL + "cref-r4a-qp", `{"viaBare":{"id":"a","extension":[{"url":"http://e"}],"zz":1}}`, []any{"viaBare"},
			[]string{"CrefR4AQP.viaBare.extension", "CrefR4AQP.viaBare.id", "CrefR4AQP.viaBare.zz"}},
		{"defect 2, order pq", r4URL + "cref-r4a-pq", `{"viaMember":{"kind":"person","detail":{"given":["Ada"]}}}`, []any{"viaMember", "detail"}, nil},
		{"defect 2, order qp", r4URL + "cref-r4a-qp", `{"viaMember":{"kind":"person","detail":{"given":["Ada"]}}}`, []any{"viaMember", "detail"},
			[]string{"CrefR4AQP.viaMember.detail.given"}},
		{"defect 2 across definitions, pq", r4URL + "cref-r4a-pq", `{"viaMemberX":{"kind":"person","detail":{"given":["Ada"]}}}`, []any{"viaMemberX", "detail"},
			[]string{"CrefR4APQ.viaMemberX.detail", "CrefR4APQ.viaMemberX.kind"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			v := New(reg)
			sd := reg.GetByURL(tt.url)
			if sd == nil || sd.Snapshot == nil {
				t.Fatalf("%s is not loaded with a snapshot", tt.url)
			}
			var data, written map[string]any
			if err := json.Unmarshal([]byte(tt.src), &data); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(tt.src), &written); err != nil {
				t.Fatal(err)
			}
			n := v.Normalize(data, []byte(tt.src), sd)
			want := csKeys(csObject(written, tt.path...))
			if got := csKeys(csObject(data, tt.path...)); !slices.Equal(got, want) {
				t.Errorf("keys in the parsed map %q, written %q: nothing under a contentReference is removed", got, want)
			}
			if got := csKeys(csObject(csTwin(t, n), tt.path...)); !slices.Equal(got, want) {
				t.Errorf("keys in the exact twin %q, written %q", got, want)
			}
			if got := ukIssues(n); len(got) != 0 {
				t.Errorf("Normalize reported %q", got)
			}
			var got []string
			for _, is := range v.ValidateData(data, sd).Issues {
				if is.MessageID == string(issue.DiagStructureUnknownElement) {
					got = append(got, is.Expression...)
				}
			}
			slices.Sort(got)
			if !slices.Equal(got, tt.reported) {
				t.Errorf("the structural phase reports %q, main reports %q", got, tt.reported)
			}
		})
	}
}

// Normalize concurrente con EnsureSnapshot sobre la misma definición (sin snapshot al empezar): `gender` nunca se quita, y el
// detector de carreras no ve ninguna lectura del snapshot contra su publicación.
func TestNormalizeConcurrentWithEnsureSnapshotNeverRemovesAKnownKey(t *testing.T) {
	// buildElementIndex lee el snapshot con CurrentSnapshot, bajo el cerrojo con que EnsureSnapshot lo publica. Un clon: la copia de
	// late-patient del clon es la que recibe el snapshot, y cada repetición del test empieza sin él.
	reg := crefRegistry(t).Clone()
	late := reg.GetByURL(latePatientURL)
	if late == nil {
		t.Fatal("late-patient is not loaded")
	}
	v := New(reg)
	var wg sync.WaitGroup
	removed := make(chan string, 8*50)
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 50 {
				const src = `{"resourceType":"Patient","gender":"male","zz":1}`
				var data map[string]any
				if err := json.Unmarshal([]byte(src), &data); err != nil {
					removed <- err.Error()
					return
				}
				v.Normalize(data, []byte(src), late)
				if _, ok := data["gender"]; !ok {
					removed <- "gender was removed"
				}
			}
		}()
	}
	if err := reg.EnsureSnapshot(context.Background(), late); err != nil {
		t.Error(err)
	}
	wg.Wait()
	close(removed)
	for msg := range removed {
		t.Error(msg)
	}
}
