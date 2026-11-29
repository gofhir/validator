// Package bundleref resolves a reference among the entries of a Bundle, as bundle.html#references
// says: a relative reference ([type]/[id]) from the base of the RESTful fullUrl of the entry that
// holds the referring resource, an absolute one as it is, a version (/_history/x) removed before
// matching the fullUrl and then matched against the resource's meta.versionId. Several matches are
// ambiguous ("it is ambiguous which is correct") and resolve to none.
package bundleref

import (
	"context"
	"reflect"
	"regexp"
	"strings"
	"sync"

	"github.com/gofhir/validator/v2/pkg/registry"
)

// restfulURL matches a RESTful fullUrl: a base, then the resource's type and id
// (references.html#literal), the type and id being the last two segments.
var restfulURL = regexp.MustCompile(`^(.+/)[A-Z][A-Za-z]+/[A-Za-z0-9\-.]{1,64}$`)

// historySegment separates a literal reference from the version it names (references.html#literal).
const historySegment = "/_history/"

const (
	resourceTypeKey = "resourceType"
	bundleType      = "Bundle"
	entryKey        = "entry"
	resourceKey     = "resource"
	fullURLKey      = "fullUrl"
)

// Classifier dice si la posición key de holder, un objeto del Bundle, tiene un objeto que no es un recurso
// (json.html#resources), o lo tenía y se quitó (structural.Normalized.LostResource), y el tipo que declara esa
// posición (ElementDefinition.type.code). Una entry así sigue siendo un destino de referencia: un nodo vacío
// de ese tipo (ADR-005).
type Classifier func(holder map[string]any, key string) (typeName string, ok bool)

// NewClassifier arma el Classifier de reg: lost dice lo que se quitó al normalizar (nil si no se normalizó), y
// lo que sigue escrito y no es un recurso según reg.IsResource se reconoce también. Una posición sin objeto y
// que no se quitó (una entry sin resource) no es rota. El tipo es el que declara Bundle.entry.resource.
func NewClassifier(reg *registry.Registry, lost func(holder map[string]any, key string) (string, bool)) Classifier {
	declared := func() string {
		if def := reg.GetElementDefinition(bundleType + "." + entryKey + "." + resourceKey); def != nil && len(def.Type) > 0 {
			return def.Type[0].Code
		}
		return ""
	}
	return func(holder map[string]any, key string) (string, bool) {
		if lost != nil {
			if typeName, ok := lost(holder, key); ok {
				return typeName, true
			}
		}
		if m, ok := holder[key].(map[string]any); ok && !reg.IsResource(m) {
			return declared(), true
		}
		return "", false
	}
}

// Target returns the fullUrl ref, a literal reference other than a fragment, names when made from
// an entry whose fullUrl is from, and the version it names, if any. It names none (false) when it is
// relative and from is not RESTful: a relative reference then "has no defined meaning".
func Target(ref, from string) (fullURL, version string, ok bool) {
	if i := strings.Index(ref, historySegment); i >= 0 {
		ref, version = ref[:i], ref[i+len(historySegment):]
	}
	if strings.Contains(ref, ":") {
		return ref, version, true
	}
	// A RESTful fullUrl may name a version too (bundle.html's RESTful URL regex); the base is before
	// the type and id.
	if i := strings.Index(from, historySegment); i >= 0 {
		from = from[:i]
	}
	m := restfulURL.FindStringSubmatch(from)
	if m == nil {
		return "", "", false
	}
	return m[1] + ref, version, true
}

// OfVersion reports whether resource is of version: any resource when version is empty, else one
// whose meta.versionId is version.
func OfVersion(resource map[string]any, version string) bool {
	if version == "" {
		return true
	}
	meta, _ := resource["meta"].(map[string]any)
	return meta != nil && meta["versionId"] == version
}

// Index indexes a Bundle's entries: their resources by fullUrl, and for each resource an entry
// holds (its resource, the resources that one holds: contained, a Parameters' parameter.resource),
// the entry's fullUrl. A Bundle an entry holds is indexed apart, its entries not here. Una entry
// cuyo recurso no es un recurso (Classifier) se indexa también, con un destino vacío propio.
type Index struct {
	byFullURL map[string][]map[string]any
	holder    map[uintptr]string
	// lost son los destinos vacíos de las entries rotas, por dirección, con el tipo que declara su posición.
	lost map[uintptr]string
	// broken son esos mismos destinos vacíos, en orden, para adoptarlos en el índice de Scopes de quien pide el
	// índice aunque se haya armado antes (IndexOf).
	broken []brokenTarget
	// mu guarda served: los Adopters a los que ya se ofrecieron los destinos vacíos, para que un pedido que los
	// encuentra armados no los recorra otra vez.
	mu     sync.Mutex
	served map[Adopter]struct{}
	// bundle is kept, its address keying the index in a store (IndexOf) while it lives.
	bundle map[string]any
}

