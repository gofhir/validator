package typerules_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sync"
	"testing"

	"github.com/gofhir/validator/v2/pkg/extension"
	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/loader"
	"github.com/gofhir/validator/v2/pkg/primitive"
	"github.com/gofhir/validator/v2/pkg/registry"
	"github.com/gofhir/validator/v2/pkg/specs"
	"github.com/gofhir/validator/v2/pkg/terminology"
	"github.com/gofhir/validator/v2/pkg/typerules"
)

// Plan docs/plans/2026-12-09-identifier-system-absolute.md §9.2 y §11.3: dentro de un recorrido la regla se aplica una
// vez por valor (por la identidad del mapa), aunque el recorrido llegue al valor por varias capas; la instancia de cada
// recurso que contiene otro (una entry, un contenido) tiene su propio recorrido, con sus valores.

const isaDir = "../validator/testdata/identifier_system_absolute"

var versions = []string{"4.0.1", "4.3.0", "5.0.0"}

type env struct {
	reg  *registry.Registry
	defs registry.DefinitionSource
}

var (
	mu   sync.Mutex
	envs = map[string]*env{}
)

// envOf arma, una vez por versión, el registry de los paquetes core más los perfiles de revisión que usan los casos, y la
// fuente de las definiciones que una extensión declara para sí.
func envOf(t testing.TB, version string) *env {
	t.Helper()
	mu.Lock()
	defer mu.Unlock()
	if e := envs[version]; e != nil {
		return e
	}
	l := loader.NewLoader(t.TempDir())
	var pkgs []*loader.Package
	for _, data := range specs.GetPackages(version) {
		p, err := l.LoadFromTgzData(data)
		if err != nil {
			t.Fatal(err)
		}
		pkgs = append(pkgs, p)
	}
	var defs [][]byte
	for _, dir := range []string{version, "common"} {
		files, err := filepath.Glob(filepath.Join(isaDir, "ig", dir, "*.json"))
		if err != nil || len(files) == 0 {
			t.Fatalf("no profiles in %s: %v", dir, err)
		}
		slices.Sort(files)
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			defs = append(defs, b)
		}
	}
	// The definitions of the Attachment cases (docs/plans/2026-12-31-attachment-base64.md).
	profiles, err := os.ReadFile("../validator/testdata/attachment_base64/profiles.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defs = append(defs, bytes.Split(bytes.TrimSpace(profiles), []byte("\n"))...)
	p, err := l.LoadFromResources(defs)
	if err != nil {
		t.Fatal(err)
	}
	pkgs = append(pkgs, p)
	reg := registry.New()
	reg.SetFHIRVersion(version)
	if err := reg.LoadFromPackages(pkgs); err != nil {
		t.Fatal(err)
	}
	e := &env{reg: reg, defs: extension.New(reg, terminology.NewRegistry(), primitive.New(reg))}
	envs[version] = e
	return e
}

// countApplications valida body, un recurso, bajo su propia definición y cuenta cuántas veces el recorrido aplicó una
// regla a cada valor.
func countApplications(t *testing.T, version string, body map[string]any) map[uintptr]int {
	t.Helper()
	e := envOf(t, version)
	rt, _ := body["resourceType"].(string)
	sd := e.reg.GetByType(rt)
	if sd == nil {
		t.Fatalf("no definition for %q", rt)
	}
	counts := map[uintptr]int{}
	v := typerules.New(e.reg)
	v.SetDefinitions(e.defs)
	v.SetObserve(func(_ string, value map[string]any) {
		counts[reflect.ValueOf(value).Pointer()]++
	})
	v.ValidateDataContext(context.Background(), body, sd, issue.NewResult())
	return counts
}

