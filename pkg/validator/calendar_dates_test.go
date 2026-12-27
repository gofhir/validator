package validator

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
)

// Plan: docs/plans/2026-12-27-calendar-dates.md (§1 a §4 con los ajustes de §5), issue #255.
//
// Según datatypes.html (R4, R4B y R5): «Dates SHALL be valid dates»; en un dateTime con hora la zona horaria
// «SHALL be populated»; «Leap Seconds are allowed».

// calRow es un valor de las tablas de evidencia; hl7 tiene una letra por versión (R4, R4B, R5): e es error,
// - es sin error (HL7 7.0.10 da error o nada; un aviso cuenta como nada).
type calRow struct {
	typ, id, value, hl7 string
}

// calRows son las filas de date, dateTime e instant de result.txt y result_offset.txt.
// Excepción declarada (§5.2): d18, 1000-02-29, es error aquí; HL7 solo avisa (calendario juliano).
var calRows = []calRow{
	{"date", "d0", "2021-02-29", "eee"},
	{"date", "d1", "1900-02-29", "eee"},
	{"date", "d2", "2024-04-31", "eee"},
	{"date", "d3", "2000-02-29", "---"},
	{"date", "d4", "2020-02-29", "---"},
	{"date", "d5", "2021", "---"},
	{"date", "d6", "2021-02", "---"},
	{"date", "d7", "2021-02-28", "---"},
	{"date", "d8", "2021-06-31", "eee"},
	{"date", "d9", "2021-12-31", "---"},
	{"date", "d10", "2021-01-32", "eee"},
	{"date", "d11", "2021-00", "eee"},
	{"date", "d12", "2021-13", "eee"},
	{"date", "d13", "2021-02-00", "eee"},
	{"date", "d14", "0000", "eee"},
	{"date", "d15", "0001", "---"},
	{"date", "d16", "0000-01-01", "eee"},
	{"date", "d17", "0001-01-01", "---"},
	{"date", "d18", "1000-02-29", "eee"},
	{"date", "d19", "1582-10-10", "---"},
	{"date", "d20", "1700-02-29", "eee"},
	{"date", "d21", "9999-12-31", "---"},
	{"date", "d22", "2100-02-29", "eee"},
	{"date", "d23", "2400-02-29", "---"},
	{"date", "d24", "2021-02-30", "eee"},
	{"dateTime", "t0", "2021-02-29T10:00:00Z", "eee"},
	{"dateTime", "t1", "1900-02-29T10:00:00Z", "eee"},
	{"dateTime", "t2", "2024-04-31T10:00:00Z", "eee"},
	{"dateTime", "t3", "2000-02-29T10:00:00Z", "---"},
	{"dateTime", "t4", "2020-02-29T10:00:00Z", "---"},
	{"dateTime", "t5", "2021-02-28T10:00:00Z", "---"},
	{"dateTime", "t6", "1700-02-29T10:00:00Z", "eee"},
	{"dateTime", "t7", "2021-02-29", "eee"},
	{"dateTime", "t8", "2021-02", "---"},
	{"dateTime", "t9", "2021", "---"},
	{"dateTime", "t10", "2021-02-28T10:00:00+14:00", "---"},
	{"dateTime", "t11", "2021-02-28T10:00:00+14:30", "eee"},
	{"dateTime", "t12", "2021-02-28T10:00:00+15:00", "eee"},
	{"dateTime", "t13", "2021-02-28T10:00:00-12:00", "---"},
	{"dateTime", "t14", "2021-02-28T10:00:00-14:00", "---"},
	{"dateTime", "t15", "2021-02-28T24:00:00Z", "eee"},
	{"dateTime", "t16", "2021-02-28T23:59:60Z", "---"},
	{"dateTime", "t17", "2016-12-31T23:59:60Z", "---"},
	{"dateTime", "t18", "2021-02-28T10:00:60Z", "---"},
	{"dateTime", "t19", "2021-02-29T23:59:60Z", "eee"},
	{"dateTime", "t20", "2021-02-29T10:00:00.123+02:00", "eee"},
	{"dateTime", "t21", "2021-02-28T10:00:00.123456789Z", "---"},
	{"dateTime", "t22", "2021-02-28T10:00:00.1234567890Z", "--e"},
	{"dateTime", "t23", "2021-02-28T10:00", "eee"},
	{"dateTime", "t24", "2021-02-28T10:00Z", "eee"},
	{"dateTime", "t25", "2021-02-29T10:00Z", "eee"},
	{"dateTime", "t26", "2021-02-28T10:00:00", "eee"},
	{"instant", "i0", "2021-02-29T10:00:00Z", "eee"},
	{"instant", "i1", "1900-02-29T10:00:00Z", "eee"},
	{"instant", "i2", "2024-04-31T10:00:00Z", "eee"},
	{"instant", "i3", "2000-02-29T10:00:00Z", "---"},
	{"instant", "i4", "2020-02-29T10:00:00Z", "---"},
	{"instant", "i5", "2021-02-28T10:00:00Z", "---"},
	{"instant", "i6", "1700-02-29T10:00:00Z", "eee"},
	{"instant", "i7", "2021-02-28T10:00:00+14:00", "---"},
	{"instant", "i8", "2021-02-28T10:00:00+14:30", "eee"},
	{"instant", "i9", "2021-02-28T10:00:00+15:00", "eee"},
	{"instant", "i10", "2021-02-28T10:00:00-12:00", "---"},
	{"instant", "i11", "2021-02-28T10:00:00-14:00", "---"},
	{"instant", "i12", "2021-02-28T24:00:00Z", "eee"},
	{"instant", "i13", "2021-02-28T23:59:60Z", "---"},
	{"instant", "i14", "2016-12-31T23:59:60Z", "---"},
	{"instant", "i15", "2021-02-28T10:00:60Z", "---"},
	{"instant", "i16", "2021-02-29T23:59:60Z", "eee"},
	{"instant", "i17", "2021-02-29T10:00:00.123+02:00", "eee"},
	{"instant", "i18", "2021-02-28T10:00:00.123456789Z", "---"},
	{"instant", "i19", "2021-02-28T10:00:00.1234567890Z", "--e"},
	{"instant", "i20", "2021-02-28T10:00:00", "eee"},
	{"dateTime", "z0", "2021Z", "eee"},
	{"dateTime", "z1", "2021+", "eee"},
	{"dateTime", "z2", "2021-", "eee"},
	{"dateTime", "z3", "2021+02:00", "eee"},
	{"dateTime", "z4", "2021-02Z", "eee"},
	{"dateTime", "z5", "2021-02+02:00", "eee"},
	{"dateTime", "z6", "2021-02-", "eee"},
	{"dateTime", "z7", "2021-02-28Z", "eee"},
	{"dateTime", "z8", "2021-02-28+", "eee"},
	{"dateTime", "z9", "2021-02-28-", "eee"},
	{"dateTime", "z10", "2021-02-28+02:00", "eee"},
	{"dateTime", "z11", "2021-02-29+02:00", "eee"},
	{"dateTime", "z12", "2021-02-28T10:00:00+", "eee"},
	{"dateTime", "z13", "2021-02-28T10:00:00-", "eee"},
	{"dateTime", "z14", "2021-02-28T10:00:00.5+", "eee"},
	{"dateTime", "z15", "2021-02-28T10:00:00.5", "eee"},
	{"dateTime", "z16", "2021-02-29T10:00:00", "eee"},
	{"dateTime", "z17", "2021-02-28T10:00:00-05:00", "---"},
	{"dateTime", "z18", "2021-02-28T10:00:00Z", "---"},
	{"dateTime", "z20", "2021-02-28T10:00:00+05:30", "---"},
	{"dateTime", "z19", "2021-02-28T10:00:00-00:00", "---"},
}

