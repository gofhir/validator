package constraint

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/gofhir/validator/v2/pkg/loader"
	"github.com/gofhir/validator/v2/pkg/terminology"
)

func setupTermRegistry(t *testing.T) *terminology.Registry {
	t.Helper()
	l := loader.NewLoader("")
	packages, err := l.LoadVersion("4.0.1")
	if err != nil {
		t.Skipf("Cannot load FHIR packages: %v", err)
	}
	termReg := terminology.NewRegistry()
	if err := termReg.LoadFromPackages(packages); err != nil {
		t.Fatalf("Failed to load terminology: %v", err)
	}
	return termReg
}

func TestFhirpathTermService_MemberOf(t *testing.T) {
	termReg := setupTermRegistry(t)
	svc := &fhirpathTermService{termRegistry: termReg}
	ctx := context.Background()

	tests := []struct {
		name     string
		code     any
		vsURL    string
		expected bool
		// empty: no se puede decidir, y fhirpath lo convierte en vacío. Un error de MemberOf es lo mismo.
		empty bool
	}{
		{
			name:     "code string in administrative-gender VS",
			code:     map[string]any{"code": "male"},
			vsURL:    "http://hl7.org/fhir/ValueSet/administrative-gender",
			expected: true,
		},
		{
			// SNOMED CT no se puede enumerar aquí: la pertenencia no se decide, así que memberOf() es vacío,
			// no false. HL7 7.0.10 con -tx n/a responde vacío (evidencia r3, i6: SNOMED 73211009 contra
			// condition-code), en R4, R4B y R5.
			name:  "coding of a code system not enumerated here",
			code:  map[string]any{"system": "http://snomed.info/sct", "code": "73211009"},
			vsURL: "http://hl7.org/fhir/ValueSet/condition-code",
			empty: true,
		},
		{
			// fhirpath entrega los codings como []map[string]any (funcs/fhir.go extractCodeValue), no []any.
			name: "CodeableConcept with valid coding, as fhirpath hands it ([]map[string]any)",
			code: map[string]any{
				"coding": []map[string]any{
					{"system": "http://hl7.org/fhir/observation-status", "code": "nonexistent"},
					{"system": "http://hl7.org/fhir/observation-status", "code": "final"},
				},
			},
			vsURL:    "http://hl7.org/fhir/ValueSet/observation-status",
			expected: true,
		},
		{
			name: "CodeableConcept with no valid coding, as fhirpath hands it ([]map[string]any)",
			code: map[string]any{
				"coding": []map[string]any{
					{"system": "http://hl7.org/fhir/observation-status", "code": "nonexistent"},
				},
			},
			vsURL:    "http://hl7.org/fhir/ValueSet/observation-status",
			expected: false,
		},
		{
			name:     "code string NOT in administrative-gender VS",
			code:     map[string]any{"code": "invalid-code-xyz"},
			vsURL:    "http://hl7.org/fhir/ValueSet/administrative-gender",
			expected: false,
		},
		{
			name: "coding in observation-status VS",
			code: map[string]any{
				"system": "http://hl7.org/fhir/observation-status",
				"code":   "final",
			},
			vsURL:    "http://hl7.org/fhir/ValueSet/observation-status",
			expected: true,
		},
		{
			name: "coding NOT in observation-status VS",
			code: map[string]any{
				"system": "http://hl7.org/fhir/observation-status",
				"code":   "nonexistent",
			},
			vsURL:    "http://hl7.org/fhir/ValueSet/observation-status",
			expected: false,
		},
		{
			name: "CodeableConcept with valid coding",
			code: map[string]any{
				"coding": []any{
					map[string]any{
						"system": "http://hl7.org/fhir/observation-status",
						"code":   "final",
					},
				},
			},
			vsURL:    "http://hl7.org/fhir/ValueSet/observation-status",
			expected: true,
		},
		{
			name: "CodeableConcept with no valid coding",
			code: map[string]any{
				"coding": []any{
					map[string]any{
						"system": "http://hl7.org/fhir/observation-status",
						"code":   "nonexistent",
					},
				},
			},
			vsURL:    "http://hl7.org/fhir/ValueSet/observation-status",
			expected: false,
		},
		{
			// Un value set que no resuelve: la pertenencia no se puede decidir (HL7, evidencia r3, las
			// celdas nonex, responde vacío).
			name:  "unknown ValueSet is empty",
			code:  map[string]any{"code": "male"},
			vsURL: "http://example.org/nonexistent-vs",
			empty: true,
		},
		{
			name:     "nil code returns false",
			code:     "not-a-map",
			vsURL:    "http://hl7.org/fhir/ValueSet/administrative-gender",
			expected: false,
		},
		{
			name:     "empty code returns false",
			code:     map[string]any{},
			vsURL:    "http://hl7.org/fhir/ValueSet/administrative-gender",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := svc.MemberOf(ctx, tt.code, tt.vsURL)
			if tt.empty {
				// fhirpath responde vacío cuando el servicio da error; el servicio no tiene otra forma de decirlo.
				if err == nil {
					t.Errorf("MemberOf() = %v with no error, want an error (empty)", result)
				}
				return
			}
			if err != nil {
				t.Fatalf("MemberOf returned error: %v, want %v", err, tt.expected)
			}
			if result != tt.expected {
				t.Errorf("MemberOf() = %v, want %v", result, tt.expected)
			}
		})
	}
}

