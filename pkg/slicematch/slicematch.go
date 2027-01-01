// Package slicematch decides which slice of a sliced element governs one instance of that
// element, following the slicing rules of the FHIR specification
// (profiling.html#discriminator).
//
// Everything is derived from the StructureDefinitions: the discriminator path is walked through
// the element tree ([registry.ElementTree]), into type profiles and, through resolve(), into the
// referenced resource. Types come from ElementDefinition.type and from the JSON property a value
// was read from, never from the shape of the value. The only names the package knows are the
// spec's grammar: the discriminator types, the path functions and the FHIR JSON property
// resourceType.
package slicematch

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/gofhir/validator/v2/pkg/jsoncompare"
	"github.com/gofhir/validator/v2/pkg/registry"
)

// Scope carries the resources a value sits in. Constraints read the first two as %resource and
// %rootResource (fhirpath.html#variables): the resource the value is in, and the resource that
// contains it when it is a contained resource, else the same one. Container is where references
// resolve: the Bundle, or the resource, being validated. Outer are the Bundles that hold
// Container, the innermost first, where resolve() looks after it, as the HL7 validator does.
type Scope struct {
	Resource     map[string]any
	RootResource map[string]any
	Container    map[string]any
	Outer        []map[string]any
}

// Conformer answers whether value conforms to profile (discriminator type "profile"). The
// implementation runs the full validation pipeline on the value, with a fresh result. A value that
// is a primitive comes as a registry.PrimitiveValue, its scalar with its "_key" sibling and its place.
type Conformer interface {
	Conforms(ctx context.Context, value any, profile *registry.StructureDefinition, scope Scope) bool
}

// Resolver follows a reference made from within scope (discriminator function resolve()): a
// contained resource of the resource that makes it, or an entry of scope's Container, else of the
// Bundles that hold it.
type Resolver interface {
	Resolve(ref string, scope Scope) (map[string]any, bool)
}

// ScopedResolver is a Resolver that also gives the scope of the resource it finds: the Bundle it
// was found in, and those that hold that one, where the resource's own references resolve; and the
// scope of a resource a path steps into, which the resource of scope holds (ScopeOf: a contained
// resource, a Bundle's entry). A Resolver that is not one leaves either in the scope it is in.
type ScopedResolver interface {
	Resolver
	ResolveScoped(ref string, scope Scope) (map[string]any, Scope, bool)
	ScopeOf(scope Scope, resource map[string]any) Scope
}

// Membership is the answer to a ValueSet membership question.
type Membership int

const (
	// MembershipUnknown means membership could not be determined, e.g. without terminology.
	MembershipUnknown Membership = iota
	// MembershipIn means the value is in the ValueSet.
	MembershipIn
	// MembershipOut means the value is not in the ValueSet.
	MembershipOut
)

// MemberChecker answers ValueSet membership, for discriminator values given by a required
// binding: value, of type typeCode ("" when not known).
type MemberChecker interface {
	InValueSet(ctx context.Context, valueSetURL string, value any, typeCode string) Membership
}

// NoteKind classifies a note.
type NoteKind int

const (
	// NoteCannotEvaluate means a discriminator could not be evaluated for a slice, which then
	// does not match: an unresolvable profile, no value source, an unsupported discriminator.
	NoteCannotEvaluate NoteKind = iota
	// NoteMembershipUnknown means a required-binding discriminator could not be decided because
	// ValueSet membership is unknown (decision D-6); the slice does not match.
	NoteMembershipUnknown
)

// Note explains why a slice could not be decided for an instance.
type Note struct {
	Kind    NoteKind
	Slice   *registry.ElementNode
	Message string
}

// Match is the outcome of resolving one instance.
type Match struct {
	// Node governs the instance: the first matching slice (or reslice), or the sliced element
	// itself when no slice matches.
	Node *registry.ElementNode
	// Matched reports whether Node is a slice that matched.
	Matched bool
	// AlsoMatch are the other slices at the same level that also matched (decision D-1).
	AlsoMatch []*registry.ElementNode
	// Notes explain slices that could not be decided.
	Notes []Note
}

// Matcher resolves instances to slices. It is safe for concurrent use.
type Matcher struct {
	reg       *registry.Registry
	conformer Conformer
	members   MemberChecker
}

// Option configures a Matcher.
type Option func(*Matcher)

// WithConformer sets the Conformer for "profile" discriminators. Without one, a profile
// discriminator cannot be evaluated.
func WithConformer(c Conformer) Option { return func(m *Matcher) { m.conformer = c } }

