package structural

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/gofhir/validator/v2/internal/exactjson"
	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/registry"
)

// Normalized is a resource as the HL7 validator's parser leaves it (Normalize).
type Normalized struct {
	// Issues are the values written otherwise than their elements say, at their paths as written.
	Issues *issue.Result
	// Raw is the JSON of the resource as left, numbers as the source spells them: the source
	// itself when nothing was dropped.
	Raw []byte

	edits *edits
	// lost son las posiciones de las que se quitó un objeto que no es un recurso (LostResource)
	lost map[elementKey]lostResource
	// empty are the objects written empty, reported; hadContent the objects that, as written, held
	// one or a value that was dropped. Both by address, holding them.
	empty, hadContent objects
}

// objects is a set of objects by address, which holds them (an address is not reused while it
// does).
type objects map[uintptr]map[string]any

func (o objects) has(m map[string]any) bool {
	_, ok := o[reflect.ValueOf(m).Pointer()]
	return m != nil && ok
}

func (o *objects) add(m map[string]any) {
	if *o == nil {
		*o = objects{}
	}
	(*o)[reflect.ValueOf(m).Pointer()] = m
}

// LostResource dice si de la posición key de holder, un objeto de la instancia ya editada, se quitó un objeto que
// no es un recurso (un recurso sin resourceType válido, json.html#resources), y el tipo que declara esa posición
// (ElementDefinition.type.code: Bundle.entry.resource declara «Resource»). Normalize lo quita para que ninguna
// fase lo lea, pero la posición sigue siendo un destino de referencia (ADR-005): quien lo necesita lo pregunta
// por el objeto que la tenía y la clave. No lo registra el arreglo escrito para un elemento que no se repite,
// que es un error de forma y no un recurso roto.
func (n *Normalized) LostResource(holder map[string]any, key string) (typeName string, ok bool) {
	if n == nil || holder == nil {
		return "", false
	}
	l, ok := n.lost[elementKey{reflect.ValueOf(holder).Pointer(), key}]
	return l.typeName, ok
}

// Written is the path, as the source writes it, of a value at path in the resource as left: the
// items after a dropped one are renumbered, and the one item of an array made of a single value
// written where the array goes has no index in the source.
func (n *Normalized) Written(path string) string {
	if n == nil || n.edits == nil || len(n.edits.arrays) == 0 {
		return path
	}
	return n.edits.written(path, false)
}

// WrittenResources es la ruta de un valor en path, de la instancia ya editada, tal como la informa el
// validador de HL7: escrita solo en los arreglos de los que se quitó un objeto que no es un recurso, cuyos
// ítems siguientes conservan su índice escrito (HL7 deja un nodo vacío en su lugar). En los demás arreglos
// queda como en la instancia editada, renumerada después de los valores quitados por su forma. Se traduce
// el prefijo que es una ruta de la instancia: un segmento que no lo es (un fragmento de FHIRPath, el nombre
// de un slice) y lo que sigue quedan sin cambios, como en Written.
func (n *Normalized) WrittenResources(path string) string {
	if n == nil || n.edits == nil || len(n.edits.arrays) == 0 {
		return path
	}
	return n.edits.written(path, true)
}

// ContentJudged reports whether the content of m, an object of the resource as left, was judged on
// the source, as HL7's parser judges it, and is not to be judged again on m: an empty object
// (reported), or one that had content as written (HadContent). An element has a value or children
// (ele-1): the source says whether it has.
func (n *Normalized) ContentJudged(m map[string]any) bool {
	return n != nil && (n.empty.has(m) || n.hadContent.has(m))
}

// HadContent reports whether m, an object of the resource as left, held as written content that it
// does not hold for FHIRPath: an empty object, or a value written otherwise than its element says,
// dropped. Judged on its content as written, it has content.
func (n *Normalized) HadContent(m map[string]any) bool {
	return n != nil && n.hadContent.has(m)
}

// Normalize checks the shape of every value of data, a resource of definition sd parsed from raw,
// as the HL7 validator's parser does (json.html), and leaves data as that parser leaves it: a value
// written otherwise than its element says is reported, with its path as written, and dropped, an
// array's item with it (the items after it renumbered; a primitive's "_key" item with it); a single
// object written where an array goes becomes the array's one item. The shape depends on the base
// definitions alone, not on a profile: it is checked once. The phases that validate data afterwards
// see what the HL7 validator sees: no invariant, cardinality or binding reads a value it dropped.
func (v *Validator) Normalize(data map[string]any, raw []byte, sd *registry.StructureDefinition) *Normalized {
	n := &Normalized{Issues: issue.GetPooledResult(), Raw: raw}
	if sd == nil || sd.Type == "" {
		return n
	}
	idx := v.getOrBuildIndex(sd)
	ctx := &validationContext{rootSD: sd, rootIdx: idx, edits: &edits{}}
	all := issue.GetPooledResult()
	defer issue.ReleaseResult(all)
	v.validateElement(data, sd.Type, sd.Type, idx, ctx, all)
	n.empty, n.hadContent = ctx.edits.empties, ctx.edits.holders
	n.lost = ctx.edits.lost
	applied := len(ctx.edits.byElement) == 0
	if !applied {
		var left []byte
		if left, applied = ctx.edits.apply(data, raw); applied {
			n.Raw, n.edits = left, ctx.edits
			for _, x := range ctx.edits.byElement {
				if !x.wrapped {
					n.hadContent.add(x.parent)
				}
			}
		}
	}
	for _, is := range all.Issues {
		switch issue.DiagnosticID(is.MessageID) {
		case issue.DiagStructureEmptyObject, issue.DiagStructureArrayEmpty:
			n.Issues.AddIssue(is)
		case issue.DiagStructureArrayExpected, issue.DiagStructureObjectExpected, issue.DiagStructureValueExpected,
			issue.DiagStructureNoResourceType, issue.DiagStructureResourceTypeWrongJSONType, issue.DiagStructureUnknownResource:
			if applied { // else data is as written, and the structural phase reports them on it
				n.Issues.AddIssue(is)
			}
		}
	}
	return n
}

