package validator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gofhir/validator/v2/pkg/issue"
)

// Un perfil que se pide y no se puede usar es un error, sin Result (#255; plan 2026-12-28, §2 y §3). Los
// esperados salen de la especificación ($validate, parámetro profile: «SHALL return an error»;
// StructureDefinition.snapshot.element 1..*; references.html#canonical) y de las mediciones de HL7 del plan.

const (
	reqBase     = "http://example.org/StructureDefinition/req-"
	reqOK       = reqBase + "ok"      // 1 exige identifier; 2 exige birthDate
	reqSourced  = reqBase + "sourced" // snapshot publicado: 1 sin pat-1; 2 con pat-1 de source reqSource
	reqSource   = "http://example.org/StructureDefinition/own-source"
	reqMissing  = reqBase + "missing" // no lo tiene nadie
	reqOrphan   = reqBase + "orphan"  // diferencial con una base ausente: sin snapshot posible
	reqShipped  = reqBase + "shipped" // snapshot publicado con la base ausente
	reqEmpty    = reqBase + "empty"   // snapshot sin elementos: exige identifier en el diferencial
	reqPinned   = reqBase + "pinned"  // deriva de reqOK|1
	reqBadPin   = reqBase + "bad-pin" // deriva de reqOK|9, que no está
	reqPatient  = `{"resourceType":"Patient","active":true}`
	reqContact  = `{"resourceType":"Patient","contact":[{"gender":"male"}]}` // incumple pat-1
	reasonNone  = "no definition with its url is loaded"
	reasonOther = "the version it pins is not loaded"
)

var reqVersions = []string{"4.0.1", "4.3.0", "5.0.0"}

// reqElement es un elemento de un diferencial; more agrega sus propiedades.
func reqElement(path string, more map[string]any) map[string]any {
	e := map[string]any{"id": path, "path": path}
	maps.Copy(e, more)
	return e
}

// reqDiff es un perfil de base con solo el diferencial dado.
func reqDiff(fhirVersion, url, version, typ, base string, elements ...map[string]any) map[string]any {
	all := make([]any, 1, 1+len(elements))
	all[0] = reqElement(typ, nil)
	for _, e := range elements {
		all = append(all, e)
	}
	return map[string]any{
		"resourceType": "StructureDefinition", "url": url, "version": version, "name": "P", "status": "active",
		"fhirVersion": fhirVersion, "kind": "resource", "abstract": false, "type": typ, "derivation": "constraint",
		"baseDefinition": base, "differential": map[string]any{"element": all},
	}
}

func reqRequire(fhirVersion, url, version, base, path string) map[string]any {
	return reqDiff(fhirVersion, url, version, "Patient", base, reqElement(path, map[string]any{"min": 1}))
}

func reqJSON(t *testing.T, defs ...map[string]any) [][]byte {
	t.Helper()
	out := make([][]byte, len(defs))
	for i, d := range defs {
		data, err := json.Marshal(d)
		if err != nil {
			t.Fatal(err)
		}
		out[i] = data
	}
	return out
}

// reqPat1 es un perfil de Patient con snapshot publicado, sin la invariante pat-1 del core o, con source, con ese
// source en ella.
func reqPat1(fhirVersion, version, source string) map[string]any {
	core := cdCoreDefinition(fhirVersion, "Patient")
	elements := cdElements(core)
	for _, e := range elements {
		m := e.(map[string]any)
		constraints, ok := m["constraint"].([]any)
		if !ok {
			continue
		}
		m["constraint"] = slices.DeleteFunc(constraints, func(c any) bool {
			if constraint := c.(map[string]any); constraint["key"] == "pat-1" {
				constraint["source"] = source
				return source == ""
			}
			return false
		})
	}
	profile := cdProfile("req-sourced", fhirVersion, core, elements)
	profile["url"], profile["version"] = reqSourced, version
	return profile
}