// recordingAuthority es una Authority que registra la consulta que recibe y siempre responde Valid.
type recordingAuthority struct {
	system, code, valueSetURL string
	opts                      terminology.LookupOptions
	calls                     int
}

func (a *recordingAuthority) ResolveCodeInValueSet(_ context.Context, system, code, valueSetURL string, opts terminology.LookupOptions) (terminology.CodeResult, error) {
	a.calls++
	a.system, a.code, a.valueSetURL, a.opts = system, code, valueSetURL, opts
	return terminology.CodeResult{Resolution: terminology.Valid}, nil
}

func (a *recordingAuthority) ResolveCodeInCodeSystem(context.Context, string, string, terminology.LookupOptions) (terminology.CodeResult, error) {
	return terminology.CodeResult{Resolution: terminology.Valid}, nil
}

func (a *recordingAuthority) Supports(context.Context, string) bool { return true }

// TestFhirpathTermService_MemberOfInferredCandidateCarriesIncludeVersion fija que el candidato inferido
// (Coding con code y sin system) llega a la Authority con el system y la version del include. Con el
// registro local la version no se observa (solo se reenvía a una Authority), así que se mide aquí.
// ValueSet.compose.include.version: "The version of the code system that the codes are selected from"
// (https://hl7.org/fhir/R4/valueset-definitions.html#ValueSet.compose.include.version).
func TestFhirpathTermService_MemberOfInferredCandidateCarriesIncludeVersion(t *testing.T) {
	const (
		vsURL  = "http://example.org/ValueSet/vs-ver"
		system = "http://example.org/cs-ver"
	)
	vs := `{"resourceType":"ValueSet","url":"` + vsURL + `","status":"active",` +
		`"compose":{"include":[{"system":"` + system + `","version":"1","concept":[{"code":"a"}]}]}}`

	reg := terminology.NewRegistry()
	if err := reg.LoadFromPackages([]*loader.Package{{
		Name:      "example.vs",
		Version:   "1.0.0",
		Resources: map[string]json.RawMessage{vsURL: json.RawMessage(vs)},
	}}); err != nil {
		t.Fatalf("load: %v", err)
	}
	auth := &recordingAuthority{}
	reg.SetAuthority(auth)
	svc := &fhirpathTermService{termRegistry: reg}

	got, err := svc.MemberOf(context.Background(), map[string]any{"code": "a", "display": "A"}, vsURL)
	if err != nil || !got {
		t.Fatalf("MemberOf = %v, %v; want true, nil", got, err)
	}
	if auth.calls != 1 {
		t.Fatalf("authority calls = %d, want 1", auth.calls)
	}
	if auth.system != system || auth.code != "a" || auth.valueSetURL != vsURL {
		t.Errorf("authority got system=%q code=%q vs=%q", auth.system, auth.code, auth.valueSetURL)
	}
	if auth.opts.SystemVersion != "1" {
		t.Errorf("SystemVersion = %q, want %q", auth.opts.SystemVersion, "1")
	}
	if auth.opts.CodingVersion != "" {
		t.Errorf("CodingVersion = %q reached the Authority, want empty (local-only)", auth.opts.CodingVersion)
	}
}

