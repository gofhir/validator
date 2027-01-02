package validator

import (
	"context"
	"fmt"
	"reflect"
	"sync"

	"github.com/gofhir/validator/v2/pkg/constraint"
	"github.com/gofhir/validator/v2/pkg/extension"
	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/registry"
)

type extensionScopeKey struct{}

// extensionScope is the set of instances whose extensions one validation has checked, and of those whose resources
// it has judged by the rules of a resource.
type extensionScope struct {
	mu      sync.Mutex
	checked map[uintptr]bool
	ruled   map[uintptr]bool
}

// withExtensionScope returns a context in which an instance's extensions are checked once, however
// many declared profiles it is validated against: the extension phase depends on none of them. A
// check whose issues are discarded (a slice's conformance check) needs a scope of its own, so that
// it checks the extensions of the value it decides on.
func withExtensionScope(ctx context.Context) context.Context {
	return context.WithValue(ctx, extensionScopeKey{}, &extensionScope{checked: map[uintptr]bool{}, ruled: map[uintptr]bool{}})
}

// firstExtensionCheck reports whether the extensions of data have not been checked yet in the
// context's scope, and records that they now are. Without a scope, they are always checked.
func firstExtensionCheck(ctx context.Context, data map[string]any) bool {
	return firstInScope(ctx, data, func(s *extensionScope) map[uintptr]bool { return s.checked })
}

// firstResourceRules is firstExtensionCheck for the rules of a resource and of those it holds (typerules), which
// depend on no profile either.
func firstResourceRules(ctx context.Context, data map[string]any) bool {
	return firstInScope(ctx, data, func(s *extensionScope) map[uintptr]bool { return s.ruled })
}

func firstInScope(ctx context.Context, data map[string]any, set func(*extensionScope) map[uintptr]bool) bool {
	scope, _ := ctx.Value(extensionScopeKey{}).(*extensionScope)
	if scope == nil {
		return true
	}
	key := reflect.ValueOf(data).Pointer()
	scope.mu.Lock()
	defer scope.mu.Unlock()
	seen := set(scope)
	if seen[key] {
		return false
	}
	seen[key] = true
	return true
}

type typeDefinitionKey struct{}

// withTypeDefinition returns a context holding sd, the definition of the type of the resource
// validated (coreDefinition).
func withTypeDefinition(ctx context.Context, sd *registry.StructureDefinition) context.Context {
	return context.WithValue(ctx, typeDefinitionKey{}, sd)
}

// contextScopes has the constraint phase evaluate the expressions of extension contexts
// (extension.FHIRPathEvaluator).
type contextScopes struct{ constraints *constraint.Validator }

// Scope returns the constraint phase's Scope for root.
func (c contextScopes) Scope(ctx context.Context, root extension.ScopeRoot) extension.FHIRPathScope {
	return contextScope{c.constraints.Scope(ctx, constraint.ScopeRoot(root))}
}

// contextScope is a constraint.Scope as an extension.FHIRPathScope.
type contextScope struct{ *constraint.Scope }

// Within returns the scope of resource, at at, one the scope's resource holds.
func (s contextScope) Within(at string, resource map[string]any, contained bool) extension.FHIRPathScope {
	return contextScope{s.Scope.Within(at, resource, contained)}
}

// The JSON a resource's place is read from: its type (json.html#resources), the resources it
// contains (DomainResource.contained, references.html#contained), and the resource whose entries
// resolve() finds references in.
const (
	resourceTypeKey = "resourceType"
	containedKey    = "contained"
	bundleType      = "Bundle"
)

// extensionData is data for the extension phase: for the resource validated (vs nil), the
// definition of its type, which no profile changes; its exact twins (exactOf), decoded when an
// expression needs them, and, in a slice's conformance check (vs not nil), the Bundle being
// validated and the container of a contained resource, as the constraint phase has them
// (valueScope.constraintOptions).
func (v *Validator) extensionData(ctx context.Context, data map[string]any, raw []byte, vs *valueScope) extension.Data {
	d := extension.Data{Resource: data, Exact: exactIn(ctx)}
	if vs == nil {
		d.Raw = raw // the resource validated: raw is the JSON it was parsed from
		d.Definition, _ = ctx.Value(typeDefinitionKey{}).(*registry.StructureDefinition)
		return d
	}
	if rt, _ := vs.scope.Container[resourceTypeKey].(string); rt == bundleType {
		d.Bundle, d.Outer = vs.scope.Container, vs.scope.Outer
	}
	root := vs.scope.RootResource
	if root == nil || reflect.ValueOf(root).Pointer() == reflect.ValueOf(data).Pointer() {
		return d
	}
	rt, _ := root[resourceTypeKey].(string)
	contained, _ := root[containedKey].([]any)
	for i, item := range contained {
		if m, ok := item.(map[string]any); ok && reflect.ValueOf(m).Pointer() == reflect.ValueOf(data).Pointer() {
			d.Container, d.At = root, fmt.Sprintf("%s.%s[%d]", rt, containedKey, i)
			break
		}
	}
	return d
}

// datatypeContexts checks the contexts of use of the extensions a datatype's value holds, when the value
// is checked among the profiles its element declares: its place is the element's (vs.at), which the value
// alone does not tell.
func (v *Validator) datatypeContexts(ctx context.Context, data map[string]any, sd *registry.StructureDefinition, vs *valueScope, result *issue.Result) {
	if vs == nil || vs.at == nil || vs.at.owner == nil {
		return
	}
	owner := &valueScope{scope: vs.at.scope}
	v.extValidator.ValidateDatatypeContexts(ctx, v.extensionData(ctx, vs.at.owner, nil, owner), extension.DatatypeAt{
		Value: data, Node: vs.at.alt.Node, TypeCode: vs.at.alt.TypeCode,
	}, sd, result)
}
