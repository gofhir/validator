package registry

import (
	"context"
	"fmt"
	"testing"
	"time"
)

// Un perfil con snapshot propio que repite Patient.id y Patient.contact.id con solo el código System.String (sin
// structuredefinition-fhir-type), y un modelo lógico cuyo System.String no declara ninguno en su cadena.
const (
	rtcBare = `{"resourceType":"StructureDefinition","id":"rtc-bare","url":"http://example.org/rtc/Bare","name":"Bare","status":"active","kind":"resource","abstract":false,"type":"Patient","baseDefinition":"http://hl7.org/fhir/StructureDefinition/Patient","derivation":"constraint","snapshot":{"element":[
 {"id":"Patient","path":"Patient","base":{"path":"Patient","min":0,"max":"*"}},
 {"id":"Patient.id","path":"Patient.id","min":0,"max":"1","base":{"path":"Resource.id","min":0,"max":"1"},"type":[{"code":"http://hl7.org/fhirpath/System.String"}]},
 {"id":"Patient.contact","path":"Patient.contact","min":0,"max":"*","base":{"path":"Patient.contact","min":0,"max":"*"},"type":[{"code":"BackboneElement"}]},
 {"id":"Patient.contact.id","path":"Patient.contact.id","min":0,"max":"1","base":{"path":"Element.id","min":0,"max":"1"},"type":[{"code":"http://hl7.org/fhirpath/System.String"}]}]}}`
	rtcModel = `{"resourceType":"StructureDefinition","id":"rtc-model","url":"http://example.org/rtc/Model","name":"Model","status":"active","kind":"logical","abstract":false,"type":"http://example.org/rtc/Model","baseDefinition":"http://hl7.org/fhir/StructureDefinition/Element","derivation":"specialization","snapshot":{"element":[
 {"id":"http://example.org/rtc/Model","path":"http://example.org/rtc/Model","min":0,"max":"*","base":{"path":"Element","min":0,"max":"*"}},
 {"id":"http://example.org/rtc/Model.code","path":"http://example.org/rtc/Model.code","min":0,"max":"1","base":{"path":"http://example.org/rtc/Model.code","min":0,"max":"1"},"type":[{"code":"http://hl7.org/fhirpath/System.String"}]}]}}`
)

// El tipo FHIR de un valor de un elemento System.* que no declara structuredefinition-fhir-type es el que declara el
// mismo elemento de su baseDefinition (el mismo que decide la admisión de su sombra), y solo si nada lo declara, el de la
// coerción del código. Valores de los snapshots embebidos del núcleo: Resource.id es «id» (R4B y R5 lo declaran; la
// errata de R4 lo corrige de «string», resource.html: «id : id»), y Patient.contact.id es «string» en las tres.
func TestResolveTypeCodeInheritsTheFHIRType(t *testing.T) {
	const system = "http://hl7.org/fhirpath/System.String"
	for _, version := range []string{"4.0.1", "4.3.0", "5.0.0"} {
		t.Run(version, func(t *testing.T) {
			r := sharedVersion(t, version).Clone()
			loadProfiles(t, r, rtcBare, rtcModel)
			node := func(url, id string) *ElementNode {
				t.Helper()
				sd := r.GetByURL(url)
				if sd == nil {
					t.Fatalf("%s not loaded", url)
				}
				if err := r.EnsureSnapshot(context.Background(), sd); err != nil {
					t.Fatalf("EnsureSnapshot(%s): %v", url, err)
				}
				n := sd.Tree().ByID(id)
				if n == nil {
					t.Fatalf("%s has no %s", url, id)
				}
				return n
			}
			for _, tt := range []struct {
				name string
				node *ElementNode
				want string
			}{
				{"Patient.id of the bare profile", node("http://example.org/rtc/Bare", "Patient.id"), "id"},
				{"Patient.contact.id of the bare profile", node("http://example.org/rtc/Bare", "Patient.contact.id"), "string"},
				{"core Patient.id", node("http://hl7.org/fhir/StructureDefinition/Patient", "Patient.id"), "id"},
				{"a model that nothing declares", node("http://example.org/rtc/Model", "http://example.org/rtc/Model.code"), "string"},
			} {
				for _, code := range []string{"", system} {
					if got := r.ResolveTypeCode(tt.node, code); got != tt.want {
						t.Errorf("%s: ResolveTypeCode(%q) = %q, want %q", tt.name, code, got, tt.want)
					}
				}
			}
		})
	}
}