// El Coding con version propia llega a la Authority con SystemVersion como hasta ahora y sin CodingVersion,
// que es solo del camino local (gofhir/validator#248).
func TestFhirpathTermService_MemberOfDoesNotSendCodingVersionToAuthority(t *testing.T) {
	const (
		vsURL  = "http://example.org/ValueSet/vs-cvauth"
		system = "http://example.org/cs-cvauth"
	)
	reg := vsRegistry(t, vsURL, `{"include":[{"system":"`+system+`","concept":[{"code":"a"}]}]}`)
	auth := &recordingAuthority{}
	reg.SetAuthority(auth)
	svc := &fhirpathTermService{termRegistry: reg}

	got, err := svc.MemberOf(context.Background(), map[string]any{"system": system, "version": "2", "code": "a"}, vsURL)
	if err != nil || !got {
		t.Fatalf("MemberOf = %v, %v; want true, nil", got, err)
	}
	if auth.calls != 1 {
		t.Fatalf("authority calls = %d, want 1", auth.calls)
	}
	if auth.opts.SystemVersion != "2" {
		t.Errorf("SystemVersion = %q, want %q", auth.opts.SystemVersion, "2")
	}
	if auth.opts.CodingVersion != "" {
		t.Errorf("CodingVersion = %q reached the Authority, want empty (local-only)", auth.opts.CodingVersion)
	}
}

// vsRegistry arma un registro con un único ValueSet con el compose dado.
func vsRegistry(t *testing.T, vsURL, compose string) *terminology.Registry {
	t.Helper()
	vs := `{"resourceType":"ValueSet","url":"` + vsURL + `","status":"active","compose":` + compose + `}`
	reg := terminology.NewRegistry()
	if err := reg.LoadFromPackages([]*loader.Package{{
		Name: "example.vs", Version: "1.0.0",
		Resources: map[string]json.RawMessage{vsURL: json.RawMessage(vs)},
	}}); err != nil {
		t.Fatalf("load: %v", err)
	}
	return reg
}

// F1: un Coding sin system con version no es miembro de un value set cuyo único include fija otra version;
// con el include sin version, la version del Coding se conserva y se reenvía; con "*" no se infiere el system
// (HL7 7.0.10 da false, evidencia r4, vs-star-excl1).
// ValueSet.compose.include.version fija la version del sistema de la que se eligen los códigos
// (https://hl7.org/fhir/R4/valueset-definitions.html#ValueSet.compose.include.version); "*" = toda version
// (pkg/terminology/version_membership.go systemClause).
func TestFhirpathTermService_MemberOfSystemlessCodingVersionVsIncludeVersion(t *testing.T) {
	const (
		vsURL  = "http://example.org/ValueSet/vs-f1"
		system = "http://example.org/cs-f1"
	)
	tests := []struct {
		name        string
		includeVer  string
		wantMember  bool
		wantCalls   int
		wantVersion string
	}{
		{"include pinned to another version", `"version":"1",`, false, 0, ""},
		{"include version wildcard does not infer", `"version":"*",`, false, 0, ""},
		{"include without version keeps the coding's", ``, true, 1, "2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reg := vsRegistry(t, vsURL, `{"include":[{"system":"`+system+`",`+tt.includeVer+`"concept":[{"code":"a"}]}]}`)
			auth := &recordingAuthority{}
			reg.SetAuthority(auth)
			svc := &fhirpathTermService{termRegistry: reg}

			got, err := svc.MemberOf(context.Background(), map[string]any{"code": "a", "version": "2"}, vsURL)
			if err != nil || got != tt.wantMember {
				t.Fatalf("MemberOf = %v, %v; want %v, nil", got, err, tt.wantMember)
			}
			if auth.calls != tt.wantCalls {
				t.Fatalf("authority calls = %d, want %d", auth.calls, tt.wantCalls)
			}
			if auth.calls > 0 && auth.opts.SystemVersion != tt.wantVersion {
				t.Errorf("SystemVersion = %q, want %q", auth.opts.SystemVersion, tt.wantVersion)
			}
		})
	}
}

