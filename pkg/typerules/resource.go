package typerules

import (
	"context"
	"strings"

	"github.com/gofhir/validator/v2/internal/uri"
	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/registry"
)

// The names the text of the specification gives these rules, which no definition carries in computable form (ADR-015).
const (
	valueSetType     = "ValueSet"
	urlElement       = "url"
	systemElement    = "system"
	composeElement   = "compose"
	includeElement   = "include"
	excludeElement   = "exclude"
	expansionElement = "expansion"
	containsElement  = "contains"
)

// identifiedByURL are the resources whose url the specification calls the canonical identifier of the resource and that
// are not canonical resources: Contract ("An absolute URI … also called its canonical identifier") and, in R5, the only
// version where they have a url, Composition and ResearchStudy.
var identifiedByURL = map[string]bool{"Contract": true, "Composition": true, "ResearchStudy": true}

type resourceRulesKey struct{}

// WithResourceRules says whether a walk made with the context judges the rules of each resource, on top of those of its
// datatypes. They depend on no profile, so the validation that reports asks for them in one of the walks it makes of a
// resource. A walk judges them unless told otherwise.
func WithResourceRules(ctx context.Context, judge bool) context.Context {
	return context.WithValue(ctx, resourceRulesKey{}, judge)
}

func judgesResourceRules(ctx context.Context) bool {
	judge, ok := ctx.Value(resourceRulesKey{}).(bool)
	return !ok || judge
}

// resourceRules judges the rules of the resource data, which the walk is at: a system of a ValueSet and the url of a
// canonical resource are absolute URIs (ADR-015). It walks with the path stack of the run, so a path is built only for
// a value that is reported, and leaves the stack as it found it.
func (r *run) resourceRules(data map[string]any, sd *registry.StructureDefinition) {
	typeName := sd.Type
	if value, ok := data[urlElement].(string); ok && !uri.HasScheme(value) &&
		(identifiedByURL[typeName] || r.v.registry.IsCanonicalResource(typeName)) &&
		sd.Tree().ByID(typeName+"."+urlElement) != nil {
		r.result.AddErrorWithID(issue.DiagCanonicalURLNotAbsolute, map[string]any{urlElement: value}, r.path()+"."+urlElement)
	}
	if typeName != valueSetType {
		return
	}
	if compose, ok := data[composeElement].(map[string]any); ok {
		r.steps = append(r.steps, segment{composeElement, -1})
		for _, name := range []string{includeElement, excludeElement} {
			eachObject(compose[name], func(i int, item map[string]any) {
				r.steps = append(r.steps, segment{name, i})
				r.absoluteSystem(item)
				r.steps = r.steps[:len(r.steps)-1]
			})
		}
		r.steps = r.steps[:len(r.steps)-1]
	}
	if expansion, ok := data[expansionElement].(map[string]any); ok {
		r.steps = append(r.steps, segment{expansionElement, -1})
		r.containedSystems(expansion)
		r.steps = r.steps[:len(r.steps)-1]
	}
}

// containedSystems judges the system of each contains of parent, at any depth.
func (r *run) containedSystems(parent map[string]any) {
	eachObject(parent[containsElement], func(i int, item map[string]any) {
		r.steps = append(r.steps, segment{containsElement, i})
		r.absoluteSystem(item)
		r.containedSystems(item)
		r.steps = r.steps[:len(r.steps)-1]
	})
}

// absoluteSystem reports the system of item, which the path stack is at, when it has one that is not absolute, at the
// path of item as HL7 does.
func (r *run) absoluteSystem(item map[string]any) {
	system, ok := item[systemElement].(string)
	if !ok || uri.HasScheme(system) {
		return
	}
	hint := ""
	if strings.HasPrefix(system, "#") {
		hint = "; a contained code system is named by its url"
	}
	r.result.AddErrorWithID(issue.DiagValueSetSystemNotAbsolute, map[string]any{systemElement: system, "hint": hint}, r.path())
}

// eachObject calls f with each object of value, the items of an element that repeats, and its index; a single object
// written where an array goes is the item 0, as the paths of its values name it.
func eachObject(value any, f func(i int, item map[string]any)) {
	switch v := value.(type) {
	case []any:
		for i, x := range v {
			if item, ok := x.(map[string]any); ok {
				f(i, item)
			}
		}
	case map[string]any:
		f(0, v)
	}
}
