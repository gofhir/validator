// Package structural provides structural validation of FHIR resources against StructureDefinitions.
package structural

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"

	"github.com/gofhir/validator/v2/internal/elementvalues"
	"github.com/gofhir/validator/v2/internal/objectkeys"
	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/registry"
)

// resourceTypeKey es la propiedad JSON de FHIR que nombra el tipo de un recurso (json.html#resources).
const resourceTypeKey = "resourceType"

// extensionKey es la propiedad de un Element que lleva su extension (extensibility.html).
const extensionKey = "extension"

// typeParam es el parámetro «type» de los diagnósticos que nombran un tipo.
const typeParam = "type"

// ReportNoResourceType informa que res, un objeto que debería ser un recurso, no tiene un resourceType que
// nombre un tipo. Si la propiedad existe pero no es un string (un número, un objeto, un arreglo, un booleano o
// null), el error dice el tipo JSON que tiene, como HL7 (json.html#resources); si falta, dice que falta.
func ReportNoResourceType(result *issue.Result, res map[string]any, expression ...string) {
	v, present := res[resourceTypeKey]
	if _, isString := v.(string); !present || isString {
		result.AddErrorWithID(issue.DiagStructureNoResourceType, nil, expression...)
		return
	}
	result.AddErrorWithID(issue.DiagStructureResourceTypeWrongJSONType, map[string]any{typeParam: jsonTypeName(v)}, expression...)
}

// jsonTypeName es el nombre que HL7 da al tipo JSON de v, un valor decodificado de JSON.
func jsonTypeName(v any) string {
	switch v.(type) {
	case nil:
		return "Null"
	case bool:
		return "Boolean"
	case map[string]any:
		return "Object"
	case []any:
		return "Array"
	default: // float64, json.Number o cualquier otro número que decodifique el llamador
		return "Number"
	}
}

// Validator performs structural validation of FHIR resources.
type Validator struct {
	registry *registry.Registry
	// idxCache caches element indexes by SD URL for faster repeated lookups
	idxCache sync.Map // map[string]*elementIndex
	// formats guarda la regex del texto de cada primitivo numérico, por nombre del tipo (*regexp.Regexp, o nil)
	formats sync.Map
}

// New creates a new structural Validator.
func New(reg *registry.Registry) *Validator {
	return &Validator{
		registry: reg,
	}
}

// elementIndex holds pre-processed element lookups for a StructureDefinition.
type elementIndex struct {
	// sd es la definición de la que sale el índice: su árbol da el nodo de un elemento de elección,
	// desde el que el registro decide los tipos de su base (Registry.ChoiceType)
	sd *registry.StructureDefinition
	// snapshot es el snapshot de sd que leyó buildElementIndex, nil si sd no tenía: de él salió el índice. Es lo único que se mira
	// para saber si el índice puede juzgar o guardarse; sd.Snapshot se lee una vez, al armarlo, porque EnsureSnapshot lo publica
	// mientras otros recorridos leen.
	snapshot *registry.Snapshot
	// byPath maps exact paths to ElementDefinitions
	byPath map[string]*registry.ElementDefinition
	// choiceTypes maps choice type base paths (without [x]) to their ElementDefinitions
	// e.g., "Patient.deceased" -> ElementDefinition for "Patient.deceased[x]"
	choiceTypes map[string]*registry.ElementDefinition
}

// resolvedElement contains the ElementDefinition and the resolved type name (for choice types).
type resolvedElement struct {
	elemDef      *registry.ElementDefinition
	resolvedType string // The actual type code from the SD (e.g., "CodeableConcept", "boolean")
	// contentRefPath is set when the element has a contentReference (e.g., "#Questionnaire.item")
	// It contains the resolved path (without the # prefix)
	contentRefPath string
}

// validationContext holds context for validation traversal.
type validationContext struct {
	// rootSD is the StructureDefinition of the root resource
	rootSD *registry.StructureDefinition
	// rootIdx is the element index for the root SD
	rootIdx *elementIndex
	// edits, when set, records how the misshapen values leave the instance (Normalize); it is the
	// same for the resources the root holds
	edits *edits
	// placeholder, when set, dice si un objeto es el nodo vacío que Normalize puso en la posición de un recurso roto
	// (Normalized.Placeholder): ya se informó una vez y no es un recurso que validar.
	placeholder func(map[string]any) bool
	// selecting, con edits, es que se elige una variante por elemento de elección y se descartan las demás (Normalize);
	// sin él, todas se recorren y el objeto informa el agregado (reportCompetingVariants)
	selecting bool
	// resource es el objeto que está en la posición de un recurso (la raíz, uno contenido, el de Bundle.entry.resource): su
	// resourceType es el discriminador del parser, no una propiedad que Normalize pueda quitar como desconocida
	resource map[string]any
	// underReference es mayor que cero mientras se sigue lo que cuelga de un elemento con contentReference (el elemento y todo lo que
	// tiene dentro, también un recurso): ahí Normalize no quita nada y ele-1 se juzga como en main
	underReference int
	// shadowBase dice, del objeto de la sombra de un primitivo que se está recorriendo (su ruta, con la "_x"), la
	// ruta del elemento que la lleva: sus propias sombras ("_id" de la de un primitivo) se informan en el elemento
	// base, no en la propiedad (Patient.active.id, no Patient._active._id).
	shadowBase map[string]string
}

