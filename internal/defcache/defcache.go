// Package defcache guarda lo que las fases construyen de una StructureDefinition (su índice de elementos),
// por la definición misma y no por su URL: una URL puede tener cargada más de una versión
// (plan 2026-12-27-caches-by-definition).
package defcache

import (
	"sync"

	"github.com/gofhir/validator/v2/pkg/registry"
)

// Cache guarda un T por definición. El valor cero está listo para usar.
type Cache[T any] struct {
	entries sync.Map // map[*registry.StructureDefinition]*T
}

// Get devuelve el T de sd: el guardado o el que build saca de sd y su snapshot (nil si no tiene).
//
// Solo se guarda el de una definición con snapshot, que puede generarse después, y que reg devuelve: una que
// trae quien llama se construye en cada uso, así la caché no crece más que el registro.
func (c *Cache[T]) Get(reg *registry.Registry, sd *registry.StructureDefinition,
	build func(*registry.StructureDefinition, *registry.Snapshot) *T) *T {
	if sd == nil {
		return build(sd, nil)
	}
	if cached, ok := c.entries.Load(sd); ok {
		if value, ok := cached.(*T); ok {
			return value
		}
	}
	snapshot := snapshotOf(sd)
	built := build(sd, snapshot)
	if snapshot == nil || !registered(reg, sd) {
		return built
	}
	// Con LoadOrStore, dos goroutines que construyen a la vez comparten uno solo
	stored, _ := c.entries.LoadOrStore(sd, built)
	if value, ok := stored.(*T); ok {
		return value
	}
	return built
}

// Len es la cantidad de definiciones guardadas.
func (c *Cache[T]) Len() int {
	n := 0
	c.entries.Range(func(_, _ any) bool {
		n++
		return true
	})
	return n
}

// snapshotOf devuelve el snapshot de sd, o nil si todavía no tiene. No lo genera. Tree lo busca con el candado
// de la definición, y una vez que está no se reemplaza, así que se puede leer: un árbol vacío y sin fallas
// es el de una definición sin snapshot.
func snapshotOf(sd *registry.StructureDefinition) *registry.Snapshot {
	if tree := sd.Tree(); tree.Root() == nil && len(tree.Issues()) == 0 {
		return nil
	}
	return sd.Snapshot
}

// registered dice si reg devuelve sd, por su canonical o por su tipo.
func registered(reg *registry.Registry, sd *registry.StructureDefinition) bool {
	return reg.GetByCanonical(sd.URL, sd.Version) == sd || reg.GetByURL(sd.URL) == sd || reg.GetByType(sd.Type) == sd
}
