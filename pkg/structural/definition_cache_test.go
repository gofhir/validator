package structural

import (
	"encoding/json"
	"slices"
	"strconv"
	"sync"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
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

// patientWithout copia el snapshot del Patient core sin path, como la versión version de url.
func patientWithout(t testing.TB, reg *registry.Registry, url, version, path string) map[string]any {
	t.Helper()
	raw, err := json.Marshal(reg.GetByURL(patientURL).Snapshot)
	if err != nil {
		t.Fatal(err)
	}
	var snapshot map[string]any
	if err := json.Unmarshal(raw, &snapshot); err != nil {
		t.Fatal(err)
	}
	snapshot["element"] = slices.DeleteFunc(snapshot["element"].([]any), func(e any) bool { return e.(map[string]any)["path"] == path })
	d := definitionJSON(url, version, "Patient", "constraint", patientURL)
	d["snapshot"] = snapshot
	return d
}

// unknownPaths son las rutas de los elementos desconocidos de result, ordenadas.
func unknownPaths(result *issue.Result) []string {
	out := []string{}
	for _, is := range result.Issues {
		if is.MessageID == string(issue.DiagStructureUnknownElement) {
			out = append(out, is.Expression[0])
		}
	}
	slices.Sort(out)
	return out
}

func validateJSON(t testing.TB, v *Validator, sd *registry.StructureDefinition, resource string) []string {
	t.Helper()
	var data map[string]any
	if err := json.Unmarshal([]byte(resource), &data); err != nil {
		t.Fatal(err)
	}
	return unknownPaths(v.ValidateData(data, sd))
}

func TestDefinitionCacheTwoVersionsOfAProfile(t *testing.T) {
	reg := setupTestRegistry(t).Clone()
	url := defBase + "two"
	loadDefinitions(t, reg, patientWithout(t, reg, url, "1", "Patient.gender"))
	loadDefinitions(t, reg, patientWithout(t, reg, url, "2", "Patient.birthDate"))
	v := New(reg)
	const data = `{"resourceType":"Patient","gender":"male","birthDate":"2020-13-01"}`
	for _, step := range []struct{ version, unknown string }{{"1", "Patient.gender"}, {"2", "Patient.birthDate"}, {"1", "Patient.gender"}} {
		got := validateJSON(t, v, reg.GetByCanonical(url, step.version), data)
		if !slices.Equal(got, []string{step.unknown}) {
			t.Errorf("version %s: unknown %v, want %s", step.version, got, step.unknown)
		}
	}
}

func TestDefinitionCacheSnapshotGeneratedAfterFirstUse(t *testing.T) {
	reg := setupTestRegistry(t).Clone()
	url := defBase + "late"
	loadDefinitions(t, reg, definitionJSON(url, "1", "Patient", "constraint", patientURL))
	v, sd := New(reg), reg.GetByURL(url)
	const data = `{"resourceType":"Patient","gender":"male"}`
	validateJSON(t, v, sd, data)
	if err := reg.EnsureSnapshot(t.Context(), sd); err != nil {
		t.Fatal(err)
	}
	if got := validateJSON(t, v, sd, data); len(got) != 0 {
		t.Errorf("unknown %v after the snapshot was generated, want none", got)
	}
}

// De un primitivo numérico definido por una guía, la definición cargada después, de número mayor, pasa a ser la
// del tipo.
func TestDefinitionCacheReplacedNumberFormat(t *testing.T) {
	integer := func(version, regex string) map[string]any {
		value := elementJSON("integer.value", "http://hl7.org/fhirpath/System.Integer")
		value["type"].([]any)[0].(map[string]any)["extension"] = []any{map[string]any{
			"url": "http://hl7.org/fhir/StructureDefinition/regex", "valueString": regex,
		}}
		d := definitionJSON(defBase+"integer", version, "integer", "specialization", "", elementJSON("integer", ""), value)
		d["kind"] = "primitive-type"
		return d
	}
	thing := definitionJSON(defBase+"Thing", "1", "Thing", "specialization", "", elementJSON("Thing", ""), elementJSON("Thing.n", "integer"))
	reg := registry.New()
	loadDefinitions(t, reg, thing, integer("1", `[0-9]+`))
	v, sd := New(reg), reg.GetByURL(defBase+"Thing")
	normalized := func() any {
		data := map[string]any{"resourceType": "Thing", "n": "1.5"}
		raw, err := json.Marshal(data)
		if err != nil {
			t.Fatal(err)
		}
		v.Normalize(data, raw, sd)
		return data["n"]
	}
	if got := normalized(); got != "1.5" {
		t.Fatalf("with the first regex the text stays as written, got %#v", got)
	}
	loadDefinitions(t, reg, integer("2", `[0-9]+(\.[0-9]+)?`))
	if got := normalized(); got != 1.5 {
		t.Errorf("Normalize must use the regex of the definition loaded now, got %#v", got)
	}
}

// La regex de un primitivo numérico leída antes de que su snapshot se genere no se recuerda como ausente.
func TestDefinitionCacheNumberFormatWithoutSnapshot(t *testing.T) {
	value := elementJSON("num.value", "http://hl7.org/fhirpath/System.Integer")
	value["type"].([]any)[0].(map[string]any)["extension"] = []any{map[string]any{
		"url": "http://hl7.org/fhir/StructureDefinition/regex", "valueString": `[0-9]+`,
	}}
	num := definitionJSON(defBase+"num", "1", "num", "specialization", "", elementJSON("num", ""), value)
	integer := definitionJSON(defBase+"integer", "1", "integer", "specialization", defBase+"num")
	num["kind"], integer["kind"] = registry.KindPrimitiveType, registry.KindPrimitiveType
	thing := definitionJSON(defBase+"Thing", "1", "Thing", "specialization", "", elementJSON("Thing", ""), elementJSON("Thing.n", "integer"))
	reg := registry.New()
	// El generador de snapshots lee de ElementDefinition cuáles de sus elementos son de elección
	edURL := "http://hl7.org/fhir/StructureDefinition/ElementDefinition"
	loadDefinitions(t, reg, thing, num, integer, definitionJSON(edURL, "1", "ElementDefinition", "specialization", "", elementJSON("ElementDefinition", "")))
	v := New(reg)
	if re := v.formatOf("integer"); re != nil {
		t.Fatalf("with no snapshot there is no regex, got %v", re)
	}
	if err := reg.EnsureSnapshot(t.Context(), reg.GetByType("integer")); err != nil {
		t.Fatal(err)
	}
	if re := v.formatOf("integer"); re == nil || re.MatchString("1.5") || !re.MatchString("15") {
		t.Errorf("once generated, the regex is the base's, got %v", re)
	}
}

// thingDefinitions son un recurso Thing cuyo part apunta, por contentReference, a un elemento de Other.
func thingDefinitions() (other, thing map[string]any) {
	other = definitionJSON(defBase+"Other", "1", "Other", "specialization", "",
		elementJSON("Other", ""), elementJSON("Other.item", "BackboneElement"), elementJSON("Other.item.name", "string"))
	part := elementJSON("Thing.part", "")
	part["contentReference"] = defBase + "Other#Other.item"
	thing = definitionJSON(defBase+"Thing", "1", "Thing", "specialization", "", elementJSON("Thing", ""), part)
	return other, thing
}

func TestDefinitionCacheTypeFollowsExternalContentReference(t *testing.T) {
	reg := setupTestRegistry(t).Clone()
	other, thing := thingDefinitions()
	profile := definitionJSON(defBase+"unfolded", "1", "Thing", "constraint", defBase+"Thing",
		elementJSON("Thing", ""), elementJSON("Thing.part", "BackboneElement"),
		elementJSON("Thing.part.name", "string"), elementJSON("Thing.part.ghost", "string"))
	loadDefinitions(t, reg, other, thing, profile)
	got := validateJSON(t, New(reg), reg.GetByURL(defBase+"unfolded"), `{"resourceType":"Thing","part":{"name":"a","ghost":"b"}}`)
	if want := []string{"Thing.part.ghost"}; !slices.Equal(got, want) {
		t.Errorf("unknown %v, want %v", got, want)
	}
}

// La misma referencia sin desplegar: el contenido es el del elemento de la otra definición.
func TestDefinitionCacheFoldedExternalContentReference(t *testing.T) {
	reg := setupTestRegistry(t).Clone()
	other, thing := thingDefinitions()
	loadDefinitions(t, reg, other, thing)
	got := validateJSON(t, New(reg), reg.GetByURL(defBase+"Thing"), `{"resourceType":"Thing","part":{"name":"a","ghost":"b"}}`)
	if want := []string{"Thing.part.ghost"}; !slices.Equal(got, want) {
		t.Errorf("unknown %v, want %v", got, want)
	}
}

// Sin desplegar, la referencia se sigue hasta el contenido: por varias definiciones, hasta un tipo de dato, y a la
// definición que nombra su canonical aunque la propia tenga un elemento con ese id. De un ciclo no se dice nada.
func TestDefinitionCacheFoldedContentReferenceTargets(t *testing.T) {
	ref := func(path, target string) map[string]any {
		e := elementJSON(path, "")
		e["contentReference"] = target
		return e
	}
	other := definitionJSON(defBase+"Other", "1", "Other", "specialization", "",
		elementJSON("Other", ""), elementJSON("Other.item", "BackboneElement"), elementJSON("Other.item.name", "string"),
		elementJSON("Other.human", "HumanName"), ref("Other.hop", defBase+"Third#Third.item"), ref("Other.back", defBase+"Thing#Thing.cycle"),
		elementJSON("Other.same", "BackboneElement"), elementJSON("Other.same.theirs", "string"))
	third := definitionJSON(defBase+"Third", "1", "Third", "specialization", "",
		elementJSON("Third", ""), elementJSON("Third.item", "BackboneElement"), elementJSON("Third.item.name", "string"))
	thing := definitionJSON(defBase+"Thing", "1", "Thing", "specialization", "", elementJSON("Thing", ""),
		ref("Thing.hop", defBase+"Other#Other.hop"), ref("Thing.human", defBase+"Other#Other.human"),
		ref("Thing.cycle", defBase+"Other#Other.back"), ref("Thing.same", defBase+"Other#Other.same"),
		ref("Thing.both", defBase+"Other#Other.same"), elementJSON("Thing.both.mine", "string"),
		elementJSON("Other.same", "BackboneElement"), elementJSON("Other.same.ours", "string"))
	reg := setupTestRegistry(t).Clone()
	loadDefinitions(t, reg, other, third, thing)
	v := New(reg)
	for data, want := range map[string][]string{
		`"hop":{"name":"a","ghost":"b"}`:     {"Thing.hop.ghost"},
		`"human":{"family":"a","ghost":"b"}`: {"Thing.human.ghost"},
		`"same":{"theirs":"a","ours":"b"}`:   {"Thing.same.ours"},
		`"cycle":{"name":"a"}`:               {},
		`"both":{"mine":"a","theirs":"b"}`:   {"Thing.both.theirs"}, // its own children come first
	} {
		if got := validateJSON(t, v, reg.GetByURL(defBase+"Thing"), `{"resourceType":"Thing",`+data+`}`); !slices.Equal(got, want) {
			t.Errorf("%s: unknown %v, want %v", data, got, want)
		}
	}
}

// Una cadena de MaxContentReferenceHops referencias se sigue entera; una más larga no se puede determinar.
func TestDefinitionCacheContentReferenceHops(t *testing.T) {
	for extra, want := range map[int][]string{0: {"Chain.e0.ghost"}, 1: {}} {
		hops := registry.MaxContentReferenceHops + extra
		elements := []map[string]any{elementJSON("Chain", "")}
		for i := range hops {
			e := elementJSON("Chain.e"+strconv.Itoa(i), "")
			e["contentReference"] = "#Chain.e" + strconv.Itoa(i+1)
			elements = append(elements, e)
		}
		last := "Chain.e" + strconv.Itoa(hops)
		elements = append(elements, elementJSON(last, "BackboneElement"), elementJSON(last+".name", "string"))
		profile := definitionJSON(defBase+"chain-profile", "1", "Chain", "constraint", defBase+"Chain",
			elementJSON("Chain", ""), elementJSON("Chain.e0", "BackboneElement"), elementJSON("Chain.e0.name", "string"), elementJSON("Chain.e0.ghost", "string"))
		reg := registry.New()
		loadDefinitions(t, reg, definitionJSON(defBase+"Chain", "1", "Chain", "specialization", "", elements...), profile)
		got := validateJSON(t, New(reg), reg.GetByURL(defBase+"chain-profile"), `{"resourceType":"Chain","e0":{"name":"a","ghost":"b"}}`)
		if !slices.Equal(got, want) {
			t.Errorf("%d hops: unknown %v, want %v", hops, got, want)
		}
	}
}

// Un modelo lógico define sus elementos aunque su tipo se llame como un recurso.
func TestDefinitionCacheLogicalModelNamedAsAResource(t *testing.T) {
	raw, err := json.Marshal(definitionJSON(defBase+"Patient", "1", "Patient", "specialization", "",
		elementJSON("Patient", ""), elementJSON("Patient.chartNumber", "string")))
	if err != nil {
		t.Fatal(err)
	}
	var own registry.StructureDefinition
	if err := json.Unmarshal(raw, &own); err != nil {
		t.Fatal(err)
	}
	own.Kind = registry.KindLogical
	if got := validateJSON(t, New(setupTestRegistry(t)), &own, `{"chartNumber":"1"}`); len(got) != 0 {
		t.Errorf("unknown %v, want none", got)
	}
}

func TestDefinitionCacheTypeWithoutSnapshotAtFirstUse(t *testing.T) {
	reg := setupTestRegistry(t).Clone()
	// Late no publica snapshot; el que se genera es el de su base, que define el mismo tipo
	late := definitionJSON(defBase+"Late", "1", "Late", "specialization", defBase+"LateBase")
	base := definitionJSON(defBase+"LateBase", "1", "Late", "specialization", "", elementJSON("Late", ""), elementJSON("Late.code", "string"))
	profile := definitionJSON(defBase+"late-profile", "1", "Late", "constraint", defBase+"Late",
		elementJSON("Late", ""), elementJSON("Late.code", "string"), elementJSON("Late.ghost", "string"))
	loadDefinitions(t, reg, late, base, profile)
	v, sd := New(reg), reg.GetByURL(defBase+"late-profile")
	const data = `{"resourceType":"Late","code":"a","ghost":"b"}`
	if got := validateJSON(t, v, sd, data); len(got) != 0 {
		t.Errorf("unknown %v with no snapshot of the type, want none", got)
	}
	if err := reg.EnsureSnapshot(t.Context(), reg.GetByType("Late")); err != nil {
		t.Fatal(err)
	}
	if got, want := validateJSON(t, v, sd, data), []string{"Late.ghost"}; !slices.Equal(got, want) {
		t.Errorf("unknown %v once the type has a snapshot, want %v", got, want)
	}
}

// Ocho goroutines alternan definiciones mientras se generan snapshots, también el de un tipo de dato por el que pasan.
func TestDefinitionCacheConcurrentVersions(t *testing.T) {
	reg := setupTestRegistry(t).Clone()
	url := defBase + "two"
	datatype := definitionJSON(defBase+"Dt", "1", "Dt", "specialization", "http://hl7.org/fhir/StructureDefinition/Element")
	datatype["kind"] = "complex-type"
	thing := definitionJSON(defBase+"Holder", "1", "Holder", "specialization", "", elementJSON("Holder", ""), elementJSON("Holder.dt", "Dt"))
	loadDefinitions(t, reg, patientWithout(t, reg, url, "1", "Patient.gender"), datatype, thing)
	loadDefinitions(t, reg, patientWithout(t, reg, url, "2", "Patient.birthDate"))
	loadDefinitions(t, reg, definitionJSON(url, "3", "Patient", "constraint", patientURL))
	v := New(reg)
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			version := strconv.Itoa(i%3 + 1)
			sd := reg.GetByCanonical(url, version)
			holder := reg.GetByURL(defBase + "Holder")
			for range 20 {
				if err := reg.EnsureSnapshot(t.Context(), sd); err != nil {
					t.Error(err)
				}
				if i%2 == 0 {
					if err := reg.EnsureSnapshot(t.Context(), reg.GetByType("Dt")); err != nil {
						t.Error(err)
					}
				}
				got := validateJSON(t, v, sd, `{"resourceType":"Patient","gender":"male","birthDate":"2020-01-01"}`)
				want := map[string][]string{"1": {"Patient.gender"}, "2": {"Patient.birthDate"}, "3": {}}[version]
				if !slices.Equal(got, want) {
					t.Errorf("version %s: unknown %v, want %v", version, got, want)
				}
				validateJSON(t, v, holder, `{"resourceType":"Holder","dt":{"id":"a"}}`)
			}
		})
	}
	wg.Wait()
}

// Un índice por definición del registro, sin crecer al repetir; la de quien llama no se guarda.
func TestDefinitionCacheRetention(t *testing.T) {
	reg := setupTestRegistry(t)
	v, sd := New(reg), reg.GetByURL(patientURL)
	const data = `{"resourceType":"Patient","name":[{"family":"a"}]}`
	validateJSON(t, v, sd, data)
	first, again := v.getOrBuildIndex(sd), v.getOrBuildIndex(sd)
	if first != again {
		t.Error("the index of a definition of the registry is built again")
	}
	kept := v.idxCache.Len()
	own := &registry.StructureDefinition{URL: sd.URL, Version: sd.Version, Type: sd.Type, Kind: sd.Kind, Snapshot: sd.Snapshot}
	for range 3 {
		validateJSON(t, v, sd, data)
		validateJSON(t, v, own, data)
	}
	if got := v.idxCache.Len(); got != kept {
		t.Errorf("%d indexes, want %d", got, kept)
	}
}
