package primitive

import (
	"encoding/json"
	"slices"
	"strconv"
	"sync"
	"testing"

	"github.com/gofhir/validator/v2/pkg/loader"
	"github.com/gofhir/validator/v2/pkg/registry"
)

// Plan: docs/plans/2026-12-27-caches-by-definition.md.

const (
	defBase    = "http://example.org/StructureDefinition/"
	patientURL = "http://hl7.org/fhir/StructureDefinition/Patient"
)

// loadDefinitions carga defs en reg como un paquete.
func loadDefinitions(t testing.TB, reg *registry.Registry, defs ...map[string]any) {
	t.Helper()
	pkg := &loader.Package{Name: "test", Version: "1", Resources: map[string]json.RawMessage{}}
	for i, d := range defs {
		raw, err := json.Marshal(d)
		if err != nil {
			t.Fatal(err)
		}
		pkg.Resources[strconv.Itoa(i)] = raw
	}
	if err := reg.LoadFromPackages([]*loader.Package{pkg}); err != nil {
		t.Fatal(err)
	}
}

// elementJSON es un ElementDefinition de ruta path, de tipo code si no es "".
func elementJSON(path, code string) map[string]any {
	e := map[string]any{"id": path, "path": path, "min": 0, "max": "1", "base": map[string]any{"path": path, "min": 0, "max": "1"}}
	if code != "" {
		e["type"] = []any{map[string]any{"code": code}}
	}
	return e
}

// definitionJSON es un StructureDefinition de tipo typ; sin elements, solo con diferencial.
func definitionJSON(url, version, typ, derivation, base string, elements ...map[string]any) map[string]any {
	d := map[string]any{
		"resourceType": "StructureDefinition", "url": url, "version": version, "name": "X", "kind": "resource",
		"type": typ, "derivation": derivation, "baseDefinition": base,
		"differential": map[string]any{"element": []any{map[string]any{"id": typ, "path": typ}}},
	}
	if len(elements) > 0 {
		d["snapshot"] = map[string]any{"element": elements}
	}
	return d
}

// primitiveErrors son las rutas de los issues de validar resource contra sd, ordenadas.
func primitiveErrors(t testing.TB, v *Validator, sd *registry.StructureDefinition, resource string) []string {
	t.Helper()
	var data map[string]any
	if err := json.Unmarshal([]byte(resource), &data); err != nil {
		t.Fatal(err)
	}
	issues := v.ValidateData(data, sd).Issues
	out := make([]string, 0, len(issues))
	for _, is := range issues {
		out = append(out, is.Expression[0])
	}
	slices.Sort(out)
	return out
}

func patientVersion(version string, elements ...map[string]any) map[string]any {
	return definitionJSON(defBase+"two", version, "Patient", "constraint", patientURL,
		append([]map[string]any{elementJSON("Patient", "")}, elements...)...)
}

func TestDefinitionCacheTwoVersionsOfAProfile(t *testing.T) {
	reg := setupTestRegistry(t).Clone()
	loadDefinitions(t, reg, patientVersion("1", elementJSON("Patient.birthDate", "date")))
	loadDefinitions(t, reg, patientVersion("2", elementJSON("Patient.deceasedDateTime", "dateTime")))
	v := New(reg)
	const data = `{"resourceType":"Patient","birthDate":"2020-13-01","deceasedDateTime":"2020-13-01"}`
	for _, step := range []struct{ version, path string }{{"1", "Patient.birthDate"}, {"2", "Patient.deceasedDateTime"}, {"1", "Patient.birthDate"}} {
		got := primitiveErrors(t, v, reg.GetByCanonical(defBase+"two", step.version), data)
		if !slices.Equal(got, []string{step.path}) {
			t.Errorf("version %s: issues at %v, want %s", step.version, got, step.path)
		}
	}
}

