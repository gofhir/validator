// Package validator provides a FHIR resource validator.
package validator

import (
	"context"
	"encoding/json"
	"fmt"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/gofhir/validator/v2/internal/bundleref"
	"github.com/gofhir/validator/v2/internal/jsonsource"
	"github.com/gofhir/validator/v2/internal/scopeindex"
	"github.com/gofhir/validator/v2/internal/slicerecord"
	"github.com/gofhir/validator/v2/pkg/binding"
	"github.com/gofhir/validator/v2/pkg/cardinality"
	"github.com/gofhir/validator/v2/pkg/constraint"
	"github.com/gofhir/validator/v2/pkg/extension"
	"github.com/gofhir/validator/v2/pkg/fixedpattern"
	"github.com/gofhir/validator/v2/pkg/issue"
	"github.com/gofhir/validator/v2/pkg/loader"
	"github.com/gofhir/validator/v2/pkg/location"
	"github.com/gofhir/validator/v2/pkg/logger"
	"github.com/gofhir/validator/v2/pkg/primitive"
	"github.com/gofhir/validator/v2/pkg/reference"
	"github.com/gofhir/validator/v2/pkg/registry"
	"github.com/gofhir/validator/v2/pkg/slicematch"
	"github.com/gofhir/validator/v2/pkg/slicing"
	"github.com/gofhir/validator/v2/pkg/specs"
	"github.com/gofhir/validator/v2/pkg/structural"
	"github.com/gofhir/validator/v2/pkg/terminology"
	"github.com/gofhir/validator/v2/pkg/typerules"
	"github.com/gofhir/validator/v2/pkg/ucumvalidator"
	"github.com/gofhir/validator/v2/pkg/walker"

	"github.com/gofhir/ucum/v4"
)

// Validator is the main FHIR resource validator.
type Validator struct {
	registry     *registry.Registry
	termRegistry *terminology.Registry
	loader       *loader.Loader
	config       *Config

	// Phase validators (reused across validations for caching)
	structValidator     *structural.Validator
	cardValidator       *cardinality.Validator
	primValidator       *primitive.Validator
	bindValidator       *binding.Validator
	extValidator        *extension.Validator
	refValidator        *reference.Validator
	constraintValidator *constraint.Validator
	slicingValidator    *slicing.Validator
	// matcher tells the slice a value belongs to, for the phases and the holders' profiles.
	matcher       *slicematch.Matcher
	ucumValidator *ucumvalidator.Validator
	typeRules     *typerules.Validator
	// positions reemplaza cómo una validación indexa las posiciones de sus recursos; solo lo fijan los tests.
	positions func(data map[string]any) *scopeindex.Index
}

// PackageSpec represents an additional FHIR package to load.
type PackageSpec struct {
	Name    string
	Version string
}

// ConformancePackage is a group of conformance resources tagged with their
// source FHIR package metadata. Use with WithConformancePackage so that
// Registry.GetProfilesByPackage and ValidateWithIG can correctly scope by IG.
type ConformancePackage struct {
	Name      string   // e.g., "hl7.fhir.us.core"
	Version   string   // e.g., "6.1.0"
	Resources [][]byte // FHIR conformance resource JSON bytes (StructureDefinition, ValueSet, etc.)
}

// Config holds the validator configuration.
type Config struct {
	FHIRVersion          string                   // e.g., "4.0.1", "4.3.0", "5.0.0"
	Profiles             []string                 // Additional profiles to validate against
	StrictMode           bool                     // Report every warning of the validation result as an error (see WithStrictMode)
	PackagePath          string                   // Path to FHIR package cache
	BasePackages         []PackageSpec            // The base packages to load instead of the version's embedded set
	AdditionalPackages   []PackageSpec            // Additional packages to load (e.g., US Core)
	PackageRegistry      string                   // Package registry to download missing packages from; empty downloads none
	PackageTgzPaths      []string                 // Paths to local .tgz package files
	PackageURLs          []string                 // URLs to remote .tgz package files
	PackageData          [][]byte                 // In-memory .tgz package bytes (e.g., from //go:embed)
	ConformanceResources [][]byte                 // Individual conformance resource JSON bytes (e.g., from DB)
	ConformancePackages  []ConformancePackage     // Conformance resources grouped by source IG package
	TerminologyProvider  terminology.Provider     // Optional external terminology provider
	TerminologyAuthority terminology.Authority    // Optional authoritative terminology port (replaces the base copy)
	ProfileResolver      registry.ProfileResolver // Optional external profile resolver for on-demand SD loading
	NoTerminology        bool                     // When true, skip all terminology/binding validation
	UnresolvedPolicy     UnresolvedPolicy         // How to report bindings no terminology source could decide
	DisplayLanguage      string                   // BCP-47 tag preferred when checking Coding.display
}

// UnresolvedPolicy decides what happens when no terminology source can decide a
// binding. Aliased from pkg/terminology, where the phase validators consume it.
type UnresolvedPolicy = terminology.UnresolvedPolicy

// Unresolved policies. See terminology.UnresolvedPolicy.
const (
	UnresolvedWarn  = terminology.UnresolvedWarn
	UnresolvedError = terminology.UnresolvedError
)

// Option is a functional option for configuring the validator.
type Option func(*Config)

// WithVersion sets the FHIR version.
func WithVersion(version string) Option {
	return func(c *Config) {
		c.FHIRVersion = version
	}
}

// WithProfile adds a profile URL to validate against.
func WithProfile(profileURL string) Option {
	return func(c *Config) {
		c.Profiles = append(c.Profiles, profileURL)
	}
}

// WithStrictMode enables strict mode: every warning of a validation result, best practices such
// as dom-6 included, is reported as an error. Nothing else of the issue changes, and information
// issues are left as they are. Warnings about missing dependencies and about unreadable files of a
// package go to the log, not to the result, so strict mode does not cover them.
func WithStrictMode(strict bool) Option {
	return func(c *Config) {
		c.StrictMode = strict
	}
}

// WithBasePackages sets the base packages to load, from the package cache, instead of the set the
// validator embeds for its FHIR version (the core package, terminology and extensions): to validate
// against given versions of them, such as the ones another validator uses. Any package missing
// from the set is not loaded.
func WithBasePackages(packages ...PackageSpec) Option {
	return func(c *Config) {
		c.BasePackages = append(c.BasePackages, packages...)
	}
}

// WithPackageRegistry sets the package registry (such as loader.DefaultRegistry) that packages
// missing from the package cache are downloaded from, into the cache: the packages added with
// WithPackage and the packages they depend on. Without it, nothing is downloaded, and a dependency
// missing from the cache is reported and not loaded.
func WithPackageRegistry(url string) Option {
	return func(c *Config) {
		c.PackageRegistry = url
	}
}

// WithPackagePath sets the FHIR package cache path.
func WithPackagePath(path string) Option {
	return func(c *Config) {
		c.PackagePath = path
	}
}

// WithPackage adds an additional FHIR package to load (e.g., US Core, IPS), from the package cache;
// New fails when it cannot be loaded.
// The packages it depends on are loaded too, transitively, in the versions it declares; see
// WithPackageRegistry for those missing from the cache.
func WithPackage(name, version string) Option {
	return func(c *Config) {
		c.AdditionalPackages = append(c.AdditionalPackages, PackageSpec{Name: name, Version: version})
	}
}

// WithPackageTgz adds a local .tgz package file to load.
func WithPackageTgz(path string) Option {
	return func(c *Config) {
		c.PackageTgzPaths = append(c.PackageTgzPaths, path)
	}
}

// WithPackageURL adds a remote .tgz package URL to load.
func WithPackageURL(url string) Option {
	return func(c *Config) {
		c.PackageURLs = append(c.PackageURLs, url)
	}
}

// WithPackageData loads a FHIR package from .tgz bytes in memory.
// Useful for packages embedded in the binary via //go:embed.
func WithPackageData(data []byte) Option {
	return func(c *Config) {
		c.PackageData = append(c.PackageData, data)
	}
}

