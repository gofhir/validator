// Package structural provides structural validation of FHIR resources against StructureDefinitions.
package structural

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/gofhir/validator/v2/internal/defcache"
	"github.com/gofhir/validator/v2/internal/elementid"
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

// ReportResourceRejection informa por qué resourceType, el de un recurso, no puede serlo; nada si puede (ResourceOK).
func ReportResourceRejection(result *issue.Result, why registry.ResourceRejection, resourceType string, expression ...string) {
	params := map[string]any{typeParam: resourceType}
	switch why {
	case registry.ResourceUnknown:
		result.AddErrorWithID(issue.DiagStructureUnknownResource, params, expression...)
	case registry.ResourceAbstract:
		result.AddErrorWithID(issue.DiagStructureAbstractResource, params, expression...)
	}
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
	// idxCache caches element indexes by StructureDefinition for faster repeated lookups
	idxCache defcache.Cache[elementIndex]
	// formats guarda la regex del texto de cada primitivo numérico, por nombre del tipo (numberFormat)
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
	// byPath maps exact paths to ElementDefinitions
	byPath map[string]*registry.ElementDefinition
	// choiceTypes maps choice type base paths (without [x]) to their ElementDefinitions
	// e.g., "Patient.deceased" -> ElementDefinition for "Patient.deceased[x]"
	choiceTypes map[string]*registry.ElementDefinition
	// parents son las rutas que tienen hijos en el snapshot: los elementos definidos en línea
	parents map[string]bool
}

// typePosition es dónde está, en la definición del tipo del recurso, el objeto que se comprueba contra otra
// definición: una propiedad que ahí no está es desconocida aunque la otra definición la tenga. El valor cero no
// comprueba nada: la definición comprobada es la del tipo, o no hay con qué comprobarlo.
type typePosition struct {
	idx  *elementIndex
	path string
}

// resolvedElement contains the ElementDefinition and the resolved type name (for choice types).
type resolvedElement struct {
	elemDef      *registry.ElementDefinition
	resolvedType string // The actual type code from the SD (e.g., "CodeableConcept", "boolean")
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
	// shadowBase dice, del objeto de la sombra de un primitivo que se está recorriendo (su ruta, con la "_x"), la
	// ruta del elemento que la lleva: sus propias sombras ("_id" de la de un primitivo) se informan en el elemento
	// base, no en la propiedad (Patient.active.id, no Patient._active._id).
	shadowBase map[string]string
}

// skips dice si m es un nodo vacío puesto por Normalize (placeholder).
func (c *validationContext) skips(m map[string]any) bool {
	return c.placeholder != nil && c.placeholder(m)
}

// buildElementIndex creates an index for fast element lookup from a StructureDefinition and its
// snapshot, which is nil when it has none yet.
func buildElementIndex(sd *registry.StructureDefinition, snapshot *registry.Snapshot) *elementIndex {
	idx := &elementIndex{
		sd:          sd,
		byPath:      make(map[string]*registry.ElementDefinition),
		choiceTypes: make(map[string]*registry.ElementDefinition),
		parents:     make(map[string]bool),
	}

	if snapshot == nil {
		return idx
	}

	for i := range snapshot.Element {
		elem := &snapshot.Element[i]
		if dot := strings.LastIndexByte(elem.Path, '.'); dot >= 0 && !elementid.UnderSlice(elem.ID) {
			idx.parents[elem.Path[:dot]] = true
		}
		// The element itself, not a slice's: a snapshot lists an element before its slices, whose
		// elements share its paths and may allow fewer types (a slice of Parameters.parameter whose
		// value[x] is a boolean leaves another parameter's valueString the element's).
		if _, seen := idx.byPath[elem.Path]; seen {
			continue
		}
		idx.byPath[elem.Path] = elem

		// Index choice types by their base path (without [x])
		if strings.HasSuffix(elem.Path, "[x]") {
			basePath := strings.TrimSuffix(elem.Path, "[x]")
			idx.choiceTypes[basePath] = elem
		}
	}

	return idx
}

// getOrBuildIndex returns a cached element index or builds one (defcache).
func (v *Validator) getOrBuildIndex(sd *registry.StructureDefinition) *elementIndex {
	return v.idxCache.Get(v.registry, sd, buildElementIndex)
}

