package structural

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/gofhir/validator/v2/pkg/registry"
)

// Plan docs/plans/2026-12-10-ele1-unknown-only.md §23.2: el índice de elementos se guarda por URL, y solo si sale de un snapshot; un
// índice del caché que es de otra definición (otro puntero con la misma URL) no se usa. Sin esto, un SD sin snapshot dejaba un índice
// vacío que, cuando el mismo puntero recibía su snapshot (EnsureSnapshot), hacía que Normalize quitara `gender`, que es conocido.

// cacheProbeSD es una definición diferencial de Patient, sin snapshot, con una URL propia.
func cacheProbeSD(t *testing.T, url string) *registry.StructureDefinition {
	t.Helper()
	src := `{"resourceType":"StructureDefinition","id":"cache-probe","url":"` + url + `","name":"CacheProbe","status":"draft","fhirVersion":"4.0.1",
	"kind":"resource","abstract":false,"type":"Patient","baseDefinition":"http://hl7.org/fhir/StructureDefinition/Patient","derivation":"constraint",
	"differential":{"element":[{"id":"Patient","path":"Patient"}]}}`
	var sd registry.StructureDefinition
	if err := json.Unmarshal([]byte(src), &sd); err != nil {
		t.Fatal(err)
	}
	if sd.Snapshot != nil {
		t.Fatal("the probe must have no snapshot")
	}
	return &sd
}

// normalizeKeys normaliza src con sd y devuelve las claves que quedan en la raíz del mapa.
func normalizeKeys(t *testing.T, v *Validator, sd *registry.StructureDefinition, src string) []string {
	t.Helper()
	var data map[string]any
	if err := json.Unmarshal([]byte(src), &data); err != nil {
		t.Fatal(err)
	}
	v.Normalize(data, []byte(src), sd)
	return csKeys(data)
}

func TestNormalizeIndexCacheIgnoresASnapshotlessIndexOfTheSamePointer(t *testing.T) {
	reg := setupTestRegistry(t)
	v := New(reg)
	const src = `{"resourceType":"Patient","gender":"male","zz":1}`
	sd := cacheProbeSD(t, "http://example.org/StructureDefinition/cache-probe-a")

	if got, want := normalizeKeys(t, v, sd, src), []string{"gender", "resourceType", "zz"}; !slices.Equal(got, want) {
		t.Fatalf("without a snapshot nothing is removed: keys %q, want %q", got, want)
	}
	// El mismo puntero recibe su snapshot (EnsureSnapshot)
	sd.Snapshot = reg.GetByType("Patient").Snapshot
	if got, want := normalizeKeys(t, v, sd, src), []string{"gender", "resourceType"}; !slices.Equal(got, want) {
		t.Errorf("with the snapshot `gender` stays and `zz` goes: keys %q, want %q", got, want)
	}
}

func TestNormalizeIndexCacheIsNotSharedByDifferentDefinitionsWithTheSameURL(t *testing.T) {
	reg := setupTestRegistry(t)
	const src = `{"resourceType":"Patient","gender":"male","zz":1}`
	const url = "http://example.org/StructureDefinition/cache-probe-b"
	withSnapshot := func() *registry.StructureDefinition {
		sd := cacheProbeSD(t, url)
		sd.Snapshot = reg.GetByType("Patient").Snapshot
		return sd
	}
	for _, order := range [][]string{{"snapshot", "differential"}, {"differential", "snapshot"}, {"snapshot", "snapshot", "differential"}} {
		v := New(reg)
		for _, kind := range order {
			var sd *registry.StructureDefinition
			var want []string
			if kind == "snapshot" {
				sd, want = withSnapshot(), []string{"gender", "resourceType"}
			} else {
				sd, want = cacheProbeSD(t, url), []string{"gender", "resourceType", "zz"}
			}
			if got := normalizeKeys(t, v, sd, src); !slices.Equal(got, want) {
				t.Errorf("order %v, %s definition: keys %q, want %q", order, kind, got, want)
			}
		}
	}
}
