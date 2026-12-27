package terminology

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

// asked es lo que distingue una consulta de otra para la Authority de prueba.
type asked struct {
	system, code, valueSet, version, language string
	strict                                    bool
}

// queryAuthority responde por consulta (Unresolved si no está en answers) y cuenta aparte
// las llamadas a Supports y las de resolución.
type queryAuthority struct {
	mu       sync.Mutex
	answers  map[asked]Resolution
	err      error
	supports int
	resolves int
	declines bool   // Supports responde false.
	during   func() // Corre mientras una consulta está en vuelo.
}

func (a *queryAuthority) ResolveCodeInValueSet(ctx context.Context, system, code, valueSetURL string, opts LookupOptions) (CodeResult, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.resolves++
	if during := a.during; during != nil {
		a.during = nil
		a.mu.Unlock()
		during()
		a.mu.Lock()
	}
	if a.err != nil {
		return CodeResult{}, a.err
	}
	q := asked{system, code, valueSetURL, opts.SystemVersion, opts.DisplayLanguage, strictMembership(ctx)}
	return CodeResult{Resolution: a.answers[q]}, nil
}

func (a *queryAuthority) ResolveCodeInCodeSystem(context.Context, string, string, LookupOptions) (CodeResult, error) {
	return CodeResult{}, nil
}

func (a *queryAuthority) Supports(context.Context, string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.supports++
	return !a.declines
}

func (a *queryAuthority) counts() (supports, resolves int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.supports, a.resolves
}

const queryVS = "http://example.org/ValueSet/per-query"

var baseQuery = asked{system: "sys", code: "a", valueSet: queryVS}

// newQueryRegistry devuelve un Registry con reloj falso; at mueve el reloj a base+d.
func newQueryRegistry(a Authority) (r *Registry, at func(d time.Duration)) {
	r = NewRegistry()
	r.SetAuthority(a)
	base := time.Unix(1700000000, 0)
	clock := base
	r.now = func() time.Time { return clock }
	return r, func(d time.Duration) { clock = base.Add(d) }
}

func ask(t *testing.T, r *Registry, q asked) Resolution {
	t.Helper()
	ctx := context.Background()
	if q.strict {
		ctx = WithStrictMembership(ctx)
	}
	res, err := r.ResolveCodeInValueSet(ctx, q.system, q.code, q.valueSet,
		LookupOptions{SystemVersion: q.version, DisplayLanguage: q.language})
	if err != nil {
		t.Fatalf("%+v: %v", q, err)
	}
	return res.Resolution
}

func expect(t *testing.T, r *Registry, q asked, want Resolution) {
	t.Helper()
	if got := ask(t, r, q); got != want {
		t.Errorf("%+v: Resolution = %v, want %v", q, got, want)
	}
}

// Un Unresolved de una consulta no responde por otra que difiera en un solo componente.
func TestUnresolvedDoesNotAnswerAnotherQuery(t *testing.T) {
	variants := map[string]func(*asked){
		"code":    func(q *asked) { q.code = "b" },
		"system":  func(q *asked) { q.system = "other" },
		"version": func(q *asked) { q.version = "2" },
		"display": func(q *asked) { q.language = "es" },
		"strict":  func(q *asked) { q.strict = true },
	}
	for name, vary := range variants {
		for _, decided := range []Resolution{Valid, Invalid} {
			other := baseQuery
			vary(&other)
			a := &queryAuthority{answers: map[asked]Resolution{other: decided}}
			t.Run(fmt.Sprintf("%s %v, unresolved first", name, decided), func(t *testing.T) {
				r, _ := newQueryRegistry(a)
				expect(t, r, baseQuery, Unresolved)
				expect(t, r, other, decided)
			})
			t.Run(fmt.Sprintf("%s %v, decided first", name, decided), func(t *testing.T) {
				r, _ := newQueryRegistry(a)
				expect(t, r, other, decided)
				expect(t, r, baseQuery, Unresolved)
				expect(t, r, other, decided)
			})
		}
	}
}

// La misma consulta cuesta una llamada hasta que vence el TTL; con TTL 0, siempre.
func TestUnresolvedQueryExpires(t *testing.T) {
	a := &queryAuthority{}
	r, at := newQueryRegistry(a)
	for _, step := range []struct {
		at   time.Duration
		want int
	}{{0, 1}, {0, 1}, {DefaultUnresolvedCacheTTL - time.Millisecond, 1}, {DefaultUnresolvedCacheTTL, 2}} {
		at(step.at)
		expect(t, r, baseQuery, Unresolved)
		if _, got := a.counts(); got != step.want {
			t.Errorf("at %v: resolve calls = %d, want %d", step.at, got, step.want)
		}
	}
	r.SetUnresolvedCacheTTL(0)
	for range 3 {
		expect(t, r, baseQuery, Unresolved)
	}
	if _, got := a.counts(); got != 5 {
		t.Errorf("resolve calls = %d, want 5 with the cache disabled", got)
	}
}