// WithMemberChecker sets the MemberChecker for values given by required bindings. Without one,
// membership is unknown.
func WithMemberChecker(c MemberChecker) Option { return func(m *Matcher) { m.members = c } }

// New returns a Matcher over the registry.
func New(reg *registry.Registry, opts ...Option) *Matcher {
	m := &Matcher{reg: reg}
	for _, o := range opts {
		o(m)
	}
	return m
}

// Request is one instance to resolve.
type Request struct {
	// SD is the StructureDefinition whose tree Node belongs to.
	SD *registry.StructureDefinition
	// Node is the sliced element (its Def declares slicing).
	Node *registry.ElementNode
	// Key is the JSON property the value was read from; it decides the type of a choice element.
	Key string
	// Value is the instance, one item of the element.
	Value any
	// Valueless reports a primitive present only through its "_key" sibling, with an id or
	// extensions and no value (json.html#primitive): it is there, of the type its key names, with
	// Value nil. A JSON null is no value and not this.
	Valueless bool
	// Primitive es el valor cuando es un primitivo, con el lugar donde está: un perfil de tipo que
	// declara el slice se comprueba sobre el escalar con su `_key` (Conformer.Conforms recibe un
	// registry.PrimitiveValue). El valor cero no es ninguno.
	Primitive registry.PrimitiveValue
	// Scope holds the resources the value sits in.
	Scope Scope
	// Resolver follows references for resolve(); it depends on the resource being validated.
	Resolver Resolver
	// Containment reports whether a resource is contained in another, for %rootResource.
	Containment func(container, resource map[string]any) bool
}

// Resolve returns the node that governs one instance of a sliced element.
func (m *Matcher) Resolve(ctx context.Context, req Request) Match {
	match := Match{Node: req.Node}
	if req.Node == nil || req.Node.Def.Slicing == nil {
		return match
	}
	var matched []*registry.ElementNode
	for _, slice := range req.Node.Slices {
		ok, notes := m.sliceMatches(ctx, req, slice)
		match.Notes = append(match.Notes, notes...)
		if ok {
			matched = append(matched, slice)
		}
	}
	if len(matched) == 0 {
		return match
	}
	match.Node, match.Matched, match.AlsoMatch = matched[0], true, matched[1:]

	// A matched slice that is itself sliced is resolved again among its reslices.
	if match.Node.Def.Slicing != nil && len(match.Node.Slices) > 0 {
		sub := req
		sub.Node = match.Node
		inner := m.Resolve(ctx, sub)
		match.Notes = append(match.Notes, inner.Notes...)
		if inner.Matched {
			match.Node = inner.Node
			match.AlsoMatch = append(match.AlsoMatch, inner.AlsoMatch...)
		}
	}
	return match
}

// sliceMatches reports whether the instance matches every discriminator of the slicing, for one
// slice.
func (m *Matcher) sliceMatches(ctx context.Context, req Request, slice *registry.ElementNode) (bool, []Note) {
	// Un slicing sin discriminador no asigna ningún slice, como el validador HL7 (InstanceValidator.sliceMatches:
	// «if (!slicer.getSlicing().hasDiscriminator()) return false; // cannot validate in this case»): el elemento es
	// una repetición sin slice (informativa si el slicing es open, error si es closed). Un discriminador es lo que
	// ElementDefinition.slicing.discriminator da para decidirlo; sin él, la especificación admite el slicing pero no
	// dice cómo asignar (el contenido «es difícil de procesar»).
	if len(req.Node.Def.Slicing.Discriminator) == 0 {
		return false, nil
	}
	var notes []Note
	constrained := false
	for _, d := range req.Node.Def.Slicing.Discriminator {
		v := m.discriminatorMatches(ctx, req, slice, d)
		if v.note != nil {
			notes = append(notes, *v.note)
		}
		if !v.ok {
			return false, notes
		}
		constrained = constrained || v.constrained
	}
	// A slice that none of the discriminators constrains cannot be told apart from the others;
	// the HL7 validator reports it as slicing that cannot be evaluated ("Could not match
	// discriminator for slice") rather than assigning every element to it.
	if !constrained {
		return false, append(notes, Note{Kind: NoteCannotEvaluate, Slice: slice,
			Message: fmt.Sprintf("%s: no discriminator constrains this slice", slice.Def.ID)})
	}
	return true, notes
}