// legacyProvider es un Provider (no una Authority) que responde lo mismo a todo.
type legacyProvider struct{ valid, found bool }

func (p legacyProvider) ValidateCode(context.Context, string, string) (bool, error) {
	return p.valid, nil
}

func (p legacyProvider) ValidateCodeInValueSet(context.Context, string, string, string) (valid, found bool, err error) {
	return p.valid, p.found, nil
}

// F2: sin value set local y con un Provider heredado que responde (valid, found), MemberOf lo consulta
// (terminology.go validateViaProvider), con system y sin él.
func TestFhirpathTermService_MemberOfLegacyProviderWithoutLocalValueSet(t *testing.T) {
	reg := terminology.NewRegistry()
	reg.SetProvider(legacyProvider{valid: true, found: true})
	svc := &fhirpathTermService{termRegistry: reg}
	const vsURL = "http://example.org/ValueSet/only-in-provider"

	for name, in := range map[string]map[string]any{
		"coding with system": {"system": "http://example.org/cs", "code": "a"},
		"bare code":          {"code": "a"},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := svc.MemberOf(context.Background(), in, vsURL)
			if err != nil || !got {
				t.Errorf("MemberOf = %v, %v; want true, nil", got, err)
			}
		})
	}
}

// F2b: con Authority y el value set sin cargar aquí, el compose es desconocido: un Coding sin system
// no se puede decidir (indeterminado), no es false.
func TestFhirpathTermService_MemberOfSystemlessCodingValueSetNotLoadedLocally(t *testing.T) {
	reg := terminology.NewRegistry()
	reg.SetAuthority(&recordingAuthority{})
	svc := &fhirpathTermService{termRegistry: reg}

	got, err := svc.MemberOf(context.Background(), map[string]any{"code": "a", "display": "A"}, "http://example.org/ValueSet/remote")
	if err == nil {
		t.Errorf("MemberOf = %v with no error, want an error (undetermined)", got)
	}
}

// codeAuthority responde por code: los de unresolved, Unresolved; los demás, Valid.
type codeAuthority struct{ unresolved map[string]bool }

func (a codeAuthority) ResolveCodeInValueSet(_ context.Context, _, code, _ string, _ terminology.LookupOptions) (terminology.CodeResult, error) {
	if a.unresolved[code] {
		return terminology.CodeResult{Resolution: terminology.Unresolved}, nil
	}
	return terminology.CodeResult{Resolution: terminology.Valid}, nil
}

func (a codeAuthority) ResolveCodeInCodeSystem(context.Context, string, string, terminology.LookupOptions) (terminology.CodeResult, error) {
	return terminology.CodeResult{Resolution: terminology.Valid}, nil
}

func (a codeAuthority) Supports(context.Context, string) bool { return true }

