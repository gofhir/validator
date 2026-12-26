package constraint

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/gofhir/fhirpath"
	"github.com/gofhir/fhirpath/types"

	"github.com/gofhir/validator/v2/internal/testfhir"
	"github.com/gofhir/validator/v2/pkg/loader"
	"github.com/gofhir/validator/v2/pkg/terminology"
)

// Pruebas de memberOf() por el motor de fhirpath y la evaluación de constraints de producción (#205).
//
// Los esperados salen de las mediciones del HL7 validator 7.0.10 con `-tx n/a` (docs/plans/evidence/
// 2026-12-26-memberof/: r1e, r2 y r3, con sus gemelas `.empty()` que separan true, false y vacío). Se leen del
// hl7-raw.json de cada ronda; ninguno sale de correr gofhir. Plan: docs/plans/2026-12-26-memberof.md §8.

const memberOfEvidence = "../../docs/plans/evidence/2026-12-26-memberof"

// Cada versión medida: el directorio de la evidencia y la versión de FHIR.
var memberOfVersions = []struct{ dir, fhir string }{{"r4", "4.0.1"}, {"r4b", "4.3.0"}, {"r5", "5.0.0"}}

// Las rondas de la evidencia.
var memberOfRounds = []string{"r1e", "r2", "r3", "r4"}

// cellClass es cómo se compara una celda (instancia × constraint) con HL7.
type cellClass int

const (
	classEqual    cellClass = iota // gofhir da lo que HL7
	classDeclared                  // diferencia declarada en el plan (D1, D2, D3): se espera lo del plan
	classDeferred                  // mapa ambiguo {"code": x}: espera el tipo de la entrada en fhirpath
	classBlocked                   // defecto previo de pkg/terminology (versión del include/exclude ignorada): se salta
)

// declared es una celda que no es igual a HL7.
type declared struct {
	class cellClass
	want  string // true, false o empty: lo que se espera de gofhir (solo las declaradas)
	why   string
}

const blockedWhy = "known defect: ResolveCodeInValueSet ignores include/exclude version when several versions are loaded; see gofhir/validator#248"

var (
	// D1: un Coding sin code, evaluado directo. HL7 7.0.10 lo da por miembro; un Coding sin code no nombra ningún
	// concepto, así que no es miembro. Va como defecto de HL7 (issue y PR en core y fhir-test-cases).
	d1 = declared{classDeclared, "false", "D1: Coding sin code directo; HL7 da true, la especificación no lo hace miembro"}
	// D2: SNOMED 160245001 está enumerado en el compose de condition-code; HL7 con -tx n/a no puede consultar
	// SNOMED y da vacío. El compose lo incluye de forma explícita: es miembro.
	d2 = declared{classDeclared, "true", "D2: código de SNOMED enumerado en el compose; HL7 da vacío porque no consulta SNOMED"}
	// D3: el sistema del coding no lo nombra ningún include del value set (que resuelve completo): el código no es
	// miembro, aunque el sistema no se conozca aquí. HL7 da vacío.
	d3 = declared{classDeclared, "false", "D3: ningún include del value set nombra el sistema; HL7 da vacío"}
	// D4: un Coding sin system y con una version concreta distinta de la del único include concreto. Sin system no se
	// infiere nada (plan §8.1.4), así que no es miembro; HL7 7.0.10 ignora la version del Coding cuando no tiene
	// system y lo da por miembro (evidencia r4).
	d4 = declared{classDeclared, "false", "D4: Coding sin system con version distinta de la del include; HL7 la ignora y da true"}
	// D5: un Coding con system contra un include "*" con exclude de una version: gofhir responde por la especificación,
	// con el resolvedor local; HL7 7.0.10 da vacío en los cuatro casos (r4).
	d5false = declared{classDeclared, "false", "D5: include * con exclude de la version 1; el Coding está excluido o su code no está listado; HL7 da vacío"}
	// D5 sin lectura en la especificación: un Coding con system y sin version contra el include "*" con exclude de la
	// version 1. Qué version de a toma un Coding sin version no lo define la especificación y HL7 da vacío; gofhir da
	// false (su resolvedor excluye el code listado en el exclude, sin mirar las versions).
	d5nover = declared{classDeclared, "false", "D5: Coding sin version contra un include * con exclude de la version 1; la especificación no define su version; HL7 da vacío"}
	// blocked: con el CodeSystem cargado en más de una version, ResolveCodeInValueSet ignora include.version y
	// exclude.version. Lo esperado es lo que dan HL7 o la especificación; se salta hasta corregirlo (gofhir/validator#248).
	blockedFalse = declared{class: classBlocked, want: "false", why: blockedWhy}
	blockedTrue  = declared{class: classBlocked, want: "true", why: blockedWhy}
	// amb: el mapa {"code": x} de un Coding con solo code se confunde con un `code` suelto; fhirpath no entrega el tipo.
	amb = declared{class: classDeferred, why: "gofhir/fhirpath#294: MemberOf does not receive the input type"}
)

