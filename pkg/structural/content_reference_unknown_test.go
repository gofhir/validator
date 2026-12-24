package structural

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	"github.com/gofhir/validator/v2/internal/testfhir"
	"github.com/gofhir/validator/v2/pkg/loader"
	"github.com/gofhir/validator/v2/pkg/registry"
)

// Plan docs/plans/2026-12-10-ele1-unknown-only.md §23.1: la fase estructural resuelve la contentReference como
// registry.ChildrenOf y primitive.validateContentReference: en cada salto, primero los hijos propios del elemento; si no, el
// destino (#id, url#id en otra definición, un slice), en cadenas de hasta MaxContentReferenceHops, y los hijos del destino se
// miran con el índice de su propia definición. Lo que no resuelve (destino no cargado sin hijos propios, un ciclo) no se juzga:
// ni se informa ni se quita. Las definiciones son las de pkg/validator/testdata/content-reference (modelos lógicos: una
// especialización puede definir elementos nuevos, un perfil no).

const (
	crefDir = "../validator/testdata/content-reference"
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

// Lo definido bajo una contentReference que se resuelve sobrevive, en el mapa y en el gemelo, y no se informa; lo que no es de
// ningún elemento del destino se informa y se quita (el juicio ocurre en el destino).
func TestNormalizeContentReferenceJudgesAtTheTarget(t *testing.T) {
	for _, tt := range []struct {
		name, src string
		path      []any
		keys      []string
		unknown   []string
	}{
		// cadena: chainA -> chainB -> chainC (hijos flag, when)
		{"chain", `{"chainA":{"flag":true}}`, []any{"chainA"}, []string{"flag"}, nil},
		{"chain with an unknown", `{"chainA":{"flag":true,"zz":1}}`, []any{"chainA"}, []string{"flag"}, []string{"CrefChain.chainA.zz|zz"}},
		// url#id a otra definición, que a su vez es una cadena (cref-model: a -> b -> c)
		{"chain into another definition", `{"chainOut":{"flag":true}}`, []any{"chainOut"}, []string{"flag"}, nil},
		{"chain into another definition with an unknown", `{"chainOut":{"flag":true,"zz":1}}`, []any{"chainOut"}, []string{"flag"},
			[]string{"CrefChain.chainOut.zz|zz"}},
		// url#id a un elemento de un tipo de datos (Quantity), con el índice de la otra definición
		{"into another definition's typed element", `{"viaModel":[{"value":1}]}`, []any{"viaModel", 0}, []string{"value"}, nil},
		{"into another definition's typed element with an unknown", `{"viaModel":[{"value":1,"zz":1}]}`, []any{"viaModel", 0}, []string{"value"},
			[]string{"CrefChain.viaModel[0].zz|zz"}},
		// destino que es un slice (#CrefChain.sliced:one)
		{"slice target", `{"viaSlice":[{"flag":true}]}`, []any{"viaSlice", 0}, []string{"flag"}, nil},
		{"slice target with an unknown", `{"viaSlice":[{"flag":true,"zz":1}]}`, []any{"viaSlice", 0}, []string{"flag"},
			[]string{"CrefChain.viaSlice[0].zz|zz"}},
		// el destino final también se juzga por sus hijos propios: viaRoot -> #CrefChain (la raíz), cuyo hijo chainC es de la raíz
		{"final hop own children", `{"viaRoot":{"chainC":{"flag":true}}}`, []any{"viaRoot", "chainC"}, []string{"flag"}, nil},
		{"final hop own children with an unknown", `{"viaRoot":{"zz":1}}`, []any{"viaRoot"}, nil, []string{"CrefChain.viaRoot.zz|zz"}},
		// un slice hermano no juzga al destino: viaSecond -> two:second, cuyo detail es HumanName (el de one es Quantity)
		{"sibling slice target", `{"viaSecond":{"detail":{"given":["Ada"]}}}`, []any{"viaSecond", "detail"}, []string{"given"}, nil},
		{"sibling slice target with an unknown of its type", `{"viaSecond":{"detail":{"value":1}}}`, []any{"viaSecond", "detail"}, nil,
			[]string{"CrefChain.viaSecond.detail.value|value"}},
		// un destino dentro de un slice (no el slice) tampoco: viaSub -> two:second.sub, cuyo c es HumanName (el de one es Quantity)
		{"target inside a sibling slice", `{"viaSub":{"c":{"given":["Ada"]}}}`, []any{"viaSub", "c"}, []string{"given"}, nil},
		{"target inside a sibling slice with an unknown of its type", `{"viaSub":{"c":{"value":1}}}`, []any{"viaSub", "c"}, nil,
			[]string{"CrefChain.viaSub.c.value|value"}},
		// un descendiente con slices dentro del destino se indexa como buildElementIndex: el elemento sin slicing primero (k es
		// Quantity, no el HumanName del slice a) y también los hijos de sus slices (j, de s:a)
		{"sliced descendant keeps a slice's child", `{"viaDeep":{"s":[{"j":true}]}}`, []any{"viaDeep", "s", 0}, []string{"j"}, nil},
		{"sliced descendant is judged by the unsliced element first", `{"viaDeep":{"s":[{"k":{"value":1}}]}}`,
			[]any{"viaDeep", "s", 0, "k"}, []string{"value"}, nil},
		// el destino es typedSliced, no su slice one: unit es de Quantity (los hijos de un slice no son los del destino sin slicing)
		{"typed target with a sliced child declared", `{"viaTyped":{"value":1}}`, []any{"viaTyped"}, []string{"value"}, nil},
		{"typed target, a child of the type", `{"viaTyped":{"unit":"x"}}`, []any{"viaTyped"}, []string{"unit"}, nil},
		{"typed target with an unknown", `{"viaTyped":{"zz":1}}`, []any{"viaTyped"}, nil, []string{"CrefChain.viaTyped.zz|zz"}},
		// un slice y un reslice sin hijos propios heredan los de su base
		{"slice without children inherits", `{"viaBare":{"flag":true}}`, []any{"viaBare"}, []string{"flag"}, nil},
		{"reslice without children inherits", `{"viaReslice":{"flag":true}}`, []any{"viaReslice"}, []string{"flag"}, nil},
		{"slice without children inherits, with an unknown", `{"viaBare":{"flag":true,"zz":1}}`, []any{"viaBare"}, []string{"flag"},
			[]string{"CrefChain.viaBare.zz|zz"}},
		{"reslice without children inherits, with an unknown", `{"viaReslice":{"flag":true,"zz":1}}`, []any{"viaReslice"}, []string{"flag"},
			[]string{"CrefChain.viaReslice.zz|zz"}},
		// los hijos propios van antes que la contentReference (ChildrenOf): ownFirst tiene flag, no when
		{"own children first", `{"ownFirst":{"flag":"s"}}`, []any{"ownFirst"}, []string{"flag"}, nil},
		{"own children first with an unknown", `{"ownFirst":{"flag":"s","zz":1}}`, []any{"ownFirst"}, []string{"flag"},
			[]string{"CrefChain.ownFirst.zz|zz"}},
		// midA -> midB (hijo propio flag): la cadena se corta en el primer salto que tiene hijos propios
		{"chain stopped by own children", `{"midA":{"flag":"s"}}`, []any{"midA"}, []string{"flag"}, nil},
		{"chain stopped by own children with an unknown", `{"midA":{"flag":"s","zz":1}}`, []any{"midA"}, []string{"flag"},
			[]string{"CrefChain.midA.zz|zz"}},
		// hijo propio con el destino sin cargar (url#id a una definición que no está): los hijos propios gobiernan
		{"own children, target not loaded", `{"missingRef":{"flag":true}}`, []any{"missingRef"}, []string{"flag"}, nil},
		{"own children, target not loaded with an unknown", `{"missingRef":{"flag":true,"zz":1}}`, []any{"missingRef"}, []string{"flag"},
			[]string{"CrefChain.missingRef.zz|zz"}},
		// k0 -> ... -> k8 (hijo propio): ocho saltos, el límite (MaxContentReferenceHops); los hijos propios se miran antes de cortar
		{"chain of the hop limit", `{"k0":{"flag":"s"}}`, []any{"k0"}, []string{"flag"}, nil},
		{"chain of the hop limit with an unknown", `{"k0":{"flag":"s","zz":1}}`, []any{"k0"}, []string{"flag"}, []string{"CrefChain.k0.zz|zz"}},
		// lo que no se resuelve no se juzga: un ciclo, y una referencia sin hijos propios cuyo destino no está cargado
		{"cycle", `{"loopA":{"flag":true,"zz":1}}`, []any{"loopA"}, []string{"flag", "zz"}, nil},
		{"unresolved without own children", `{"dangling":{"flag":true,"zz":1}}`, []any{"dangling"}, []string{"flag", "zz"}, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			data, n := normalizeCref(t, tt.src)
			owner, twin := csObject(data, tt.path...), csObject(csTwin(t, n), tt.path...)
			if owner == nil || twin == nil {
				t.Fatalf("no object at %v: parsed %v, twin %v", tt.path, owner != nil, twin != nil)
			}
			if got := csKeys(owner); !slices.Equal(got, tt.keys) {
				t.Errorf("keys in the parsed map %q, want %q", got, tt.keys)
			}
			if got := csKeys(twin); !slices.Equal(got, tt.keys) {
				t.Errorf("keys in the exact twin %q, want %q", got, tt.keys)
			}
			if got := ukIssues(n); !slices.Equal(got, tt.unknown) {
				t.Errorf("unknown-element issues %q, want %q", got, tt.unknown)
			}
		})
	}
}