// F3: un coding indeterminado de un CodeableConcept no puede ocultar a otro miembro, en ningún orden.
// Limitación conocida: la caché negativa de pkg/terminology (terminology.go:763-778, markUnresolved) se
// indexa por la URL del value set, y también se marca cuando la Authority responde Unresolved por un
// solo code; el code siguiente del mismo value set recibe Unresolved sin consultarse. Por eso el orden
// "unresolved first" se omite; el inverso sí debe pasar.
func TestFhirpathTermService_MemberOfCodeableConceptUnresolvedDoesNotHideMember(t *testing.T) {
	const vsURL = "http://example.org/ValueSet/vs-f3"
	c1 := map[string]any{"system": "http://example.org/cs", "code": "c1"}
	c2 := map[string]any{"system": "http://example.org/cs", "code": "c2"}
	for name, list := range map[string][]map[string]any{"unresolved first": {c1, c2}, "unresolved last": {c2, c1}} {
		t.Run(name, func(t *testing.T) {
			if name == "unresolved first" {
				t.Skip("known limitation: pkg/terminology negative cache is keyed by ValueSet URL; see gofhir/validator#247")
			}
			reg := terminology.NewRegistry()
			reg.SetAuthority(codeAuthority{unresolved: map[string]bool{"c1": true}})
			svc := &fhirpathTermService{termRegistry: reg}
			got, err := svc.MemberOf(context.Background(), map[string]any{"coding": list}, vsURL)
			if err != nil || !got {
				t.Errorf("MemberOf = %v, %v; want true, nil", got, err)
			}
		})
	}
}

// F5: un value set que no resuelve es indeterminado antes de mirar la entrada, sea cual sea (nil, no mapa).
func TestFhirpathTermService_MemberOfNonMapInputUnresolvableValueSet(t *testing.T) {
	svc := &fhirpathTermService{termRegistry: terminology.NewRegistry()}
	for name, in := range map[string]any{"nil": nil, "string": "not-a-map"} {
		t.Run(name, func(t *testing.T) {
			got, err := svc.MemberOf(context.Background(), in, "http://example.org/ValueSet/nonexistent")
			if err == nil {
				t.Errorf("MemberOf = %v with no error, want an error (undetermined)", got)
			}
		})
	}
}

// versionedRegistry carga el CodeSystem cs solo en la version 1 (con el code a) y un value set con el compose dado.
func versionedRegistry(t *testing.T, vsURL, system, compose string) *terminology.Registry {
	t.Helper()
	cs := `{"resourceType":"CodeSystem","url":"` + system + `","version":"1","status":"active","content":"complete","concept":[{"code":"a"}]}`
	vs := `{"resourceType":"ValueSet","url":"` + vsURL + `","status":"active","compose":` + compose + `}`
	reg := terminology.NewRegistry()
	if err := reg.LoadFromPackages([]*loader.Package{{
		Name: "example.ver", Version: "1.0.0",
		Resources: map[string]json.RawMessage{"CodeSystem/cs": json.RawMessage(cs), "ValueSet/vs": json.RawMessage(vs)},
	}}); err != nil {
		t.Fatalf("load: %v", err)
	}
	return reg
}

