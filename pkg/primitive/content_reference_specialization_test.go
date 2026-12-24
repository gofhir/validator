package primitive

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/loader"
	"github.com/gofhir/validator/v2/pkg/registry"
)

// Las definiciones de contentReference que no usan los recursos del núcleo: cref-chain, un modelo lógico
// (derivation=specialization), porque una especialización puede definir elementos nuevos; un perfil (constraint) no
// (profiling.html#2.11.0.2: «profiles cannot add new elements»). No hay tipo de recurso propio que una instancia
// declare (en R4 los recursos los define solo la especificación), así que estos casos llaman a la fase de
// primitivos con la definición, sin pasar por la resolución del resourceType.
const crefDir = "../validator/testdata/content-reference"

var (
	crefOnce sync.Once
	crefReg  *registry.Registry
	errCref  error
)

// crefRegistry es un clon del registro de R4 que comparten los demás tests del paquete (loadSharedRegistry: cargar el núcleo
// cuesta cerca de 12 s, 35 con el detector de carreras en CI), con cref-chain y cref-model. Es un clon, con su versión puesta
// (SetFHIRVersion, que el compartido no tiene): lo que se le suma no llega a los otros tests.
func crefRegistry(t *testing.T) *registry.Registry {
	t.Helper()
	crefOnce.Do(func() {
		shared, err := loadSharedRegistry()
		if err != nil {
			errCref = err
			return
		}
		l := loader.NewLoader(crefDir)
		var defs [][]byte
		for _, name := range []string{"cref-chain", "cref-model"} {
			b, err := os.ReadFile(filepath.Join(crefDir, "StructureDefinition-"+name+".json"))
			if err != nil {
				errCref = err
				return
			}
			defs = append(defs, b)
		}
		p, err := l.LoadFromResources(defs)
		if err != nil {
			errCref = err
			return
		}
		reg := shared.Clone()
		reg.SetFHIRVersion("4.0.1")
		if errCref = reg.LoadFromPackages([]*loader.Package{p}); errCref == nil {
			crefReg = reg
		}
	})
	if errCref != nil {
		t.Fatal(errCref)
	}
	if crefReg == nil {
		t.Fatal("the cref registry is not loaded")
	}
	return crefReg
}

// TestContentReferenceSpecialization: los hijos de un elemento con contentReference son los del elemento al que
// apunta (elementdefinition.html#ElementDefinition.contentReference), y sus primitivos se revisan con el tipo JSON
// (json.html#primitive) y el formato (datatypes.html) del tipo de ese destino, en el path de la instancia.
func TestContentReferenceSpecialization(t *testing.T) {
	const chain = "http://example.org/fhir/StructureDefinition/cref-chain"
	reg := crefRegistry(t)
	sd := reg.GetByURL(chain)
	if sd == nil {
		t.Fatalf("%s not loaded", chain)
	}
	v := New(reg)
	const (
		wrong  = string(issue.DiagTypeWrongJSONType)
		format = string(issue.DiagTypeInvalidFormat)
	)
	tests := []struct {
		name string
		json string
		want []string
	}{
		// (a) url#id a otra definición, a un elemento de tipo Quantity: sus hijos son los del datatype.
		{"datatype target, wrong value", `{"viaModel":[{"value":"1.5","unit":3}]}`,
			[]string{wrong + " CrefChain.viaModel[0].unit", wrong + " CrefChain.viaModel[0].value"}},
		{"datatype target, bad format", `{"viaModel":[{"system":"has space"}]}`,
			[]string{format + " CrefChain.viaModel[0].system"}},
		{"datatype target, valid", `{"viaModel":[{"value":1.5,"unit":"mg","system":"http://unitsofmeasure.org"}]}`, nil},
		// (b) cadena: chainA -> chainB -> chainC, que tiene los hijos.
		{"chain, wrong boolean", `{"chainA":{"flag":"yes"}}`, []string{wrong + " CrefChain.chainA.flag"}},
		{"chain, bad dateTime", `{"chainA":{"when":"yesterday"}}`, []string{format + " CrefChain.chainA.when"}},
		{"chain, valid", `{"chainA":{"flag":true,"when":"2020-01-01"}}`, nil},
		// (b') cadena a través de otra definición: chainOut -> model#a -> b -> c.
		{"chain through another definition", `{"chainOut":{"flag":"yes"}}`, []string{wrong + " CrefChain.chainOut.flag"}},
		{"chain through another definition, valid", `{"chainOut":{"flag":true,"when":"2020-01-01T10:00:00Z"}}`, nil},
		// (c) el destino es un slice: sus hijos son los del slice.
		{"slice target", `{"viaSlice":[{"flag":"yes"}]}`, []string{wrong + " CrefChain.viaSlice[0].flag"}},
		{"slice target, valid", `{"viaSlice":[{"flag":false}]}`, nil},
		// Un ciclo de contentReferences (definición mal formada) termina sin visitar nada.
		{"cycle", `{"loopA":{"flag":"yes"}}`, nil},
		// (d) destino NO cargado, pero el snapshot desenrolla un hijo boolean bajo el elemento: mandan los
		// hijos del propio snapshot, como registry.ChildrenOf.
		{"unrolled child, target not loaded, wrong", `{"missingRef":{"flag":"yes"}}`, []string{wrong + " CrefChain.missingRef.flag"}},
		{"unrolled child, target not loaded, valid", `{"missingRef":{"flag":true}}`, nil},
		// (e) el destino carga, pero el elemento tiene un hijo desenrollado string: manda el hijo propio y no el
		// boolean del destino.
		{"unrolled child before the target", `{"ownFirst":{"flag":true}}`, []string{wrong + " CrefChain.ownFirst.flag"}},
		{"unrolled child before the target, valid", `{"ownFirst":{"flag":"yes"}}`, nil},
		// (f) lo mismo en un salto intermedio: midA -> midB, y midB tiene el hijo propio string antes de seguir a
		// chainC (el orden rige en cada salto, no solo en el primero).
		{"unrolled child at an intermediate hop", `{"midA":{"flag":true}}`, []string{wrong + " CrefChain.midA.flag"}},
		{"unrolled child at an intermediate hop, valid", `{"midA":{"flag":"yes"}}`, nil},
		// (g) k0 -> ... -> k8 son registry.MaxContentReferenceHops saltos; k8 no resuelve pero tiene el hijo propio
		// string: se mira antes de la cota, igual que registry.ChildrenOf.
		{"unrolled child at the node of the last hop", `{"k0":{"flag":true}}`, []string{wrong + " CrefChain.k0.flag"}},
		{"unrolled child at the node of the last hop, valid", `{"k0":{"flag":"yes"}}`, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var data map[string]any
			if err := json.Unmarshal([]byte(tt.json), &data); err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, is := range v.ValidateData(data, sd).Issues {
				if is.MessageID == wrong || is.MessageID == format {
					got = append(got, is.MessageID+" "+strings.Join(is.Expression, ","))
				}
			}
			slices.Sort(got)
			if !slices.Equal(got, tt.want) {
				t.Errorf("primitive issues = %q, want %q", got, tt.want)
			}
		})
	}
}