// WithConformanceResources loads individual conformance resources (JSON bytes)
// directly into the validator's registry. Each entry should be a valid JSON
// FHIR conformance resource (StructureDefinition, ValueSet, CodeSystem, etc.).
//
// Resources loaded this way are tagged with PackageID "custom#0.0.0" — IG-scoped
// lookups via Registry.GetProfilesByPackage / ValidateWithIG will not find them.
// Prefer WithConformancePackage when the source IG metadata is known.
func WithConformanceResources(resources [][]byte) Option {
	return func(c *Config) {
		c.ConformanceResources = append(c.ConformanceResources, resources...)
	}
}

// WithConformancePackage loads conformance resources tagged with their source
// IG package metadata. Each StructureDefinition / ValueSet / CodeSystem will
// carry PackageID "<name>#<version>" so Registry.GetProfilesByPackage and
// ValidateWithIG can scope by IG.
//
// Use this when conformance resources originate from a known FHIR package but
// are stored outside the on-disk package cache (for example, in a database
// table populated by an IG-install pipeline).
func WithConformancePackage(name, version string, resources [][]byte) Option {
	return func(c *Config) {
		c.ConformancePackages = append(c.ConformancePackages, ConformancePackage{
			Name:      name,
			Version:   version,
			Resources: resources,
		})
	}
}

// WithTerminologyProvider sets an external terminology provider for validating
// codes in systems that cannot be expanded locally (e.g., SNOMED CT, LOINC).
// When configured, the validator delegates to this provider instead of silently
// accepting any code from external systems.
func WithTerminologyProvider(provider terminology.Provider) Option {
	return func(c *Config) {
		c.TerminologyProvider = provider
	}
}

// WithTerminologyAuthority delegates all terminology resolution to a, and skips
// loading the embedded base ValueSets/CodeSystems entirely.
//
// Use it for embedded deployments where the host already owns terminology — a
// FHIR server whose chain holds the base vocabularies, resources authored over
// its API, and any configured remote terminology server. It removes the second
// in-memory copy of the base terminology from the process, and lets binding
// validation see ValueSets and CodeSystems created after the validator was
// constructed, which a constructor-time snapshot cannot.
//
// Unlike WithTerminologyProvider — which supplements the local copies and is
// consulted only for systems that cannot be expanded locally — this replaces
// them. The authority answers every lookup, so it must be prepared to resolve
// the base vocabularies too. When both options are given, the authority wins.
func WithTerminologyAuthority(a terminology.Authority) Option {
	return func(c *Config) {
		c.TerminologyAuthority = a
	}
}

// WithUnresolvedPolicy decides how a binding that no terminology source could
// resolve is reported: UnresolvedWarn (default) accepts the code and records an
// informational issue, UnresolvedError treats it as a validation failure.
//
// The default matches the HL7 validator's -tx n/a behavior. Choose
// UnresolvedError for closed-world validation, where accepting an unchecked code
// is worse than rejecting it.
func WithUnresolvedPolicy(p UnresolvedPolicy) Option {
	return func(c *Config) {
		c.UnresolvedPolicy = p
	}
}

// WithDisplayLanguage sets the BCP-47 language preferred when checking
// Coding.display against the concept's display.
//
// Without it, display validation compares against whatever display the
// terminology source returns by default, which for the base FHIR packages is
// English. Set it when resources carry displays in another language, so a valid
// translation is not reported as a mismatch.
//
// When the terminology source cannot supply a display in the requested language,
// display validation is skipped rather than compared against a fallback.
func WithDisplayLanguage(lang string) Option {
	return func(c *Config) {
		c.DisplayLanguage = lang
	}
}

// WithNoTerminology disables all terminology/binding validation (the CLI's -no-terminology).
// It is not the HL7 Validator's "-tx n/a", which only leaves out a terminology server and still
// checks codes against the ValueSets and CodeSystems loaded, as this validator does by default.
func WithNoTerminology() Option {
	return func(c *Config) {
		c.NoTerminology = true
	}
}

// WithProfileResolver sets an external profile resolver for on-demand SD loading.
// When configured, the registry falls back to this resolver for profiles not found in memory.
// This is optional: in standalone mode (CLI), the validator pre-loads all SDs at init.
// In server mode, the server provides a resolver backed by its conformance store.
func WithProfileResolver(resolver registry.ProfileResolver) Option {
	return func(c *Config) {
		c.ProfileResolver = resolver
	}
}

// canonicalRef represents a parsed canonical reference with URL and optional version.
type canonicalRef struct {
	url     string
	version string
}

// ValidateMode represents the validation mode for the $validate operation.
// Per FHIR R4, mode affects which rules apply during validation.
type ValidateMode string

const (
	// ValidateModeNone means no specific mode — default validation rules apply.
	ValidateModeNone ValidateMode = ""

	// ValidateModeCreate validates as if the resource is being created.
	// Server-assigned fields (id, meta.versionId, meta.lastUpdated) are not required.
	ValidateModeCreate ValidateMode = "create"

	// ValidateModeUpdate validates as if the resource is being updated.
	// The id element must be present.
	ValidateModeUpdate ValidateMode = "update"

	// ValidateModeDelete validates as if the resource is being deleted.
	// Only the resource type and the id are checked; the rest of the content is ignored.
	ValidateModeDelete ValidateMode = "delete"
)

// validateConfig holds per-call validation options.
type validateConfig struct {
	profiles          []string
	canonicalProfiles []canonicalRef
	mode              ValidateMode
	ig                string // Package ID for IG-scoped validation (e.g., "hl7.fhir.us.core#6.1.0")
}

// ValidateOption configures a single Validate call.
type ValidateOption func(*validateConfig)

// ValidateWithProfile adds a profile URL to validate against for this call only.
// Does not modify the Validator's construction-time config.
func ValidateWithProfile(profileURL string) ValidateOption {
	return func(c *validateConfig) {
		c.profiles = append(c.profiles, profileURL)
	}
}

// ValidateWithCanonicalProfile adds a canonical reference (url|version) as a profile
// to validate against for this call only. The version is used for version-aware resolution.
// If no "|" is present, behaves like ValidateWithProfile.
func ValidateWithCanonicalProfile(canonical string) ValidateOption {
	return func(c *validateConfig) {
		url, version := registry.ParseCanonical(canonical)
		c.canonicalProfiles = append(c.canonicalProfiles, canonicalRef{url: url, version: version})
	}
}

// ValidateWithIG sets the implementation guide package for this call.
// When set, profiles from the specified IG that match the resource type are automatically
// added to validation. The ig parameter is a package ID (e.g., "hl7.fhir.us.core#6.1.0").
// The IG package must have been loaded at construction time via WithPackage.
//
// See https://hl7.org/fhir/R4/resource-operation-validate.html
func ValidateWithIG(ig string) ValidateOption {
	return func(c *validateConfig) {
		c.ig = ig
	}
}

// ValidateWithMode sets the validation mode for this call.
// Per FHIR R4, mode affects which rules apply:
//   - "create": server-assigned fields (id, meta.versionId, meta.lastUpdated) are not required
//   - "update": id must be present
//   - "delete": only resourceType and id are checked, and the rest of the content is ignored. The
//     id must be present and valid for the type, and the type known. Validate is not given the URL
//     that names the resource to delete, so the body's resourceType and id stand for it. Whether the
//     resource exists and may be deleted is for the server to check.
//
// See https://hl7.org/fhir/R4/resource-operation-validate.html
func ValidateWithMode(mode ValidateMode) ValidateOption {
	return func(c *validateConfig) {
		c.mode = mode
	}
}

// basePackages loads the packages of the FHIR version validated, with registries of them when the
// embeddedBase hook already holds them. Base packages the configuration names are loaded without
// the hook.
func basePackages(l *loader.Loader, config *Config) (packages []*loader.Package, reg *registry.Registry, term *terminology.Registry, err error) {
	if len(config.BasePackages) == 0 && embeddedBase != nil {
		packages, reg, term, err = embeddedBase(config.FHIRVersion)
		if err != nil || len(packages) > 0 {
			return packages, reg, term, err
		}
	}
	packages, err = loadBase(l, config)
	return packages, nil, nil, err
}