// calTimeRows son las filas de time de result.txt.
var calTimeRows = []calRow{
	{"time", "m0", "10:00:00", "---"},
	{"time", "m1", "24:00:00", "eee"},
	{"time", "m2", "23:59:60", "---"},
	{"time", "m3", "10:00:60", "---"},
	{"time", "m4", "10:00", "eee"},
	{"time", "m5", "25:00:00", "eee"},
}

// calExtURL es una extensión sin definición: su valor se valida igual.
const calExtURL = "http://example.org/fhir/StructureDefinition/cal-ext"

// calIssues valida raw y devuelve sus issues.
func calIssues(t *testing.T, v *Validator, raw string) []issue.Issue {
	t.Helper()
	res, err := v.Validate(context.Background(), []byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	return res.Issues
}

// calFormat devuelve las rutas de los errores de formato, ordenadas y con repeticiones.
func calFormat(issues []issue.Issue) []string {
	var out []string
	for _, is := range issues {
		if is.MessageID == string(issue.DiagTypeInvalidFormat) {
			out = append(out, strings.Join(is.Expression, ","))
		}
	}
	slices.Sort(out)
	return out
}

// calParameters escribe un Parameters con un parámetro por fila.
func calParameters(t *testing.T, rows []calRow) string {
	t.Helper()
	params := make([]map[string]string, len(rows))
	for i, r := range rows {
		params[i] = map[string]string{"name": r.id, "value" + strings.ToUpper(r.typ[:1]) + r.typ[1:]: r.value}
	}
	b, err := json.Marshal(map[string]any{"resourceType": "Parameters", "parameter": params})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// calCheckRows valida las filas en un solo recurso y comprueba cada ruta.
func calCheckRows(t *testing.T, v *Validator, column int, rows []calRow) {
	t.Helper()
	got := map[string]int{}
	for _, p := range calFormat(calIssues(t, v, calParameters(t, rows))) {
		got[p]++
	}
	for i, r := range rows {
		path := "Parameters.parameter[" + strconv.Itoa(i) + "].value" + strings.ToUpper(r.typ[:1]) + r.typ[1:]
		want := 0
		if r.hl7[column] == 'e' {
			want = 1
		}
		if got[path] != want {
			t.Errorf("%s %s %q: %d format errors, want %d", r.id, r.typ, r.value, got[path], want)
		}
		delete(got, path)
	}
	for p, n := range got {
		t.Errorf("unexpected format error at %s (%d)", p, n)
	}
}

// TestCalendarDates usa los validadores sin definiciones propias que el paquete ya tiene en su caché.
func TestCalendarDates(t *testing.T) {
	for column, version := range crVersions {
		t.Run(version, func(t *testing.T) {
			v := crValidator(t, version)
			t.Run("tables", func(t *testing.T) { testCalendarTables(t, v, column) })
			t.Run("every month", func(t *testing.T) { testCalendarEveryMonth(t, v, column) })
			t.Run("paths", func(t *testing.T) { testCalendarPaths(t, v) })
			t.Run("other types", func(t *testing.T) { testCalendarOtherTypes(t, v, column) })
			t.Run("single error", func(t *testing.T) { testCalendarSingleError(t, v, column) })
			t.Run("complete issues", func(t *testing.T) { testCalendarCompleteIssues(t, v) })
		})
	}
}

// T1: las tablas de la evidencia.
func testCalendarTables(t *testing.T, v *Validator, column int) {
	calCheckRows(t, v, column, calRows)
}

// T3: cada mes de 2021 (común) y 2024 (bisiesto), y los años múltiplos de 100 y de 400 en el calendario
// gregoriano proléptico.
func testCalendarEveryMonth(t *testing.T, v *Validator, column int) {
	months := [...]int{31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
	type month struct{ year, month, last int }
	cases := make([]month, 0, 2*len(months)+12)
	for i, last := range months {
		cases = append(cases, month{2021, i + 1, last}, month{2024, i + 1, last})
	}
	cases[3].last = 29 // febrero de 2024
	for year, last := range map[int]int{
		4: 29, 100: 28, 400: 29, 1000: 28, 1500: 28, 1600: 29, 1700: 28, 1800: 28, 1900: 28, 2000: 29, 2100: 28, 2400: 29,
	} {
		cases = append(cases, month{year, 2, last})
	}
	rows := make([]calRow, 0, 4*3*len(cases))
	for _, c := range cases {
		for day := 28; day <= 31; day++ {
			date := fmt.Sprintf("%04d-%02d-%02d", c.year, c.month, day)
			want := "---"
			if day > c.last {
				want = "eee"
			}
			rows = append(rows, calRow{"date", "month", date, want}, calRow{"dateTime", "month", date + "T10:00:00Z", want},
				calRow{"instant", "month", date + "T10:00:00+02:00", want})
		}
	}
	calCheckRows(t, v, column, rows)
}

// T2: los caminos por los que llega un primitivo; un error de formato por valor, en su ruta.
func testCalendarPaths(t *testing.T, v *Validator) {
	ext := `{"url":"` + calExtURL + `",%s}`
	cases := []struct {
		name, body string
		want       []string
	}{
		{"element", `{"resourceType":"Patient","birthDate":"2021-02-29"}`, []string{"Patient.birthDate"}},
		{"element valid", `{"resourceType":"Patient","birthDate":"2020-02-29"}`, nil},
		{"array", `{"resourceType":"Observation","status":"final","code":{"text":"x"},
"effectiveTiming":{"event":["2021-02-28","2021-02-29","2021-03-01"]}}`, []string{"Observation.effectiveTiming.event[1]"}},
		{"extension date", `{"resourceType":"Patient","extension":[` + fmt.Sprintf(ext, `"valueDate":"2021-04-31"`) + `]}`,
			[]string{"Patient.extension[0].valueDate"}},
		{"extension dateTime", `{"resourceType":"Patient","extension":[` + fmt.Sprintf(ext, `"valueDateTime":"2021-02-29T10:00:00Z"`) + `]}`,
			[]string{"Patient.extension[0].valueDateTime"}},
		{"extension instant", `{"resourceType":"Patient","extension":[` + fmt.Sprintf(ext, `"valueInstant":"1900-02-29T10:00:00Z"`) + `]}`,
			[]string{"Patient.extension[0].valueInstant"}},
		{"contained", `{"resourceType":"Patient","contained":[{"resourceType":"Patient","id":"p","birthDate":"2021-02-30"}],
"link":[{"other":{"reference":"#p"},"type":"seealso"}]}`, []string{"Patient.contained[0].birthDate"}},
		{"bundle entry", `{"resourceType":"Bundle","type":"collection","entry":[{"fullUrl":"urn:uuid:5b6f1c1e-6c1a-4d6e-9a55-0a4a1d0b6a01",
"resource":{"resourceType":"Patient","birthDate":"2021-06-31"}}]}`, []string{"Bundle.entry[0].resource.birthDate"}},
		{"contentReference", `{"resourceType":"Parameters","parameter":[{"name":"a","part":[
{"name":"b","valueDate":"2021-02-29"},{"name":"c","part":[{"name":"d","valueInstant":"2024-04-31T10:00:00Z"}]}]}]}`,
			[]string{"Parameters.parameter[0].part[0].valueDate", "Parameters.parameter[0].part[1].part[0].valueInstant"}},
		// json.html: los nombres son únicos; se valida el primer valor, el que se conserva (#221).
		{"duplicate keeps invalid", `{"resourceType":"Parameters","parameter":[{"name":"a","valueDate":"2021-02-29","valueDate":"2021-02-28"}]}`,
			[]string{"Parameters.parameter[0].valueDate"}},
		{"duplicate keeps valid", `{"resourceType":"Parameters","parameter":[{"name":"a","valueDate":"2021-02-28","valueDate":"2021-02-29"}]}`, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := calFormat(calIssues(t, v, c.body)); !slices.Equal(got, c.want) {
				t.Errorf("format errors at %q, want %q", got, c.want)
			}
		})
	}
}

// T4: time y los tipos de texto no cambian.
func testCalendarOtherTypes(t *testing.T, v *Validator, column int) {
	rows := slices.Clone(calTimeRows)
	for _, typ := range []string{"string", "markdown", "code", "id", "uri"} {
		rows = append(rows, calRow{typ, "leap-" + typ, "2021-02-29", "---"})
	}
	rows = append(rows,
		calRow{"string", "no-zone", "2021-02-28T10:00:00", "---"},
		calRow{"string", "time-leap", "2021-02-29T10:00:00Z", "---"},
		calRow{"string", "zone-no-time", "2021-02-28Z", "---"})
	calCheckRows(t, v, column, rows)
}

// T5: lo que la regex ya rechaza sigue dando un solo error de formato, aunque el día tampoco exista.
func testCalendarSingleError(t *testing.T, v *Validator, column int) {
	rows := []calRow{
		{"date", "day-32", "2021-01-32", "eee"},
		{"date", "month-13", "2021-13-45", "eee"},
		{"date", "day-00", "2021-02-00", "eee"},
		{"dateTime", "hour-24", "2021-02-29T24:00:00Z", "eee"},
		{"dateTime", "no-seconds", "2021-02-29T10:00Z", "eee"},
		{"dateTime", "offset", "2021-02-29T10:00:00+15:00", "eee"},
		{"instant", "no-zone", "2021-02-29T10:00:00", "eee"},
		{"instant", "hour-24", "2021-02-30T24:00:00Z", "eee"},
	}
	calCheckRows(t, v, column, rows)
}

// T7: el conjunto completo de issues con severidad error (§5.4).
func testCalendarCompleteIssues(t *testing.T, v *Validator) {
	format := string(issue.DiagTypeInvalidFormat)
	period := `{"resourceType":"Patient","name":[{"family":"x","period":{"start":"2021-02-29"%s}}]}`
	cases := []struct {
		name, body string
		want       []string
	}{
		// per-1 no aplica sin end: solo el formato.
		{"period start only", fmt.Sprintf(period, ""), []string{format + " Patient.name[0].period.start"}},
		// per-1 compara start con end: con un start que no es una fecha no se cumple, aunque el texto sea
		// anterior. HL7 7.0.10 (-tx n/a) da los mismos dos errores en R4 y R5.
		{"period ordered", fmt.Sprintf(period, `,"end":"2021-04-01"`), []string{
			string(issue.DiagConstraintFailed) + " Patient.name[0].period",
			format + " Patient.name[0].period.start",
		}},
		// per-1: start posterior a end, además del formato.
		{"period reversed", fmt.Sprintf(period, `,"end":"2021-01-01"`), []string{
			string(issue.DiagConstraintFailed) + " Patient.name[0].period",
			format + " Patient.name[0].period.start",
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var got []string
			for _, is := range calIssues(t, v, c.body) {
				if is.Severity == issue.SeverityError {
					got = append(got, is.MessageID+" "+strings.Join(is.Expression, ","))
				}
			}
			slices.Sort(got)
			slices.Sort(c.want)
			if !slices.Equal(got, c.want) {
				t.Errorf("errors %q, want %q", got, c.want)
			}
		})
	}
}
