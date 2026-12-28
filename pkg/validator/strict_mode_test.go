package validator

import (
	"bytes"
	"context"
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/logger"
	"github.com/gofhir/validator/v2/pkg/terminology"
)

// Plan: docs/plans/2026-12-28-strict-mode.md. El contrato: con StrictMode, el resultado es el normal con cada warning
// hecho error, y nada más.

var strictVersions = []string{"4.0.1", "4.3.0", "5.0.0"}

// strictAuthority rechaza los códigos de los value sets de estado civil y de tipo de identificador (bindings
// extensibles) y no decide los códigos UCUM; lo demás es válido. Evita cargar la terminología base.
type strictAuthority struct{}

func (strictAuthority) ResolveCodeInValueSet(_ context.Context, _, _, valueSet string, _ terminology.LookupOptions) (terminology.CodeResult, error) {
	if strings.Contains(valueSet, "marital-status") || strings.Contains(valueSet, "identifier-type") {
		return terminology.CodeResult{Resolution: terminology.Invalid, SystemInValueSet: terminology.MembershipExcluded}, nil
	}
	return terminology.CodeResult{Resolution: terminology.Valid}, nil
}

func (strictAuthority) ResolveCodeInCodeSystem(_ context.Context, system, _ string, _ terminology.LookupOptions) (terminology.CodeResult, error) {
	if system == "http://unitsofmeasure.org" {
		return terminology.CodeResult{Resolution: terminology.Unresolved}, nil
	}
	return terminology.CodeResult{Resolution: terminology.Valid}, nil
}

func (strictAuthority) Supports(context.Context, string) bool { return true }

// strictDefinitions son dos perfiles de Patient sin cambios (a y b), un perfil de Identifier que fija el system, uno de
// Patient que divide identifier por perfil, y dos que declaran la misma invariante, uno como error y otro como warning.
func strictDefinitions(version string) [][]byte {
	patient, identifier := cdCoreDefinition(version, "Patient"), cdCoreDefinition(version, "Identifier")

	mrnElements := cdElements(identifier)
	for _, e := range mrnElements {
		if m := e.(map[string]any); m["path"] == "Identifier.system" {
			m["min"], m["fixedUri"] = 1, "urn:mrn"
		}
	}
	mrn := cdProfile("id-mrn", version, identifier, mrnElements)
	mrn["kind"] = "complex-type"

	slice := func(name, maximum string) map[string]any {
		return map[string]any{"id": "Patient.identifier:" + name, "path": "Patient.identifier", "sliceName": name, "min": 0, "max": maximum,
			"base": map[string]any{"path": "Patient.identifier", "min": 0, "max": "*"},
			"type": []any{map[string]any{"code": "Identifier", "profile": []any{cdBase + "id-mrn"}}}}
	}
	sliced := cdElements(cdCoreDefinition(version, "Patient"))
	for _, e := range sliced {
		if m := e.(map[string]any); m["path"] == "Patient.identifier" {
			m["slicing"] = map[string]any{"rules": "closed", "discriminator": []any{map[string]any{"type": "profile", "path": "$this"}}}
		}
	}
	sliced = cdAfter(sliced, "Patient.identifier", slice("mrn", "1"))

	ruled := func(severity string) map[string]any {
		elements := cdElements(cdCoreDefinition(version, "Patient"))
		root := elements[0].(map[string]any)
		constraints, _ := root["constraint"].([]any)
		root["constraint"] = append(slices.Clone(constraints), map[string]any{"key": "sk-1", "severity": severity,
			"human": "sk-1 text", "expression": "active.empty()", "source": cdBase + "strict-common"})
		return cdProfile("strict-rule-"+severity, version, patient, elements)
	}

	return cdMarshal(
		ruled("error"),
		ruled("warning"),
		cdProfile("strict-a", version, patient, cdElements(patient)),
		cdProfile("strict-b", version, patient, cdElements(patient)),
		mrn,
		cdProfile("strict-sliced", version, patient, sliced),
	)
}

type strictKey struct {
	version string
	strict  bool
}

var (
	strictMu         sync.Mutex
	strictValidators = map[strictKey]*Validator{}
)

