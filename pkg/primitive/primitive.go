// Package primitive provides validation of FHIR primitive types against StructureDefinitions.
package primitive

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/gofhir/validator/v2/internal/objectkeys"
	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/registry"
	"github.com/gofhir/validator/v2/pkg/walker"
)

// FHIR primitive type names.
const (
	typeInteger     = "integer"
	typePositiveInt = "positiveInt"
	typeUnsignedInt = "unsignedInt"
	typeDecimal     = "decimal"
)

// Validator performs primitive type validation of FHIR resources.
type Validator struct {
	registry *registry.Registry
	walker   *walker.Walker
	// formatCache holds what each primitive type's definition asks of its text, by type name
	formatCache   map[string]typeFormat
	formatCacheMu sync.RWMutex
	// idxCache caches element indexes by SD URL
	idxCache sync.Map // map[string]*elementIndex
}

// New creates a new primitive type Validator.
func New(reg *registry.Registry) *Validator {
	return &Validator{
		registry:    reg,
		walker:      walker.New(reg),
		formatCache: make(map[string]typeFormat),
	}
}

// jsonType represents the JSON type categories relevant for FHIR.
type jsonType int

const (
	jsonTypeUnknown jsonType = iota
	jsonTypeNull
	jsonTypeBoolean
	jsonTypeNumber
	jsonTypeString
	jsonTypeArray
	jsonTypeObject
)

// validationContext holds context for primitive validation traversal.
type validationContext struct {
	rootSD  *registry.StructureDefinition
	rootIdx *elementIndex
	// coercions dice qué valores Normalize coaccionó a su tipo JSON (ya informó el tipo), o es nil
	coercions Coercions
}

// coerced dice si at es una posición que Normalize coaccionó.
func (c *validationContext) coerced(at valuePosition) bool {
	return c != nil && c.coercions != nil && c.coercions.Coerced(at.parent, at.key, at.index)
}

// elementIndex holds pre-processed element lookups for a StructureDefinition.
type elementIndex struct {
	// sd es la definición de la que sale el índice: la contentReference de un elemento se resuelve desde ella.
	sd     *registry.StructureDefinition
	byPath map[string]*registry.ElementDefinition
	// parents son las rutas que tienen hijos en el snapshot (los hijos propios van antes que la
	// contentReference, como en Registry.ChildrenOf).
	parents map[string]bool
	// targets guarda, por elemento con contentReference, adonde apunta (*contentTarget): se resuelve
	// una vez, no por objeto. Los índices se comparten entre goroutines.
	targets sync.Map // map[*registry.ElementDefinition]*contentTarget
	// choiceTypes son los elementos de elección, por su ruta sin "[x]", como nodos del árbol del
	// snapshot: Registry.ChoiceType los toma para llegar a su elemento base.
	choiceTypes map[string]*registry.ElementNode
}

// contentTarget es el elemento al que apunta una contentReference y el índice de su definición; def es
// nil si la referencia no resuelve (la estructural informa lo que corresponda).
type contentTarget struct {
	def *registry.ElementDefinition
	idx *elementIndex
}

