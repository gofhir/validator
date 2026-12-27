package binding

import (
	"context"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/registry"
	"github.com/gofhir/validator/v2/pkg/terminology"
)

// versionAuthority registra las opciones de cada consulta de pertenencia y responde Valid.
type versionAuthority struct {
	opts []terminology.LookupOptions
}

func (a *versionAuthority) ResolveCodeInValueSet(_ context.Context, _, _, _ string, opts terminology.LookupOptions) (terminology.CodeResult, error) {
	a.opts = append(a.opts, opts)
	return terminology.CodeResult{Resolution: terminology.Valid}, nil
}

func (a *versionAuthority) ResolveCodeInCodeSystem(context.Context, string, string, terminology.LookupOptions) (terminology.CodeResult, error) {
	return terminology.CodeResult{Resolution: terminology.Valid}, nil
}

func (a *versionAuthority) Supports(context.Context, string) bool { return true }

// Plan docs/plans/2026-12-26-binding-version-authority.md §10, V1 (gofhir/validator#249): la Authority recibe
// la versión del Coding como SystemVersion, tal cual, cuando el Coding tiene system; CodingVersion no le llega.
// Ya pasan antes del cambio: sin versión, con "system": "" y sin system.
func TestBindingSendsCodingVersionToAuthority(t *testing.T) {
	const (
		vsURL  = "http://example.org/ValueSet/vs-v1"
		system = "http://example.org/cs-v1"
	)
	cases := []struct {
		name   string
		coding map[string]any
		want   string
	}{
		{"version", map[string]any{"system": system, "code": "a", "version": "2"}, "2"},
		{"star", map[string]any{"system": system, "code": "a", "version": "*"}, "*"},
		{"uri", map[string]any{"system": system, "code": "a", "version": "http://snomed.info/sct/900000000000207008/version/20240101"},
			"http://snomed.info/sct/900000000000207008/version/20240101"},
		{"no version", map[string]any{"system": system, "code": "a"}, ""},
		{"empty system", map[string]any{"system": "", "code": "a", "version": "2"}, ""},
		{"no system", map[string]any{"code": "a", "version": "2"}, ""},
	}
	binding := &registry.Binding{Strength: "required", ValueSet: vsURL}
	lookups := map[string]func(*testing.T, *Validator, map[string]any){
		"codingInValueSet": func(t *testing.T, v *Validator, coding map[string]any) {
			// Sin system, el veredicto de la pertenencia es Invalid: no es miembro de ningún value set.
			want := terminology.Valid
			if s, _ := coding["system"].(string); s == "" {
				want = terminology.Invalid
			}
			if got := v.codingInValueSet(context.Background(), coding, binding); got != want {
				t.Errorf("codingInValueSet = %v, want %v", got, want)
			}
		},
		"validateCodingBinding": func(_ *testing.T, v *Validator, coding map[string]any) {
			v.validateCodingBinding(context.Background(), coding, "Coding", binding, "Observation.code", issue.NewResult())
		},
	}
	for path, lookup := range lookups {
		for _, tt := range cases {
			t.Run(path+"/"+tt.name, func(t *testing.T) {
				reg := terminology.NewRegistry()
				auth := &versionAuthority{}
				reg.SetAuthority(auth)
				lookup(t, New(nil, reg), tt.coding)
				if len(auth.opts) != 1 {
					t.Fatalf("authority calls = %d, want 1", len(auth.opts))
				}
				if got := auth.opts[0].SystemVersion; got != tt.want {
					t.Errorf("SystemVersion = %q, want %q", got, tt.want)
				}
				if got := auth.opts[0].CodingVersion; got != "" {
					t.Errorf("CodingVersion = %q reached the Authority, want empty (it is local-only)", got)
				}
			})
		}
	}
}