// buildTerminology builds the terminology registry of the packages loaded. When base is a registry
// of the first baseCount of them already, only the rest are loaded into it. Under a terminology
// authority none is loaded, and base is not used.
func buildTerminology(config *Config, base *terminology.Registry, packages []*loader.Package, baseCount int) (*terminology.Registry, error) {
	termReg, termLoadInto := base, packages[baseCount:]
	if termReg == nil || config.TerminologyAuthority != nil {
		termReg, termLoadInto = terminology.NewRegistry(), packages
		termReg.SetFHIRVersion(config.FHIRVersion)
	}

	if config.TerminologyAuthority != nil {
		// The host owns terminology resolution, so parsing our own copy of the
		// base ValueSets/CodeSystems would be dead weight — this is where the
		// duplicate in-memory copy is avoided.
		termReg.SetAuthority(config.TerminologyAuthority)
		logger.Debug("  Terminology authority configured; base terminology not loaded")
	} else {
		if err := termReg.LoadFromPackages(termLoadInto); err != nil {
			return nil, fmt.Errorf("failed to load terminology: %w", err)
		}
		logger.Debug("  Indexed %d ValueSets, %d CodeSystems", termReg.ValueSetCount(), termReg.CodeSystemCount())

		if config.TerminologyProvider != nil {
			termReg.SetProvider(config.TerminologyProvider)
			logger.Debug("  External terminology provider configured")
		}
	}
	return termReg, nil
}

// New creates a new Validator with the given options. It fails when a package asked for (WithPackage,
// WithPackageTgz, WithPackageURL, WithPackageData, WithConformanceResources or
// WithConformancePackage) cannot be loaded, or is the core package of another FHIR version than the
// one validated; a missing dependency of a package, or an unreadable file in one, is only logged.
func New(opts ...Option) (*Validator, error) {
	startTime := time.Now()
	startMem := getMemUsage()

	config := &Config{
		FHIRVersion: "4.0.1", // Default to R4
	}

	for _, opt := range opts {
		opt(config)
	}

	logger.Info("Initializing FHIR Validator v%s", config.FHIRVersion)
	logger.Info("  Memory at start: %s", formatBytes(startMem))

	l := loader.NewLoader(config.PackagePath)
	logger.Debug("Package cache: %s", l.BasePath())

	// Load packages for the specified FHIR version (embedded-first, fallback to disk)
	logger.Info("Loading FHIR packages...")
	loadStart := time.Now()
	packages, baseReg, baseTerm, err := basePackages(l, config)
	if err != nil {
		return nil, fmt.Errorf("failed to load FHIR packages: %w", err)
	}

	base := len(packages)

	// Load the packages asked for (e.g., US Core, IPS), then those they depend on.
	packages, err = loadRequested(l, config, packages)
	if err != nil {
		return nil, fmt.Errorf("failed to load the requested packages: %w", err)
	}
	packages = append(packages, loadDependencies(l, config, packages, packages[base:])...)

	loadDuration := time.Since(loadStart)

	// Log loaded packages
	totalResources := 0
	for _, pkg := range packages {
		logger.Info("  Loaded %s#%s (%d resources, %d read when needed)", pkg.Name, pkg.Version, len(pkg.Resources), len(pkg.Deferred))
		totalResources += len(pkg.Resources) + len(pkg.Deferred)
		for _, u := range pkg.Unreadable {
			logger.Warn("  Ignored %s in %s#%s: %v", u.Name, pkg.Name, pkg.Version, u.Err)
		}
	}
	afterLoadMem := getMemUsage()
	logger.Info("  Total: %d resources from %d packages in %v", totalResources, len(packages), loadDuration.Round(time.Millisecond))
	logger.Info("  Memory after load: %s (+%s)", formatBytes(afterLoadMem), formatBytes(afterLoadMem-startMem))

	// Create and populate the registry
	logger.Info("Building StructureDefinition registry...")
	registryStart := time.Now()
	reg, loadInto := baseReg, packages[base:]
	if reg == nil {
		reg, loadInto = registry.New(), packages
		reg.SetFHIRVersion(config.FHIRVersion)
	}
	if err := reg.LoadFromPackages(loadInto); err != nil {
		return nil, fmt.Errorf("failed to load StructureDefinitions: %w", err)
	}
	registryDuration := time.Since(registryStart)
	afterRegistryMem := getMemUsage()

	logger.Info("  Indexed %d StructureDefinitions, %d types in %v", reg.Count(), reg.TypeCount(), registryDuration.Round(time.Millisecond))
	logger.Info("  Memory after registry: %s (+%s)", formatBytes(afterRegistryMem), formatBytes(afterRegistryMem-afterLoadMem))

	// Create and populate the terminology registry
	logger.Debug("Building terminology registry...")
	termReg, err := buildTerminology(config, baseTerm, packages, base)
	if err != nil {
		return nil, err
	}

	if config.ProfileResolver != nil {
		reg.SetResolver(config.ProfileResolver)
		logger.Debug("  External profile resolver configured")
	}

	totalDuration := time.Since(startTime)
	totalMemUsed := getMemUsage() - startMem
	logger.Info("Validator ready in %v (total memory: %s)", totalDuration.Round(time.Millisecond), formatBytes(totalMemUsed))

	// Create phase validators (reused across validations for caching)
	v := &Validator{
		registry:     reg,
		termRegistry: termReg,
		loader:       l,
		config:       config,
	}

	// Initialize phase validators
	v.structValidator = structural.New(reg)
	v.primValidator = primitive.New(reg)
	v.bindValidator = binding.New(reg, termReg)
	v.bindValidator.SetUnresolvedPolicy(config.UnresolvedPolicy)
	v.bindValidator.SetDisplayLanguage(config.DisplayLanguage)
	v.extValidator = extension.New(reg, termReg, v.primValidator)
	// Extension values are bound like any other element's, by the binding phase's walk, under the
	// definition the extension's url names.
	v.bindValidator.SetDefinitions(v.extValidator)
	// An extension is checked against the definition its url names by the phases that walk
	// definitions, as by the element that holds it.
	v.cardValidator = cardinality.New(reg, cardinality.WithDefinitions(v.extValidator))
	// A reference's target is checked against the profiles its element allows with the same
	// conformance check and resolution slice matching uses; an extension's value under the
	// definition its url names.
	v.refValidator = reference.New(reg, reference.WithTargets(conformer{v: v, assume: true}),
		reference.WithDefinitions(v.extValidator))
	// Pass termRegistry to constraint validator for memberOf() support.
	// When NoTerminology is set, pass nil to disable terminology in FHIRPath.
	constraintTermReg := termReg
	if config.NoTerminology {
		constraintTermReg = nil
	}
	// One slice matcher for the phases that tell the slice a value belongs to, so that they
	// assign it to the same one.
	matcher := slicematch.New(reg,
		slicematch.WithConformer(conformer{v: v}),
		slicematch.WithMemberChecker(memberChecker{v: v}),
	)
	// The constraint phase's walk checks each value against every definition that governs it: its
	// invariants, and its fixed and pattern values (plan B, B3).
	v.constraintValidator = constraint.New(reg, constraintTermReg, constraint.WithMatcher(matcher),
		constraint.WithDefinitions(v.extValidator), constraint.WithValueChecker(fixedpattern.NewChecker()),
		constraint.WithHolderProfiles(holderProfiles{v: v}))
	// An extension's context invariants are evaluated as the profiles' invariants are.
	v.extValidator.SetFHIRPathEvaluator(contextScopes{v.constraintValidator})
	v.slicingValidator = slicing.NewWithMatcher(reg, matcher, slicing.WithDefinitions(v.extValidator))
	v.matcher = matcher

	v.ucumValidator = initUCUMValidator(reg)
	v.typeRules = typerules.New(reg)
	v.typeRules.SetDefinitions(v.extValidator)

	return v, nil
}

// initUCUMValidator creates the UCUM validator for Quantity.code validation.
func initUCUMValidator(reg *registry.Registry) *ucumvalidator.Validator {
	ucumSvc, err := ucum.New()
	if err != nil {
		logger.Warn("Could not initialize UCUM service: %v", err)
		return nil
	}
	return ucumvalidator.New(reg, ucumSvc)
}

// getMemUsage returns the current memory allocation in bytes.
func getMemUsage() uint64 {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.Alloc
}

// formatBytes formats bytes as human-readable string.
func formatBytes(b uint64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := uint64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}