// Supports(false) se recuerda para el canonical, lo pregunte quien lo pregunte primero.
func TestSupportsFalseIsRememberedPerCanonical(t *testing.T) {
	for _, resolvesFirst := range []bool{true, false} {
		a := &unsupportingCounter{}
		r, _ := newQueryRegistry(a)
		if resolvesFirst && r.ResolvesValueSet(context.Background(), queryVS) {
			t.Error("ResolvesValueSet = true, want false")
		}
		expect(t, r, baseQuery, Unresolved)
		expect(t, r, asked{system: "other", code: "b", valueSet: queryVS}, Unresolved)
		if r.ResolvesValueSet(context.Background(), queryVS) {
			t.Error("ResolvesValueSet = true, want false")
		}
		if a.supports != 1 || a.resolveCalls.Load() != 0 {
			t.Errorf("resolves first %v: Supports = %d, resolve = %d; want 1 and 0", resolvesFirst, a.supports, a.resolveCalls.Load())
		}
	}
}

// Supports(false) vence con el TTL: después, un canonical que pasó a estar soportado se decide.
func TestSupportsFalseExpires(t *testing.T) {
	a := &queryAuthority{declines: true, answers: map[asked]Resolution{baseQuery: Valid}}
	r, at := newQueryRegistry(a)
	expect(t, r, baseQuery, Unresolved)
	a.declines = false
	at(DefaultUnresolvedCacheTTL - time.Millisecond)
	expect(t, r, baseQuery, Unresolved)
	at(DefaultUnresolvedCacheTTL)
	expect(t, r, baseQuery, Valid)
}

// Un Unresolved en vuelo no borra ni alarga un Supports(false) que llegó mientras tanto.
func TestInFlightUnresolvedKeepsSupportsFalse(t *testing.T) {
	other := asked{system: "sys", code: "b", valueSet: queryVS}
	a := &queryAuthority{answers: map[asked]Resolution{other: Valid}}
	r, at := newQueryRegistry(a)
	a.during = func() {
		a.declines = true
		if r.ResolvesValueSet(context.Background(), queryVS) {
			t.Error("ResolvesValueSet = true, want false")
		}
		at(2 * time.Second)
	}
	expect(t, r, baseQuery, Unresolved)
	a.declines = false
	expect(t, r, other, Unresolved)
	if supports, resolves := a.counts(); supports != 2 || resolves != 1 {
		t.Errorf("Supports = %d, resolve = %d; want 2 and 1", supports, resolves)
	}
	at(DefaultUnresolvedCacheTTL)
	expect(t, r, other, Valid)
	// La consulta en vuelo terminó en el segundo 2: ella y la marca siguen vigentes.
	expect(t, r, baseQuery, Unresolved)
	if _, resolves := a.counts(); resolves != 2 {
		t.Errorf("resolve calls = %d, want 2: the in-flight answer was not remembered", resolves)
	}
	if r.ResolvesValueSet(context.Background(), queryVS) {
		t.Error("ResolvesValueSet = true, want false")
	}
}

// Una marca vencida se borra al leerla, desde la pertenencia y desde ResolvesValueSet.
func TestExpiredCanonicalMarkIsDropped(t *testing.T) {
	a := &queryAuthority{}
	r, at := newQueryRegistry(a)
	for name, read := range map[string]func(){
		"membership":       func() { expect(t, r, baseQuery, Valid) },
		"ResolvesValueSet": func() { r.ResolvesValueSet(context.Background(), queryVS) },
	} {
		at(0)
		a.answers = nil
		r.SetUnresolvedCacheTTL(DefaultUnresolvedCacheTTL)
		expect(t, r, baseQuery, Unresolved)
		at(DefaultUnresolvedCacheTTL)
		a.answers = map[asked]Resolution{baseQuery: Valid}
		read()
		if len(r.unresolved) != 0 {
			t.Errorf("%s: %d canonical marks kept after expiry, want 0", name, len(r.unresolved))
		}
	}
}