// Adopter recibe el destino vacío de cada entry rota de un Bundle, con el Bundle del que es entry
// (scopeindex.Index.AdoptEntry). Se usa como clave de un conjunto, así que su tipo dinámico debe ser comparable
// (un puntero); AdoptEntry debe ser idempotente.
type Adopter interface {
	AdoptEntry(bundle, target map[string]any)
}

// brokenTarget es el destino vacío de una entry rota de un Bundle.
type brokenTarget struct{ bundle, target map[string]any }

// NewIndex indexes bundle's entries, none of them broken.
func NewIndex(bundle map[string]any) *Index {
	return newIndex(bundle, nil, nil)
}

// newIndex indexes bundle's entries. Con classify, una entry cuyo recurso no es un recurso tiene como destino
// un map vacío nuevo, que es el de ella sola; adopt, si no es nil, recibe cada uno (el índice de Scopes lo
// registra: scopeindex.Index.AdoptEntry).
func newIndex(bundle map[string]any, classify Classifier, adopt Adopter) *Index {
	list, _ := bundle[entryKey].([]any)
	x := &Index{byFullURL: make(map[string][]map[string]any, len(list)), holder: make(map[uintptr]string, len(list)), bundle: bundle}
	for _, e := range list {
		m, _ := e.(map[string]any)
		u, _ := m[fullURLKey].(string)
		if classify != nil {
			if typeName, broken := classify(m, resourceKey); broken {
				if u == "" {
					continue // sin fullUrl nadie la nombra
				}
				target := map[string]any{}
				if x.lost == nil {
					x.lost = map[uintptr]string{}
				}
				x.lost[reflect.ValueOf(target).Pointer()] = typeName
				x.byFullURL[u] = append(x.byFullURL[u], target)
				x.broken = append(x.broken, brokenTarget{bundle: bundle, target: target})
				continue
			}
		}
		r, ok := m[resourceKey].(map[string]any)
		if !ok {
			continue
		}
		x.byFullURL[u] = append(x.byFullURL[u], r)
		x.hold(r, u)
	}
	x.offer(adopt)
	return x
}