func reqDefinitions(t *testing.T, v string) [][]byte {
	t.Helper()
	patient := cdCore + "Patient"

	core := cdCoreDefinition(v, "Patient")
	elements := cdElements(core)
	for _, e := range elements {
		if m := e.(map[string]any); m["path"] == "Patient.identifier" {
			m["min"] = 1
		}
	}
	core["url"] = reqBase + "absent"
	shipped := cdProfile("req-shipped", v, core, elements)
	shipped["url"] = reqShipped

	empty := reqRequire(v, reqEmpty, "1", patient, "Patient.identifier")
	empty["snapshot"] = map[string]any{"element": []any{}}

	return reqJSON(t,
		reqPat1(v, "1", ""),
		reqRequire(v, reqOK, "1", patient, "Patient.identifier"),
		reqRequire(v, reqOrphan, "1", reqBase+"absent", "Patient.identifier"),
		shipped,
		empty,
		reqDiff(v, reqPinned, "1", "Patient", reqOK+"|1"),
		reqDiff(v, reqBadPin, "1", "Patient", reqOK+"|9"),
	)
}

var (
	reqMu         sync.Mutex
	reqValidators = map[string]*Validator{}
)

// reqPackages son los paquetes de reqDefinitions; la versión 2 de reqOK va en otro, que un paquete tiene una
// definición por url.
func reqPackages(t *testing.T, version string) []Option {
	t.Helper()
	return []Option{
		WithConformancePackage("req.profiles", "1.0.0", reqDefinitions(t, version)),
		WithConformancePackage("req.profiles", "2.0.0", reqJSON(t,
			reqRequire(version, reqOK, "2", cdCore+"Patient", "Patient.birthDate"),
			reqPat1(version, "2", reqSource))),
	}
}

// reqValidator es el validador compartido de la versión, sin opciones propias.
func reqValidator(t *testing.T, version string) *Validator {
	t.Helper()
	reqMu.Lock()
	defer reqMu.Unlock()
	if v := reqValidators[version]; v != nil {
		return v
	}
	v := reqNew(t, version)
	reqValidators[version] = v
	return v
}

func reqNew(t *testing.T, version string, opts ...Option) *Validator {
	t.Helper()
	v, err := New(slices.Concat([]Option{WithVersion(version)}, reqPackages(t, version), opts)...)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// reqForms son las tres formas de pedir los perfiles.
var reqForms = []struct {
	name string
	ask  func(t *testing.T, version string, profiles []string, strict bool) (*Validator, []ValidateOption)
}{
	{"WithProfile", func(t *testing.T, version string, profiles []string, strict bool) (*Validator, []ValidateOption) {
		opts := make([]Option, 1, 1+len(profiles))
		opts[0] = WithStrictMode(strict)
		for _, p := range profiles {
			opts = append(opts, WithProfile(p))
		}
		return reqNew(t, version, opts...), nil
	}},
	{"ValidateWithProfile", reqPerCall(ValidateWithProfile)},
	{"ValidateWithCanonicalProfile", reqPerCall(ValidateWithCanonicalProfile)},
}

func reqPerCall(option func(string) ValidateOption) func(*testing.T, string, []string, bool) (*Validator, []ValidateOption) {
	return func(t *testing.T, version string, profiles []string, strict bool) (*Validator, []ValidateOption) {
		opts := make([]ValidateOption, 0, len(profiles))
		for _, p := range profiles {
			opts = append(opts, option(p))
		}
		if strict {
			return reqNew(t, version, WithStrictMode(true)), opts
		}
		return reqValidator(t, version), opts
	}
}

func assertRefused(t *testing.T, result *issue.Result, err error, want ...string) {
	t.Helper()
	if !errors.Is(err, ErrRequestedProfile) {
		t.Fatalf("error %v, want ErrRequestedProfile", err)
	}
	if result != nil {
		t.Error("a result is returned with the error")
	}
	for _, w := range want {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("error %q does not contain %q", err, w)
		}
	}
}

