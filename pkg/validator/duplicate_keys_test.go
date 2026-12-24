package validator

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
)

// Plan docs/plans/2026-11-30-duplicate-json-keys.md (v3), issue gofhir/validator#221.
//
// La especificación, json.html (R4 §2.6.2, R5 §2.1.6.4): «Property names SHALL be unique». HL7 7.0.4 informa cada nombre repetido una
// vez, en el objeto que lo contiene, y valida el primer valor. Los esperados salen de las salidas de HL7
// (testdata/duplicate_keys/expected.json, generado por docs/plans/evidence/2026-11-30-duplicate-json-keys/tests/summarize.py),
// no de este validador. Se comparan, como multiconjuntos, los errores de estos tipos: duplicate:<nombre>, binding,
// format, card-min:<n>, constraint:<clave>, contained-unresolved, unknown, null, shape e invalid-json. Los demás
// (other:…) quedan fuera.

const dkDir = "testdata/duplicate_keys"

// dkDuplicateID todavía no es una constante de issue (se agrega en la implementación).
const dkDuplicateID = "STRUCTURE_DUPLICATE_PROPERTY"

var (
	dkDuplicateText = regexp.MustCompile(`(?s)^The JSON property '(.*)' is a duplicate and will be ignored$`)
	dkFoundText     = regexp.MustCompile(`but found (\d+)`)
	dkUnknownText   = regexp.MustCompile(`(?s)^Unknown element '(.*)'$`)
	dkDiscardText   = regexp.MustCompile(`(?s)^'[^']+' is not read: only one variant of choice type '[^']+\[x\]' is allowed, and '[^']+' is the one read$`)
	dkIndex         = regexp.MustCompile(`\[\d+\]`)
)

// dkTypeInvalid son los diagnósticos de un primitivo mal escrito (formato).
var dkTypeInvalid = []issue.DiagnosticID{
	issue.DiagTypeInvalidBoolean, issue.DiagTypeInvalidInteger, issue.DiagTypeInvalidDecimal, issue.DiagTypeInvalidString,
	issue.DiagTypeInvalidDate, issue.DiagTypeInvalidDateTime, issue.DiagTypeInvalidTime, issue.DiagTypeInvalidInstant,
	issue.DiagTypeInvalidURI, issue.DiagTypeInvalidURL, issue.DiagTypeInvalidUUID, issue.DiagTypeInvalidOID,
	issue.DiagTypeInvalidID, issue.DiagTypeInvalidCode, issue.DiagTypeInvalidBase64, issue.DiagTypeInvalidPositiveInt,
	issue.DiagTypeInvalidUnsignedInt, issue.DiagTypeInvalidFormat,
}

// dkCompared dice si un tipo de error se compara.
func dkCompared(kind string) bool {
	switch kind {
	case "binding", "format", "contained-unresolved", "unknown", "null", "shape", "invalid-json":
		return true
	}
	return strings.HasPrefix(kind, "duplicate:") || strings.HasPrefix(kind, "card-min:") || strings.HasPrefix(kind, "constraint:")
}

// dkIssue es un error de gofhir en los términos de expected.json.
func dkIssue(is issue.Issue) irIssue {
	expr := ""
	if len(is.Expression) > 0 {
		expr = is.Expression[0]
	}
	id := issue.DiagnosticID(is.MessageID)
	switch {
	case is.MessageID == dkDuplicateID:
		if m := dkDuplicateText.FindStringSubmatch(is.Diagnostics); m != nil {
			return irIssue{"duplicate:" + m[1], expr}
		}
	case strings.HasPrefix(is.Diagnostics, "Invalid JSON"):
		return irIssue{"invalid-json", expr}
	case id == issue.DiagStructureChoiceMutualExclusion && dkDiscardText.MatchString(is.Diagnostics):
		// El descarte de una variante es el «Unrecognized property» de HL7, en el objeto que la tiene.
		return irIssue{"unknown", expr}
	case id == issue.DiagStructureUnknownElement:
		// HL7 da el objeto que contiene la propiedad; gofhir, la propiedad.
		if m := dkUnknownText.FindStringSubmatch(is.Diagnostics); m != nil {
			return irIssue{"unknown", strings.TrimSuffix(expr, "."+m[1])}
		}
	case id == issue.DiagStructureValueExpected && strings.HasSuffix(is.Diagnostics, "not null"):
		return irIssue{"null", expr}
	case id == issue.DiagStructureArrayExpected || id == issue.DiagStructureObjectExpected:
		return irIssue{"shape", expr}
	case strings.HasPrefix(is.MessageID, "BINDING_"):
		return irIssue{"binding", expr}
	case slices.Contains(dkTypeInvalid, id):
		return irIssue{"format", expr}
	case id == issue.DiagCardinalityMin:
		if m := dkFoundText.FindStringSubmatch(is.Diagnostics); m != nil {
			return irIssue{"card-min:" + m[1], dkIndex.ReplaceAllString(expr, "")}
		}
	case id == issue.DiagReferenceContainedNotFound:
		return irIssue{"contained-unresolved", strings.TrimSuffix(expr, ".reference")}
	}
	return irIssue{irKind(is), expr}
}

