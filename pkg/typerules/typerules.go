// Package typerules comprueba las reglas de un tipo de dato que ninguna definición lleva en forma calculable:
// salen del texto de la especificación, cada una justificada por un ADR (docs/adr/ADR-007).
//
// Also the rules of a resource that depend on no profile (resource.go, ADR-015).
//
// Un solo recorrido por los valores de la instancia (modelado sobre el de binding: los hijos `_x` de
// un primitivo, la definición propia de una extensión, las capas de un valor) aplica una tabla de
// reglas por tipo. La primera: Identifier.system debe ser una referencia absoluta.
package typerules

import (
	"context"
	"reflect"
	"strconv"
	"strings"

	"github.com/gofhir/validator/v2/internal/elementvalues"
	"github.com/gofhir/validator/v2/internal/slicerecord"
	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/registry"
	"github.com/gofhir/validator/v2/pkg/walker"
)

// Rule es una regla sobre una propiedad de un tipo de dato: Violated juzga el texto que la propiedad tiene,
// y una violación se informa en el valor del tipo, no en la propiedad.
type Rule struct {
	Type     string             // el tipo de dato de la regla, como lo nombra el paquete core
	Property string             // el elemento de Type cuyo texto juzga la regla
	ID       issue.DiagnosticID // el issue con que se informa una violación
	Violated func(text string) bool
}

// absolutePrefixes son los esquemas con que empieza una referencia absoluta, como el validador de HL7 lee
// Identifier.system (R5 datatypes.html#Identifier: "an absolute URL"): el texto tal cual está escrito, en
// minúsculas, sin recortar (ADR-007).
var absolutePrefixes = [...]string{"urn:", "http:", "https:"}

// localSystem informa si text, un Identifier.system, no es una referencia absoluta.
func localSystem(text string) bool {
	for _, p := range absolutePrefixes {
		if strings.HasPrefix(text, p) {
			return false
		}
	}
	return true
}

// rules es la tabla de reglas, una por tipo de dato. El código de tipo de un valor es un nombre de tipo core
// (el tipo del elemento, o el que nombra una propiedad de elección), así que una regla se asocia por tipo exacto.
var rules = []Rule{
	{Type: "Identifier", Property: "system", ID: issue.DiagTypeIdentifierSystemNotAbsolute, Violated: localSystem},
}

// Rules devuelve la tabla de reglas.
func Rules() []Rule {
	return append([]Rule(nil), rules...)
}

// Validator aplica la tabla de reglas a los valores de una instancia.
type Validator struct {
	registry    *registry.Registry
	walker      *walker.Walker
	definitions registry.DefinitionSource
	observe     func(typeCode string, value map[string]any) // lo fijan solo los tests (export_test.go)
}

// New crea un Validator sobre reg.
func New(reg *registry.Registry) *Validator {
	return &Validator{registry: reg, walker: walker.New(reg)}
}

// SetDefinitions fija la fuente de las definiciones que los valores declaran para sí (el url de una
// extensión nombra la definición a la que se ajusta). Sin ella, una extensión se visita bajo la de Extension.
func (v *Validator) SetDefinitions(d registry.DefinitionSource) {
	v.definitions = d
}

// ValidateDataContext comprueba los valores que data contiene, debajo de data misma, contra la definición sd:
// los valores de los elementos de sd, y los de cada recurso que data contiene, contra la suya. La regla
// nunca se aplica a data misma, solo a los valores debajo de ella (plan 2026-12-09, sección 12).
func (v *Validator) ValidateDataContext(ctx context.Context, data map[string]any, sd *registry.StructureDefinition, result *issue.Result) {
	if sd == nil || sd.Snapshot == nil {
		return
	}
	resourceType := sd.RootName(data)
	if resourceType == "" {
		return
	}
	r := &run{v: v, result: result, resourceRulesWanted: judgesResourceRules(ctx)}
	r.steps = r.stack[:0]
	r.resource(ctx, data, sd, resourceType)
	if !r.holdsResource {
		return // ningún elemento que contiene un recurso tiene valor: nada que el walker encuentre
	}
	// Cada recurso que contiene, a cualquier profundidad: el recorrido se detiene en los elementos que los contienen.
	v.walker.WalkAllContext(ctx, data, resourceType, resourceType, func(rc *walker.ResourceContext) bool {
		if rc.FHIRPath != resourceType {
			r.resource(ctx, rc.Data, rc.SD, rc.FHIRPath)
		}
		return true
	})
}