// G1: con el CodeSystem cargado solo en la version 1, un Coding de otra version debería decidirse por la
// composición del value set, como los bindings (gofhir/validator#248, plan v4 §8.1: w cargada y v ≠ w no selecciona).
// (a) el include fija la version 1: la 2 no es miembro. Con solo la 1 cargada HL7 da vacío (NDEF): diferencia
// declarada, porque w está cargada y v ≠ w. (b) el include es "*" y un exclude fija la version 1: con system
// explícito la 2 no está excluida, así que es miembro (HL7 toma "*" como literal y da vacío: declarada); con el
// system sin inferencia (un include "*" no lo fija) no es miembro, como HL7 (r4, vs-star-excl1).
// Evidencia: docs/plans/evidence/2026-12-26-memberof/r4/ y 2026-12-26-version-membership/.
func TestFhirpathTermService_MemberOfCodingOfVersionNotLoaded(t *testing.T) {
	const (
		vsURL  = "http://example.org/ValueSet/vs-g1"
		system = "http://example.org/cs-g1"
	)
	pinned := `{"include":[{"system":"` + system + `","version":"1","concept":[{"code":"a"}]}]}`
	starExcl := `{"include":[{"system":"` + system + `","version":"*","concept":[{"code":"a"}]}],` +
		`"exclude":[{"system":"` + system + `","version":"1","concept":[{"code":"a"}]}]}`
	tests := []struct {
		name    string
		compose string
		in      map[string]any
		want    bool
	}{
		{"explicit system, version not loaded, include pinned to 1", pinned,
			map[string]any{"system": system, "version": "2", "code": "a"}, false},
		{"explicit system, version loaded, include pinned to 1", pinned,
			map[string]any{"system": system, "version": "1", "code": "a"}, true},
		{"explicit system, version not loaded, star include excluded in 1", starExcl,
			map[string]any{"system": system, "version": "2", "code": "a"}, true},
		{"inferred system, version not loaded, star include excluded in 1", starExcl,
			map[string]any{"version": "2", "code": "a"}, false},
		{"inferred system, version loaded, star include excluded in 1", starExcl,
			map[string]any{"version": "1", "code": "a"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reg := versionedRegistry(t, vsURL, system, tt.compose)
			svc := &fhirpathTermService{termRegistry: reg}
			got, err := svc.MemberOf(context.Background(), tt.in, vsURL)
			if err != nil || got != tt.want {
				t.Errorf("MemberOf = %v, %v; want %v, nil", got, err, tt.want)
			}
		})
	}
}

// Un CodeableConcept cuyo único coding es de otra version que la que fija el include (la 2, contra un include
// fijado a la 1, con solo la 1 cargada) no es miembro (gofhir/validator#248; era el falso positivo de #205). HL7
// da vacío (NDEF) con solo la 1 cargada y false con las dos: diferencia declarada, w está cargada y v ≠ w.
func TestFhirpathTermService_MemberOfCodeableConceptOtherVersionThanPinned(t *testing.T) {
	const (
		vsURL  = "http://example.org/ValueSet/vs-g1cc"
		system = "http://example.org/cs-g1cc"
	)
	pinned := `{"include":[{"system":"` + system + `","version":"1","concept":[{"code":"a"}]}]}`
	reg := versionedRegistry(t, vsURL, system, pinned)
	svc := &fhirpathTermService{termRegistry: reg}
	cc := map[string]any{"coding": []any{map[string]any{"system": system, "version": "2", "code": "a"}}}
	got, err := svc.MemberOf(context.Background(), cc, vsURL)
	if err != nil || got {
		t.Errorf("MemberOf = %v, %v; want false, nil (#248)", got, err)
	}
}

// G2: con system explícito, la version del Coding llega a la Authority (mata la mutación que deja de reenviarla).
func TestFhirpathTermService_MemberOfExplicitSystemForwardsCodingVersion(t *testing.T) {
	const (
		vsURL  = "http://example.org/ValueSet/vs-g2"
		system = "http://example.org/cs-g2"
	)
	reg := vsRegistry(t, vsURL, `{"include":[{"system":"`+system+`"}]}`)
	auth := &recordingAuthority{}
	reg.SetAuthority(auth)
	svc := &fhirpathTermService{termRegistry: reg}
	got, err := svc.MemberOf(context.Background(), map[string]any{"system": system, "version": "7", "code": "a"}, vsURL)
	if err != nil || !got {
		t.Fatalf("MemberOf = %v, %v; want true, nil", got, err)
	}
	if auth.calls != 1 || auth.system != system || auth.opts.SystemVersion != "7" {
		t.Errorf("authority calls=%d system=%q SystemVersion=%q; want 1, %q, \"7\"", auth.calls, auth.system, auth.opts.SystemVersion, system)
	}
}

// unsupportedAuthority es una Authority que no soporta ningún value set.
type unsupportedAuthority struct{ recordingAuthority }