func dkErrors(res *issue.Result) []irIssue {
	var out []irIssue
	for _, is := range res.Issues {
		if is.Severity == issue.SeverityError || is.Severity == issue.SeverityFatal {
			out = append(out, dkIssue(is))
		}
	}
	return out
}

func dkComparedOnly(in []irIssue) []irIssue {
	var out []irIssue
	for _, is := range in {
		if dkCompared(is.Kind) {
			out = append(out, is)
		}
	}
	return out
}

// dkDeliberate son las diferencias declaradas con HL7 (plan §6): se aplican al esperado de HL7.
func dkDeliberate(name string, want []irIssue) []irIssue {
	drop := func(kindPrefix string) []irIssue {
		var out []irIssue
		for _, w := range want {
			if !strings.HasPrefix(w.Kind, kindPrefix) {
				out = append(out, w)
			}
		}
		return out
	}
	switch name {
	case "rt-dup-same", "rt-dup-diff":
		// Plan §6: gofhir informa el resourceType repetido, en el objeto, y valida el PRIMER valor. HL7 no lo
		// informa y valida el último, así que sus errores de cardinalidad de Observation no aplican.
		return append(drop("card-min:"), irIssue{"duplicate:resourceType", "Patient"})
	case "rt-dup-in-entry":
		// Plan §6: igual, dentro de un entry.
		return append(drop("card-min:"), irIssue{"duplicate:resourceType", "Bundle.entry[0].resource"})
	case "unknown-dup":
		// Plan §6: gofhir informa el duplicado además de «Unknown element»; HL7 da solo «Unrecognized».
		return append(want, irIssue{"duplicate:foo", "Patient"})
	case "dotted-unknown-dup":
		// Plan §6: igual; la expresión del duplicado es el contenedor, aunque el nombre tenga un punto.
		return append(want, irIssue{"duplicate:a.b", "Patient"})
	case "given-array-dup":
		// Plan §6: con _given[1], gofhir da el índice (Patient.name[0].given[1]); HL7 lo pierde.
		out := slices.Clone(want)
		for i := range out {
			if out[i].Kind == "duplicate:id" && out[i].Expression == "Patient.name[0].given" {
				out[i].Expression = "Patient.name[0].given[1]"
			}
		}
		return out
	}
	return want
}

// dkKnown son divergencias previas con HL7, que no tienen que ver con las claves repetidas ni con #221: se quitan
// del esperado, una por entrada (como irKnown).
//
// Ya no hay ninguna: «choice-two-types» era una (HL7 da «Unrecognized property» por una variante y gofhir una exclusión mutua
// agregada). Con docs/plans/2026-12-20-choice-variant-selection.md (v4) gofhir descarta una clave por variante, igual que HL7:
// HL7 7.0.8 conserva valueCode (primera de la base) y descarta valueString (choice-r2/extension-order-out.json, Patient.extension[0]).
var dkKnown = map[string][]struct{ item, reason string }{}

func dkLoadExpected(t *testing.T) map[string]map[string][]irIssue {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dkDir, "expected.json"))
	if err != nil {
		t.Fatal(err)
	}
	var expected map[string]map[string][]irIssue
	if err := json.Unmarshal(raw, &expected); err != nil {
		t.Fatal(err)
	}
	return expected
}