// cells son las celdas que no son iguales a HL7, por «ronda/instancia/constraint». Las demás se esperan iguales a
// HL7. Cada celda declarada tiene que existir en la medición y diferir de HL7; si no, el registro quedó viejo.
var cells = map[string]declared{
	// D1
	"r1e/i07-system-nocode/coding":        d1,
	"r1e/i07-system-nocode/coding-onetwo": d1,
	"r2/n3-nosys-display/cd-whole":        d1,
	"r2/n3-nosys-display/cd-enum":         d1,
	"r2/n3-nosys-display/cd-two":          d1,
	"r2/n4-sys-nocode/cd-whole":           d1,
	"r2/n4-sys-nocode/cd-enum":            d1,
	"r2/n4-sys-nocode/cd-two":             d1,
	"r2/n5-sys-nocode-display/cd-whole":   d1,
	"r2/n5-sys-nocode-display/cd-enum":    d1,
	"r2/n5-sys-nocode-display/cd-two":     d1,
	// D2
	"r3/i7-snomed-enumerated/cc-cond": d2,
	"r3/i7-snomed-enumerated/cd-cond": d2,
	// D3
	"r1e/i03-wrongsystem/cc":               d3,
	"r1e/i03-wrongsystem/coding":           d3,
	"r1e/i03-wrongsystem/cc-onetwo":        d3,
	"r1e/i03-wrongsystem/coding-onetwo":    d3,
	"r1e/i05-second-matches/coding":        d3,
	"r1e/i05-second-matches/coding-onetwo": d3,
	"r1e/i06-none-match/cc":                d3,
	"r1e/i06-none-match/coding":            d3,
	"r1e/i06-none-match/cc-onetwo":         d3,
	"r1e/i06-none-match/coding-onetwo":     d3,
	"r1e/m2/cc":                            d3,
	"r1e/m2/cc-onetwo":                     d3,
	"r2/n7-second-nosys/cc-whole":          d3,
	"r2/n7-second-nosys/cc-two":            d3,
	"r2/n7-second-nosys/cd-whole":          d3,
	"r2/n7-second-nosys/cd-enum":           d3,
	"r2/n7-second-nosys/cd-two":            d3,
	"r3/i1-snomed/cc-allergy":              d3,
	"r3/i1-snomed/cc-obs":                  d3,
	"r3/i1-snomed/cd-allergy":              d3,
	"r3/i1-snomed/cd-obs":                  d3,
	"r3/i2-loinc/cc-cond":                  d3,
	"r3/i2-loinc/cc-allergy":               d3,
	"r3/i2-loinc/cd-cond":                  d3,
	"r3/i2-loinc/cd-allergy":               d3,
	"r3/i3-unknown/cc-cond":                d3,
	"r3/i3-unknown/cc-allergy":             d3,
	"r3/i3-unknown/cc-obs":                 d3,
	"r3/i3-unknown/cd-cond":                d3,
	"r3/i3-unknown/cd-allergy":             d3,
	"r3/i3-unknown/cd-obs":                 d3,
	"r3/i4-cc-snomed-allergy/cc-obs":       d3,
	"r3/i4-cc-snomed-allergy/cd-allergy":   d3,
	"r3/i4-cc-snomed-allergy/cd-obs":       d3,
	"r3/i5-cc-unknown-allergy/cc-cond":     d3,
	"r3/i5-cc-unknown-allergy/cc-obs":      d3,
	"r3/i5-cc-unknown-allergy/cd-cond":     d3,
	"r3/i5-cc-unknown-allergy/cd-allergy":  d3,
	"r3/i5-cc-unknown-allergy/cd-obs":      d3,
	"r3/i6-snomed-73211009/cc-allergy":     d3,
	"r3/i6-snomed-73211009/cc-obs":         d3,
	"r3/i6-snomed-73211009/cd-allergy":     d3,
	"r3/i6-snomed-73211009/cd-obs":         d3,
	"r3/i7-snomed-enumerated/cc-allergy":   d3,
	"r3/i7-snomed-enumerated/cc-obs":       d3,
	"r3/i7-snomed-enumerated/cd-allergy":   d3,
	"r3/i7-snomed-enumerated/cd-obs":       d3,
	// D4 (r4)
	"r4/v2a-nosys/cc-pin1": d4,
	"r4/v2a-nosys/cd-pin1": d4,
	// D5 (r4)
	"r4/v2a-sys/cc-star-excl1":     blockedTrue,
	"r4/v2a-sys/cd-star-excl1":     blockedTrue,
	"r4/v2a-sys/cc-pin1":           blockedFalse,
	"r4/v2a-sys/cd-pin1":           blockedFalse,
	"r4/c-v1-sys/cc-pin2c":         blockedFalse,
	"r4/c-v1-sys/cd-pin2c":         blockedFalse,
	"r4/v1a-sys/cc-star-excl1":     d5false,
	"r4/v1a-sys/cd-star-excl1":     d5false,
	"r4/c-v1-sys/cc-star-excl1":    d5false,
	"r4/c-v1-sys/cd-star-excl1":    d5false,
	"r4/a-sys-nover/cc-star-excl1": d5nover,
	"r4/a-sys-nover/cd-star-excl1": d5nover,
	// Pendientes de fhirpath: el Coding con solo code, evaluado directo.
	"r1e/i02-nosystem/coding":          amb,
	"r1e/i02-nosystem/coding-onetwo":   amb,
	"r1e/i10-system-ext/coding":        amb,
	"r1e/i10-system-ext/coding-onetwo": amb,
	"r1e/m1/coding":                    amb,
	"r1e/m1/coding-onetwo":             amb,
	"r2/n1-nosys-active/cd-whole":      amb,
	"r2/n1-nosys-active/cd-two":        amb,
}

