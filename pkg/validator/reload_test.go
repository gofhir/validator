package validator

import (
	"context"
	"fmt"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"weak"

	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/loader"
	"github.com/gofhir/validator/v2/pkg/registry"
	"github.com/gofhir/validator/v2/pkg/terminology"
)

// Recargar definiciones es crear otro Validator y reemplazar el que está en uso (#255). Las generaciones de estos
// tests tienen un perfil con la misma URL y versión, que exige un elemento distinto (ElementDefinition.min), y un
// CodeSystem, también con la misma URL y versión, cuyo único código es el nombre de ese elemento.
const (
	rlURL    = "http://example.org/StructureDefinition/reloaded"
	rlSystem = "http://example.org/CodeSystem/reloaded"
)

func rlProfile(fhirVersion, required string) []byte {
	return fmt.Appendf(nil, `{"resourceType":"StructureDefinition","url":%q,"version":"1.0.0","name":"Reloaded",
		"status":"active","fhirVersion":%q,"kind":"resource","abstract":false,"type":"Patient","derivation":"constraint",
		"baseDefinition":"http://hl7.org/fhir/StructureDefinition/Patient","differential":{"element":[
		{"id":"Patient","path":"Patient"},{"id":"Patient.%[3]s","path":"Patient.%[3]s","min":1}]}}`,
		rlURL, fhirVersion, required)
}

func rlCodeSystem(code string) []byte {
	return fmt.Appendf(nil, `{"resourceType":"CodeSystem","url":%q,"version":"1.0.0","name":"Reloaded",
		"status":"active","content":"complete","concept":[{"code":%q}]}`, rlSystem, code)
}