// removesUnknown dice si Normalize quita de data la propiedad key, que ningún elemento del índice idx nombra: solo en un recorrido
// que elige (selecting), nunca el resourceType de un recurso, nunca de un objeto cuya definición no tiene snapshot (su índice
// está vacío: no puede juzgar qué es desconocido y todo lo que trae parecería serlo), y nunca bajo un elemento con contentReference
// (opción B: ahí la desconocida se informa y se queda, como en main).
func (c *validationContext) removesUnknown(data map[string]any, key string, idx *elementIndex) bool {
	if !c.selecting || c.edits == nil || idx.snapshot == nil || c.underReference > 0 {
		return false
	}
	return key != resourceTypeKey || c.resource == nil || reflect.ValueOf(data).Pointer() != reflect.ValueOf(c.resource).Pointer()
}

// reportUnknown informa key, una propiedad de data (en la definición sdPath, de índice idx) que ningún elemento nombra, en
// expression, y anota que Normalize la quita si puede (removesUnknown). El informe es el del recorrido de siempre: el mismo ID,
// severidad y ubicación; solo cambia que Normalize lo publica una vez, si la edición se aplica.
func (v *Validator) reportUnknown(data map[string]any, key, expression string, idx *elementIndex, ctx *validationContext, result *issue.Result) {
	result.AddErrorWithID(issue.DiagStructureUnknownElement, map[string]any{"element": key}, expression)
	if ctx.removesUnknown(data, key, idx) {
		ctx.edits.unknown(data, key, len(result.Issues)-1)
	}
}

// skips dice si m es un nodo vacío puesto por Normalize (placeholder).
func (c *validationContext) skips(m map[string]any) bool {
	return c.placeholder != nil && c.placeholder(m)
}

// buildElementIndex creates an index for fast element lookup from a StructureDefinition.
func buildElementIndex(sd *registry.StructureDefinition) *elementIndex {
	idx := &elementIndex{
		sd:          sd,
		byPath:      make(map[string]*registry.ElementDefinition),
		choiceTypes: make(map[string]*registry.ElementDefinition),
	}

	snap := sd.CurrentSnapshot() // única lectura, bajo el cerrojo del registro: ver elementIndex.snapshot
	if snap == nil {
		return idx
	}
	idx.snapshot = snap

	for i := range snap.Element {
		idx.add(&snap.Element[i])
	}

	return idx
}

// add indexa elem: su ruta y la base de un elemento de elección.
func (idx *elementIndex) add(elem *registry.ElementDefinition) {
	// The element itself, not a slice's: a snapshot lists an element before its slices, whose
	// elements share its paths and may allow fewer types (a slice of Parameters.parameter whose
	// value[x] is a boolean leaves another parameter's valueString the element's).
	if _, seen := idx.byPath[elem.Path]; seen {
		return
	}
	idx.byPath[elem.Path] = elem

	// Index choice types by their base path (without [x])
	if strings.HasSuffix(elem.Path, "[x]") {
		basePath := strings.TrimSuffix(elem.Path, "[x]")
		idx.choiceTypes[basePath] = elem
	}
}

// getOrBuildIndex returns a cached element index or builds and caches a new one. Solo se guarda el índice de una definición con
// snapshot (sin él el índice está vacío, y el mismo puntero puede recibirlo después), y el del caché solo vale para la definición
// de la que salió: otra con la misma URL (otro puntero) arma el suyo, sin tocar el guardado.
func (v *Validator) getOrBuildIndex(sd *registry.StructureDefinition) *elementIndex {
	if sd == nil || sd.URL == "" {
		return buildElementIndex(sd)
	}

	// Check cache
	if cached, ok := v.idxCache.Load(sd.URL); ok {
		if idx, ok := cached.(*elementIndex); ok && idx.sd == sd {
			return idx
		}
	}

	// Build and cache
	idx := buildElementIndex(sd)
	if idx.snapshot != nil {
		v.idxCache.LoadOrStore(sd.URL, idx)
	}
	return idx
}

// Validate validates the structure of a FHIR resource against its StructureDefinition.
//
// Deprecated: Use ValidateData for better performance when JSON is already parsed.
func (v *Validator) Validate(resource []byte, sd *registry.StructureDefinition) *issue.Result {
	result := issue.GetPooledResult()

	// Parse JSON into a map
	var data map[string]any
	if err := json.Unmarshal(resource, &data); err != nil {
		result.AddErrorWithID(
			issue.DiagStructureInvalidJSON,
			map[string]any{"error": err.Error()},
		)
		return result
	}

	return v.ValidateData(data, sd)
}