// probe es una ronda de una versión: las constraints, las instancias y lo que HL7 respondió.
type probe struct {
	constraints map[string]string          // clave (sin gemelas) -> expresión
	instances   map[string]json.RawMessage // instancia -> Observation.code
	hl7         map[string]map[string]bool // instancia -> constraints que HL7 reportó como falladas
	valueSets   map[string]json.RawMessage
}

var constraintFailed = regexp.MustCompile(`Constraint failed: (mo-[a-z0-9-]+):`)

func readEvidenceJSON(t *testing.T, path string, into any) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("la evidencia %s: %v", path, err)
	}
	if err := json.Unmarshal(data, into); err != nil {
		t.Fatalf("la evidencia %s: %v", path, err)
	}
}

// loadProbe lee una ronda de la evidencia, para una versión.
func loadProbe(t *testing.T, round, dir string) *probe {
	t.Helper()
	root := filepath.Join(memberOfEvidence, round, dir)
	p := &probe{constraints: map[string]string{}, instances: map[string]json.RawMessage{}, hl7: map[string]map[string]bool{}, valueSets: map[string]json.RawMessage{}}

	sds, _ := filepath.Glob(filepath.Join(root, "ig", "StructureDefinition-*.json"))
	if len(sds) != 1 {
		t.Fatalf("%s: se esperaba un StructureDefinition y hay %d", root, len(sds))
	}
	var sd struct {
		Differential struct {
			Element []struct {
				Constraint []struct{ Key, Expression string }
			}
		}
	}
	readEvidenceJSON(t, sds[0], &sd)
	for _, e := range sd.Differential.Element {
		for _, c := range e.Constraint {
			if !strings.HasSuffix(c.Key, "-e") { // las gemelas `.empty()` solo sirven para leer a HL7
				p.constraints[c.Key] = c.Expression
			}
		}
	}

	vss, _ := filepath.Glob(filepath.Join(root, "ig", "ValueSet-*.json"))
	css, _ := filepath.Glob(filepath.Join(root, "ig", "CodeSystem-*.json"))
	vss = append(vss, css...) // los CodeSystem de la ronda (r4: dos versions) se cargan igual que los value sets
	for _, f := range vss {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		p.valueSets[filepath.Base(f)] = data
	}

	insts, _ := filepath.Glob(filepath.Join(root, "inst", "*.json"))
	for _, f := range insts {
		var obs struct{ Code json.RawMessage }
		readEvidenceJSON(t, f, &obs)
		p.instances[strings.TrimSuffix(filepath.Base(f), ".json")] = obs.Code
	}

	var bundle struct {
		Entry []struct {
			Resource struct {
				Extension []struct{ URL, ValueString string }
				Issue     []struct{ Details struct{ Text string } }
			}
		}
	}
	readEvidenceJSON(t, filepath.Join(root, "hl7-raw.json"), &bundle)
	for _, e := range bundle.Entry {
		name := ""
		for _, x := range e.Resource.Extension {
			if strings.HasSuffix(x.URL, "operationoutcome-file") {
				name = strings.TrimSuffix(filepath.Base(x.ValueString), ".json")
			}
		}
		if name == "" {
			t.Fatalf("%s: una respuesta de HL7 sin archivo", root)
		}
		failed := map[string]bool{}
		for _, is := range e.Resource.Issue {
			if m := constraintFailed.FindStringSubmatch(is.Details.Text); m != nil {
				failed[m[1]] = true
			}
		}
		p.hl7[name] = failed
	}
	return p
}

