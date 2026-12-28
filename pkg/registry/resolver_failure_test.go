package registry

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
)

// failingResolver entrega defs, por url; con failure, falla.
type failingResolver struct {
	defs    map[string]string
	failure error
}

func (r *failingResolver) ResolveProfile(_ context.Context, url, _ string) ([]byte, error) {
	if r.failure != nil {
		return nil, r.failure
	}
	if def, ok := r.defs[url]; ok {
		return []byte(def), nil
	}
	return nil, nil
}

// La definición que nombra una contentReference por url la entrega el resolvedor: mientras falla, el snapshot no se
// genera ni se guarda sin los hijos de esa definición.
func TestResolverFailureUnderAContentReference(t *testing.T) {
	const profile = `{"resourceType":"StructureDefinition","url":"http://example.org/base/AD","name":"AD","status":"active","kind":"logical","abstract":false,"type":"http://example.org/base/A","baseDefinition":"http://example.org/base/A","derivation":"constraint","differential":{"element":[
 {"id":"A","path":"A"},{"id":"A.item.value[x]","path":"A.item.value[x]","min":1}]}}`
	down := errors.New("store is down")
	resolver := &failingResolver{defs: map[string]string{"http://example.org/base/U": uModel}, failure: down}
	r := New()
	loadProfiles(t, r, string(coreResource(t, "4.0.1", elementDefinitionURL)), aModel, profile)
	r.SetResolver(resolver)
	sd := r.GetByURL("http://example.org/base/AD")

	if err := r.EnsureSnapshot(context.Background(), sd); !errors.Is(err, down) {
		t.Fatalf("while the resolver fails: err = %v, want its cause", err)
	}
	resolver.failure = nil
	if err := r.EnsureSnapshot(context.Background(), sd); err != nil {
		t.Fatal(err)
	}
	if notes := sd.SnapshotNotes(); len(notes) > 0 {
		t.Errorf("elements left out: %v", notes)
	}
	if !slices.ContainsFunc(sd.Snapshot.Element, func(e ElementDefinition) bool { return e.ID == "A.item.value[x]" && e.Min == 1 }) {
		t.Error("the rule under the contentReference is lost")
	}
}

// StructureDefinition.snapshot.element es 1..*: un snapshot sin elementos cuenta como ausente, venga la definición de un
// paquete, del resolvedor o de un registro clonado, y se genera del diferencial.
func TestSnapshotWithNoElementsIsGenerated(t *testing.T) {
	const (
		observation = "http://hl7.org/fhir/StructureDefinition/Observation"
		url         = "http://example.org/StructureDefinition/empty"
	)
	for _, version := range []string{"4.0.1", "4.3.0", "5.0.0"} {
		var def map[string]any
		if err := json.Unmarshal([]byte(testProfile(version, "empty", observation, "Observation.subject", map[string]any{"min": 1})), &def); err != nil {
			t.Fatal(err)
		}
		def["snapshot"] = map[string]any{"element": []any{}}
		data, err := json.Marshal(def)
		if err != nil {
			t.Fatal(err)
		}
		loaded := New()
		loadProfiles(t, loaded, string(coreResource(t, version, observation)), string(coreResource(t, version, elementDefinitionURL)), string(data))
		fetched := New()
		loadProfiles(t, fetched, string(coreResource(t, version, observation)), string(coreResource(t, version, elementDefinitionURL)))
		fetched.SetResolver(&failingResolver{defs: map[string]string{url: string(data)}})

		for name, r := range map[string]*Registry{"loaded": loaded, "fetched": fetched, "cloned": loaded.Clone()} {
			t.Run(version+"/"+name, func(t *testing.T) {
				sd := r.ResolveByCanonical(context.Background(), url, "")
				if sd == nil {
					t.Fatal("not found")
				}
				if sd.Snapshot != nil {
					t.Error("the empty snapshot is kept: other phases read the field")
				}
				if err := r.EnsureSnapshot(context.Background(), sd); err != nil {
					t.Fatal(err)
				}
				if !slices.ContainsFunc(sd.Snapshot.Element, func(e ElementDefinition) bool { return e.ID == "Observation.subject" && e.Min == 1 }) {
					t.Error("the differential is not applied")
				}
			})
		}
	}
}

const (
	failBase       = "http://hl7.org/fhir/StructureDefinition/Observation"
	failIdentifier = "http://hl7.org/fhir/StructureDefinition/Identifier"
	failType       = "http://example.org/StructureDefinition/remote-identifier"
	failURL        = "http://example.org/StructureDefinition/child"
)

