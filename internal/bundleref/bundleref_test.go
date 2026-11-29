package bundleref

import (
	"context"
	"reflect"
	"strconv"
	"testing"

	"github.com/gofhir/validator/v2/internal/testfhir"
)

func reflectPointer(m map[string]any) uintptr { return reflect.ValueOf(m).Pointer() }

func TestTarget(t *testing.T) {
	for _, tt := range []struct {
		ref, from, target, version string
		ok                         bool
	}{
		{"Patient/1", "http://b.org/fhir/Observation/o", "http://b.org/fhir/Patient/1", "", true},
		{"Patient/1/_history/2", "http://b.org/fhir/Observation/o", "http://b.org/fhir/Patient/1", "2", true},
		{"http://a.org/fhir/Patient/1/_history/2", "", "http://a.org/fhir/Patient/1", "2", true},
		{"urn:uuid:1d7b8a2e-0000-4000-8000-000000000009", "", "urn:uuid:1d7b8a2e-0000-4000-8000-000000000009", "", true},
		{"Patient/1", "urn:uuid:1d7b8a2e-0000-4000-8000-000000000009", "", "", false}, // no defined meaning
		{"Patient/1", "", "", "", false},
		{"Patient/1", "http://b.org/fhir/Observation/o/", "", "", false}, // not RESTful
		{"Patient/1", "http://b.org/fhir/Observation/o/_history/1", "http://b.org/fhir/Patient/1", "", true},
	} {
		target, version, ok := Target(tt.ref, tt.from)
		if target != tt.target || version != tt.version || ok != tt.ok {
			t.Errorf("Target(%q, %q) = %q, %q, %v; want %q, %q, %v", tt.ref, tt.from, target, version, ok, tt.target, tt.version, tt.ok)
		}
	}
}

func TestIndex(t *testing.T) {
	contained := map[string]any{"resourceType": "Practitioner", "id": "c"}
	held := map[string]any{"resourceType": "Observation", "id": "h"}
	inner := map[string]any{"resourceType": "Observation", "id": "i"}
	x1 := map[string]any{"resourceType": "Observation", "id": "x", "meta": map[string]any{"versionId": "1"}}
	x2 := map[string]any{"resourceType": "Observation", "id": "x", "meta": map[string]any{"versionId": "2"}}
	params := map[string]any{"resourceType": "Parameters", "parameter": []any{map[string]any{"name": "r", "resource": held}},
		"contained": []any{contained}}
	nested := map[string]any{"resourceType": "Bundle", "entry": []any{map[string]any{"fullUrl": "http://c.org/fhir/Observation/i", "resource": inner}}}
	x := NewIndex(map[string]any{"resourceType": "Bundle", "entry": []any{
		map[string]any{"fullUrl": "http://b.org/fhir/Parameters/p", "resource": params},
		map[string]any{"fullUrl": "http://b.org/fhir/Observation/x", "resource": x1},
		map[string]any{"fullUrl": "http://b.org/fhir/Observation/x", "resource": x2},
		map[string]any{"fullUrl": "urn:uuid:1d7b8a2e-0000-4000-8000-000000000001", "resource": nested},
	}})
	for _, tt := range []struct {
		res  map[string]any
		want string
	}{
		{params, "http://b.org/fhir/Parameters/p"},
		{held, "http://b.org/fhir/Parameters/p"},
		{contained, "http://b.org/fhir/Parameters/p"},
		{nested, "urn:uuid:1d7b8a2e-0000-4000-8000-000000000001"},
		{inner, ""}, // an entry of the nested Bundle, which is indexed apart
	} {
		if got := x.FullURLOf(tt.res); got != tt.want {
			t.Errorf("FullURLOf(%v) = %q, want %q", tt.res["id"], got, tt.want)
		}
	}
	from := "http://b.org/fhir/Parameters/p"
	if r, ok, _ := x.Find("Observation/x/_history/2", from); !ok || r["meta"].(map[string]any)["versionId"] != "2" {
		t.Errorf("versioned: %v, %v", r, ok)
	}
	if _, ok, ambiguous := x.Find("Observation/x", from); ok || !ambiguous {
		t.Errorf("unversioned: ok %v, ambiguous %v; want an ambiguous reference", ok, ambiguous)
	}
}