// hl7Value es lo que HL7 respondió a la constraint key en la instancia, de la pareja X y X.empty():
// X pasa y X.empty() falla, true; X falla y X.empty() pasa, vacío; las dos fallan, false. Una constraint
// vale vacío como falso (convertToBoolean), así que si las dos pasan no hay lectura posible.
func (p *probe) hl7Value(instance, key string) (string, error) {
	failed, ok := p.hl7[instance]
	if !ok {
		return "", fmt.Errorf("HL7 no respondió la instancia %s", instance)
	}
	x, twin := !failed[key], !failed[key+"-e"]
	switch {
	case x && !twin:
		return "true", nil
	case !x && twin:
		return "empty", nil
	case !x && !twin:
		return "false", nil
	}
	return "", fmt.Errorf("%s en %s: X y X.empty() pasan, sin lectura", key, instance)
}

// memberOfFixtureValueSets son los value sets de los fixtures aislados (no medidos en HL7).
var memberOfFixtureValueSets = map[string]string{
	// Un include de LOINC (que aquí no se puede enumerar) y uno de allergyintolerance-clinical con active.
	"vs-mixed": `{"resourceType":"ValueSet","url":"http://example.org/fhir/ValueSet/vs-mixed","status":"draft","compose":{"include":[` +
		`{"system":"http://loinc.org"},` +
		`{"system":"http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical","concept":[{"code":"active"}]}]}}`,
	// Un solo include que lista active, pero con un filtro: no se infiere el system.
	"vs-filter": `{"resourceType":"ValueSet","url":"http://example.org/fhir/ValueSet/vs-filter","status":"draft","compose":{"include":[` +
		`{"system":"http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical","concept":[{"code":"active"}],` +
		`"filter":[{"property":"concept","op":"is-a","value":"active"}]}]}}`,
	// Un solo include que lista active, pero con un valueSet: no se infiere el system.
	"vs-valueset": `{"resourceType":"ValueSet","url":"http://example.org/fhir/ValueSet/vs-valueset","status":"draft","compose":{"include":[` +
		`{"system":"http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical","concept":[{"code":"active"}],` +
		`"valueSet":["http://hl7.org/fhir/ValueSet/allergyintolerance-clinical"]}]}}`,
}

// memberOfValidator es el validador de una versión, con la terminología del core más los value sets de las sondas
// y de los fixtures, y los registros que esa versión trae.
func memberOfValidator(t *testing.T, fhirVersion, dir string) (*Validator, *terminology.Registry) {
	t.Helper()
	resources := map[string]json.RawMessage{}
	for _, round := range memberOfRounds {
		for name, data := range loadProbe(t, round, dir).valueSets {
			resources[round+"/"+name] = data
		}
	}
	for name, data := range memberOfFixtureValueSets {
		resources["fixture/"+name] = json.RawMessage(data)
	}
	term := testfhir.Terminology(t, fhirVersion)
	if err := term.LoadFromPackages([]*loader.Package{{Name: "example.probememberof", Version: "0.1.0", Resources: resources}}); err != nil {
		t.Fatal(err)
	}
	return New(testfhir.Registry(t, fhirVersion), term), term
}

// memberOfAt evalúa expression sobre value (el JSON de un elemento, en defPath) como lo hace la validación: el
// motor de fhirpath, el modelo del registro y el servicio de terminología que el validador conecta. Devuelve
// true, false o empty.
func memberOfAt(t *testing.T, v *Validator, expression string, value any, defPath string) string {
	t.Helper()
	expr, err := v.getCompiledExpression(expression)
	if err != nil {
		t.Fatalf("%s: %v", expression, err)
	}
	on, err := v.focusOn(value, nil, defPath)
	if err != nil {
		t.Fatal(err)
	}
	res, err := v.evaluateOn(expr, on, defPath, v.buildEvalOpts(context.Background(), nil, nil, nil))
	if err != nil {
		t.Fatalf("%s: el motor dio error: %v", expression, err)
	}
	return readTriState(t, expression, res)
}

func readTriState(t *testing.T, expression string, res fhirpath.Collection) string {
	t.Helper()
	switch {
	case len(res) == 0:
		return "empty"
	case len(res) == 1:
		if b, ok := res[0].(types.Boolean); ok {
			return fmt.Sprint(b.Bool())
		}
	}
	t.Fatalf("%s: el resultado no es un Boolean: %v", expression, res)
	return ""
}

