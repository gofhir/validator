package structural

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/gofhir/validator/v2/internal/exactjson"
	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/location"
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
	// rolledBack es que las ediciones no se aplicaron (el gemelo exacto no se pudo leer o escribir): el modelo y Raw son los de
	// la fuente y las fases posteriores informan lo que Normalize no
	rolledBack bool
	// lost son las posiciones en que un nodo vacío reemplazó a un objeto que no es un recurso (LostResource)
	lost map[elementKey]lostResource
	// empty are the objects written empty, reported; hadContent the objects that, as written, held
	// one or a value that was dropped. Both by address, holding them.
	empty, hadContent objects
	// underReference son los objetos que cuelgan de un elemento con contentReference (el elemento y todo lo que tiene dentro), por
	// dirección: ahí Normalize no quita las desconocidas y ele-1 se juzga con el filtro de main (UnderContentReference)
	underReference objects
	// placeholders son los nodos vacíos que Normalize puso en la posición de un recurso roto, por dirección
	placeholders placeholders
	// emptyResources son los objetos vacíos escritos en la fuente en la posición de un recurso: no son un nodo de
	// Normalize (se informan y se validan como escritos), pero su posición declara un tipo
	emptyResources placeholders
	// coerced son las posiciones cuyo valor, de otro tipo JSON que el de su primitivo, Normalize informó y coaccionó
	// (ADR-006), por identidad del padre, clave e índice
	coerced map[coerceKey]map[string]any
}

// coerceKey es la identidad de una posición coaccionada: el objeto que tiene el valor (su dirección), su clave y su
// índice en el arreglo (-1 si el elemento no es un arreglo), el que queda en la instancia ya editada.
type coerceKey struct {
	parent uintptr
	key    string
	index  int
}

// Coerced dice si el valor de key en parent, un objeto de la instancia ya editada, en el índice index de su arreglo
// (-1 si el elemento no es un arreglo), tenía el tipo JSON equivocado para su primitivo: Normalize lo informó (con su
// ruta como está escrita) y lo dejó como el tipo lo pide, o, si su texto no parsea, como el string escrito
// (ADR-006). La fase de primitivos no informa el tipo otra vez y valida el formato del texto. Es seguro sobre un
// *Normalized nil.
func (n *Normalized) Coerced(parent map[string]any, key string, index int) bool {
	if n == nil || parent == nil || len(n.coerced) == 0 {
		return false
	}
	_, ok := n.coerced[coerceKey{reflect.ValueOf(parent).Pointer(), key, index}]
	return ok
}

// placeholders son los nodos vacíos puestos en lugar de un objeto que no es un recurso, por dirección: cada uno retiene
// el nodo (su dirección no se reutiliza mientras viva) y el tipo que declara su posición.
type placeholders map[uintptr]placeholder

type placeholder struct {
	node     map[string]any
	typeName string
}

