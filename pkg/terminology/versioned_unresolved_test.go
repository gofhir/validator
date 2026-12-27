package terminology

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

// Plan docs/plans/2026-12-26-binding-version-authority.md §10 y §11, V3 y V4 (gofhir/validator#249): un
// Unresolved a una consulta con versión no dice si falta la versión o el value set; el Registry lo averigua con
// la misma consulta sin versión, que solo decide la marca del canonical.

// versionedAuthority es queryAuthority con un Message por versión y un error solo para la consulta sin versión.
type versionedAuthority struct {
	queryAuthority
	unversionedErr error
}

func (a *versionedAuthority) ResolveCodeInValueSet(ctx context.Context, system, code, valueSetURL string, opts LookupOptions) (CodeResult, error) {
	res, err := a.queryAuthority.ResolveCodeInValueSet(ctx, system, code, valueSetURL, opts)
	if opts.SystemVersion == "" && ctx.Err() != nil {
		return CodeResult{}, ctx.Err()
	}
	if opts.SystemVersion == "" && a.unversionedErr != nil {
		return CodeResult{}, a.unversionedErr
	}
	res.Message = "version " + opts.SystemVersion
	return res, err
}

var versionedQuery = asked{system: "sys", code: "a", valueSet: queryVS, version: "2"}

func wantCounts(t *testing.T, a *versionedAuthority, supports, resolves int) {
	t.Helper()
	if s, r := a.counts(); s != supports || r != resolves {
		t.Errorf("Supports = %d, resolve = %d; want %d and %d", s, r, supports, resolves)
	}
}

func wantResolvesValueSet(t *testing.T, r *Registry, want bool) {
	t.Helper()
	if got := r.ResolvesValueSet(context.Background(), queryVS); got != want {
		t.Errorf("ResolvesValueSet = %v, want %v", got, want)
	}
}

// askVersioned hace la consulta con versión y comprueba que queda sin decidir, sin error.
func askVersioned(t *testing.T, r *Registry) {
	t.Helper()
	res, err := r.ResolveCodeInValueSet(context.Background(), "sys", "a", queryVS, LookupOptions{SystemVersion: "2"})
	if err != nil || res.Resolution != Unresolved {
		t.Fatalf("Resolution = %v, %v; want unresolved, nil", res.Resolution, err)
	}
}

// La consulta sin versión decidida deja el value set resoluble; el veredicto sigue siendo el de la versión.
// ResolvesValueSet se llama al final porque pregunta Supports.
func TestVersionedUnresolvedWithDecidedUnversioned(t *testing.T) {
	for _, decided := range []Resolution{Valid, Invalid} {
		for _, ttl := range []time.Duration{DefaultUnresolvedCacheTTL, 0} {
			t.Run(fmt.Sprintf("%v ttl %v", decided, ttl), func(t *testing.T) {
				a := &versionedAuthority{queryAuthority: queryAuthority{answers: map[asked]Resolution{baseQuery: decided}}}
				r, _ := newQueryRegistry(a)
				r.SetUnresolvedCacheTTL(ttl)
				res, err := r.ResolveCodeInValueSet(context.Background(), "sys", "a", queryVS, LookupOptions{SystemVersion: "2"})
				if err != nil || res.Resolution != Unresolved || res.Message != "version 2" {
					t.Errorf("got %v %q %v; want the versioned unresolved answer", res.Resolution, res.Message, err)
				}
				askVersioned(t, r)
				if ttl == 0 {
					wantCounts(t, a, 2, 2) // sin caché no hay nada que averiguar sin versión
				} else {
					wantCounts(t, a, 1, 2) // la consulta con versión se recuerda
				}
				wantResolvesValueSet(t, r, true)
				expect(t, r, baseQuery, decided) // la respuesta sin versión no se guarda
			})
		}
	}
}

// Las dos sin decidir: el value set queda marcado y las dos consultas se recuerdan. Con TTL 0, nada.
func TestVersionedAndUnversionedUnresolved(t *testing.T) {
	a := &versionedAuthority{}
	r, _ := newQueryRegistry(a)
	askVersioned(t, r)
	wantCounts(t, a, 1, 2)
	wantResolvesValueSet(t, r, false)
	askVersioned(t, r)
	expect(t, r, baseQuery, Unresolved)
	wantCounts(t, a, 1, 2)

	a = &versionedAuthority{}
	r, _ = newQueryRegistry(a)
	r.SetUnresolvedCacheTTL(0)
	askVersioned(t, r)
	askVersioned(t, r)
	wantCounts(t, a, 2, 2)
	wantResolvesValueSet(t, r, true)
}

// Un error en la consulta sin versión no se propaga ni deja estado: la próxima vez se repiten las dos.
func TestVersionedUnresolvedWithFailingUnversioned(t *testing.T) {
	a := &versionedAuthority{unversionedErr: errors.New("circuit open")}
	r, _ := newQueryRegistry(a)
	askVersioned(t, r)
	wantCounts(t, a, 1, 2)
	askVersioned(t, r)
	wantCounts(t, a, 2, 4)
	wantResolvesValueSet(t, r, true)
}

