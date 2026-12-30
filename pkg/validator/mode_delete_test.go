package validator

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
)

// DELETE con un id inválido (#255; plan 2026-12-29). En modo delete solo se miran el tipo y el id del recurso, que
// hacen de la URL «DELETE [base]/[type]/[id]» (http.html#delete); el resto se ignora («The server ignores the
// content», $validate). Los esperados salen de la especificación (datatypes.html#id, `[A-Za-z0-9\-\.]{1,64}`;
// json.html, «properties never have null values») y de lo que HL7 7.0.10 informa del id de un recurso.

const (
	mdDuplicate = "error invalid STRUCTURE_DUPLICATE_PROPERTY @Basic 1:1"
	mdRequired  = "error required MODE_DELETE_REQUIRES_ID @Basic.id"
	mdShape     = "error structure STRUCTURE_VALUE_EXPECTED @Basic.id"
	mdKind      = "error value TYPE_WRONG_JSON_TYPE @Basic.id"
	mdFormat    = "error value TYPE_INVALID_FORMAT @Basic.id"
	mdSurrogate = "error invalid STRUCTURE_LONE_SURROGATE @Basic.id"
	mdUnknown   = "error structure  @ -: Unknown resourceType 'NoSuchType'"

	mdProfile = "http://example.org/StructureDefinition/md-fixed-id"
	mdIG      = "md.profiles#1.0.0"
	mdBOM     = "\xef\xbb\xbf"
)

// mdBad son ids inválidos, con lo que se informa de cada uno.
var mdBad = []struct {
	name, id string
	want     []string
}{
	{"null", `null`, []string{mdShape}},
	{"object", `{}`, []string{mdShape}},
	{"object with value", `{"value":"a"}`, []string{mdShape}},
	{"array", `["a"]`, []string{mdShape}},
	{"empty array", `[]`, []string{mdShape}},
	{"true", `true`, []string{mdKind}},
	{"false", `false`, []string{mdKind}},
	{"number", `1`, []string{mdKind}},
	// El texto del número es el de la fuente: `+` no es del alfabeto de un id, y el segundo tiene 66 caracteres.
	{"number with exponent", `1e+2`, []string{mdKind, mdFormat}},
	{"number of 66 characters", `1.` + strings.Repeat("0", 64), []string{mdKind, mdFormat}},
	{"empty", `""`, []string{mdFormat}},
	{"space", `" "`, []string{mdFormat}},
	{"trailing space", `"a "`, []string{mdFormat}},
	{"trailing newline", `"a\n"`, []string{mdFormat}},
	{"underscore", `"a_b"`, []string{mdFormat}},
	{"slash", `"a/b"`, []string{mdFormat}},
	{"non-ASCII letter", `"ñ"`, []string{mdFormat}},
	{"65 characters", `"` + strings.Repeat("a", 65) + `"`, []string{mdFormat}},
}

var (
	mdMu         sync.Mutex
	mdValidators = map[string]*Validator{}
)

// mdValidator tiene un perfil de Patient que fija el id en `x`.
func mdValidator(t *testing.T, version string) *Validator {
	t.Helper()
	mdMu.Lock()
	defer mdMu.Unlock()
	if v := mdValidators[version]; v != nil {
		return v
	}
	v := mdNew(t, version)
	mdValidators[version] = v
	return v
}

