package terminology

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/gofhir/validator/v2/pkg/loader"
)

// Pertenencia local por la versión propia del Coding (gofhir/validator#248, plan docs/plans/
// 2026-12-26-version-membership.md §8). Regla (§8.1): una cláusula (include o exclude) del sistema S con versión
// concreta w (no «*») cuya edición w está cargada no selecciona un Coding de S con versión propia v ≠ w, esté o no
// cargada v. En cualquier otro caso la cláusula se evalúa como hoy. Los esperados de las filas «HL7» salen de las
// mediciones del HL7 validator 7.0.10 con `-tx n/a` (docs/plans/evidence/2026-12-26-version-membership/); las filas
// «declarada» dicen por qué difieren (§8.2); las «control» son «unchanged from main»: es lo que da main hoy y es la
// especificación de que la regla no toca ese caso. Los fixtures son sintéticos y no dependen de R4: cs-ver tiene la
// edición 1 con {a, b} y la 2 con {a, b, c}.

const (
	vpSystem = "http://example.org/fhir/CodeSystem/cs-ver"
	vpVSBase = "http://example.org/fhir/ValueSet/vs-"
)

func vpInclude(version string, codes ...string) string {
	s := `{"system":"` + vpSystem + `"`
	if version != "" {
		s += `,"version":"` + version + `"`
	}
	if len(codes) > 0 {
		s += `,"concept":[`
		for i, c := range codes {
			if i > 0 {
				s += ","
			}
			s += `{"code":"` + c + `"}`
		}
		s += `]`
	}
	return s + `}`
}

// vpValueSets son los value sets de la tabla de §8.2 (los de HL7: plan, evidencia r4), por nombre.
var vpValueSets = map[string]string{
	"pin1":       `{"include":[` + vpInclude("1", "a") + `]}`,
	"pin2c":      `{"include":[` + vpInclude("2", "c") + `]}`,
	"whole1":     `{"include":[{"system":"` + vpSystem + `","version":"1"}]}`,
	"two-ed":     `{"include":[` + vpInclude("1", "a") + `,` + vpInclude("2", "c") + `]}`,
	"nover":      `{"include":[` + vpInclude("", "a") + `]}`,
	"star":       `{"include":[` + vpInclude("*", "a") + `]}`,
	"star-excl1": `{"include":[` + vpInclude("*", "a") + `],"exclude":[` + vpInclude("1", "a") + `]}`,
	// Un exclude con versión concreta saca solo esa edición (§8.1): el include entero, sin versión.
	"excl1": `{"include":[` + vpInclude("", "a") + `],"exclude":[` + vpInclude("1", "a") + `]}`,
}

// vpRegistry carga cs-ver en las ediciones dadas (cada una en su paquete, como se cargan los IG) y los value sets.
func vpRegistry(t *testing.T, editions ...string) *Registry {
	t.Helper()
	r := NewRegistry()
	for _, ed := range editions {
		concepts := `[{"code":"a"},{"code":"b"}]`
		if ed == "2" {
			concepts = `[{"code":"a"},{"code":"b"},{"code":"c"}]`
		}
		cs := `{"resourceType":"CodeSystem","id":"cs-ver-` + ed + `","url":"` + vpSystem + `","version":"` + ed + `","status":"active","content":"complete","concept":` + concepts + `}`
		pkg := &loader.Package{Name: "cs-ver", Version: ed, Resources: map[string]json.RawMessage{"CodeSystem/cs-ver-" + ed: json.RawMessage(cs)}}
		if err := r.LoadFromPackages([]*loader.Package{pkg}); err != nil {
			t.Fatal(err)
		}
	}
	res := map[string]json.RawMessage{}
	for name, compose := range vpValueSets {
		res["ValueSet/vs-"+name] = json.RawMessage(`{"resourceType":"ValueSet","id":"vs-` + name + `","url":"` + vpVSBase + name + `","status":"active","compose":` + compose + `}`)
	}
	if err := r.LoadFromPackages([]*loader.Package{{Name: "vs", Version: "1", Resources: res}}); err != nil {
		t.Fatal(err)
	}
	return r
}