// ValidateData validates the structure of a pre-parsed FHIR resource against its StructureDefinition.
// This is the preferred method when JSON has already been parsed to avoid redundant parsing.
func (v *Validator) ValidateData(data map[string]any, sd *registry.StructureDefinition) *issue.Result {
	return v.ValidateDataSkipping(data, sd, nil)
}

// ValidateDataSkipping es ValidateData que no valida los nodos vacíos que Normalize puso en lugar de un recurso roto
// (placeholder, Normalized.Placeholder): ya se informaron al normalizar. Un objeto vacío escrito en la fuente no lo
// es, y conserva sus diagnósticos.
func (v *Validator) ValidateDataSkipping(data map[string]any, sd *registry.StructureDefinition, placeholder func(map[string]any) bool) *issue.Result {
	result := issue.GetPooledResult()

	// Get the root type from SD
	rootType := sd.Type
	if rootType == "" {
		result.AddErrorWithID(issue.DiagStructureNoType, nil)
		return result
	}

	// Build element index for quick lookup (cached)
	idx := v.getOrBuildIndex(sd)

	// Create validation context
	ctx := &validationContext{
		rootSD:      sd,
		rootIdx:     idx,
		placeholder: placeholder,
	}

	// Validate the root element and all children
	v.validateElement(data, rootType, rootType, idx, ctx, result)

	return result
}

// baseChoiceType devuelve el tipo que nombra key, una propiedad del elemento de elección def del
// perfil de idx, según los tipos de su base, o "". Un valor de un tipo que el perfil no permite pero la
// base declara es un valor de ese tipo (formats.html#choice), que las demás fases comparan con los
// tipos del perfil; no es un elemento desconocido.
func (v *Validator) baseChoiceType(idx *elementIndex, def *registry.ElementDefinition, key string) string {
	node := choiceNode(idx, def)
	if node == nil {
		return ""
	}
	return v.registry.ChoiceType(node, key)
}

// choiceNode devuelve el nodo del árbol del perfil de idx que es def, o nil si no se encuentra.
func choiceNode(idx *elementIndex, def *registry.ElementDefinition) *registry.ElementNode {
	if idx.sd == nil || def.ID == "" {
		return nil
	}
	return idx.sd.Tree().ByID(def.ID)
}

// reportCompetingVariants informa, en data, un STRUCTURE_CHOICE_MUTUAL_EXCLUSION por elemento de
// elección de sdPath que tiene dos o más propiedades que compiten por ser su valor (elementvalues.CompetingVariants, la
// única definición de variante), en orden del elemento y con ellas en orden de nombre. El perfil no
// interviene: es el mismo resultado en la raíz, validada contra su perfil, y en un recurso contenido,
// contra su tipo base.
func (v *Validator) reportCompetingVariants(data map[string]any, sdPath, fhirPath string, idx *elementIndex, result *issue.Result) {
	type conflict struct {
		basePath string
		variants []string
	}
	var found []conflict
	for choiceBasePath, def := range idx.choiceTypes {
		// Solo los hijos inmediatos de sdPath (#59); se compara sin concatenar: corre por cada objeto.
		if dot := strings.LastIndex(choiceBasePath, "."); dot < 0 || choiceBasePath[:dot] != sdPath {
			continue
		}
		if node := choiceNode(idx, def); node != nil {
			if variants := elementvalues.CompetingVariants(node, data, v.registry); variants != nil {
				found = append(found, conflict{choiceBasePath, variants})
			}
		}
	}
	slices.SortFunc(found, func(a, b conflict) int { return strings.Compare(a.basePath, b.basePath) })
	for _, c := range found {
		result.AddErrorWithID(
			issue.DiagStructureChoiceMutualExclusion,
			map[string]any{"basePath": c.basePath[strings.LastIndex(c.basePath, ".")+1:], "variants": strings.Join(c.variants, ", ")},
			fhirPath,
		)
	}
}

// validateElement recursively validates an element and its children.
func (v *Validator) validateElement(
	data map[string]any,
	sdPath string, // Path in StructureDefinition (e.g., "Patient.name")
	fhirPath string, // Path for FHIRPath expression in issues (e.g., "Patient.name[0]")
	idx *elementIndex,
	ctx *validationContext,
	result *issue.Result,
) {
	// Un objeto bajo una contentReference: ele-1 lo juzga con el filtro de main, no con el modelo (ver validateComplexElement)
	if ctx.underReference > 0 {
		ctx.edits.underReference(data)
	}

	// Las claves en orden de nombre: los issues salen siempre en el mismo orden (#174)
	keys := objectkeys.Sorted(data)
	defer keys.Release()

	// Varias propiedades de un mismo elemento de elección (formats.html#choice), antes de revisar cada clave: Normalize
	// se queda con una variante y descarta las otras, que no se recorren; sin él, se informan todas juntas
	var discarded []string
	if ctx.selecting {
		discarded = v.discardLosingVariants(data, sdPath, fhirPath, idx, ctx, result)
	} else {
		v.reportCompetingVariants(data, sdPath, fhirPath, idx, result)
	}

	for _, key := range keys.List {
		if slices.Contains(discarded, key) {
			continue
		}
		v.validateKey(data, key, sdPath, fhirPath, idx, ctx, result, false)
	}
}

