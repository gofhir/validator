package validator

import (
	"context"

	"github.com/gofhir/validator/v2/pkg/registry"
)

// explicitProfilesKey es la clave del contexto con las definiciones que se pidieron expresamente.
type explicitProfilesKey struct{}

// withExplicitProfiles anota en ctx las definiciones de los perfiles que se pidieron expresamente
// (ValidateWithProfile, ValidateWithCanonicalProfile, el IG de la llamada y WithProfile); sin ninguna, devuelve ctx
// tal cual. Las de meta.profile no están: el validador HL7 valida primero contra la definición del tipo un recurso que
// las declara, y solo contra el perfil uno que se pide expresamente. Se decide por la definición y no por la url:
// otra versión de la misma url declarada en meta.profile no se pidió.
func withExplicitProfiles(ctx context.Context, set map[*registry.StructureDefinition]bool) context.Context {
	if len(set) == 0 {
		return ctx
	}
	return context.WithValue(ctx, explicitProfilesKey{}, set)
}

// isExplicitProfile dice si la definición se pidió expresamente en esta validación.
func isExplicitProfile(ctx context.Context, sd *registry.StructureDefinition) bool {
	set, _ := ctx.Value(explicitProfilesKey{}).(map[*registry.StructureDefinition]bool)
	return set[sd]
}