func TestDuplicateKeysMatchHL7(t *testing.T) {
	expected := dkLoadExpected(t)
	files, err := filepath.Glob(filepath.Join(dkDir, "cases", "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no cases in %s: %v", dkDir, err)
	}
	// Cada caso tiene su esperado, y cada esperado su caso, en R4, R4B y R5 (45 = 29 + 16).
	if len(files) != 45 || len(expected) != 45 {
		t.Fatalf("%d cases, %d expected entries, want 45 and 45", len(files), len(expected))
	}
	for _, version := range crVersions {
		v := crValidator(t, version)
		for _, f := range files {
			name := strings.TrimSuffix(filepath.Base(f), ".json")
			want, ok := expected[name][version]
			if !ok {
				t.Fatalf("%s: no expected value for %s", name, version)
			}
			t.Run(version+"/"+name, func(t *testing.T) {
				body, err := os.ReadFile(f)
				if err != nil {
					t.Fatal(err)
				}
				res, err := v.Validate(context.Background(), body)
				if err != nil {
					t.Fatal(err)
				}
				if name == "kept-huge-number" {
					// Plan §6 (ronda 2, hallazgo 2): con 1e999 en el valor que se conserva, gofhir da solo
					// «Invalid JSON», como hoy con cualquier 1e999; HL7 da el duplicado y errores de tipo.
					got := dkErrors(res)
					if len(got) != 1 || got[0].Kind != "invalid-json" {
						t.Errorf("want exactly one invalid-json issue, got %v", got)
					}
					return
				}
				w := dkComparedOnly(dkDeliberate(name, slices.Clone(want)))
				keys := irKeys(w)
				for _, k := range dkKnown[name] {
					i := slices.Index(keys, k.item)
					if i < 0 {
						t.Fatalf("known divergence %q is not in HL7's output any more: drop it from dkKnown", k.item)
					}
					keys = slices.Delete(keys, i, i+1)
				}
				// Multiconjuntos: un error informado dos veces se ve.
				if g := irKeys(dkComparedOnly(dkErrors(res))); !slices.Equal(g, keys) {
					t.Errorf("errors differ from HL7 7.0.4\n got: %q\nwant: %q", g, keys)
				}
			})
		}
	}
}

// Los issues de duplicado van antes que los de forma, en el orden en que aparecen en la fuente (plan §2.3). Se
// compara la lista, no el multiconjunto.
func TestDuplicateKeysOrder(t *testing.T) {
	body := []byte(`{"resourceType":"Patient","id":"1","id":"2","name":[5,{"family":"A","family":"B"}],"gender":"male","gender":"female"}`)
	want := []string{
		"duplicate:id @ Patient",
		"duplicate:family @ Patient.name[1]",
		"duplicate:gender @ Patient",
		"shape @ Patient.name[0]",
	}
	for _, version := range crVersions {
		res, err := crValidator(t, version).Validate(context.Background(), body)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, is := range dkComparedOnly(dkErrors(res)) {
			got = append(got, is.Kind+" @ "+is.Expression)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: order\n got: %q\nwant: %q", version, got, want)
		}
	}
}

// dkProfile es un perfil de Observation con un invariante en path (R4).
func dkProfile(url, path, key, expression string) []byte {
	return []byte(`{"resourceType":"StructureDefinition","url":"` + url + `","name":"P","status":"active",` +
		`"fhirVersion":"4.0.1","kind":"resource","abstract":false,"type":"Observation",` +
		`"baseDefinition":"http://hl7.org/fhir/StructureDefinition/Observation","derivation":"constraint",` +
		`"differential":{"element":[{"id":"Observation","path":"Observation"},` +
		`{"id":"` + path + `","path":"` + path + `","constraint":[{"key":"` + key + `",` +
		`"severity":"error","human":"` + key + `","expression":"` + strings.ReplaceAll(expression, `"`, `\"`) + `"}]}]}}`)
}