func TestUnusableRequestedProfile(t *testing.T) {
	declared := `{"resourceType":"Patient","meta":{"profile":["` + reqMissing + `"]}}`
	cases := []struct {
		name, resource string
		profiles       []string
		opts           []ValidateOption
		want           []string
		strict         bool
	}{
		{name: "missing", resource: reqPatient, profiles: []string{reqMissing}, want: []string{reqMissing, reasonNone}},
		{name: "another version", resource: reqPatient, profiles: []string{reqOK + "|9"}, want: []string{reqOK + "|9", reasonOther}},
		{name: "one exists and one does not", resource: reqPatient, profiles: []string{reqOK, reqMissing}, want: []string{reqMissing}},
		{name: "every failure is named", resource: reqPatient, profiles: []string{reqMissing, reqOK + "|9", reqOrphan},
			want: []string{reqMissing, reqOK + "|9", reqOrphan, "not found"}},
		{name: "no possible snapshot", resource: reqPatient, profiles: []string{reqOrphan}, want: []string{reqOrphan, "not found"}},
		{name: "pinned base that is not there", resource: reqPatient, profiles: []string{reqBadPin}, want: []string{reqBadPin, reqOK + "|9"}},
		{name: "invalid JSON", resource: `{"resourceType":`, profiles: []string{reqMissing}, want: []string{reqMissing}},
		{name: "no resourceType", resource: `{}`, profiles: []string{reqMissing}, want: []string{reqMissing}},
		{name: "unknown resourceType", resource: `{"resourceType":"NoSuchType"}`, profiles: []string{reqMissing}, want: []string{reqMissing}},
		{name: "delete", resource: reqPatient, profiles: []string{reqMissing},
			opts: []ValidateOption{ValidateWithMode(ValidateModeDelete)}, want: []string{reqMissing}},
		{name: "also declared", resource: declared, profiles: []string{reqMissing}, want: []string{reqMissing}},
		{name: "strict", resource: reqPatient, profiles: []string{reqMissing}, want: []string{reqMissing}, strict: true},
	}
	for _, version := range reqVersions {
		for _, form := range reqForms {
			for _, c := range cases {
				t.Run(version+"/"+form.name+"/"+c.name, func(t *testing.T) {
					v, opts := form.ask(t, version, c.profiles, c.strict)
					opts = append(opts, c.opts...)
					result, err := v.Validate(context.Background(), []byte(c.resource), opts...)
					assertRefused(t, result, err, c.want...)
					assertRefused(t, nil, v.CheckProfiles(context.Background(), opts...), c.want...)
				})
			}
		}
	}
}

// La comprobación usa las mismas funciones que la validación: lo que se puede usar no se rechaza y aplica sus reglas.
func TestUsableRequestedProfile(t *testing.T) {
	cases := []struct {
		name, profile string
		want, not     string // elementos que un error nombra, y que ninguno nombra
	}{
		{name: "differential", profile: reqOK + "|1", want: "Patient.identifier", not: "Patient.birthDate"},
		{name: "latest version", profile: reqOK, want: "Patient.birthDate", not: "Patient.identifier"},
		{name: "published snapshot with an absent base", profile: reqShipped, want: "Patient.identifier"},
		{name: "snapshot with no elements", profile: reqEmpty, want: "Patient.identifier"},
		{name: "pinned base", profile: reqPinned, want: "Patient.identifier", not: "Patient.birthDate"},
	}
	for _, version := range reqVersions {
		for _, form := range reqForms {
			for _, c := range cases {
				t.Run(version+"/"+form.name+"/"+c.name, func(t *testing.T) {
					v, opts := form.ask(t, version, []string{c.profile}, false)
					if err := v.CheckProfiles(context.Background(), opts...); err != nil {
						t.Fatal(err)
					}
					result, err := v.Validate(context.Background(), []byte(reqPatient), opts...)
					if err != nil {
						t.Fatal(err)
					}
					if !reqErrorAbout(result, c.want) {
						t.Errorf("no error about %s:%s", c.want, strictDescribe(result.Issues))
					}
					if c.not != "" && reqErrorAbout(result, c.not) {
						t.Errorf("an error about %s:%s", c.not, strictDescribe(result.Issues))
					}
				})
			}
		}
	}
}

func reqErrorAbout(result *issue.Result, text string) bool {
	return slices.ContainsFunc(result.Issues, func(is issue.Issue) bool {
		return is.Severity == issue.SeverityError && strings.Contains(is.Diagnostics, text)
	})
}