// Plan docs/plans/2026-11-29-invalid-resource-2b.md §2.2: una entry cuyo recurso no es un recurso (Classifier) se
// indexa por fullUrl con un destino vacío propio, del tipo que declara su posición.
const (
	urnA = "urn:uuid:1d7b8a2e-0000-4000-8000-00000000000a"
	urnB = "urn:uuid:1d7b8a2e-0000-4000-8000-00000000000b"
)

// brokenEntries es el Classifier de los tests: la entry cuyo recurso es el marcador broken.
func brokenEntries(holder map[string]any, key string) (string, bool) {
	if m, ok := holder[key].(map[string]any); ok && m["broken"] == true {
		return "Resource", true
	}
	return "", false
}

func entryOf(fullURL string, resource any) map[string]any {
	e := map[string]any{"resource": resource}
	if fullURL != "" {
		e["fullUrl"] = fullURL
	}
	return e
}

func TestIndexBrokenEntryIsAnEmptyTarget(t *testing.T) {
	org := map[string]any{"resourceType": "Organization", "id": "o"}
	bundle := map[string]any{"resourceType": "Bundle", "entry": []any{
		entryOf(urnA, map[string]any{"broken": true}),
		entryOf(urnB, org),
	}}
	x := newIndex(bundle, brokenEntries, nil)
	target, ok, ambiguous := x.Find(urnA, "")
	if !ok || ambiguous || len(target) != 0 {
		t.Fatalf("Find(urn A) = %v, %v, %v; want one empty target", target, ok, ambiguous)
	}
	if typeName, lost := x.LostType(target); !lost || typeName != "Resource" {
		t.Errorf("LostType(target) = %q, %v; want Resource, true", typeName, lost)
	}
	// Por dirección: otro mapa vacío no es el destino, y una entry válida tampoco
	if _, lost := x.LostType(map[string]any{}); lost {
		t.Error("a map that is not the target is lost")
	}
	valid, ok, _ := x.Find(urnB, "")
	if !ok || !sameResource(valid, org) {
		t.Fatalf("Find(urn B) = %v, %v", valid, ok)
	}
	if _, lost := x.LostType(valid); lost {
		t.Error("a valid entry is lost")
	}
	if _, lost := (*Index)(nil).LostType(target); lost {
		t.Error("nil index")
	}
}

func sameResource(a, b map[string]any) bool {
	return reflectPointer(a) == reflectPointer(b)
}

// Sin clasificador, el índice es el de siempre: el objeto roto se indexa como cualquier recurso, y no hay destinos
// vacíos.
func TestIndexWithoutClassifier(t *testing.T) {
	broken := map[string]any{"broken": true}
	x := NewIndex(map[string]any{"entry": []any{entryOf(urnA, broken)}})
	got, ok, _ := x.Find(urnA, "")
	if !ok || !sameResource(got, broken) {
		t.Fatalf("Find = %v, %v; want the entry's own object", got, ok)
	}
	if _, lost := x.LostType(got); lost {
		t.Error("lost without a classifier")
	}
}

