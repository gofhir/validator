package validator

import (
	"errors"
	"fmt"
	"slices"

	"github.com/gofhir/validator/v2/pkg/loader"
)

// loadRequested loads the packages config asks for, and returns them after the base ones. It fails
// when one of them cannot be loaded, or is the core package of another FHIR version than the one
// validated: the error names each of them and its cause (see errors.Join).
func loadRequested(l *loader.Loader, config *Config, base []*loader.Package) ([]*loader.Package, error) {
	supplied, failures := loadSupplied(l, config)
	named, missing := loadNamed(l, config, base, supplied)

	// A package added once, and one core package, the version validated's.
	added, otherCores := addedPackages(base, append(named, supplied...), config.FHIRVersion)
	if failures = slices.Concat(missing, failures, otherCores); len(failures) > 0 {
		return nil, errors.Join(failures...)
	}
	return append(base, added...), nil
}

// loadNamed loads the packages asked for by name, from the package cache or the package registry,
// with an error for each one that is in neither. One in base, or that a supplied package satisfies,
// is not looked for.
func loadNamed(l *loader.Loader, config *Config, base, supplied []*loader.Package) (packages []*loader.Package, failures []error) {
	versions := map[string][]string{}
	for _, pkg := range supplied {
		versions[pkg.Name] = append(versions[pkg.Name], pkg.Version)
	}
	seen := map[PackageSpec]bool{}
	for _, pkg := range base {
		seen[PackageSpec{Name: pkg.Name, Version: pkg.Version}] = true
	}
	for _, spec := range config.AdditionalPackages {
		if seen[spec] || loader.Satisfies(versions[spec.Name], spec.Version) {
			continue
		}
		seen[spec] = true
		var pkg *loader.Package
		version, err := dependencyVersion(l, config, spec.Name, spec.Version)
		if err == nil {
			pkg, err = l.OpenPackage(spec.Name, version)
		}
		if err != nil {
			failures = append(failures, fmt.Errorf("package %s#%s: %w", spec.Name, spec.Version, err))
			continue
		}
		packages = append(packages, pkg)
	}
	return packages, failures
}

// loadSupplied loads the packages given as a file, a URL or in memory, with an error for each one
// that cannot be loaded.
func loadSupplied(l *loader.Loader, config *Config) (packages []*loader.Package, failures []error) {
	add := func(pkg *loader.Package, err error, format string, args ...any) {
		if err != nil {
			failures = append(failures, fmt.Errorf(format+": %w", append(args, err)...))
			return
		}
		packages = append(packages, pkg)
	}
	for _, path := range config.PackageTgzPaths {
		pkg, err := l.LoadFromTgz(path)
		add(pkg, err, "package file %s", path)
	}
	// La URL no va en el mensaje: puede traer credenciales. El error del loader la nombra sin ellas.
	for i, url := range config.PackageURLs {
		pkg, err := l.LoadFromURL(url)
		add(pkg, err, "package URL[%d]", i)
	}
	for i, data := range config.PackageData {
		pkg, err := l.LoadFromTgzData(data)
		add(pkg, err, "package data[%d]", i)
	}
	if len(config.ConformanceResources) > 0 {
		pkg, err := l.LoadFromResources(config.ConformanceResources)
		add(pkg, err, "conformance resources")
	}
	for _, cp := range config.ConformancePackages {
		pkg, err := l.LoadFromResourcesWithMeta(cp.Name, cp.Version, cp.Resources)
		add(pkg, err, "conformance package %s#%s", cp.Name, cp.Version)
	}
	return packages, failures
}