func TestMemberOfThroughEngine(t *testing.T) {
	used := map[string]bool{}
	for _, ver := range memberOfVersions {
		t.Run(ver.fhir, func(t *testing.T) {
			v, term := memberOfValidator(t, ver.fhir, ver.dir)
			counts := map[string]int{}
			for _, round := range memberOfRounds {
				p := loadProbe(t, round, ver.dir)
				names := make([]string, 0, len(p.instances))
				for n := range p.instances {
					names = append(names, n)
				}
				sort.Strings(names)
				keys := make([]string, 0, len(p.constraints))
				for k := range p.constraints {
					keys = append(keys, k)
				}
				sort.Strings(keys)
				for _, name := range names {
					for _, key := range keys {
						col := strings.TrimPrefix(key, "mo-")
						cell := round + "/" + name + "/" + col
						hl7, err := p.hl7Value(name, key)
						if err != nil {
							t.Errorf("%s: celda sin clasificar: %v", cell, err)
							continue
						}
						d, isDeclared := cells[cell]
						used[cell] = true
						declaredClass := "equal"
						switch {
						case isDeclared && d.class == classDeferred:
							declaredClass = "deferred"
						case isDeclared && d.class == classBlocked:
							declaredClass = "blocked"
						case isDeclared:
							declaredClass = d.why[:2]
						}
						if got := classify(term, p.instances[name], p.constraints[key], hl7); got != declaredClass {
							t.Errorf("%s: la regla clasifica %s, el registro declara %s", cell, got, declaredClass)
						}
						switch {
						case !isDeclared:
							counts["equal"]++
						case d.class == classDeclared:
							counts["declared"]++
							counts[d.why[:2]]++
							if d.want == hl7 {
								t.Errorf("%s: declarada como diferencia pero HL7 da lo mismo (%s): reclasificar", cell, hl7)
							}
						case d.class == classBlocked:
							counts["blocked"]++
						default:
							counts["deferred"]++
						}
						t.Run(cell, func(t *testing.T) {
							if isDeclared && d.class == classDeferred {
								t.Skipf("%s (HL7 da %s)", d.why, hl7)
							}
							if isDeclared && d.class == classBlocked {
								t.Skipf("%s (se espera %s)", d.why, d.want)
							}
							want, why := hl7, "HL7"
							if isDeclared {
								want, why = d.want, d.why
							}
							var code any
							if err := json.Unmarshal(p.instances[name], &code); err != nil {
								t.Fatal(err)
							}
							got := memberOfAt(t, v, p.constraints[key], code, "Observation.code")
							if got != want {
								t.Errorf("%s = %s, se espera %s (%s)", p.constraints[key], got, want, why)
							}
						})
					}
				}
			}
			t.Logf("FHIR %s: equal=%d declared=%d (D1=%d D2=%d D3=%d D4=%d D5=%d) deferred=%d blocked=%d", ver.fhir,
				counts["equal"], counts["declared"], counts["D1"], counts["D2"], counts["D3"], counts["D4"], counts["D5"], counts["deferred"], counts["blocked"])
		})
	}
	for cell := range cells {
		if !used[cell] {
			t.Errorf("la celda %s del registro no está en la medición", cell)
		}
	}
}

// Fixtures que aíslan cada caso de la regla (plan §6.3 y §8.3). Los esperados son los de la regla del plan, no
// de una medición; los marcados «colisión de fhirpath» documentan lo que hace hoy el motor.
func TestMemberOfThroughEngineFixtures(t *testing.T) {
	const (
		alg   = "http://terminology.hl7.org/CodeSystem/allergyintolerance-clinical"
		whole = "http://hl7.org/fhir/ValueSet/allergyintolerance-clinical"
		mixed = "http://example.org/fhir/ValueSet/vs-mixed"
	)
	loinc := map[string]any{"system": "http://loinc.org", "code": "8867-4"}
	active := map[string]any{"system": alg, "code": "active"}
	bogus := map[string]any{"system": alg, "code": "bogus"}
	cc := func(codings ...map[string]any) any {
		list := make([]any, len(codings))
		for i, c := range codings {
			list[i] = c
		}
		return map[string]any{"coding": list}
	}

	for _, ver := range memberOfVersions {
		t.Run(ver.fhir, func(t *testing.T) {
			v, _ := memberOfValidator(t, ver.fhir, ver.dir)
			code := func(name, expression string, value any, want string) {
				t.Run(name, func(t *testing.T) {
					if got := memberOfAt(t, v, expression, value, "Observation.code"); got != want {
						t.Errorf("%s = %s, se espera %s", expression, got, want)
					}
				})
			}
			memberOf := func(url string) string { return "memberOf('" + url + "')" }

			// Resolution: Valid es true, Invalid es false, Unresolved es indeterminado (vacío).
			code("Unresolved directo", "coding.first()."+memberOf(mixed), codingOf(loinc), "empty")
			code("[Unresolved, Invalid] es vacío", memberOf(mixed), cc(loinc, bogus), "empty")
			code("[Invalid, Unresolved] es vacío", memberOf(mixed), cc(bogus, loinc), "empty")
			code("[Unresolved, Valid] es true", memberOf(mixed), cc(loinc, active), "true")
			code("[Valid, Unresolved] es true", memberOf(mixed), cc(active, loinc), "true")
			code("[Invalid, Invalid] es false", memberOf(whole), cc(bogus, bogus), "false")

			// Inferencia del system (plan §8.1.4): un include con filter o con valueSet no infiere. El Coding lleva
			// version para que no sea el mapa ambiguo de un `code` suelto.
			unambiguous := map[string]any{"coding": []any{map[string]any{"version": "1.0.1", "code": "active"}}}
			code("sin inferencia: el include tiene filter", "coding.first()."+memberOf("http://example.org/fhir/ValueSet/vs-filter"), unambiguous, "false")
			code("sin inferencia: el include tiene valueSet", "coding.first()."+memberOf("http://example.org/fhir/ValueSet/vs-valueset"), unambiguous, "false")
			code("sin inferencia dentro de un CodeableConcept: include con filter", memberOf("http://example.org/fhir/ValueSet/vs-filter"),
				cc(map[string]any{"code": "active"}), "false")
			code("sin inferencia dentro de un CodeableConcept: include con valueSet", memberOf("http://example.org/fhir/ValueSet/vs-valueset"),
				cc(map[string]any{"code": "active"}), "false")

			// Colisión de fhirpath: extractCodeValue copia system y code de cualquier objeto, así que un Identifier o
			// un Quantity se confunden con un Coding. Se documenta lo que pasa hoy; el reporte va a gofhir/fhirpath.
			observation := func(fields map[string]any) any {
				fields["resourceType"] = "Observation"
				return fields
			}
			t.Run("colisión de fhirpath: Identifier con system", func(t *testing.T) {
				obs := observation(map[string]any{"identifier": []any{map[string]any{"system": alg, "value": "active"}}})
				if got := memberOfAt(t, v, "identifier.first()."+memberOf(whole), obs, "Observation"); got != "false" {
					t.Errorf("Identifier con system = %s, se documenta false (un system sin code no es miembro)", got)
				}
			})
			t.Run("colisión de fhirpath: Quantity con system y code", func(t *testing.T) {
				obs := observation(map[string]any{"valueQuantity": map[string]any{"value": 1, "system": alg, "code": "active"}})
				if got := memberOfAt(t, v, "value."+memberOf(whole), obs, "Observation"); got != "true" {
					t.Errorf("Quantity con system y code active = %s, se documenta true (se lee como un Coding)", got)
				}
			})
		})
	}
}

