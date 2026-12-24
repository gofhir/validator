package validator

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
)

// Plan docs/plans/2026-12-10-ele1-unknown-only.md (v10, §15–§19), paso 5: pruebas antes del código.
//
// Soporte del manifiesto de delta contra main: las entradas, las salidas de HL7 7.0.8 y la línea base congelada de main.
//
//   - testdata/ele1_unknown_only/in/<corpus>/<archivo>.json son las sondas de docs/plans/evidence/2026-12-10-ele1-unknown-only
//     (probes, probes-r1 con y sin perfil, probes-r1/extra, probes-r2, v4/probes-codex, v4/probes-codex-r3,
//     v4/primitive-value, v7/probes-codex-v7 y v10).
//   - hl7.json son las salidas completas de HL7 7.0.8 de cada entrada × versión × perfil (gen_hl7.py las extrae de los
//     OperationOutcome registrados, sin tocar ubicaciones ni textos). El estado «crash» es una entrada que hace caer a HL7.
//   - main-baseline.json congela las tuplas (severidad, ID con la clave de la invariante, expresión; con la clave literal en una desconocida) de gofhir en main
//     (130aabf6). Es una regresión congelada, NO un oráculo: se regenera solo contra main sin los cambios de esta pieza.
//
//	ELE1_BASELINE=write go test ./pkg/validator/ -run TestEle1UnknownOnlyBaseline -count=1

const eoDir = "testdata/ele1_unknown_only"

// eoEntry es una corrida: una entrada × versión × perfil.
type eoEntry struct {
	key, version, corpus, file, profile string
}

type eoHL7 struct {
	Status string     `json:"status"`
	Issues [][]string `json:"issues"` // severidad, code, message-id, expresión, texto
}

var (
	eoHL7Once sync.Once
	eoHL7Data map[string]eoHL7
	errEoHL7  error
)

func eoLoadHL7(t *testing.T) map[string]eoHL7 {
	t.Helper()
	eoHL7Once.Do(func() {
		raw, err := os.ReadFile(filepath.Join(eoDir, "hl7.json"))
		if err != nil {
			errEoHL7 = err
			return
		}
		errEoHL7 = json.Unmarshal(raw, &eoHL7Data)
	})
	if errEoHL7 != nil {
		t.Fatal(errEoHL7)
	}
	return eoHL7Data
}

// eoEntries son todas las corridas del manifiesto, en orden: una fila por entrada × versión × perfil.
func eoEntries(t *testing.T) []eoEntry {
	t.Helper()
	data := eoLoadHL7(t)
	out := make([]eoEntry, 0, len(data))
	for k := range data {
		p := strings.Split(k, "|")
		e := eoEntry{key: k, version: p[0]}
		e.corpus, e.file, _ = strings.Cut(p[1], "/")
		if len(p) == 3 {
			e.profile = p[2]
		}
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].key < out[j].key })
	return out
}

func eoRead(t *testing.T, e eoEntry) []byte {
	t.Helper()
	src, err := os.ReadFile(filepath.Join(eoDir, "in", e.corpus, e.file))
	if err != nil {
		t.Fatal(err)
	}
	return src
}

// eoIGs son los conjuntos de definiciones de perfiles que carga cada corrida de HL7 con -ig: ig/<versión> (probes-r1/ig-*,
// los perfiles de probe-fixed, probe-slice, probe-invariant y probe-pattern) para las corridas con perfil y ig-r2/<versión>
// (probes-r2/ig-*) para probes-r2.
func eoIGDefs(t *testing.T, kind, version string) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(eoDir, kind, version, "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no definitions in %s/%s/%s: %v", eoDir, kind, version, err)
	}
	defs := make([]string, 0, len(files))
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		defs = append(defs, string(raw))
	}
	return defs
}

var (
	eoValMu    sync.Mutex
	eoValCache = map[string]*Validator{}
)

// eoValidator es el validador de la corrida: el de la versión, con las definiciones de HL7 -ig de su corpus.
func eoValidator(t *testing.T, e eoEntry) *Validator {
	t.Helper()
	kind := ""
	switch {
	case e.profile != "":
		kind = "ig"
	case e.corpus == "probes-r2":
		kind = "ig-r2"
	case e.corpus == "probes-codex-r3":
		kind = "ig-r3" // el paquete de p-code, que profile.json declara
	}
	ck := e.version + "|" + kind
	eoValMu.Lock()
	defer eoValMu.Unlock()
	if v, ok := eoValCache[ck]; ok {
		return v
	}
	var defs []string
	if kind != "" {
		defs = eoIGDefs(t, kind, e.version)
	}
	v := orderValidator(t, e.version, defs...)
	eoValCache[ck] = v
	return v
}

