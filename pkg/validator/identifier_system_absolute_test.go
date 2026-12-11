package validator

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
)

// Plan docs/plans/2026-12-09-identifier-system-absolute.md (v6 = §11, con §12 y §13), paso 5: pruebas en rojo antes
// del código.
//
// Identifier.system (datatypes.html#Identifier; R5: «an absolute URL»; R4 y R4B: «a URL») que no empieza con `urn:`,
// `http:` o `https:` (minúsculas, el texto tal cual, sin recortar) da un error `TYPE_IDENTIFIER_SYSTEM_NOT_ABSOLUTE`
// (severidad error, code `code-invalid`) en la ruta del Identifier, no en `.system`. Vale en R4, R4B y R5, como HL7.
//
// Los esperados salen de HL7 7.0.8, nunca de correr gofhir:
// docs/plans/evidence/2026-12-09-identifier-system-absolute/{probes,probes-r1,probes-r2,probes-v4}/summary-hl7.txt
// (iguales en R4, R4B y R5 salvo donde cada fila lo dice). La puerta (mut-type-013) está en
// docs/plans/evidence/2026-12-04-mhd-gate-rerun/triage-dump.txt.
//
// Correspondencia de rutas de HL7 a gofhir (la de los demás tests de esta carpeta):
//   - `value.ofType(Identifier)` -> `valueIdentifier`;
//   - `resource/*Patient/p*/` (y `contained[0]/*Organization/o*/`) -> sin el comentario: `resource` y `contained[0]`;
//   - el ID de HL7 `Type_Specific_Checks_DT_Identifier_System` -> `TYPE_IDENTIFIER_SYSTEM_NOT_ABSOLUTE`;
//   - `Validation_VAL_Profile_NotSlice` -> `SLICING_NO_MATCH`; `Validation_VAL_Profile_Minimum_SLICE(_EXT)` ->
//     `SLICING_CARDINALITY_MIN` (solo se cuenta, sin comparar la ruta: HL7 da el recurso y gofhir el slice).
//
// Solo se compara la regla (y, en la conformidad, los dos IDs de slicing): los demás issues de cada sonda (el error de
// forma, ele-1, el espacio en blanco, ident-1, el ruido de Coverage) no son de este incremento.

const isaDir = "testdata/identifier_system_absolute"

const (
	isaRuleID = "TYPE_IDENTIFIER_SYSTEM_NOT_ABSOLUTE"
	isaText   = "Identifier.system must be an absolute reference, not a local reference"
)

var isaVersions = []string{"4.0.1", "4.3.0", "5.0.0"}

// isaNone es «ningún error de la regla» (distinto de nil, que en r5 significa «igual que en R4 y R4B»).
var isaNone = []string{}

// isaValidator es el validador de la versión con los perfiles de las sondas: ig/<versión>/*.json y ig/common/*.json
// (las definiciones de extensión de probes-r1, sin fhirVersion en la evidencia: aquí se les pone el de la versión).
func isaValidator(t testing.TB, version string) *Validator {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(isaDir, "ig", version, "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no profiles for %s: %v", version, err)
	}
	common, err := filepath.Glob(filepath.Join(isaDir, "ig", "common", "*.json"))
	if err != nil || len(common) == 0 {
		t.Fatalf("no common profiles: %v", err)
	}
	slices.Sort(files)
	slices.Sort(common)
	defs := make([][]byte, 0, len(files)+len(common))
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		defs = append(defs, b)
	}
	for _, f := range common {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		m["fhirVersion"] = version
		b, err = json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		defs = append(defs, b)
	}
	return crValidator(t, version, defs...)
}