func TestCheckProfilesWithNothingToCheck(t *testing.T) {
	v := reqValidator(t, "4.0.1")
	if err := v.CheckProfiles(context.Background()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := v.CheckProfiles(ctx, ValidateWithProfile(reqOK)); !errors.Is(err, context.Canceled) {
		t.Errorf("error %v, want context.Canceled", err)
	}
}

// meta.profile no cambia: warning si no existe, issue de error si no tiene snapshot.
func TestDeclaredProfileUnchanged(t *testing.T) {
	for _, version := range reqVersions {
		for _, c := range []struct {
			name, profile string
			severity      issue.Severity
			id            issue.DiagnosticID
		}{
			{"missing", reqMissing, issue.SeverityWarning, issue.DiagProfileNotFound},
			{"another version", reqOK + "|9", issue.SeverityWarning, issue.DiagProfileNotFound},
			{"no possible snapshot", reqOrphan, issue.SeverityError, issue.DiagProfileSnapshotFailed},
		} {
			t.Run(version+"/"+c.name, func(t *testing.T) {
				resource := `{"resourceType":"Patient","meta":{"profile":["` + c.profile + `"]}}`
				v := reqValidator(t, version)
				result, err := v.Validate(context.Background(), []byte(resource))
				if err != nil {
					t.Fatal(err)
				}
				if !slices.ContainsFunc(result.Issues, func(is issue.Issue) bool {
					return is.Severity == c.severity && is.MessageID == string(c.id)
				}) {
					t.Errorf("no %s %s:%s", c.severity, c.id, strictDescribe(result.Issues))
				}
			})
		}
	}
}

// «Pedido expresamente» es la definición pedida, no su url: se ve en el source de pat-1, que HL7 toma del snapshot del
// perfil cuando se lo pide y de la definición del tipo cuando solo se lo declara (ver constraint_source_test.go).
func TestExplicitIsTheDefinitionRequested(t *testing.T) {
	for _, version := range reqVersions {
		for _, c := range []struct {
			name, requested, declared string
			own                       bool // pat-1 nombra el source del perfil
		}{
			{"another version declared", reqSourced + "|1", reqSourced + "|2", false},
			{"that version requested", reqSourced + "|2", reqSourced + "|2", true},
		} {
			t.Run(version+"/"+c.name, func(t *testing.T) {
				resource := strings.Replace(reqContact, `"resourceType":"Patient",`,
					`"resourceType":"Patient","meta":{"profile":["`+c.declared+`"]},`, 1)
				result, err := reqValidator(t, version).Validate(context.Background(), []byte(resource),
					ValidateWithCanonicalProfile(c.requested))
				if err != nil {
					t.Fatal(err)
				}
				var got []string
				for _, is := range result.Issues {
					if strings.Contains(is.Diagnostics, "pat-1:") {
						got = append(got, is.Diagnostics)
					}
				}
				if len(got) != 1 || strings.Contains(got[0], "(defined in "+reqSource+")") != c.own {
					t.Errorf("pat-1: %q, want one report naming %s: %v", got, reqSource, c.own)
				}
			})
		}
	}
}

// El perfil se pide para el recurso validado: uno contenido que declara el mismo tiene su propia pasada contra su tipo. HL7
// 7.0.10 informa pat-1 con el source del perfil en Patient.contact[0] y sin él en el contenido (R4 y R5, -profile reqSourced|2).
func TestContainedResourceIsNotTheOneRequested(t *testing.T) {
	const resource = `{"resourceType":"Patient","contact":[{"gender":"male"}],"link":[{"other":{"reference":"#c"},"type":"seealso"}],` +
		`"contained":[{"resourceType":"Patient","id":"c","meta":{"profile":["` + reqSourced + `|2"]},"contact":[{"gender":"male"}]}]}`
	for _, version := range reqVersions {
		t.Run(version, func(t *testing.T) {
			result, err := reqValidator(t, version).Validate(context.Background(), []byte(resource), ValidateWithProfile(reqSourced+"|2"))
			if err != nil {
				t.Fatal(err)
			}
			got := map[string]bool{} // por ruta, si pat-1 nombra el source del perfil
			for _, is := range result.Issues {
				if strings.Contains(is.Diagnostics, "pat-1:") {
					got[strings.Join(is.Expression, ",")] = strings.Contains(is.Diagnostics, "(defined in "+reqSource+")")
				}
			}
			if want := map[string]bool{"Patient.contact[0]": true, "Patient.contained[0].contact[0]": false}; !maps.Equal(got, want) {
				t.Errorf("pat-1 reports %v, want %v", got, want)
			}
		})
	}
}

// reqIGs son los paquetes de las IG: una en dos releases, una solo de terminología, una sin perfiles de Patient y una
// con un perfil sin snapshot posible.
func reqIGs(t *testing.T, version string) []Option {
	t.Helper()
	patient := cdCore + "Patient"
	valueSet := []byte(`{"resourceType":"ValueSet","url":"http://example.org/ValueSet/req","status":"active"}`)
	url := reqBase + "ig"
	return []Option{
		WithConformancePackage("req.ig", "1.0.0", reqJSON(t, reqRequire(version, url, "1", patient, "Patient.identifier"))),
		WithConformancePackage("req.ig", "2.0.0", reqJSON(t, reqRequire(version, url, "2", patient, "Patient.birthDate"))),
		WithConformancePackage("req.terms", "1.0.0", [][]byte{valueSet}),
		WithConformancePackage("req.other", "1.0.0", reqJSON(t,
			reqDiff(version, reqBase+"obs", "1", "Observation", cdCore+"Observation"))),
		WithConformancePackage("req.broken", "1.0.0", reqJSON(t,
			reqRequire(version, reqBase+"ig-orphan", "1", reqBase+"absent", "Patient.identifier"))),
	}
}

func TestRequestedIG(t *testing.T) {
	for _, version := range reqVersions {
		v := reqNew(t, version, reqIGs(t, version)...)
		validate := func(t *testing.T, ig string) (*issue.Result, error) {
			t.Helper()
			return v.Validate(context.Background(), []byte(reqPatient), ValidateWithIG(ig))
		}
		check := func(ig string) error { return v.CheckProfiles(context.Background(), ValidateWithIG(ig)) }
		valid := func(t *testing.T, ig string) *issue.Result {
			t.Helper()
			if err := check(ig); err != nil {
				t.Fatal(err)
			}
			result, err := validate(t, ig)
			if err != nil {
				t.Fatal(err)
			}
			return result
		}

		for _, ig := range []string{"req.absent#1.0.0", "req.ig#9.0.0", "req.ig"} {
			t.Run(version+"/not loaded "+ig, func(t *testing.T) {
				result, err := validate(t, ig)
				assertRefused(t, result, err, ig, "not loaded")
				assertRefused(t, nil, check(ig), ig)
			})
		}
		t.Run(version+"/no profiles", func(t *testing.T) {
			result := valid(t, "req.terms#1.0.0")
			if result.WarningCount() == 0 || !slices.ContainsFunc(result.Issues, func(is issue.Issue) bool {
				return is.Diagnostics == "No profiles found for IG package 'req.terms#1.0.0'"
			}) {
				t.Errorf("no warning:%s", strictDescribe(result.Issues))
			}
		})
		t.Run(version+"/no profiles of the type", func(t *testing.T) {
			result := valid(t, "req.other#1.0.0")
			if result.HasErrors() || result.Stats.IsCustomProfile {
				t.Errorf("want the base type only:%s", strictDescribe(result.Issues))
			}
		})
		t.Run(version+"/profile with no snapshot", func(t *testing.T) {
			if err := check("req.broken#1.0.0"); err != nil {
				t.Fatalf("the resource type is not known yet: %v", err)
			}
			for _, mode := range []ValidateMode{ValidateModeNone, ValidateModeCreate, ValidateModeUpdate, ValidateModeDelete} {
				result, err := v.Validate(context.Background(), []byte(`{"resourceType":"Patient","id":"x"}`),
					ValidateWithIG("req.broken#1.0.0"), ValidateWithMode(mode))
				assertRefused(t, result, err, reqBase+"ig-orphan")
			}
		})
		t.Run(version+"/the older of two versions", func(t *testing.T) {
			result := valid(t, "req.ig#1.0.0")
			if !reqErrorAbout(result, "Patient.identifier") || reqErrorAbout(result, "Patient.birthDate") {
				t.Errorf("want only the rule of 1.0.0:%s", strictDescribe(result.Issues))
			}
		})
	}
}

// reqResolver entrega defs, por url; failure hace fallar la consulta, y cancel la cancela.
type reqResolver struct {
	mu      sync.Mutex
	defs    map[string][]byte
	failure error
	cancel  context.CancelFunc
}

func (r *reqResolver) ResolveProfile(ctx context.Context, url, _ string) ([]byte, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cancel != nil {
		r.cancel()
		return nil, ctx.Err()
	}
	if r.failure != nil {
		return nil, r.failure
	}
	return r.defs[url], nil
}

func (r *reqResolver) fail(err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.failure = err
}

var errDown = errors.New("conformance store is down")

func TestRequestedProfileFromResolver(t *testing.T) {
	for _, version := range reqVersions {
		t.Run(version, func(t *testing.T) {
			const url = reqBase + "remote"
			resolver := &reqResolver{defs: map[string][]byte{}}
			v := reqNew(t, version, WithProfileResolver(resolver))
			ask := ValidateWithProfile(url)

			resolver.fail(errDown)
			result, err := v.Validate(context.Background(), []byte(reqPatient), ask)
			assertRefused(t, result, err, url, errDown.Error())
			if !errors.Is(err, errDown) {
				t.Errorf("the cause is lost: %v", err)
			}

			resolver.fail(nil)
			result, err = v.Validate(context.Background(), []byte(reqPatient), ask)
			assertRefused(t, result, err, url, reasonNone)
			if errors.Is(err, errDown) {
				t.Errorf("a cause with no failure: %v", err)
			}

			ctx, cancel := context.WithCancel(context.Background())
			resolver.mu.Lock()
			resolver.cancel = cancel
			resolver.mu.Unlock()
			err = v.CheckProfiles(ctx, ask)
			assertRefused(t, nil, err, url)
			if !errors.Is(err, context.Canceled) {
				t.Errorf("canceled during the lookup: %v", err)
			}
			if _, err := v.Validate(ctx, []byte(reqPatient), ask); !errors.Is(err, context.Canceled) {
				t.Errorf("canceled before: %v", err)
			}

			resolver.mu.Lock()
			resolver.cancel = nil
			resolver.defs[url] = reqJSON(t, reqRequire(version, url, "1", cdCore+"Patient", "Patient.identifier"))[0]
			resolver.mu.Unlock()
			result, err = v.Validate(context.Background(), []byte(reqPatient), ask)
			if err != nil {
				t.Fatal(err)
			}
			if !reqErrorAbout(result, "Patient.identifier") {
				t.Errorf("the profile is not applied:%s", strictDescribe(result.Issues))
			}
		})
	}
}

// onceDown falla en la primera consulta y después no tiene nada.
type onceDown struct{ calls atomic.Int32 }

func (r *onceDown) ResolveProfile(context.Context, string, string) ([]byte, error) {
	if r.calls.Add(1) == 1 {
		return nil, errDown
	}
	return nil, nil
}

// La causa que se informa es la de la consulta que hizo falta, aunque una posterior no falle.
func TestFirstResolverFailureIsTheCause(t *testing.T) {
	v := reqNew(t, "4.0.1", WithProfileResolver(&onceDown{}))
	if err := v.CheckProfiles(context.Background(), ValidateWithProfile(reqOrphan)); !errors.Is(err, errDown) {
		t.Errorf("the cause is lost: %v", err)
	}
}

// Una caída del resolvedor no deja guardado un snapshot sin las reglas de la base o del perfil de un tipo.
func TestResolverOutageKeepsNoWeakerSnapshot(t *testing.T) {
	const (
		profile = reqBase + "outage"
		remote  = reqBase + "outage-remote"
		withID  = `{"resourceType":"Patient","identifier":[{"value":"1"}]}`
	)
	for _, version := range reqVersions {
		identifierType := []any{map[string]any{"code": "Identifier", "profile": []any{remote}}}
		identifierProfile := reqDiff(version, remote, "1", "Identifier", cdCore+"Identifier",
			reqElement("Identifier.system", map[string]any{"min": 1}))
		identifierProfile["kind"] = "complex-type"
		baseProfile := reqRequire(version, remote, "1", cdCore+"Patient", "Patient.identifier")

		for _, c := range []struct {
			name          string
			local, remote map[string]any
			want          string // la regla que viene de lo que entrega el resolvedor
		}{
			{"base", reqDiff(version, profile, "1", "Patient", remote), baseProfile, "Patient.birthDate"},
			{"profile of a type", reqDiff(version, profile, "1", "Patient", cdCore+"Patient",
				reqElement("Patient.identifier", map[string]any{"type": identifierType})), identifierProfile, "system"},
			{"element under a profile of a type", reqDiff(version, profile, "1", "Patient", cdCore+"Patient",
				// Con min y max propios, el perfil del tipo solo se consulta para los hijos.
				reqElement("Patient.identifier", map[string]any{"type": identifierType, "min": 0, "max": "*"}),
				reqElement("Patient.identifier.value", map[string]any{"min": 1})), identifierProfile, "system"},
		} {
			t.Run(version+"/"+c.name, func(t *testing.T) {
				want, resource := c.want, withID
				if c.name == "base" {
					c.remote["differential"] = map[string]any{"element": []any{reqElement("Patient", nil),
						reqElement("Patient.birthDate", map[string]any{"min": 1})}}
					resource = reqPatient
				}
				resolver := &reqResolver{defs: map[string][]byte{remote: reqJSON(t, c.remote)[0]}, failure: errDown}
				v := reqNew(t, version, WithProfileResolver(resolver),
					WithConformancePackage("req.local", "1.0.0", reqJSON(t, c.local)))
				ask := ValidateWithProfile(profile)

				result, err := v.Validate(context.Background(), []byte(resource), ask)
				assertRefused(t, result, err, profile)
				if !errors.Is(err, errDown) {
					t.Errorf("the cause is lost: %v", err)
				}

				resolver.fail(nil)
				var wg sync.WaitGroup
				for range 4 {
					wg.Go(func() {
						result, err := v.Validate(context.Background(), []byte(resource), ask)
						if err != nil {
							t.Error(err)
							return
						}
						if !reqErrorAbout(result, want) {
							t.Errorf("the rule about %s is not applied:%s", want, strictDescribe(result.Issues))
						}
					})
				}
				wg.Wait()
			})
		}
	}
}

// Un resolvedor que no tiene el perfil de un tipo (nil, nil) no es una falla: el perfil se usa como hasta ahora.
func TestResolverWithoutTypeProfile(t *testing.T) {
	const profile = reqBase + "no-type-profile"
	local := reqDiff("4.0.1", profile, "1", "Patient", cdCore+"Patient",
		reqElement("Patient.identifier", map[string]any{"min": 1,
			"type": []any{map[string]any{"code": "Identifier", "profile": []any{reqMissing}}}}),
		reqElement("Patient.identifier.value", map[string]any{"min": 1}))
	v := reqNew(t, "4.0.1", WithProfileResolver(&reqResolver{}),
		WithConformancePackage("req.local", "1.0.0", reqJSON(t, local)))
	result, err := v.Validate(context.Background(), []byte(`{"resourceType":"Patient","identifier":[{"system":"urn:x"}]}`), ValidateWithProfile(profile))
	if err != nil {
		t.Fatal(err)
	}
	if !reqErrorAbout(result, "Patient.identifier[0].value") && !reqErrorAbout(result, "Patient.identifier.value") {
		t.Errorf("the profile is not applied:%s", strictDescribe(result.Issues))
	}
}

const (
	recType     = "Recursive"
	recAncestor = reqBase + "recursive"
	recMiddle   = reqBase + "middle"
	recChild    = reqBase + "child"
)

// recursiveDefinitions son un perfil (recChild) de otro con snapshot publicado (recMiddle), y la base de este, que
// define el tipo: la regla del perfil sobre next.flag la necesita.
func recursiveDefinitions(version string) (ancestor, middle, child map[string]any) {
	one := func(code string) map[string]any {
		return map[string]any{"min": 0, "max": "1", "type": []any{map[string]any{"code": code}}}
	}
	snapshot := map[string]any{"element": []any{reqElement(recType, map[string]any{"min": 0, "max": "*"}),
		reqElement(recType+".next", one(recType)), reqElement(recType+".flag", one("boolean"))}}
	ancestor = reqDiff(version, recAncestor, "1", recType, cdCore+"Element")
	ancestor["derivation"], ancestor["snapshot"] = "specialization", snapshot
	middle = reqDiff(version, recMiddle, "1", recType, recAncestor+"|1")
	middle["snapshot"] = snapshot
	child = reqDiff(version, recChild, "1", recType, recMiddle, reqElement(recType+".next.flag", map[string]any{"min": 1}))
	for _, def := range []map[string]any{ancestor, middle, child} {
		def["kind"] = "complex-type"
	}
	return ancestor, middle, child
}

// recursiveRule comprueba que el snapshot de recChild tenga su regla.
func recursiveRule(t *testing.T, v *Validator) {
	t.Helper()
	sd := v.registry.GetByURL(recChild)
	if e := sd.Tree().ByID(recType + ".next.flag"); e == nil || e.Def.Min != 1 {
		t.Errorf("the rule is lost: %v", sd.SnapshotNotes())
	}
}

// La base que define el tipo solo la entrega el resolvedor: la regla sobre un elemento de ese tipo no se pierde, y
// mientras el resolvedor falla el perfil no se puede usar.
func TestAncestorOfAPublishedSnapshot(t *testing.T) {
	for _, version := range reqVersions {
		t.Run(version, func(t *testing.T) {
			ancestor, middle, child := recursiveDefinitions(version)
			resolver := &reqResolver{defs: map[string][]byte{recAncestor: reqJSON(t, ancestor)[0]}, failure: errDown}
			v := reqNew(t, version, WithProfileResolver(resolver),
				WithConformancePackage("req.recursive", "1.0.0", reqJSON(t, middle, child)))
			ask := ValidateWithProfile(recChild)
			if err := v.CheckProfiles(context.Background(), ask); !errors.Is(err, ErrRequestedProfile) || !errors.Is(err, errDown) {
				t.Errorf("while the resolver fails: %v", err)
			}
			resolver.fail(nil)
			if err := v.CheckProfiles(context.Background(), ask); err != nil {
				t.Fatal(err)
			}
			recursiveRule(t, v)
		})
	}
}

// generatingResolver genera otros snapshots del mismo validador, en paralelo, antes de entregar una definición; con
// fresh, no les pasa el contexto que recibió.
type generatingResolver struct {
	v     *Validator
	def   []byte
	fresh bool
}

func (r *generatingResolver) ResolveProfile(ctx context.Context, url, _ string) ([]byte, error) {
	if url != recAncestor {
		return nil, nil
	}
	if r.fresh {
		ctx = context.Background()
	}
	errs := make(chan error, 2)
	for _, version := range []string{"1", "2"} {
		go func() { errs <- r.v.registry.EnsureSnapshot(ctx, r.v.registry.GetByCanonical(reqOK, version)) }()
	}
	return r.def, errors.Join(<-errs, <-errs)
}

// Las bases se consultan sin el lock de generar snapshots: un resolvedor que usa el mismo validador ni se bloquea ni
// corre en paralelo con la generación (con -race).
func TestResolverThatGeneratesSnapshots(t *testing.T) {
	for _, version := range reqVersions {
		for _, fresh := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/fresh=%t", version, fresh), func(t *testing.T) {
				ancestor, middle, child := recursiveDefinitions(version)
				resolver := &generatingResolver{def: reqJSON(t, ancestor)[0], fresh: fresh}
				v := reqNew(t, version, WithProfileResolver(resolver),
					WithConformancePackage("req.recursive", "1.0.0", reqJSON(t, middle, child)))
				resolver.v = v
				done := make(chan error, 1)
				go func() { done <- v.CheckProfiles(context.Background(), ValidateWithProfile(recChild)) }()
				select {
				case err := <-done:
					if err != nil {
						t.Fatal(err)
					}
				case <-time.After(20 * time.Second):
					t.Fatal("deadlock")
				}
				recursiveRule(t, v)
			})
		}
	}
}