// verdict is one discriminator's answer for one slice: whether the instance matches, whether the
// slice constrains the discriminated element at all, and why it could not be decided.
type verdict struct {
	ok          bool
	constrained bool
	note        *Note
}

// Discriminator types (ElementDefinition.slicing.discriminator.type).
const (
	discValue   = "value"
	discPattern = "pattern"
	discExists  = "exists"
	discType    = "type"
	discProfile = "profile"
)

func (m *Matcher) discriminatorMatches(ctx context.Context, req Request, slice *registry.ElementNode, d registry.Discriminator) verdict {
	cannot := func(format string, args ...any) verdict {
		return verdict{constrained: true, note: &Note{Kind: NoteCannotEvaluate, Slice: slice, Message: fmt.Sprintf(format, args...)}}
	}
	steps, err := parsePath(d.Path)
	if err != nil {
		return cannot("discriminator path %q: %v", d.Path, err)
	}

	start := cursor{sd: req.SD, node: slice, key: req.Key, typeCode: m.keyType(req.Node, req.Key)}
	w := walker{m: m, resolver: req.Resolver, scope: req.Scope}
	ends, err := w.walk(start, []any{req.Value}, req.Valueless, req.Primitive, steps)
	if err != nil {
		return cannot("%s: %v", slice.Def.ID, err)
	}

	// Each alternative (a type with several profiles) is decided on its own; the instance matches
	// when it matches any of them.
	var out verdict
	for _, group := range byBranch(ends) {
		if note := m.unresolvedPrimitiveProfile(slice, group); note != nil {
			// El slice declara para el primitivo un perfil que no se resuelve: HL7 no puede evaluar el slicing.
			out.constrained = true
			if out.note == nil {
				out.note = note
			}
			continue
		}
		v := m.decide(ctx, req, slice, group, d)
		if v.ok {
			return v
		}
		out.constrained = out.constrained || v.constrained
		if out.note == nil {
			out.note = v.note
		}
	}
	return out
}

// unresolvedPrimitiveProfile returns why the slicing of a primitive cannot be evaluated when the slice declares
// for it a type profile that does not resolve, and nil otherwise.
func (m *Matcher) unresolvedPrimitiveProfile(slice *registry.ElementNode, group []end) *Note {
	for _, e := range group {
		if len(e.profiles) == 0 || !e.isPresent() || !m.reg.IsPrimitiveTypeCode(e.typeCode) {
			continue
		}
		for _, p := range e.profiles {
			if psd, res := m.reg.ResolveCanonical(p); psd == nil {
				return &Note{Kind: NoteCannotEvaluate, Slice: slice,
					Message: fmt.Sprintf("profile %s on %s could not be resolved (%s)", p, slice.Def.ID, res)}
			}
		}
	}
	return nil
}

// decide evaluates one discriminator on one alternative. A slice that prohibits the element at the
// path (max 0) requires it to be absent, whatever the discriminator type.
func (m *Matcher) decide(ctx context.Context, req Request, slice *registry.ElementNode, group []end, d registry.Discriminator) verdict {
	present := anyPresent(group)
	for _, e := range group {
		if e.def != nil && e.def.Def.Max == "0" {
			return verdict{ok: !present, constrained: true}
		}
	}
	switch d.Type {
	case discValue, discPattern:
		return m.valueMatches(ctx, slice, group)
	case discExists:
		return existsMatches(slice, group)
	case discType:
		if len(allowedTypes(group)) == 0 {
			return verdict{ok: true}
		}
		return verdict{ok: m.typeMatches(group), constrained: true}
	case discProfile:
		return m.profileMatches(ctx, req, slice, group)
	}
	return verdict{constrained: true, note: &Note{Kind: NoteCannotEvaluate, Slice: slice,
		Message: fmt.Sprintf("discriminator type %q is not supported", d.Type)}}
}

// allowedTypes returns the types the slice allows where the walk ended.
func allowedTypes(group []end) []registry.Type {
	for _, e := range group {
		if e.def != nil && len(e.allowed) > 0 {
			return e.allowed
		}
	}
	return nil
}

// byBranch groups ends by alternative, keeping the order they were reached in.
func byBranch(ends []end) [][]end {
	idx := map[string]int{}
	var groups [][]end
	for _, e := range ends {
		i, ok := idx[e.branch]
		if !ok {
			i = len(groups)
			idx[e.branch] = i
			groups = append(groups, nil)
		}
		groups[i] = append(groups[i], e)
	}
	return groups
}