// typePositionOf es la posición, en la definición de su tipo (typeName), de un valor comprobado contra sd. Es el
// valor cero si sd es la definición del tipo o un modelo lógico, que define sus propios elementos aunque su tipo
// se llame como otro, o si la del tipo no está o no tiene snapshot: sin evidencia no se afirma que falte un elemento.
func (v *Validator) typePositionOf(typeName string, sd *registry.StructureDefinition) typePosition {
	typeSD := v.registry.GetByType(typeName)
	if typeSD == nil || typeSD == sd || sd.Kind == registry.KindLogical {
		return typePosition{}
	}
	return v.positionIn(v.getOrBuildIndex(typeSD), typeSD.Type)
}

// positionIn es la posición path de idx, o el valor cero si idx no la tiene.
func (v *Validator) positionIn(idx *elementIndex, path string) typePosition {
	if idx.byPath[path] == nil {
		return typePosition{}
	}
	return typePosition{idx, path}
}

// followReference sigue las contentReference desde def, un elemento de idx, hasta el que define su contenido: uno con
// hijos en su snapshot, o uno sin contentReference (def mismo si no tiene). El destino puede ser de otra definición,
// la que nombra el canonical. Es nil si una no resuelve o la cadena no termina.
func (v *Validator) followReference(idx *elementIndex, def *registry.ElementDefinition) (*elementIndex, *registry.ElementDefinition) {
	for hops := 0; def.ContentReference != nil && !idx.parents[def.Path]; hops++ {
		if hops >= registry.MaxContentReferenceHops {
			return nil, nil
		}
		sd, target, _ := v.registry.ContentReferenceTarget(idx.sd, idx.sd.Tree().ByID(def.ID))
		if target == nil {
			return nil, nil
		}
		if sd != idx.sd {
			idx = v.getOrBuildIndex(sd)
		}
		def = target.Def
	}
	return idx, def
}

// typeContent es la posición en el tipo del contenido de def, un elemento de at cuyo valor es del tipo
// typeName: el mismo índice si está definido en línea, el del elemento al que apunta su contentReference, o el
// de su tipo de dato. Es el valor cero cuando no se puede determinar.
func (v *Validator) typeContent(at typePosition, def *registry.ElementDefinition, typeName string) typePosition {
	idx, target := v.followReference(at.idx, def)
	switch {
	case target == nil:
		return typePosition{}
	case idx.parents[target.Path]:
		return typePosition{idx, target.Path}
	case target != def:
		typeName = ""
		if len(target.Type) == 1 {
			typeName = target.Type[0].Code
		}
	}
	typeSD := v.registry.GetByType(typeName)
	if typeSD == nil || typeSD.Kind == registry.KindPrimitiveType {
		return typePosition{}
	}
	return v.positionIn(v.getOrBuildIndex(typeSD), typeSD.Type)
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
	instanceType := v.registry.InstanceType(data, sd)
	v.validateElement(data, rootType, instanceType, idx, v.typePositionOf(instanceType, sd), ctx, result)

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
	at typePosition, // Position in the definition of the resource's type, when idx is another's
	ctx *validationContext,
	result *issue.Result,
) {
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
		v.validateKey(data, key, sdPath, fhirPath, idx, at, ctx, result, false)
	}
}

// validateKey valida key, una propiedad de data. Con shapeOnly, solo su forma: no baja a su contenido.
func (v *Validator) validateKey(data map[string]any, key, sdPath, fhirPath string, idx *elementIndex, at typePosition, ctx *validationContext, result *issue.Result, shapeOnly bool) {
	value := data[key]
	// A resource's own type (json.html#resources), not an element, at the resource's root:
	// handled separately.
	if key == resourceTypeKey && v.registry.IsResourceType(sdPath) {
		return
	}

	// Handle shadow elements (_elementName) for primitive extensions
	// Per FHIR spec, for any primitive element "foo", there can be "_foo" containing id and extension
	if strings.HasPrefix(key, "_") {
		v.validateShadow(data, key, value, sdPath, fhirPath, idx, at, ctx, result, shapeOnly)
		return
	}

	// Build paths for this element
	elementSDPath := sdPath + "." + key
	elementFHIRPath := fhirPath + "." + key

	// Try to find the ElementDefinition
	resolved := v.resolveElementDefinition(elementSDPath, key, idx)

	// The element of the resource's type, which has to have it too
	var typeDef *registry.ElementDefinition
	var typeName string
	if resolved != nil && at.idx != nil {
		path := elementSDPath
		if at.path != sdPath {
			path = at.path + "." + key
		}
		if typeDef, typeName = v.lookupElement(path, key, at.idx); typeDef == nil {
			resolved = nil
		}
	}

	if resolved == nil {
		// Unknown element - report error
		result.AddErrorWithID(
			issue.DiagStructureUnknownElement,
			map[string]any{"element": key},
			unknownExpression(key, sdPath, fhirPath, idx, at),
		)
		return
	}

	// The value's shape (json.html), then its children, by its type
	if content, ok := v.checkShape(data, key, value, resolved, elementFHIRPath, ctx, result); ok && !shapeOnly {
		var inside typePosition
		if typeDef != nil && hasMembers(content) {
			inside = v.typeContent(at, typeDef, typeName)
		}
		v.validateChildren(content, resolved, elementSDPath, elementFHIRPath, idx, inside, ctx, result)
	}
}