// validateKey valida key, una propiedad de data. Con shapeOnly, solo su forma: no baja a su contenido.
func (v *Validator) validateKey(data map[string]any, key, sdPath, fhirPath string, idx *elementIndex, ctx *validationContext, result *issue.Result, shapeOnly bool) {
	value := data[key]
	// A resource's own type (json.html#resources), not an element, at the resource's root:
	// handled separately.
	if key == resourceTypeKey && v.registry.IsResourceType(sdPath) {
		return
	}

	// Handle shadow elements (_elementName) for primitive extensions
	// Per FHIR spec, for any primitive element "foo", there can be "_foo" containing id and extension
	if strings.HasPrefix(key, "_") {
		v.validateShadow(data, key, value, sdPath, fhirPath, idx, ctx, result, shapeOnly)
		return
	}

	// Build paths for this element
	elementSDPath := sdPath + "." + key
	elementFHIRPath := fhirPath + "." + key

	// Try to find the ElementDefinition
	resolved := v.resolveElementDefinition(elementSDPath, key, idx)

	if resolved == nil {
		// Unknown element - report error
		v.reportUnknown(data, key, unknownExpression(key, sdPath, fhirPath, idx), idx, ctx, result)
		return
	}

	// The value's shape (json.html), then its children, by its type
	if content, ok := v.checkShape(data, key, value, resolved, elementFHIRPath, ctx, result); ok && !shapeOnly {
		v.validateChildren(content, resolved, elementSDPath, elementFHIRPath, idx, ctx, result)
	}
}

// discardLosingVariants descarta, de data, las alternativas de cada elemento de elección de sdPath que no se leen, como
// HL7 (elementvalues.Selection: la primera del orden de los tipos de la base cuya clave está) y devuelve sus claves
// literales. Informa un STRUCTURE_CHOICE_MUTUAL_EXCLUSION por clave, en el objeto, en orden de clave, y las quita con las
// ediciones de Normalize, que las aplica al mapa y al gemelo exacto si pueden. Las perdedoras no se recorren: su forma
// no se informa. Solo marcan a su dueño, como en el recorrido de siempre, si su forma lo habría marcado (markLoser).
func (v *Validator) discardLosingVariants(data map[string]any, sdPath, fhirPath string, idx *elementIndex, ctx *validationContext, result *issue.Result) []string {
	type loser struct{ key, base, kept string }
	var found []loser
	for choiceBasePath, def := range idx.choiceTypes {
		// Solo los hijos inmediatos de sdPath (#59); se compara sin concatenar: corre por cada objeto.
		if dot := strings.LastIndex(choiceBasePath, "."); dot < 0 || choiceBasePath[:dot] != sdPath {
			continue
		}
		node := choiceNode(idx, def)
		if node == nil {
			continue
		}
		if kept, dropped := elementvalues.Selection(node, data, v.registry); kept != "" {
			base := choiceBasePath[strings.LastIndex(choiceBasePath, ".")+1:]
			for _, k := range dropped {
				found = append(found, loser{k, base, kept})
			}
		}
	}
	if len(found) == 0 {
		return nil
	}
	slices.SortFunc(found, func(a, b loser) int { return strings.Compare(a.key, b.key) })
	owner := writtenOwner(fhirPath)
	keys := make([]string, 0, len(found))
	for _, l := range found {
		result.AddChoiceVariantDiscarded(l.key, l.base, l.kept, owner)
		ctx.edits.discard(data, l.key, len(result.Issues)-1, fhirPath+"."+l.key)
		v.markLoser(data, l.key, sdPath, fhirPath, idx, ctx)
		keys = append(keys, l.key)
	}
	return keys
}

// writtenOwner es la ruta del objeto en fhirPath como la informa Normalize: la de un objeto bajo la sombra de un
// primitivo ("name[0]._given[1].extension[0]") nombra al primitivo ("name[0].given[1].extension[0]"), con el índice del
// ítem de su sombra. Un elemento no empieza con "_" (json.html#primitive).
func writtenOwner(fhirPath string) string {
	if !strings.Contains(fhirPath, "._") {
		return fhirPath
	}
	return strings.ReplaceAll(fhirPath, "._", ".")
}