// valueMatches decides a value (or pattern) discriminator. The expected value comes, in the order
// the spec lists them, from a fixed value, a pattern, or a required binding on the slice's
// definition of the discriminated element; a fixed or pattern value may also sit on an ancestor
// that contains the rest of the path.
func (m *Matcher) valueMatches(ctx context.Context, slice *registry.ElementNode, ends []end) verdict {
	src, ok := findValueSource(ends)
	if !ok {
		// A slice that fixes no value for this discriminator is not constrained by it; another
		// discriminator must tell the slices apart (AU Core Observation.category:specificDiscipline
		// fixes coding.system but not coding.code). When none does, sliceMatches reports it.
		return verdict{ok: true}
	}
	actual := instanceValues(ends)
	if src.kind != sourceBinding {
		return verdict{ok: satisfiesAll(actual, src.expect), constrained: true}
	}
	// Required binding: the discriminated element is one value, which must be in the ValueSet
	// (FHIRPath memberOf takes a single item; the HL7 validator matches nothing otherwise).
	if len(actual) != 1 {
		return verdict{constrained: true}
	}
	if m.members == nil {
		return verdict{constrained: true, note: membershipUnknown(slice, src.valueSet)}
	}
	var v any
	_ = json.Unmarshal(actual[0], &v)
	switch m.members.InValueSet(ctx, src.valueSet, v, valueType(ends)) {
	case MembershipIn:
		return verdict{ok: true, constrained: true}
	case MembershipUnknown:
		return verdict{constrained: true, note: membershipUnknown(slice, src.valueSet)}
	}
	return verdict{constrained: true}
}

func membershipUnknown(slice *registry.ElementNode, vs string) *Note {
	return &Note{Kind: NoteMembershipUnknown, Slice: slice,
		Message: fmt.Sprintf("%s: membership in %s could not be determined", slice.Def.ID, vs)}
}

