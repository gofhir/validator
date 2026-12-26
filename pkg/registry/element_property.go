package registry

import "strings"

// fhirPathTypes es el prefijo de los códigos de tipo de FHIRPath (http://hl7.org/fhirpath/System.String).
const fhirPathTypes = "http://hl7.org/fhirpath/"

// RepresentationXMLAttr es el valor de ElementDefinition.representation de un elemento que una serialización XML
// escribe como atributo (Element.id, Extension.url).
const RepresentationXMLAttr = "xmlAttr"

// visited es el conjunto de lo ya visitado por una búsqueda en una cadena: una cadena de baseDefinition es corta, así
// que guarda los primeros en un arreglo de la pila (sin asignar) y busca en él linealmente; una cadena más larga crece
// a la memoria dinámica. Un ciclo (un modelo lógico que es su propio tipo) se corta por identidad, no por un tope de
// saltos que corte también una cadena finita.
type visited[T comparable] struct {
	small [8]T
	n     int
	more  []T
}

// add registra v y dice si ya estaba.
func (s *visited[T]) add(v T) bool {
	for i := 0; i < s.n && i < len(s.small); i++ {
		if s.small[i] == v {
			return true
		}
	}
	for _, m := range s.more {
		if m == v {
			return true
		}
	}
	if s.n < len(s.small) {
		s.small[s.n] = v
	} else {
		s.more = append(s.more, v)
	}
	s.n++
	return false
}

// FHIRTypeOf es el tipo FHIR que declara t: el código, o, si es un tipo de FHIRPath (el `id` de un recurso, la
// `url` de una extensión), el de la extensión structuredefinition-fhir-type y, si no la tiene, el del código
// (System.String es "string"), que es lo que lee la coerción del valor.
func FHIRTypeOf(t *Type) string {
	if strings.HasPrefix(t.Code, fhirPathTypes) {
		if declared := DeclaredFHIRType(t); declared != "" {
			return declared
		}
		return strings.ToLower(strings.TrimPrefix(t.Code, fhirPathSystemTypes))
	}
	return t.Code
}

// DeclaredFHIRType es el valor de la extensión structuredefinition-fhir-type de t, o "" si no la declara.
func DeclaredFHIRType(t *Type) string {
	if !strings.HasPrefix(t.Code, fhirPathTypes) {
		return ""
	}
	for i := range t.Extension {
		if t.Extension[i].URL == fhirTypeExtension && t.Extension[i].ValueURL != "" {
			return t.Extension[i].ValueURL
		}
	}
	return ""
}

// IsSystemTyped dice si el único tipo de node es un tipo de FHIRPath (System.String: el id de un recurso, la url de una
// extensión).
func IsSystemTyped(node *ElementNode) bool {
	return len(node.Def.Type) == 1 && strings.HasPrefix(node.Def.Type[0].Code, fhirPathTypes)
}

// ResolveTypeCode es el tipo FHIR de un valor de node: typeCode, o el único tipo del elemento si es "", y, si es un
// código de FHIRPath que node declara (System.String), el tipo FHIR que ese tipo declara: el de su
// structuredefinition-fhir-type o, si no lo trae, el del mismo elemento de su base (ElementFHIRType, el mismo que
// decide la admisión de su sombra) y, si nada lo declara, el de la coerción del código (FHIRTypeOf). Cualquier otro
// código queda como está.
func (r *Registry) ResolveTypeCode(node *ElementNode, typeCode string) string {
	// Un código que no es de FHIRPath no depende del elemento: se devuelve sin mirarlo (node puede ser nil).
	if typeCode != "" && !strings.HasPrefix(typeCode, fhirPathTypes) {
		return typeCode
	}
	if node == nil || node.Def == nil {
		return typeCode
	}
	types := node.Def.Type
	var t *Type
	if typeCode == "" {
		if len(types) == 1 {
			t = &types[0]
		}
	} else {
		for i := range types {
			if types[i].Code == typeCode {
				t = &types[i]
				break
			}
		}
	}
	if t == nil {
		return typeCode
	}
	if strings.HasPrefix(t.Code, fhirPathTypes) {
		if declared := r.ElementFHIRType(node); declared != "" {
			return declared
		}
	}
	return FHIRTypeOf(t)
}