// markLoser marca al dueño data de la variante key, que se descarta sin recorrerla, si su forma lo habría marcado en el
// recorrido de siempre (un objeto vacío, o un valor mal escrito que se quita): HadContent y ContentJudged del dueño no
// cambian con el descarte. Solo mira la forma de la propia clave, sin informar nada ni bajar a su contenido.
func (v *Validator) markLoser(data map[string]any, key, sdPath, fhirPath string, idx *elementIndex, ctx *validationContext) {
	scratch := &validationContext{rootSD: ctx.rootSD, rootIdx: ctx.rootIdx, edits: &edits{}}
	res := issue.GetPooledResult()
	defer issue.ReleaseResult(res)
	v.validateKey(data, key, sdPath, fhirPath, idx, scratch, res, true)
	marks := scratch.edits.holders.has(data)
	for _, x := range scratch.edits.byElement {
		if !x.wrapped && !x.onlyCoerces() {
			marks = true
		}
	}
	if marks {
		ctx.edits.holders.add(data)
	}
}

// validateShadow validates key, a "_key" property of data at fhirPath: a primitive's sibling, its
// shape then its structure (only id and extension), reported at its element, as HL7 does; else an
// unknown element.
func (v *Validator) validateShadow(data map[string]any, key string, value any, sdPath, fhirPath string, idx *elementIndex, ctx *validationContext, result *issue.Result, shapeOnly bool) {
	baseKey := key[1:]
	base := v.shadowedElement(baseKey, sdPath, idx)
	if base == nil {
		// The base element doesn't exist or isn't a primitive
		v.reportUnknown(data, key, unknownExpression(key, sdPath, fhirPath, idx), idx, ctx, result)
		return
	}
	if _, isArray := data[baseKey].([]any); isArray && !base.elemDef.Repeats() {
		return // its value is an array where one goes: reported, nothing in it checked
	}
	basePath := fhirPath + "." + baseKey
	if inShadow, ok := ctx.shadowBase[fhirPath]; ok {
		basePath = inShadow + "." + baseKey
	}
	if v.checkShadowShape(data, baseKey, value, base, basePath, ctx, result) && !shapeOnly {
		v.reportExtensionOnXMLAttribute(value, baseKey, base, basePath, idx, result)
		v.validateShadowContent(value, fhirPath+"."+key, basePath, ctx, result)
	}
}

// reportExtensionOnXMLAttribute informa, en basePath, la propiedad extension que value, la sombra "_baseKey" del elemento
// base, lleva sobre un elemento que se representa como atributo XML (ElementDefinition.representation: su propia
// o la de su base): no las admite (element.html#id; R5 extensibility.html). El valor y su extension se
// siguen validando. Solo "extension" cuenta: la sombra es un Element, que no define "modifierExtension".
func (v *Validator) reportExtensionOnXMLAttribute(value any, baseKey string, base *resolvedElement, basePath string, idx *elementIndex, result *issue.Result) {
	if !hasExtension(value) {
		return
	}
	node := choiceNode(idx, base.elemDef)
	if node == nil || !slices.Contains(v.registry.ElementRepresentation(node), registry.RepresentationXMLAttr) {
		return
	}
	switch val := value.(type) {
	case map[string]any:
		result.AddErrorWithID(issue.DiagStructureExtensionOnXMLAttribute, map[string]any{"element": baseKey}, basePath)
	case []any:
		for i, item := range val {
			if hasExtension(item) {
				result.AddErrorWithID(issue.DiagStructureExtensionOnXMLAttribute, map[string]any{"element": baseKey}, fmt.Sprintf("%s[%d]", basePath, i))
			}
		}
	}
}

// hasShadowKey dice si m tiene alguna propiedad "_x", la sombra de un primitivo (json.html#primitive).
func hasShadowKey(m map[string]any) bool {
	for k := range m {
		if strings.HasPrefix(k, "_") {
			return true
		}
	}
	return false
}

// hasExtension dice si value, la sombra de un primitivo o un ítem de la de un arreglo, trae la propiedad extension.
// Una sombra en arreglo la tiene si algún ítem la trae.
func hasExtension(value any) bool {
	switch val := value.(type) {
	case map[string]any:
		_, ok := val[extensionKey]
		return ok
	case []any:
		return slices.ContainsFunc(val, hasExtension)
	}
	return false
}

// unknownExpression dice dónde se informa una clave desconocida de un objeto en fhirPath (definición
// sdPath): en el objeto mismo cuando la clave no es el nombre de un elemento, como hace HL7
// ("Unrecognized property 'contact.name'" en el padre), y en padre + clave en los demás casos. Una clave
// no es un nombre si tiene un punto, o si, sin un "_" inicial (la sombra de un primitivo), es
// exactamente la ruta de un choice ("value[x]", cuya propiedad JSON lleva el tipo). Las claves "" y "_"
// no cumplen ninguna de las dos condiciones: se informan en padre + clave.
func unknownExpression(key, sdPath, fhirPath string, idx *elementIndex) string {
	if strings.Contains(key, ".") {
		return fhirPath
	}
	if ed := idx.byPath[sdPath+"."+strings.TrimPrefix(key, "_")]; ed != nil && strings.HasSuffix(ed.Path, "[x]") {
		return fhirPath
	}
	return fhirPath + "." + key
}