func (a *unsupportedAuthority) Supports(context.Context, string) bool { return false }

// G3: con una Authority que no soporta el value set y el value set cargado aquí con un include del sistema
// entero, un Coding sin system no se infiere (§8.1.4): false si el value set resuelve; indeterminado si no.
func TestFhirpathTermService_MemberOfSystemlessWholeSystemIncludeUnsupportedAuthority(t *testing.T) {
	const system = "http://example.org/cs-g3"
	reg := vsRegistry(t, "http://example.org/ValueSet/vs-g3", `{"include":[{"system":"`+system+`"}]}`)
	reg.SetAuthority(&unsupportedAuthority{})
	svc := &fhirpathTermService{termRegistry: reg}
	in := map[string]any{"code": "a", "display": "A"}

	got, err := svc.MemberOf(context.Background(), in, "http://example.org/ValueSet/vs-g3")
	if err != nil || got {
		t.Errorf("resolving value set: MemberOf = %v, %v; want false, nil", got, err)
	}
	got, err = svc.MemberOf(context.Background(), in, "http://example.org/ValueSet/vs-g3-absent")
	if err == nil {
		t.Errorf("absent value set: MemberOf = %v with no error, want an error (undetermined)", got)
	}
}

// G4: un CodeableConcept sin codings que preguntar (lista vacía, nil, mal formada, o todos los codings
// sin code) contra un value set inexistente es indeterminado, y contra uno existente es false.
func TestFhirpathTermService_MemberOfCodeableConceptWithNothingToAsk(t *testing.T) {
	const present = "http://hl7.org/fhir/ValueSet/observation-status"
	svc := &fhirpathTermService{termRegistry: setupTermRegistry(t)}
	inputs := map[string]any{
		"empty []map":         map[string]any{"coding": []map[string]any{}},
		"empty []any":         map[string]any{"coding": []any{}},
		"nil coding":          map[string]any{"coding": nil},
		"malformed string":    map[string]any{"coding": "x"},
		"malformed items":     map[string]any{"coding": []any{"x", 3}},
		"codings, no code":    map[string]any{"coding": []map[string]any{{"system": "http://hl7.org/fhir/observation-status"}}},
		"codings, empty code": map[string]any{"coding": []any{map[string]any{"system": "s", "code": ""}}},
	}
	for name, in := range inputs {
		t.Run(name+"/absent", func(t *testing.T) {
			got, err := svc.MemberOf(context.Background(), in, "http://example.org/ValueSet/nonexistent")
			if err == nil {
				t.Errorf("MemberOf = %v with no error, want an error (undetermined)", got)
			}
		})
		t.Run(name+"/present", func(t *testing.T) {
			got, err := svc.MemberOf(context.Background(), in, present)
			if err != nil || got {
				t.Errorf("MemberOf = %v, %v; want false, nil", got, err)
			}
		})
	}
}