// Lo que entrega el resolvedor y no es la definición pedida es una falla suya: no se guarda un snapshot sin las reglas
// del perfil de un tipo, y se vuelve a consultar.
func TestResolverReturnsSomethingElse(t *testing.T) {
	remote := `{"resourceType":"StructureDefinition","url":"` + failType + `","version":"1","name":"R","status":"active","fhirVersion":"4.0.1",` +
		`"kind":"complex-type","abstract":false,"type":"Identifier","baseDefinition":"` + failIdentifier + `","derivation":"constraint",` +
		`"differential":{"element":[{"id":"Identifier","path":"Identifier"},{"id":"Identifier.system","path":"Identifier.system","min":1}]}}`
	child := `{"resourceType":"StructureDefinition","url":"` + failURL + `","version":"1","name":"C","status":"active","fhirVersion":"4.0.1",` +
		`"kind":"resource","abstract":false,"type":"Observation","baseDefinition":"` + failBase + `","derivation":"constraint",` +
		`"differential":{"element":[{"id":"Observation","path":"Observation"},` +
		`{"id":"Observation.identifier","path":"Observation.identifier","min":0,"max":"*","type":[{"code":"Identifier","profile":["` + failType + `"]}]},` +
		`{"id":"Observation.identifier.value","path":"Observation.identifier.value","min":1}]}}`

	for _, c := range []struct{ name, data string }{
		{"truncated", remote[:len(remote)/2]},
		{"no url", strings.Replace(remote, `"url":"`+failType+`",`, "", 1)},
		{"another url", strings.Replace(remote, failType, failType+"-other", 1)},
		{"another resource", strings.Replace(remote, `"StructureDefinition"`, `"ValueSet"`, 1)},
	} {
		t.Run(c.name, func(t *testing.T) {
			resolver := &failingResolver{defs: map[string]string{failType: c.data}}
			r := withProfiles(t, "4.0.1", child)
			r.SetResolver(resolver)
			if sd, err := r.FetchByCanonical(context.Background(), failType, ""); sd != nil || err == nil {
				t.Errorf("FetchByCanonical = %v, %v; want an error", sd, err)
			}
			if sd := r.ResolveByCanonical(context.Background(), failType, ""); sd != nil {
				t.Error("ResolveByCanonical returned it")
			}
			sd := r.GetByURL(failURL)
			if err := r.EnsureSnapshot(context.Background(), sd); err == nil {
				t.Fatal("a snapshot was generated without the profile of the type")
			}
			resolver.defs[failType] = remote
			if err := r.EnsureSnapshot(context.Background(), sd); err != nil {
				t.Fatal(err)
			}
			if !requires(sd, "Observation.identifier.system") {
				t.Error("the rule of the type's profile is lost")
			}
		})
	}
}

// Un canonical vacío no nombra nada: una definición sin url tampoco lo es.
func TestResolverIsNotAnsweredForAnEmptyURL(t *testing.T) {
	r := New()
	r.SetResolver(&failingResolver{defs: map[string]string{"": `{"resourceType":"StructureDefinition","name":"X"}`}})
	if sd, err := r.FetchByCanonical(context.Background(), "", ""); sd != nil || err == nil {
		t.Errorf("FetchByCanonical = %v, %v; want an error", sd, err)
	}
}

// requires dice si el snapshot de sd exige el elemento id.
func requires(sd *StructureDefinition, id string) bool {
	return slices.ContainsFunc(sd.Snapshot.Element, func(e ElementDefinition) bool { return e.ID == id && e.Min == 1 })
}

// Una falla que puede dejar de ocurrir no se guarda: una base que falta, sin resolvedor, y una falla del resolvedor,
// aunque envuelva una permanente de otro registro.
func TestRecoverableFailuresAreNotKept(t *testing.T) {
	const absent = "http://example.org/StructureDefinition/absent"
	base := testProfile("4.0.1", "absent", failBase, "Observation.subject", map[string]any{"min": 1})
	child := testProfile("4.0.1", "child", "absent", "Observation.encounter", map[string]any{"min": 1})
	for _, c := range []struct {
		name  string
		first ProfileResolver
	}{
		{"no resolver", nil},
		{"another registry's permanent failure", &failingResolver{failure: permanentError{errors.New("no differential")}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := withProfiles(t, "4.0.1", child)
			if c.first != nil {
				r.SetResolver(c.first)
			}
			sd := r.GetByURL(failURL)
			if err := r.EnsureSnapshot(context.Background(), sd); err == nil {
				t.Fatal("generated without its base")
			}
			r.SetResolver(&failingResolver{defs: map[string]string{absent: base}})
			if err := r.EnsureSnapshot(context.Background(), sd); err != nil {
				t.Fatal(err)
			}
			if !requires(sd, "Observation.subject") || !requires(sd, "Observation.encounter") {
				t.Error("the rules of the base or its own are lost")
			}
		})
	}
}