// shadowedElement returns the element a "_baseKey" property is the sibling of: a primitive element
// of sdPath (only a primitive has one, json.html#primitive), present or not; nil for any other. An
// element typed with a FHIRPath system type (the id of a resource, an element or an extension's
// url) is a primitive when its definition, or the base it derives from, declares the FHIR type that
// is one (structuredefinition-fhir-type): a system type that names none has no shadow.
func (v *Validator) shadowedElement(baseKey, sdPath string, idx *elementIndex) *resolvedElement {
	resolved := v.resolveElementDefinition(sdPath+"."+baseKey, baseKey, idx)
	if resolved == nil || resolved.elemDef == nil || len(resolved.elemDef.Type) == 0 {
		return nil
	}
	typeName := resolved.resolvedType
	if typeName == "" {
		typeName = resolved.elemDef.Type[0].Code
	}
	if v.isPrimitiveType(typeName) {
		return resolved
	}
	if !strings.HasPrefix(typeName, fhirPathTypes) {
		return nil
	}
	node := choiceNode(idx, resolved.elemDef)
	if node == nil {
		return nil
	}
	if fhirType := v.registry.ElementFHIRType(node); fhirType != "" && v.isPrimitiveType(fhirType) {
		return resolved
	}
	return nil
}

// isPrimitiveType returns true if the type is a FHIR primitive type.
// Delegates to Registry which derives this from StructureDefinition.Kind == "primitive-type".
func (v *Validator) isPrimitiveType(typeName string) bool {
	return v.registry.IsPrimitiveType(typeName)
}

// validateShadowContent validates a primitive's "_key" sibling (value, at path), an object or an
// array of objects and nulls, each the primitive's id and extensions (json.html#primitive), as an
// Element: what it holds besides them is unknown, and its extensions are Extensions, their values
// checked and shaped as any other.
func (v *Validator) validateShadowContent(value any, path, basePath string, ctx *validationContext, result *issue.Result) {
	elementSD := v.registry.GetByType("Element")
	if elementSD == nil {
		return
	}
	idx := v.getOrBuildIndex(elementSD)
	// Dentro de la sombra, su "_id" se informa en el elemento base (shadowBase). Solo una sombra con alguna propiedad
	// "_x" lo necesita: sin ella no se arma nada.
	inside := func(at, base string) {
		if ctx.shadowBase == nil {
			ctx.shadowBase = map[string]string{}
		}
		ctx.shadowBase[at] = base
	}
	switch val := value.(type) {
	case map[string]any:
		if hasShadowKey(val) {
			inside(path, basePath)
			defer delete(ctx.shadowBase, path)
		}
		v.validateElement(val, elementSD.Type, path, idx, ctx, result)
	case []any:
		for i, item := range val {
			if m, ok := item.(map[string]any); ok {
				at := fmt.Sprintf("%s[%d]", path, i)
				if hasShadowKey(m) {
					inside(at, fmt.Sprintf("%s[%d]", basePath, i))
				}
				v.validateElement(m, elementSD.Type, at, idx, ctx, result)
				delete(ctx.shadowBase, at)
			}
		}
	}
}