// vpResolve es la pertenencia local de un Coding de cs-ver con su versión propia v ("" = sin versión).
func vpResolve(r *Registry, vs, v, code string) Resolution {
	res, err := r.ResolveCodeInValueSet(context.Background(), vpSystem, code, vpVSBase+vs, LookupOptions{CodingVersion: v})
	if err != nil {
		return Unresolved
	}
	return res.Resolution
}

type vpCase struct {
	vs, version, code string
	want              Resolution
	why               string // HL7, declarada o control
}

func vpRun(t *testing.T, r *Registry, cases []vpCase) {
	t.Helper()
	for _, c := range cases {
		t.Run(fmt.Sprintf("%s/v%s/%s", c.vs, c.version, c.code), func(t *testing.T) {
			if got := vpResolve(r, c.vs, c.version, c.code); got != c.want {
				t.Errorf("= %v, se espera %v (%s)", got, c.want, c.why)
			}
		})
	}
}

// Las dos ediciones cargadas: un Coding de otra edición que la que fija la cláusula no es miembro (HL7: false con NV).
func TestVersionPinMembershipBothEditions(t *testing.T) {
	r := vpRegistry(t, "1", "2")
	vpRun(t, r, []vpCase{
		// include fijado a la 1
		{"pin1", "1", "a", Valid, "HL7"},
		{"pin1", "2", "a", Invalid, "HL7: false (VD)"},
		{"pin1", "1", "c", Invalid, "HL7"},
		{"pin1", "2", "c", Invalid, "HL7"},
		{"pin1", "", "a", Valid, "control, sin versión propia: unchanged from main"},
		// include fijado a la 2
		{"pin2c", "2", "c", Valid, "HL7"},
		{"pin2c", "1", "c", Invalid, "HL7: false (VD)"},
		{"pin2c", "1", "a", Invalid, "HL7"},
		{"pin2c", "", "c", Valid, "control, sin versión propia: unchanged from main"},
		// include de la edición 1 entera
		{"whole1", "1", "a", Valid, "HL7"},
		{"whole1", "2", "a", Invalid, "HL7: false (VD)"},
		{"whole1", "2", "c", Invalid, "HL7"},
		// dos ediciones en includes distintos
		{"two-ed", "1", "a", Valid, "HL7"},
		{"two-ed", "2", "c", Valid, "HL7"},
		{"two-ed", "1", "c", Invalid, "HL7"},
		{"two-ed", "2", "a", Invalid, "declarada (§8.2): HL7 da true y NV a la vez; a no está en el include de la edición 2"},
		// la regla vale esté o no cargada v (§8.1): 3 ≠ 1
		{"pin1", "3", "a", Invalid, "declarada: HL7 da NDEF y vacío; w=1 está cargada y v=3 ≠ w"},
	})
}

// «*» es todas las ediciones: no selecciona por versión y un exclude con versión concreta saca solo esa edición.
func TestVersionPinMembershipStarAndExclude(t *testing.T) {
	r := vpRegistry(t, "1", "2")
	vpRun(t, r, []vpCase{
		// HL7 toma «*» como texto literal y da vacío (NDEF): declarada, la especificación dice «all versions».
		{"star-excl1", "2", "a", Valid, "declarada (§8.2): HL7 da vacío; la edición 2 no está excluida"},
		{"star-excl1", "1", "a", Invalid, "declarada: HL7 da vacío; el exclude fija la 1 y v=w"},
		{"star-excl1", "", "a", Invalid, "control, sin versión propia: unchanged from main"},
		{"star", "2", "a", Valid, "control, include «*»: unchanged from main"},
		{"star", "1", "a", Valid, "control, include «*»: unchanged from main"},
		{"star", "3", "a", Valid, "control, include «*»: unchanged from main"},
		{"star", "", "a", Valid, "control: unchanged from main"},
		// el exclude con versión concreta no saca otra edición del mismo sistema (§8.1)
		{"excl1", "2", "a", Valid, "regla: w=1 está cargada y v=2 ≠ w, el exclude no selecciona"},
		{"excl1", "1", "a", Invalid, "regla: v=w, el exclude selecciona"},
		{"excl1", "", "a", Invalid, "control, sin versión propia: unchanged from main"},
	})
}