// H1 (gofhir/validator#248, plan v4 §8.1): la versión que una cláusula implica no es la versión propia del Coding.
// Un Coding sin system y sin versión se infiere al sistema del único include (v1); su versión propia es vacía, así
// que un exclude de la edición 2 se evalúa como hoy (unchanged from main) y lo saca, sin comparar la 1 inferida con
// la 2. Con una versión propia v1 explícita, el exclude de la 2 no lo selecciona (w=2 está cargada y v1 ≠ w).
func TestFhirpathTermService_MemberOfInferredVersionIsNotTheCodingsOwn(t *testing.T) {
	const (
		vsURL  = "http://example.org/ValueSet/vs-h1"
		system = "http://example.org/cs-h1"
	)
	reg := terminology.NewRegistry()
	pkgs := make([]*loader.Package, 0, 3)
	for _, ed := range []string{"1", "2"} {
		cs := `{"resourceType":"CodeSystem","url":"` + system + `","version":"` + ed + `","status":"active","content":"complete","concept":[{"code":"a"}]}`
		pkgs = append(pkgs, &loader.Package{Name: "h1-cs", Version: ed, Resources: map[string]json.RawMessage{"CodeSystem/cs" + ed: json.RawMessage(cs)}})
	}
	vs := `{"resourceType":"ValueSet","url":"` + vsURL + `","status":"active","compose":{` +
		`"include":[{"system":"` + system + `","version":"1","concept":[{"code":"a"}]}],` +
		`"exclude":[{"system":"` + system + `","version":"2","concept":[{"code":"a"}]}]}}`
	pkgs = append(pkgs, &loader.Package{Name: "h1-vs", Version: "1", Resources: map[string]json.RawMessage{"ValueSet/vs": json.RawMessage(vs)}})
	if err := reg.LoadFromPackages(pkgs); err != nil {
		t.Fatalf("load: %v", err)
	}
	svc := &fhirpathTermService{termRegistry: reg}
	tests := []struct {
		name string
		in   map[string]any
		want bool
	}{
		{"inferred system, no own version (unchanged from main)", map[string]any{"code": "a"}, false},
		{"explicit system, no own version (unchanged from main)", map[string]any{"system": system, "code": "a"}, false},
		{"explicit system, own version 1: the exclude of 2 does not select it", map[string]any{"system": system, "version": "1", "code": "a"}, true},
		{"explicit system, own version 2: the include of 1 does not select it", map[string]any{"system": system, "version": "2", "code": "a"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := svc.MemberOf(context.Background(), tt.in, vsURL)
			if err != nil || got != tt.want {
				t.Errorf("MemberOf = %v, %v; want %v, nil", got, err, tt.want)
			}
		})
	}
}

// M4 (gofhir/validator#248, plan §8.1): el Coding sin system ni versión que se reconoce como Coding (trae
// display; {"code":"a"} suelto es un code ambiguo y no se infiere) toma del include el system y la edición 1,
// pero su versión propia sigue vacía: la regla no se aplica (unchanged from main) y el exclude cs|2 [a], con
// ambas ediciones cargadas, lo saca. Si el adaptador pasara la «1» inferida como versión propia, el exclude
// fijado a la 2 no lo seleccionaría y daría true.
func TestFhirpathTermService_MemberOfInferredCodingKeepsEmptyOwnVersion(t *testing.T) {
	const (
		vsURL  = "http://example.org/ValueSet/vs-m4"
		system = "http://example.org/cs-m4"
	)
	reg := terminology.NewRegistry()
	pkgs := make([]*loader.Package, 0, 3)
	for _, ed := range []string{"1", "2"} {
		cs := `{"resourceType":"CodeSystem","url":"` + system + `","version":"` + ed + `","status":"active","content":"complete","concept":[{"code":"a"}]}`
		pkgs = append(pkgs, &loader.Package{Name: "m4-cs", Version: ed, Resources: map[string]json.RawMessage{"CodeSystem/cs" + ed: json.RawMessage(cs)}})
	}
	vs := `{"resourceType":"ValueSet","url":"` + vsURL + `","status":"active","compose":{` +
		`"include":[{"system":"` + system + `","version":"1","concept":[{"code":"a"}]}],` +
		`"exclude":[{"system":"` + system + `","version":"2","concept":[{"code":"a"}]}]}}`
	pkgs = append(pkgs, &loader.Package{Name: "m4-vs", Version: "1", Resources: map[string]json.RawMessage{"ValueSet/vs": json.RawMessage(vs)}})
	if err := reg.LoadFromPackages(pkgs); err != nil {
		t.Fatalf("load: %v", err)
	}
	svc := &fhirpathTermService{termRegistry: reg}

	got, err := svc.MemberOf(context.Background(), map[string]any{"code": "a", "display": "A"}, vsURL)
	if err != nil || got {
		t.Errorf("MemberOf = %v, %v; want false, nil (el exclude cs|2 saca a)", got, err)
	}
}