// Los lectores de bytes ven el primer valor (plan §4, §2.2, M12): exactjson, FHIRPath y el scope de una
// invariante, y la ubicación.
func TestDuplicateKeysByteConsumers(t *testing.T) {
	const (
		urlDecimal = "https://example.org/fhir/StructureDefinition/dk-decimal"
		urlString  = "https://example.org/fhir/StructureDefinition/dk-string"
		urlStatus  = "https://example.org/fhir/StructureDefinition/dk-status"
	)
	v, err := New(WithVersion("4.0.1"), WithConformanceResources([][]byte{
		dkProfile(urlDecimal, "Observation.value[x]", "dk-150", "$this.ofType(Quantity).value.toString() = '1.50'"),
		dkProfile(urlString, "Observation.value[x]", "dk-a", "$this.ofType(string) = 'a'"),
		dkProfile(urlStatus, "Observation.status", "dk-final", "$this = 'final'"),
	}))
	if err != nil {
		t.Fatal(err)
	}
	obs := func(profile, tail string) []byte {
		return []byte(`{"resourceType":"Observation","meta":{"profile":["` + profile + `"]},"status":"final","code":{"text":"x"},` + tail + `}`)
	}
	dupKinds := func(res *issue.Result) []string {
		var out []string
		for _, is := range dkErrors(res) {
			if strings.HasPrefix(is.Kind, "duplicate:") {
				out = append(out, is.Kind+" @ "+is.Expression)
			}
		}
		return out
	}
	for _, tt := range []struct {
		name  string
		body  []byte
		key   string
		fails bool
		dups  []string
	}{
		// exactjson: el decimal escrito en la primera aparición es el que se compara (json.html#primitive).
		{"decimal 1.50 first", obs(urlDecimal, `"valueQuantity":{"value":1.50,"value":1.5}`), "dk-150", false, []string{"duplicate:value @ Observation.valueQuantity"}},
		{"decimal 1.5 first", obs(urlDecimal, `"valueQuantity":{"value":1.5,"value":1.50}`), "dk-150", true, []string{"duplicate:value @ Observation.valueQuantity"}},
		{"decimal 1.50 first of three spellings", obs(urlDecimal, `"valueQuantity":{"value":1.50,"value":1.5,"value":1.500}`), "dk-150", false, []string{"duplicate:value @ Observation.valueQuantity"}},
		{"decimal 1.50 in a Bundle entry",
			[]byte(`{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"urn:uuid:9d0a6c5e-3a2b-4c5d-8e7f-001122334455","resource":` +
				string(obs(urlDecimal, `"valueQuantity":{"value":1.5,"value":1.50}`)) + `}]}`), "dk-150", true,
			[]string{"duplicate:value @ Bundle.entry[0].resource.valueQuantity"}},
		// FHIRPath: la invariante lee el primer valor.
		{"FHIRPath over the first of two strings", obs(urlString, `"valueString":"a","valueString":"b"`), "dk-a", false, []string{"duplicate:valueString @ Observation"}},
		{"FHIRPath over the second string it must not see", obs(urlString, `"valueString":"b","valueString":"a"`), "dk-a", true, []string{"duplicate:valueString @ Observation"}},
		{"FHIRPath over a repeated root primitive", []byte(`{"resourceType":"Observation","meta":{"profile":["` + urlStatus + `"]},"status":"final","status":"amended","code":{"text":"x"},"valueString":"a"}`), "dk-final", false, []string{"duplicate:status @ Observation"}},
		{"FHIRPath over a repeated root primitive, first is the bad one", []byte(`{"resourceType":"Observation","meta":{"profile":["` + urlStatus + `"]},"status":"amended","status":"final","code":{"text":"x"},"valueString":"a"}`), "dk-final", true, []string{"duplicate:status @ Observation"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			res, err := v.Validate(checkedCtx(t), tt.body)
			if err != nil {
				t.Fatal(err)
			}
			if got := failed(res, tt.key); got != tt.fails {
				t.Errorf("%s failed: %v, want %v", tt.key, got, tt.fails)
			}
			if got := dupKinds(res); !slices.Equal(got, tt.dups) {
				t.Errorf("duplicates\n got: %q\nwant: %q", got, tt.dups)
			}
		})
	}
}