// Include sin versión: no hay w concreta, la regla no actúa (unchanged from main).
func TestVersionPinMembershipUnversionedIncludeUnchanged(t *testing.T) {
	r := vpRegistry(t, "1", "2")
	vpRun(t, r, []vpCase{
		{"nover", "1", "a", Valid, "HL7 true; control: unchanged from main"},
		{"nover", "2", "a", Valid, "HL7 true; control: unchanged from main"},
		{"nover", "3", "a", Valid, "control (HL7 da vacío): unchanged from main"},
		{"nover", "", "a", Valid, "control: unchanged from main"},
	})
}

// Con solo la edición 1 cargada: un v2a contra cs|1. La edición w está cargada y v ≠ w: no selecciona (declarada; HL7 da NDEF
// y vacío). El v1a y el Coding sin versión siguen igual.
func TestVersionPinMembershipOnlyV1(t *testing.T) {
	r := vpRegistry(t, "1")
	vpRun(t, r, []vpCase{
		{"pin1", "2", "a", Invalid, "declarada (§8.2): HL7 da NDEF y vacío; w=1 está cargada y v=2 ≠ w"},
		{"pin1", "1", "a", Valid, "HL7"},
		{"pin1", "", "a", Valid, "HL7"},
		{"nover", "2", "a", Valid, "control, include sin versión (HL7 da vacío): unchanged from main"},
		{"star", "2", "a", Valid, "control, include «*» (HL7 da vacío): unchanged from main"},
		{"star-excl1", "2", "a", Valid, "declarada: la 2 no está excluida (HL7 da vacío)"},
	})
}

// w no cargada: la cláusula sigue como hoy (§8.1, la caída B1 a la edición que haya). Con solo la 1 cargada, pin2c
// fija la 2: la regla no actúa y los esperados son los de main (medidos en main, no deducidos).
func TestVersionPinMembershipEditionNotLoadedUnchanged(t *testing.T) {
	r := vpRegistry(t, "1")
	vpRun(t, r, []vpCase{
		{"pin2c", "1", "c", Valid, "control, w=2 no cargada: unchanged from main"},
		{"pin2c", "1", "a", Invalid, "control, w=2 no cargada: unchanged from main"},
		{"pin2c", "", "c", Valid, "control, w=2 no cargada: unchanged from main"},
		{"pin2c", "2", "c", Valid, "control, w=2 no cargada: unchanged from main"},
	})
}