// CodingVersion no se envía a la Authority, así que no distingue consultas.
func TestCodingVersionDoesNotSplitTheQuery(t *testing.T) {
	a := &queryAuthority{}
	r, _ := newQueryRegistry(a)
	for _, own := range []string{"", "1", "2"} {
		if _, err := r.ResolveCodeInValueSet(context.Background(), "sys", "a", queryVS, LookupOptions{CodingVersion: own}); err != nil {
			t.Fatal(err)
		}
	}
	if _, got := a.counts(); got != 1 {
		t.Errorf("resolve calls = %d, want 1", got)
	}
}

type unsupportingCounter struct {
	unsupportingAuthority
	supports int
}

func (a *unsupportingCounter) Supports(context.Context, string) bool {
	a.supports++
	return false
}

// ResolvesValueSet da false tras un Unresolved, haya o no una respuesta decidida antes o después.
func TestResolvesValueSetFalseAfterUnresolved(t *testing.T) {
	other := asked{system: "sys", code: "b", valueSet: queryVS}
	for _, decided := range []Resolution{Valid, Invalid} {
		a := &queryAuthority{answers: map[asked]Resolution{other: decided}}
		for _, decidedFirst := range []bool{true, false} {
			t.Run(fmt.Sprintf("%v, decided first %v", decided, decidedFirst), func(t *testing.T) {
				r, _ := newQueryRegistry(a)
				if decidedFirst {
					expect(t, r, other, decided)
				}
				expect(t, r, baseQuery, Unresolved)
				if !decidedFirst {
					expect(t, r, other, decided)
				}
				if r.ResolvesValueSet(context.Background(), queryVS) {
					t.Error("ResolvesValueSet = true, want false")
				}
			})
		}
	}
}

// A sin decidir en el segundo 0 y B en el 4: en el 6, B sale de la caché y la marca del
// canonical sigue viva, así que B conserva el respaldo del binding base.
func TestUnresolvedStaggeredQueriesKeepTheCanonicalMark(t *testing.T) {
	a := &queryAuthority{}
	r, at := newQueryRegistry(a)
	b := asked{system: "sys", code: "b", valueSet: queryVS}
	expect(t, r, baseQuery, Unresolved)
	at(4 * time.Second)
	expect(t, r, b, Unresolved)
	at(6 * time.Second)
	expect(t, r, b, Unresolved)
	if _, got := a.counts(); got != 2 {
		t.Errorf("resolve calls = %d, want 2", got)
	}
	if r.ResolvesValueSet(context.Background(), queryVS) {
		t.Error("ResolvesValueSet = true at second 6, want false")
	}
}

// Cambiar el TTL vacía las consultas y las marcas; un Clone empieza vacío. Cada estado se
// observa por separado: ResolvesValueSet antes de cualquier consulta nueva.
func TestUnresolvedCacheIsClearedByTTLAndClone(t *testing.T) {
	for name, fresh := range map[string]func(*Registry) *Registry{
		"ttl":   func(r *Registry) *Registry { r.SetUnresolvedCacheTTL(time.Minute); return r },
		"clone": func(r *Registry) *Registry { return r.Clone() },
	} {
		t.Run(name, func(t *testing.T) {
			a := &queryAuthority{}
			r, _ := newQueryRegistry(a)
			expect(t, r, baseQuery, Unresolved)
			r = fresh(r)
			if !r.ResolvesValueSet(context.Background(), queryVS) {
				t.Error("ResolvesValueSet = false, want true: the canonical mark was not cleared")
			}
			expect(t, r, baseQuery, Unresolved)
			if _, got := a.counts(); got != 2 {
				t.Errorf("resolve calls = %d, want 2: the query was not cleared", got)
			}
		})
	}
}

// Un error no se recuerda: ni marca el canonical ni la consulta.
func TestErrorLeavesNoUnresolvedState(t *testing.T) {
	a := &queryAuthority{err: errors.New("circuit open")}
	r, _ := newQueryRegistry(a)
	for range 2 {
		if _, err := r.ResolveCodeInValueSet(context.Background(), "sys", "a", queryVS, LookupOptions{}); err == nil {
			t.Fatal("expected the authority error to propagate")
		}
		if !r.ResolvesValueSet(context.Background(), queryVS) {
			t.Error("ResolvesValueSet = false after an error, want true")
		}
	}
	if _, got := a.counts(); got != 2 {
		t.Errorf("resolve calls = %d, want 2", got)
	}
}