func (p *placeholders) add(m map[string]any, typeName string) {
	if *p == nil {
		*p = placeholders{}
	}
	(*p)[reflect.ValueOf(m).Pointer()] = placeholder{m, typeName}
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

// LostResource dice si en la posición key de holder, un objeto de la instancia ya editada, un nodo vacío reemplazó
// a un objeto que no es un recurso (un recurso sin resourceType válido, json.html#resources), y el tipo que declara esa posición
// (ElementDefinition.type.code: Bundle.entry.resource declara «Resource»). Normalize lo reemplaza para que ninguna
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

// Placeholder dice si m es uno de los nodos vacíos que Normalize puso en la posición de un objeto que no es un
// recurso (ADR-005): el objeto roto no se lee, pero su posición sigue ocupada. Un objeto vacío escrito en la fuente
// no lo es. Es seguro sobre un *Normalized nil.
func (n *Normalized) Placeholder(m map[string]any) bool {
	_, ok := n.PlaceholderType(m)
	return ok
}

// PlaceholderType dice si m es un nodo vacío de Normalize (Placeholder) y el tipo que declara su posición
// (ElementDefinition.type.code: contained declara «Resource»).
func (n *Normalized) PlaceholderType(m map[string]any) (typeName string, ok bool) {
	if n == nil || m == nil {
		return "", false
	}
	p, ok := n.placeholders[reflect.ValueOf(m).Pointer()]
	return p.typeName, ok
}

// PositionType dice si m es el nodo vacío de un objeto que no es un recurso (PlaceholderType) o un objeto vacío escrito
// en la fuente en la posición de un recurso, y el tipo que declara esa posición. El segundo no se salta (Placeholder
// es falso): se informa y se valida como está escrito, pero tiene la posición de un recurso.
func (n *Normalized) PositionType(m map[string]any) (typeName string, ok bool) {
	if typeName, ok = n.PlaceholderType(m); ok || n == nil || m == nil {
		return typeName, ok
	}
	p, ok := n.emptyResources[reflect.ValueOf(m).Pointer()]
	return p.typeName, ok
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
// validador de HL7: como Written, salvo que el único ítem de un arreglo escrito como un solo valor lleva su índice
// [0]. Un objeto que no es un recurso no se quita (lo reemplaza un nodo vacío), así que no desplaza los índices que
// siguen; los valores mal escritos quitados sí, y se renumeran como en Written. Se traduce el prefijo que es una
// ruta de la instancia: un segmento que no lo es (un fragmento de FHIRPath, el nombre de un slice) y lo que sigue
// quedan sin cambios, como en Written.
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
//
// Deprecated: el validador ya no la usa para ele-1 salvo si las ediciones no se aplicaron (RolledBack) y bajo un elemento con
// contentReference (UnderContentReference): Normalize quita las propiedades desconocidas y ele-1 se evalúa sobre el modelo que deja,
// como lo evalúa HL7. Conserva su comportamiento.
func (n *Normalized) ContentJudged(m map[string]any) bool {
	return n != nil && (n.empty.has(m) || n.hadContent.has(m))
}

// UnderContentReference dice si m, un objeto del recurso como lo deja Normalize, cuelga de un elemento con contentReference: es el
// elemento o está dentro de él. Bajo la referencia Normalize no quita las desconocidas (el modelo conserva lo escrito), así que
// ele-1 de esos objetos se juzga con el filtro de main 130aabf6 (ContentJudged, HadContent): un objeto escrito vacío, o que perdió un
// valor mal escrito, no da ele-1 otra vez. Los demás se juzgan sobre el modelo. Es seguro sobre un *Normalized nil.
func (n *Normalized) UnderContentReference(m map[string]any) bool {
	return n != nil && n.underReference.has(m)
}

// HadContent reports whether m, an object of the resource as left, held as written content that it
// does not hold for FHIRPath: an empty object, or a value written otherwise than its element says,
// dropped. Judged on its content as written, it has content.
//
// Deprecated: el validador ya no la usa para ele-1 salvo si las ediciones no se aplicaron (RolledBack) y bajo un elemento con
// contentReference (UnderContentReference): Normalize quita las propiedades desconocidas y ele-1 se evalúa sobre el modelo que deja,
// como lo evalúa HL7. Conserva su comportamiento.
func (n *Normalized) HadContent(m map[string]any) bool {
	return n != nil && n.hadContent.has(m)
}

// RolledBack dice si las ediciones de Normalize no se aplicaron (no se pudo escribir el gemelo exacto): el modelo y Raw son los
// de la fuente, sin las propiedades desconocidas quitadas, y quien dependa de ellas tiene que juzgar sobre lo escrito. Es seguro
// sobre un *Normalized nil.
func (n *Normalized) RolledBack() bool {
	return n != nil && n.rolledBack
}

// Normalize checks the shape of every value of data, a resource of definition sd parsed from raw,
// as the HL7 validator's parser does (json.html), and leaves data as that parser leaves it: a value
// written otherwise than its element says is reported, with its path as written, and dropped, an
// array's item with it (the items after it renumbered; a primitive's "_key" item with it); a single
// object written where an array goes becomes the array's one item. The shape depends on the base
// definitions alone, not on a profile: it is checked once. The phases that validate data afterwards
// see what the HL7 validator sees: no invariant, cardinality or binding reads a value it dropped.
func (v *Validator) Normalize(data map[string]any, raw []byte, sd *registry.StructureDefinition) *Normalized {
	if sd == nil || sd.Type == "" {
		return &Normalized{Issues: issue.GetPooledResult(), Raw: raw}
	}
	n, ok := v.normalize(data, raw, sd, true)
	if !ok {
		// Las ediciones no se aplicaron: la entrada sigue intacta y se repite el recorrido de siempre, sin elegir alternativas ni
		// quitar nada y sin aplicar ediciones: solo produce los diagnósticos que dependen de la fuente (las perdedoras, las
		// desconocidas y las formas las informa después la fase estructural sobre lo escrito)
		n, _ = v.normalize(data, raw, sd, false)
		n.rolledBack = true
	}
	return n
}

// normalize es el recorrido de Normalize. Con selecting, se queda con una variante por elemento de elección y descarta las demás
// (plan 2026-12-20-choice-variant-selection), quita las propiedades desconocidas alcanzables (plan 2026-12-10-ele1-unknown-only) y
// aplica las ediciones: ok es falso, sin tocar data ni raw, si no se pudieron aplicar, para que el llamador repita el recorrido sin
// elegir. Sin selecting no aplica nada: solo produce los diagnósticos que dependen de la fuente.
func (v *Validator) normalize(data map[string]any, raw []byte, sd *registry.StructureDefinition, selecting bool) (n *Normalized, ok bool) {
	n = &Normalized{Issues: issue.GetPooledResult(), Raw: raw}
	idx := v.getOrBuildIndex(sd)
	ctx := &validationContext{rootSD: sd, rootIdx: idx, edits: &edits{}, selecting: selecting, resource: data}
	all := issue.GetPooledResult()
	defer issue.ReleaseResult(all)
	v.validateElement(data, sd.Type, sd.Type, idx, ctx, all)
	n.empty, n.hadContent, n.underReference = ctx.edits.empties, ctx.edits.holders, ctx.edits.reference
	applied := false
	var kept map[int]struct{}
	if selecting {
		survivors := ctx.edits.settle(data)
		// La supervivencia de una desconocida se decide después de todas las ediciones de su padre y de su ítem
		kept = ctx.edits.settleUnknowns(data)
		applied = len(ctx.edits.byElement) == 0
		if !applied {
			var left []byte
			if left, applied = ctx.edits.apply(data, raw); !applied {
				issue.ReleaseResult(n.Issues)
				return nil, false
			}
			n.Raw, n.edits = left, ctx.edits
			for _, x := range ctx.edits.byElement {
				// Un descarte, o una desconocida quitada, no marca a su dueño: solo lo marcan los motivos de siempre (v.markLoser)
				if !x.wrapped && !x.onlyCoerces() && !x.discard {
					n.hadContent.add(x.parent)
				}
			}
			// Un valor coaccionado se informa en su ruta escrita, una vez, y queda marcado con su índice final
			for _, c := range survivors {
				n.Issues.AddErrorWithID(issue.DiagTypeWrongJSONType, map[string]any{"expected": c.kind}, c.path)
				if n.coerced == nil {
					n.coerced = map[coerceKey]map[string]any{}
				}
				n.coerced[coerceKey{reflect.ValueOf(c.parent).Pointer(), c.key, c.final}] = c.parent
			}
			ctx.edits.locateDiscards(raw, all)
		}
		// Lo que depende de las ediciones se publica solo si se aplicaron (vuelta atrás)
		n.lost = ctx.edits.lost
	}
	n.placeholders = ctx.edits.placeholders // apply los pone
	n.emptyResources = ctx.edits.emptyResources
	n.publish(all, kept, applied, selecting)
	return n, true
}

// publish copia a n.Issues los informes del recorrido que Normalize publica, en el orden del recorrido: kept son los índices de
// las desconocidas que se quitaron y applied dice si las ediciones se aplicaron.
func (n *Normalized) publish(all *issue.Result, kept map[int]struct{}, applied, selecting bool) {
	for i, is := range all.Issues {
		switch issue.DiagnosticID(is.MessageID) {
		case issue.DiagStructureEmptyObject, issue.DiagStructureArrayEmpty:
			n.Issues.AddIssue(is)
		case issue.DiagStructureArrayExpected, issue.DiagStructureObjectExpected, issue.DiagStructureValueExpected,
			issue.DiagStructureNoResourceType, issue.DiagStructureResourceTypeWrongJSONType, issue.DiagStructureUnknownResource:
			if applied { // else data is as written, and the structural phase reports them on it
				n.Issues.AddIssue(is)
			}
		case issue.DiagStructureChoiceMutualExclusion:
			// El descarte de una variante, de un recorrido que elige; el agregado del que no lo hace es de ValidateData
			if applied && selecting {
				n.Issues.AddIssue(is)
			}
		case issue.DiagStructureUnknownElement:
			// Solo la que se quitó: las demás (de un objeto sin snapshot, o sin que las ediciones se apliquen) las informa la
			// fase estructural, sobre lo que queda
			if _, removed := kept[i]; removed {
				n.Issues.AddIssue(is)
			}
		}
	}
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
	// lost son las posiciones en que un nodo vacío reemplazó a un objeto que no es un recurso (Normalized.LostResource)
	lost map[elementKey]lostResource
	// placeholders son los nodos vacíos puestos en lugar de un objeto que no es un recurso (Normalized.Placeholder)
	placeholders placeholders
	// emptyResources son los objetos vacíos escritos en la posición de un recurso (Normalized.PositionType)
	emptyResources placeholders
	// discards son las claves de alternativas que no se leen, en el orden en que se informan (Normalize elige una variante
	// por elemento de elección)
	discards []discard
	// unknowns son las propiedades desconocidas que Normalize quita si siguen en la instancia (settleUnknowns)
	unknowns []unknownProp
	// reference son los objetos que cuelgan de un elemento con contentReference (validationContext.underReference)
	reference objects
	// reached son los objetos que quedan bajo la raíz tras los borrados (reach), calculados una vez
	reached map[uintptr]bool
	// pending son los valores de otro tipo JSON que el de su primitivo, anotados al recorrer: un borrado de
	// cualquier otra propiedad del mismo valor prevalece (settle)
	pending []*coercion
}

// discard es la clave literal de una variante de un elemento de elección que no se lee: su informe es el
// all.Issues[issueAt] del recorrido, y path es su ruta literal en la fuente (con el "_" de la sombra de un primitivo), con
// la que se ubica.
type discard struct {
	issueAt int
	path    string
}

// unknownProp es una propiedad desconocida de parent: su informe es el all.Issues[issueAt] del recorrido.
type unknownProp struct {
	parent  map[string]any
	key     string
	issueAt int
}

// coercion es un valor, de otro tipo JSON que el de su primitivo, que Normalize informa y coacciona (ADR-006).
type coercion struct {
	parent map[string]any
	key    string
	index  int    // el índice escrito en la fuente; -1 si el elemento no es un arreglo
	final  int    // el índice que queda tras los borrados del arreglo (settle)
	kind   string // el tipo JSON que pide el primitivo (primitive.JSONKind)
	path   string // la ruta del valor como está escrita
	// format es la regex del texto de un primitivo numérico, o nil
	format *regexp.Regexp
	// parsedValue y exactValue son el valor coaccionado en la instancia y en su gemelo exacto (apply)
	parsedValue, exactValue any
}

// settle descarta las coerciones cuyo valor otra edición borra (un borrado prevalece, no hay valor ni marca), o cuyo
// objeto padre deja de estar en la instancia porque se borra o se reemplaza un ancestro (plan §12, R1-1), registra
// las demás en su elemento y devuelve esas, con su índice final: el de la fuente menos los ítems quitados antes.
// La alcanzabilidad desde root, la raíz de la instancia, solo se calcula si hay coerciones pendientes.
func (e *edits) settle(root map[string]any) []*coercion {
	if len(e.pending) == 0 {
		return nil
	}
	reached := e.reach(root)
	var survivors []*coercion
	// los índices borrados de cada elemento, ordenados y sin repetir, una sola vez por elemento: con muchas
	// coerciones en un arreglo, ordenarlos por cada una sería cuadrático
	dropped := map[*edit][]int{}
	for _, c := range e.pending {
		if reached != nil && !reached[reflect.ValueOf(c.parent).Pointer()] {
			continue
		}
		x := e.byElement[elementKey{reflect.ValueOf(c.parent).Pointer(), c.key}]
		var sorted []int
		if x != nil && c.index >= 0 && len(x.drop) > 0 {
			var ok bool
			if sorted, ok = dropped[x]; !ok {
				sorted = slices.Compact(slices.Sorted(slices.Values(x.drop)))
				dropped[x] = sorted
			}
		}
		at, found := slices.BinarySearch(sorted, c.index) // at: los ítems quitados antes de c.index
		if x != nil && (x.dropped || x.replaced || x.wrapped || (c.index >= 0 && found)) {
			continue
		}
		c.final = c.index
		if sorted != nil {
			c.final -= at
		}
		x = e.at(c.parent, c.key)
		x.coerce = append(x.coerce, c)
		survivors = append(survivors, c)
	}
	return survivors
}

// settleUnknowns decide qué desconocidas anotadas (unknown) se quitan: las que siguen en la instancia una vez aplicados todos los
// borrados y reemplazos de su padre y de sus ancestros (una bajo un valor mal formado que se quita no se alcanza: no se informa ni se
// quita). Registra su quita, que no marca al dueño (discard), y devuelve los índices de sus informes en el recorrido.
func (e *edits) settleUnknowns(root map[string]any) map[int]struct{} {
	if len(e.unknowns) == 0 {
		return nil
	}
	reached := e.reach(root)
	kept := make(map[int]struct{}, len(e.unknowns))
	for _, u := range e.unknowns {
		if reached != nil && !reached[reflect.ValueOf(u.parent).Pointer()] {
			continue
		}
		x := e.at(u.parent, u.key)
		x.dropped, x.discard = true, true
		kept[u.issueAt] = struct{}{}
	}
	return kept
}

// underReference anota m, un objeto que cuelga de un elemento con contentReference. Es seguro sobre un *edits nil.
func (e *edits) underReference(m map[string]any) {
	if e != nil {
		e.reference.add(m)
	}
}

// unknown anota key, una propiedad desconocida de parent cuyo informe es all.Issues[issueAt], para quitarla si se alcanza.
func (e *edits) unknown(parent map[string]any, key string, issueAt int) {
	if e == nil {
		return
	}
	e.unknowns = append(e.unknowns, unknownProp{parent, key, issueAt})
}

// reach son los objetos que quedan bajo root (reachable), o nil si no hay ediciones: sin ellas, nada se quita y todo padre sigue en
// la instancia. Se calcula una vez; las ediciones que se registran después (coerciones, desconocidas) no quitan nada que alcance.
func (e *edits) reach(root map[string]any) map[uintptr]bool {
	if len(e.byElement) == 0 {
		return nil
	}
	if e.reached == nil {
		e.reached = e.reachable(root)
	}
	return e.reached
}

// reachable son los objetos que quedan en la instancia bajo root una vez aplicados los borrados y reemplazos
// registrados: un valor o un ítem borrado o reemplazado se lleva todo lo que cuelga de él.
func (e *edits) reachable(root map[string]any) map[uintptr]bool {
	seen := map[uintptr]bool{}
	var walk func(m map[string]any)
	walk = func(m map[string]any) {
		p := reflect.ValueOf(m).Pointer()
		seen[p] = true
		for k, v := range m {
			x := e.byElement[elementKey{p, k}]
			if x != nil && (x.dropped || x.replaced) {
				continue
			}
			switch t := v.(type) {
			case map[string]any:
				walk(t)
			case []any:
				// hasDrop y hasReplace consultan un conjunto: slices.Contains por ítem sería cuadrático
				for i, item := range t {
					if o, ok := item.(map[string]any); ok && (x == nil || (!x.hasDrop(i) && !x.hasReplace(i))) {
						walk(o)
					}
				}
			}
		}
	}
	walk(root)
	return seen
}

// value es el valor coaccionado de c en la instancia o, con twin, en su gemelo exacto.
func (c *coercion) value(twin bool) any {
	if twin {
		return c.exactValue
	}
	return c.parsedValue
}

// convert decide el valor coaccionado de item, el valor del gemelo exacto (números con su literal): lo deja con el
// tipo JSON que pide el primitivo si su texto lo permite, o como el string escrito, que la fase de primitivos valida
// contra el formato del tipo.
//   - un string pide un número o un booleano escrito: su literal de la fuente (1.0 es "1.0", sin pasar por float64);
//   - un número pide un string de texto que cumple la regex del tipo y es un número JSON: el mismo literal, y en la
//     instancia el float64 que daría; si la regex lo acepta pero no es JSON ("+2" en integer de R5), su forma canónica;
//   - un boolean pide "true" o "false".
func (c *coercion) convert(item any) {
	var text string
	switch t := item.(type) {
	case json.Number:
		text = string(t)
	case bool:
		text = strconv.FormatBool(t)
	case string:
		text = t
	default:
		c.parsedValue, c.exactValue = item, item
		return
	}
	c.parsedValue, c.exactValue = text, text
	_, wasString := item.(string)
	switch c.kind {
	case "boolean":
		// Solo «true» y «false» tal cual: ParseBool acepta además «1», «t» o «TRUE».
		if b, err := strconv.ParseBool(text); wasString && err == nil && text == strconv.FormatBool(b) {
			c.parsedValue, c.exactValue = b, b
		}
	case "number":
		if !wasString || c.format == nil || !c.format.MatchString(text) {
			return
		}
		lit := strings.TrimPrefix(text, "+")
		if lit == "" || (lit[0] != '-' && (lit[0] < '0' || lit[0] > '9')) || !json.Valid([]byte(lit)) {
			return
		}
		if f, err := strconv.ParseFloat(lit, 64); err == nil {
			c.parsedValue, c.exactValue = f, json.Number(lit)
		}
	}
}

// lostResource es la posición en que un nodo vacío reemplazó a un objeto que no es un recurso: el objeto que la tenía, que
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
	// discard es que dropped quita la clave de una variante que no se lee (edits.discard) o una propiedad desconocida
	// (settleUnknowns), no un valor mal escrito: no marca a su dueño
	discard bool
	wrapped bool
	drop    []int
	dropSet map[int]struct{} // los mismos índices de drop, para consultarlos en O(1)
	// coerce son los valores que se dejan con el tipo JSON de su primitivo (settle)
	coerce []*coercion
	// replace son los ítems (por índice) y replaced el valor, de objetos que no son un recurso: un nodo vacío propio
	// los reemplaza, no se quitan
	replace    []int
	replaceSet map[int]struct{} // los mismos índices de replace, para consultarlos en O(1)
	replaced   bool
	declared   string // el tipo que declara la posición, de los nodos que reemplazan
}

// hasDrop dice si el ítem i ya está borrado; addDrop lo borra.
func (x *edit) hasDrop(i int) bool {
	_, ok := x.dropSet[i]
	return ok
}

func (x *edit) hasReplace(i int) bool {
	_, ok := x.replaceSet[i]
	return ok
}

func (x *edit) addDrop(i int) {
	if x.dropSet == nil {
		x.dropSet = map[int]struct{}{}
	}
	x.dropSet[i] = struct{}{}
	x.drop = append(x.drop, i)
}

// onlyCoerces dice si x no hace más que coaccionar valores: el elemento no pierde contenido.
func (x *edit) onlyCoerces() bool {
	return len(x.coerce) > 0 && !x.dropped && !x.replaced && !x.wrapped && len(x.drop) == 0 && len(x.replace) == 0
}

// arrayEdit es cómo están escritos los ítems de un arreglo de la instancia editada: los índices quitados, o
// wrapped si el arreglo es un solo valor escrito donde va el arreglo. Un ítem reemplazado por un nodo vacío no
// está aquí: no desplaza a los que le siguen.
type arrayEdit struct {
	dropped []int
	wrapped bool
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

// discard quita key de parent, la clave literal de una variante que no se lee de un elemento de elección, del mapa y del
// gemelo exacto. Su informe es all.Issues[issueAt] y path su ruta literal en la fuente.
func (e *edits) discard(parent map[string]any, key string, issueAt int, path string) {
	if e == nil {
		return
	}
	x := e.at(parent, key)
	x.dropped, x.discard = true, true
	e.discards = append(e.discards, discard{issueAt, path})
}

// locateDiscards pone en cada descarte informado en all la ubicación de su clave en raw, la fuente, con la
// convención de pkg/location: el desplazamiento justo después del nombre de la clave.
func (e *edits) locateDiscards(raw []byte, all *issue.Result) {
	if len(e.discards) == 0 {
		return
	}
	paths := make([]string, len(e.discards))
	for i, d := range e.discards {
		paths[i] = d.path
	}
	located := location.FindAll(raw, paths)
	for _, d := range e.discards {
		if loc := located[d.path]; loc != nil {
			all.Issues[d.issueAt].Location = &issue.Location{Line: loc.Line, Column: loc.Column}
		}
	}
}

// dropItem drops item i of key's array, at path as written, and the "_key" item aligned with it when
// it is a primitive's. An item is dropped once, whichever of the two is misshapen.
func (e *edits) dropItem(parent map[string]any, key string, i int, primitive bool, path string) {
	if e == nil {
		return
	}
	x := e.at(parent, key)
	if x.hasDrop(i) {
		return
	}
	x.addDrop(i)
	a := e.array(path)
	a.dropped = append(a.dropped, i)
	if siblings, ok := parent["_"+key].([]any); primitive && ok && i < len(siblings) {
		y := e.at(parent, "_"+key)
		y.addDrop(i)
		s := e.array(path[:strings.LastIndex(path, ".")+1] + "_" + key)
		s.dropped = append(s.dropped, i)
	}
}

// replaceItem reemplaza el ítem i del arreglo de key por un nodo vacío propio: un objeto en posición de recurso
// que no es un recurso (resourceType ausente, que no es un string o de un tipo desconocido). HL7 conserva su lugar
// (lo cuenta en la cardinalidad y en el slicing), así que no es un borrado: los ítems siguientes no cambian de
// índice. No es un primitivo: no hay ítem "_key" con él.
func (e *edits) replaceItem(parent map[string]any, key string, i int, declared string) {
	if e == nil {
		return
	}
	x := e.at(parent, key)
	x.declared = declared
	if _, ok := x.replaceSet[i]; !ok {
		if x.replaceSet == nil {
			x.replaceSet = map[int]struct{}{}
		}
		x.replaceSet[i] = struct{}{}
		x.replace = append(x.replace, i)
	}
}

// replaceValue reemplaza el valor de key, un elemento que no se repite, por un nodo vacío propio (replaceItem).
func (e *edits) replaceValue(parent map[string]any, key, declared string) {
	if e == nil {
		return
	}
	x := e.at(parent, key)
	x.replaced, x.declared = true, declared
}

// lose registra que en la posición key de parent un nodo vacío reemplazó a un objeto que no es un recurso; declared es el tipo que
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

// emptyResource registra m, un objeto vacío escrito en la posición de un recurso que declara typeName.
func (e *edits) emptyResource(m map[string]any, typeName string) {
	if e == nil {
		return
	}
	e.emptyResources.add(m, typeName)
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

// encodeTwin codifica root, la raíz del gemelo exacto ya editada. Es una variable para que un test inyecte su falla.
var encodeTwin = func(root map[string]any) ([]byte, error) {
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(root); err != nil {
		return nil, err
	}
	return bytes.TrimRight(out.Bytes(), "\n"), nil
}

// apply makes the edits on the exact twin decoded from raw, and returns the twin's JSON; only when it is encoded does it
// make them on data, so that data is left as it is, whole, when the twin cannot be read or written.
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
		for _, c := range x.coerce { // del gemelo exacto, que tiene los literales, antes de editar nada
			item := targets[i].exact[x.key]
			if items, ok := item.([]any); ok {
				if c.index < 0 || c.index >= len(items) {
					return raw, false
				}
				item = items[c.index]
			}
			c.convert(item)
		}
	}
	for i, k := range e.order {
		e.byElement[k].on(targets[i].exact, nil, true)
	}
	left, err := encodeTwin(root)
	if err != nil {
		return raw, false
	}
	for i, k := range e.order {
		e.byElement[k].on(targets[i].parsed, e.placeholders.add, false)
	}
	return left, true
}

// on makes the edit on parent, the parsed object or its exact twin. An array left with no item is
// dropped: an empty array is no value (json.html). A value that is no resource is replaced by an empty node of its
// own; register, when set, receives it (the parsed one: Normalized.Placeholder).
func (x *edit) on(parent map[string]any, register func(map[string]any, string), twin bool) {
	node := func() map[string]any {
		m := map[string]any{}
		if register != nil {
			register(m, x.declared)
		}
		return m
	}
	switch value := parent[x.key]; {
	case x.dropped:
		delete(parent, x.key)
	case x.replaced:
		parent[x.key] = node()
	case x.wrapped:
		if len(x.replace) > 0 {
			value = node()
		}
		parent[x.key] = []any{value}
	default:
		items, ok := value.([]any)
		if !ok {
			for _, c := range x.coerce {
				parent[x.key] = c.value(twin)
			}
			return
		}
		items = slices.Clone(items)
		for _, c := range x.coerce {
			if c.index >= 0 && c.index < len(items) {
				items[c.index] = c.value(twin)
			}
		}
		for _, i := range x.replace {
			if i < len(items) {
				items[i] = node()
			}
		}
		drop := slices.Compact(slices.Sorted(slices.Values(x.drop)))
		items = removeSorted(items, drop)
		if len(items) == 0 {
			delete(parent, x.key)
			return
		}
		parent[x.key] = items
	}
}

// written is the path, as the source writes it, of path in the instance as left (Normalized.Written).
// Con resourcesOnly (WrittenResources), un arreglo escrito como un solo valor lleva su índice [0]; en los demás
// arreglos las rutas son las mismas.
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
			}
		}
		element += fmt.Sprintf("[%d]", index)
		fmt.Fprintf(&out, "[%d]", shown)
	}
	return out.String()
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

// removeSorted quita de items, en una sola pasada y en su lugar, los índices de drop (ordenados, sin repetir): un
// slices.Delete por índice movería la cola cada vez (cuadrático).
func removeSorted(items []any, drop []int) []any {
	if len(drop) == 0 {
		return items
	}
	kept, next := items[:0], 0
	for i, item := range items {
		if next < len(drop) && drop[next] == i {
			next++
			continue
		}
		kept = append(kept, item)
	}
	// Como slices.Delete: la cola sobrante queda en cero y no retiene los valores quitados.
	clear(items[len(kept):])
	return kept
}