// Un perfil declarado cuya base tiene snapshot publicado no necesita las bases de esta: una caída del resolvedor al
// consultarlas no impide aplicarlo. Pedido, no se sabe si las necesita, y se informa la causa.
func TestOutageOfAnAncestorNotNeeded(t *testing.T) {
	const profile = reqBase + "of-shipped"
	for _, version := range reqVersions {
		t.Run(version, func(t *testing.T) {
			v := reqNew(t, version, WithProfileResolver(&reqResolver{failure: errDown}),
				WithConformancePackage("req.local", "1.0.0", reqJSON(t, reqRequire(version, profile, "1", reqShipped, "Patient.birthDate"))))
			err := v.CheckProfiles(context.Background(), ValidateWithProfile(profile))
			assertRefused(t, nil, err, profile)
			if !errors.Is(err, errDown) {
				t.Errorf("the cause is lost: %v", err)
			}
			if err := v.CheckProfiles(context.Background(), ValidateWithProfile(reqShipped)); err != nil {
				t.Errorf("a published snapshot needs none of its bases: %v", err)
			}
			result, err := v.Validate(context.Background(), []byte(`{"resourceType":"Patient","meta":{"profile":["`+profile+`"]}}`))
			if err != nil {
				t.Fatal(err)
			}
			if !reqErrorAbout(result, "Patient.birthDate") || reqErrorAbout(result, "napshot") {
				t.Errorf("the declared profile is not applied:%s", strictDescribe(result.Issues))
			}
		})
	}
}

// Una cancelación durante la carga de las bases de un perfil con snapshot publicado también se informa.
func TestCanceledWhileLoadingTheBases(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	v := reqNew(t, "4.0.1", WithProfileResolver(&reqResolver{cancel: cancel}))
	if err := v.CheckProfiles(ctx, ValidateWithProfile(reqShipped)); !errors.Is(err, context.Canceled) {
		t.Errorf("error %v, want the cancellation", err)
	}
}