// Validate validates primitive types in a FHIR resource against its StructureDefinition.
//
// Deprecated: Use ValidateData for better performance when JSON is already parsed.
func (v *Validator) Validate(resource []byte, sd *registry.StructureDefinition) *issue.Result {
	result := issue.GetPooledResult()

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

// ValidateData validates primitive types in a pre-parsed FHIR resource against its StructureDefinition.
// This is the preferred method when JSON has already been parsed to avoid redundant parsing.
func (v *Validator) ValidateData(data map[string]any, sd *registry.StructureDefinition) *issue.Result {
	return v.ValidateDataContext(context.Background(), data, sd)
}

// ValidateDataContext is ValidateData, with what ctx's store found of the resources data holds
// (walker.WithDiscoveries).
func (v *Validator) ValidateDataContext(ctx context.Context, data map[string]any, sd *registry.StructureDefinition) *issue.Result {
	result := issue.GetPooledResult()

	rootType := sd.Type
	if rootType == "" {
		return result
	}

	idx := v.getOrBuildIndex(sd)
	coercions := coercionsIn(ctx)
	vctx := &validationContext{
		rootSD:    sd,
		rootIdx:   idx,
		coercions: coercions,
	}

	v.validateElement(data, rootType, rootType, idx, vctx, result)

	// Walk every resource it holds, at any depth (contained resources, Bundle entries, the
	// resources other elements hold): the descent stops at the elements that hold them.
	v.walker.WalkAllContext(ctx, data, rootType, rootType, func(wctx *walker.ResourceContext) bool {
		// Skip root resource (already validated above)
		if wctx.FHIRPath == rootType {
			return true
		}

		// Build index and context for the nested resource (cached)
		nestedIdx := v.getOrBuildIndex(wctx.SD)
		nestedCtx := &validationContext{
			rootSD:    wctx.SD,
			rootIdx:   nestedIdx,
			coercions: coercions,
		}

		// Validate primitive types in the nested resource
		v.validateElement(wctx.Data, wctx.ResourceType, wctx.FHIRPath, nestedIdx, nestedCtx, result)
		return true
	})

	return result
}

// buildElementIndex creates an index for fast element lookup from a StructureDefinition.
func buildElementIndex(sd *registry.StructureDefinition) *elementIndex {
	idx := &elementIndex{
		sd:          sd,
		byPath:      make(map[string]*registry.ElementDefinition),
		parents:     make(map[string]bool),
		choiceTypes: make(map[string]*registry.ElementNode),
	}

	if sd.Snapshot == nil {
		return idx
	}

	tree := sd.Tree()
	for i := range sd.Snapshot.Element {
		elem := &sd.Snapshot.Element[i]
		idx.byPath[elem.Path] = elem
		if i := strings.LastIndexByte(elem.Path, '.'); i >= 0 {
			idx.parents[elem.Path[:i]] = true
		}

		if strings.HasSuffix(elem.Path, "[x]") {
			basePath := strings.TrimSuffix(elem.Path, "[x]")
			// Un elemento sin id no está en el árbol: sin su definición, solo sus tipos propios.
			node := tree.ByID(elem.ID)
			if node == nil {
				node = &registry.ElementNode{Def: elem}
			}
			idx.choiceTypes[basePath] = node
		}
	}

	return idx
}

// getOrBuildIndex returns a cached element index or builds and caches a new one.
func (v *Validator) getOrBuildIndex(sd *registry.StructureDefinition) *elementIndex {
	if sd == nil || sd.URL == "" {
		return buildElementIndex(sd)
	}

	// Check cache
	if cached, ok := v.idxCache.Load(sd.URL); ok {
		if idx, ok := cached.(*elementIndex); ok {
			return idx
		}
	}

	// Construir y guardar en el cache: con LoadOrStore, dos goroutines que construyen a la vez comparten un solo índice
	built := buildElementIndex(sd)
	if stored, loaded := v.idxCache.LoadOrStore(sd.URL, built); loaded {
		if idx, ok := stored.(*elementIndex); ok {
			return idx
		}
	}
	return built
}

// validateElement recursively validates primitive types in an element and its children.
func (v *Validator) validateElement(
	data map[string]any,
	sdPath string,
	fhirPath string,
	idx *elementIndex,
	ctx *validationContext,
	result *issue.Result,
) {
	// Las claves en orden de nombre: los issues salen siempre en el mismo orden (#174)
	keys := objectkeys.Sorted(data)
	defer keys.Release()
	for _, key := range keys.List {
		value := data[key]
		if key == "resourceType" && v.registry.IsResourceType(sdPath) {
			// A resource's own type (json.html#resources), not an element: the resource's root.
			continue
		}

		elementSDPath := sdPath + "." + key
		elementFHIRPath := fhirPath + "." + key

		resolved := v.resolveElementDefinition(elementSDPath, key, idx)
		if resolved == nil {
			// Unknown element - structural validator handles this
			continue
		}

		v.validateValue(value, resolved, elementSDPath, elementFHIRPath, valuePosition{data, key, -1}, idx, ctx, result)
	}
}

// resolvedElement contains the ElementDefinition and the resolved type name.
type resolvedElement struct {
	elemDef      *registry.ElementDefinition
	resolvedType string
}

// resolveElementDefinition finds the ElementDefinition for an element.
func (v *Validator) resolveElementDefinition(
	elementPath string,
	elementName string,
	idx *elementIndex,
) *resolvedElement {
	// La clave nombra al elemento mismo, no es una ruta ("contact.name") ni un choice por su ruta ("value[x]")
	if elemDef := idx.byPath[elementPath]; registry.MatchesExactly(elementName, elemDef) {
		typeName := ""
		if len(elemDef.Type) == 1 {
			typeName = registry.FHIRTypeOf(&elemDef.Type[0])
		}
		return &resolvedElement{
			elemDef:      elemDef,
			resolvedType: typeName,
		}
	}

	if !registry.IsElementName(elementName) {
		return nil
	}

	// Un elemento de elección del mismo padre, como lo resuelve la fase estructural (#59), cuyo tipo en
	// la definición base nombra la propiedad con la inicial en mayúscula (formats.html#choice;
	// json.html: los nombres distinguen mayúsculas). Un tipo que el perfil no permite sigue nombrando la
	// propiedad: su valor se revisa como ese tipo, como hace HL7 (#180).
	parentPath := elementPath[:strings.LastIndex(elementPath, ".")+1]
	for choiceBasePath, choiceNode := range idx.choiceTypes {
		choiceBaseName := choiceBasePath[strings.LastIndex(choiceBasePath, ".")+1:]
		if choiceBasePath != parentPath+choiceBaseName {
			continue
		}
		if matchedType := v.registry.ChoiceType(choiceNode, elementName); matchedType != "" {
			return &resolvedElement{
				elemDef:      choiceNode.Def,
				resolvedType: matchedType,
			}
		}
	}

	return nil
}

// valuePosition es dónde está un valor en la instancia: el objeto que lo tiene, su clave y su índice en el arreglo
// (-1 si el elemento no es un arreglo). Es la identidad de la marca de coerción (Coercions).
type valuePosition struct {
	parent map[string]any
	key    string
	index  int
}

// validateValue validates a value against its expected type.
func (v *Validator) validateValue(
	value any,
	resolved *resolvedElement,
	sdPath string,
	fhirPath string,
	at valuePosition,
	idx *elementIndex,
	ctx *validationContext,
	result *issue.Result,
) {
	switch val := value.(type) {
	case map[string]any:
		if v.registry.HoldsResource(resolved.elemDef) {
			// A resource the walk visits, against its own type.
			return
		}
		// Complex element - validate nested elements
		v.validateComplexElement(val, resolved, sdPath, fhirPath, idx, ctx, result)

	case []any:
		if resolved.elemDef != nil && !resolved.elemDef.Repeats() {
			// An array where one value goes: the structural phase reports it, and HL7 checks
			// nothing in it.
			return
		}
		// Array - validate each element
		for i, item := range val {
			arrayFHIRPath := fmt.Sprintf("%s[%d]", fhirPath, i)
			v.validateValue(item, resolved, sdPath, arrayFHIRPath, valuePosition{at.parent, at.key, i}, idx, ctx, result)
		}

	default:
		// Primitive value - validate type
		v.validatePrimitiveValue(val, resolved, fhirPath, ctx.coerced(at), result)
	}
}

// validateComplexElement validates nested elements in a complex type.
func (v *Validator) validateComplexElement(
	data map[string]any,
	resolved *resolvedElement,
	sdPath string,
	fhirPath string,
	currentIdx *elementIndex,
	ctx *validationContext,
	result *issue.Result,
) {
	typeName := resolved.resolvedType
	if typeName == "" && resolved.elemDef != nil && len(resolved.elemDef.Type) == 1 {
		typeName = resolved.elemDef.Type[0].Code
	}

	if typeName == "" {
		// Sin tipo: o es una contentReference, cuyo contenido es el del elemento al que apunta
		// (elementdefinition.html#ElementDefinition.contentReference), o no hay nada que recorrer.
		if resolved.elemDef == nil || resolved.elemDef.ContentReference == nil {
			return
		}
		v.validateContentReference(data, resolved.elemDef, fhirPath, currentIdx, ctx, result)
		return
	}

	// Get the StructureDefinition for this type.
	typeSD := v.registry.GetByType(typeName)
	if typeSD == nil {
		return
	}

	if typeSD.Kind == "primitive-type" {
		return
	}

	// If the type is an inline container (its SD only defines infrastructure
	// children like id/extension/modifierExtension), the real children are
	// defined in the parent SD. Continue with the current SD path and index.
	// This covers BackboneElement, Element, and any similar infrastructure type
	// without hardcoding type names — derived from the SD's own snapshot.
	if v.isInlineContainerType(typeSD) {
		v.validateElement(data, sdPath, fhirPath, currentIdx, ctx, result)
		return
	}

	typeIdx := v.getOrBuildIndex(typeSD)
	v.validateElement(data, typeName, fhirPath, typeIdx, ctx, result)
}

// validateContentReference sigue data, el valor de un elemento con contentReference, con la definición
// del elemento al que apunta: la misma u otra (url#id), de un contenedor en línea o de un tipo de datos,
// que a su vez puede ser una contentReference. Si el snapshot desenrolla hijos bajo el elemento, esos van
// primero, como en Registry.ChildrenOf. Una referencia que no resuelve, o una cadena que no termina,
// no sigue nada.
func (v *Validator) validateContentReference(
	data map[string]any,
	elemDef *registry.ElementDefinition,
	fhirPath string,
	idx *elementIndex,
	ctx *validationContext,
	result *issue.Result,
) {
	for hops := 0; ; hops++ {
		if idx.parents[elemDef.Path] {
			v.validateElement(data, elemDef.Path, fhirPath, idx, ctx, result)
			return
		}
		if hops >= registry.MaxContentReferenceHops {
			return
		}
		target := v.resolveContentTarget(idx, elemDef)
		if target.def == nil {
			return
		}
		elemDef, idx = target.def, target.idx
		if elemDef.ContentReference == nil {
			v.validateComplexElement(data, &resolvedElement{elemDef: elemDef}, elemDef.Path, fhirPath, idx, ctx, result)
			return
		}
	}
}

// resolveContentTarget resuelve la contentReference de elemDef, un elemento de idx, una vez por elemento.
func (v *Validator) resolveContentTarget(idx *elementIndex, elemDef *registry.ElementDefinition) *contentTarget {
	if cached, ok := idx.targets.Load(elemDef); ok {
		if t, ok := cached.(*contentTarget); ok {
			return t
		}
	}
	target := &contentTarget{}
	if idx.sd != nil {
		if node := idx.sd.Tree().ByID(elemDef.ID); node != nil {
			if tsd, tnode, _ := v.registry.ContentReferenceTarget(idx.sd, node); tnode != nil {
				target.def, target.idx = tnode.Def, v.getOrBuildIndex(tsd)
			}
		}
	}
	if actual, loaded := idx.targets.LoadOrStore(elemDef, target); loaded {
		if t, ok := actual.(*contentTarget); ok {
			return t
		}
	}
	return target
}

// validatePrimitiveValue validates a primitive value against its expected type.
//
// Con coerced, Normalize ya informó el tipo JSON equivocado de este valor y lo dejó como el tipo lo pide, o como
// el texto que escribió la fuente si no parsea (ADR-006): no se informa otra vez, y se valida el formato del texto.
func (v *Validator) validatePrimitiveValue(
	value any,
	resolved *resolvedElement,
	fhirPath string,
	coerced bool,
	result *issue.Result,
) {
	typeName := resolved.resolvedType
	if typeName == "" || value == nil || !v.registry.IsPrimitiveTypeCode(typeName) {
		// A null, or a simple value where a complex type or a resource goes, is not written as its
		// element says: the structural phase reports it (json.html).
		return
	}

	// Get actual JSON type
	actualType := getJSONType(value)

	// Get expected JSON type for the FHIR type
	expectedType := getExpectedJSONType(typeName)

	// Validate JSON type matches
	if !coerced && !isTypeCompatible(actualType, expectedType, typeName) {
		result.AddErrorWithID(
			issue.DiagTypeWrongJSONType,
			map[string]any{"expected": jsonTypeName(expectedType)},
			fhirPath,
		)
		return
	}

	// For string-based types, validate regex pattern
	if actualType == jsonTypeString {
		strVal, ok := value.(string)
		if ok {
			v.validateStringFormat(strVal, typeName, fhirPath, result)
		}
	}

	// For numeric types represented as strings, validate regex
	if actualType == jsonTypeNumber && isNumericStringType(typeName) {
		// Convert to string for regex validation
		// Use appropriate format to avoid scientific notation for integers
		numStr := formatNumericValue(value, typeName)
		v.validateStringFormat(numStr, typeName, fhirPath, result)
	}
}

// formatNumericValue converts a numeric value to string with appropriate formatting.
// For integer types, it ensures the value is formatted as a plain integer without
// scientific notation (e.g., "22125503" instead of "2.2125503e+07").
func formatNumericValue(value any, typeName string) string {
	switch typeName {
	case typeInteger, typePositiveInt, typeUnsignedInt:
		// For integer types, format as integer to avoid scientific notation
		switch v := value.(type) {
		case float64:
			// Check if this is actually a whole number
			if v == float64(int64(v)) {
				return fmt.Sprintf("%d", int64(v))
			}
			// If it has a decimal part, it will fail the integer regex anyway
			return fmt.Sprintf("%v", v)
		case int64:
			return fmt.Sprintf("%d", v)
		case int:
			return fmt.Sprintf("%d", v)
		default:
			return fmt.Sprintf("%v", v)
		}
	case typeDecimal:
		// For decimal, preserve the numeric precision
		switch v := value.(type) {
		case float64:
			// Use a format that avoids scientific notation for reasonable values
			// but still handles very large/small numbers
			if v >= -1e15 && v <= 1e15 {
				return fmt.Sprintf("%f", v)
			}
			return fmt.Sprintf("%v", v)
		default:
			return fmt.Sprintf("%v", v)
		}
	default:
		return fmt.Sprintf("%v", value)
	}
}

// getJSONType returns the JSON type of a value.
func getJSONType(value any) jsonType {
	if value == nil {
		return jsonTypeNull
	}

	switch value.(type) {
	case bool:
		return jsonTypeBoolean
	case float64, int, int64, float32:
		return jsonTypeNumber
	case string:
		return jsonTypeString
	case []any:
		return jsonTypeArray
	case map[string]any:
		return jsonTypeObject
	default:
		return jsonTypeUnknown
	}
}

// getExpectedJSONType returns the expected JSON type for a FHIR primitive type (JSONKind, ADR-006). A name the
// table does not know is a string, as every primitive that is not boolean or numeric.
func getExpectedJSONType(typeName string) jsonType {
	kind, _ := JSONKind(typeName)
	switch kind {
	case KindBoolean:
		return jsonTypeBoolean
	case KindNumber:
		return jsonTypeNumber
	default:
		return jsonTypeString
	}
}

// isTypeCompatible checks if the actual JSON type is compatible with the expected type.
func isTypeCompatible(actual, expected jsonType, _ string) bool {
	return actual == expected
}

// isNumericStringType returns true if the type is numeric but needs string regex validation.
func isNumericStringType(typeName string) bool {
	switch typeName {
	case typeInteger, typeDecimal, typePositiveInt, typeUnsignedInt:
		return true
	default:
		return false
	}
}

// jsonTypeName returns a human-readable name for a JSON type.
func jsonTypeName(t jsonType) string {
	switch t {
	case jsonTypeNull:
		return "null"
	case jsonTypeBoolean:
		return "boolean"
	case jsonTypeNumber:
		return "number"
	case jsonTypeString:
		return "string"
	case jsonTypeArray:
		return "array"
	case jsonTypeObject:
		return "object"
	default:
		return "unknown"
	}
}

// validateStringFormat validates a value's text against what the SD of its type asks: the regex
// pattern and, for dates and times, what a regex cannot check. A value gets one format error. It
// reports whether the text is valid.
func (v *Validator) validateStringFormat(value, typeName, fhirPath string, result *issue.Result) bool {
	format := v.formatOfType(typeName)

	// The regex must match the entire string
	if (format.regex == nil || format.regex.MatchString(value)) && format.temporal.accepts(value) {
		return true
	}
	result.AddErrorWithID(
		issue.DiagTypeInvalidFormat,
		map[string]any{"value": truncateValue(value), "type": typeName},
		fhirPath,
	)
	return false
}

// typeFormat is what a primitive type's definition asks of its text.
type typeFormat struct {
	sd       *registry.StructureDefinition // the definition it was read from
	regex    *regexp.Regexp                // nil if the definition has none
	temporal temporalKind
}

// formatOfType returns the format of a primitive type, cached for its definition: another one
// loaded later for the same name is read again. A name that is no primitive type, or one with no
// snapshot yet, asks nothing and is not remembered.
func (v *Validator) formatOfType(typeName string) typeFormat {
	sd := v.registry.GetByType(typeName)
	if sd == nil {
		return typeFormat{}
	}
	v.formatCacheMu.RLock()
	cached := v.formatCache[typeName]
	v.formatCacheMu.RUnlock()
	if cached.sd == sd {
		return cached
	}

	element := valueElement(sd)
	if element == nil {
		return typeFormat{}
	}
	format := typeFormat{sd: sd, regex: compileFormat(element), temporal: temporalKindOf(element)}

	v.formatCacheMu.Lock()
	v.formatCache[typeName] = format
	v.formatCacheMu.Unlock()

	return format
}

// valueElement returns the value element of the primitive type sd, `<type>.value`, or nil when sd
// is no primitive type or its snapshot is not available yet. It never generates the snapshot, which
// another goroutine may be doing: Tree looks for it under its lock, and an empty tree with no
// issues is one with no snapshot. Once there, a snapshot is not replaced, so it can be read. The
// element is looked for by path, as a definition may lack the ids the tree is built from.
func valueElement(sd *registry.StructureDefinition) *registry.ElementDefinition {
	if sd == nil || sd.Kind != registry.KindPrimitiveType {
		return nil
	}
	if tree := sd.Tree(); tree.Root() == nil && len(tree.Issues()) == 0 {
		return nil
	}
	elements := sd.Snapshot.Element
	valuePath := elements[0].Path + ".value"
	for i := range elements {
		if elements[i].Path == valuePath {
			return &elements[i]
		}
	}
	return nil
}

// extractRegex extracts the regex pattern from the value element of a primitive type.
func extractRegex(value *registry.ElementDefinition) string {
	for _, t := range value.Type {
		for _, ext := range t.Extension {
			if ext.URL == "http://hl7.org/fhir/StructureDefinition/regex" {
				return ext.ValueString
			}
		}
	}
	return ""
}

// infrastructureChildren are the only children that inline container types
// (Element, BackboneElement) define in their own StructureDefinition.
var infrastructureChildren = map[string]bool{
	"id": true, "extension": true, "modifierExtension": true,
}

// isInlineContainerType checks if a type SD is an inline container whose real
// children are defined in the parent SD, not in its own. Derived from the SD
// snapshot: if ALL non-root children are infrastructure-only (id, extension,
// modifierExtension), the type is an inline container.
func (v *Validator) isInlineContainerType(sd *registry.StructureDefinition) bool {
	if sd.Snapshot == nil {
		return false
	}
	for _, elem := range sd.Snapshot.Element {
		if elem.Path == sd.Type {
			continue // Skip root element.
		}
		// Extract the child name (last segment after the type prefix).
		child := strings.TrimPrefix(elem.Path, sd.Type+".")
		if strings.Contains(child, ".") {
			continue // Skip deeper nested paths.
		}
		if !infrastructureChildren[child] {
			return false
		}
	}
	return true
}

// truncateValue truncates a value for display in error messages.
func truncateValue(value string) string {
	if len(value) > 50 {
		return value[:47] + "..."
	}
	return value
}

// ValidateSinglePrimitive validates a single primitive value against its expected FHIR type.
// This is used by the extension validator to validate value[x] elements.
// It does not coerce: a value whose JSON type is not the one json.html asks for (JSONKind) is reported as
// TYPE_WRONG_JSON_TYPE and nothing of its text is validated. Only structural.Normalize coerces, on the resource.
// TypeName is the FHIR primitive type (e.g., "string", "boolean", "integer").
// Returns true if valid, false if invalid (and issues are added to result).
func (v *Validator) ValidateSinglePrimitive(value any, typeName, fhirPath string, result *issue.Result) bool {
	// Get actual JSON type
	actualType := getJSONType(value)

	// Get expected JSON type for the FHIR type
	expectedType := getExpectedJSONType(typeName)

	// Validate JSON type matches
	if !isTypeCompatible(actualType, expectedType, typeName) {
		result.AddErrorWithID(
			issue.DiagTypeWrongJSONType,
			map[string]any{
				"expected": jsonTypeName(expectedType),
				"actual":   jsonTypeName(actualType),
			},
			fhirPath,
		)
		return false
	}

	// For string-based types, validate regex pattern from SD
	if strVal, ok := value.(string); ok {
		return v.validateStringFormat(strVal, typeName, fhirPath, result)
	}

	// For numeric types, validate regex
	if actualType == jsonTypeNumber && isNumericStringType(typeName) {
		return v.validateStringFormat(formatNumericValue(value, typeName), typeName, fhirPath, result)
	}

	return true
}

// IsPrimitiveType returns true if typeName is a FHIR primitive type.
func (v *Validator) IsPrimitiveType(typeName string) bool {
	return v.registry.IsPrimitiveType(typeName)
}