// edits are how a parser that drops misshapen values leaves an instance, by element: its parent
// object and key. A nil *edits records nothing.
type edits struct {
	byElement map[elementKey]*edit
	order     []elementKey
	// arrays are the arrays whose items are renumbered or made of a single value, by their path as
	// written: how a path in the instance as left is written (written)
	arrays map[string]*arrayEdit
	// empties are the objects written empty, and holders the objects that hold one
	empties, holders objects
	// lost son las posiciones de las que se quitó un objeto que no es un recurso (Normalized.LostResource)
	lost map[elementKey]lostResource
}

// lostResource es la posición de la que se quitó un objeto que no es un recurso: el objeto que la tenía, que
// retiene su dirección, y el tipo que la posición declara.
type lostResource struct {
	holder   map[string]any
	typeName string
}

type elementKey struct {
	parent uintptr
	key    string
}

// edit is what becomes of one element of parent: dropped, made an array of its one value, or some
// of its items dropped (by index).
type edit struct {
	parent  map[string]any
	key     string
	dropped bool
	wrapped bool
	drop    []int
}

// arrayEdit es cómo están escritos los ítems de un arreglo de la instancia editada: los índices quitados, o
// wrapped si el arreglo es un solo valor escrito donde va el arreglo. El campo resources guarda, entre los
// quitados, los de objetos que no son un recurso (dropResource): HL7 deja un nodo vacío en su lugar, así que los ítems
// siguientes conservan su índice escrito en las rutas que informa (WrittenResources), a diferencia de los
// que siguen a un valor mal escrito.
type arrayEdit struct {
	dropped   []int
	resources []int
	wrapped   bool
}

func (e *edits) at(parent map[string]any, key string) *edit {
	k := elementKey{reflect.ValueOf(parent).Pointer(), key}
	if x, ok := e.byElement[k]; ok {
		return x
	}
	if e.byElement == nil {
		e.byElement = map[elementKey]*edit{}
	}
	x := &edit{parent: parent, key: key}
	e.byElement[k] = x
	e.order = append(e.order, k)
	return x
}

func (e *edits) array(path string) *arrayEdit {
	if e.arrays == nil {
		e.arrays = map[string]*arrayEdit{}
	}
	a, ok := e.arrays[path]
	if !ok {
		a = &arrayEdit{}
		e.arrays[path] = a
	}
	return a
}

// drop drops key from parent, and its "_key" sibling with it when it is a primitive's.
func (e *edits) drop(parent map[string]any, key string, primitive bool) {
	if e == nil {
		return
	}
	e.at(parent, key).dropped = true
	if _, ok := parent["_"+key]; primitive && ok {
		e.at(parent, "_"+key).dropped = true
	}
}

// dropItem drops item i of key's array, at path as written, and the "_key" item aligned with it when
// it is a primitive's. An item is dropped once, whichever of the two is misshapen.
func (e *edits) dropItem(parent map[string]any, key string, i int, primitive bool, path string) {
	if e == nil {
		return
	}
	x := e.at(parent, key)
	if slices.Contains(x.drop, i) {
		return
	}
	x.drop = append(x.drop, i)
	a := e.array(path)
	a.dropped = append(a.dropped, i)
	if siblings, ok := parent["_"+key].([]any); primitive && ok && i < len(siblings) {
		y := e.at(parent, "_"+key)
		y.drop = append(y.drop, i)
		s := e.array(path[:strings.LastIndex(path, ".")+1] + "_" + key)
		s.dropped = append(s.dropped, i)
	}
}

// dropResource quita el ítem i del arreglo de key, en path tal como está escrito: un objeto en posición de
// recurso que no es un recurso (resourceType ausente, que no es un string, vacío o de un tipo desconocido).
// Es como dropItem, pero HL7 conserva su lugar, así que la renumeración no se informa (arrayEdit.resources).
// No es un primitivo: no hay ítem "_key" que quitar con él.
func (e *edits) dropResource(parent map[string]any, key string, i int, path string) {
	if e == nil {
		return
	}
	x := e.at(parent, key)
	if slices.Contains(x.drop, i) {
		return
	}
	x.drop = append(x.drop, i)
	a := e.array(path)
	a.dropped = append(a.dropped, i)
	a.resources = append(a.resources, i)
}