// profileRepeatingBareID es un perfil con snapshot propio que repite Patient.id con solo System.String, sobre base.
func profileRepeatingBareID(url, base string) string {
	return fmt.Sprintf(`{"resourceType":"StructureDefinition","id":"%[1]s","url":"http://example.org/chain/%[1]s","name":"N%[1]s","status":"active","kind":"resource","abstract":false,"type":"Patient","baseDefinition":%[2]q,"derivation":"constraint","snapshot":{"element":[
 {"id":"Patient","path":"Patient","base":{"path":"Patient","min":0,"max":"*"}},
 {"id":"Patient.id","path":"Patient.id","min":0,"max":"1","base":{"path":"Resource.id","min":0,"max":"1"},"type":[{"code":"http://hl7.org/fhirpath/System.String"}]}]}}`, url, base)
}

// Una cadena de baseDefinition de cualquier largo finito resuelve lo que declara el núcleo: ningún tope de saltos la
// corta y devuelve la coerción del código (Patient.id es «id» en el núcleo de las tres releases, resource.html: «id : id»;
// la errata de R4 lo corrige de «string»).
func TestResolveTypeCodeLongBaseChain(t *testing.T) {
	const n = 40
	for _, version := range []string{"4.0.1", "4.3.0", "5.0.0"} {
		t.Run(version, func(t *testing.T) {
			var sds []string
			base := "http://hl7.org/fhir/StructureDefinition/Patient"
			for i := 0; i < n; i++ {
				id := fmt.Sprintf("p%d", i)
				sds = append(sds, profileRepeatingBareID(id, base))
				base = "http://example.org/chain/" + id
			}
			r := withProfiles(t, version, sds...)
			sd := r.GetByURL(base)
			if sd == nil {
				t.Fatalf("%s not loaded", base)
			}
			if err := r.EnsureSnapshot(context.Background(), sd); err != nil {
				t.Fatalf("EnsureSnapshot: %v", err)
			}
			node := sd.Tree().ByID("Patient.id")
			if node == nil {
				t.Fatal("no Patient.id")
			}
			if got := r.ElementFHIRType(node); got != "id" {
				t.Errorf("ElementFHIRType = %q, want \"id\" (a chain of %d profiles)", got, n)
			}
			if got := r.ResolveTypeCode(node, ""); got != "id" {
				t.Errorf("ResolveTypeCode = %q, want \"id\" (a chain of %d profiles)", got, n)
			}
		})
	}
}

