package validator

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
)

// Plan docs/plans/2026-12-20-choice-variant-selection.md (v4), paso 5: pruebas antes del código.
//
// Qué se conserva cuando un objeto trae dos o más opciones de un mismo choice no lo fija la especificación
// (formats.html#choice dice solo que «the authoring system must create a single element»; json.html, que el nombre lleva
// el tipo): lo fija la referencia. HL7 7.0.8 conserva la primera variante del orden de ElementDefinition.type de la
// BASE cuya clave está, informa «Unrecognized property '<clave>'» por cada clave literal descartada y no lee a las
// perdedoras (docs/plans/evidence/2026-12-20-choice-variant-selection/manifest, MANIFEST.md y summary-hl7.txt; las
// sondas, los paquetes de perfiles y el resumen están copiados en testdata/choice_selection).
//
// El validador informa un STRUCTURE_CHOICE_MUTUAL_EXCLUSION por cada clave literal descartada (valueString y _valueString son
// dos), con severidad error, en la expresión del padre escrito (con el índice del ítem bajo la sombra de un primitivo;
// el objeto envuelto, sin índice), con la ubicación de la clave y el texto
//
//	'<descartada>' is not read: only one variant of choice type '<base>[x]' is allowed, and '<queda>' is the one read
//
// y no emite ningún issue bajo la clave descartada: ni forma, ni perfil, ni slicing, ni binding, ni invariante.

const csDir = "testdata/choice_selection"

// ofTypeKey es la notación de HL7 para una variante de un choice: `.value.ofType(Quantity)` por la propiedad `.valueQuantity`.
var ofTypeKey = regexp.MustCompile(`\.(\w+)\.ofType\((\w+)\)`)

// csDiscardText es el texto del descarte (plan v4, §2): la clave descartada, la base de la elección y la variante que queda.
// La variante que queda es la de la elección (valueString), aunque la ganadora solo traiga su sombra (_valueString).
var csDiscardText = regexp.MustCompile(`^'(\S+)' is not read: only one variant of choice type '(\w+)\[x\]' is allowed, and '(\w+)' is the one read$`)

// csHL7 es un issue de HL7 de summary-hl7.txt: «severidad | code | message-id | expresión | línea:col | texto».
type csHL7 struct {
	sev, code, id, expr, loc, text string
	n                              int // línea de summary-hl7.txt
}

var (
	csSummaryOnce sync.Once
	csSummary     map[string][]csHL7 // «<versión>\x00<carpeta>/<archivo>.json» -> issues
	errCsSummary  error
)

func csHL7Issues(t *testing.T, version, file string) []csHL7 {
	t.Helper()
	csSummaryOnce.Do(func() {
		csSummary = map[string][]csHL7{}
		f, err := os.Open(filepath.Join(csDir, "summary-hl7.txt"))
		if err != nil {
			errCsSummary = err
			return
		}
		defer func() { _ = f.Close() }()
		var ver, cur string
		n := 0
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 0, 1<<16), 1<<20)
		for sc.Scan() {
			line := sc.Text()
			n++
			switch {
			case strings.HasPrefix(line, "===== "):
				ver = strings.TrimPrefix(line, "===== ")
			case strings.HasPrefix(line, "== "):
				cur = ver + "\x00" + strings.TrimPrefix(line, "== ")
				csSummary[cur] = nil
			case strings.HasPrefix(line, "    "):
				p := strings.SplitN(strings.TrimSpace(line), " | ", 6)
				if len(p) == 6 {
					csSummary[cur] = append(csSummary[cur], csHL7{p[0], p[1], p[2], p[3], p[4], p[5], n})
				}
			}
		}
		errCsSummary = sc.Err()
	})
	if errCsSummary != nil {
		t.Fatal(errCsSummary)
	}
	issues, ok := csSummary[version+"\x00"+file]
	if !ok {
		t.Fatalf("summary-hl7.txt has no section for %s %s", version, file)
	}
	return issues
}