// Validate validates a FHIR resource and returns the validation result.
// According to the FHIR specification, when a resource declares multiple profiles
// in meta.profile, it MUST be valid against ALL of them.
// Optional ValidateOption parameters allow per-call configuration (e.g., ValidateWithProfile).
//
// A profile asked for (WithProfile, ValidateWithProfile, ValidateWithCanonicalProfile,
// ValidateWithIG) that cannot be used is an error, ErrRequestedProfile, with no Result.
func (v *Validator) Validate(ctx context.Context, resource []byte, opts ...ValidateOption) (*issue.Result, error) {
	startTime := time.Now()

	// Apply per-call options
	var vc validateConfig
	for _, opt := range opts {
		opt(&vc)
	}

	// Validate mode parameter
	if vc.mode != ValidateModeNone && vc.mode != ValidateModeCreate && vc.mode != ValidateModeUpdate && vc.mode != ValidateModeDelete {
		return nil, fmt.Errorf("invalid validation mode %q: must be \"create\", \"update\", or \"delete\"", vc.mode)
	}

	// Check for context cancellation
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	// Los perfiles pedidos se resuelven antes de leer el recurso, en todos los modos: el resultado no depende de él.
	requested, err := v.resolveRequested(ctx, &vc)
	if err != nil {
		return nil, err
	}

	result := issue.NewResult()
	result.Stats = &issue.Stats{
		ResourceSize: len(resource),
	}

	// Un BOM de UTF-8 al inicio no es parte del documento (RFC 8259 §8.1): se quita antes de leer, así duplicados,
	// codificación, decodificación y ubicaciones usan los mismos bytes. ResourceSize conserva el tamaño recibido.
	resource = jsonsource.TrimBOM(resource)

	// Parse JSON once - this parsed data will be shared across all validation phases
	// Un nombre repetido en un objeto vale su primer valor (json.html): lo que sigue lee la entrada sin los
	// miembros repetidos, del mismo largo.
	data, resource, duplicates, badStrings, err := readResource(resource)
	if err != nil {
		// Las fallas de codificación van antes que todo lo demás, también si json.Unmarshal falla con JSON válido
		// (un número que se desborda).
		reportBadStrings(result, badStrings, resource)
		result.AddError(issue.CodeStructure, fmt.Sprintf("Invalid JSON: %v", err))
		result.Stats.Duration = time.Since(startTime).Nanoseconds()
		return result, nil
	}

	// Extract resourceType and meta from parsed data
	resourceType, _ := data["resourceType"].(string)
	result.Stats.ResourceType = resourceType

	if resourceType == "" {
		structural.ReportNoResourceType(result, data)
		result.Stats.Duration = time.Since(startTime).Nanoseconds()
		return result, nil
	}

	// Los nombres repetidos van primero, en el orden de la fuente.
	reportDuplicates(result, duplicates, resource)
	// Luego las fallas de codificación (json.html: UTF-8), de la fuente original.
	reportBadStrings(result, badStrings, resource)
	nDuplicates := len(result.Issues) // los duplicados y los de codificación van con la ruta de la fuente

	// Los perfiles de la IG para este tipo solo se conocen aquí; se comprueban en todos los modos.
	if err := v.addIGProfiles(ctx, vc.ig, resourceType, &requested.perCall); err != nil {
		return nil, err
	}

	// Mode-specific validation: update and delete require the id.
	v.validateMode(vc.mode, data, resourceType, result)
	if vc.mode == ValidateModeDelete {
		v.validateDelete(ctx, data, resource, resourceType, result)
		result.Stats.Duration = time.Since(startTime).Nanoseconds()
		return result, nil
	}

	// Get core resource StructureDefinition (always validate against this)
	coreURL, coreSD := v.coreDefinition(resourceType, result)
	if coreSD == nil {
		result.Stats.Duration = time.Since(startTime).Nanoseconds()
		return result, nil
	}

	// The shape of every value, checked once against the resource's type, as the HL7 validator's
	// parser reads it: a value written otherwise than its element says is reported (at its path as
	// written) and dropped, so that no phase reads it (an invariant of the element that holds it
	// included), and the items after it are renumbered.
	written := resource
	var locate, express func(i int, path string) string
	ctx, resource, locate, express = v.normalize(ctx, data, resource, coreSD, result, result.Issues[:nDuplicates])
	ctx = withTypeDefinition(ctx, coreSD)

	// Extract meta.profile if present
	metaProfiles := extractMetaProfiles(data)

	resolvedProfiles, profileURLs, explicit := v.gatherProfiles(ctx, vc.ig, resourceType, data, metaProfiles, requested, result)

	// Determine which profiles to validate against
	// If custom profiles found, validate against all of them
	// If no custom profiles, validate against core only
	var profilesToValidate []*registry.StructureDefinition
	var profileURLsToValidate []string

	if len(resolvedProfiles) > 0 {
		profilesToValidate = resolvedProfiles
		profileURLsToValidate = profileURLs
		result.Stats.IsCustomProfile = true
	} else {
		profilesToValidate = []*registry.StructureDefinition{coreSD}
		profileURLsToValidate = []string{coreURL}
		result.Stats.IsCustomProfile = false
	}

	// Store first profile URL for stats (backward compatibility)
	result.Stats.ProfileURL = profileURLsToValidate[0]

	// Log validation info
	logger.Info("Validating %s (%s, %d bytes) against %d profile(s)",
		resourceType,
		formatBytes(uint64(len(resource))),
		len(resource),
		len(profilesToValidate),
	)
	for _, url := range profileURLsToValidate {
		logger.Debug("  Profile: %s", url)
	}

	// Emit informational issue about profiles being validated
	if len(profileURLsToValidate) > 1 {
		result.AddIssue(issue.Issue{
			Severity:    issue.SeverityInformation,
			Code:        issue.CodeInformational,
			Diagnostics: fmt.Sprintf("Validating against %d profiles: %v", len(profileURLsToValidate), profileURLsToValidate),
		})
	}

	// Validate against ALL profiles
	// According to FHIR spec, resource must be valid against all claimed profiles
	// Pass parsed data to avoid re-parsing JSON in each phase
	// Conformance checks made by slice matching share one memo for this validation, and read the
	// resource's numbers as the JSON spells them.
	ctx = withExact(ctx, data, resource)
	// El Scope de cada recurso de la validación, por su posición, una sola vez: después de normalizar
	// la forma y antes de elegir holders o comprobar conformidad (scopeindex).
	positions := v.buildPositions(data)
	ctx = scopeindex.With(ctx, positions)
	ctx = withConformState(ctx)
	ctx = registry.WithProfileChooser(ctx, typeChooser{v: v})
	ctx = reference.WithIndexes(ctx)
	// Una entry cuyo recurso no es un recurso sigue siendo un destino de referencia: lo que Normalize quitó, y lo
	// que sigue escrito y no es un recurso (ADR-005).
	lost := normalizedIn(ctx).LostResource
	ctx = bundleref.WithClassifier(ctx, bundleref.NewClassifier(v.registry, lost))
	ctx = walker.WithDiscoveries(ctx)
	ctx = constraint.WithReportScope(ctx)
	ctx = withExtensionScope(ctx)
	ctx = slicerecord.With(ctx)
	ctx = walker.WithHeldDefinitions(withHolderGroups(ctx), v.heldDefinitions)
	ctx = withExplicitProfiles(ctx, explicit)
	reported := map[string]int{}
	var nested map[string]bool
	if len(profilesToValidate) > 1 {
		nested = v.nestedPaths(ctx, data, resourceType)
	}
	for _, sd := range profilesToValidate {
		from := len(result.Issues)
		v.validateAgainstProfile(ctx, data, resource, sd, nil, result)
		// An issue a profile validated before already reported is reported once, but for a
		// cardinality a root profile sets, which HL7 reports with each profile (HL7: "(from X)").
		// An issue cannot name the profile it comes from, so one in a resource the resource holds,
		// whose own profiles are the same whatever root profile holds it, is reported once.
		result.Issues = dropReported(result.Issues, from, reported, nested)
	}

	// La misma invariante que falla con el mismo texto en una ubicación, como error y como advertencia, queda como error
	// (entre todos los perfiles validados).
	result.Issues = constraint.CollapseSeverities(ctx, result.Issues)
	// Al final y en un solo punto: la elección de slices y perfiles decide con las severidades de cada comprobación.
	v.applyStrictMode(result.Issues)
	result.Stats.Duration = time.Since(startTime).Nanoseconds()

	// Located in the source as written: the issues of the shape check name its paths, the others
	// the resource as left, renumbered.
	enrichLocations(written, result, locate)
	rewriteExpressions(result, express)

	logger.Info("Validated %s in %.3fms: %d errors, %d warnings",
		resourceType,
		result.Stats.DurationMs(),
		result.ErrorCount(),
		result.WarningCount(),
	)

	return resultOrAbort(result, positions.Err())
}

