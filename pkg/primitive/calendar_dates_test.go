package primitive

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/loader"
	"github.com/gofhir/validator/v2/pkg/registry"
)

// Plan: docs/plans/2026-12-27-calendar-dates.md (§4 y §5), issue #255.

// calErrors cuenta los errores de formato de value como typeName.
func calErrors(t *testing.T, v *Validator, typeName, value string) int {
	t.Helper()
	result := issue.GetPooledResult()
	valid := v.ValidateSinglePrimitive(value, typeName, "x", result)
	n := 0
	for _, is := range result.Issues {
		if is.MessageID != string(issue.DiagTypeInvalidFormat) {
			t.Errorf("%s %q: unexpected issue %s", typeName, value, is.MessageID)
		}
		n++
	}
	if valid != (n == 0) {
		t.Errorf("%s %q: valid = %v with %d errors", typeName, value, valid, n)
	}
	return n
}

// calRegistry tiene tipos primitivos inventados, como los que puede definir una IG: la regla sale del código
// de sistema de su `<tipo>.value`, no del nombre ni de la regex.
func calRegistry(t *testing.T) *registry.Registry {
	t.Helper()
	reg := registry.New()
	complexType := strings.Replace(string(calDef("complexDay", "http://hl7.org/fhirpath/System.Date", "")), "primitive-type", "complex-type", 1)
	calLoad(t, reg, map[string]json.RawMessage{
		"complexDay":  json.RawMessage(complexType),
		"plainDay":    calDef("plainDay", "http://hl7.org/fhirpath/System.Date", ""),
		"plainMoment": calDef("plainMoment", "http://hl7.org/fhirpath/System.DateTime", ""),
		"textDay":     calDef("textDay", "http://example.org/Text", `[0-9]{4}-[0-9]{2}-[0-9]{2}`),
	})
	return reg
}

func calLoad(t *testing.T, reg *registry.Registry, resources map[string]json.RawMessage) {
	t.Helper()
	pkg := &loader.Package{Name: "example.calendar", Version: "1.0.0", Resources: resources}
	if err := reg.LoadFromPackages([]*loader.Package{pkg}); err != nil {
		t.Fatal(err)
	}
}

// calDef es un tipo primitivo con snapshot, cuyo valor tiene el tipo code y, si no está vacía, la regex pattern.
func calDef(name, code, pattern string) json.RawMessage {
	var ext string
	if pattern != "" {
		ext = fmt.Sprintf(`,"extension":[{"url":"http://hl7.org/fhir/StructureDefinition/regex","valueString":%q}]`, pattern)
	}
	return json.RawMessage(fmt.Sprintf(`{"resourceType":"StructureDefinition","url":"http://example.org/StructureDefinition/%[1]s",
"name":"%[1]s","status":"active","kind":"primitive-type","abstract":false,"type":"%[1]s","derivation":"specialization",
"snapshot":{"element":[{"id":"%[1]s","path":"%[1]s"},{"id":"%[1]s.value","path":"%[1]s.value",
"type":[{"code":"%[2]s"%[3]s}]}]}}`, name, code, ext))
}

// Una definición cargada después de usar su nombre se tiene en cuenta: el tipo ausente no se recuerda.
func TestCalendarDatesTypeLoadedLater(t *testing.T) {
	reg := calRegistry(t)
	v := New(reg)
	if got := calErrors(t, v, "lateDay", "2021-02-30"); got != 0 {
		t.Fatalf("unknown type: %d errors, want 0", got)
	}
	calLoad(t, reg, map[string]json.RawMessage{"lateDay": calDef("lateDay", "http://hl7.org/fhirpath/System.Date", "")})
	if got := calErrors(t, v, "lateDay", "2021-02-30"); got != 1 {
		t.Errorf("after loading it: %d errors, want 1", got)
	}
	// Otra versión del mismo tipo, más nueva, reemplaza a la que ya se usó.
	newer := strings.Replace(string(calDef("lateDay", "http://hl7.org/fhirpath/System.String", "[a-z]+")), `"status"`, `"version":"2.0.0","status"`, 1)
	calLoad(t, reg, map[string]json.RawMessage{"lateDay": json.RawMessage(newer)})
	for value, want := range map[string]int{"abc": 0, "2021-02-28": 1} {
		if got := calErrors(t, v, "lateDay", value); got != want {
			t.Errorf("after replacing it, %q: %d errors, want %d", value, got, want)
		}
	}
}

