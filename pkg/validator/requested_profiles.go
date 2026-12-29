package validator

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/gofhir/validator/v2/pkg/registry"
)

// ErrRequestedProfile is the error, for errors.Is, of a profile asked for (WithProfile,
// ValidateWithProfile, ValidateWithCanonicalProfile or ValidateWithIG) that cannot be used.
var ErrRequestedProfile = errors.New("requested profile cannot be used")

// CheckProfiles reports whether the profiles asked for, by WithProfile and by opts, can be used:
// each must be found, in the version its canonical names, and have a snapshot, and the package of a
// ValidateWithIG must be loaded. The error is ErrRequestedProfile and names every one that fails,
// with its cause (see errors.Is). Validate makes the same check before reading the resource; the
// profiles of an IG for the resource's type are only known, and checked, by Validate.
func (v *Validator) CheckProfiles(ctx context.Context, opts ...ValidateOption) error {
	var vc validateConfig
	for _, opt := range opts {
		opt(&vc)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	_, err := v.resolveRequested(ctx, &vc)
	return err
}

// profileList son definiciones contra las que se valida, cada una con la url con que se la informa. Las pedidas llevan
// además el canónico tal como se escribió, con su versión.
type profileList struct {
	defs             []*registry.StructureDefinition
	urls, canonicals []string
}

func (l *profileList) add(more profileList) {
	l.defs, l.urls = slices.Concat(l.defs, more.defs), slices.Concat(l.urls, more.urls)
}

func (l *profileList) append(sd *registry.StructureDefinition, url string) {
	l.defs, l.urls = append(l.defs, sd), append(l.urls, url)
}

func (l *profileList) appendRequested(sd *registry.StructureDefinition, url, canonical string) {
	l.append(sd, url)
	l.canonicals = append(l.canonicals, canonical)
}

// requestedProfiles son los perfiles pedidos, resueltos: los de la llamada y los de WithProfile.
type requestedProfiles struct {
	perCall, configured profileList
}

// explicit son las definiciones pedidas; nil si no hay ninguna.
func (r *requestedProfiles) explicit() map[*registry.StructureDefinition]bool {
	var set map[*registry.StructureDefinition]bool
	for _, list := range [...]profileList{r.perCall, r.configured} {
		for _, sd := range list.defs {
			if set == nil {
				set = map[*registry.StructureDefinition]bool{}
			}
			set[sd] = true
		}
	}
	return set
}

// resolveRequested resuelve los perfiles pedidos por url y comprueba que el paquete del IG esté cargado. Sin ninguno
// no asigna memoria.
func (v *Validator) resolveRequested(ctx context.Context, vc *validateConfig) (requested requestedProfiles, err error) {
	var failures []error
	add := func(list *profileList, url, version string) {
		canonical := url
		if version != "" {
			canonical += "|" + version
		}
		sd, err := v.requestedProfile(ctx, canonical, url, version)
		if err != nil {
			failures = append(failures, err)
			return
		}
		list.appendRequested(sd, url, canonical)
	}
	for _, c := range vc.canonicalProfiles {
		add(&requested.perCall, c.url, c.version)
	}
	for _, p := range vc.profiles {
		url, version := registry.ParseCanonical(p)
		add(&requested.perCall, url, version)
	}
	for _, p := range v.config.Profiles {
		url, version := registry.ParseCanonical(p)
		add(&requested.configured, url, version)
	}
	if vc.ig != "" && !v.registry.HasPackage(vc.ig) {
		failures = append(failures, fmt.Errorf("IG package %s: it is not loaded", vc.ig))
	}
	if err := requestedError(failures); err != nil {
		return requested, err
	}
	return requested, ctx.Err() // cancelado durante las consultas que no son imprescindibles
}

// requestedError es el error de los perfiles pedidos que fallan; nil si no hay ninguno.
func requestedError(failures []error) error {
	if len(failures) == 0 {
		return nil
	}
	return fmt.Errorf("%w: %w", ErrRequestedProfile, errors.Join(failures...))
}

// requestedProfile resuelve un perfil pedido y le genera el snapshot, o dice por qué no se puede usar.
func (v *Validator) requestedProfile(ctx context.Context, canonical, url, version string) (*registry.StructureDefinition, error) {
	sd, err := v.registry.FetchByCanonical(ctx, url, version)
	if sd == nil {
		_, resolution := v.registry.ResolveCanonical(canonical)
		if err != nil {
			return nil, fmt.Errorf("profile %s: %s: %w", canonical, resolution.Reason(), err)
		}
		return nil, fmt.Errorf("profile %s: %s", canonical, resolution.Reason())
	}
	if err := v.prepareRequested(ctx, sd); err != nil {
		return nil, fmt.Errorf("profile %s: %w", canonical, err)
	}
	return sd, nil
}

// prepareRequested carga las bases de sd y le genera el snapshot. Si falla la consulta de una base y sd no tiene
// snapshot, no lo genera: podría perder una regla sobre un tipo que define esa base, y quedaría guardado.
func (v *Validator) prepareRequested(ctx context.Context, sd *registry.StructureDefinition) error {
	if err := v.registry.FetchBaseChain(ctx, sd); err != nil && !sd.HasSnapshot() {
		return err
	}
	return v.registry.EnsureSnapshot(ctx, sd)
}

// addIGProfiles agrega a list los perfiles del paquete ig para resourceType, tal como los trae ese paquete: no se
// vuelven a resolver por url, que daría la versión más alta cargada. Sin IG no hace nada.
func (v *Validator) addIGProfiles(ctx context.Context, ig, resourceType string, list *profileList) error {
	if ig == "" {
		return nil
	}
	var failures []error
	for _, sd := range v.registry.GetProfilesByPackage(ig) {
		if sd.Type != resourceType {
			continue
		}
		if err := v.prepareRequested(ctx, sd); err != nil {
			failures = append(failures, fmt.Errorf("profile %s of IG package %s: %w", sd.URL, ig, err))
			continue
		}
		list.appendRequested(sd, sd.URL, sd.URL)
	}
	return requestedError(failures)
}