// applyStrictMode sube a error, con StrictMode, la severidad de cada warning; no toca nada más de los issues.
func (v *Validator) applyStrictMode(issues []issue.Issue) {
	if !v.config.StrictMode {
		return
	}
	for i := range issues {
		if issues[i].Severity == issue.SeverityWarning {
			issues[i].Severity = issue.SeverityError
		}
	}
}

// resultOrAbort devuelve result o, si el índice de posiciones falló (se le pidió un recurso que no
// tiene: un defecto del validador, no un hallazgo sobre el recurso), solo ese error: lo que la
// validación evaluó después del fallo no tiene un Scope en que apoyarse, así que no se da resultado.
func resultOrAbort(result *issue.Result, failure error) (*issue.Result, error) {
	if failure != nil {
		return nil, failure
	}
	return result, nil
}

// readResource decodes resource. Si un objeto repite un nombre, devuelve la entrada sin los miembros repetidos
// (del mismo largo: mismos offsets, líneas y cols), decodificada, y los duplicados. Un valor que se quita
// y que float64 no representa no impide validar, así que se busca también si json.Unmarshal falla pero la
// entrada es JSON válido.
// También devuelve los strings con falla de codificación de la fuente original, miembros repetidos incluidos
// (la regla es sobre los bytes del documento), aunque json.Unmarshal falle con JSON válido.
func readResource(resource []byte) (data map[string]any, kept []byte, duplicates []jsonsource.Duplicate, bad []jsonsource.BadString, err error) {
	err = json.Unmarshal(resource, &data)
	if err != nil && !json.Valid(resource) {
		return nil, resource, nil, nil, err
	}
	bad = jsonsource.Strings(resource)
	if duplicates = jsonsource.Duplicates(resource); len(duplicates) == 0 {
		return data, resource, nil, bad, err
	}
	kept = jsonsource.Blank(resource, duplicates)
	data = nil
	err = json.Unmarshal(kept, &data)
	return data, kept, duplicates, bad, err
}

// reportBadStrings agrega un issue por string con falla, con la posición (línea y columna en bytes, desde 1) de su
// comilla de apertura. Vienen en el orden de la fuente.
func reportBadStrings(result *issue.Result, bad []jsonsource.BadString, resource []byte) {
	line, lineStart, at := 1, 0, 0
	for _, b := range bad {
		for ; at < b.Offset; at++ {
			if resource[at] == '\n' {
				line, lineStart = line+1, at+1
			}
		}
		id := issue.DiagStructureInvalidUTF8
		if b.Defect == jsonsource.LoneSurrogate {
			id = issue.DiagStructureLoneSurrogate
		}
		kind := "string value"
		if b.IsName {
			kind = "property name"
		}
		result.AddErrorWithID(id, map[string]any{"kind": kind, "value": b.Value}, b.Expression)
		result.Issues[len(result.Issues)-1].Location = &issue.Location{Line: line, Column: at - lineStart + 1}
	}
}

// reportDuplicates agrega un issue por nombre repetido, con la posición (línea y columna, desde 1) del objeto que lo contiene.
// Sin resourceType de la raíz no se informan (como HL7: la entrada no es un recurso).
func reportDuplicates(result *issue.Result, duplicates []jsonsource.Duplicate, resource []byte) {
	if len(duplicates) == 0 {
		return
	}
	// La posición se calcula en una pasada, en el orden de los offsets.
	order := make([]int, len(duplicates))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(a, b int) int { return duplicates[a].Object - duplicates[b].Object })
	locations := make([]*issue.Location, len(duplicates))
	line, lineStart, at := 1, 0, 0
	for _, i := range order {
		for ; at < duplicates[i].Object; at++ {
			if resource[at] == '\n' {
				line, lineStart = line+1, at+1
			}
		}
		locations[i] = &issue.Location{Line: line, Column: at - lineStart + 1}
	}
	for i, d := range duplicates {
		result.AddErrorWithID(issue.DiagStructureDuplicateProperty, map[string]any{"name": d.Name}, d.Expression)
		result.Issues[len(result.Issues)-1].Location = locations[i]
	}
}

// normalize checks the shape of every value of data, parsed from raw, against coreSD, the
// resource's type, once, as the HL7 validator's parser reads it: a value written otherwise than its
// element says is reported (at its path as written) and dropped, so that no phase reads it (an
// invariant of the element that holds it included), and the items after it are renumbered. It
// returns the context holding the resource as left, its JSON, and how to locate an issue in raw:
// the shape issues by their paths, the others by theirs as written.
func (v *Validator) normalize(ctx context.Context, data map[string]any, raw []byte, coreSD *registry.StructureDefinition, result *issue.Result, written []issue.Issue) (left context.Context, leftRaw []byte, locate, express func(i int, path string) string) {
	n := v.structValidator.Normalize(data, raw, coreSD)
	asWritten := &writtenIssues{keys: map[string]bool{}}
	for _, is := range written {
		// Los nombres repetidos ya van con la ruta de la fuente. express la volvería a leer como una ruta de
		// FHIRPath simple y cambiaría un nombre delimitado, como `a.b[01].c` (code review, ronda 1, hallazgo 2).
		asWritten.add(is)
	}
	for _, is := range n.Issues.Issues {
		asWritten.add(is)
	}
	result.Merge(n.Issues)
	issue.ReleaseResult(n.Issues)
	n.Issues = nil
	locate = func(i int, path string) string {
		if asWritten.has(result.Issues[i]) {
			return path
		}
		return n.Written(path)
	}
	express = func(i int, path string) string {
		if asWritten.has(result.Issues[i]) {
			return path
		}
		return n.WrittenResources(path)
	}
	return withWrittenIssues(withNormalized(ctx, n), asWritten), n.Raw, locate, express
}

// structuralPhase checks data's structure against sd. The HL7 validator's parser reports these, at
// the paths the source writes: a value of the resource validated (vs nil) is named as written.
func (v *Validator) structuralPhase(ctx context.Context, data map[string]any, sd *registry.StructureDefinition, vs *valueScope, result *issue.Result, skip bool) {
	if skip {
		return
	}
	structResult := v.structValidator.ValidateDataSkipping(data, sd, normalizedIn(ctx).Placeholder)
	if n := normalizedIn(ctx); vs == nil && n != nil {
		asWritten := writtenIssuesIn(ctx)
		for i := range structResult.Issues {
			for j, e := range structResult.Issues[i].Expression {
				structResult.Issues[i].Expression[j] = writtenExpression(n, structResult.Issues[i], e)
			}
			asWritten.add(structResult.Issues[i]) // located by its path as it is
		}
	}
	result.Merge(structResult)
	issue.ReleaseResult(structResult)
}

// writtenExpression es la expresión e de iss tal como la escribe la fuente. En una desconocida con la expresión padre +
// clave, la clave es literal: solo se traduce el dueño y se le agrega la clave tal cual (una clave `contact[0]` no es
// el índice del arreglo que la normalización le dio a `contact`).
func writtenExpression(n *structural.Normalized, iss issue.Issue, e string) string {
	if iss.MessageID == string(issue.DiagStructureUnknownElement) {
		if key, ok := strings.CutPrefix(iss.Diagnostics, "Unknown element '"); ok {
			if key, ok = strings.CutSuffix(key, "'"); ok {
				if owner, ok := strings.CutSuffix(e, "."+key); ok {
					return n.Written(owner) + "." + key
				}
			}
		}
	}
	return n.Written(e)
}

// primitivePhase checks data's primitive values against sd, unless skip.
func (v *Validator) primitivePhase(ctx context.Context, data map[string]any, sd *registry.StructureDefinition, result *issue.Result, skip bool) {
	if skip {
		return
	}
	primResult := v.primValidator.ValidateDataContext(ctx, data, sd)
	result.Merge(primResult)
	issue.ReleaseResult(primResult)
}