func isaRead(t testing.TB, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(isaDir, "cases", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func isaRun(t testing.TB, v *Validator, body []byte, opts ...ValidateOption) *issue.Result {
	t.Helper()
	res, err := v.Validate(checkedCtx(t), body, opts...)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// isaRule son las rutas de los issues de la regla de res, ordenadas (una por issue: un duplicado se ve). Cada issue
// debe tener la severidad, el code y el texto de HL7, y una sola ruta.
func isaRule(t testing.TB, res *issue.Result) []string {
	t.Helper()
	out := []string{}
	for _, is := range res.Issues {
		if is.MessageID != isaRuleID {
			continue
		}
		if is.Severity != issue.SeverityError || is.Code != issue.CodeCodeInvalid {
			t.Errorf("rule issue has severity %q, code %q; want error, code-invalid", is.Severity, is.Code)
		}
		if !strings.HasPrefix(is.Diagnostics, isaText) {
			t.Errorf("rule issue text %q, want %q", is.Diagnostics, isaText)
		}
		if len(is.Expression) != 1 {
			t.Errorf("rule issue has %d expressions, want 1: %v", len(is.Expression), is.Expression)
			continue
		}
		out = append(out, is.Expression[0])
	}
	slices.Sort(out)
	return out
}

func isaCount(res *issue.Result, id issue.DiagnosticID) int {
	n := 0
	for _, is := range res.Issues {
		if is.MessageID == string(id) {
			n++
		}
	}
	return n
}

// isaProbe es una sonda de HL7: las rutas de la regla que debe dar gofhir en cada versión.
type isaProbe struct {
	file string   // en testdata/identifier_system_absolute/cases
	src  string   // de dónde sale lo esperado
	want []string // R4, R4B y R5
	r5   []string // si no es nil, lo esperado en R5
}

func (c isaProbe) wantFor(version string) []string {
	if version == "5.0.0" && c.r5 != nil {
		return c.r5
	}
	return c.want
}

func isaRunProbes(t *testing.T, probes []isaProbe) {
	t.Helper()
	for _, version := range isaVersions {
		v := isaValidator(t, version)
		for _, c := range probes {
			t.Run(version+"/"+c.file, func(t *testing.T) {
				res := isaRun(t, v, isaRead(t, c.file))
				want := slices.Clone(c.wantFor(version))
				slices.Sort(want)
				if got := isaRule(t, res); !slices.Equal(got, want) {
					t.Errorf("%s\n got: %q\nwant: %q\n%s", c.src, got, want, bjDump(res))
				}
			})
		}
	}
}

// ---------------------------------------------------------------------------------------------------------------
// 1. Bordes del prefijo (plan §8.3 y §9; probes, probes-r1 y probes-r2).

func isaFire(file, src string) isaProbe {
	return isaProbe{file: file, src: src, want: []string{"Patient.identifier[0]"}}
}

func isaQuiet(file, src string) isaProbe {
	return isaProbe{file: file, src: src, want: isaNone}
}

var isaPrefixProbes = []isaProbe{
	// Aceptados: empiezan con urn:, http: o https: en minúsculas, también el prefijo solo (probes-r1).
	isaQuiet("s-http", "probes s-http: http://example.org/ids"),
	isaQuiet("s-https", "probes s-https"),
	isaQuiet("s-http-noslash", "probes s-http-noslash: «http:foo»"),
	isaQuiet("s-urn-oid", "probes s-urn-oid"),
	isaQuiet("s-urn-uuid", "probes s-urn-uuid"),
	isaQuiet("s-urn-other", "probes s-urn-other"),
	isaQuiet("s-http-only", "probes-r1 s-http-only: exactamente «http:»"),
	isaQuiet("s-https-only", "probes-r1 s-https-only: exactamente «https:»"),
	isaQuiet("s-urn-only", "probes-r1 s-urn-only: exactamente «urn:»"),
	isaQuiet("s-https-slashes", "probes-r1 s-https-slashes: «https://»"),
	isaQuiet("s-urn-oid-no-colon", "probes-r1 s-urn-oid-no-colon: «urn:oid» ya empieza con urn:"),
	isaQuiet("s-urn-uuid-no-colon", "probes-r1 s-urn-uuid-no-colon"),
	// «urn: bad»: HL7 da solo el error de espacio en blanco del uri, no la regla.
	isaQuiet("s-urn-space", "probes-r1 s-urn-space: «urn: bad» (solo Type_Specific_Checks_DT_URI_WS)"),
	// Un espacio al final de un http: no cambia el prefijo (se compara sin recortar, pero el prefijo sigue ahí).
	isaQuiet("s-trailing-space-http", "probes-r1 s-trailing-space-http: «http://example.org »"),
	// Prefijo con escape JSON: se compara el texto decodificado (probes-r2 escaped-prefix: «http:foo»).
	isaQuiet("escaped-prefix", "probes-r2 escaped-prefix: el escape se decodifica a «http:foo»"),
	// «http:\nfoo»: HL7 da solo el error de la regex de uri, no la regla (probes-r2).
	isaQuiet("newline-after-prefix", "probes-r2 newline-after-prefix"),
	// system ausente, o solo con su _system: nada (probes).
	isaQuiet("s-none", "probes s-none"),
	isaQuiet("s-ext-only", "probes s-ext-only: solo _system"),
	// «http://exa mple.org»: el texto empieza con http:, así que la regla no se dispara (plan §2.4); HL7 da solo el
	// error de espacio en blanco.
	isaQuiet("s-space", "probes s-space: «http://exa mple.org»"),
	// urn:ietf:rfc:3986 sin una URI completa en value es otra regla (plan §1, fuera de alcance).
	isaQuiet("s-urn-ietf", "probes s-urn-ietf: otra regla, no esta"),

	// Dan la regla.
	isaFire("s-empty", "probes-r1 s-empty: «» (además de ele-1 y «value cannot be empty»)"),
	isaFire("s-space-only", "probes-r1 s-space-only: « »"),
	isaFire("s-leading-space-http", "probes-r1 s-leading-space-http: « http://example.org» (además el error de espacio)"),
	isaFire("s-leading-space-local", "probes-r1 s-leading-space-local"),
	isaFire("s-tab-http", "probes-r1 s-tab-http: tab inicial"),
	isaFire("s-trailing-space-local", "probes-r1 s-trailing-space-local: «local »"),
	isaFire("nbsp-leading", "probes-r2 nbsp-leading: NBSP inicial (además el error de espacio)"),
	isaFire("zero-width-in-scheme", "probes-r2 zero-width-in-scheme: carácter de ancho cero dentro del scheme"),
	isaFire("s-upper-https", "probes-r1 s-upper-https: «HTTPS://…»"),
	isaFire("s-upper-urn-oid", "probes-r1 s-upper-urn-oid: «URN:oid:…»"),
	isaFire("s-upper-scheme", "probes s-upper-scheme"),
	isaFire("s-ftp", "probes s-ftp"),
	isaFire("s-mailto", "probes s-mailto"),
	isaFire("s-bad-scheme", "probes s-bad-scheme: «x:y»"),
	isaFire("s-local-word", "probes s-local-word: «local»"),
	isaFire("s-local-novalue", "probes s-local-novalue (en R5 además ident-1, un warning aparte)"),
	isaFire("s-hash", "probes s-hash: «#local» (además un warning de referencia interna)"),
	isaFire("s-digits", "probes s-digits"),
	isaFire("s-dotted", "probes s-dotted"),
	isaFire("s-empty-scheme", "probes s-empty-scheme"),
	isaFire("s-scheme-only", "probes s-scheme-only"),
	isaFire("s-trailing-colon", "probes s-trailing-colon"),
	isaFire("s-netpath", "probes s-netpath"),
	isaFire("s-abs-path", "probes s-abs-path"),
	isaFire("s-rel-path", "probes s-rel-path"),
	isaFire("s-oid-bare", "probes s-oid-bare"),
	isaFire("s-uuid-bare", "probes s-uuid-bare"),
	isaFire("s-system-with-extension", "probes-r1 s-system-with-extension: system local con su _system"),
	// El valor que deja la coerción de #235: 42 -> «42» y true -> «true» dan el error de tipo JSON y la regla.
	isaFire("s-num42", "probes s-num42: «Error parsing JSON: the primitive value must be a string» y la regla"),
	isaFire("s-bool", "probes-r1 s-bool: true -> «true»"),
}

// Plan §3 y §8.3: los bordes del prefijo × R4, R4B y R5, con la ruta exacta (el Identifier, no .system) y la cantidad.
func TestIdentifierSystemAbsolutePrefixBoundaries(t *testing.T) {
	isaRunProbes(t, isaPrefixProbes)
}

// Un system que no es un string (null, arreglo, objeto): HL7 da solo el error de forma, sin la regla (probes-r1
// s-null, s-array, s-object). Aquí se fija que gofhir sigue dando un error en el system y ninguno de la regla.
func TestIdentifierSystemAbsoluteNonStringSystemGivesOnlyTheShapeError(t *testing.T) {
	for _, version := range isaVersions {
		v := isaValidator(t, version)
		for _, file := range []string{"s-null", "s-array", "s-object"} {
			t.Run(version+"/"+file, func(t *testing.T) {
				res := isaRun(t, v, isaRead(t, file))
				if got := isaRule(t, res); len(got) != 0 {
					t.Errorf("rule given for a system that is not a string: %q\n%s", got, bjDump(res))
				}
				var onSystem bool
				for _, is := range res.Issues {
					if is.Severity == issue.SeverityError && len(is.Expression) > 0 && is.Expression[0] == "Patient.identifier[0].system" {
						onSystem = true
					}
				}
				if !onSystem {
					t.Errorf("no error at Patient.identifier[0].system\n%s", bjDump(res))
				}
			})
		}
	}
}

// Plan §4.4 (metamórfico): anteponer «http:» al texto de un system local quita la regla y nada más (solo los casos
// sin otros issues de error propios del texto, plan §8.6: «#local» da además un warning, y los de espacio dan su
// error de uri, que se compara también: tienen que ser los mismos con y sin el prefijo).
func TestIdentifierSystemAbsoluteMetamorphicPrefix(t *testing.T) {
	texts := []string{"local", "x:y", "1.2.840.113619.6.2", "123", "/a/b", "a/b", "FTP://h", "ftp://h", "mailto:a@b", "HTTP://h", "#frag", "", " "}
	build := func(system string) []byte {
		b, err := json.Marshal(map[string]any{
			"resourceType": "Patient",
			"identifier":   []any{map[string]any{"system": system, "value": "v"}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	for _, version := range isaVersions {
		v := isaValidator(t, version)
		for _, text := range texts {
			t.Run(version+"/"+text, func(t *testing.T) {
				local := isaRun(t, v, build(text))
				if got := isaRule(t, local); !slices.Equal(got, []string{"Patient.identifier[0]"}) {
					t.Fatalf("local %q: rule paths %q, want one at Patient.identifier[0]\n%s", text, got, bjDump(local))
				}
				// El resto de los issues del texto local, sin la regla.
				rest := func(res *issue.Result) []string {
					var out []string
					for _, is := range res.Issues {
						if is.MessageID != isaRuleID && (is.Severity == issue.SeverityError || is.Severity == issue.SeverityFatal) {
							out = append(out, is.MessageID+" "+strings.Join(is.Expression, ","))
						}
					}
					slices.Sort(out)
					return out
				}
				abs := isaRun(t, v, build("http:"+text))
				if got := isaRule(t, abs); len(got) != 0 {
					t.Errorf("http:%q still gives the rule at %q", text, got)
				}
				// Con el texto vacío o de espacios, el prefijo agrega o quita errores propios del texto (ele-1,
				// «cannot be empty»); solo se compara donde el texto no los tiene.
				if text != "" && !strings.ContainsAny(text, " \t#") {
					if a, b := rest(local), rest(abs); !slices.Equal(a, b) {
						t.Errorf("errors other than the rule differ with the prefix:\n local: %q\n   abs: %q", a, b)
					}
				}
			})
		}
	}
}

// ---------------------------------------------------------------------------------------------------------------
// 2. Posiciones (plan §8.1; probes, probes-r1).

var isaPositionProbes = []isaProbe{
	{file: "pos-array", src: "probes pos-array: tres ítems, el 0 absoluto, el 1 y el 2 locales",
		want: []string{"Patient.identifier[1]", "Patient.identifier[2]"}},
	{file: "pos-reference", src: "probes pos-reference: Reference.identifier",
		want: []string{"Patient.generalPractitioner[0].identifier"}},
	{file: "pos-contained", src: "probes pos-contained: HL7 `Patient.contained[0]/*Organization/o*/.identifier[0]`",
		want: []string{"Patient.contained[0].identifier[0]"}},
	{file: "pos-bundle", src: "probes pos-bundle: HL7 `Bundle.entry[0].resource/*Patient/p*/.identifier[0]`",
		want: []string{"Bundle.entry[0].resource.identifier[0]"}},
	{file: "pos-extension", src: "probes pos-extension: extensión sin definición, HL7 `value.ofType(Identifier)`",
		want: []string{"Patient.extension[0].valueIdentifier"}},
	{file: "pos-nested-assigner", src: "probes-r1 pos-nested-assigner: un Identifier dentro de otro (assigner.identifier)",
		want: []string{"Patient.identifier[0]", "Patient.identifier[0].assigner.identifier"}},
	{file: "pos-modifier-extension", src: "probes-r1 pos-modifier-extension: HL7 `modifierExtension[0].value.ofType(Identifier)`",
		want: []string{"Patient.modifierExtension[0].valueIdentifier"}},
	{file: "pos-parameters-part", src: "probes-r1 pos-parameters-part",
		want: []string{"Parameters.parameter[0].part[0].valueIdentifier"}},
	{file: "pos-parameters-resource", src: "probes-r1 pos-parameters-resource: HL7 `parameter[0].resource/*Patient/null*/.identifier[0]`",
		want: []string{"Parameters.parameter[0].resource.identifier[0]"}},
	// Las hijos `_x` de un primitivo (`_x.extension`): el hueco que tiene UCUM (plan §8.1).
	{file: "pos-primitive-extension", src: "probes-r1 pos-primitive-extension: `_birthDate.extension` sin valor primitivo en el padre",
		want: []string{"Patient.birthDate.extension[0].valueIdentifier"}},
	{file: "pos-primitive-extension-with-value", src: "probes-r1 pos-primitive-extension-with-value: birthDate con su _birthDate",
		want: []string{"Patient.birthDate.extension[0].valueIdentifier"}},
	{file: "pos-system-extension-identifier", src: "probes-r1 pos-system-extension-identifier: `identifier[0]._system.extension` (absoluto en el Identifier, local en la extensión)",
		want: []string{"Patient.identifier[0].system.extension[0].valueIdentifier"}},
	// Normalize (#235): el texto que se valida es el normalizado.
	{file: "normalize-wrap", src: "probes-r1 normalize-wrap: un objeto en lugar del arreglo se envuelve; HL7 da la regla en identifier[0]",
		want: []string{"Patient.identifier[0]"}},
	{file: "normalize-reindex", src: "probes-r1 normalize-reindex: [false, {…}] se reindexa; HL7 da la regla en identifier[0]",
		want: []string{"Patient.identifier[0]"}},
	{file: "normalize-drop-contained", src: "probes-r1 normalize-drop-contained: un contenido sin resourceType se quita y no se visita",
		want: isaNone},
	// Solo en R5 (Coverage.subscriberId y Coverage.class.value son Identifier): HL7 la da en R5 y no en R4 ni R4B, donde
	// el elemento es otro tipo (probes-r1 pos-r5-coverage; la ruta de HL7 es `Coverage.subscriberId[0]` y
	// `Coverage.class[0].value`).
	{file: "pos-r5-coverage", src: "probes-r1 pos-r5-coverage: R5 sí, R4 y R4B no",
		want: isaNone,
		r5:   []string{"Coverage.class[0].value", "Coverage.subscriberId[0]"}},
}

// Plan §8.1 y §11.4: todas las posiciones × R4, R4B y R5.
func TestIdentifierSystemAbsolutePositions(t *testing.T) {
	isaRunProbes(t, isaPositionProbes)
}

// ---------------------------------------------------------------------------------------------------------------
// 3. Conformidad (plan §12; probes-r2 y probes-v4; la puerta).

type isaConf struct {
	file    string
	src     string
	rule    []string
	noMatch int // SLICING_NO_MATCH (HL7 Validation_VAL_Profile_NotSlice)
	min     int // SLICING_CARDINALITY_MIN (HL7 Validation_VAL_Profile_Minimum_SLICE y _SLICE_EXT)
}

var isaConformance = []isaConf{
	// Discriminador `profile` sobre el Identifier mismo (slicing cerrado, perfil vacío): el Identifier es el valor
	// que se comprueba, y la regla no cuenta en él (plan §12.1): solo la regla, sin NotSlice ni el slice mínimo.
	{file: "profile-discriminator-local", src: "probes-r2 profile-discriminator-local: solo la regla, sin NotSlice",
		rule: []string{"Patient.identifier[0]"}},
	{file: "profile-discriminator-absolute", src: "probes-r2 profile-discriminator-absolute: nada"},
	// Un Identifier debajo del valor que se comprueba sí cuenta (probes-v4, sin ejecución propia de gofhir: tabla de §12.1).
	{file: "identifier-discriminator-nested-local", src: "probes-v4 identifier-discriminator-nested-local: HL7 da la regla, NotSlice y Minimum_SLICE",
		rule: []string{"Patient.identifier[0].assigner.identifier"}, noMatch: 1, min: 1},
	{file: "extension-discriminator-local", src: "probes-v4 extension-discriminator-local: HL7 da la regla, NotSlice y Minimum_SLICE_EXT",
		rule: []string{"Patient.extension[0].valueIdentifier"}, noMatch: 1, min: 1},
	{file: "extension-discriminator-absolute", src: "probes-v4 extension-discriminator-absolute: nada"},
	{file: "reference-discriminator-local", src: "probes-v4 reference-discriminator-local: HL7 da la regla, NotSlice y Minimum_SLICE",
		rule: []string{"Patient.generalPractitioner[0].identifier"}, noMatch: 1, min: 1},
	{file: "reference-discriminator-absolute", src: "probes-v4 reference-discriminator-absolute: nada"},
	// La puerta, mut-type-013: una entry de un Bundle cortada en slices por el perfil de su recurso (cerrado, slice
	// requerido). Reconstrucción mínima del caso real (triage-dump.txt, mut-type-013), medida en HL7 7.0.8 en R4, R4B
	// y R5 (evidence/…/probes-gate/summary-hl7.txt): la regla en la entry, NotSlice en `Bundle.entry[0]` y
	// `Minimum_SLICE` en `Bundle`; el control absoluto no da nada.
	{file: "gate-entry-local", src: "mut-type-013 (triage-dump.txt), reconstrucción mínima: la regla, NotSlice y el slice requerido ausente",
		rule: []string{"Bundle.entry[0].resource.identifier[0]"}, noMatch: 1, min: 1},
	{file: "gate-entry-absolute", src: "control de la puerta: con el system absoluto la entry calza, nada"},
}

// Plan §12.1: HL7 aplica la regla a los Identifier que están debajo del valor comprobado, nunca al valor mismo.
// Gofhir debe dar lo mismo en R4, R4B y R5, con la política de conformidad de cada contexto.
func TestIdentifierSystemAbsoluteConformanceContexts(t *testing.T) {
	for _, version := range isaVersions {
		v := isaValidator(t, version)
		for _, c := range isaConformance {
			t.Run(version+"/"+c.file, func(t *testing.T) {
				res := isaRun(t, v, isaRead(t, c.file))
				want := slices.Clone(c.rule)
				if want == nil {
					want = []string{}
				}
				if got := isaRule(t, res); !slices.Equal(got, want) {
					t.Errorf("%s\nrule: got %q, want %q\n%s", c.src, got, want, bjDump(res))
				}
				if got := isaCount(res, issue.DiagSlicingNoMatch); got != c.noMatch {
					t.Errorf("%s\nSLICING_NO_MATCH: got %d, want %d\n%s", c.src, got, c.noMatch, bjDump(res))
				}
				if got := isaCount(res, issue.DiagSlicingCardinalityMin); got != c.min {
					t.Errorf("%s\nSLICING_CARDINALITY_MIN: got %d, want %d\n%s", c.src, got, c.min, bjDump(res))
				}
			})
		}
	}
}

// ---------------------------------------------------------------------------------------------------------------
// 4. Pérdida conocida (plan §11.2 y §12.2): alternativas de perfil de un tipo (reference-layers).

// Una extensión con valueReference define dos perfiles de Reference vacíos; el Identifier local es hijo de la Reference.
//
// DIVERGE DE HL7, a propósito (decisión del usuario, plan §10 y §11.2): HL7 da `Validation_VAL_Profile_NoMatch` y la
// regla tres veces (una por alternativa, con «(validating against …)», y una sin sufijo; probes-r2/summary-hl7.txt).
// Gofhir, con la política `profileOnly` de las alternativas de tipo, da que las dos calzan (PROFILE_MULTIPLE_MATCHES),
// ningún no-match y la regla una sola vez. Este test fija lo que gofhir da hoy; DEBE FALLAR cuando el incremento aparte
// («la conformidad de un tipo de dato frente a HL7») lo corrija, y entonces se reescribe con lo de HL7.
//
// Los diagnósticos ajenos (EXTENSION_INVALID_CONTEXT y CONSTRAINT_FAILED, que da el perfil de la sonda) se ignoran.
func TestIdentifierSystemAbsoluteKnownLossTypeProfileAlternatives(t *testing.T) {
	ignored := []string{string(issue.DiagExtensionInvalidContext), string(issue.DiagConstraintFailed)}
	for _, version := range isaVersions {
		v := isaValidator(t, version)
		t.Run(version, func(t *testing.T) {
			res := isaRun(t, v, isaRead(t, "reference-layers"))
			// La regla exactamente una vez, en el Identifier de la Reference (no tres, como HL7).
			if got := isaRule(t, res); !slices.Equal(got, []string{"Patient.extension[0].valueReference.identifier"}) {
				t.Errorf("rule: got %q, want exactly one at Patient.extension[0].valueReference.identifier\n%s", got, bjDump(res))
			}
			var multi, noMatch int
			for _, is := range res.Issues {
				switch is.MessageID {
				case string(issue.DiagProfileMultipleMatches):
					if len(is.Expression) == 1 && is.Expression[0] == "Patient.extension[0].valueReference" {
						multi++
					}
				case string(issue.DiagProfileNoMatch), string(issue.DiagHolderProfileNoMatch):
					noMatch++
				}
			}
			if multi != 1 {
				t.Errorf("PROFILE_MULTIPLE_MATCHES at Patient.extension[0].valueReference: %d, want 1\n%s", multi, bjDump(res))
			}
			if noMatch != 0 {
				t.Errorf("%d no-match issues, want 0 (HL7 gives Validation_VAL_Profile_NoMatch: known loss)\n%s", noMatch, bjDump(res))
			}
			// Nada más de error que lo que gofhir ya daba antes de la regla, salvo los diagnósticos ignorados.
			for _, is := range res.Issues {
				if (is.Severity == issue.SeverityError || is.Severity == issue.SeverityFatal) &&
					is.MessageID != isaRuleID && is.MessageID != string(issue.DiagProfileMultipleMatches) && !slices.Contains(ignored, is.MessageID) {
					t.Errorf("unexpected error %s at %v: %s", is.MessageID, is.Expression, is.Diagnostics)
				}
			}
		})
	}
}

// ---------------------------------------------------------------------------------------------------------------
// 5. Plan §13: el informe no depende del perfil pedido.

// Un Patient con un identifier local, validado con ValidateWithProfile contra un perfil de otro tipo (Identifier o
// HumanName), informa la regla una vez, igual que con su perfil de Patient o sin perfil (plan §13: la regla se informa
// siempre; el recorrido del informe arranca de la definición core del tipo real del recurso). Un perfil de otro
// tipo puede dar sus propios errores; aquí solo cuenta la regla.
func TestIdentifierSystemAbsoluteReportedWhateverProfileWasRequested(t *testing.T) {
	profiles := map[string]string{
		"none":       "",
		"patient":    "https://review.gofhir.test/StructureDefinition/patient-gate",
		"identifier": "https://review.gofhir.test/StructureDefinition/identifier-loose",
		"humanname":  "https://review.gofhir.test/StructureDefinition/human-name-loose",
	}
	for _, version := range isaVersions {
		v := isaValidator(t, version)
		for name, url := range profiles {
			t.Run(version+"/"+name, func(t *testing.T) {
				var opts []ValidateOption
				if url != "" {
					opts = append(opts, ValidateWithProfile(url))
				}
				res := isaRun(t, v, isaRead(t, "s-local-word"), opts...)
				if got := isaRule(t, res); !slices.Equal(got, []string{"Patient.identifier[0]"}) {
					t.Errorf("profile %q: rule paths %q, want exactly one at Patient.identifier[0]\n%s", name, got, bjDump(res))
				}
			})
		}
	}
}

// ---------------------------------------------------------------------------------------------------------------
// 6. Deduplicación (plan §9.2, §11.3): un informe por valor.

// probes-r1 pos-two-profiles: dos perfiles raíz de Patient en meta.profile; HL7 da un solo error (summary-hl7.txt).
// También con uno de ellos pedido además con ValidateWithProfile (tres rutas al mismo valor).
func TestIdentifierSystemAbsoluteReportedOncePerValue(t *testing.T) {
	const a = "http://example.org/StructureDefinition/review-patient-a"
	for _, version := range isaVersions {
		v := isaValidator(t, version)
		t.Run(version+"/two-profiles", func(t *testing.T) {
			res := isaRun(t, v, isaRead(t, "pos-two-profiles"))
			if got := isaRule(t, res); !slices.Equal(got, []string{"Patient.identifier[0]"}) {
				t.Errorf("rule: got %q, want once\n%s", got, bjDump(res))
			}
		})
		t.Run(version+"/two-profiles-and-explicit", func(t *testing.T) {
			res := isaRun(t, v, isaRead(t, "pos-two-profiles"), ValidateWithProfile(a))
			if got := isaRule(t, res); !slices.Equal(got, []string{"Patient.identifier[0]"}) {
				t.Errorf("rule: got %q, want once\n%s", got, bjDump(res))
			}
		})
	}
}

// ---------------------------------------------------------------------------------------------------------------
// Catálogo y families.json (plan §8.6, §2.2).

// El ID nuevo está en el catálogo (pkg/issue/diagnostics.go) con la severidad, el code y el texto de HL7.
func TestIdentifierSystemAbsoluteDiagnosticIsInTheCatalogue(t *testing.T) {
	tmpl, ok := issue.GetDiagnosticTemplate(issue.DiagnosticID(isaRuleID))
	if !ok {
		t.Fatalf("%s is not in the diagnostics catalog", isaRuleID)
	}
	if tmpl.Severity != issue.SeverityError || tmpl.Code != issue.CodeCodeInvalid {
		t.Errorf("severity %q, code %q; want error, code-invalid", tmpl.Severity, tmpl.Code)
	}
	if !strings.HasPrefix(tmpl.Template, isaText) {
		t.Errorf("template %q, want %q", tmpl.Template, isaText)
	}
}

// internal/tools/hl7diff/families.json empareja el ID de gofhir con el de HL7 (`Type_Specific_Checks_DT_Identifier_System`,
// exacto o por un prefijo `…*` de una familia) en una misma familia.
func TestIdentifierSystemAbsoluteIsInAFamilyWithHL7(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "internal", "tools", "hl7diff", "families.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Families []struct {
			Name   string   `json:"name"`
			Gofhir []string `json:"gofhir"`
			HL7    []string `json:"hl7"`
		} `json:"families"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	const hl7ID = "Type_Specific_Checks_DT_Identifier_System"
	for _, f := range doc.Families {
		if !slices.Contains(f.Gofhir, isaRuleID) {
			continue
		}
		for _, h := range f.HL7 {
			if h == hl7ID || (strings.HasSuffix(h, "*") && strings.HasPrefix(hl7ID, strings.TrimSuffix(h, "*"))) {
				return
			}
		}
		t.Fatalf("family %q has %s but not %s in hl7 %v", f.Name, isaRuleID, hl7ID, f.HL7)
	}
	t.Errorf("%s is in no family of families.json", isaRuleID)
}

// ---------------------------------------------------------------------------------------------------------------
// Cobertura de las sondas.

// Cada archivo de testdata/…/cases tiene una fila en alguna tabla (o se usa en otro test de este archivo).
func TestIdentifierSystemAbsoluteEveryCaseFileIsUsed(t *testing.T) {
	used := map[string]bool{"s-null": true, "s-array": true, "s-object": true, "reference-layers": true}
	for _, c := range isaPrefixProbes {
		used[c.file] = true
	}
	for _, c := range isaPositionProbes {
		used[c.file] = true
	}
	for _, c := range isaConformance {
		used[c.file] = true
	}
	used["pos-two-profiles"] = true
	used["s-local-word"] = true
	files, err := filepath.Glob(filepath.Join(isaDir, "cases", "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no case files: %v", err)
	}
	for _, f := range files {
		name := strings.TrimSuffix(filepath.Base(f), ".json")
		if !used[name] {
			t.Errorf("case file %s has no row in any table", name)
		}
	}
}