// Con -race: consultas decididas y sin decidir a la vez, mientras se vacía la caché.
func TestUnresolvedCacheConcurrentUse(t *testing.T) {
	answers := map[asked]Resolution{}
	queries := make([]asked, 30)
	for i := range queries {
		queries[i] = asked{system: "sys", code: fmt.Sprint(i), valueSet: queryVS, version: []string{"", "2"}[i%2]}
		answers[queries[i]] = []Resolution{Unresolved, Valid, Invalid}[i%3]
	}
	r, _ := newQueryRegistry(&queryAuthority{answers: answers})
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 200 {
				q := queries[(g+i)%len(queries)]
				res, err := r.ResolveCodeInValueSet(context.Background(), q.system, q.code, q.valueSet, LookupOptions{SystemVersion: q.version})
				if err != nil || res.Resolution != answers[q] {
					t.Errorf("%+v: %v, %v; want %v", q, res.Resolution, err, answers[q])
					return
				}
				r.ResolvesValueSet(context.Background(), queryVS)
				if i%50 == 0 {
					r.SetUnresolvedCacheTTL(time.Minute)
				}
			}
		}()
	}
	wg.Wait()
}

// Costo declarado de un canonical mal escrito: una llamada a Supports y una consulta por cada
// consulta distinta, por más que se repita.
func TestMisspelledCanonicalCost(t *testing.T) {
	for _, codes := range []int{1, 10, 1000} {
		t.Run(fmt.Sprint(codes), func(t *testing.T) {
			a := &queryAuthority{}
			r, _ := newQueryRegistry(a)
			for range 3 {
				for i := range codes {
					expect(t, r, asked{system: "sys", code: fmt.Sprint(i), valueSet: missingVS}, Unresolved)
				}
			}
			if supports, resolves := a.counts(); supports != codes || resolves != codes {
				t.Errorf("Supports = %d, resolve = %d; want %d and %d", supports, resolves, codes, codes)
			}
		})
	}
}

// El mapa de consultas no pasa de 4096 (plan de gofhir/validator#247, §4). Al pasarse se olvidan las
// consultas, que se preguntan de nuevo, pero no la marca del canonical ni cambia ninguna respuesta.
func TestUnresolvedQueriesAreBounded(t *testing.T) {
	const limit = 4096
	decided := asked{system: "sys", code: "ok", valueSet: queryVS}
	a := &queryAuthority{answers: map[asked]Resolution{decided: Valid}}
	r, _ := newQueryRegistry(a)
	numbered := func(i int) asked { return asked{system: "sys", code: fmt.Sprint(i), valueSet: queryVS} }
	wantResolves := func(want int) {
		t.Helper()
		if _, got := a.counts(); got != want {
			t.Fatalf("resolve calls = %d, want %d", got, want)
		}
	}
	elsewhere := asked{system: "sys", code: "a", valueSet: missingVS}
	expect(t, r, elsewhere, Unresolved)
	for i := range limit - 1 {
		expect(t, r, numbered(i), Unresolved)
	}
	expect(t, r, numbered(0), Unresolved)
	wantResolves(limit) // todavía en la caché
	expect(t, r, numbered(limit-1), Unresolved)
	if len(r.unresolvedQueries) > limit {
		t.Errorf("%d queries remembered, want at most %d", len(r.unresolvedQueries), limit)
	}
	for _, url := range []string{queryVS, missingVS} {
		if r.ResolvesValueSet(context.Background(), url) {
			t.Errorf("ResolvesValueSet(%s) = true after the overflow, want false", url)
		}
	}
	expect(t, r, numbered(0), Unresolved)
	wantResolves(limit + 2) // olvidada, se pregunta de nuevo
	expect(t, r, decided, Valid)
}

// Renovar una consulta vencida con el mapa lleno no olvida las demás.
func TestRenewedQueryDoesNotOverflow(t *testing.T) {
	a := &queryAuthority{}
	r, at := newQueryRegistry(a)
	expect(t, r, baseQuery, Unresolved)
	at(time.Second)
	for i := range 4095 {
		expect(t, r, asked{system: "sys", code: fmt.Sprint(i), valueSet: queryVS}, Unresolved)
	}
	at(DefaultUnresolvedCacheTTL)
	expect(t, r, baseQuery, Unresolved)
	expect(t, r, asked{system: "sys", code: "0", valueSet: queryVS}, Unresolved)
	if _, got := a.counts(); got != 4097 {
		t.Errorf("resolve calls = %d, want 4097: renewing one query forgot another", got)
	}
}

// Un Clone conserva el TTL configurado.
func TestCloneKeepsTheUnresolvedTTL(t *testing.T) {
	a := &queryAuthority{}
	r, _ := newQueryRegistry(a)
	r.SetUnresolvedCacheTTL(0)
	r = r.Clone()
	expect(t, r, baseQuery, Unresolved)
	expect(t, r, baseQuery, Unresolved)
	if _, got := a.counts(); got != 2 {
		t.Errorf("resolve calls = %d, want 2 with the cache disabled", got)
	}
}