// run es un recorrido: un valor se juzga una vez en él, sin importar cuántas capas lo alcancen.
type run struct {
	v             *Validator
	seen          seenSet
	result        *issue.Result
	holdsResource bool // un elemento que contiene recursos tuvo un valor en el recorrido
	// resourceRulesWanted tells whether this walk judges the rules of each resource (WithResourceRules).
	resourceRulesWanted bool
	root                string
	steps               []segment
	stack               [8]segment // lugar para los primeros pasos, así un recorrido poco profundo no asigna memoria
}

// segment es un paso de una ruta: una propiedad y, para un ítem, su índice (-1 si no tiene).
type segment struct {
	key   string
	index int
}

// path es la ruta de la instancia que está en visita: la ruta del recurso en que está, luego los pasos
// hasta ella. Es una pila a la que el recorrido apila y desapila, y de ella se arma un string solo cuando
// se informa un valor.
func (r *run) path() string {
	n := len(r.root)
	for _, s := range r.steps {
		n += 1 + len(s.key)
	}
	b := make([]byte, 0, n+8*len(r.steps))
	b = append(b, r.root...)
	for _, s := range r.steps {
		b = append(b, '.')
		b = append(b, s.key...)
		if s.index >= 0 {
			b = append(b, '[')
			b = strconv.AppendInt(b, int64(s.index), 10)
			b = append(b, ']')
		}
	}
	return string(b)
}

func (r *run) resource(ctx context.Context, data map[string]any, sd *registry.StructureDefinition, fhirPath string) {
	r.root, r.steps = fhirPath, r.steps[:0]
	if r.resourceRulesWanted {
		r.resourceRules(data, sd)
	}
	if root := sd.Tree().Root(); root != nil {
		r.walk(ctx, registry.ResourceOwner(data), sd, root, "", registry.PrimitiveValue{}, data, nil)
	}
}

// walk juzga los valores de los hijos de node en la instancia inst de node, ubicada en fhirPath, y
// desciende a cada uno bajo la definición que lo gobierna (Registry.ChildrenOf), incluidas las de un
// primitivo. Un recurso que un elemento contiene es del walker.
func (r *run) walk(ctx context.Context, owner map[string]any, sd *registry.StructureDefinition, node *registry.ElementNode, typeCode string, prim registry.PrimitiveValue, inst map[string]any, done registry.Descended) {
	v := r.v
	c := v.registry.ChildrenOf(ctx, sd, node, typeCode, v.instance(owner, prim, inst))
	// Un valor que declaran dos capas de su contenedor se visita una vez, bajo la unión de las capas.
	c, ok := done.Fresh(inst, c)
	if !ok {
		return
	}
	below := done.Below(c)
	matched := slicerecord.In(ctx)
	for i := range c.NumLayers() {
		layer := c.LayerAt(i)
		for _, child := range layer.Nodes {
			if v.bareElement(child, inst) {
				continue
			}
			for _, cv := range elementvalues.Of(child, inst, v.registry) {
				if !elementvalues.Written(child, cv, v.registry) {
					continue // lo informa la fase estructural
				}
				gov := matched.Of(child, inst, cv.Key, cv.Index)
				r.check(cv, child)
				if v.registry.HoldsResource(child.Def) {
					r.holdsResource = true
					continue
				}
				m, ok := cv.Value.(map[string]any)
				var below1 registry.PrimitiveValue
				if !ok {
					// El id y la extensión de un primitivo son su hermano "_key" (json.html#primitive).
					if m = cv.Ext; m == nil {
						continue
					}
					below1 = cv.Primitive(inst)
				}
				nsd, next := v.registry.MemberTree(ctx, layer.SD, gov)
				r.steps = append(r.steps, segment{cv.Key, itemIndex(child, cv)})
				r.walk(ctx, owner, nsd, next, cv.TypeCode, below1, m, below)
				r.steps = r.steps[:len(r.steps)-1]
			}
		}
	}
}