// Con forma de URI (SNOMED CT, LOINC): la comparación es de texto exacto. Con la edición de la cláusula
// cargada, otra fecha no selecciona (HL7: false); con la edición de la cláusula sin cargar (uri-ed), la cláusula
// sigue como hoy.
func TestVersionPinMembershipURIVersions(t *testing.T) {
	const (
		system = "http://example.org/fhir/CodeSystem/cs-uri"
		ed1    = "http://example.org/fhir/CodeSystem/cs-uri/version/20240101"
		ed2    = "http://example.org/fhir/CodeSystem/cs-uri/version/20250101"
		ed3    = "http://example.org/fhir/CodeSystem/cs-uri/version/20260101"
	)
	r := NewRegistry()
	pkg := &loader.Package{Name: "cs-uri", Version: "1", Resources: map[string]json.RawMessage{
		"CodeSystem/cs-uri":  json.RawMessage(`{"resourceType":"CodeSystem","id":"cs-uri","url":"` + system + `","version":"` + ed1 + `","status":"active","content":"complete","concept":[{"code":"a"}]}`),
		"ValueSet/uri-exact": json.RawMessage(`{"resourceType":"ValueSet","id":"uri-exact","url":"` + vpVSBase + `uri-exact","status":"active","compose":{"include":[{"system":"` + system + `","version":"` + ed1 + `","concept":[{"code":"a"}]}]}}`),
		"ValueSet/uri-ed":    json.RawMessage(`{"resourceType":"ValueSet","id":"uri-ed","url":"` + vpVSBase + `uri-ed","status":"active","compose":{"include":[{"system":"` + system + `","version":"` + ed2 + `","concept":[{"code":"a"}]}]}}`),
	}}
	if err := r.LoadFromPackages([]*loader.Package{pkg}); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		vs, version string
		want        Resolution
		why         string
	}{
		{"uri-exact", ed1, Valid, "HL7: true"},
		{"uri-exact", ed3, Invalid, "HL7: false; w está cargada y la otra fecha ≠ w"},
		{"uri-exact", "", Valid, "control, sin versión propia: unchanged from main"},
		// w=ed2 no está cargada: unchanged from main (HL7 da true en uri-ed)
		{"uri-ed", ed1, Valid, "control, w no cargada: unchanged from main"},
		{"uri-ed", ed2, Valid, "control, w no cargada: unchanged from main"},
		{"uri-ed", "", Valid, "control: unchanged from main"},
	} {
		t.Run(c.vs+"/"+c.version, func(t *testing.T) {
			res, err := r.ResolveCodeInValueSet(context.Background(), system, "a", vpVSBase+c.vs, LookupOptions{CodingVersion: c.version})
			if err != nil || res.Resolution != c.want {
				t.Errorf("= %v, %v; se espera %v (%s)", res.Resolution, err, c.want, c.why)
			}
		})
	}
}

// Un registro y dos Coding alternados, uno sin versión y otro v2, contra un include fijado a la 1: la respuesta de
// uno no se filtra al otro por ninguna caché, en los dos órdenes (la clave de answerCache lleva la versión propia).
func TestVersionPinMembershipAlternatingVersionsOneRegistry(t *testing.T) {
	for name, order := range map[string][]string{"nover then v2": {"", "2", "", "2"}, "v2 then nover": {"2", "", "2", ""}} {
		t.Run(name, func(t *testing.T) {
			r := vpRegistry(t, "1", "2")
			for i, v := range order {
				want := Valid
				if v == "2" {
					want = Invalid
				}
				if got := vpResolve(r, "pin1", v, "a"); got != want {
					t.Errorf("consulta %d (versión %q) = %v, se espera %v", i, v, got, want)
				}
			}
		})
	}
}

// «*» es todas las ediciones y no se compara como texto: aun con una edición cuya versión es literalmente «*»
// cargada, un include «*» sigue seleccionando un Coding de otra edición.
func TestVersionPinMembershipStarIsNotALiteralEdition(t *testing.T) {
	r := vpRegistry(t, "1", "2", "*")
	vpRun(t, r, []vpCase{
		{"star", "2", "a", Valid, "«*» no es una w concreta: la regla no actúa"},
		{"star", "1", "a", Valid, "«*» no es una w concreta: la regla no actúa"},
		{"star-excl1", "2", "a", Valid, "declarada (§8.2): el include «*» selecciona la 2 y el exclude fija la 1"},
		{"pin1", "2", "a", Invalid, "la regla actúa con w=1"},
	})
}

// §8.1: la versión se compara por su texto exacto, no por prefijo (HL7 compara exacto; evidencia r2, casos uri).
// Con la edición «1» cargada y también «10», un Coding de versión «10» (y «1.0» sin cargar) no es de la edición
// que fija el include, aunque «1» sea prefijo de ambas.
func TestVersionPinMembershipVersionIsNotMatchedByPrefix(t *testing.T) {
	r := vpRegistry(t, "1", "10")
	vpRun(t, r, []vpCase{
		{"pin1", "10", "a", Invalid, "edición distinta de la fijada (texto exacto, no prefijo)"},
		{"pin1", "1.0", "a", Invalid, "edición distinta de la fijada (texto exacto, no prefijo)"},
		{"pin1", "1", "a", Valid, "control: la edición fijada"},
	})
}