// ElementFHIRType es el tipo FHIR primitivo que declara el elemento node con structuredefinition-fhir-type sobre un
// tipo de FHIRPath, o "" si el elemento no lo declara, ni en su base. Es la propiedad del elemento con respaldo en la
// base (elementProperty).
func (r *Registry) ElementFHIRType(node *ElementNode) string {
	v, _ := elementProperty(r, node, func(def *ElementDefinition) (string, bool) {
		if len(def.Type) != 1 {
			return "", false
		}
		declared := DeclaredFHIRType(&def.Type[0])
		return declared, declared != ""
	})
	return v
}

// ElementRepresentation es ElementDefinition.representation del elemento node, o la de su base si no la declara
// (elementProperty). Es nil si no la declara ninguno.
func (r *Registry) ElementRepresentation(node *ElementNode) []string {
	v, _ := elementProperty(r, node, func(def *ElementDefinition) ([]string, bool) {
		return def.Representation, len(def.Representation) > 0
	})
	return v
}

// elementProperty devuelve la propiedad que get lee del elemento node: la de su propia definición; si no la tiene,
// la del mismo elemento en la cadena de baseDefinition (un perfil que no la repite: «profiles must reproduce what
// the base standard does», ElementDefinition.representation); y si falta en toda la cadena, la del hijo del mismo
// nombre en la definición del tipo del elemento padre (Extension.extension.url es Extension.url). Una sola
// búsqueda para toda propiedad que un perfil puede omitir, de modo que no diverjan.
func elementProperty[T any](r *Registry, node *ElementNode, get func(*ElementDefinition) (T, bool)) (T, bool) {
	var seen visited[*ElementNode]
	for node != nil && node.Def != nil && !seen.add(node) {
		if v, ok := get(node.Def); ok {
			return v, true
		}
		node = r.propertyBase(node)
	}
	var zero T
	return zero, false
}

// propertyBase es el elemento del que node toma lo que no declara: el mismo elemento en la primera definición de la
// cadena de baseDefinition que lo tiene, perfil o no (un perfil de un perfil hereda lo que el primero declara); si
// ninguna lo tiene, el hijo del mismo nombre en la definición del tipo de su padre. Es nil si no hay ninguno.
func (r *Registry) propertyBase(node *ElementNode) *ElementNode {
	if b := r.inBaseChain(node); b != nil {
		return b
	}
	p := node.Parent
	if p == nil || p.Def == nil || !strings.HasPrefix(node.Def.Path, p.Def.Path+".") {
		return nil
	}
	typeSD := r.unrolledType(p, p)
	if typeSD == nil {
		return nil
	}
	root := typeSD.Tree().Root()
	if root == nil {
		return nil
	}
	if b := typeSD.Tree().ByID(root.Def.Path + node.Def.Path[len(p.Def.Path):]); b != node {
		return b
	}
	return nil
}

// inBaseChain devuelve el elemento de node en la primera definición de la cadena de baseDefinition de su
// definición que lo tiene, por id y, si no, por la ruta de su base (ElementDefinition.base.path, el mismo
// elemento en la definición de otro tipo), o nil. La cadena es la canónica: dos modelos lógicos que comparten
// la ruta son dos elementos.
func (r *Registry) inBaseChain(node *ElementNode) *ElementNode {
	if node.sd == nil {
		return nil
	}
	var basePath string
	if node.Def.Base != nil && node.Def.Base.Path != node.Def.ID {
		basePath = node.Def.Base.Path
	}
	var seen visited[*StructureDefinition]
	seen.add(node.sd)
	sd := node.sd
	for sd.BaseDefinition != "" {
		next, _ := r.ResolveCanonical(sd.BaseDefinition)
		if next == nil || seen.add(next) {
			return nil
		}
		sd = next
		if n := sd.Tree().ByID(node.Def.ID); n != nil {
			return n
		}
		if basePath != "" {
			if n := sd.Tree().ByID(basePath); n != nil {
				return n
			}
		}
	}
	return nil
}