// lose registra que se quitó de la posición key de parent un objeto que no es un recurso; declared es el tipo que
// la posición declara.
func (e *edits) lose(parent map[string]any, key, declared string) {
	if e == nil {
		return
	}
	if e.lost == nil {
		e.lost = map[elementKey]lostResource{}
	}
	e.lost[elementKey{reflect.ValueOf(parent).Pointer(), key}] = lostResource{holder: parent, typeName: declared}
}

// empty records m, an empty object, and parent, the object that holds it, as judged on the source.
func (e *edits) empty(parent, m map[string]any) {
	if e == nil {
		return
	}
	e.empties.add(m)
	e.holders.add(parent)
}

// wrap makes key's single value, at path as written, the one item of an array.
func (e *edits) wrap(parent map[string]any, key, path string) {
	if e == nil {
		return
	}
	e.at(parent, key).wrapped = true
	e.array(path).wrapped = true
}

// apply makes the edits on data and on its exact twin decoded from raw, and returns the twin's
// JSON; data is left as it is when the twin cannot be read or written.
func (e *edits) apply(data map[string]any, raw []byte) ([]byte, bool) {
	twins := exactjson.New(data, raw)
	root := twins.Of(data) // pairs every object before any is changed
	if root == nil {
		return raw, false
	}
	type pair struct{ parsed, exact map[string]any }
	targets := make([]pair, 0, len(e.order))
	for _, k := range e.order {
		x := e.byElement[k]
		twin := twins.Of(x.parent)
		if twin == nil {
			return raw, false
		}
		targets = append(targets, pair{x.parent, twin})
	}
	for i, k := range e.order {
		x := e.byElement[k]
		x.on(targets[i].parsed)
		x.on(targets[i].exact)
	}
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	if enc.Encode(root) != nil {
		return raw, false
	}
	return bytes.TrimRight(out.Bytes(), "\n"), true
}

// on makes the edit on parent, the parsed object or its exact twin. An array left with no item is
// dropped: an empty array is no value (json.html).
func (x *edit) on(parent map[string]any) {
	switch value := parent[x.key]; {
	case x.dropped:
		delete(parent, x.key)
	case x.wrapped:
		parent[x.key] = []any{value}
	default:
		items, ok := value.([]any)
		if !ok {
			return
		}
		items = slices.Clone(items)
		drop := slices.Compact(slices.Sorted(slices.Values(x.drop)))
		for _, i := range slices.Backward(drop) {
			if i < len(items) {
				items = slices.Delete(items, i, i+1)
			}
		}
		if len(items) == 0 {
			delete(parent, x.key)
			return
		}
		parent[x.key] = items
	}
}

// written is the path, as the source writes it, of path in the instance as left (Normalized.Written).
// Con resourcesOnly, solo se escriben los arreglos de los que se quitó un objeto que no es un recurso: en
// ellos el índice es el que informa HL7 (el escrito, menos los valores quitados antes por su forma); en los
// demás es el de la instancia editada (WrittenResources).
func (e *edits) written(path string, resourcesOnly bool) string {
	segments := strings.Split(path, ".")
	var out strings.Builder
	out.WriteString(segments[0])
	element := segments[0]
	for _, seg := range segments[1:] {
		name, index, indexed := splitIndex(seg)
		element += "." + name
		out.WriteString("." + name)
		if !indexed {
			continue
		}
		shown := index // el índice que lleva la salida
		if a, ok := e.arrays[element]; ok {
			if a.wrapped && index == 0 {
				if !resourcesOnly {
					continue // a single value written where the array goes: no index as written
				}
				out.WriteString("[0]")
				continue
			}
			for _, d := range slices.Sorted(slices.Values(a.dropped)) {
				if d <= index {
					index++
				}
			}
			if !resourcesOnly {
				shown = index
			} else if len(a.resources) > 0 {
				shown = hl7Index(index, a)
			}
		}
		element += fmt.Sprintf("[%d]", index)
		fmt.Fprintf(&out, "[%d]", shown)
	}
	return out.String()
}

// hl7Index es el índice que HL7 informa para el ítem de a escrito en written: el escrito, menos los ítems
// anteriores quitados por su forma, que HL7 renumera; los que no son un recurso conservan su lugar. Cada
// eliminación se compara con el índice escrito, no con uno ya descontado (code review R1).
func hl7Index(written int, a *arrayEdit) int {
	shape := 0
	for _, d := range a.dropped {
		if d < written && !slices.Contains(a.resources, d) {
			shape++
		}
	}
	return written - shape
}

// splitIndex splits a path segment "name[3]" into its name and index.
func splitIndex(seg string) (name string, index int, indexed bool) {
	open := strings.IndexByte(seg, '[')
	if open < 0 || !strings.HasSuffix(seg, "]") {
		return seg, 0, false
	}
	i, err := strconv.Atoi(seg[open+1 : len(seg)-1])
	if err != nil {
		return seg, 0, false
	}
	return seg[:open], i, true
}