// hasMembers dice si value es un objeto o un arreglo: solo en ellos hay propiedades que comprobar.
func hasMembers(value any) bool {
	switch value.(type) {
	case map[string]any, []any:
		return true
	}
	return false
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
	v.validateKey(data, key, sdPath, fhirPath, idx, typePosition{}, scratch, res, true)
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
func (v *Validator) validateShadow(data map[string]any, key string, value any, sdPath, fhirPath string, idx *elementIndex, at typePosition, ctx *validationContext, result *issue.Result, shapeOnly bool) {
	baseKey := key[1:]
	base := v.shadowedElement(baseKey, sdPath, idx)
	if base != nil && at.idx != nil {
		// The resource's type has to have the primitive too
		if def, typeName := v.lookupElement(at.path+"."+baseKey, baseKey, at.idx); def == nil || !v.takesShadow(def, typeName, at.idx) {
			base = nil
		}
	}
	if base == nil {
		// The base element doesn't exist or isn't a primitive
		result.AddErrorWithID(issue.DiagStructureUnknownElement, map[string]any{"element": key}, unknownExpression(key, sdPath, fhirPath, idx, at))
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
// no cumplen ninguna de las dos condiciones: se informan en padre + clave. La ruta de choice se mira en la
// definición del tipo del recurso cuando hay posición en ella (at): así sale igual contra cada perfil.
func unknownExpression(key, sdPath, fhirPath string, idx *elementIndex, at typePosition) string {
	if strings.Contains(key, ".") {
		return fhirPath
	}
	if at.idx != nil {
		idx, sdPath = at.idx, at.path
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
	if resolved == nil || !v.takesShadow(resolved.elemDef, resolved.resolvedType, idx) {
		return nil
	}
	return resolved
}

// takesShadow reports whether def, an element of idx whose value has the type typeName (or ""), is
// a primitive, the only elements with a "_" sibling.
func (v *Validator) takesShadow(def *registry.ElementDefinition, typeName string, idx *elementIndex) bool {
	if len(def.Type) == 0 {
		return false
	}
	if typeName == "" {
		typeName = def.Type[0].Code
	}
	if v.isPrimitiveType(typeName) {
		return true
	}
	if !strings.HasPrefix(typeName, fhirPathTypes) {
		return false
	}
	node := choiceNode(idx, def)
	if node == nil {
		return false
	}
	fhirType := v.registry.ElementFHIRType(node)
	return fhirType != "" && v.isPrimitiveType(fhirType)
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
		v.validateElement(val, elementSD.Type, path, idx, typePosition{}, ctx, result)
	case []any:
		for i, item := range val {
			if m, ok := item.(map[string]any); ok {
				at := fmt.Sprintf("%s[%d]", path, i)
				if hasShadowKey(m) {
					inside(at, fmt.Sprintf("%s[%d]", basePath, i))
				}
				v.validateElement(m, elementSD.Type, at, idx, typePosition{}, ctx, result)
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
	elemDef, typeName := v.lookupElement(elementPath, elementName, idx)
	if elemDef == nil {
		return nil
	}

	return &resolvedElement{
		elemDef:      elemDef,
		resolvedType: typeName,
	}
}

// lookupElement is resolveElementDefinition without building a resolvedElement: the element, or nil,
// and the type its value has, or "".
func (v *Validator) lookupElement(elementPath, elementName string, idx *elementIndex) (elemDef *registry.ElementDefinition, typeName string) {
	// 1. Prueba la coincidencia exacta de ruta: la clave nombra el elemento mismo, no una ruta ("contact.name") ni un
	// choice por su ruta ("value[x]"), que JSON escribe con su tipo (formats.html#choice)
	if def := idx.byPath[elementPath]; registry.MatchesExactly(elementName, def) {
		if len(def.Type) == 1 {
			typeName = def.Type[0].Code
		}
		return def, typeName
	}

	// 2. Try resolving as choice type
	if !registry.IsElementName(elementName) {
		return nil, ""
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
			if matchedType := v.baseChoiceType(idx, choiceElemDef, elementName); matchedType != "" {
				return choiceElemDef, matchedType
			}
		}
	}

	return nil, ""
}

// validateChildren validates the children of an element based on its type.
func (v *Validator) validateChildren(
	value any,
	resolved *resolvedElement,
	sdPath string,
	fhirPath string,
	idx *elementIndex,
	at typePosition,
	ctx *validationContext,
	result *issue.Result,
) {
	switch val := value.(type) {
	case map[string]any:
		// Complex element - get the type's StructureDefinition
		v.validateComplexElement(val, resolved, sdPath, fhirPath, idx, at, ctx, result)

	case []any:
		// Check if this is a contained resources array: an element of another type may have that name. A
		// contentReference carries no type of its own, so it says nothing against it
		if strings.HasSuffix(sdPath, ".contained") &&
			(resolved.elemDef.ContentReference != nil || v.registry.HoldsResource(resolved.elemDef)) {
			v.validateContainedResources(val, fhirPath, ctx, result)
			return
		}

		// Array - validate each element
		for i, item := range val {
			arrayFHIRPath := fmt.Sprintf("%s[%d]", fhirPath, i)
			v.validateChildren(item, resolved, sdPath, arrayFHIRPath, idx, at, ctx, result)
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
		containedSD, why := v.registry.ResourceDefinition(resourceType)
		if why != registry.ResourceOK {
			ReportResourceRejection(result, why, resourceType, fmt.Sprintf("%s[%d]", baseFhirPath, i))
			continue
		}

		// Build index and context for the contained resource (cached)
		containedIdx := v.getOrBuildIndex(containedSD)
		containedCtx := &validationContext{
			rootSD:  containedSD,
			rootIdx: containedIdx,
			edits:   ctx.edits,

			placeholder: ctx.placeholder,
			selecting:   ctx.selecting,
		}

		// Validate the contained resource against its own SD
		containedFhirPath := fmt.Sprintf("%s[%d]", baseFhirPath, i)
		v.validateElement(resourceMap, resourceType, containedFhirPath, containedIdx, typePosition{}, containedCtx, result)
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
	resourceSD, why := v.registry.ResourceDefinition(resourceType)
	if why != registry.ResourceOK {
		ReportResourceRejection(result, why, resourceType, fhirPath)
		return
	}

	// Build index and context for the resource (cached)
	resourceIdx := v.getOrBuildIndex(resourceSD)
	resourceCtx := &validationContext{
		rootSD:  resourceSD,
		rootIdx: resourceIdx,
		edits:   ctx.edits,

		placeholder: ctx.placeholder,
		selecting:   ctx.selecting,
	}

	// Validate the resource against its own SD
	v.validateElement(data, resourceType, fhirPath, resourceIdx, typePosition{}, resourceCtx, result)
}

// validateComplexElement validates a complex element against its type's StructureDefinition.
func (v *Validator) validateComplexElement(
	data map[string]any,
	resolved *resolvedElement,
	sdPath string,
	fhirPath string,
	currentIdx *elementIndex, // Index of the current SD (for inline elements)
	at typePosition,
	ctx *validationContext,
	result *issue.Result,
) {
	// Handle contentReference - for recursive structures like Questionnaire.item.item
	// The contentReference points to another element whose definition should be used
	if resolved.elemDef.ContentReference != nil {
		idx, target := v.followReference(currentIdx, resolved.elemDef)
		switch {
		case target == nil: // The content can't be determined: nothing is said of it
		case idx.parents[target.Path]:
			v.validateElement(data, target.Path, fhirPath, idx, at, ctx, result)
		default:
			v.validateComplexElement(data, &resolvedElement{elemDef: target}, target.Path, fhirPath, idx, at, ctx, result)
		}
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
		v.validateElement(data, sdPath, fhirPath, currentIdx, at, ctx, result)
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
	if typeSD.Kind == registry.KindPrimitiveType {
		// Primitive types don't have children to validate structurally
		return
	}

	// Build element index for the type's SD (cached)
	typeIdx := v.getOrBuildIndex(typeSD)

	// The type of the resource goes into the same definition: nothing left to compare
	if at.idx == typeIdx && at.path == typeName {
		at = typePosition{}
	}

	// Validate children against the type's SD
	v.validateElement(data, typeName, fhirPath, typeIdx, at, ctx, result)
}

// GetElementsChecked returns the number of elements that were checked.
// This is used for statistics.
func (v *Validator) GetElementsChecked() int {
	// This would need to be tracked during validation
	// For now, return 0 - will be implemented with stats tracking
	return 0
}