// Un tipo que solo trae diferencial no se comprueba hasta que su snapshot se genera; validar no lo genera, puede
// coincidir con quien lo hace (con -race) y después cumple la regex y el tipo de sistema que hereda de date.
func TestCalendarDatesGeneratedSnapshot(t *testing.T) {
	reg := setupTestRegistry(t).Clone()
	calLoad(t, reg, map[string]json.RawMessage{"calDay": json.RawMessage(`{"resourceType":"StructureDefinition",
"url":"http://example.org/StructureDefinition/calDay","name":"calDay","status":"active","kind":"primitive-type","abstract":false,
"type":"calDay","derivation":"specialization","baseDefinition":"http://hl7.org/fhir/StructureDefinition/date",
"differential":{"element":[{"id":"calDay","path":"calDay","short":"x"}]}}`)})
	sd := reg.GetByType("calDay")
	if sd == nil || sd.Snapshot != nil {
		t.Fatal("calDay should be loaded with no snapshot yet")
	}
	v := New(reg)
	if FormatRegex(reg, "calDay") != nil || sd.Snapshot != nil {
		t.Fatal("FormatRegex should neither generate the snapshot nor find a regex without it")
	}
	if got := calErrors(t, v, "calDay", "2021-02-30"); got != 0 || sd.Snapshot != nil {
		t.Fatalf("before generating it: %d errors, snapshot %v; want 0 and none", got, sd.Snapshot != nil)
	}
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			calErrors(t, v, "calDay", "2021-02-30")
			FormatRegex(reg, "calDay")
		})
		wg.Go(func() {
			if err := reg.EnsureSnapshot(context.Background(), sd); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	for value, want := range map[string]int{"2021-02-28": 0, "2021-02": 0, "2021-02-30": 1, "2021-13": 1} {
		if got := calErrors(t, v, "calDay", value); got != want {
			t.Errorf("%q: %d errors, want %d", value, got, want)
		}
	}
}

// calResolver cuenta las definiciones que se le piden y no tiene ninguna.
type calResolver struct{ calls atomic.Int32 }

func (r *calResolver) ResolveProfile(context.Context, string, string) ([]byte, error) {
	r.calls.Add(1)
	return nil, nil
}

// Un tipo cuya base no está cargada: ni validar ni FormatRegex la piden al resolver, y al cargarla se cumple.
func TestCalendarDatesMissingBase(t *testing.T) {
	reg := setupTestRegistry(t).Clone()
	resolver := &calResolver{}
	reg.SetResolver(resolver)
	calLoad(t, reg, map[string]json.RawMessage{"orphanDay": json.RawMessage(`{"resourceType":"StructureDefinition",
"url":"http://example.org/StructureDefinition/orphanDay","name":"orphanDay","status":"active","kind":"primitive-type",
"abstract":false,"type":"orphanDay","derivation":"specialization","baseDefinition":"http://example.org/StructureDefinition/lateBase",
"differential":{"element":[{"id":"orphanDay","path":"orphanDay","short":"x"}]}}`)})
	v := New(reg)
	if got := calErrors(t, v, "orphanDay", "2021-02-30"); got != 0 || FormatRegex(reg, "orphanDay") != nil {
		t.Errorf("with no base: %d errors, want 0 and no regex", got)
	}
	if n := resolver.calls.Load(); n != 0 {
		t.Errorf("%d resolver calls, want 0", n)
	}
	calLoad(t, reg, map[string]json.RawMessage{"lateBase": calDef("lateBase", "http://hl7.org/fhirpath/System.Date", "")})
	if err := reg.EnsureSnapshot(context.Background(), reg.GetByType("orphanDay")); err != nil {
		t.Fatal(err)
	}
	if got := calErrors(t, v, "orphanDay", "2021-02-30"); got != 1 {
		t.Errorf("with its base: %d errors, want 1", got)
	}
}

// Una definición sin id en sus elementos (incumple sdf-14) se lee igual, por path; una con el snapshot vacío no
// pide nada.
func TestCalendarDatesDefinitionWithoutIDs(t *testing.T) {
	reg := registry.New()
	bare := regexp.MustCompile(`"id":"[^"]*",`).ReplaceAll(calDef("bareDay", "http://hl7.org/fhirpath/System.Date", "[0-9-]+"), nil)
	calLoad(t, reg, map[string]json.RawMessage{
		"bareDay": bare,
		"emptyDay": json.RawMessage(`{"resourceType":"StructureDefinition","url":"http://example.org/StructureDefinition/emptyDay",
"name":"emptyDay","status":"active","kind":"primitive-type","abstract":false,"type":"emptyDay","snapshot":{"element":[]}}`),
	})
	v := New(reg)
	for value, want := range map[string]int{"2021-02-28": 0, "2021-02-30": 1, "abc": 1} {
		if got := calErrors(t, v, "bareDay", value); got != want {
			t.Errorf("bareDay %q: %d errors, want %d", value, got, want)
		}
	}
	if got := calErrors(t, v, "emptyDay", "2021-02-30"); got != 0 {
		t.Errorf("emptyDay: %d errors, want 0", got)
	}
}

// ValidateSinglePrimitive dice false también cuando el texto que falla es el de un número.
func TestSinglePrimitiveInvalidNumber(t *testing.T) {
	v := New(setupTestRegistry(t))
	for value, want := range map[float64]bool{0: false, 1: true} {
		result := issue.NewResult()
		if got := v.ValidateSinglePrimitive(value, "positiveInt", "x", result); got != want || (len(result.Issues) == 0) != want {
			t.Errorf("%v: valid = %v with %d issues, want %v", value, got, len(result.Issues), want)
		}
	}
}

// T6: un tipo con System.Date o System.DateTime y sin regex cumple el calendario; uno con regex y otro código
// queda como está; un texto corto o mal formado no provoca pánico. Las goroutines cubren la caché con -race.
func TestCalendarDatesInventedTypes(t *testing.T) {
	v := New(calRegistry(t))
	cases := []struct {
		typeName, value string
		want            int
	}{
		{"plainDay", "2021-02-30", 1},
		{"plainDay", "2021-02-28", 0},
		{"plainDay", "2021-02", 0},
		{"plainDay", "2021", 0},
		{"plainMoment", "2021-02-30T10:00:00Z", 1},
		{"plainMoment", "2021-02-28T10:00:00", 1},
		{"plainMoment", "2021-02-28Z", 1},
		{"plainMoment", "2021-02-28T10:00:00+02:00", 0},
		{"plainMoment", "2021-02-28T10:00:00Z", 0},
		{"plainMoment", "2021-02-28", 0},
		{"plainMoment", "2021-02", 0},
		{"complexDay", "2021-02-30", 0}, // no es un tipo primitivo
		{"textDay", "2021-02-30", 0},
		{"textDay", "abc", 1},
	}
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, c := range cases {
				if got := calErrors(t, v, c.typeName, c.value); got != c.want {
					t.Errorf("%s %q: %d errors, want %d", c.typeName, c.value, got, c.want)
				}
			}
		}()
	}
	wg.Wait()
	// Sin expectativa sobre el resultado más allá de un error como máximo.
	for _, typeName := range []string{"plainDay", "plainMoment", "textDay"} {
		for _, value := range []string{"", "T", "Z", "+", "-", "2", "2021-", "2021-02-3", "T10:00:00Z", "abcdefghij", "abcdefghijT", "2021-02-28T", "+02:00"} {
			if got := calErrors(t, v, typeName, value); got > 1 {
				t.Errorf("%s %q: %d errors", typeName, value, got)
			}
		}
	}
}
