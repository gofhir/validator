package validator

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
)

// Pertenencia por la versión propia del Coding y su binding, medidos contra el HL7 validator 7.0.10 con `-tx n/a`
// (gofhir/validator#248; plan docs/plans/2026-12-26-version-membership.md §8.2). Los esperados salen del hl7-raw.json
// de cada edición (R4, R4B, R5) y de cada IG (las dos ediciones cargadas, o solo la 1); ninguno sale de correr gofhir.
// Cada instancia es un Observation cuyo code trae un Coding de cs-ver, contra el perfil obs-<vs>, que lleva un
// binding required y tres constraints: `memberOf true` (mot), `memberOf false` (mof) y `memberOf empty` (moe), de las
// que sale el tri-estado de HL7. El binding se compara solo por la presencia del NV («None of the codings provided are
// in the value set …»): los mensajes VD, VDV y NDEF de HL7 quedan fuera de #248.

const versionMembershipEvidence = "../../docs/plans/evidence/2026-12-26-version-membership"

var versionMembershipFhir = []struct{ dir, fhir string }{{"r4", "4.0.1"}, {"r4b", "4.3.0"}, {"r5", "5.0.0"}}

// vmCell es lo que HL7 respondió en una instancia: el valor de memberOf y si el binding dio NV.
type vmCell struct {
	memberOf string // true, false o empty
	nv       bool
}

var vmConstraintKey = regexp.MustCompile(`^Constraint failed: (mot|mof|moe):`)

// vmLoadHL7 lee el hl7-raw.json de una edición e IG: una celda por «vs__coding».
func vmLoadHL7(t *testing.T, dir, ig string) map[string]vmCell {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(versionMembershipEvidence, dir, ig, "hl7-raw.json"))
	if err != nil {
		t.Fatal(err)
	}
	var bundle struct {
		Entry []struct {
			Resource struct {
				Extension []struct {
					URL         string `json:"url"`
					ValueString string `json:"valueString"`
				} `json:"extension"`
				Issue []struct {
					Details struct {
						Text string `json:"text"`
					} `json:"details"`
				} `json:"issue"`
			} `json:"resource"`
		} `json:"entry"`
	}
	if err := json.Unmarshal(data, &bundle); err != nil {
		t.Fatal(err)
	}
	out := map[string]vmCell{}
	for _, e := range bundle.Entry {
		name := ""
		for _, x := range e.Resource.Extension {
			if strings.HasSuffix(x.URL, "operationoutcome-file") {
				name = strings.TrimSuffix(filepath.Base(x.ValueString), ".json")
			}
		}
		if name == "" {
			continue
		}
		failed := map[string]bool{}
		nv := false
		for _, is := range e.Resource.Issue {
			if m := vmConstraintKey.FindStringSubmatch(is.Details.Text); m != nil {
				failed[m[1]] = true
			}
			if strings.HasPrefix(is.Details.Text, "None of the codings provided are in the value set") {
				nv = true
			}
		}
		out[name] = vmCell{memberOf: vmDecode(t, dir+"/"+ig+"/"+name, failed), nv: nv}
	}
	return out
}

