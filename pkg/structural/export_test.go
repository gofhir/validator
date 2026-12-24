package structural

import (
	"slices"
	"strings"

	"github.com/gofhir/validator/v2/pkg/registry"
)

// SetEncodeTwinForTest cambia la codificación del gemelo exacto de edits.apply (encodeTwin) para los tests de paquetes que usan
// Normalize a través del validador (validator_rollback_test.go, paquete structural_test). Devuelve la función que la restaura.
func SetEncodeTwinForTest(f func(map[string]any) ([]byte, error)) (restore func()) {
	old := encodeTwin
	encodeTwin = f
	return func() { encodeTwin = old }
}

// ContentChildNamesForTest da los nombres de los hijos con que la fase estructural juzga el valor del elemento id de sd, un elemento con
// contentReference: los del nodo que gobierna (su subárbol), o los de la definición de su tipo si nada gobierna. Si
// la cadena no resuelve o no termina, judged es false.
func ContentChildNamesForTest(v *Validator, sd *registry.StructureDefinition, id string) (names []string, judged bool) {
	node := sd.Tree().ByID(id)
	if node == nil {
		return nil, false
	}
	final, idx, gov, ok := v.walkContentReference(node, v.getOrBuildIndex(sd))
	if !ok {
		return nil, false
	}
	direct := func(byPath map[string]*registry.ElementDefinition, parent string) {
		for path := range byPath {
			if rest, found := strings.CutPrefix(path, parent+"."); found && !strings.Contains(rest, ".") {
				names = append(names, rest)
			}
		}
	}
	if gov != nil {
		direct(idx.subtree(gov).byPath, final.Def.Path)
	} else if len(final.Def.Type) == 1 {
		if typeSD := v.registry.GetByType(final.Def.Type[0].Code); typeSD != nil {
			direct(v.getOrBuildIndex(typeSD).byPath, typeSD.Type)
		}
	}
	slices.Sort(names)
	return names, true
}