// codingOf es el Coding envuelto como el elemento Observation.code que lo trae, para evaluar `coding.first()`.
func codingOf(coding map[string]any) any {
	return map[string]any{"coding": []any{coding}}
}

var memberOfURL = regexp.MustCompile(`memberOf\('([^']+)'\)`)

// classify deriva la clase de una celda (equal, D1, D2, D3 o deferred) de la forma de la entrada, la composición
// del value set de la constraint y lo que HL7 respondió, sin mirar el registro `cells`; el test la compara con la
// clase declarada de cada celda (D4 y D5 salen de la ronda r4). Las reglas:
//   - deferred: el Coding evaluado directo es un mapa con solo code ({"code": x}), que fhirpath no distingue de un
//     `code` suelto, y buscado como code suelto da otro resultado que HL7.
//   - equal: la constraint evalúa un code suelto, o no hay coding que preguntar, o su value set no resuelve, o HL7 dio true/false (gofhir lo
//     decide igual), o HL7 dio vacío porque el sistema de un coding está nombrado por un include y no se puede
//     enumerar aquí y su code no está listado (vacío en los dos).
//   - D1: Coding directo sin code y HL7 no da false (lo da miembro).
//   - D2: HL7 da vacío y un coding con system y code lo lista un concept[] de un include que nombra su system, que
//     aquí no se enumera: gofhir lo decide por la lista (miembro).
//   - D4: HL7 da true a un Coding sin system con una version distinta de la del único include concreto: gofhir no infiere.
//   - D5: HL7 da vacío a un Coding con system contra un include "*" con exclude por version: gofhir responde por la
//     especificación (resolvedor local).
//   - D3: HL7 da vacío y gofhir decide false en todos los codings, porque ningún include nombra su system (o no
//     se infiere uno para el que no lo trae).
func classify(term *terminology.Registry, codeJSON json.RawMessage, expression, hl7 string) string {
	m := memberOfURL.FindStringSubmatch(expression)
	if m == nil || strings.HasPrefix(expression, "coding.code") {
		return "equal"
	}
	url := m[1]
	var cc struct{ Coding []map[string]any }
	if err := json.Unmarshal(codeJSON, &cc); err != nil {
		return "unreadable"
	}
	direct := strings.HasPrefix(expression, "coding.first().")
	targets := cc.Coding
	if direct && len(targets) > 1 {
		targets = targets[:1]
	}

	if len(targets) == 0 {
		return "equal" // nada que preguntar (solo text): vacío en los dos
	}
	if term.GetValueSet(url) == nil {
		return "equal" // no resuelve: indeterminado en los dos
	}
	if direct && onlyCode(targets[0]) {
		// fhirpath no distingue este mapa de un `code` suelto. Queda pendiente si alguna de sus dos lecturas,
		// derivadas solo de la composición del value set y de los datos de los sistemas (nunca del resolver),
		// difiere de HL7: como Coding sin system, lo que da la regla de inferencia (§8.1.4); como code suelto,
		// si algún include lo selecciona.
		code, _ := targets[0]["code"].(string)
		vs := term.GetValueSet(url)
		if specExpectedSystemless(vs, code) != hl7 || bareCodeReading(term, vs, code) != hl7 {
			return "deferred"
		}
		return "equal"
	}
	if direct && len(targets) == 1 {
		if code, _ := targets[0]["code"].(string); code == "" && hl7 != "false" {
			return "D1"
		}
	}
	if versionBlocked(term, term.GetValueSet(url), targets) {
		return "blocked"
	}
	if hl7 == "true" && systemlessVersionMismatch(term.GetValueSet(url), targets) {
		return "D4"
	}
	if hl7 != "empty" {
		return "equal"
	}
	if starExcludedWithSystem(term.GetValueSet(url), targets) {
		return "D5"
	}

	listedUnenumerable, undecided := false, false
	for _, c := range targets {
		system, _ := c["system"].(string)
		code, _ := c["code"].(string)
		if code == "" || system == "" {
			continue // sin code no hay consulta; sin system se infiere solo con un include que lo lista: no es miembro
		}
		if !namesSystem(term, url, system, 0) {
			continue
		}
		if cs := term.GetCodeSystem(system); cs != nil && cs.Content == "complete" {
			continue // se enumera aquí: HL7 no daría vacío
		}
		if listsCode(term, url, system, code, 0) {
			listedUnenumerable = true
		} else {
			undecided = true
		}
	}
	switch {
	case listedUnenumerable:
		return "D2"
	case undecided:
		return "equal"
	}
	return "D3"
}

