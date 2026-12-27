package constraint

import (
	"context"
	"testing"

	"github.com/gofhir/validator/v2/pkg/terminology"
)

// unknownVersionAuthority no decide ninguna consulta con versión; sin versión responde unversioned.
type unknownVersionAuthority struct{ unversioned terminology.Resolution }

func (a unknownVersionAuthority) ResolveCodeInValueSet(_ context.Context, _, _, _ string, opts terminology.LookupOptions) (terminology.CodeResult, error) {
	if opts.SystemVersion != "" {
		return terminology.CodeResult{Resolution: terminology.Unresolved}, nil
	}
	return terminology.CodeResult{Resolution: a.unversioned}, nil
}

func (a unknownVersionAuthority) ResolveCodeInCodeSystem(context.Context, string, string, terminology.LookupOptions) (terminology.CodeResult, error) {
	return terminology.CodeResult{Resolution: terminology.Valid}, nil
}

func (a unknownVersionAuthority) Supports(context.Context, string) bool { return true }

// Plan docs/plans/2026-12-26-binding-version-authority.md §10, V6 (gofhir/validator#249): tras una versión sin
// decidir, memberOf() de una entrada sin code da false si la consulta sin versión se decide, y queda
// indeterminado si no. El caso indeterminado es un control: ya pasa antes del cambio.
func TestMemberOfWithoutCodeAfterUnknownVersion(t *testing.T) {
	const vsURL = "http://example.org/ValueSet/vs-v6"
	for name, unversioned := range map[string]terminology.Resolution{
		"unversioned valid": terminology.Valid, "unversioned invalid": terminology.Invalid,
		"unversioned unresolved": terminology.Unresolved,
	} {
		t.Run(name, func(t *testing.T) {
			reg := terminology.NewRegistry()
			reg.SetAuthority(unknownVersionAuthority{unversioned})
			svc := &fhirpathTermService{termRegistry: reg}
			coding := map[string]any{"system": "http://example.org/cs", "code": "a", "version": "2"}
			if _, err := svc.MemberOf(context.Background(), coding, vsURL); err == nil {
				t.Fatal("versioned memberOf: want indeterminate")
			}
			got, err := svc.MemberOf(context.Background(), map[string]any{"system": "http://example.org/cs", "display": "A"}, vsURL)
			if got || (err != nil) != (unversioned == terminology.Unresolved) {
				t.Errorf("MemberOf = %v, %v; want false, indeterminate %v", got, err, unversioned == terminology.Unresolved)
			}
		})
	}
}