func TestIndexBrokenEntryRelativeAndVersion(t *testing.T) {
	const base = "http://b.org/fhir/"
	bundle := map[string]any{"entry": []any{
		entryOf(base+"Organization/o", map[string]any{"broken": true}),
		entryOf(base+"Observation/x", map[string]any{"resourceType": "Observation", "id": "x"}),
	}}
	x := newIndex(bundle, brokenEntries, nil)
	// Una relativa, desde un fullUrl REST
	if target, ok, _ := x.Find("Organization/o", base+"Observation/x"); !ok || len(target) != 0 {
		t.Errorf("relative reference: %v, %v", target, ok)
	}
	// El destino vacío no tiene meta.versionId: una referencia con versión no lo es
	if m := x.Matches("Organization/o/_history/1", base+"Observation/x"); len(m) != 0 {
		t.Errorf("a versioned reference matched the empty target: %v", m)
	}
	if OfVersion(map[string]any{}, "1") || !OfVersion(map[string]any{}, "") {
		t.Error("OfVersion on an empty target")
	}
	// Una URN desde una entry con fullUrl no REST
	if m := x.Matches("Organization/o", urnA); len(m) != 0 {
		t.Errorf("relative reference from a non-RESTful fullUrl: %v", m)
	}
}

// Un fullUrl duplicado: la entry rota cuenta como una coincidencia más (bundle.html#references, «it is ambiguous
// which is correct»), en cualquier orden.
func TestIndexBrokenEntryDuplicatedFullURL(t *testing.T) {
	valid := map[string]any{"resourceType": "Organization", "id": "o"}
	for name, entries := range map[string][]any{
		"broken, valid":  {entryOf(urnA, map[string]any{"broken": true}), entryOf(urnA, valid)},
		"valid, broken":  {entryOf(urnA, valid), entryOf(urnA, map[string]any{"broken": true})},
		"broken, broken": {entryOf(urnA, map[string]any{"broken": true}), entryOf(urnA, map[string]any{"broken": true})},
	} {
		t.Run(name, func(t *testing.T) {
			x := newIndex(map[string]any{"entry": entries}, brokenEntries, nil)
			if n := len(x.Matches(urnA, "")); n != 2 {
				t.Errorf("Matches = %d, want 2", n)
			}
			if _, ok, ambiguous := x.Find(urnA, ""); ok || !ambiguous {
				t.Errorf("Find ok=%v ambiguous=%v; want ambiguous", ok, ambiguous)
			}
		})
	}
	// Cada entry rota tiene su destino vacío: nunca el mismo mapa
	x := newIndex(map[string]any{"entry": []any{entryOf(urnA, map[string]any{"broken": true}), entryOf(urnA, map[string]any{"broken": true})}}, brokenEntries, nil)
	m := x.Matches(urnA, "")
	if len(m) != 2 || sameResource(m[0], m[1]) {
		t.Errorf("the two broken entries share a target: %v", m)
	}
}

// Una entry rota sin fullUrl nadie la nombra: no se indexa. Una sin resource no es rota.
func TestIndexBrokenEntryWithoutFullURL(t *testing.T) {
	adopter := &countingAdopter{}
	bundle := map[string]any{"entry": []any{
		entryOf("", map[string]any{"broken": true}),
		map[string]any{"fullUrl": urnB},
	}}
	x := newIndex(bundle, brokenEntries, adopter)
	if len(x.byFullURL) != 0 || len(x.lost) != 0 || adopter.calls != 0 {
		t.Errorf("indexed: %v, lost %v, adopted %d", x.byFullURL, x.lost, adopter.calls)
	}
}