func TestDefinitionCacheSnapshotGeneratedAfterFirstUse(t *testing.T) {
	reg := setupTestRegistry(t).Clone()
	loadDefinitions(t, reg, definitionJSON(defBase+"late", "1", "Patient", "constraint", patientURL))
	v, sd := New(reg), reg.GetByURL(defBase+"late")
	const data = `{"resourceType":"Patient","birthDate":"2020-13-01"}`
	primitiveErrors(t, v, sd, data)
	if err := reg.EnsureSnapshot(t.Context(), sd); err != nil {
		t.Fatal(err)
	}
	if got := primitiveErrors(t, v, sd, data); !slices.Equal(got, []string{"Patient.birthDate"}) {
		t.Errorf("issues at %v after the snapshot was generated, want Patient.birthDate", got)
	}
}

// El destino de una contentReference a otra definición depende de lo que el registro tenga cargado.
func TestDefinitionCacheExternalContentReference(t *testing.T) {
	reg := setupTestRegistry(t).Clone()
	part := elementJSON("Thing.part", "")
	part["contentReference"] = defBase + "Other#Other.item"
	loadDefinitions(t, reg, definitionJSON(defBase+"Thing", "1", "Thing", "specialization", "", elementJSON("Thing", ""), part))
	v, sd := New(reg), reg.GetByURL(defBase+"Thing")
	const data = `{"resourceType":"Thing","part":{"when":"2020-13-01"}}`
	other := func(version, code string) map[string]any {
		return definitionJSON(defBase+"Other", version, "Other", "specialization", "",
			elementJSON("Other", ""), elementJSON("Other.item", "BackboneElement"), elementJSON("Other.item.when", code))
	}
	steps := []struct {
		name string
		load map[string]any
		want []string
	}{
		{"not loaded", nil, []string{}},
		{"loaded later", other("1", "date"), []string{"Thing.part.when"}},
		{"preferred version changed", other("2", "string"), []string{}},
	}
	for _, step := range steps {
		if step.load != nil {
			loadDefinitions(t, reg, step.load)
		}
		if got := primitiveErrors(t, v, sd, data); !slices.Equal(got, step.want) {
			t.Errorf("%s: issues at %v, want %v", step.name, got, step.want)
		}
	}
}

// El snapshot de un tipo de dato se genera mientras otras goroutines pasan por él (-race).
func TestDefinitionCacheConcurrentSnapshotGeneration(t *testing.T) {
	base := setupTestRegistry(t)
	datatype := definitionJSON(defBase+"Dt", "1", "Dt", "specialization", "http://hl7.org/fhir/StructureDefinition/Element")
	datatype["kind"] = "complex-type"
	holder := definitionJSON(defBase+"Holder", "1", "Holder", "specialization", "", elementJSON("Holder", ""), elementJSON("Holder.dt", "Dt"))
	for range 20 {
		reg := base.Clone()
		loadDefinitions(t, reg, datatype, holder)
		v, sd := New(reg), reg.GetByURL(defBase+"Holder")
		start := make(chan struct{})
		var wg sync.WaitGroup
		// Quien genera no valida: nada más lo ordena respecto de los lectores.
		wg.Go(func() {
			<-start
			if err := reg.EnsureSnapshot(t.Context(), reg.GetByType("Dt")); err != nil {
				t.Error(err)
			}
		})
		for range 7 {
			wg.Go(func() {
				<-start
				for range 50 {
					primitiveErrors(t, v, sd, `{"resourceType":"Holder","dt":{"id":"a"}}`)
				}
			})
		}
		close(start)
		wg.Wait()
	}
}

// Un índice por definición del registro, sin crecer al repetir; la de quien llama no se guarda.
func TestDefinitionCacheRetention(t *testing.T) {
	reg := setupTestRegistry(t)
	v, sd := New(reg), reg.GetByURL(patientURL)
	const data = `{"resourceType":"Patient","name":[{"family":"a"}]}`
	primitiveErrors(t, v, sd, data)
	first, again := v.getOrBuildIndex(sd), v.getOrBuildIndex(sd)
	if first != again {
		t.Error("the index of a definition of the registry is built again")
	}
	kept := v.idxCache.Len()
	own := &registry.StructureDefinition{URL: sd.URL, Version: sd.Version, Type: sd.Type, Kind: sd.Kind, Snapshot: sd.Snapshot}
	for range 3 {
		primitiveErrors(t, v, sd, data)
		primitiveErrors(t, v, own, data)
	}
	if got := v.idxCache.Len(); got != kept {
		t.Errorf("%d indexes, want %d", got, kept)
	}
}