// resolveElementDefinition finds the ElementDefinition for an element.
// It handles both regular elements, choice types, and contentReference.
// Returns nil if the element is not found.
func (v *Validator) resolveElementDefinition(
	elementPath string,
	elementName string,
	idx *elementIndex,
) *resolvedElement {
	// 1. Prueba la coincidencia exacta de ruta: la clave nombra el elemento mismo, no una ruta ("contact.name") ni un
	// choice por su ruta ("value[x]"), que JSON escribe con su tipo (formats.html#choice)
	if elemDef := idx.byPath[elementPath]; registry.MatchesExactly(elementName, elemDef) {
		typeName := ""
		if len(elemDef.Type) == 1 {
			typeName = elemDef.Type[0].Code
		}

		// Check if this element uses contentReference (for recursive structures)
		// e.g., Questionnaire.item.item has contentReference: "#Questionnaire.item"
		var contentRefPath string
		if elemDef.ContentReference != nil && *elemDef.ContentReference != "" {
			// The element it names, "#id" or "[canonical]#id" (ElementDefinition.contentReference)
			_, contentRefPath, _ = registry.SplitContentReference(*elemDef.ContentReference)
		}

		return &resolvedElement{
			elemDef:        elemDef,
			resolvedType:   typeName,
			contentRefPath: contentRefPath,
		}
	}

	// 2. Try resolving as choice type
	if !registry.IsElementName(elementName) {
		return nil
	}
	// Look for a choice type whose base matches the beginning of elementName.
	// Scope to choice types defined as a direct child of elementPath's parent,
	// so that baseName collisions across levels (e.g. Observation.value[x] vs
	// Observation.component.value[x]) resolve deterministically (issue #59).
	parentPath := elementPath[:strings.LastIndex(elementPath, ".")+1]
	for choiceBasePath, choiceElemDef := range idx.choiceTypes {
		// Get the element name from the choice path (e.g., "Patient.deceased" -> "deceased")
		choiceBaseName := choiceBasePath[strings.LastIndex(choiceBasePath, ".")+1:]

		// Only consider choice types that are direct children of the same parent.
		if choiceBasePath != parentPath+choiceBaseName {
			continue
		}

		// Check if element starts with the choice base name
		if strings.HasPrefix(elementName, choiceBaseName) && len(elementName) > len(choiceBaseName) {
			// El tipo que nombra, según los de la base del elemento y no los del perfil
			// (formats.html#choice; json.html: los nombres distinguen mayúsculas): un tipo que solo
			// declara el perfil no existe (#180), y uno que el perfil no permite y la base sí es un
			// valor de tipo equivocado, que las demás fases comparan con los tipos del perfil
			matchedType := v.baseChoiceType(idx, choiceElemDef, elementName)
			if matchedType != "" {
				return &resolvedElement{
					elemDef:      choiceElemDef,
					resolvedType: matchedType,
				}
			}
		}
	}

	return nil
}

// validateChildren validates the children of an element based on its type.
func (v *Validator) validateChildren(
	value any,
	resolved *resolvedElement,
	sdPath string,
	fhirPath string,
	idx *elementIndex,
	ctx *validationContext,
	result *issue.Result,
) {
	switch val := value.(type) {
	case map[string]any:
		// Complex element - get the type's StructureDefinition
		v.validateComplexElement(val, resolved, sdPath, fhirPath, idx, ctx, result)

	case []any:
		// Check if this is a contained resources array
		if strings.HasSuffix(sdPath, ".contained") {
			v.validateContainedResources(val, fhirPath, ctx, result)
			return
		}

		// Array - validate each element
		for i, item := range val {
			arrayFHIRPath := fmt.Sprintf("%s[%d]", fhirPath, i)
			v.validateChildren(item, resolved, sdPath, arrayFHIRPath, idx, ctx, result)
		}

	default:
		// Primitive value - structural validation passes
		// Type validation will be done in a later milestone
	}
}

// validateContainedResources validates each contained resource against its own StructureDefinition.
func (v *Validator) validateContainedResources(contained []any, baseFhirPath string, ctx *validationContext, result *issue.Result) {
	// Ids must be distinct for a fragment reference to identify anything. FHIR R4
	// §3.1.0.1.10 defines resolution as "internal fragment references (start with '#') refer
	// to contained resources" — a single one — so two contained resources sharing an id make
	// every reference to it undecidable.
	//
	// This is prose rather than an invariant: no dom-* constraint covers uniqueness, and the
	// rule is not expressible through a StructureDefinition. Same situation as the absolute-URI
	// requirement on Extension.url in pkg/extension.
	seenIDs := make(map[string]struct{}, len(contained))

	for i, item := range contained {
		resourceMap, ok := item.(map[string]any)
		if !ok || ctx.skips(resourceMap) {
			continue
		}

		if id, _ := resourceMap["id"].(string); id != "" {
			if _, dup := seenIDs[id]; dup {
				result.AddErrorWithID(
					issue.DiagContainedDuplicateID,
					map[string]any{"id": id},
					fmt.Sprintf("%s[%d]", baseFhirPath, i),
				)
			} else {
				seenIDs[id] = struct{}{}
			}
		}

		resourceType, _ := resourceMap[resourceTypeKey].(string)
		if resourceType == "" {
			ReportNoResourceType(result, resourceMap, fmt.Sprintf("%s[%d]", baseFhirPath, i))
			continue
		}

		// Get the StructureDefinition for this contained resource type
		containedSD := v.registry.GetByType(resourceType)
		if containedSD == nil {
			result.AddErrorWithID(
				issue.DiagStructureUnknownResource,
				map[string]any{typeParam: resourceType},
				fmt.Sprintf("%s[%d]", baseFhirPath, i),
			)
			continue
		}

		// Build index and context for the contained resource (cached)
		containedIdx := v.getOrBuildIndex(containedSD)
		containedCtx := &validationContext{
			rootSD:   containedSD,
			rootIdx:  containedIdx,
			edits:    ctx.edits,
			resource: resourceMap,

			placeholder:    ctx.placeholder,
			selecting:      ctx.selecting,
			underReference: ctx.underReference,
		}

		// Validate the contained resource against its own SD
		containedFhirPath := fmt.Sprintf("%s[%d]", baseFhirPath, i)
		v.validateElement(resourceMap, resourceType, containedFhirPath, containedIdx, containedCtx, result)
	}
}