// Un Bundle anidado: la entry rota del Bundle interno es el destino y el externo no se mira (ResolveFrom busca
// en el siguiente solo si el actual no tiene coincidencias).
func TestIndexBrokenEntryInNestedBundle(t *testing.T) {
	inner := map[string]any{"resourceType": "Bundle", "entry": []any{entryOf(urnA, map[string]any{"broken": true})}}
	outer := map[string]any{"resourceType": "Bundle", "entry": []any{
		entryOf(urnB, inner),
		entryOf(urnA, map[string]any{"resourceType": "Organization", "id": "o"}),
	}}
	ctx := WithClassifier(WithIndexes(context.Background()), brokenEntries)
	// El Bundle interno se indexa aparte: sus entries no están en el externo, que tiene la suya con ese fullUrl
	if got, ok, _ := IndexOf(ctx, outer).Find(urnA, ""); !ok || got["resourceType"] != "Organization" {
		t.Fatalf("outer Find = %v, %v; want its own Organization", got, ok)
	}
	target, ok, _ := IndexOf(ctx, inner).Find(urnA, "")
	if !ok || len(target) != 0 {
		t.Fatalf("inner Find = %v, %v; want the empty target", target, ok)
	}
	if _, lost := IndexOf(ctx, inner).LostType(target); !lost {
		t.Error("inner target is not lost")
	}
	if got := len(IndexOf(ctx, inner).Matches(urnA, "")); got != 1 {
		t.Errorf("inner matches %d", got)
	}
	if ClassifierFrom(ctx) == nil || ClassifierFrom(context.Background()) != nil || ClassifierFrom(nil) != nil { //nolint:staticcheck // nil ctx es válido aquí
		t.Error("ClassifierFrom")
	}
}

// countingAdopter es un Adopter que cuenta lo que recibe.
type countingAdopter struct {
	calls   int
	targets []map[string]any
}

func (a *countingAdopter) AdoptEntry(_, target map[string]any) {
	a.calls++
	a.targets = append(a.targets, target)
}

// El adopter recibe el destino vacío de cada entry rota, con el Bundle que la tiene, una sola vez.
func TestIndexAdoptsBrokenEntryTargets(t *testing.T) {
	bundle := map[string]any{"entry": []any{entryOf(urnA, map[string]any{"broken": true}), entryOf(urnB, map[string]any{"resourceType": "Organization"})}}
	adopter := &countingAdopter{}
	ctx := WithAdopter(WithClassifier(WithIndexes(context.Background()), brokenEntries), adopter)
	x := IndexOf(ctx, bundle)
	if adopter.calls != 1 {
		t.Fatalf("adopted %d targets, want 1", adopter.calls)
	}
	if _, lost := x.LostType(adopter.targets[0]); !lost {
		t.Error("the adopted target is not the index's")
	}
	if IndexOf(ctx, bundle) != x || adopter.calls != 1 {
		t.Errorf("second request: %d offers, want none", adopter.calls)
	}
}

// El Classifier del registro: lo que se quitó al normalizar, y lo que sigue escrito y no es un recurso (como
// {}), con el tipo que declara Bundle.entry.resource, del ElementDefinition y no escrito aquí.
func TestNewClassifier(t *testing.T) {
	reg := testfhir.Registry(t, "4.0.1")
	quitado := map[string]any{"fullUrl": urnA}
	lost := func(holder map[string]any, key string) (string, bool) {
		if sameResource(holder, quitado) && key == "resource" {
			return "Resource", true
		}
		return "", false
	}
	c := NewClassifier(reg, lost)
	for name, tt := range map[string]struct {
		holder map[string]any
		want   bool
	}{
		"lost by Normalize":      {quitado, true},
		"retained empty object":  {map[string]any{"resource": map[string]any{}}, true},
		"retained id only":       {map[string]any{"resource": map[string]any{"id": "x"}}, true},
		"unknown resource type":  {map[string]any{"resource": map[string]any{"resourceType": "Foo"}}, true},
		"numeric resource type":  {map[string]any{"resource": map[string]any{"resourceType": 7}}, true},
		"valid resource":         {map[string]any{"resource": map[string]any{"resourceType": "Organization"}}, false},
		"no resource":            {map[string]any{"fullUrl": urnA}, false},
		"array for the resource": {map[string]any{"resource": []any{map[string]any{"id": "x"}}}, false},
	} {
		typeName, ok := c(tt.holder, "resource")
		if ok != tt.want || (ok && typeName != "Resource") {
			t.Errorf("%s: got %q, %v; want %v (Resource)", name, typeName, ok, tt.want)
		}
	}
	// Sin lo quitado (la API directa): solo lo que sigue escrito
	if _, ok := NewClassifier(reg, nil)(quitado, "resource"); ok {
		t.Error("lost without a lost function")
	}
}