// Una cancelación entre las dos consultas llega a la segunda y no deja estado.
func TestVersionedUnresolvedCancelledBeforeUnversioned(t *testing.T) {
	a := &versionedAuthority{}
	r, _ := newQueryRegistry(a)
	ctx, cancel := context.WithCancel(context.Background())
	a.during = cancel
	res, err := r.ResolveCodeInValueSet(ctx, "sys", "a", queryVS, LookupOptions{SystemVersion: "2"})
	if err != nil || res.Resolution != Unresolved {
		t.Fatalf("Resolution = %v, %v; want unresolved, nil", res.Resolution, err)
	}
	wantResolvesValueSet(t, r, true)
	wantCounts(t, a, 2, 2)
	askVersioned(t, r)
	wantCounts(t, a, 3, 4)
	wantResolvesValueSet(t, r, false)
}

// Un Supports(false) que llega durante la consulta con versión no se toma por la respuesta a la consulta sin
// versión: vence en su plazo, y el value set se resuelve de nuevo.
func TestVersionedUnresolvedDoesNotExtendSupportsFalse(t *testing.T) {
	a := &versionedAuthority{queryAuthority: queryAuthority{answers: map[asked]Resolution{baseQuery: Valid}}}
	r, at := newQueryRegistry(a)
	a.during = func() {
		a.declines = true
		if r.ResolvesValueSet(context.Background(), queryVS) {
			t.Error("ResolvesValueSet = true, want false")
		}
		a.declines = false
		at(4 * time.Second)
	}
	askVersioned(t, r)
	wantCounts(t, a, 2, 2) // la consulta sin versión se hizo
	wantResolvesValueSet(t, r, false)
	at(DefaultUnresolvedCacheTTL)
	wantResolvesValueSet(t, r, true)
}

// Una consulta sin versión ya recordada no se repite, y el value set queda marcado.
func TestVersionedUnresolvedUsesRememberedUnversioned(t *testing.T) {
	a := &versionedAuthority{}
	r, _ := newQueryRegistry(a)
	expect(t, r, baseQuery, Unresolved)
	askVersioned(t, r)
	wantCounts(t, a, 2, 2)
	wantResolvesValueSet(t, r, false)
}

// La consulta sin versión conserva la pertenencia estricta y el idioma: solo con ambos responde Valid.
func TestUnversionedQueryKeepsStrictAndLanguage(t *testing.T) {
	q := asked{system: "sys", code: "a", valueSet: queryVS, language: "es", strict: true}
	a := &versionedAuthority{queryAuthority: queryAuthority{answers: map[asked]Resolution{q: Valid}}}
	r, _ := newQueryRegistry(a)
	q.version = "2"
	expect(t, r, q, Unresolved)
	wantCounts(t, a, 1, 2)
	wantResolvesValueSet(t, r, true)
}

// Ya pasa antes del cambio: un veredicto decidido con versión y un Unresolved sin versión no
// hacen una segunda consulta.
func TestNoSecondQueryWithoutVersionedUnresolved(t *testing.T) {
	for name, tt := range map[string]struct {
		q    asked
		want Resolution
	}{
		"versioned valid":       {versionedQuery, Valid},
		"versioned invalid":     {versionedQuery, Invalid},
		"unversioned undecided": {baseQuery, Unresolved},
	} {
		t.Run(name, func(t *testing.T) {
			a := &versionedAuthority{queryAuthority: queryAuthority{answers: map[asked]Resolution{tt.q: tt.want}}}
			r, _ := newQueryRegistry(a)
			expect(t, r, tt.q, tt.want)
			wantCounts(t, a, 1, 1)
		})
	}
}

// V4: la marca no vence antes que la consulta con versión, aunque la consulta sin versión ya estuviera en la
// caché desde antes.
func TestStaggeredVersionedUnresolvedKeepsTheMark(t *testing.T) {
	a := &versionedAuthority{}
	r, at := newQueryRegistry(a)
	expect(t, r, baseQuery, Unresolved)
	at(4 * time.Second)
	askVersioned(t, r)
	wantCounts(t, a, 2, 2)
	at(6 * time.Second)
	askVersioned(t, r)
	wantCounts(t, a, 2, 2)
	wantResolvesValueSet(t, r, false)
	expect(t, r, baseQuery, Unresolved)
	wantCounts(t, a, 3, 3) // la consulta sin versión no se renovó desde la caché: se pregunta de nuevo
}

// El límite de 4096 consultas vale también cuando una consulta con versión recuerda dos.
func TestVersionedUnresolvedQueriesAreBounded(t *testing.T) {
	const limit = 4096
	numbered := func(i int) asked { return asked{system: "sys", code: fmt.Sprint(i), valueSet: queryVS} }

	a := &versionedAuthority{}
	r, _ := newQueryRegistry(a)
	for i := range limit - 1 {
		expect(t, r, numbered(i), Unresolved)
	}
	askVersioned(t, r)
	if n := len(r.unresolvedQueries); n > limit {
		t.Errorf("%d queries remembered, want at most %d", n, limit)
	}
	wantResolvesValueSet(t, r, false)
	askVersioned(t, r)
	expect(t, r, baseQuery, Unresolved)
	wantCounts(t, a, limit, limit+1) // las dos recién recordadas siguen en la caché

	// Renovar dos consultas vencidas con el mapa lleno no olvida las demás.
	a = &versionedAuthority{}
	r, at := newQueryRegistry(a)
	askVersioned(t, r)
	at(time.Second)
	for i := range limit - 2 {
		expect(t, r, numbered(i), Unresolved)
	}
	at(DefaultUnresolvedCacheTTL)
	askVersioned(t, r)
	expect(t, r, numbered(0), Unresolved)
	wantCounts(t, a, limit, limit+2)
}