// La línea y la columna salen de la entrada sin los miembros repetidos, del mismo largo (plan §2.2, M11, M12): un
// issue sobre el valor que se conserva se ubica en su primera aparición, y es el mismo que da la entrada escrita sin
// el duplicado; el del duplicado se ubica en el objeto que lo contiene.
func TestDuplicateKeysLocations(t *testing.T) {
	lines := []string{
		`{"resourceType":"Patient",`,                 // 1
		` "gender":"xx",`,                            // 2
		` "name":[{"use":"bogus","family":"A",`,      // 3
		`   "family":"B"}],`,                         // 4
		` "birthDate":"not-a-date",`,                 // 5: después de un miembro borrado que ocupa dos líneas
		` "name":[{"use":"official","family":"C"}],`, // 6
		` "gender":"male"}`,                          // 7
	}
	body := strings.Join(lines, "\n")
	// La misma entrada con los miembros repetidos en blanco, a mano (salvo los saltos de línea).
	clean := body
	for _, span := range []string{
		",\n   \"family\":\"B\"",
		",\n \"name\":[{\"use\":\"official\",\"family\":\"C\"}]",
		",\n \"gender\":\"male\"",
	} {
		i := strings.Index(clean, span)
		if i < 0 || strings.Count(clean, span) != 1 {
			t.Fatalf("span %q is not once in the input", span)
		}
		clean = clean[:i] + strings.Map(func(r rune) rune {
			if r == '\n' {
				return r
			}
			return ' '
		}, span) + clean[i+len(span):]
	}
	if len(clean) != len(body) {
		t.Fatal("the hand-cleaned input must have the same length")
	}
	for _, version := range crVersions {
		v := crValidator(t, version)
		res, err := v.Validate(context.Background(), []byte(body))
		if err != nil {
			t.Fatal(err)
		}
		type where struct{ line, col int }
		at := map[string]where{}
		for _, is := range res.Issues {
			if is.Severity != issue.SeverityError || is.Location == nil {
				continue
			}
			k := dkIssue(is)
			at[k.Kind+" @ "+k.Expression] = where{is.Location.Line, is.Location.Column}
		}
		// Los duplicados: en la llave «{» del objeto que los contiene (plan §2.1, ubicación por offset), calculada
		// sobre el texto de entrada: la raíz en 1:1 y name[0] en la llave que sigue a «[» de la línea 3.
		nameObj := strings.Index(lines[2], "[{") + 2 // columna, desde 1, de la «{» de name[0]
		for key, want := range map[string]where{
			"duplicate:family @ Patient.name[0]": {3, nameObj},
			"duplicate:name @ Patient":           {1, 1},
			"duplicate:gender @ Patient":         {1, 1},
		} {
			w, ok := at[key]
			if !ok {
				t.Errorf("%s: no located issue %q (have %v)", version, key, at)
				continue
			}
			if w != want {
				t.Errorf("%s: %s located at %d:%d, want %d:%d", version, key, w.line, w.col, want.line, want.col)
			}
		}
		// Los valores que se conservan: la primera aparición. El binding de gender está en la línea 2; el de
		// name[0].use, en la 3 (la segunda aparición de name, en la 6, no vale). birthDate, en la 5: el borrado
		// de las líneas 3 y 4 conserva el salto de línea (plan §2.2, M11).
		for key, line := range map[string]int{
			"binding @ Patient.gender":      2,
			"binding @ Patient.name[0].use": 3,
			"format @ Patient.birthDate":    5,
		} {
			if w, ok := at[key]; !ok || w.line != line {
				t.Errorf("%s: %s located at %+v (found %v), want line %d", version, key, w, ok, line)
			}
		}
		// Y lo mismo que da la entrada escrita sin los miembros repetidos.
		res2, err := v.Validate(context.Background(), []byte(clean))
		if err != nil {
			t.Fatal(err)
		}
		for _, is := range res2.Issues {
			if is.Severity != issue.SeverityError || is.Location == nil {
				continue
			}
			k := dkIssue(is)
			if strings.HasPrefix(k.Kind, "duplicate:") {
				t.Errorf("%s: the hand-cleaned input still reports %v", version, k)
				continue
			}
			key := k.Kind + " @ " + k.Expression
			if w, ok := at[key]; !ok || w != (where{is.Location.Line, is.Location.Column}) {
				t.Errorf("%s: %s is at %+v with the duplicates and %d:%d without", version, key, w, is.Location.Line, is.Location.Column)
			}
		}
	}
}

// Un nombre que no es un identificador simple va delimitado, tal como se escribió (plan §2.1), aunque se haya
// quitado un ítem en otra parte del recurso: la ruta del duplicado no se vuelve a leer como FHIRPath simple, que
// cambiaría [01] por [1] (code review, ronda 1, hallazgo 2).
func TestDuplicateKeysDelimitedNameAfterRemovedItem(t *testing.T) {
	in := `{"resourceType":"Patient","name":[5,{"family":"A"}],"a.b[01].c":{"x":1,"x":2}}`
	want := "Patient.`a.b[01].c`"
	for _, version := range crVersions {
		res, err := crValidator(t, version).Validate(context.Background(), []byte(in))
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, is := range res.Issues {
			if is.MessageID == string(issue.DiagStructureDuplicateProperty) {
				got = append(got, is.Expression...)
			}
		}
		if len(got) != 1 || got[0] != want {
			t.Errorf("%s: duplicate expressions %q, want [%q]", version, got, want)
		}
	}
}