// ucumPhase checks the UCUM codes of data's Quantities, unless skip.
func (v *Validator) ucumPhase(ctx context.Context, data map[string]any, sd *registry.StructureDefinition, result *issue.Result, skip bool) {
	if v.ucumValidator != nil && !skip {
		v.ucumValidator.ValidateDataContext(ctx, data, sd, result)
	}
}

// typeRulesPhase comprueba las reglas de un tipo de dato que salen del texto de la especificación (typerules,
// ADR-007), salvo que skip: sobre los valores debajo del comprobado, nunca sobre ese valor mismo (plan
// 2026-12-09, sección 12). La validación que informa (vs nil) parte de la definición core del tipo del
// recurso, sea cual sea el perfil pedido: el tipo de una posición no depende de un perfil (sección 13); una
// comprobación de conformidad parte de la definición que comprueba.
func (v *Validator) typeRulesPhase(ctx context.Context, data map[string]any, sd *registry.StructureDefinition, vs *valueScope, result *issue.Result, skip bool) {
	if v.typeRules == nil || skip {
		return
	}
	if vs == nil {
		if rt, _ := data[resourceTypeKey].(string); rt != "" {
			if core := v.registry.GetByType(rt); core != nil {
				sd = core
			}
		}
	}
	// Said either way: the context of a conformance check comes from the walk that reaches it, which may be one
	// that does not judge them.
	ctx = typerules.WithResourceRules(ctx, firstResourceRules(ctx, data))
	v.typeRules.ValidateDataContext(ctx, data, sd, result)
}

// contentJudged tells the objects whose content the shape check judged, which the invariant that an
// element have content is not to judge again (nil-safe: none judged); a value checked for
// conformance (vs) is judged on its content as written: an empty one has none.
func contentJudged(ctx context.Context, vs *valueScope) func(map[string]any) bool {
	if vs != nil {
		return normalizedIn(ctx).HadContent
	}
	return normalizedIn(ctx).ContentJudged
}

// ValidateAgainstProfile runs all validation phases against a single profile.
// Data is the pre-parsed JSON map, rawJSON is kept for phases that need raw bytes (constraint/fhirpath).
// The value scope is nil for the resource being validated, and set for a value checked for
// conformance inside it (a slice's profile discriminator), which may be a datatype or an extension.
func (v *Validator) validateAgainstProfile(ctx context.Context, data map[string]any, rawJSON []byte, sd *registry.StructureDefinition, vs *valueScope, result *issue.Result) {
	// The walks check the resources data holds against what sd's holders name for them.
	ctx = withRootScope(walker.WithRootDefinition(ctx, sd), data, vs)

	// Phase 1: Structural validation (uses cached element indexes)
	// A value checked for the profile alone (valueScope.profileOnly) leaves out the phases that judge
	// the content its type gives it whatever the profile: shape, primitives and UCUM.
	profileOnly := vs != nil && vs.profileOnly
	v.structuralPhase(ctx, data, sd, vs, result, profileOnly)
	result.Stats.PhasesRun++

	// Phase 2: Cardinality validation
	cardResult := v.cardValidator.ValidateDataContext(ctx, data, sd)
	result.Merge(cardResult)
	issue.ReleaseResult(cardResult)
	result.Stats.PhasesRun++

	// Phase 3: Primitive type validation (uses cached regex)
	v.primitivePhase(ctx, data, sd, result, profileOnly)
	result.Stats.PhasesRun++

	// Phase 5: Extension validation. What it checks depends on no profile: an extension against its
	// own definition, and where it is used. It runs once per instance in a validation, not once per
	// declared profile.
	if firstExtensionCheck(ctx, data) {
		v.extValidator.ValidateDataWith(ctx, v.extensionData(ctx, data, rawJSON, vs), sd, result)
		v.datatypeContexts(ctx, data, sd, vs, result)
	}
	result.Stats.PhasesRun++

	// Phase 7: Constraint validation (FHIRPath, uses cached expressions)
	// Build constraint options: pass Bundle data for resolve() support.
	constraintOpts := &constraint.ValidateOptions{}
	if resourceType, _ := data["resourceType"].(string); resourceType == "Bundle" {
		constraintOpts.BundleData = data
	}
	if vs != nil {
		constraintOpts = vs.constraintOptions()
		constraintOpts.Primitive = vs.primitive
	}
	// Slice matching shares what it learns about a value with the slicing phase by the value's
	// identity: both read the same parse.
	constraintOpts.Data = data
	constraintOpts.Exact = exactIn(ctx)
	constraintOpts.Resolver, constraintOpts.Containment = referenceResolver{ctx: ctx}, constraint.IsContainedIn
	constraintOpts.ContentJudged = contentJudged(ctx, vs)
	constraintOpts.ExplicitProfile = vs == nil && isExplicitProfile(ctx, sd)
	v.constraintValidator.Validate(ctx, rawJSON, sd, constraintOpts, result)
	result.Stats.PhasesRun++

	// Phase 8: Slicing validation
	sliceOpts := slicing.Options{Resolver: referenceResolver{ctx: ctx}, Containment: constraint.IsContainedIn}
	if vs != nil {
		sliceOpts.Scope = &vs.scope
	}
	v.slicingValidator.ValidateDataContext(ctx, data, sd, sliceOpts, result)
	result.Stats.PhasesRun++

	// Reference validation. A Bundle's references resolve among its entries. After slicing, which
	// records the slice each value matched: a reference is checked by the definition that governs it.
	refCtx := ctx
	if vs != nil {
		// A value inside another resource resolves references in the Bundle that holds it, not in
		// the one the check that reached it resolves in.
		var container map[string]any
		if rt, _ := vs.scope.Container[resourceTypeKey].(string); rt == bundleType {
			container = vs.scope.Container
		}
		refCtx = reference.WithContainer(ctx, container, vs.scope.Outer...)
		refCtx = reference.WithHoldingResource(reference.WithContainingResource(refCtx, nil), nil)
		_, isResource := data[resourceTypeKey]
		switch {
		case vs.scope.RootResource != nil && constraint.IsContainedIn(vs.scope.RootResource, data):
			// A contained resource resolves "#id" among its container's contained resources
			// (references.html#contained).
			refCtx = reference.WithContainingResource(refCtx, vs.scope.RootResource)
		case !isResource && vs.scope.Resource != nil && !sameMap(vs.scope.Resource, vs.scope.RootResource):
			// A datatype in a contained resource resolves as that resource does.
			refCtx = reference.WithContainingResource(refCtx, vs.scope.RootResource)
		case !isResource && vs.scope.Resource != nil:
			// A datatype resolves as the resource it is in.
			refCtx = reference.WithHoldingResource(refCtx, vs.scope.Resource)
		}
	}
	v.refValidator.ValidateDataWithBundleContext(refCtx, data, sd, nil, result)
	result.Stats.PhasesRun++

	// Binding validation (terminology) — skipped when NoTerminology is set. After slicing, which
	// records the slice each value matched: a value is bound by the definition that governs it.
	if !v.config.NoTerminology {
		v.bindValidator.ValidateData(ctx, data, sd, result)
	}
	result.Stats.PhasesRun++

	// Phase 9: UCUM validation (Quantity.code syntax)
	v.ucumPhase(ctx, data, sd, result, profileOnly)
	result.Stats.PhasesRun++

	// Reglas de un tipo de dato del texto de la especificación (Identifier.system es absoluto).
	v.typeRulesPhase(ctx, data, sd, vs, result, profileOnly)
	result.Stats.PhasesRun++
}

// dropReported removes, from the issues a profile reported, those at from and after, the ones the
// profiles validated before reported, which it records in reported; a cardinality's on the
// resource itself are kept (profileCardinality), not on a resource it holds (at one of nested).
func dropReported(issues []issue.Issue, from int, reported map[string]int, nested map[string]bool) []issue.Issue {
	for i, is := range issues[:from] {
		if _, ok := reported[issueKey(is)]; !ok {
			reported[issueKey(is)] = i
		}
	}
	kept := issues[:from]
	for _, is := range issues[from:] {
		own := profileCardinality[issue.DiagnosticID(is.MessageID)] && !within(is.Expression, nested)
		i, seen := reported[issueKey(is)]
		if !seen || own {
			kept = append(kept, is)
			continue
		}
		// Reported at the highest severity a profile gave it (a code system that cannot be checked
		// is reported by the context its definition gives it).
		if is.Severity.Outranks(kept[i].Severity) {
			kept[i].Severity = is.Severity
		}
	}
	return kept
}