func TestTypeRulesAppliedOncePerValue(t *testing.T) {
	cases := map[string]string{
		"entry": `{"resourceType":"Bundle","type":"collection","entry":[{"resource":{"resourceType":"Patient",` +
			`"identifier":[{"system":"local","value":"v","assigner":{"identifier":{"system":"also-local","value":"w"}}}]}}]}`,
		"contained": `{"resourceType":"Patient","contained":[{"resourceType":"Organization","id":"o",` +
			`"identifier":[{"system":"local","value":"v"}]}],"identifier":[{"system":"http://example.org/ids","value":"p"}]}`,
		// Dos capas (dos perfiles de Reference) alcanzan el mismo Reference.identifier.
		"reference-layers": mustRead(t, "reference-layers"),
		// An Attachment is one application, though two rules judge it.
		"attachment": `{"resourceType":"Patient","photo":[{"data":"QQ==","size":7,"hash":"QUJD"},{"data":"QQ=="}]}`,
		"attachment-layers": `{"resourceType":"Patient","extension":[{"url":"https://review.gofhir.test/StructureDefinition/attachment-layers",` +
			`"valueAttachment":{"data":"QQ==","size":7}}]}`,
		// Two layers (two profiles of RelatedArtifact) reach the same Attachment.
		"attachment-below-layers": `{"resourceType":"Patient","extension":[{"url":"https://review.gofhir.test/StructureDefinition/artifact-layers",` +
			`"valueRelatedArtifact":{"type":"documentation","document":{"data":"QQ==","size":7}}}]}`,
	}
	want := map[string]int{"attachment": 2, "attachment-layers": 1, "attachment-below-layers": 1, "entry": 2, "contained": 2, "reference-layers": 1}
	for _, version := range versions {
		for name, body := range cases {
			t.Run(version+"/"+name, func(t *testing.T) {
				counts := countApplications(t, version, decode(t, body))
				if len(counts) != want[name] {
					t.Errorf("rule applied to %d values, want %d", len(counts), want[name])
				}
				for _, n := range counts {
					if n != 1 {
						t.Errorf("rule applied %d times to one value, want once", n)
					}
				}
			})
		}
	}
}

func mustRead(t testing.TB, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(isaDir, "cases", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func decode(t testing.TB, s string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// Plan §8.3 (probes-r1 s-null, s-array, s-object, HL7 7.0.8, igual en R4, R4B y R5): un system que no es un string
// es de la comprobación de forma, y no recibe el error de esta regla; tampoco uno ausente, o con solo "_system". Un
// string local se informa en el Identifier, no en ".system". Aquí se llama al recorrido directamente, con el valor
// como lo entrega el validador, para probar la guarda propia de la regla.
func TestRuleJudgesOnlyAStringSystem(t *testing.T) {
	cases := []struct {
		name   string
		system string // el JSON del contenido del Identifier
		want   []string
	}{
		{"local-string", `"system":"local"`, []string{"Patient.identifier[0]"}},
		{"absolute-string", `"system":"https://review.gofhir.test/ids"`, nil},
		{"null", `"system":null`, nil},
		{"array", `"system":["local"]`, nil},
		{"object", `"system":{"a":"local"}`, nil},
		{"absent", `"value":"v"`, nil},
		{"only-_system", `"_system":{"extension":[]}`, nil},
	}
	for _, version := range versions {
		e := envOf(t, version)
		for _, c := range cases {
			t.Run(version+"/"+c.name, func(t *testing.T) {
				body := decode(t, `{"resourceType":"Patient","identifier":[{`+c.system+`}]}`)
				res := issue.NewResult()
				v := typerules.New(e.reg)
				v.ValidateDataContext(context.Background(), body, e.reg.GetByType("Patient"), res)
				var got []string
				for _, is := range res.Issues {
					if is.MessageID == string(issue.DiagTypeIdentifierSystemNotAbsolute) {
						got = append(got, is.Expression...)
					}
				}
				if !slices.Equal(got, c.want) {
					t.Errorf("rule reported at %q, want %q", got, c.want)
				}
			})
		}
	}
}

// Un valor único escrito donde va un arreglo es el único ítem del arreglo, en el valor mismo y debajo de él (ItemPath,
// como lo nombra HL7): la ruta de un valor bajo él lleva también "[0]".
func TestTypeRulesReportUnderASingleValueWrittenForAnArray(t *testing.T) {
	cases := map[string]struct {
		body string
		want []string
	}{
		"at-the-value": {`{"resourceType":"Patient","identifier":{"system":"local"}}`, []string{"Patient.identifier[0]"}},
		"below-it": {`{"resourceType":"Patient","contact":{"organization":{"identifier":{"system":"local"}}}}`,
			[]string{"Patient.contact[0].organization.identifier"}},
		"below-an-item": {`{"resourceType":"Patient","contact":[{"organization":{"identifier":{"system":"local"}}}]}`,
			[]string{"Patient.contact[0].organization.identifier"}},
	}
	for _, version := range versions {
		e := envOf(t, version)
		for name, c := range cases {
			t.Run(version+"/"+name, func(t *testing.T) {
				res := issue.NewResult()
				typerules.New(e.reg).ValidateDataContext(context.Background(), decode(t, c.body), e.reg.GetByType("Patient"), res)
				var got []string
				for _, is := range res.Issues {
					got = append(got, is.Expression...)
				}
				if !slices.Equal(got, c.want) {
					t.Errorf("reported at %q, want %q", got, c.want)
				}
			})
		}
	}
}