func rlNew(t *testing.T, fhirVersion, required string) *Validator {
	t.Helper()
	v, err := New(WithVersion(fhirVersion), WithConformanceResources([][]byte{
		rlProfile(fhirVersion, required), rlCodeSystem(required),
	}))
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// rlLoad carga el perfil en el registro de un validador en uso.
func rlLoad(t *testing.T, v *Validator, required string) {
	t.Helper()
	pkg, err := loader.NewLoader("").LoadFromResources([][]byte{rlProfile(v.Version(), required)})
	if err != nil {
		t.Fatal(err)
	}
	if err := v.Registry().LoadFromPackages([]*loader.Package{pkg}); err != nil {
		t.Fatal(err)
	}
}

// rlCheck exige que el único error de un Patient sin elementos exigidos sea el que falta según required, declare el
// perfil con su versión o sin ella: se buscan por caminos distintos. De los códigos de las tres generaciones, solo vale
// el de required.
func rlCheck(t *testing.T, v *Validator, required string) {
	t.Helper()
	want := []string{"Minimum cardinality of 'Patient." + required + "' is 1, but found 0"}
	for _, canonical := range []string{rlURL + "|1.0.0", rlURL} {
		result, err := v.Validate(context.Background(),
			[]byte(`{"resourceType":"Patient","active":true,"meta":{"profile":["`+canonical+`"]}}`))
		if err != nil {
			t.Error(err)
			return
		}
		var got []string
		for _, i := range result.Issues {
			if i.Severity == issue.SeverityError || i.Severity == issue.SeverityFatal {
				got = append(got, i.Diagnostics)
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: errors %q, want %q", canonical, got, want)
		}
	}
	for _, code := range []string{"birthDate", "gender", "name"} {
		valid, found := v.TerminologyRegistry().ValidateCodeInCodeSystemContext(context.Background(), rlSystem, code)
		if !found || valid != (code == required) {
			t.Errorf("code %q: valid %t, code system found %t; want only %q valid", code, valid, found, required)
		}
	}
}

// Después de dos recargas y GC no quedan el validador, los registros, el perfil ni su snapshot de las generaciones
// anteriores, y cada una aplicó sus reglas.
func TestReloadKeepsNoEarlierValidator(t *testing.T) {
	type generation struct {
		validator   weak.Pointer[Validator]
		registry    weak.Pointer[registry.Registry]
		terminology weak.Pointer[terminology.Registry]
		profile     weak.Pointer[registry.StructureDefinition]
		snapshot    weak.Pointer[registry.Snapshot] // generado al validar
	}
	for _, fhirVersion := range []string{"4.0.1", "4.3.0", "5.0.0"} {
		t.Run(fhirVersion, func(t *testing.T) {
			requirements := []string{"birthDate", "gender", "name"}
			generations := make([]generation, 0, len(requirements))
			var current *Validator
			for _, required := range requirements {
				current = rlNew(t, fhirVersion, required)
				rlCheck(t, current, required)
				rlCheck(t, current, required) // con las cachés ya llenas
				profile := current.Registry().GetByURL(rlURL)
				if profile.Snapshot == nil {
					t.Fatal("no snapshot generated")
				}
				generations = append(generations, generation{
					weak.Make(current), weak.Make(current.Registry()), weak.Make(current.TerminologyRegistry()),
					weak.Make(profile), weak.Make(profile.Snapshot),
				})
			}
			// La segunda pasada libera lo que un sync.Pool conserva de la primera.
			runtime.GC()
			runtime.GC()
			for i, g := range generations {
				last := i == len(generations)-1
				if kept := g.validator.Value() != nil; kept != last {
					t.Errorf("generation %d: validator kept %t, want %t", i+1, kept, last)
				}
				if kept := g.registry.Value() != nil; kept != last {
					t.Errorf("generation %d: registry kept %t, want %t", i+1, kept, last)
				}
				if kept := g.terminology.Value() != nil; kept != last {
					t.Errorf("generation %d: terminology registry kept %t, want %t", i+1, kept, last)
				}
				if kept := g.profile.Value() != nil; kept != last {
					t.Errorf("generation %d: profile kept %t, want %t", i+1, kept, last)
				}
				if kept := g.snapshot.Value() != nil; kept != last {
					t.Errorf("generation %d: snapshot kept %t, want %t", i+1, kept, last)
				}
			}
			runtime.KeepAlive(current)
		})
	}
}

// Lo mismo, medido en memoria, con validadores que cargan todo como fuera de los tests, sin la base compartida.
func TestReloadDoesNotGrowTheHeap(t *testing.T) {
	if testing.Short() {
		t.Skip("loads the FHIR packages three times; run without -short")
	}
	shared := embeddedBase
	embeddedBase = nil
	t.Cleanup(func() { embeddedBase = shared })

	var current *Validator
	var first uint64
	for i, required := range []string{"birthDate", "gender", "name"} {
		current = rlNew(t, "4.0.1", required)
		rlCheck(t, current, required)
		runtime.GC()
		runtime.GC()
		var stats runtime.MemStats
		runtime.ReadMemStats(&stats)
		if i == 0 {
			first = stats.HeapAlloc
		}
		// Un validador de R4 ocupa unos 100 MiB; la tolerancia cubre lo que asignan los demás tests y el runtime.
		if stats.HeapAlloc > first+2<<20 {
			t.Errorf("generation %d: heap %d bytes, %d in the first", i+1, stats.HeapAlloc, first)
		}
	}
	runtime.KeepAlive(current)
}

// Cargar en el registro de un validador en uso agrega definiciones: una con la misma URL y versión no reemplaza a la
// que había, como documenta Registry.
func TestReloadIntoTheSameRegistryDoesNotReplace(t *testing.T) {
	v := rlNew(t, "4.0.1", "birthDate")
	rlCheck(t, v, "birthDate")
	for _, required := range []string{"gender", "name"} {
		rlLoad(t, v, required)
		rlCheck(t, v, "birthDate")
	}
	profiles := v.Registry().GetProfilesByPackage(v.Registry().GetByURL(rlURL).PackageID)
	got := make([]string, 0, len(profiles)) // lo que exige cada una
	for _, sd := range profiles {
		got = append(got, sd.Differential.Element[1].Path)
	}
	slices.Sort(got) // GetProfilesByPackage no promete un orden
	if want := []string{"Patient.birthDate", "Patient.gender", "Patient.name"}; !slices.Equal(got, want) {
		t.Errorf("definitions of %q, want %q", got, want)
	}
}

// Con validaciones en curso se crea otro validador, se reemplaza el que está en uso y se carga en su registro: cada
// validación aplica las reglas del validador con que empezó. La carrera, si la hay, la detecta -race.
func TestReloadWhileValidating(t *testing.T) {
	type generation struct {
		validator *Validator
		required  string
	}
	var current atomic.Pointer[generation]
	current.Store(&generation{rlNew(t, "4.0.1", "birthDate"), "birthDate"})

	const goroutines = 4
	var stop atomic.Bool
	var done atomic.Int64
	var wg sync.WaitGroup
	defer func() { // también si falla una carga
		stop.Store(true)
		wg.Wait()
	}()
	for range goroutines {
		wg.Go(func() {
			for !stop.Load() {
				g := current.Load()
				rlCheck(t, g.validator, g.required)
				done.Add(1)
			}
		})
	}
	// Entre un cambio y el siguiente terminan validaciones empezadas después del cambio.
	progress := func() {
		for target := done.Load() + 3*goroutines; done.Load() < target; {
			time.Sleep(time.Millisecond)
		}
	}
	progress()
	for _, required := range []string{"gender", "name"} {
		next := &generation{rlNew(t, "4.0.1", required), required}
		current.Store(next)
		progress()
		rlLoad(t, next.validator, "active")
		progress()
	}
}