// Dos definiciones que son la baseDefinition una de la otra no cuelgan la búsqueda: termina y cae en la coerción.
func TestResolveTypeCodeBaseCycleTerminates(t *testing.T) {
	r := withProfiles(t, "4.3.0",
		profileRepeatingBareID("cycA", "http://example.org/chain/cycB"),
		profileRepeatingBareID("cycB", "http://example.org/chain/cycA"))
	sd := r.GetByURL("http://example.org/chain/cycA")
	if sd == nil {
		t.Fatal("cycA not loaded")
	}
	node := sd.Tree().ByID("Patient.id")
	if node == nil {
		t.Fatal("no Patient.id")
	}
	done := make(chan string, 1)
	go func() { done <- r.ResolveTypeCode(node, "") }()
	select {
	case got := <-done:
		if got != "string" {
			t.Errorf("ResolveTypeCode = %q, want the coercion \"string\" (nothing in the cycle declares a type)", got)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("ResolveTypeCode does not terminate on a baseDefinition cycle")
	}
}

// TypeChildrenOf con un código de tipo dado no mira el elemento: con node nil devuelve los hijos de la definición del
// tipo (datatypes.html#Quantity: value, comparator, unit, system, code).
func TestTypeChildrenOfNilNode(t *testing.T) {
	for _, version := range []string{"4.0.1", "4.3.0", "5.0.0"} {
		t.Run(version, func(t *testing.T) {
			r := sharedVersion(t, version)
			c := r.TypeChildrenOf(nil, "Quantity")
			if len(c.Nodes) == 0 {
				t.Fatal("TypeChildrenOf(nil, Quantity) has no children")
			}
			have := map[string]bool{}
			for _, n := range c.Nodes {
				have[n.Def.Path] = true
			}
			for _, name := range []string{"value", "unit", "system", "code"} {
				if !have["Quantity."+name] {
					t.Errorf("Quantity.%s missing from the children", name)
				}
			}
			if got := r.ResolveTypeCode(nil, "Quantity"); got != "Quantity" {
				t.Errorf("ResolveTypeCode(nil, Quantity) = %q", got)
			}
			if got := r.ResolveTypeCode(nil, ""); got != "" {
				t.Errorf("ResolveTypeCode(nil, \"\") = %q, want empty", got)
			}
		})
	}
}

// profileWithoutID es un perfil cuyo snapshot no trae Patient.id, sobre base: la búsqueda de un elemento por la cadena de
// baseDefinition lo atraviesa.
func profileWithoutID(id, base string) string {
	return fmt.Sprintf(`{"resourceType":"StructureDefinition","id":"%[1]s","url":"http://example.org/chain/%[1]s","name":"N%[1]s","status":"active","kind":"resource","abstract":false,"type":"Patient","baseDefinition":%[2]q,"derivation":"constraint","snapshot":{"element":[
 {"id":"Patient","path":"Patient","base":{"path":"Patient","min":0,"max":"*"}}]}}`, id, base)
}

// Un elemento que 40 definiciones intermedias no traen se busca hasta el núcleo, que lo declara; y si la cadena es un
// ciclo en que ninguna lo trae, la búsqueda termina (cae en la coerción).
func TestResolveTypeCodeBaseChainWithoutTheElement(t *testing.T) {
	const n = 40
	resolve := func(r *Registry, url string) string {
		t.Helper()
		sd := r.GetByURL(url)
		if sd == nil {
			t.Fatalf("%s not loaded", url)
		}
		node := sd.Tree().ByID("Patient.id")
		if node == nil {
			t.Fatal("no Patient.id")
		}
		done := make(chan string, 1)
		go func() { done <- r.ResolveTypeCode(node, "") }()
		select {
		case got := <-done:
			return got
		case <-time.After(10 * time.Second):
			t.Fatal("ResolveTypeCode does not terminate")
			return ""
		}
	}
	t.Run("long chain of definitions without it", func(t *testing.T) {
		sds := []string{}
		base := "http://hl7.org/fhir/StructureDefinition/Patient"
		for i := 0; i < n; i++ {
			id := fmt.Sprintf("w%d", i)
			sds = append(sds, profileWithoutID(id, base))
			base = "http://example.org/chain/" + id
		}
		sds = append(sds, profileRepeatingBareID("wtop", base))
		r := withProfiles(t, "4.3.0", sds...)
		if got := resolve(r, "http://example.org/chain/wtop"); got != "id" {
			t.Errorf("ResolveTypeCode = %q, want \"id\"", got)
		}
	})
	t.Run("cycle of definitions without it", func(t *testing.T) {
		r := withProfiles(t, "4.3.0",
			profileWithoutID("cx", "http://example.org/chain/cy"),
			profileWithoutID("cy", "http://example.org/chain/cx"),
			profileRepeatingBareID("ctop", "http://example.org/chain/cx"))
		if got := resolve(r, "http://example.org/chain/ctop"); got != "string" {
			t.Errorf("ResolveTypeCode = %q, want the coercion \"string\"", got)
		}
	})
}