func mdNew(t *testing.T, version string, opts ...Option) *Validator {
	t.Helper()
	fixed := reqDiff(version, mdProfile, "1", "Patient", cdCore+"Patient",
		reqElement("Patient.id", map[string]any{"fixedId": "x"}))
	v, err := New(slices.Concat([]Option{WithVersion(version),
		WithConformancePackage("md.profiles", "1.0.0", reqJSON(t, fixed))}, opts)...)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// mdResource pone el id en la segunda línea: su dos puntos, que es donde se ubica un valor, quedan en la columna 6.
func mdResource(typ, id string) string {
	return `{"resourceType":"` + typ + `",` + "\n" + ` "id":` + id + `}`
}

func mdValidate(t *testing.T, v *Validator, resource string, mode ValidateMode, opts ...ValidateOption) *issue.Result {
	t.Helper()
	result, err := v.Validate(context.Background(), []byte(resource), append([]ValidateOption{ValidateWithMode(mode)}, opts...)...)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

// mdShort describe cada issue, en su orden; uno sin id de diagnóstico, con su texto.
func mdShort(issues []issue.Issue) []string {
	out := make([]string, 0, len(issues))
	for i := range issues {
		is := &issues[i]
		at := "-"
		if is.Location != nil {
			at = fmt.Sprintf("%d:%d", is.Location.Line, is.Location.Column)
		}
		s := fmt.Sprintf("%s %s %s @%s %s", is.Severity, is.Code, is.MessageID, strings.Join(is.Expression, ","), at)
		if is.MessageID == "" {
			s += ": " + is.Diagnostics
		}
		out = append(out, s)
	}
	return out
}

func mdCompare(t *testing.T, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("got\n  %s\nwant\n  %s", strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
}

// mdAt agrega at a cada issue.
func mdAt(at string, issues ...string) []string {
	out := make([]string, len(issues))
	for i, s := range issues {
		out[i] = s + " " + at
	}
	return out
}

func TestDeleteID(t *testing.T) {
	type row struct {
		name, resource string
		want           []string
	}
	basic := func(members string) string { return `{"resourceType":"Basic",` + "\n " + members + `}` }
	rows := []row{
		{"absent", `{"resourceType":"Basic"}`, mdAt("-", mdRequired)},
		{"only _id", basic(`"_id":{"extension":[{"url":"http://example.org/x","valueString":"a"}]}`), mdAt("2:7", mdRequired)},
		{"only ID", basic(`"ID":"a"`), mdAt("-", mdRequired)},
		{"valid", mdResource("Basic", `"a-1.B"`), nil},
		{"one character", mdResource("Basic", `"a"`), nil},
		{"64 characters", mdResource("Basic", `"`+strings.Repeat("a", 64)+`"`), nil},
		// El nombre de un miembro es exacto, también si la fuente lo escribe con un escape (RFC 8259 §8.3).
		{"ID before id", basic(`"ID":null,"id":"a"`), nil},
		{"id before ID", basic(`"id":"a","ID":null`), nil},
		{"ID before a bad id", basic(`"ID":"a","id":"a_"`), mdAt("2:15", mdFormat)},
		{"number before ID", basic(`"id":1e+2,"ID":3`), mdAt("2:6", mdKind, mdFormat)},
		{"escaped name", basic(`"i\u0064":"a_b"`), mdAt("2:11", mdFormat)},
		{"escaped name, valid", basic(`"i\u0064":"a"`), nil},
		// De un nombre repetido vale el primer valor.
		{"repeated, first bad", basic(`"id":null,"id":"a"`), slices.Concat([]string{mdDuplicate}, mdAt("2:6", mdShape))},
		{"repeated, second bad", basic(`"id":"a","id":null`), []string{mdDuplicate}},
		{"lone surrogate", basic(`"id":"\ud800"`), []string{mdSurrogate + " 2:7", mdFormat + " 2:6"}},
		{"BOM, duplicate, encoding and shape", mdBOM + basic(`"id":null,`+"\n  "+`"id":"\ud800"`),
			[]string{mdDuplicate, mdSurrogate + " 3:8", mdShape + " 2:6"}},
		{"unknown type", mdResource("NoSuchType", `"a"`), []string{mdUnknown}},
		// Sin la definición del tipo no hay regla para el id.
		{"unknown type, bad id", mdResource("NoSuchType", `null`), []string{mdUnknown}},
		{"unknown type, no id", `{"resourceType":"NoSuchType"}`,
			[]string{"error required MODE_DELETE_REQUIRES_ID @NoSuchType.id -", mdUnknown}},
	}
	bad := make([]row, len(mdBad))
	for i, c := range mdBad {
		bad[i] = row{c.name, mdResource("Basic", c.id), mdAt("2:6", c.want...)}
	}
	for _, version := range reqVersions {
		v := mdValidator(t, version)
		for _, c := range slices.Concat(rows, bad) {
			t.Run(version+"/"+c.name, func(t *testing.T) {
				mdCompare(t, mdShort(mdValidate(t, v, c.resource, ValidateModeDelete).Issues), c.want)
			})
		}
	}
}

// Lo que delete dice del id es lo que dice update en la misma ruta: texto, orden y ubicación.
func TestDeleteIDAsUpdate(t *testing.T) {
	about := func(issues []issue.Issue, path string) []string {
		var out []string
		for i := range issues {
			if slices.Equal(issues[i].Expression, []string{path}) {
				out = append(out, mdShort(issues[i : i+1])[0]+": "+issues[i].Diagnostics)
			}
		}
		return out
	}
	for _, version := range reqVersions {
		v := mdValidator(t, version)
		// Bundle y Parameters no derivan de DomainResource.
		for _, typ := range []string{"Basic", "Patient", "Bundle", "Parameters"} {
			t.Run(version+"/"+typ, func(t *testing.T) {
				for _, c := range mdBad {
					resource := mdResource(typ, c.id)
					deleted := mdValidate(t, v, resource, ValidateModeDelete).Issues
					got, want := about(deleted, typ+".id"), about(mdValidate(t, v, resource, ValidateModeUpdate).Issues, typ+".id")
					if len(want) != len(c.want) || len(got) != len(deleted) {
						t.Errorf("%s: %d issues in update, %d of %d in delete, want %d", c.name, len(want), len(got), len(deleted), len(c.want))
					}
					mdCompare(t, got, want)
				}
			})
		}
	}
}

// La regla sale de la definición del tipo, no del código: un tipo cuyo id es un boolean acepta true y no un texto.
func TestDeleteIDRuleOfTheDefinition(t *testing.T) {
	for _, version := range reqVersions {
		t.Run(version, func(t *testing.T) {
			raw, err := json.Marshal(cdCoreDefinition(version, "Basic"))
			if err != nil {
				t.Fatal(err)
			}
			var def map[string]any
			if err := json.Unmarshal(bytes.ReplaceAll(raw, []byte("Basic"), []byte("MdWidget")), &def); err != nil {
				t.Fatal(err)
			}
			for _, e := range cdElements(def) {
				if m := e.(map[string]any); m["path"] == "MdWidget.id" {
					m["type"] = []any{map[string]any{"code": "boolean"}}
				}
			}
			v := mdNew(t, version, WithConformanceResources(reqJSON(t, def)))
			if got := mdShort(mdValidate(t, v, mdResource("MdWidget", `true`), ValidateModeDelete).Issues); len(got) != 0 {
				t.Errorf("true is a boolean, got %v", got)
			}
			// El tipo JSON equivocado se informa una sola vez; el texto tampoco tiene el formato de un boolean (true|false).
			mdCompare(t, mdShort(mdValidate(t, v, mdResource("MdWidget", `"a"`), ValidateModeDelete).Issues),
				[]string{"error value TYPE_WRONG_JSON_TYPE @MdWidget.id 2:6", "error value TYPE_INVALID_FORMAT @MdWidget.id 2:6"})
		})
	}
}

// El contenido no agrega ni quita issues, con un id válido o inválido.
func TestDeleteIgnoresContent(t *testing.T) {
	content := []string{
		`"nothing":1`,
		`"name":"not an array"`,
		`"active":null`,
		`"contained":[{"resourceType":"Patient","id":"a_b"}]`,
		`"contained":[{"resourceType":"NoSuchType","id":null}]`,
		`"_id":{}`,
		`"_id":null`,
		`"_id":{"extension":[{"url":"http://example.org/x","valueString":"a"}]}`,
		`"meta":{"profile":["` + mdProfile + `"]}`,
		`"meta":{"profile":["` + cdCore + `Observation","http://example.org/missing"]}`,
		`"meta":1`,
		`"extension":[{}]`,
	}
	for _, version := range reqVersions {
		t.Run(version, func(t *testing.T) {
			v := mdValidator(t, version)
			for _, id := range []string{`"abcd"`, `"a_b"`, `null`, `1e+2`} {
				resource := mdResource("Patient", id)
				want := mdShort(mdValidate(t, v, resource, ValidateModeDelete).Issues)
				if (id == `"abcd"`) != (len(want) == 0) {
					t.Fatalf("%s alone: %v", id, want)
				}
				for _, more := range content {
					after := strings.TrimSuffix(resource, "}") + ",\n " + more + "}"
					mdCompare(t, mdShort(mdValidate(t, v, after, ValidateModeDelete).Issues), want)
					// Antes del id cambia solo la ubicación: una línea más.
					before := strings.Replace(resource, "\n", "\n "+more+",\n", 1)
					moved := make([]string, len(want))
					for i, s := range want {
						moved[i] = strings.Replace(s, " 2:6", " 3:6", 1)
					}
					mdCompare(t, mdShort(mdValidate(t, v, before, ValidateModeDelete).Issues), moved)
				}
				first := fmt.Sprintf("{\n \"id\":%s,\"resourceType\":\"Patient\"}", id)
				mdCompare(t, mdShort(mdValidate(t, v, first, ValidateModeDelete).Issues), want)
			}
		})
	}
}

// Un perfil no se aplica en delete; pedir uno que no se puede usar es un error en todos los modos.
func TestDeleteIDAndProfiles(t *testing.T) {
	for _, version := range reqVersions {
		t.Run(version, func(t *testing.T) {
			v := mdValidator(t, version)
			for _, opt := range []ValidateOption{ValidateWithProfile(mdProfile), ValidateWithIG(mdIG)} {
				resource := mdResource("Patient", `"abcd"`)
				if !mdValidate(t, v, resource, ValidateModeUpdate, opt).HasErrors() {
					t.Fatal("the profile does not refuse the id in update")
				}
				for id, want := range map[string][]string{
					`"abcd"`: nil,
					`"a_b"`:  {"error value TYPE_INVALID_FORMAT @Patient.id 2:6"},
					`null`:   {"error structure STRUCTURE_VALUE_EXPECTED @Patient.id 2:6"},
				} {
					mdCompare(t, mdShort(mdValidate(t, v, mdResource("Patient", id), ValidateModeDelete, opt).Issues), want)
				}
			}
			for _, opt := range []ValidateOption{ValidateWithProfile(reqMissing), ValidateWithIG("md.missing#1.0.0")} {
				result, err := v.Validate(context.Background(), []byte(mdResource("Patient", `null`)), ValidateWithMode(ValidateModeDelete), opt)
				assertRefused(t, result, err)
			}
		})
	}
}

func TestDeleteStats(t *testing.T) {
	for _, version := range reqVersions {
		v := mdValidator(t, version)
		for name, resource := range map[string]string{
			"valid":        mdBOM + mdResource("Patient", `"a"`),
			"bad":          mdBOM + mdResource("Patient", `null`),
			"unknown type": mdBOM + mdResource("NoSuchType", `"a"`),
		} {
			t.Run(version+"/"+name, func(t *testing.T) {
				s := mdValidate(t, v, resource, ValidateModeDelete).Stats
				typ := "Patient"
				if name == "unknown type" {
					typ = "NoSuchType"
				}
				if s.ResourceSize != len(resource) || s.ResourceType != typ || s.PhasesRun != 0 || s.ProfileURL != "" || s.IsCustomProfile || s.Duration <= 0 {
					t.Errorf("stats %+v", *s)
				}
			})
		}
	}
}

// En modo estricto delete dice lo mismo: no tiene warnings que subir.
func TestDeleteIDStrict(t *testing.T) {
	v, strict := mdValidator(t, "4.0.1"), mdNew(t, "4.0.1", WithStrictMode(true))
	for _, id := range []string{`"a"`, `null`, `1e+2`, `""`} {
		resource := mdResource("Basic", id)
		mdCompare(t, mdShort(mdValidate(t, strict, resource, ValidateModeDelete).Issues), mdShort(mdValidate(t, v, resource, ValidateModeDelete).Issues))
	}
}

// Las llamadas en paralelo no comparten estado, y los bytes recibidos no cambian.
func TestDeleteIDConcurrent(t *testing.T) {
	v := mdValidator(t, "4.0.1")
	var wg sync.WaitGroup
	for _, c := range mdBad {
		// Sin un nombre repetido, el recurso se lee en los bytes recibidos y no en una copia.
		plain := mdResource("Basic", c.id)
		repeated := strings.TrimSuffix(plain, "}") + `,"id":"b"}`
		want := mdAt("2:6", c.want...)
		for text, want := range map[string][]string{plain: want, repeated: slices.Concat([]string{mdDuplicate}, want)} {
			wg.Add(2)
			for range 2 {
				go func() {
					defer wg.Done()
					resource := []byte(text)
					result, err := v.Validate(context.Background(), resource, ValidateWithMode(ValidateModeDelete))
					if err != nil {
						t.Error(err)
						return
					}
					mdCompare(t, mdShort(result.Issues), want)
					if string(resource) != text {
						t.Errorf("%s: the resource received was changed", c.name)
					}
				}()
			}
		}
	}
	wg.Wait()
}