// nestedPaths are the paths of the resources data, a resource of resourceType, holds, at any depth:
// those cardinality visits besides the root.
func (v *Validator) nestedPaths(ctx context.Context, data map[string]any, resourceType string) map[string]bool {
	paths := map[string]bool{}
	walker.New(v.registry).WalkAllWithProfilesContext(ctx, data, resourceType, resourceType, func(w *walker.ResourceContext) bool {
		if w.FHIRPath != resourceType {
			paths[w.FHIRPath] = true
		}
		return true
	})
	return paths
}

// within reports whether an issue at expression is in a resource at one of paths: at one of its
// elements, not at the element that holds it, which is the holder's.
func within(expression []string, paths map[string]bool) bool {
	if len(expression) == 0 || len(paths) == 0 {
		return false
	}
	e := expression[0]
	for i := range len(e) {
		if e[i] == '.' && paths[e[:i]] {
			return true
		}
	}
	return false
}

// profileCardinality are the diagnostics of a cardinality a profile sets: two profiles that set the
// same are each reported, as the HL7 validator reports each with its profile
// (Validation_VAL_Profile_Minimum, _Maximum, _Minimum_SLICE).
var profileCardinality = map[issue.DiagnosticID]bool{
	issue.DiagCardinalityMin: true, issue.DiagCardinalityMax: true,
	issue.DiagSlicingCardinalityMin: true, issue.DiagSlicingCardinalityMax: true,
}

// issueKey identifies an issue whatever its severity, which dropReported keeps the highest of.
func issueKey(is issue.Issue) string {
	return is.MessageID + "\x00" + strings.Join(is.Expression, ",") + "\x00" + is.Diagnostics
}

// rewriteExpressions deja las rutas de cada issue como van en la salida: donde se quitó un objeto que no es
// un recurso, la que informa HL7 (los ítems siguientes conservan su índice escrito). Va después de las
// ubicaciones, que usan la ruta de la instancia editada.
func rewriteExpressions(result *issue.Result, express func(i int, path string) string) {
	for i := range result.Issues {
		expression := make([]string, len(result.Issues[i].Expression))
		for j, e := range result.Issues[i].Expression {
			expression[j] = express(i, e) // antes de cambiar ninguna: un issue se identifica por ellas
		}
		if len(expression) > 0 {
			result.Issues[i].Expression = expression
		}
	}
}

// enrichLocations adds each issue's line and column in the source JSON, locating every issue in
// one reading of it, by its path as the source writes it (written: of the issue at index i, whose
// path is path).
func enrichLocations(resource []byte, result *issue.Result, written func(i int, path string) string) {
	at := make([]string, len(result.Issues))
	paths := make([]string, 0, len(result.Issues))
	for i := range result.Issues {
		if is := &result.Issues[i]; len(is.Expression) > 0 && is.Location == nil {
			at[i] = written(i, is.Expression[0])
			paths = append(paths, at[i])
		}
	}
	located := location.FindAll(resource, paths)
	for i := range result.Issues {
		if loc := located[at[i]]; at[i] != "" && loc != nil {
			result.Issues[i].Location = &issue.Location{Line: loc.Line, Column: loc.Column}
		}
	}
}

// validateMode applies mode-specific validation rules: update and delete require the id.
func (v *Validator) validateMode(mode ValidateMode, data map[string]any, resourceType string, result *issue.Result) {
	var required issue.DiagnosticID
	switch mode {
	case ValidateModeDelete:
		required = issue.DiagModeDeleteRequiresID
	case ValidateModeUpdate:
		required = issue.DiagModeUpdateRequiresID
	default:
		return
	}
	if _, hasID := data["id"]; !hasID {
		result.AddErrorWithID(required, map[string]any{"resourceType": resourceType}, resourceType+".id")
	}
}

// coreDefinition devuelve la definición del tipo del recurso y su URL (Registry.RootResourceDefinition). Si el tipo
// no sirve, lo informa y devuelve nil. Uno encontrado por nombre se valida solo si publica su snapshot, para que el
// resultado no dependa de lo validado antes.
func (v *Validator) coreDefinition(resourceType string, result *issue.Result) (string, *registry.StructureDefinition) {
	sd, byName, why := v.registry.RootResourceDefinition(resourceType)
	if why != registry.ResourceOK {
		structural.ReportResourceRejection(result, why, resourceType)
		return "", nil
	}
	if byName && (!sd.HasSnapshot() || sd.SnapshotGenerated()) {
		result.AddErrorWithID(issue.DiagProfileSnapshotFailed,
			map[string]any{"url": sd.URL, "reason": "its definition does not include one"}, resourceType)
		return "", nil
	}
	return sd.URL, sd
}

// validateDelete comprueba el id del recurso a borrar con las reglas de los demás modos, sobre un recurso privado
// de la llamada que tiene solo resourceType e id. El resto del contenido se ignora ($validate, modo delete).
func (v *Validator) validateDelete(ctx context.Context, data map[string]any, resource []byte, resourceType string, result *issue.Result) {
	_, sd := v.coreDefinition(resourceType, result)
	if sd == nil {
		return
	}
	// Un id ausente se ubica por su ruta tal cual (con solo `_id`, apunta a `_id`).
	locate := func(_ int, path string) string { return path }
	if _, hasID := data["id"]; hasID {
		small, raw, err := idOnly(data, resource, resourceType)
		if err != nil {
			result.AddError(issue.CodeStructure, fmt.Sprintf("Invalid JSON: %v", err))
			return
		}
		ctx, _, locate, _ = v.normalize(ctx, small, raw, sd, result, nil)
		v.primitivePhase(ctx, small, sd, result, false)
	}
	enrichLocations(resource, result, locate)
}

// idOnly arma un recurso con solo resourceType y el id de data, decodificado y en bytes. Un número va con su texto en
// resource, que float64 no conserva (`1e+2` pasaría a ser `100`); solo entonces se vuelve a leer el recurso.
func idOnly(data map[string]any, resource []byte, resourceType string) (small map[string]any, raw []byte, err error) {
	id := data["id"]
	small = map[string]any{resourceTypeKey: resourceType, "id": id}
	if _, isNumber := id.(float64); isNumber {
		var members map[string]json.RawMessage // por la clave exacta: un struct aceptaría también `ID`
		if err := json.Unmarshal(resource, &members); err != nil {
			return nil, nil, err
		}
		id = members["id"]
	}
	raw, err = json.Marshal(map[string]any{resourceTypeKey: resourceType, "id": id})
	return small, raw, err
}

// extractMetaProfiles extracts profile URLs from resource meta.profile.
func extractMetaProfiles(data map[string]any) []string {
	meta, ok := data["meta"].(map[string]any)
	if !ok {
		return nil
	}
	profiles, ok := meta["profile"].([]any)
	if !ok {
		return nil
	}
	result := make([]string, 0, len(profiles))
	for _, p := range profiles {
		if ps, ok := p.(string); ok {
			result = append(result, ps)
		}
	}
	return result
}

// ValidateJSON validates a FHIR resource from a JSON string.
func (v *Validator) ValidateJSON(ctx context.Context, jsonStr string, opts ...ValidateOption) (*issue.Result, error) {
	return v.Validate(ctx, []byte(jsonStr), opts...)
}

// Registry returns the underlying registry for advanced use cases.
//
// It is not a way to replace definitions. Loading packages into it adds their StructureDefinitions
// (not their ValueSets nor CodeSystems) and removes none, and one with the URL and version of
// another already loaded may not be used. To replace definitions, build a new Validator.
func (v *Validator) Registry() *registry.Registry {
	return v.registry
}

// TerminologyRegistry returns the terminology registry in use, for introspection
// and diagnostics.
//
// It is not a terminology service. Its contents depend entirely on how this
// Validator was configured — it is empty under WithTerminologyAuthority, and
// otherwise holds only what the configured packages provided. It is also owned by
// the Validator and shared with its validation phases, so callers must treat it,
// and every resource reachable through it, as read-only: mutating anything it
// returns corrupts validation for the whole process.
//
// To share one terminology source across components, have the host own it and
// pass WithTerminologyAuthority rather than reading from here.
func (v *Validator) TerminologyRegistry() *terminology.Registry {
	return v.termRegistry
}

