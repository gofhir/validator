package main

import (
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/gofhir/validator/v2/pkg/loader"
	"github.com/gofhir/validator/v2/pkg/primitive"
	"github.com/gofhir/validator/v2/pkg/registry"
	"github.com/gofhir/validator/v2/pkg/specs"
)

// defaultRelease es el release de una corrida que no dice cuál es (como el de hl7diff run).
const defaultRelease = "4.0.1"

var (
	shadowRegistries   = map[string]*registry.Registry{}
	shadowRegistriesMu sync.Mutex
)

// registryOf carga, una vez por proceso, las definiciones core de version desde los paquetes que el validador embebe (no del
// caché de paquetes del disco, que una máquina puede no tener): un release sin paquetes embebidos, o que no carga, es un
// error y no un veredicto.
func registryOf(version string) (*registry.Registry, error) {
	shadowRegistriesMu.Lock()
	defer shadowRegistriesMu.Unlock()
	if reg, ok := shadowRegistries[version]; ok {
		return reg, nil
	}
	data := specs.GetPackages(version)
	if len(data) == 0 {
		return nil, fmt.Errorf("no core packages are embedded for FHIR %q", version)
	}
	packages, err := loader.NewLoader("").LoadFromEmbeddedData(data)
	if err != nil {
		return nil, fmt.Errorf("loading the core packages of FHIR %q: %w", version, err)
	}
	reg := registry.New()
	if err := reg.LoadFromPackages(packages); err != nil {
		return nil, fmt.Errorf("registering the core packages of FHIR %q: %w", version, err)
	}
	shadowRegistries[version] = reg
	return reg, nil
}

// hl7ResourceType es el tipo de un recurso embebido en una ubicación de HL7: «resource/*Patient/p1*/».
var hl7ResourceType = regexp.MustCompile(`/\*([A-Za-z][A-Za-z0-9]*)/[^*]*\*/`)

// embeddedResources devuelve, de written, una ubicación como la escribe HL7, el tipo de cada recurso embebido por la ruta
// que lo contiene, sin índices («Bundle.entry.resource» es «Patient»). La expresión de gofhir no trae el resourceType de un
// recurso embebido, y HL7 lo escribe en el comentario de la ubicación.
func embeddedResources(written string) map[string]string {
	var out map[string]string
	for _, m := range hl7ResourceType.FindAllStringSubmatchIndex(written, -1) {
		if out == nil {
			out = map[string]string{}
		}
		path := NormalizeHL7Location(written[:m[0]])
		out[indexSuffix.ReplaceAllString(path, "")] = written[m[2]:m[3]]
	}
	return out
}

// primitiveElement dice si path, una ruta de instancia sin índices ("Patient.name.given"), nombra un elemento de tipo
// primitivo, según las StructureDefinitions core del release de la corrida (json.html#primitive: solo un primitivo tiene la
// sombra "_x"). Los resources traen el tipo de cada recurso embebido de la ruta (embeddedResources). Es falso si no se resuelve: un
// elemento que no se conoce no explica que HL7 omita un índice. Las definiciones son las que ForRelease cargó (que falla si
// no puede); una tabla sin release usa las del release por defecto.
func (f *Families) primitiveElement(path string, resources map[string]string) bool {
	reg := f.reg
	if reg == nil {
		var err error
		if reg, err = registryOf(defaultRelease); err != nil {
			return false // la corrida pasa siempre por ForRelease, que ya informó el error
		}
	}
	code, ok := elementTypeCode(reg, strings.Split(path, "."), resources)
	return ok && reg.IsPrimitiveTypeCode(code)
}

// elementTypeCode es el código del único tipo del elemento que nombra segments (el recurso y sus propiedades). Cada
// segmento es un hijo del elemento anterior: uno que la definición del recurso detalla (los de un BackboneElement), o uno del
// tipo del elemento (HumanName.given), o un recurso embebido de tipo resources[ruta] cuando el tipo es Resource, y un choice
// tipado ("valueHumanName") es el elemento "value[x]" con el tipo que nombra.
func elementTypeCode(reg *registry.Registry, segments []string, resources map[string]string) (string, bool) {
	sd := reg.GetByType(segments[0])
	if sd == nil {
		return "", false
	}
	id, code := segments[0], segments[0] // el elemento de la definición sd donde se buscan los hijos, y su tipo
	path := segments[0]
	for _, seg := range segments[1:] {
		next, nextCode := childOf(reg, sd, id, seg)
		if next == nil {
			// el elemento es de un tipo (de dato o un recurso embebido): sus hijos son los de ese tipo
			typ := code
			if t, ok := resources[path]; ok {
				typ = t
			}
			if sd = reg.GetByType(typ); sd == nil {
				return "", false
			}
			if next, nextCode = childOf(reg, sd, typ, seg); next == nil {
				return "", false
			}
		}
		// un elemento con contentReference tiene los hijos del que nombra (ElementDefinition.contentReference)
		for hops := 0; next.Def.ContentReference != nil && hops < registry.MaxContentReferenceHops; hops++ {
			tsd, target, res := reg.ContentReferenceTarget(sd, next)
			if res != registry.ResolutionExact {
				break
			}
			sd, next = tsd, target
		}
		id, code, path = next.Def.Path, nextCode, path+"."+seg
	}
	if code == "" {
		return "", false
	}
	return code, true
}

// childOf devuelve el hijo seg del elemento id de sd y su tipo (el único que tiene, o el que nombra seg si es un choice
// tipado), o nil.
func childOf(reg *registry.Registry, sd *registry.StructureDefinition, id, seg string) (node *registry.ElementNode, code string) {
	tree := sd.Tree()
	if n := tree.ByID(id + "." + seg); n != nil {
		if len(n.Def.Type) != 1 {
			return n, ""
		}
		return n, primitive.FHIRTypeOf(&n.Def.Type[0])
	}
	for i := 1; i < len(seg); i++ {
		if n := tree.ByID(id + "." + seg[:i] + "[x]"); n != nil {
			if c := reg.ChoiceType(n, seg); c != "" {
				return n, c
			}
		}
	}
	return nil, ""
}