// vmValidator carga el IG de una edición (las dos ediciones de cs-ver, o solo la 1) en un validador de esa versión.
func vmValidator(t *testing.T, fhir, dir, ig string) *Validator {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(versionMembershipEvidence, dir, ig, "ig", "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("sin IG en %s/%s: %v", dir, ig, err)
	}
	res := make([][]byte, 0, len(files))
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		res = append(res, b)
	}
	v, err := New(WithVersion(fhir), WithConformanceResources(res))
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// vmGofhir es lo que gofhir responde a la instancia: memberOf por el motor de constraints y NV por el binding.
func vmGofhir(t *testing.T, v *Validator, dir, ig, name string) vmCell {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(versionMembershipEvidence, dir, ig, "inst", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	res, err := v.Validate(context.Background(), data)
	if err != nil {
		t.Fatal(err)
	}
	failed := map[string]bool{}
	nv := false
	for _, is := range res.Issues {
		if is.MessageID == "CONSTRAINT_FAILED" && is.Severity == issue.SeverityError {
			if m := vmConstraintKey.FindStringSubmatch(is.Diagnostics); m != nil {
				failed[m[1]] = true
			}
		}
		if is.MessageID == "BINDING_REQUIRED_NO_CODING" {
			nv = true
		}
	}
	return vmCell{memberOf: vmDecode(t, dir+"/"+ig+"/"+name, failed), nv: nv}
}

// vmDecode lee el tri-estado de memberOf de las tres sondas mot, mof y moe: exactamente una pasa, así que fallan
// exactamente dos claves distintas. Con cualquier otra cantidad (cero fallas incluida: una instancia que no corrió
// las sondas) la celda no se puede leer y el test falla, en lugar de leerse como true.
func vmDecode(t *testing.T, cell string, failed map[string]bool) string {
	t.Helper()
	got, ok := vmTriState(failed)
	if !ok {
		t.Fatalf("%s: %d sondas fallidas (%v), se esperan exactamente 2 de mot, mof y moe", cell, len(failed), failed)
	}
	return got
}

// vmTriState es la lectura pura de vmDecode: ok es false si no hay exactamente dos claves fallidas.
func vmTriState(failed map[string]bool) (string, bool) {
	if len(failed) != 2 {
		return "", false
	}
	switch {
	case !failed["mot"]:
		return "true", true
	case !failed["mof"]:
		return "false", true
	default:
		return "empty", true
	}
}

// Cero, una o tres sondas fallidas no se leen: cero no es «true».
func TestVMTriStateRequiresExactlyTwoFailedProbes(t *testing.T) {
	for _, tt := range []struct {
		failed map[string]bool
		want   string
		ok     bool
	}{
		{map[string]bool{}, "", false},
		{map[string]bool{"mot": true}, "", false},
		{map[string]bool{"mot": true, "mof": true, "moe": true}, "", false},
		{map[string]bool{"mof": true, "moe": true}, "true", true},
		{map[string]bool{"mot": true, "moe": true}, "false", true},
		{map[string]bool{"mot": true, "mof": true}, "empty", true},
	} {
		if got, ok := vmTriState(tt.failed); got != tt.want || ok != tt.ok {
			t.Errorf("vmTriState(%v) = %q, %v; want %q, %v", tt.failed, got, ok, tt.want, tt.ok)
		}
	}
}

// vmRule son las celdas que la regla de #248 decide (plan §8.1): una cláusula del sistema con versión concreta w
// cargada no selecciona un Coding con versión propia v ≠ w, esté v cargada o no. Por «ig/vs__coding», con lo esperado
// igual a lo que HL7 respondió; las declaradas (plan §8.2) dicen lo esperado y por qué difieren de HL7.
var vmRule = map[string]*struct {
	memberOf string
	nv       bool
	why      string // vacío: igual a HL7
}{
	// Igual a HL7, con las dos ediciones cargadas.
	"both/pin1__v1a": nil, "both/pin1__v2a": nil, "both/pin1__v1c": nil, "both/pin1__v2c": nil,
	"both/pin1__a-nover": nil, "both/pin1__c-nover": nil,
	"both/pin2c__v1a": nil, "both/pin2c__v1c": nil, "both/pin2c__v2a": nil, "both/pin2c__v2c": nil,
	"both/pin2c__a-nover": nil, "both/pin2c__c-nover": nil,
	"both/whole1__v1a": nil, "both/whole1__v2a": nil, "both/whole1__v1c": nil, "both/whole1__v2c": nil,
	"both/two-ed__v1a": nil, "both/two-ed__v1c": nil, "both/two-ed__v2c": nil,
	// Declaradas (§8.2).
	// «*» es todas las ediciones (ValueSet.compose.include.version); HL7 lo toma como texto literal, no halla la
	// edición «*», avisa NDEF y deja vacío. La edición 2 no está excluida: el exclude fija la 1.
	"both/star-excl1__v2a": {"true", false, "HL7 toma * como literal y da vacío; la edición 2 no está excluida"},
	// HL7 es incoherente: memberOf da true y el binding da NV. v2a no es de la edición 2 (su include lista solo c).
	"both/two-ed__v2a": {"false", true, "HL7 es incoherente: memberOf true y NV; a no está en el include de la edición 2"},
	// La edición 3 no está cargada, pero la regla vale esté o no cargada v (§8.1): el include fija la 1 y 3 ≠ 1.
	// HL7 avisa NDEF y deja vacío; sin la edición 3 no hay respuesta que dar, y el binding ya dice NV hoy.
	"both/pin1__v3a": {"false", true, "v=3 no está cargada y ≠ w=1; HL7 da NDEF y vacío"},
	// Con solo la 1 cargada, un v2a contra cs|1: w está cargada y v ≠ w, así que no selecciona; HL7 da NDEF y vacío.
	// El NV queda como lo da el binding hoy (la pertenencia es false, el binding es required).
	"only-v1/pin1__v2a": {"false", true, "w=1 está cargada y v=2 ≠ w; HL7 da NDEF y vacío"},
	// Como star-excl1/v2a: el exclude fija la edición 1, que está cargada, y v=3 ≠ 1, así que no la quita, esté o no
	// cargada la 3 (§8.1). El binding sigue por versionUnknown, como hoy, sin NV. HL7 da NDEF y vacío.
	"both/star-excl1__v3a": {"true", false, "el exclude fija w=1 y v=3 ≠ w, así que no quita a; HL7 da NDEF y vacío"},
}

// vmControl son las celdas que #248 no cambia («unchanged from main»): sin versión propia, include o exclude sin
// versión o con «*», o w sin cargar. Los esperados son lo que da main hoy, no lo que da HL7: HL7 toma «*» como texto
// literal y es vacío ahí (se mide aparte), y es incoherente en two-ed con un Coding sin versión. Son la especificación
// de que la regla no toca estos casos; si cambian, el cambio es de otra incidencia.
var vmControl = map[string]struct {
	memberOf string
	nv       bool
}{
	"both/star__v1a": {"true", false}, "both/star__v2a": {"true", false}, "both/star__a-nover": {"true", false},
	"both/star-excl1__v1a": {"false", true}, "both/star-excl1__a-nover": {"false", true},
	"both/nover__v1a": {"true", false}, "both/nover__v2a": {"true", false}, "both/nover__v3a": {"true", false},
	"both/nover__a-nover":   {"true", false},
	"both/whole-nover__v1a": {"true", false}, "both/whole-nover__v2a": {"true", false}, "both/whole-nover__v3a": {"true", false},
	"both/whole-nover__a-nover": {"true", false},
	"both/excl-nover__v1a":      {"false", true},
	"both/two-ed__a-nover":      {"true", false},
	"both/pin2c__v3a":           {"false", true},
	"only-v1/nover__v1a":        {"true", false}, "only-v1/nover__v2a": {"true", false}, "only-v1/nover__a-nover": {"true", false},
	"only-v1/star__v1a": {"true", false}, "only-v1/star__v2a": {"true", false}, "only-v1/star__a-nover": {"true", false},
	"only-v1/star-excl1__v1a": {"false", true}, "only-v1/star-excl1__a-nover": {"false", true},
	"only-v1/whole-nover__v1a": {"true", false}, "only-v1/whole-nover__v2a": {"true", false}, "only-v1/whole-nover__a-nover": {"true", false},
	"only-v1/pin1__v1a": {"true", false}, "only-v1/pin1__a-nover": {"true", false},
}

// TestVersionMembershipMatrix compara, en R4, R4B y R5, las celdas que la regla decide con HL7 (o con la
// declarada) y comprueba que las celdas de control dan lo de main. Fallan hoy las celdas donde el Coding trae una versión
// distinta de la que fija el include: la pertenencia local ignora la versión propia del Coding.
func TestVersionMembershipMatrix(t *testing.T) {
	for _, ver := range versionMembershipFhir {
		for _, ig := range []string{"both", "only-v1"} {
			t.Run(ver.dir+"/"+ig, func(t *testing.T) {
				hl7 := vmLoadHL7(t, ver.dir, ig)
				v := vmValidator(t, ver.fhir, ver.dir, ig)
				for key, d := range vmRule {
					if !strings.HasPrefix(key, ig+"/") {
						continue
					}
					name := strings.TrimPrefix(key, ig+"/")
					t.Run("rule/"+name, func(t *testing.T) {
						h, ok := hl7[name]
						if !ok {
							t.Fatalf("HL7 no respondió %s", name)
						}
						want, why := h, "HL7"
						if d != nil {
							want, why = vmCell{d.memberOf, d.nv}, d.why
							if want == h {
								t.Errorf("declarada como diferencia pero HL7 da lo mismo (%v): reclasificar", h)
							}
						}
						got := vmGofhir(t, v, ver.dir, ig, name)
						if got.memberOf != want.memberOf {
							t.Errorf("memberOf = %s, se espera %s (%s)", got.memberOf, want.memberOf, why)
						}
						if got.nv != want.nv {
							t.Errorf("NV = %v, se espera %v (%s)", got.nv, want.nv, why)
						}
					})
				}
				for key, c := range vmControl {
					if !strings.HasPrefix(key, ig+"/") {
						continue
					}
					name := strings.TrimPrefix(key, ig+"/")
					t.Run("control/"+name, func(t *testing.T) {
						got := vmGofhir(t, v, ver.dir, ig, name)
						if got != (vmCell{c.memberOf, c.nv}) {
							t.Errorf("memberOf/NV = %s/%v, se espera %s/%v (unchanged from main)", got.memberOf, got.nv, c.memberOf, c.nv)
						}
					})
				}
			})
		}
	}
}

// vmURICells son las celdas de las instancias de r2 cuyo Coding trae una versión con forma de URI (SNOMED CT, LOINC):
// la comparación es de texto exacto. El sistema uri-exact fija la edición cargada 20240101; uri-ed fija «…/ed/1», que no
// es ninguna edición cargada, y la cláusula sigue como hoy.
var vmURICells = []struct {
	name string
	want vmCell // igual a lo que HL7 respondió (se comprueba contra el hl7-raw.json)
}{
	{"uri-exact__a-20240101", vmCell{"true", false}},
	{"uri-exact__a-20250101", vmCell{"false", true}},
	{"uri-exact__a-nover", vmCell{"true", false}},
	{"uri-ed__a-20240101", vmCell{"true", false}},
	{"uri-ed__a-20250101", vmCell{"true", false}},
}

// vmURIControls son celdas de r2 que #248 no cambia («unchanged from main»): un Coding sin versión propia contra
// uri-ed. HL7 da vacío (avisa que la edición «…/ed/1» no está) y no reporta NV; gofhir da true, igual que main.
var vmURIControls = []struct {
	name string
	hl7  vmCell // lo que HL7 respondió
	want vmCell // lo que da main
}{
	{"uri-ed__a-nover", vmCell{"empty", false}, vmCell{"true", false}},
}

// TestVersionMembershipMatrixURIVersions: memberOf y NV se comparan por separado, en R4, R4B y R5, con lo que HL7
// 7.0.10 respondió (evidencia r2). La otra fecha no es miembro cuando la cláusula fija una edición cargada (uri-exact),
// y con la edición de la cláusula sin cargar (uri-ed, control) la cláusula sigue como hoy.
func TestVersionMembershipMatrixURIVersions(t *testing.T) {
	for _, ver := range versionMembershipFhir {
		t.Run(ver.dir, func(t *testing.T) {
			dir := "r2/" + ver.dir
			hl7 := vmLoadHL7(t, dir, "")
			v := vmValidator(t, ver.fhir, dir, "")
			for _, c := range vmURIControls {
				t.Run("control/"+c.name, func(t *testing.T) {
					if h, ok := hl7[c.name]; !ok || h != c.hl7 {
						t.Fatalf("HL7 respondió %v para %s; la evidencia registra %v", h, c.name, c.hl7)
					}
					if got := vmGofhir(t, v, dir, "", c.name); got != c.want {
						t.Errorf("%s = %v, se espera %v (igual que main)", c.name, got, c.want)
					}
				})
			}
			for _, c := range vmURICells {
				t.Run(c.name, func(t *testing.T) {
					h, ok := hl7[c.name]
					if !ok {
						t.Fatalf("HL7 no respondió %s", c.name)
					}
					if h != c.want {
						t.Fatalf("lo esperado %v no es lo que HL7 respondió (%v)", c.want, h)
					}
					got := vmGofhir(t, v, dir, "", c.name)
					if got.memberOf != c.want.memberOf {
						t.Errorf("memberOf = %s, se espera %s (HL7)", got.memberOf, c.want.memberOf)
					}
					if got.nv != c.want.nv {
						t.Errorf("NV = %v, se espera %v (HL7)", got.nv, c.want.nv)
					}
				})
			}
		})
	}
}