// csUnrecognized son los «Unrecognized property» de HL7 (expresión del padre, clave literal), sin repetir: HL7 junta los
// issues idénticos (given-multi, MANIFEST.md hallazgo 1; plan §12).
func csUnrecognized(issues []csHL7) []string {
	var out []string
	for _, h := range issues {
		if h.sev != "error" && h.sev != "fatal" {
			continue
		}
		if key, ok := strings.CutPrefix(h.text, "Unrecognized property '"); ok {
			out = append(out, h.expr+"\x00"+strings.TrimSuffix(key, "'"))
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// csProject es el dueño de un descarte como HL7 lo escribe (plan §10.2, §12): sin el índice del ítem bajo la sombra de un
// primitivo (given[1].extension → given.extension) y con la elección sin tipo (valueCodeableConcept → value[x]).
func (c csCase) csProject(owner string) string {
	if c.shadow != "" {
		owner = regexp.MustCompile(`\.`+regexp.QuoteMeta(c.shadow)+`\[\d+\]\.extension`).ReplaceAllString(owner, "."+c.shadow+".extension")
	}
	if c.rewrite[0] != "" {
		owner = strings.ReplaceAll(owner, "."+c.rewrite[0]+".", "."+c.rewrite[1]+".")
	}
	return owner
}

func (c csCase) expFor(t *testing.T, version string) csExp {
	t.Helper()
	for k, e := range c.exp {
		if slices.Contains(strings.Fields(k), version) {
			return e
		}
	}
	t.Fatalf("%s has no expected value for %s", c.file, version)
	return csExp{}
}

func csDefs(t *testing.T, version string) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(csDir, "pkg-"+version, "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no definitions in %s/pkg-%s: %v", csDir, version, err)
	}
	defs := make([]string, 0, len(files))
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		defs = append(defs, string(data))
	}
	return defs
}

// csUnder dice si expr es la clave descartada key de owner o algo que cuelga de ella (la sombra «_key» también).
func csUnder(expr, owner, key string) bool {
	name := strings.TrimPrefix(key, "_")
	for _, p := range []string{owner + "." + name, owner + "._" + name} {
		if expr == p || strings.HasPrefix(expr, p+".") || strings.HasPrefix(expr, p+"[") {
			return true
		}
	}
	return false
}

// csBaseline es main-baseline.json: los issues de gofhir en main (d3a6530f), por versión y sonda, «severidad ID @ expresión»
// ordenados, con las advertencias y su multiplicidad. Es una regresión congelada, no un oráculo (ver choice_selection_baseline_test.go).
var (
	csBaselineOnce sync.Once
	csBaselineData map[string]map[string][]string
	errCsBaseline  error
)

func csBaseline(t *testing.T) map[string]map[string][]string {
	t.Helper()
	csBaselineOnce.Do(func() {
		raw, err := os.ReadFile(filepath.Join(csDir, "main-baseline.json"))
		if err != nil {
			errCsBaseline = err
			return
		}
		errCsBaseline = json.Unmarshal(raw, &csBaselineData)
	})
	if errCsBaseline != nil {
		t.Fatal(errCsBaseline)
	}
	return csBaselineData
}

// csCited exige que la línea n de summary-hl7.txt esté en la sección de la sonda y la versión y sea la que se cita.
func csCited(t *testing.T, version, file string, n int, ok func(csHL7) bool, what string) {
	t.Helper()
	for _, h := range csHL7Issues(t, version, file+".json") {
		if h.n == n {
			if !ok(h) {
				t.Errorf("summary-hl7.txt:%d (%s) is not %s", n, h.text, what)
			}
			return
		}
	}
	t.Errorf("summary-hl7.txt:%d is not in the section of %s %s: it should be %s", n, version, file, what)
}

func csID(is issue.Issue) string {
	id := is.MessageID
	if m := ukConstraintKey.FindStringSubmatch(is.Diagnostics); m != nil && id == string(issue.DiagConstraintFailed) {
		id += ":" + m[1]
	}
	return id
}

// csTuple es la tupla que compara el delta contra main: severidad, ID (con la clave de la invariante) y expresión. Las
// advertencias cuentan igual que los errores (plan §3), y cada issue, con su multiplicidad.
func csTuple(is issue.Issue) string {
	return string(is.Severity) + " " + csID(is) + " @ " + csExpr(is)
}

func csExpr(is issue.Issue) string {
	if len(is.Expression) == 0 {
		return ""
	}
	return is.Expression[0]
}