// satisfiesAll reports whether every expectation is met by some actual value: equal to a fixed
// value, or containing a pattern.
func satisfiesAll(actual []json.RawMessage, expect []expectation) bool {
	if len(expect) == 0 || len(actual) == 0 {
		return false
	}
	for _, e := range expect {
		eq := jsoncompare.DeepEqual
		if e.pattern {
			eq = jsoncompare.ContainsPattern
		}
		found := false
		for _, a := range actual {
			if eq(a, e.value) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// existsMatches decides an exists discriminator where the slice requires the element (min > 0);
// a prohibited element (max 0) is decided before this. A slice that does neither cannot be
// evaluated, as the HL7 validator reports: the discriminator is based on element existence, but
// the slice neither sets min>=1 nor max=0.
func existsMatches(slice *registry.ElementNode, ends []end) verdict {
	present := anyPresent(ends)
	for _, e := range ends {
		if e.def != nil && e.def.Def.Min > 0 {
			return verdict{ok: present, constrained: true}
		}
	}
	return verdict{constrained: true, note: &Note{Kind: NoteCannotEvaluate, Slice: slice,
		Message: fmt.Sprintf("%s: an exists discriminator, but the slice neither requires nor prohibits the element", slice.Def.ID)}}
}

// typeMatches decides a type discriminator: the instance's type must be one of the types the
// slice allows at the path, or derive from one (FHIRPath "is", as the HL7 validator tests it).
func (m *Matcher) typeMatches(ends []end) bool {
	seen := false
	for _, e := range ends {
		if !e.isPresent() {
			continue
		}
		seen = true
		if len(e.allowed) == 0 {
			return false
		}
		ok := false
		for _, t := range e.allowed {
			if t.Code == e.typeCode || m.reg.IsSubtype(e.typeCode, t.Code) {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	return seen
}

// profileMatches decides a profile discriminator: the instance must conform to one of the
// profiles the slice declares at the path (type.profile, or type.targetProfile after resolve()).
func (m *Matcher) profileMatches(ctx context.Context, req Request, slice *registry.ElementNode, ends []end) verdict {
	declared := false
	for _, e := range ends {
		declared = declared || len(e.profiles) > 0
	}
	if !declared {
		// A slice that declares no profile at the path does not constrain it; another
		// discriminator (typically type) tells the slices apart.
		return verdict{ok: true}
	}
	ok, note := m.profileConforms(ctx, req, slice, ends)
	return verdict{ok: ok, constrained: true, note: note}
}

// valueScope is the scope of e's value. A resource value is its own %resource. Its %rootResource
// is the resource containing it when it is contained there, else itself: a Bundle entry is not
// contained (fhirpath.html#variables). References still resolve in the same container. A datatype
// value keeps the resources it sits in, or those of the resource resolve() reached it in. A resource
// takes the scope its position gives it (ScopedResolver.ScopeOf), whichever way it was reached.
func (m *Matcher) valueScope(req Request, e end) Scope {
	scope := req.Scope
	if e.in != nil {
		scope = *e.in
	}
	res, _ := e.value.(map[string]any)
	if _, isResource := res[resourceTypeKey]; !isResource {
		return scope
	}
	if sr, scoped := req.Resolver.(ScopedResolver); scoped {
		// Todo recurso que llega a Conforms lleva el Scope que le da su posición, que el resolutor conoce,
		// también la raíz de una definición que resolve() alcanzó: el Scope de la cadena sirve a los pasos
		// siguientes de la ruta, no al perfil que se comprueba.
		return sr.ScopeOf(scope, res)
	}
	if e.def == nil || !m.reg.HoldsResource(e.def.Def) {
		return scope
	}
	root := res
	if req.Containment != nil && req.Containment(scope.RootResource, res) {
		root = scope.RootResource
	}
	return Scope{Resource: res, RootResource: root, Container: scope.Container, Outer: scope.Outer}
}

func (m *Matcher) profileConforms(ctx context.Context, req Request, slice *registry.ElementNode, ends []end) (bool, *Note) {
	seen := false
	for _, e := range ends {
		// A primitive with only an id or extensions is there, without a value (json.html#primitive).
		if e.value == nil && !e.prim.Valid() {
			continue
		}
		seen = true
		profiles := e.profiles
		if len(profiles) == 0 {
			continue
		}
		if m.conformer == nil {
			return false, &Note{Kind: NoteCannotEvaluate, Slice: slice,
				Message: fmt.Sprintf("%s: profile conformance cannot be checked", slice.Def.ID)}
		}
		conforms := false
		value := e.value
		if e.prim.Valid() {
			value = e.prim
		}
		for _, p := range profiles {
			psd, res := m.reg.ResolveCanonical(p)
			if psd == nil {
				return false, &Note{Kind: NoteCannotEvaluate, Slice: slice,
					Message: fmt.Sprintf("profile %s on %s could not be resolved (%s)", p, slice.Def.ID, res)}
			}
			if m.conformer.Conforms(ctx, value, psd, m.valueScope(req, e)) {
				conforms = true
				break
			}
		}
		if !conforms {
			return false, nil
		}
	}
	return seen, nil
}

// keyType returns the type a choice element's JSON property names: "valueQuantity" is
// "value[x]" of type Quantity (formats.html#choice), whether or not the element allows it, if its
// base declares it (Registry.ChoiceType). It is "" for an element that is not a choice.
func (m *Matcher) keyType(node *registry.ElementNode, key string) string {
	if !strings.HasSuffix(node.Name(), "[x]") {
		return ""
	}
	return m.reg.ChoiceType(node, key)
}

// resourceTypeKey is the FHIR JSON property that names a resource's type (json.html#resources).
const resourceTypeKey = "resourceType"

// IsResource dice si m es un recurso según el formato JSON (json.html#resources): un objeto cuya propiedad
// resourceType es un string no vacío. Un valor de otro tipo (un número, null, un objeto) o "" no nombra un tipo, así que
// m no es un recurso; si el nombre existe o no como tipo es otra pregunta. Es la única definición de «es un
// recurso» por sintaxis: el índice de posiciones y quien le pide un Scope la comparten (ADR-005).
func IsResource(m map[string]any) bool {
	name, _ := m[resourceTypeKey].(string)
	return name != ""
}

// anyPresent reports whether the instance has an element where any of ends stopped.
func anyPresent(ends []end) bool {
	for _, e := range ends {
		if e.isPresent() {
			return true
		}
	}
	return false
}

// instanceValues returns the instance values reached by a walk, as JSON.
func instanceValues(ends []end) []json.RawMessage {
	var out []json.RawMessage
	for _, e := range ends {
		if e.value == nil {
			continue
		}
		if b, err := json.Marshal(e.value); err == nil {
			out = append(out, b)
		}
	}
	return out
}

// valueType is the type of the instance's value where the walk ended, "" when none is known.
func valueType(ends []end) string {
	for _, e := range ends {
		if e.value != nil {
			return e.typeCode
		}
	}
	return ""
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