// Config returns the validator configuration.
func (v *Validator) Config() *Config {
	return v.config
}

// Version returns the FHIR version being used.
func (v *Validator) Version() string {
	return v.config.FHIRVersion
}

// gatherProfiles returns the definitions to validate data against, with their urls and those asked
// for expressly: the profiles asked for first (the call's, the IG's and WithProfile's), then those
// meta.profile declares. Only those of resourceType are returned (registry.RelateToType). It reports
// on result those of another type, those declared that cannot be used, and an IG with no profiles.
func (v *Validator) gatherProfiles(ctx context.Context, ig, resourceType string, data map[string]any, metaProfiles []string,
	requested requestedProfiles, result *issue.Result,
) (profiles []*registry.StructureDefinition, urls []string, explicit map[*registry.StructureDefinition]bool) {
	if ig != "" && len(v.registry.GetProfilesByPackage(ig)) == 0 {
		result.AddIssue(issue.Issue{
			Severity:    issue.SeverityWarning,
			Code:        issue.CodeNotFound,
			Diagnostics: fmt.Sprintf("No profiles found for IG package '%s'", ig),
		})
	}
	declared, notFound, unusable, foreign := v.resolveProfiles(ctx, resourceType, metaProfiles)
	explicit = requested.explicit()
	all := v.requestedOfType(resourceType, requested, result)
	all.add(declared)

	v.reportProfilesNotFound(resourceType, data, notFound, result)
	reportDeclaredOfAnotherType(resourceType, data, foreign, result)
	// A profile that is loaded but whose snapshot cannot be generated was not validated against, as
	// the HL7 validator reports it (Validation_VAL_Profile_NoSnapshot); one whose differential names
	// elements its base does not have is validated without them.
	for _, u := range unusable {
		result.AddErrorWithID(issue.DiagProfileSnapshotFailed, map[string]any{"url": u.url, "reason": u.reason}, resourceType)
	}
	for i, sd := range all.defs {
		for _, note := range sd.SnapshotNotes() {
			result.AddWarningWithID(issue.DiagProfileDifferentialIgnored, map[string]any{"url": all.urls[i], "detail": note}, resourceType)
		}
	}
	return all.defs, all.urls, explicit
}

// requestedOfType are the profiles asked for that are of resourceType. One of another type is
// reported at the resource, once however many times it is asked for.
func (v *Validator) requestedOfType(resourceType string, requested requestedProfiles, result *issue.Result) profileList {
	var ofType profileList
	var reported []*registry.StructureDefinition
	for _, list := range [...]profileList{requested.perCall, requested.configured} {
		for i, sd := range list.defs {
			switch v.registry.RelateToType(sd, resourceType) {
			case registry.TypeApplies:
				ofType.append(sd, list.urls[i])
			case registry.TypeOther:
				if !slices.Contains(reported, sd) {
					reported = append(reported, sd)
					result.AddErrorWithID(issue.DiagProfileWrongType,
						map[string]any{"type": resourceType, "expected": sd.Type, "url": list.canonicals[i]}, resourceType)
				}
			}
		}
	}
	return ofType
}

// resolveProfiles resolves the profiles the resource declares (meta.profile), with the resolver
// fallback. Returns those of resourceType that can be validated against, the canonicals that do not
// resolve, those whose snapshot cannot be generated, and those of another type, whose snapshot is
// not generated.
func (v *Validator) resolveProfiles(ctx context.Context, resourceType string, declared []string) (usable profileList, notFound []declaredProfile, unusable []unusableProfile, foreign []declaredProfile) {
	var resolved profileList
	for i, canonical := range declared {
		url, version := registry.ParseCanonical(canonical)
		sd := v.registry.ResolveByCanonical(ctx, url, version)
		if sd == nil {
			notFound = append(notFound, declaredProfile{canonical: canonical, index: i})
			continue
		}
		switch v.registry.RelateToType(sd, resourceType) {
		case registry.TypeApplies:
			resolved.append(sd, url)
		case registry.TypeOther:
			foreign = append(foreign, declaredProfile{canonical: canonical, index: i, typ: sd.Type})
		}
	}

	// Ensure base definition chains are resolved for all profiles
	for _, sd := range resolved.defs {
		v.registry.ResolveBaseChain(ctx, sd)
	}

	// Generate snapshots for profiles that only have differentials
	for i, sd := range resolved.defs {
		if err := v.registry.EnsureSnapshot(ctx, sd); err != nil {
			unusable = append(unusable, unusableProfile{url: resolved.urls[i], reason: err.Error()})
			continue
		}
		usable.append(sd, resolved.urls[i])
	}

	return usable, notFound, unusable, foreign
}

// reportProfilesNotFound reports each declared profile that does not resolve at the meta.profile
// entry of data that declares it, as the HL7 validator reports it.
func (v *Validator) reportProfilesNotFound(resourceType string, data map[string]any, notFound []declaredProfile, result *issue.Result) {
	for _, p := range notFound {
		_, resolution := v.registry.ResolveCanonical(p.canonical)
		result.AddWarningWithID(issue.DiagProfileNotFound,
			map[string]any{"url": p.canonical, "reason": resolution.Reason()}, p.at(resourceType, data))
	}
}

// reportDeclaredOfAnotherType reports each declared profile of another type than the resource's at
// the meta.profile entry of data that declares it.
func reportDeclaredOfAnotherType(resourceType string, data map[string]any, foreign []declaredProfile, result *issue.Result) {
	for _, p := range foreign {
		result.AddErrorWithID(issue.DiagProfileWrongType,
			map[string]any{"type": resourceType, "expected": p.typ, "url": p.canonical}, p.at(resourceType, data))
	}
}

// declaredProfile is a profile a resource declares: its canonical as written, its index among those
// extractMetaProfiles returns, and the type it constrains, if it resolves.
type declaredProfile struct {
	canonical string
	index     int
	typ       string
}

// at is the path of the meta.profile entry of data that declares p: extractMetaProfiles skips the
// entries that are not strings.
func (p declaredProfile) at(resourceType string, data map[string]any) string {
	meta, _ := data["meta"].(map[string]any)
	entries, _ := meta["profile"].([]any)
	n := 0
	for i, e := range entries {
		if _, ok := e.(string); !ok {
			continue
		}
		if n == p.index {
			return fmt.Sprintf("%s.meta.profile[%d]", resourceType, i)
		}
		n++
	}
	return resourceType
}

// unusableProfile is a profile that resolves but whose snapshot cannot be generated, and why.
type unusableProfile struct {
	url, reason string
}

// loadBase loads the base packages: those config gives, from the package cache; else the set
// embedded for its FHIR version, or that set from the cache when none is embedded.
func loadBase(l *loader.Loader, config *Config) ([]*loader.Package, error) {
	if len(config.BasePackages) > 0 {
		logger.Info("  Using the base packages given for %s", config.FHIRVersion)
		return loadBasePackages(l, config.BasePackages)
	}
	if embeddedData := specs.GetPackages(config.FHIRVersion); len(embeddedData) > 0 {
		logger.Info("  Using embedded specs for %s", config.FHIRVersion)
		return l.LoadFromEmbeddedData(embeddedData)
	}
	logger.Info("  Loading specs from disk for %s", config.FHIRVersion)
	return l.LoadVersion(config.FHIRVersion)
}

// embeddedBase, when set, gives the packages the validator embeds for a FHIR version and
// registries of them, the caller's to load more into: New starts from them instead of loading the
// embedded packages again. Tests set it, so that a validator per test does not cost a load of the
// base packages each (internal/testfhir); it is nil otherwise.
var embeddedBase func(fhirVersion string) ([]*loader.Package, *registry.Registry, *terminology.Registry, error)

// loadBasePackages loads the base packages given, from the package cache, in their order.
func loadBasePackages(l *loader.Loader, base []PackageSpec) ([]*loader.Package, error) {
	packages := make([]*loader.Package, 0, len(base))
	for _, spec := range base {
		pkg, err := l.OpenPackage(spec.Name, spec.Version)
		if err != nil {
			return nil, fmt.Errorf("failed to load base package %s#%s: %w", spec.Name, spec.Version, err)
		}
		packages = append(packages, pkg)
	}
	return packages, nil
}