// itemIndex es el índice que lleva la ruta de cv (ItemPath): su posición en un arreglo, o 0 para un valor único
// escrito donde va un arreglo, como lo nombra HL7; -1 si no tiene.
func itemIndex(child *registry.ElementNode, cv elementvalues.Value) int {
	switch {
	case cv.Array:
		return cv.Index
	case elementvalues.ShapeOf(child, cv) == elementvalues.SingleForMany:
		return 0
	}
	return -1
}

// bareElement informa si child, un elemento de un único tipo primitivo, tiene solo valores simples en
// inst: sin un hermano "_name" (json.html#primitive) un primitivo no tiene id ni nada a lo que
// descender, y ninguna regla de un tipo de dato complejo le aplica, así que sus valores (elementvalues.Of) no se leen.
func (v *Validator) bareElement(child *registry.ElementNode, inst map[string]any) bool {
	if len(child.Def.Type) != 1 || !v.registry.IsPrimitiveTypeCode(child.Def.Type[0].Code) {
		return false
	}
	name := child.Name()
	if strings.HasSuffix(name, "[x]") {
		return false
	}
	_, hasSibling := inst["_"+name]
	return !hasSibling
}

// check applies the rules of cv's type to cv, once per value in this walk; child is its element.
func (r *run) check(cv elementvalues.Value, child *registry.ElementNode) {
	m, ok := cv.Value.(map[string]any)
	if !ok {
		return
	}
	rule := ruleOf(cv.TypeCode)
	if rule == nil && cv.TypeCode != attachmentType {
		return
	}
	if !r.seen.add(reflect.ValueOf(m).Pointer()) {
		return
	}
	if r.v.observe != nil {
		r.v.observe(cv.TypeCode, m)
	}
	if rule == nil {
		r.attachment(m, cv, child)
		return
	}
	// Una propiedad que no es string (null, arreglo, objeto) es de la comprobación de forma, no de esta regla.
	if text, ok := m[rule.Property].(string); ok && rule.Violated(text) {
		r.result.AddErrorWithID(rule.ID, map[string]any{}, elementvalues.ItemPath(child, cv, r.path()))
	}
}

// ruleOf devuelve la regla del tipo typeCode, nil si no tiene. Compara por nombre exacto: el código de tipo de
// un valor siempre es un nombre de tipo core, así que no hay que buscar por derivación (baseDefinition).
func ruleOf(typeCode string) *Rule {
	for i := range rules {
		if rules[i].Type == typeCode {
			return &rules[i]
		}
	}
	return nil
}

// instance es lo que se visita: el primitivo prim, con su "_x" inst, o el objeto inst, con la
// definición que declara para sí (el url de una extensión).
func (v *Validator) instance(owner map[string]any, prim registry.PrimitiveValue, inst map[string]any) registry.Instance {
	if prim.Valid() {
		return registry.Instance{Primitive: prim, Owner: owner}
	}
	return registry.Instance{Value: inst, Self: v.definitions, Owner: owner}
}

// seenSet es el conjunto de valores a los que se aplicó una regla, por la identidad de su map. Los primeros
// se guardan en línea, de modo que una instancia con pocos valores a juzgar no asigna memoria por ello.
type seenSet struct {
	few  [4]uintptr
	n    int
	more map[uintptr]struct{}
}

// add agrega key, e informa si no estaba.
func (s *seenSet) add(key uintptr) bool {
	for _, k := range s.few[:s.n] {
		if k == key {
			return false
		}
	}
	if _, done := s.more[key]; done {
		return false
	}
	if s.n < len(s.few) {
		s.few[s.n] = key
		s.n++
		return true
	}
	if s.more == nil {
		s.more = map[uintptr]struct{}{}
	}
	s.more[key] = struct{}{}
	return true
}