// El índice de un Bundle depende del Classifier con que se armó: el almacén lo guarda por Bundle y Classifier, así
// que el resultado no depende de qué comprobación lo pidió primero.
func TestIndexOfKeyedByClassifier(t *testing.T) {
	bundle := map[string]any{"entry": []any{entryOf(urnA, map[string]any{"broken": true})}}
	base := WithIndexes(context.Background())
	withClassifier := WithClassifier(base, brokenEntries)
	other := WithClassifier(base, brokenEntries) // misma función, otra instalación

	plain := IndexOf(base, bundle)
	classified := IndexOf(withClassifier, bundle)
	if plain == classified {
		t.Fatal("with and without a classifier share one index")
	}
	if got := plain.Matches(urnA, ""); len(got) != 1 || len(got[0]) == 0 {
		t.Errorf("without a classifier the entry is not its own resource: %v", got)
	}
	if got := classified.Matches(urnA, ""); len(got) != 1 || len(got[0]) != 0 {
		t.Errorf("with a classifier the target is not the empty one: %v", got)
	}
	if IndexOf(withClassifier, bundle) != classified || IndexOf(base, bundle) != plain {
		t.Error("the same classifier does not hit the cache")
	}
	if IndexOf(other, bundle) == classified {
		t.Error("another classifier installation shares the index")
	}
	// El orden de las preguntas no cambia el resultado.
	fresh := WithIndexes(context.Background())
	first := IndexOf(WithClassifier(fresh, brokenEntries), bundle)
	if got := first.Matches(urnA, ""); len(got) != 1 || len(got[0]) != 0 {
		t.Error("classified first: broken entry missed")
	}
	if got := IndexOf(fresh, bundle).Matches(urnA, ""); len(got) != 1 || len(got[0]) == 0 {
		t.Error("plain after classified: the classified index was reused")
	}
}

// Un índice cacheado ofrece sus destinos vacíos a cada Adopter que lo pide, una vez por Adopter: el primer pedido
// de uno los recibe todos, el segundo del mismo ninguno, y uno nuevo todos.
func TestIndexOfOffersTargetsOncePerAdopter(t *testing.T) {
	bundle := map[string]any{"entry": []any{
		entryOf(urnA, map[string]any{"broken": true}),
		entryOf(urnB, map[string]any{"broken": true}),
	}}
	ctx := WithClassifier(WithIndexes(context.Background()), brokenEntries)
	IndexOf(ctx, bundle) // sin adopter: arma el índice

	first, second := &countingAdopter{}, &countingAdopter{}
	for i, want := range []struct {
		adopter *countingAdopter
		calls   int
	}{{first, 2}, {first, 2}, {second, 2}, {first, 2}, {second, 2}} {
		IndexOf(WithAdopter(ctx, want.adopter), bundle)
		if want.adopter.calls != want.calls {
			t.Errorf("request %d: adopter got %d targets, want %d", i+1, want.adopter.calls, want.calls)
		}
	}
}

// El costo de un pedido que encuentra el índice armado no crece con las entries rotas.
func BenchmarkIndexOfCacheHitBrokenEntries(b *testing.B) {
	for _, n := range []int{1, 100, 1000, 10000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			entries := make([]any, n)
			for i := range entries {
				entries[i] = entryOf("urn:uuid:"+strconv.Itoa(i), map[string]any{"broken": true})
			}
			bundle := map[string]any{"entry": entries}
			ctx := WithAdopter(WithClassifier(WithIndexes(context.Background()), brokenEntries), &countingAdopter{})
			IndexOf(ctx, bundle)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				IndexOf(ctx, bundle)
			}
		})
	}
}