// offer da a adopt los destinos vacíos de x, una sola vez por Adopter: sin entries rotas o sin adopter no hace
// nada, y un Adopter ya servido cuesta una búsqueda. Corre bajo x.mu, no bajo el almacén (AdoptEntry toma el suyo).
func (x *Index) offer(adopt Adopter) {
	if adopt == nil || len(x.broken) == 0 {
		return
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if _, done := x.served[adopt]; done {
		return
	}
	for _, b := range x.broken {
		adopt.AdoptEntry(b.bundle, b.target)
	}
	if x.served == nil {
		x.served = map[Adopter]struct{}{}
	}
	x.served[adopt] = struct{}{}
}

// LostType dice si target, un destino de este índice, es el vacío de una entry cuyo recurso no es un recurso
// (por dirección), y el tipo que declara su posición.
func (x *Index) LostType(target map[string]any) (typeName string, ok bool) {
	if x == nil || target == nil {
		return "", false
	}
	typeName, ok = x.lost[reflect.ValueOf(target).Pointer()]
	return typeName, ok
}

// hold records u as the fullUrl of the entry that holds v's resources.
func (x *Index) hold(v any, u string) {
	switch v := v.(type) {
	case map[string]any:
		rt, isResource := v[resourceTypeKey].(string)
		if isResource {
			x.holder[reflect.ValueOf(v).Pointer()] = u
		}
		for k, c := range v {
			if rt == bundleType && k == entryKey {
				continue
			}
			x.hold(c, u)
		}
	case []any:
		for _, c := range v {
			x.hold(c, u)
		}
	}
}

// FullURLOf is the fullUrl of the entry that holds resource (the same value), or "".
func (x *Index) FullURLOf(resource map[string]any) string {
	if resource == nil {
		return ""
	}
	return x.holder[reflect.ValueOf(resource).Pointer()]
}

// Matches are the resources of the entries ref, made from an entry whose fullUrl is from, names.
func (x *Index) Matches(ref, from string) []map[string]any {
	target, version, ok := Target(ref, from)
	if !ok {
		return nil
	}
	var out []map[string]any
	for _, r := range x.byFullURL[target] {
		if OfVersion(r, version) {
			out = append(out, r)
		}
	}
	return out
}

// Find returns the resource ref, made from an entry whose fullUrl is from, names, and whether
// exactly one entry's does; ambiguous reports several.
func (x *Index) Find(ref, from string) (found map[string]any, ok, ambiguous bool) {
	m := x.Matches(ref, from)
	switch len(m) {
	case 0:
		return nil, false, false
	case 1:
		return m[0], true, false
	default:
		return nil, false, true
	}
}

// indexes holds the indexes of the Bundles one validation resolves references in, by Bundle.
type indexes struct {
	mu       sync.Mutex
	byBundle map[indexKey]*Index
}

// indexKey identifica un índice del almacén: el Bundle y el Classifier con que se armó, porque el índice
// depende de ambos (qué entries son rotas) y el resultado no puede depender de quién lo pidió primero.
type indexKey struct {
	bundle     uintptr
	classifier *classifierBox
}

// classifierBox da identidad de puntero a un Classifier (una función no es comparable).
type classifierBox struct{ c Classifier }

type indexesKey struct{}

type classifierKey struct{}

type adopterKey struct{}

// WithClassifier returns ctx with c, which the indexes built under it use to find the broken entries.
func WithClassifier(ctx context.Context, c Classifier) context.Context {
	if c == nil {
		return context.WithValue(ctx, classifierKey{}, (*classifierBox)(nil))
	}
	return context.WithValue(ctx, classifierKey{}, &classifierBox{c: c})
}

// ShareClassifier devuelve una función que instala c en un ctx siempre con la misma identidad: los índices que
// se arman bajo ella comparten almacén (IndexOf) entre llamadas, a diferencia de WithClassifier, que da una
// identidad nueva en cada instalación.
func ShareClassifier(c Classifier) func(context.Context) context.Context {
	box := &classifierBox{c: c}
	return func(ctx context.Context) context.Context {
		return context.WithValue(ctx, classifierKey{}, box)
	}
}

func classifierBoxFrom(ctx context.Context) *classifierBox {
	if ctx == nil {
		return nil
	}
	b, _ := ctx.Value(classifierKey{}).(*classifierBox)
	return b
}

// ClassifierFrom returns the Classifier of ctx, or nil.
func ClassifierFrom(ctx context.Context) Classifier {
	if ctx == nil {
		return nil
	}
	if b := classifierBoxFrom(ctx); b != nil {
		return b.c
	}
	return nil
}

// WithAdopter returns ctx with adopt, which receives the empty target of each broken entry an index built
// under it makes, with the Bundle it is an entry of.
func WithAdopter(ctx context.Context, adopt Adopter) context.Context {
	return context.WithValue(ctx, adopterKey{}, adopt)
}

// WithIndexes returns ctx with a new store of Bundle indexes, for one validation: its conformance
// checks share it. A store keys Bundles by address, so it must not outlive the validation.
func WithIndexes(ctx context.Context) context.Context {
	return context.WithValue(ctx, indexesKey{}, &indexes{byBundle: map[indexKey]*Index{}})
}

// EnsureIndexes returns ctx with a store of Bundle indexes, unless it has one.
func EnsureIndexes(ctx context.Context) context.Context {
	if _, ok := ctx.Value(indexesKey{}).(*indexes); ok {
		return ctx
	}
	return WithIndexes(ctx)
}

// IndexOf returns the index of bundle, from ctx's store when it has one (built once), else new.
func IndexOf(ctx context.Context, bundle map[string]any) *Index {
	var store *indexes
	if ctx != nil {
		store, _ = ctx.Value(indexesKey{}).(*indexes)
	}
	var adopt Adopter
	if ctx != nil {
		adopt, _ = ctx.Value(adopterKey{}).(Adopter)
	}
	if store == nil {
		x := newIndex(bundle, ClassifierFrom(ctx), nil)
		x.offer(adopt)
		return x
	}
	key := indexKey{bundle: reflect.ValueOf(bundle).Pointer(), classifier: classifierBoxFrom(ctx)}
	store.mu.Lock()
	x, ok := store.byBundle[key]
	if !ok {
		x = newIndex(bundle, ClassifierFrom(ctx), nil)
		store.byBundle[key] = x
	}
	store.mu.Unlock()
	// Un índice armado antes, bajo otro índice de Scopes (o sin él), sigue necesitando que éste conozca sus
	// destinos vacíos: se ofrecen una vez por Adopter, fuera del almacén.
	x.offer(adopt)
	return x
}