// Una referencia que no resuelve no se guarda: en un mismo Validator, `late` no se juzga mientras late-patient no tiene snapshot, y se
// juzga (se quita `zz`, queda `given`) en cuanto lo recibe (EnsureSnapshot). Trabaja en un clon del registro compartido: el clon
// tiene su propia copia de late-patient (sin snapshot), y EnsureSnapshot no toca la del registro compartido.
func TestNormalizeContentReferenceUnresolvedTargetIsNotCached(t *testing.T) {
	reg := crefRegistry(t).Clone()
	v := New(reg)
	const src = `{"late":{"given":["Ada"],"zz":1}}`
	data, n := normalizeCrefWith(t, v, src)
	if got := ukIssues(n); len(got) != 0 {
		t.Errorf("before the snapshot: unknown-element issues %q, want none", got)
	}
	if got, want := csKeys(csObject(data, "late")), []string{"given", "zz"}; !slices.Equal(got, want) {
		t.Errorf("before the snapshot: keys %q, want %q", got, want)
	}
	late := reg.GetByURL(latePatientURL)
	if late == nil {
		t.Fatal("late-patient is not loaded")
	}
	if err := reg.EnsureSnapshot(context.Background(), late); err != nil {
		t.Fatal(err)
	}
	data, n = normalizeCrefWith(t, v, src)
	if got, want := ukIssues(n), []string{"CrefChain.late.zz|zz"}; !slices.Equal(got, want) {
		t.Errorf("after the snapshot: unknown-element issues %q, want %q", got, want)
	}
	if got, want := csKeys(csObject(data, "late")), []string{"given"}; !slices.Equal(got, want) {
		t.Errorf("after the snapshot: keys %q, want %q", got, want)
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

// BenchmarkNormalizeDanglingMany mide el costo de no guardar la referencia que no resuelve: mil objetos bajo un elemento de
// contentReference sin destino cargado ni hijos propios, en un mismo Validator.
func BenchmarkNormalizeDanglingMany(b *testing.B) {
	reg := crefRegistry(b)
	items := make([]any, 1000)
	for i := range items {
		items[i] = map[string]any{"flag": true, "zz": i}
	}
	src, err := json.Marshal(map[string]any{"danglingMany": items})
	if err != nil {
		b.Fatal(err)
	}
	sd := reg.GetByURL(crefURL)
	v := New(reg)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		var data map[string]any
		if err := json.Unmarshal(src, &data); err != nil {
			b.Fatal(err)
		}
		v.Normalize(data, src, sd)
	}
}
