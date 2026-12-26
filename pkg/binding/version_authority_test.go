package binding

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/gofhir/validator/v2/pkg/loader"
	"github.com/gofhir/validator/v2/pkg/registry"
	"github.com/gofhir/validator/v2/pkg/terminology"
)

// versionAuthority registra las opciones de la consulta que recibe y responde Valid.
type versionAuthority struct {
	calls int
	opts  terminology.LookupOptions
}

func (a *versionAuthority) ResolveCodeInValueSet(_ context.Context, _, _, _ string, opts terminology.LookupOptions) (terminology.CodeResult, error) {
	a.calls++
	a.opts = opts
	return terminology.CodeResult{Resolution: terminology.Valid}, nil
}

func (a *versionAuthority) ResolveCodeInCodeSystem(context.Context, string, string, terminology.LookupOptions) (terminology.CodeResult, error) {
	return terminology.CodeResult{Resolution: terminology.Valid}, nil
}

func (a *versionAuthority) Supports(context.Context, string) bool { return true }

// Plan docs/plans/2026-12-26-version-membership.md §8.1 (gofhir/validator#248): por la ruta del binding la
// versión del Coding viaja como CodingVersion (la propia, para la evaluación local) y no como SystemVersion:
// la Authority recibe SystemVersion == "" (comportamiento actual; cambiarlo es gofhir/validator#249).
func TestCodingInValueSetDoesNotForwardCodingVersionAsSystemVersion(t *testing.T) {
	const (
		vsURL  = "http://example.org/ValueSet/vs-m10"
		system = "http://example.org/cs-m10"
	)
	vs := `{"resourceType":"ValueSet","url":"` + vsURL + `","status":"active",` +
		`"compose":{"include":[{"system":"` + system + `","concept":[{"code":"a"}]}]}}`
	reg := terminology.NewRegistry()
	if err := reg.LoadFromPackages([]*loader.Package{{
		Name: "example.vs", Version: "1.0.0",
		Resources: map[string]json.RawMessage{vsURL: json.RawMessage(vs)},
	}}); err != nil {
		t.Fatal(err)
	}
	auth := &versionAuthority{}
	reg.SetAuthority(auth)

	v := New(nil, reg)
	got := v.codingInValueSet(context.Background(),
		map[string]any{"system": system, "code": "a", "version": "2"},
		&registry.Binding{Strength: "required", ValueSet: vsURL})
	if got != terminology.Valid {
		t.Fatalf("codingInValueSet = %v, want Valid", got)
	}
	if auth.calls != 1 {
		t.Fatalf("authority calls = %d, want 1", auth.calls)
	}
	if auth.opts.SystemVersion != "" {
		t.Errorf("SystemVersion = %q, want empty (#249 owns changing it)", auth.opts.SystemVersion)
	}
	if auth.opts.CodingVersion != "" {
		t.Errorf("CodingVersion = %q reached the Authority, want empty (it is local-only)", auth.opts.CodingVersion)
	}
}