// eoProfileURL es el perfil de una corrida con perfil (probes-r1/ig-*: probe-<perfil>-<r4|r4b|r5>).
func eoProfileURL(e eoEntry) string {
	suffix := map[string]string{"4.0.1": "r4", "4.3.0": "r4b", "5.0.0": "r5"}[e.version]
	return "http://example.org/StructureDefinition/probe-" + e.profile + "-" + suffix
}

// eoRun valida la entrada. Una corrida con perfil cuenta solo si el perfil se cargó (plan §15.4).
func eoRun(t *testing.T, e eoEntry) []issue.Issue {
	t.Helper()
	v := eoValidator(t, e)
	var opts []ValidateOption
	if e.profile != "" {
		url := eoProfileURL(e)
		if v.Registry().GetByURL(url) == nil {
			t.Fatalf("the profile %s is not loaded: the run does not count", url)
		}
		opts = append(opts, ValidateWithProfile(url))
	}
	res, err := v.Validate(context.Background(), eoRead(t, e), opts...)
	if err != nil {
		t.Fatal(err)
	}
	return res.Issues
}

// eoTuples son las tuplas de los issues, ordenadas. La de una propiedad desconocida lleva además su clave literal, la de «Unknown
// element '<clave>'», como sufijo ` key=<clave>`: sin ella dos desconocidas hermanas con la misma ubicación (la del padre, para una
// clave que no es un nombre) serían intercambiables (plan §23.5).
func eoTuples(is []issue.Issue) []string {
	out := make([]string, 0, len(is))
	for _, x := range is {
		tu := csTuple(x)
		if x.MessageID == string(issue.DiagStructureUnknownElement) {
			key := strings.TrimSuffix(strings.TrimPrefix(x.Diagnostics, "Unknown element '"), "'")
			tu += " key=" + key
		}
		out = append(out, tu)
	}
	slices.Sort(out)
	return out
}

// eoEle1 es el ID de ele-1 en las tuplas de gofhir.
const eoEle1 = "CONSTRAINT_FAILED:ele-1"

// eoIsEle1 dice si la tupla es la de un ele-1.
func eoIsEle1(tuple string) bool {
	return strings.Contains(tuple, " "+eoEle1+" @ ")
}

// eoSplit separa las tuplas en ele-1 y el resto.
func eoSplit(tuples []string) (ele1, rest []string) {
	for _, tu := range tuples {
		if eoIsEle1(tu) {
			ele1 = append(ele1, tu)
		} else {
			rest = append(rest, tu)
		}
	}
	return ele1, rest
}

var (
	eoBaselineOnce sync.Once
	eoBaselineData map[string][]string
	errEoBaseline  error
)

// eoBaseline es main-baseline.json: las tuplas de gofhir en main, por clave de entrada.
func eoBaseline(t *testing.T) map[string][]string {
	t.Helper()
	eoBaselineOnce.Do(func() {
		raw, err := os.ReadFile(filepath.Join(eoDir, "main-baseline.json"))
		if err != nil {
			errEoBaseline = err
			return
		}
		errEoBaseline = json.Unmarshal(raw, &eoBaselineData)
	})
	if errEoBaseline != nil {
		t.Fatal(errEoBaseline)
	}
	return eoBaselineData
}