// vpHierarchyRegistry carga cs-ver con jerarquía en las ediciones 1 (a > b) y 2 (a > b, c), y tres value sets:
// un include con filtro is-a fijado a la edición 1, uno que lo importa (include.valueSet) y uno cuyo include
// fijado a la 1 lleva el filtro y se importa con otro include.
func vpHierarchyRegistry(t *testing.T) *Registry {
	t.Helper()
	r := NewRegistry()
	for ed, children := range map[string]string{"1": `{"code":"b"}`, "2": `{"code":"b"},{"code":"c"}`} {
		cs := `{"resourceType":"CodeSystem","id":"cs-ver-` + ed + `","url":"` + vpSystem + `","version":"` + ed + `","status":"active","content":"complete",` +
			`"concept":[{"code":"a","concept":[` + children + `]}]}`
		pkg := &loader.Package{Name: "cs-ver", Version: ed, Resources: map[string]json.RawMessage{"CodeSystem/cs-ver-" + ed: json.RawMessage(cs)}}
		if err := r.LoadFromPackages([]*loader.Package{pkg}); err != nil {
			t.Fatal(err)
		}
	}
	filtered := `{"include":[{"system":"` + vpSystem + `","version":"1","filter":[{"property":"concept","op":"is-a","value":"a"}]}]}`
	imports := `{"include":[{"valueSet":["` + vpVSBase + `filtered1"]}]}`
	res := map[string]json.RawMessage{
		"ValueSet/vs-filtered1": json.RawMessage(`{"resourceType":"ValueSet","id":"vs-filtered1","url":"` + vpVSBase + `filtered1","status":"active","compose":` + filtered + `}`),
		"ValueSet/vs-imports":   json.RawMessage(`{"resourceType":"ValueSet","id":"vs-imports","url":"` + vpVSBase + `imports","status":"active","compose":` + imports + `}`),
	}
	if err := r.LoadFromPackages([]*loader.Package{{Name: "vs", Version: "1", Resources: res}}); err != nil {
		t.Fatal(err)
	}
	return r
}

// La regla vale también para una cláusula con filtros (§8.1: «una cláusula», no solo las que enumeran códigos): el
// include is-a a de la edición 1 cargada no selecciona un Coding de versión 2, aunque b esté en las dos ediciones.
// El Coding de versión 1 es el control que dice que el filtro sí selecciona cuando la versión coincide.
func TestVersionPinMembershipFilteredClause(t *testing.T) {
	r := vpHierarchyRegistry(t)
	vpRun(t, r, []vpCase{
		{"filtered1", "1", "b", Valid, "control, v=w: el filtro is-a selecciona b"},
		{"filtered1", "2", "b", Invalid, "regla: w=1 está cargada y v=2 ≠ w, la cláusula con filtro no selecciona"},
		{"filtered1", "2", "c", Invalid, "regla: v=2 ≠ w; c además no es de la edición 1"},
		{"filtered1", "", "b", Valid, "control, sin versión propia: unchanged from main"},
	})
}

// La versión propia del Coding se conserva al entrar a un value set importado (include.valueSet): la
// intersección con un value set cuyo include fija la edición 1 no selecciona al Coding de versión 2.
func TestVersionPinMembershipImportedValueSet(t *testing.T) {
	r := vpHierarchyRegistry(t)
	vpRun(t, r, []vpCase{
		{"imports", "1", "b", Valid, "control, v=w a través de la importación"},
		{"imports", "2", "b", Invalid, "regla: el value set importado fija la 1 y v=2 ≠ w"},
		{"imports", "", "b", Valid, "control, sin versión propia: unchanged from main"},
	})
}