// validateResourceElement validates a Resource-typed element against its own StructureDefinition.
// This is used for elements like Bundle.entry.resource or Parameters.parameter.resource.
func (v *Validator) validateResourceElement(data map[string]any, fhirPath string, ctx *validationContext, result *issue.Result) {
	if ctx.skips(data) {
		return
	}
	resourceType, _ := data[resourceTypeKey].(string)
	if resourceType == "" {
		ReportNoResourceType(result, data, fhirPath)
		return
	}

	// Get the StructureDefinition for this resource type
	resourceSD := v.registry.GetByType(resourceType)
	if resourceSD == nil {
		result.AddErrorWithID(
			issue.DiagStructureUnknownResource,
			map[string]any{typeParam: resourceType},
			fhirPath,
		)
		return
	}

	// Build index and context for the resource (cached)
	resourceIdx := v.getOrBuildIndex(resourceSD)
	resourceCtx := &validationContext{
		rootSD:   resourceSD,
		rootIdx:  resourceIdx,
		edits:    ctx.edits,
		resource: data,

		placeholder:    ctx.placeholder,
		selecting:      ctx.selecting,
		underReference: ctx.underReference,
	}

	// Validate the resource against its own SD
	v.validateElement(data, resourceType, fhirPath, resourceIdx, resourceCtx, result)
}

// validateComplexElement validates a complex element against its type's StructureDefinition.
func (v *Validator) validateComplexElement(
	data map[string]any,
	resolved *resolvedElement,
	sdPath string,
	fhirPath string,
	currentIdx *elementIndex, // Index of the current SD (for inline elements)
	ctx *validationContext,
	result *issue.Result,
) {
	// Handle contentReference - for recursive structures like Questionnaire.item.item
	// The contentReference points to another element whose definition should be used
	if resolved.contentRefPath != "" {
		// Use the referenced path for looking up child elements
		// e.g., for Questionnaire.item.item, use Questionnaire.item as the base path
		//
		// Opción B (plan 2026-12-10-ele1-unknown-only, §19): lo que cuelga de la referencia se sigue como en main 130aabf6, un salto
		// por el contentRefPath, y sus desconocidas no se quitan (removesUnknown); ele-1 de esos objetos conserva el filtro de main
		// (Normalized.UnderContentReference). Seguir la referencia entre definiciones, en cadena y por slices queda para un
		// incremento posterior.
		ctx.underReference++
		v.validateElement(data, resolved.contentRefPath, fhirPath, currentIdx, ctx, result)
		ctx.underReference--
		return
	}

	// Get the type for this element (use resolved type if available)
	typeName := resolved.resolvedType
	if typeName == "" {
		// Try to get from ElementDefinition if not resolved
		if resolved.elemDef != nil && len(resolved.elemDef.Type) == 1 {
			typeName = resolved.elemDef.Type[0].Code
		}
	}

	// A resource held in the element (Bundle.entry.resource, Parameters.parameter.resource, or a
	// profile's concrete resource types: Bundle.entry:Solicitud.resource typed ServiceRequest) is
	// validated as a resource of its own, against its resourceType, whatever types the element has.
	if v.registry.HoldsResource(resolved.elemDef) {
		v.validateResourceElement(data, fhirPath, ctx, result)
		return
	}

	if typeName == "" {
		// No type information - can't validate children structurally
		return
	}

	// Handle BackboneElement and Element specially - they're defined inline in the parent SD
	// BackboneElement is used for complex nested elements in resources
	// Element is used for complex nested elements in datatypes (e.g., Dosage.doseAndRate)
	if typeName == "BackboneElement" || typeName == "Element" {
		// Use the current SD index (not root) with the current sdPath
		// This ensures we look up inline elements in the correct SD (e.g., Dosage.doseAndRate.type)
		v.validateElement(data, sdPath, fhirPath, currentIdx, ctx, result)
		return
	}

	// For other complex types, get their StructureDefinition
	typeSD := v.registry.GetByType(typeName)
	if typeSD == nil {
		// Type not found in registry - might be a primitive or special type
		// This is OK for structural validation
		return
	}

	// Check the kind of the type's SD to determine if we should recurse
	if typeSD.Kind == "primitive-type" {
		// Primitive types don't have children to validate structurally
		return
	}

	// Build element index for the type's SD (cached)
	typeIdx := v.getOrBuildIndex(typeSD)

	// Validate children against the type's SD
	v.validateElement(data, typeName, fhirPath, typeIdx, ctx, result)
}

// GetElementsChecked returns the number of elements that were checked.
// This is used for statistics.
func (v *Validator) GetElementsChecked() int {
	// This would need to be tracked during validation
	// For now, return 0 - will be implemented with stats tracking
	return 0
}