// csKeyBefore dice si el texto de la fuente justo antes de line:col termina en la clave entre comillas: la ubicación de una
// clave es el desplazamiento que sigue a su cierre de comillas, como en pkg/location (location_test.go).
func csKeyBefore(t *testing.T, src []byte, at, key string) bool {
	t.Helper()
	ls, cs, _ := strings.Cut(at, ":")
	line, err1 := strconv.Atoi(ls)
	col, err2 := strconv.Atoi(cs)
	if err1 != nil || err2 != nil {
		t.Fatalf("bad coordinates %q", at)
	}
	lines := strings.Split(string(src), "\n")
	if line < 1 || line > len(lines) || col < 2 || col-1 > len(lines[line-1]) {
		return false
	}
	return strings.HasSuffix(lines[line-1][:col-1], `"`+key+`"`)
}

func TestChoiceSelection(t *testing.T) {
	for _, version := range orderVersions {
		v := orderValidator(t, version, csDefs(t, version)...)
		for _, c := range csCases {
			t.Run(version+"/"+c.file, func(t *testing.T) {
				t.Log(c.nature)
				exp := c.expFor(t, version)
				src, err := os.ReadFile(filepath.Join(csDir, c.file+".json"))
				if err != nil {
					t.Fatal(err)
				}
				res, err := v.Validate(context.Background(), src)
				if err != nil {
					t.Fatal(err)
				}
				lines := strings.Join(issueLines(res, true), "\n")

				// 1. Los descartes y las desconocidas son los «Unrecognized property» de HL7, sin repetir (plan §12).
				var want []string
				for _, d := range exp.disc {
					want = append(want, c.csProject(d.owner)+"\x00"+d.key)
				}
				for _, u := range exp.unk {
					want = append(want, c.csProject(u.owner)+"\x00"+u.key)
				}
				slices.Sort(want)
				want = slices.Compact(want)
				if got := csUnrecognized(csHL7Issues(t, version, c.file+".json")); !slices.Equal(got, want) {
					t.Errorf("the table disagrees with HL7's «Unrecognized property» (summary-hl7.txt)\n table: %q\n HL7:   %q", want, got)
				}

				// 2. gofhir informa uno por clave literal descartada: el multiconjunto (dueño escrito con índice, clave) es el de la
				// tabla (plan §11.1), con severidad error, el texto del plan y la ubicación de la clave.
				var gotPairs, wantPairs []string
				for _, d := range exp.disc {
					wantPairs = append(wantPairs, d.owner+"\x00"+d.key)
				}
				for _, is := range res.Issues {
					if is.MessageID != string(issue.DiagStructureChoiceMutualExclusion) {
						continue
					}
					m := csDiscardText.FindStringSubmatch(is.Diagnostics)
					if m == nil {
						t.Errorf("STRUCTURE_CHOICE_MUTUAL_EXCLUSION with the aggregate text: %q", is.Diagnostics)
						continue
					}
					if is.Severity != issue.SeverityError {
						t.Errorf("discard of %s has severity %q, want error", m[1], is.Severity)
					}
					gotPairs = append(gotPairs, csExpr(is)+"\x00"+m[1])
					i := slices.IndexFunc(exp.disc, func(d csDisc) bool { return d.owner == csExpr(is) && d.key == m[1] })
					if i < 0 {
						continue
					}
					d := exp.disc[i]
					if m[3] != d.kept || !strings.HasPrefix(strings.TrimPrefix(d.key, "_"), m[2]) {
						t.Errorf("%s at %s names %q kept of choice %q, want %q", m[1], d.owner, m[3], m[2], d.kept)
					}
					if is.Location == nil {
						t.Errorf("discard of %s at %s has no location", d.key, d.owner)
					} else if got := fmt.Sprintf("%d:%d", is.Location.Line, is.Location.Column); got != d.at {
						t.Errorf("discard of %s at %s located at %s, want %s (the key in the source)", d.key, d.owner, got, d.at)
					}
				}
				slices.Sort(gotPairs)
				slices.Sort(wantPairs)
				if !slices.Equal(gotPairs, wantPairs) {
					t.Errorf("discarded (owner, key) = %q, want %q\n%s", gotPairs, wantPairs, lines)
				}
				for _, d := range exp.disc {
					if !csKeyBefore(t, src, d.at, d.key) {
						t.Errorf("table: %s is not the position after %q in the source", d.at, d.key)
					}
				}

				// 3. Las desconocidas de gofhir son las de HL7 que no son opciones del choice.
				var gotUnk, wantUnk []string
				for _, is := range res.Issues {
					if is.MessageID == string(issue.DiagStructureUnknownElement) {
						gotUnk = append(gotUnk, csExpr(is))
					}
				}
				for _, u := range exp.unk {
					wantUnk = append(wantUnk, u.owner+"."+u.key)
				}
				slices.Sort(gotUnk)
				slices.Sort(wantUnk)
				if !slices.Equal(gotUnk, wantUnk) {
					t.Errorf("STRUCTURE_UNKNOWN_ELEMENT at %q, want %q\n%s", gotUnk, wantUnk, lines)
				}

				// 4. Ningún issue, de ninguna severidad, cuelga de una clave descartada (HL7 no lee a las perdedoras).
				for _, is := range res.Issues {
					for _, d := range exp.disc {
						if csUnder(csExpr(is), d.owner, d.key) {
							t.Errorf("issue under the discarded %s of %s: %s %s: %s", d.key, d.owner, is.MessageID, csExpr(is), is.Diagnostics)
						}
					}
				}

				// 5. Delta contra main (plan §3): el multiconjunto de tuplas (severidad, ID, expresión), advertencias incluidas, es la línea
				// base de main (main-baseline.json, una regresión congelada, no un oráculo) menos lo que desaparece (gone) más lo que
				// aparece (add) y un descarte por entrada de disc, exactamente (los gone y add traen la severidad de su entrada, error si no la dicen).
				// Cada cambio cita la línea de summary-hl7.txt de HL7 que lo justifica.
				want5 := slices.Clone(csBaseline(t)[version][c.file])
				for _, g := range exp.gone {
					k := "error " + g.id + " @ " + g.expr
					i := slices.Index(want5, k)
					if i < 0 {
						t.Errorf("gone %q is not in main's baseline", k)
						continue
					}
					want5 = slices.Delete(want5, i, i+1)
					csCited(t, version, c.file, g.line, func(h csHL7) bool { return strings.HasPrefix(h.text, "Unrecognized property '") }, "an «Unrecognized property»")
				}
				for _, g := range exp.goneWarn {
					k := "warning " + g.id + " @ " + g.expr
					i := slices.Index(want5, k)
					if i < 0 {
						t.Errorf("gone warning %q is not in main's baseline", k)
						continue
					}
					want5 = slices.Delete(want5, i, i+1)
					csCited(t, version, c.file, g.line, func(h csHL7) bool { return strings.HasPrefix(h.text, "Unrecognized property '") }, "an «Unrecognized property»")
				}
				for _, a := range exp.add {
					want5 = append(want5, "error "+a.id+" @ "+a.expr)
					csCited(t, version, c.file, a.line, func(h csHL7) bool {
						switch a.id {
						case string(issue.DiagCardinalityMin):
							return h.id == "Validation_VAL_Profile_Minimum" && strings.Contains(h.text, a.expr[strings.LastIndex(a.expr, ".")+1:]+": minimum required")
						case string(issue.DiagSlicingNoMatch):
							return h.id == "Validation_VAL_Profile_NotSlice" && h.expr == a.expr
						case "CONSTRAINT_FAILED:ele-1":
							// HL7 nombra la elección con su tipo (`value.ofType(Quantity)`): gofhir, con la propiedad (`valueQuantity`)
							return strings.Contains(h.text, "Constraint failed: ele-1:") && ofTypeKey.ReplaceAllString(h.expr, ".$1$2") == a.expr
						}
						return false
					}, "the HL7 issue of "+a.id+" at "+a.expr)
				}
				for _, d := range exp.disc {
					want5 = append(want5, "error "+string(issue.DiagStructureChoiceMutualExclusion)+" @ "+d.owner)
					csCited(t, version, c.file, d.line, func(h csHL7) bool {
						return h.expr == c.csProject(d.owner) && h.text == "Unrecognized property '"+d.key+"'"
					}, "the «Unrecognized property '"+d.key+"'» of "+c.csProject(d.owner))
				}
				var got5 []string
				for _, is := range res.Issues {
					got5 = append(got5, csTuple(is))
				}
				slices.Sort(got5)
				slices.Sort(want5)
				if !slices.Equal(got5, want5) {
					t.Errorf("issues differ from main's baseline − gone + add + discards\n got: %q\nwant: %q\n%s", got5, want5, lines)
				}
			})
		}
	}
}