// versionBlocked dice si la pertenencia de la entrada completa por la version de los include y exclude del value
// set (el compose por concept[], según ValueSet.compose.include.version) difiere de la que ignora esas versions, y
// al menos un coding trae una version concreta que SÍ está cargada (con más de una cargada): es el caso que
// ResolveCodeInValueSet decide mal (gofhir/validator#248). Un coding de una version no cargada, o de un sistema con
// una sola version, cuenta igual en las dos lecturas. Un CodeableConcept es miembro si alguno de sus codings lo es.
func versionBlocked(term *terminology.Registry, vs *terminology.ValueSet, targets []map[string]any) bool {
	member := func(clauses []terminology.Include, system, version, code string, byVersion bool) bool {
		for _, inc := range clauses {
			if inc.System != system || len(inc.Filter) > 0 || len(inc.ValueSet) > 0 {
				continue
			}
			if byVersion && inc.Version != "" && inc.Version != "*" && inc.Version != version {
				continue
			}
			for _, k := range inc.Concept {
				if k.Code == code {
					return true
				}
			}
		}
		return false
	}
	aware, ignoring, loadedVersion := false, false, false
	for _, c := range targets {
		system, _ := c["system"].(string)
		version, _ := c["version"].(string)
		code, _ := c["code"].(string)
		if system == "" || code == "" {
			continue
		}
		ign := member(vs.Compose.Include, system, version, code, false) && !member(vs.Compose.Exclude, system, version, code, false)
		awr := ign
		if version != "" && slices.Contains(term.CodeSystemVersions(system), version) && len(term.CodeSystemVersions(system)) > 1 {
			loadedVersion = true
			awr = member(vs.Compose.Include, system, version, code, true) && !member(vs.Compose.Exclude, system, version, code, true)
		}
		aware = aware || awr
		ignoring = ignoring || ign
	}
	return loadedVersion && aware != ignoring
}

// systemlessVersionMismatch dice si todos los codings no traen system pero sí una version concreta, y el value set
// tiene un único include con system y version concreta distinta (D4: gofhir no infiere, HL7 ignora la version).
func systemlessVersionMismatch(vs *terminology.ValueSet, targets []map[string]any) bool {
	if len(vs.Compose.Include) != 1 || len(targets) == 0 {
		return false
	}
	inc := vs.Compose.Include[0]
	if inc.System == "" || inc.Version == "" || inc.Version == "*" {
		return false
	}
	for _, c := range targets {
		system, _ := c["system"].(string)
		version, _ := c["version"].(string)
		if system != "" || version == "" || version == inc.Version {
			return false
		}
	}
	return true
}

// starExcludedWithSystem dice si algún coding con system y code es del sistema de un include de version "*" que un
// exclude saca por version (D5: gofhir decide por la pertenencia por version; HL7 da vacío).
func starExcludedWithSystem(vs *terminology.ValueSet, targets []map[string]any) bool {
	for _, c := range targets {
		system, _ := c["system"].(string)
		code, _ := c["code"].(string)
		if system == "" || code == "" {
			continue
		}
		star, excluded := false, false
		for _, inc := range vs.Compose.Include {
			star = star || (inc.System == system && inc.Version == "*")
		}
		for _, exc := range vs.Compose.Exclude {
			excluded = excluded || (exc.System == system && exc.Version != "")
		}
		if star && excluded {
			return true
		}
	}
	return false
}