// Generador de main-baseline.json. Solo contra main, sin los cambios de esta pieza en el código de producción.
func TestEle1UnknownOnlyBaseline(t *testing.T) {
	if os.Getenv("ELE1_BASELINE") != "write" {
		t.Skip("generador de la línea base: ELE1_BASELINE=write")
	}
	out := map[string][]string{}
	for _, e := range eoEntries(t) {
		out[e.key] = eoTuples(eoRun(t, e))
	}
	b, err := json.MarshalIndent(out, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(eoDir, "main-baseline.json"), append(b, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Familias y ubicaciones de HL7.

var (
	eoHL7Comment = regexp.MustCompile(`/\*.*?\*/`)
	eoHL7OfType  = regexp.MustCompile(`\.ofType\(([A-Za-z][A-Za-z0-9]*)\)`)
	eoHL7URL     = regexp.MustCompile(`\[url='[^']*'\]`)
	eoSliceName  = regexp.MustCompile(`:[^.\[\]]+`)
	eoUnderscore = regexp.MustCompile(`\._([A-Za-z])`)
)

// eoHL7Loc pone la ubicación de HL7 en la sintaxis de gofhir (internal/tools/hl7diff/location.go, NormalizeHL7Location).
func eoHL7Loc(loc string) string {
	loc = eoHL7Comment.ReplaceAllString(loc, "")
	loc = eoHL7URL.ReplaceAllString(loc, "")
	loc = eoHL7OfType.ReplaceAllStringFunc(loc, func(m string) string {
		s := eoHL7OfType.FindStringSubmatch(m)[1]
		return strings.ToUpper(s[:1]) + s[1:]
	})
	return strings.TrimSpace(loc)
}

// eoGoLoc pone la expresión de gofhir en la forma con que se compara con HL7 (hl7diff ComparableGoLocation): sin el nombre
// de la rebanada y con el primitivo «_x» como el elemento.
func eoGoLoc(loc string) string {
	loc = eoSliceName.ReplaceAllString(strings.TrimSpace(loc), "")
	return eoUnderscore.ReplaceAllString(loc, ".$1")
}

// eoSameLoc dice si la ubicación de gofhir g y la de HL7 h son la misma propiedad: HL7 nombra la elección sin tipo
// («value[x]»), gofhir con el tipo («valueQuantity»).
func eoSameLoc(g, h string) bool {
	gs, hs := strings.Split(eoGoLoc(g), "."), strings.Split(h, ".")
	if len(gs) != len(hs) {
		return false
	}
	for i := range gs {
		if gs[i] == hs[i] {
			continue
		}
		base, ok := strings.CutSuffix(hs[i], "[x]")
		if !ok || len(gs[i]) <= len(base) || !strings.HasPrefix(gs[i], base) || gs[i][len(base)] < 'A' || gs[i][len(base)] > 'Z' {
			return false
		}
	}
	return true
}

// Familias de HL7 que el manifiesto compara con ele-1 de gofhir.
const (
	eoFamEle1     = "ele-1"
	eoFamValueExt = "Primitive_ValueExt"
)

// eoHL7Family clasifica una fila de HL7: ele-1, Primitive_ValueExt (el elemento primitivo sin valor ni extension) o nada.
func eoHL7Family(row []string) string {
	id, text := row[2], row[4]
	switch {
	case strings.Contains(id, "#ele-1") || strings.HasPrefix(text, "Constraint failed: ele-1"):
		return eoFamEle1
	case strings.Contains(id, "Primitive_ValueExt") || strings.Contains(text, "must have a value or must have child extensions"):
		return eoFamValueExt
	}
	return ""
}

// eoHL7Rows son las ubicaciones, en la sintaxis de gofhir, de las filas de HL7 de la familia, con su severidad.
func eoHL7Rows(h eoHL7, family string) []string {
	var out []string
	for _, r := range h.Issues {
		if eoHL7Family(r) == family {
			out = append(out, eoHL7Loc(r[3]))
		}
	}
	slices.Sort(out)
	return out
}

// eoTupleLoc es la expresión de una tupla «severidad ID @ expresión».
func eoTupleLoc(tuple string) string {
	_, e, _ := strings.Cut(tuple, " @ ")
	return e
}

// eoMatch empareja la ubicación de cada ele-1 de gofhir con una de HL7 y devuelve lo que sobra de gofhir (sin
// correspondiente en HL7) y lo que falta (de HL7 sin correspondiente en gofhir), con multiplicidad. Primero se emparejan las
// ubicaciones idénticas; las demás por la elección sin tipo.
func eoMatch(gofhir, hl7 []string) (surplus, deficit []string) {
	g := slices.Clone(gofhir)
	h := slices.Clone(hl7)
	for i := 0; i < len(g); i++ {
		if j := slices.Index(h, eoGoLoc(g[i])); j >= 0 {
			g = slices.Delete(g, i, i+1)
			h = slices.Delete(h, j, j+1)
			i--
		}
	}
	for i := 0; i < len(g); i++ {
		for j := range h {
			if eoSameLoc(g[i], h[j]) {
				g = slices.Delete(g, i, i+1)
				h = slices.Delete(h, j, j+1)
				i--
				break
			}
		}
	}
	slices.Sort(g)
	slices.Sort(h)
	return g, h
}

// eoEle1Locs son las expresiones de los ele-1 de gofhir en una lista de tuplas.
func eoEle1Locs(tuples []string) []string {
	var out []string
	for _, tu := range tuples {
		if eoIsEle1(tu) {
			out = append(out, eoTupleLoc(tu))
		}
	}
	slices.Sort(out)
	return out
}

// eoSubtract quita de a (con multiplicidad) los elementos de b; los que no están los devuelve en missing.
func eoSubtract(a, b []string) (rest, missing []string) {
	rest = slices.Clone(a)
	for _, x := range b {
		if i := slices.Index(rest, x); i >= 0 {
			rest = slices.Delete(rest, i, i+1)
		} else {
			missing = append(missing, x)
		}
	}
	return rest, missing
}