// Una definición armada por el llamador con un snapshot sin elementos y sin diferencial no se puede usar.
func TestEnsureSnapshotOfAnEmptyOne(t *testing.T) {
	sd := &StructureDefinition{URL: failURL, Type: "Observation", BaseDefinition: failBase, Snapshot: &Snapshot{}}
	if err := New().EnsureSnapshot(context.Background(), sd); err == nil {
		t.Error("no error for a definition with no elements")
	}
	// Consultarlo no lo modifica: otras fases leen el campo sin su lock.
	if sd.storedSnapshot() != nil || sd.Snapshot == nil {
		t.Error("asking for the snapshot returns the empty one or changes the definition")
	}
}

// Leer un elemento de un tipo mientras se genera su snapshot (con -race).
func TestReadElementsWhileGenerating(t *testing.T) {
	const special = `{"resourceType":"StructureDefinition","url":"http://example.org/StructureDefinition/Special","version":"1","name":"Special",` +
		`"status":"active","fhirVersion":"4.0.1","kind":"complex-type","abstract":false,"type":"Special","baseDefinition":"` + failIdentifier + `",` +
		`"derivation":"specialization","snapshot":{"element":[]},"differential":{"element":[{"id":"Special","path":"Special"},` +
		`{"id":"Special.extra","path":"Special.extra","min":0,"max":"1","type":[{"code":"string"}]}]}}`
	r := withProfiles(t, "4.0.1", special)
	sd := r.GetByURL("http://example.org/StructureDefinition/Special")
	var wg sync.WaitGroup
	wg.Go(func() {
		if err := r.EnsureSnapshot(context.Background(), sd); err != nil {
			t.Error(err)
		}
	})
	wg.Go(func() {
		for range 20000 {
			r.GetElementDefinition("Special.extra")
		}
	})
	wg.Wait()
}

// Un registro clonado genera su propio snapshot, también cuando el de la definición original está vacío.
func TestCloneDoesNotShareAnEmptySnapshot(t *testing.T) {
	def := strings.Replace(testProfile("4.0.1", "child", failBase, "Observation.subject", map[string]any{"min": 1}),
		`"differential"`, `"snapshot":{"element":[]},"differential"`, 1)
	r := withProfiles(t, "4.0.1", def)
	clone := r.Clone()
	if r.GetByURL(failURL) == clone.GetByURL(failURL) {
		t.Error("the clone shares a definition whose snapshot is still to be generated")
	}
}

// Bases en ciclo que entrega el resolvedor, nombradas con versión o sin ella: cargarlas termina.
func TestBaseCycleFromTheResolver(t *testing.T) {
	const root = "http://example.org/StructureDefinition/"
	def := func(name, base string) string {
		return `{"resourceType":"StructureDefinition","url":"` + root + name + `","version":"1","name":"` + name + `","status":"active","fhirVersion":"4.0.1",` +
			`"kind":"resource","abstract":false,"type":"` + name + `","baseDefinition":"` + root + base + `","derivation":"specialization",` +
			`"snapshot":{"element":[{"id":"` + name + `","path":"` + name + `"}]}}`
	}
	for _, pin := range []string{"", "|1"} {
		t.Run("base"+pin, func(t *testing.T) {
			r := New()
			loadProfiles(t, r, def("P", "A"+pin))
			r.SetResolver(&failingResolver{defs: map[string]string{root + "A": def("A", "B"+pin), root + "B": def("B", "A"+pin)}})
			if err := r.FetchBaseChain(context.Background(), r.GetByURL(root+"P")); err != nil {
				t.Fatal(err)
			}
			if r.GetByURL(root+"A") == nil || r.GetByURL(root+"B") == nil {
				t.Error("the bases are not loaded")
			}
		})
	}
}