// specExpectedSystemless da lo que la regla de inferencia (plan §8.1.4) responde para un code sin system, solo desde
// la composición del value set: "true" si tiene exactamente un include de primer nivel con system, que lista el
// code en concept[], sin filter ni valueSet, y ningún exclude del mismo system lo saca (todo el sistema o su
// concept[]); "false" en cualquier otro caso. (Un value set que no resuelve no llega aquí: es vacío en los dos.)
func specExpectedSystemless(vs *terminology.ValueSet, code string) string {
	if len(vs.Compose.Include) != 1 {
		return "false"
	}
	inc := vs.Compose.Include[0]
	if inc.System == "" || len(inc.Filter) > 0 || len(inc.ValueSet) > 0 {
		return "false"
	}
	listed := false
	for _, c := range inc.Concept {
		listed = listed || c.Code == code
	}
	if !listed {
		return "false"
	}
	for _, exc := range vs.Compose.Exclude {
		if exc.System != inc.System {
			continue
		}
		if len(exc.Concept) == 0 && len(exc.Filter) == 0 && len(exc.ValueSet) == 0 {
			return "false"
		}
		for _, c := range exc.Concept {
			if c.Code == code {
				return "false"
			}
		}
	}
	return "true"
}

// bareCodeReading da lo que un `code` suelto responde, solo desde los datos: "true" si algún include de primer
// nivel, sin filter ni valueSet, lo lista en su concept[] o, sin concept[], su CodeSystem completo lo tiene (y
// ningún exclude del mismo sistema saca ese code); "false" si no. Es la lectura sin system del mapa ambiguo.
func bareCodeReading(term *terminology.Registry, vs *terminology.ValueSet, code string) string {
	for _, inc := range vs.Compose.Include {
		if inc.System == "" || len(inc.Filter) > 0 || len(inc.ValueSet) > 0 {
			continue
		}
		if excludedBy(vs, inc.System, code) {
			continue // un exclude del mismo sistema saca el code candidato
		}
		if len(inc.Concept) > 0 {
			for _, c := range inc.Concept {
				if c.Code == code {
					return "true"
				}
			}
			continue
		}
		if cs := term.GetCodeSystem(inc.System); cs != nil && cs.Content == "complete" && hasCode(cs.Concept, code) {
			return "true"
		}
	}
	return "false"
}

// excludedBy dice si algún exclude del value set saca el code del system: el exclude nombra el mismo system y
// es de todo el sistema (sin concept, filter ni valueSet) o lista el code en su concept[].
func excludedBy(vs *terminology.ValueSet, system, code string) bool {
	for _, exc := range vs.Compose.Exclude {
		if exc.System != system {
			continue
		}
		if len(exc.Concept) == 0 && len(exc.Filter) == 0 && len(exc.ValueSet) == 0 {
			return true
		}
		for _, c := range exc.Concept {
			if c.Code == code {
				return true
			}
		}
	}
	return false
}

func hasCode(concepts []terminology.CodeSystemCode, code string) bool {
	for _, c := range concepts {
		if c.Code == code || hasCode(c.Concept, code) {
			return true
		}
	}
	return false
}

// namesSystem dice si algún include del value set, o de los que nombra, tiene ese system.
func namesSystem(term *terminology.Registry, url, system string, depth int) bool {
	vs := term.GetValueSet(url)
	if vs == nil || depth > 5 {
		return false
	}
	for _, inc := range vs.Compose.Include {
		if inc.System == system {
			return true
		}
		for _, nested := range inc.ValueSet {
			if namesSystem(term, nested, system, depth+1) {
				return true
			}
		}
	}
	return false
}

// listsCode dice si un concept[] de un include de ese system, en el value set o en los que nombra, lista el code.
func listsCode(term *terminology.Registry, url, system, code string, depth int) bool {
	vs := term.GetValueSet(url)
	if vs == nil || depth > 5 {
		return false
	}
	for _, inc := range vs.Compose.Include {
		if inc.System == system {
			for _, c := range inc.Concept {
				if c.Code == code {
					return true
				}
			}
		}
		for _, nested := range inc.ValueSet {
			if listsCode(term, nested, system, code, depth+1) {
				return true
			}
		}
	}
	return false
}

// onlyCode dice si el Coding trae solo code (los hermanos `_x` de los primitivos no cuentan: fhirpath no los
// entrega como valor).
func onlyCode(coding map[string]any) bool {
	for k := range coding {
		if k != "code" && !strings.HasPrefix(k, "_") {
			return false
		}
	}
	_, ok := coding["code"]
	return ok
}