// TestChoiceSelectionProbes dice que cada sonda copiada está en la tabla y cada caso de la tabla tiene su sonda y su sección
// en el resumen de HL7, en R4, R4B y R5.
func TestChoiceSelectionProbes(t *testing.T) {
	in := map[string]bool{}
	for _, c := range csCases {
		if in[c.file] {
			t.Errorf("%s twice in the table", c.file)
		}
		in[c.file] = true
		for _, version := range orderVersions {
			c.expFor(t, version)
			csHL7Issues(t, version, c.file+".json")
		}
	}
	for _, dir := range []string{"in", "in-profiled"} {
		files, err := filepath.Glob(filepath.Join(csDir, dir, "*.json"))
		if err != nil || len(files) == 0 {
			t.Fatalf("no probes in %s/%s: %v", csDir, dir, err)
		}
		for _, f := range files {
			if name := dir + "/" + strings.TrimSuffix(filepath.Base(f), ".json"); !in[name] {
				t.Errorf("probe %s is not in the table", name)
			}
		}
	}
	if len(in) != 41 {
		t.Errorf("%d cases, want the 41 probes of the manifest (25 without profile, 16 with)", len(in))
	}
}

// csErr es un error esperado de un par por fase: ID (con la clave de la invariante) y expresión.
type csErr struct{ id, expr string }