// strictValidator reutiliza un validador por versión y modo.
func strictValidator(t *testing.T, version string, strict bool) *Validator {
	t.Helper()
	strictMu.Lock()
	defer strictMu.Unlock()
	key := strictKey{version, strict}
	if v := strictValidators[key]; v != nil {
		return v
	}
	v, err := New(WithVersion(version), WithTerminologyAuthority(strictAuthority{}),
		WithConformancePackage("test.strict", "1.0.0", strictDefinitions(version)), WithStrictMode(strict))
	if err != nil {
		t.Fatal(err)
	}
	strictValidators[key] = v
	return v
}

func strictResult(t *testing.T, v *Validator, resource string, opts ...ValidateOption) *issue.Result {
	t.Helper()
	res, err := v.Validate(context.Background(), []byte(resource), opts...)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// strictPromoted es lo que el modo estricto debe dar a partir del resultado normal.
func strictPromoted(issues []issue.Issue) []issue.Issue {
	out := slices.Clone(issues)
	for i := range out {
		if out[i].Severity == issue.SeverityWarning {
			out[i].Severity = issue.SeverityError
		}
	}
	return out
}

func strictDescribe(issues []issue.Issue) string {
	var b strings.Builder
	for i := range issues {
		is := &issues[i]
		at := ""
		if is.Location != nil {
			at = fmt.Sprintf(" @%d:%d", is.Location.Line, is.Location.Column)
		}
		fmt.Fprintf(&b, "\n  %s %s %s %v%s %s [%s]", is.Severity, is.Code, is.MessageID, is.Expression, at, is.Diagnostics, is.Source)
	}
	return b.String()
}

// strictStats son las estadísticas de un resultado sin la duración, lo único que cambia entre dos corridas.
func strictStats(res *issue.Result) issue.Stats {
	stats := *res.Stats
	stats.Duration = 0
	return stats
}

// strictCompare valida en los dos modos, exige que el estricto sea el normal con los warnings hechos errores y devuelve
// el normal.
func strictCompare(t *testing.T, version, resource string, opts ...ValidateOption) *issue.Result {
	t.Helper()
	normal := strictResult(t, strictValidator(t, version, false), resource, opts...)
	strict := strictResult(t, strictValidator(t, version, true), resource, opts...)
	if want := strictPromoted(normal.Issues); !reflect.DeepEqual(strict.Issues, want) {
		t.Errorf("strict:%s\nwant:%s", strictDescribe(strict.Issues), strictDescribe(want))
	}
	if strict.WarningCount() != 0 || strict.ErrorCount() != normal.ErrorCount()+normal.WarningCount() ||
		strict.InfoCount() != normal.InfoCount() {
		t.Errorf("strict counts %d/%d/%d, normal %d/%d/%d", strict.ErrorCount(), strict.WarningCount(), strict.InfoCount(),
			normal.ErrorCount(), normal.WarningCount(), normal.InfoCount())
	}
	if got, want := strictStats(strict), strictStats(normal); got != want {
		t.Errorf("strict stats %+v, normal %+v", got, want)
	}
	return normal
}

const strictNarrative = `"text":{"status":"generated","div":"<div xmlns=\"http://www.w3.org/1999/xhtml\">x</div>"}`

// Item 1 del plan.
func TestStrictModePromotesEveryWarning(t *testing.T) {
	type warning struct {
		id         issue.DiagnosticID
		path, text string
	}
	const (
		missing = cdBase + "strict-missing"
		dom6    = "dom-6:"
		igText  = "No profiles found for IG package 'no.such.ig#1.0.0'"
	)
	a, b := cdBase+"strict-a", cdBase+"strict-b"
	cases := []struct {
		name, resource string
		opts           []ValidateOption
		want           []warning
	}{
		{name: "unknown profile in meta.profile",
			resource: `{"resourceType":"Patient",` + strictNarrative + `,"meta":{"profile":["` + missing + `"]}}`,
			want:     []warning{{id: issue.DiagProfileNotFound, path: "Patient.meta.profile[0]", text: missing}}},
		{name: "unknown profile asked for the call",
			resource: `{"resourceType":"Patient",` + strictNarrative + `}`,
			opts:     []ValidateOption{ValidateWithProfile(missing)},
			want:     []warning{{id: issue.DiagProfileNotFound, path: "Patient", text: missing}}},
		{name: "IG with no profiles",
			resource: `{"resourceType":"Patient",` + strictNarrative + `}`,
			opts:     []ValidateOption{ValidateWithIG("no.such.ig#1.0.0")},
			// Este aviso no tiene messageId ni ruta.
			want: []warning{{text: igText}}},
		{name: "best practice dom-6",
			resource: `{"resourceType":"Patient","active":true}`,
			want:     []warning{{id: "CONSTRAINT_FAILED", path: "Patient", text: dom6}}},
		{name: "extensible binding",
			resource: `{"resourceType":"Patient",` + strictNarrative + `,"maritalStatus":{"coding":[{"system":"urn:x","code":"z"}]}}`,
			want:     []warning{{id: issue.DiagBindingExtensibleNoCoding, path: "Patient.maritalStatus", text: "marital-status"}}},
		{name: "UCUM code with no terminology server",
			resource: `{"resourceType":"Patient",` + strictNarrative + `,"meta":{"tag":[{"system":"http://unitsofmeasure.org","code":"mg"}]}}`,
			want:     []warning{{id: issue.DiagBindingCannotValidate, path: "Patient.meta.tag[0]", text: "unitsofmeasure"}}},
		{name: "contained resource",
			resource: `{"resourceType":"Patient",` + strictNarrative + `,"contained":[{"resourceType":"Patient","id":"c","maritalStatus":{"coding":[{"system":"urn:x","code":"z"}]}}],"link":[{"other":{"reference":"#c"},"type":"seealso"}]}`,
			want:     []warning{{id: issue.DiagBindingExtensibleNoCoding, path: "Patient.contained[0].maritalStatus", text: "marital-status"}}},
		{name: "Bundle",
			resource: `{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"urn:uuid:11111111-1111-1111-1111-111111111111","resource":{"resourceType":"Patient","active":true}}]}`,
			want:     []warning{{id: "CONSTRAINT_FAILED", path: "Bundle.entry[0].resource", text: dom6}}},
		{name: "several profiles",
			resource: `{"resourceType":"Patient","meta":{"profile":["` + a + `","` + b + `","` + missing + `"]},"maritalStatus":{"coding":[{"system":"urn:x","code":"z"}]}}`,
			want: []warning{
				{id: issue.DiagProfileNotFound, path: "Patient.meta.profile[2]", text: missing},
				{id: "CONSTRAINT_FAILED", path: "Patient", text: dom6},
				{id: issue.DiagBindingExtensibleNoCoding, path: "Patient.maritalStatus", text: "marital-status"},
			}},
	}
	for _, version := range strictVersions {
		for _, c := range cases {
			t.Run(version+"/"+c.name, func(t *testing.T) {
				normal := strictCompare(t, version, c.resource, c.opts...)
				for _, w := range c.want {
					if !slices.ContainsFunc(normal.Issues, func(is issue.Issue) bool {
						return is.Severity == issue.SeverityWarning && is.MessageID == string(w.id) &&
							strings.Join(is.Expression, ",") == w.path && strings.Contains(is.Diagnostics, w.text)
					}) {
						t.Errorf("normal result has no warning %s %q about %q:%s", w.id, w.path, w.text, strictDescribe(normal.Issues))
					}
				}
			})
		}
	}
}

// Item 2: sin warnings, el modo estricto no invalida nada, con information o sin ella.
func TestStrictModeKeepsResourcesWithoutWarningsValid(t *testing.T) {
	for _, version := range strictVersions {
		t.Run(version, func(t *testing.T) {
			clean := strictCompare(t, version, `{"resourceType":"Patient",`+strictNarrative+`}`)
			informed := strictCompare(t, version,
				`{"resourceType":"Patient",`+strictNarrative+`,"meta":{"profile":["`+cdBase+`strict-a","`+cdBase+`strict-b"]}}`)
			if len(clean.Issues) != 0 {
				t.Errorf("clean resource:%s", strictDescribe(clean.Issues))
			}
			if informed.InfoCount() == 0 || informed.InfoCount() != len(informed.Issues) {
				t.Errorf("want only information:%s", strictDescribe(informed.Issues))
			}
		})
	}
}

// Item 3: las salidas tempranas solo dan errores, en los dos modos.
func TestStrictModeEarlyExitsHaveNoWarnings(t *testing.T) {
	for _, c := range []struct {
		name, resource string
		opts           []ValidateOption
	}{
		{name: "invalid JSON", resource: `{"resourceType":`},
		{name: "no resourceType", resource: `{"active":true}`},
		{name: "unknown resourceType", resource: `{"resourceType":"NoSuchType"}`},
		{name: "delete", resource: `{"resourceType":"Patient"}`, opts: []ValidateOption{ValidateWithMode(ValidateModeDelete)}},
	} {
		for _, version := range strictVersions {
			t.Run(version+"/"+c.name, func(t *testing.T) {
				normal := strictCompare(t, version, c.resource, c.opts...)
				if !normal.HasErrors() || normal.WarningCount() != 0 {
					t.Errorf("want errors and no warnings:%s", strictDescribe(normal.Issues))
				}
			})
		}
	}
}

// Item 4: el perfil candidato de un slice da un warning (binding extensible de Identifier.type) y aun así el slice es el
// mismo en los dos modos: si el warning contara como error al elegir, el valor no conformaría con ningún slice.
func TestStrictModeDoesNotChangeTheSliceChosen(t *testing.T) {
	const mrn = `{"system":"urn:mrn","value":"1","type":{"coding":[{"system":"urn:x","code":"z"}]}}`
	patient := func(identifiers string) string {
		return `{"resourceType":"Patient",` + strictNarrative + `,"meta":{"profile":["` + cdBase + `strict-sliced"]},"identifier":[` + identifiers + `]}`
	}
	about := func(res *issue.Result, id issue.DiagnosticID) []string {
		var out []string
		for _, is := range res.Issues {
			if is.MessageID == string(id) {
				out = append(out, is.Diagnostics)
			}
		}
		return out
	}
	for _, version := range strictVersions {
		t.Run(version, func(t *testing.T) {
			one := strictCompare(t, version, patient(mrn))
			if one.HasErrors() || len(about(one, issue.DiagBindingExtensibleNoCoding)) == 0 {
				t.Errorf("one mrn identifier: want the binding warning and no errors:%s", strictDescribe(one.Issues))
			}
			// El máximo 1 es del slice mrn: que falle dice cuál ganó; un system distinto no tiene slice.
			two := strictCompare(t, version, patient(mrn+","+mrn))
			if !slices.ContainsFunc(two.Issues, func(is issue.Issue) bool {
				return is.Severity == issue.SeverityError && strings.Contains(is.Diagnostics, "mrn")
			}) {
				t.Errorf("two mrn identifiers: want an error of slice mrn:%s", strictDescribe(two.Issues))
			}
			other := strictCompare(t, version, patient(`{"system":"urn:tax","value":"1"}`))
			if !other.HasErrors() {
				t.Errorf("an identifier of no slice: want an error:%s", strictDescribe(other.Issues))
			}
		})
	}
}

// Item 5: la clave k15, error en un perfil de tipo y warning en otro, son dos errores en modo estricto, en su orden.
func TestStrictModeKeepsBothSeveritiesOfAKey(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(mutationProbes, "ig", "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("probe definitions: %v (%d files)", err, len(files))
	}
	defs := make([][]byte, len(files))
	for i, f := range files {
		defs[i] = readInstance(t, f)
	}
	build := func(strict bool) *Validator {
		v, err := New(WithVersion("4.0.1"), WithTerminologyAuthority(strictAuthority{}), WithConformanceResources(defs), WithStrictMode(strict))
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	normalValidator, strictOne := build(false), build(true)
	for _, name := range []string{"m15-we", "m15-ew"} {
		t.Run(name, func(t *testing.T) {
			body := string(readInstance(t, mutationProbes, "inst", name+".json"))
			normal := strictResult(t, normalValidator, body)
			strict := strictResult(t, strictOne, body)
			if want := strictPromoted(normal.Issues); !reflect.DeepEqual(strict.Issues, want) {
				t.Errorf("strict:%s\nwant:%s", strictDescribe(strict.Issues), strictDescribe(want))
			}
			count := func(res *issue.Result, severity issue.Severity) (n int) {
				for _, is := range res.Issues {
					if is.Severity == severity && strings.Contains(is.Diagnostics, "k15 text") {
						n++
					}
				}
				return n
			}
			if count(normal, issue.SeverityError) != 1 || count(normal, issue.SeverityWarning) != 1 || count(strict, issue.SeverityError) != 2 {
				t.Errorf("normal:%s\nstrict:%s", strictDescribe(normal.Issues), strictDescribe(strict.Issues))
			}
		})
	}
}

// La invariante sk-1, error en un perfil del recurso y warning en otro, es un solo error en los dos modos
// (constraint.CollapseSeverities): las severidades se suben después de esa regla.
func TestStrictModeKeepsOneErrorPerInvariantOfTheProfiles(t *testing.T) {
	for _, version := range strictVersions {
		t.Run(version, func(t *testing.T) {
			normal := strictCompare(t, version, `{"resourceType":"Patient",`+strictNarrative+`,"active":true,"meta":{"profile":["`+
				cdBase+`strict-rule-warning","`+cdBase+`strict-rule-error"]}}`)
			var got []issue.Severity
			for _, is := range normal.Issues {
				if strings.Contains(is.Diagnostics, "sk-1 text") {
					got = append(got, is.Severity)
				}
			}
			if !slices.Equal(got, []issue.Severity{issue.SeverityError}) {
				t.Errorf("sk-1 reported as %v, want one error:%s", got, strictDescribe(normal.Issues))
			}
			alone := strictCompare(t, version, `{"resourceType":"Patient",`+strictNarrative+`,"active":true,"meta":{"profile":["`+
				cdBase+`strict-rule-warning"]}}`)
			if alone.HasErrors() || alone.WarningCount() != 1 {
				t.Errorf("sk-1 as a warning alone: want one warning:%s", strictDescribe(alone.Issues))
			}
		})
	}
}

// Dos errores idénticos del resultado normal (la cardinalidad que cada perfil raíz pone en el elemento que sostiene un
// recurso, que HL7 informa por perfil: TestNestedCardinalityOnce) siguen siendo dos en modo estricto.
func TestStrictModeKeepsIdenticalIssues(t *testing.T) {
	defs := definitions(t, "acme.nested", "acme.targets")
	build := func(strict bool) *Validator {
		v, err := New(WithVersion("4.0.1"), WithTerminologyAuthority(strictAuthority{}), WithConformanceResources(defs), WithStrictMode(strict))
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	probe := string(readInstance(t, "..", "..", "testdata", "m12-slice-scoping", "probes", "ns_13_two_root_profiles_entry_resource_max0.json"))
	normal, strict := strictResult(t, build(false), probe), strictResult(t, build(true), probe)
	if want := strictPromoted(normal.Issues); !reflect.DeepEqual(strict.Issues, want) {
		t.Errorf("strict:%s\nwant:%s", strictDescribe(strict.Issues), strictDescribe(want))
	}
	var got []string
	for _, is := range strict.Issues {
		if is.MessageID == string(issue.DiagCardinalityMax) {
			got = append(got, string(is.Severity)+" @ "+strings.Join(is.Expression, ","))
		}
	}
	want := []string{"error @ Bundle.entry[0].resource", "error @ Bundle.entry[0].resource"}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// Item 6: el log final cuenta las severidades ya subidas.
func TestStrictModeLogsThePromotedCounts(t *testing.T) {
	v := strictValidator(t, "4.0.1", true)
	var logs bytes.Buffer
	previous := logger.Default()
	logger.SetDefault(logger.New(&logs, logger.LevelInfo))
	t.Cleanup(func() { logger.SetDefault(previous) })

	strictResult(t, v, `{"resourceType":"Patient","active":true}`)
	if got := logs.String(); !strings.Contains(got, ": 1 errors, 0 warnings") {
		t.Errorf("log:\n%s\nwant the final line to count 1 errors, 0 warnings", got)
	}
}

// Item 6: un validador estricto y uno normal a la vez no se afectan.
func TestStrictModeAndNormalModeConcurrently(t *testing.T) {
	const resource = `{"resourceType":"Patient","active":true}`
	modes := []*Validator{strictValidator(t, "4.0.1", false), strictValidator(t, "4.0.1", true)}
	want := []issue.Severity{issue.SeverityWarning, issue.SeverityError}
	var wg sync.WaitGroup
	for range 8 {
		for i, v := range modes {
			wg.Add(1)
			go func() {
				defer wg.Done()
				res, err := v.Validate(context.Background(), []byte(resource))
				if err != nil {
					t.Error(err)
					return
				}
				if len(res.Issues) != 1 || res.Issues[0].Severity != want[i] {
					t.Errorf("mode %d: want one %s:%s", i, want[i], strictDescribe(res.Issues))
				}
			}()
		}
	}
	wg.Wait()
}