// csPhase es un par medido por fase (plan §9.3; MANIFEST.md): la única violación va en la perdedora (la fase calla) o en la
// ganadora (la fase informa).
type csPhase struct {
	phase         string
	loser, winner string // sondas, sin extensión
	// hl7 es el ID de HL7 de la fase: está en la sonda de la ganadora y no en la de la perdedora (summary-hl7.txt)
	hl7 string
	// win son los errores de gofhir de la fase en la ganadora; lose, los que no pueden estar en la perdedora (ID y expresión)
	win, lose []csErr
}

var csPhases = []csPhase{
	// Cardinalidad sin perfil: answer[x] es 1..1 en Questionnaire.item.enableWhen. Con la ganadora mal formada (null) el
	// elemento no está; hoy la perdedora lo cuenta (cardinality.go:184–187), y HL7 no la lee.
	{"cardinality", "in/card-loser", "in/card-winner", "Validation_VAL_Profile_Minimum",
		[]csErr{{"CARDINALITY_MIN", "Questionnaire.item[1].enableWhen[0].answer[x]"}},
		[]csErr{{"CARDINALITY_MIN", "Questionnaire.item[1].enableWhen[0].answer[x]"}, {"STRUCTURE_VALUE_EXPECTED", "Questionnaire.item[1].enableWhen[0].answerString"}}},
	// Cardinalidad con perfil (p-card: value[x] min 1).
	{"cardinality (profile)", "in-profiled/pcard-loser", "in-profiled/pcard-winner", "Validation_VAL_Profile_Minimum",
		[]csErr{{"CARDINALITY_MIN", "Observation.component[0].value[x]"}},
		[]csErr{{"CARDINALITY_MIN", "Observation.component[0].value[x]"}, {"STRUCTURE_OBJECT_EXPECTED", "Observation.component[0].valuePeriod"}}},
	// Slicing cerrado por tipo (p-slice, solo string). Sin la perdedora, la ganadora no calza en ningún slice: HL7 da
	// Validation_VAL_Profile_NotSlice en component[0] (summary-hl7.txt:330) y gofhir, SLICING_NO_MATCH.
	{"slicing", "in-profiled/slice-loser", "in-profiled/slice-winner", "Validation_VAL_Profile_NotSlice",
		[]csErr{{"SLICING_NO_MATCH", "Observation.component[0]"}},
		[]csErr{{"STRUCTURE_TYPE_NOT_ALLOWED", "Observation.component[0].valuePeriod"}}},
	// pattern[x] de CodeableConcept (p-pattern).
	{"pattern", "in-profiled/pattern-loser", "in-profiled/pattern-winner", "TYPE_CHECKS_PATTERN_CC",
		[]csErr{{"PATTERN_ITEM_UNMATCHED", "Observation.component[0].valueCodeableConcept"}},
		[]csErr{{"FIXED_VALUE_MISMATCH", "Observation.component[0].valueString"}, {"PATTERN_ITEM_UNMATCHED", "Observation.component[0].valueCodeableConcept"}}},
	// Invariante FHIRPath (cv-1 de p-inv).
	{"invariant", "in-profiled/inv-loser", "in-profiled/inv-winner", "p-inv#cv-1",
		[]csErr{{"CONSTRAINT_FAILED:cv-1", "Observation.component[0]"}},
		[]csErr{{"CONSTRAINT_FAILED:cv-1", "Observation.component[0]"}}},
	// Binding requerido local, con -tx n/a (p-bind sobre vs).
	{"binding", "in-profiled/bind-loser", "in-profiled/bind-winner", "Terminology_TX_NoValid_1_CC",
		[]csErr{{"BINDING_REQUIRED_NO_CODING", "Observation.component[0].valueCodeableConcept"}, {"CODE_NOT_IN_CODESYSTEM", "Observation.component[0].valueCodeableConcept.coding[0].code"}},
		[]csErr{{"BINDING_REQUIRED", "Observation.component[0].valueString"}, {"BINDING_REQUIRED_NO_CODING", "Observation.component[0].valueCodeableConcept"}, {"CODE_NOT_IN_CODESYSTEM", "Observation.component[0].valueCodeableConcept.coding[0].code"}}},
}

// La fase informa cuando viola la ganadora y calla cuando solo viola la perdedora: la sonda de la ganadora trae el ID de
// HL7 de la fase y la de la perdedora no, y gofhir hace lo mismo.
func TestChoiceSelectionPhases(t *testing.T) {
	hl7Has := func(issues []csHL7, id string) bool {
		return slices.ContainsFunc(issues, func(h csHL7) bool {
			return (h.sev == "error" || h.sev == "fatal") && strings.Contains(h.id, id)
		})
	}
	for _, version := range orderVersions {
		v := orderValidator(t, version, csDefs(t, version)...)
		validate := func(t *testing.T, file string) *issue.Result {
			t.Helper()
			src, err := os.ReadFile(filepath.Join(csDir, file+".json"))
			if err != nil {
				t.Fatal(err)
			}
			res, err := v.Validate(context.Background(), src)
			if err != nil {
				t.Fatal(err)
			}
			return res
		}
		has := func(res *issue.Result, e csErr) bool {
			return slices.ContainsFunc(res.Issues, func(is issue.Issue) bool { return csID(is) == e.id && csExpr(is) == e.expr })
		}
		for _, p := range csPhases {
			t.Run(version+"/"+p.phase, func(t *testing.T) {
				if !hl7Has(csHL7Issues(t, version, p.winner+".json"), p.hl7) {
					t.Errorf("HL7 gives no %s in %s: the pair does not measure the phase", p.hl7, p.winner)
				}
				if hl7Has(csHL7Issues(t, version, p.loser+".json"), p.hl7) {
					t.Errorf("HL7 gives %s in %s: the pair does not isolate the phase", p.hl7, p.loser)
				}
				win, lose := validate(t, p.winner), validate(t, p.loser)
				for _, e := range p.win {
					if !has(win, e) {
						t.Errorf("the winner violates the phase and gofhir gives no %s at %s\n%s", e.id, e.expr, strings.Join(issueLines(win, false), "\n"))
					}
				}
				for _, e := range p.lose {
					if has(lose, e) {
						t.Errorf("only the loser violates the phase and gofhir gives %s at %s\n%s", e.id, e.expr, strings.Join(issueLines(lose, false), "\n"))
					}
				}
			})
		}
	}
}
