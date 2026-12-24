package validator

import (
	"slices"
	"strings"
	"testing"
)

// Plan docs/plans/2026-12-10-ele1-unknown-only.md (v10), paso 5: el manifiesto de delta contra main (§15.4, §16.3, §16.5, §17.2,
// §17.3, §18.4, §19).
//
// Una fila por entrada × versión × perfil (365 en total, de nueve corpus; ver ele1_unknown_only_support_test.go). Cada fila
// exige tres cosas, todas con esperados de HL7 7.0.8 o de la línea base congelada de main, nunca de la corrida del candidato:
//
//  1. ele-1: las ubicaciones de los ele-1 de gofhir, emparejadas con las de HL7 (la elección sin tipo `value[x]` es la
//     propiedad `valueQuantity`), son las de HL7 con la multiplicidad de HL7 (R4B informa dos veces, con el texto de R4 y
//     el de R5) más los residuos declarados de eoIndexResiduals (dos con signo: lo que gofhir da de más y lo que le falta).
//     Todo ele-1 es de severidad error.
//  2. Primitive_ValueExt: gofhir no lo informa; las filas de HL7 de esa familia son exactamente las de eoValueExtResiduals
//     (el incremento siguiente las cierra). Un residuo que no está en la lista, o que se cierra, falla.
//  3. El resto de las tuplas (severidad, ID con la clave de la invariante, expresión con la clave literal; advertencias y
//     multiplicidad incluidas) es la línea base de main menos eoDeltas[...].gone más eoDeltas[...].add, y nada más. Así una
//     desconocida que se informa dos veces, con otra clave, o que cambia de severidad, falla.
//
// Las entradas que hacen caer a HL7 (eoHL7Crash) no tienen salida de HL7 con la que comparar: el estado es explícito por
// versión, y se exige que el resto de las tuplas sea el de main y que los ele-1 de main sigan (al quitar la supresión solo
// pueden aparecer más).

// eoHL7Crash son las entradas que hacen caer a HL7 7.0.8 en las tres releases (v4/probes-codex/primitive-pairs-r5.log;
// summary del borrador F del plan §17.3).
var eoHL7Crash = map[string]bool{
	"probes-codex/primitive-pairs.json": true,
}

// eoIndexResiduals es el residuo de índice de §18.4 (anterior a este incremento, no se cierra aquí): en
// probes-codex/primitive-present.json, `name[43]`, gofhir da ele-1 en `given[1]` y HL7 en `given[0]`, en las tres releases
// (dos veces en R4B). Es una diferencia de gofhir (el índice del ítem bajo la sombra de un primitivo), con las dos
// ubicaciones con signo; las demás ocurrencias (ver la entrada) tienen que estar en el índice de HL7.
// Evidencia: v4/probes-codex/comparison.txt, `primitive-present.json no-filter surplus given[1] deficit given[0]`.
var eoIndexResiduals = map[string]struct{ surplus, deficit string }{
	"probes-codex/primitive-present.json": {surplus: "Patient.name[43].given[1]", deficit: "Patient.name[43].given[0]"},
}

// eoValueExtResiduals son las filas de Primitive_ValueExt de HL7 7.0.8 («The primitive value must have a value or must have
// child extensions»): gofhir no las informa y es del incremento siguiente (§15.3, §15.4). Una vez por versión, también en
// R4B. Cada una cita su sonda:
//
//	probes-r1/primitive-unknown (summary-hl7.txt), primitive-array-unknown, probes-r2/unknown-shadow-null: `_x: {unknown}`
//	  deja el primitivo sin valor ni extension (HL7 da ele-1 y Primitive_ValueExt);
//	primitive-value/pv-empty y pv-array-empty (v4/primitive-value y v7/primitive-value): el objeto vacío de un primitivo;
//	probes-codex/patient-mixed y primitive-present (v4/probes-codex/set-*.json).
var eoValueExtResiduals = map[string][]string{
	"probes-r1/primitive-unknown.json":       {"Patient.birthDate"},
	"probes-r1/primitive-array-unknown.json": {"Patient.name[0].given[0]"},
	"probes-r2/unknown-shadow-null.json":     {"Patient.name[0].given[0]"},
	"primitive-value/pv-empty.json":          {"Patient.birthDate"},
	"primitive-value/pv-array-empty.json":    {"Patient.name[0].given[1]"},
	"probes-codex/patient-mixed.json":        {"Patient.name[12].given[0]", "Patient.name[14].family"},
	"probes-codex/primitive-present.json":    {"Patient.name[38].given[0]", "Patient.name[60].given[0]"},
}

// eoDelta es lo que cambia en el resto de las tuplas, igual en las tres releases, con la razón y su cita.
type eoDelta struct {
	gone, add []string
	why       string
}

// eoDeltas es el delta del resto de las tuplas contra main (clave: «corpus/archivo» o «corpus/archivo|perfil»).
var eoDeltas = map[string]eoDelta{
	// §16.1: con el perfil de valor fijo, main exige que la desconocida `x` no esté («the fixed value the profile requires has
	// none»); HL7 la ignora y solo informa la desconocida (probes-r1/profiled/hl7-*-fixed-and-slice-fixed.json).
	"probes-r1/fixed-and-slice.json|fixed": {
		gone: []string{"error FIXED_VALUE_EXTRA @ Patient.identifier[0].x"},
		why:  "probes-r1/profiled/hl7-<v>-fixed-and-slice-fixed.json: HL7 gives only 'Unrecognized property x'",
	},
	// §16.1: el slicing cerrado y el mínimo del slice se evalúan sin la desconocida
	// (probes-r1/profiled/hl7-*-fixed-and-slice-slice.json: solo la desconocida).
	"probes-r1/fixed-and-slice.json|slice": {
		gone: []string{"error SLICING_CARDINALITY_MIN @ Patient.identifier:test", "error SLICING_NO_MATCH @ Patient.identifier[0]"},
		why:  "probes-r1/profiled/hl7-<v>-fixed-and-slice-slice.json: HL7 gives only 'Unrecognized property x'",
	},
	// §16.1: probe-1 (`name.children().count() = 1`) cuenta los hijos de name sin la desconocida
	// (probes-r1/profiled/hl7-*-invariant-known-unknown-invariant.json: solo la desconocida).
	"probes-r1/invariant-known-unknown.json|invariant": {
		gone: []string{"error CONSTRAINT_FAILED:probe-1 @ Patient"},
		why:  "probes-r1/profiled/hl7-<v>-invariant-known-unknown-invariant.json: HL7 gives only 'Unrecognized property x'",
	},
	// §17.8, medido en HL7 (v10/hl7/hl7-<v>-obj-identifier-unknown-fixed.json): el identificador que queda no tiene system ni
	// value, y falta lo que el perfil fija (Profile_VAL_MissingElement ×2): esos dos errores siguen; el de la desconocida
	// (FIXED_VALUE_EXTRA) desaparece.
	"v10/obj-identifier-unknown.json|fixed": {
		gone: []string{"error FIXED_VALUE_EXTRA @ Patient.identifier[0].x"},
		why:  "v10/hl7/hl7-<v>-obj-identifier-unknown-fixed.json: HL7 gives the unknown, ele-1 and the two missing fixed elements",
	},
	"v10/fixed-array-control.json|fixed": {
		gone: []string{"error FIXED_VALUE_EXTRA @ Patient.identifier[0].x"},
		why:  "v10/hl7/hl7-<v>-fixed-array-control-fixed.json: HL7 gives the unknown, ele-1 and the two missing fixed elements",
	},
	// §17.2: la desconocida `x` con `reference: "#c"` ya no cuenta como referencia al recurso contenido: HL7 informa el
	// huérfano (dom3-unknown, v7/probes-codex-v7/out/hl7-<v>.json: CONTAINED_ORPHAN_DOM3 en Patient.contained[0]).
	// Granularidad anterior a este incremento: gofhir da un dom-3 en el padre (el de dom3-deleted en main) y HL7 uno por
	// recurso en `Patient.contained[n]`; el manifiesto fija los dos lados (el de HL7 es la fila de hl7.json).
	"probes-codex-v7/dom3-unknown.json": {
		add: []string{"error CONSTRAINT_FAILED:dom-3 @ Patient"},
		why: "v7/probes-codex-v7/out/hl7-<v>.json: dom3-unknown CONTAINED_ORPHAN_DOM3 at Patient.contained[0]",
	},
	// §17.8 (probes-r2/profile-discriminator-misshapen): el `period` mal formado deja a name[0] sin contenido; con ele-1 sin la
	// supresión el elemento no es del slice y falta el mínimo, como HL7 (probes-r2/summary-hl7.txt, «Slice 'Patient.name:target':
	// a matching slice is required», Validation_VAL_Profile_Minimum_SLICE; hl7-<v>.json).
	"probes-r2/profile-discriminator-misshapen.json": {
		add: []string{"error SLICING_CARDINALITY_MIN @ Patient.name:target"},
		why: "probes-r2/hl7-<v>.json: HL7 gives Validation_VAL_Profile_Minimum_SLICE for Patient.name:target",
	},
	// Con la desconocida quitada, el padre pierde lo que ella le daba y las invariantes que leen sus hijos fallan, como en HL7: las
	// cinco entradas, en las tres releases, una vez cada una (HL7 7.0.8, probes-r1/summary-hl7.txt y probes-r2/summary-hl7.txt).
	// bdl-5 en la entrada con el recurso cuyo único contenido era la desconocida: probes-r1/summary-hl7.txt:21,157,306 (bundle).
	"probes-r1/bundle.json": {
		add: []string{"error CONSTRAINT_FAILED:bdl-5 @ Bundle.entry[1]"},
		why: "probes-r1/summary-hl7.txt:21,157,306: HL7 gives bdl-5 at Bundle.entry[1]",
	},
	// probes-r2/summary-hl7.txt:7,255,525 (bundle-invalid)
	"probes-r2/bundle-invalid.json": {
		add: []string{"error CONSTRAINT_FAILED:bdl-5 @ Bundle.entry[1]"},
		why: "probes-r2/summary-hl7.txt:7,255,525: HL7 gives bdl-5 at Bundle.entry[1]",
	},
	// probes-r2/summary-hl7.txt:40,292,560 (extension-nested-unknown): ext-1 en la extensión que queda sin hijos ni valor
	"probes-r2/extension-nested-unknown.json": {
		add: []string{"error CONSTRAINT_FAILED:ext-1 @ Patient.extension[0]"},
		why: "probes-r2/summary-hl7.txt:40,292,560: HL7 gives ext-1 at Patient.extension[0]",
	},
	// probes-r2/summary-hl7.txt:203,466,728 (parameters-invalid)
	"probes-r2/parameters-invalid.json": {
		add: []string{"error CONSTRAINT_FAILED:inv-1 @ Parameters.parameter[1]"},
		why: "probes-r2/summary-hl7.txt:203,466,728: HL7 gives inv-1 at Parameters.parameter[1]",
	},
	// probes-r2/summary-hl7.txt:247,516,772 (unknown-wrapped-renumbered)
	"probes-r2/unknown-wrapped-renumbered.json": {
		add: []string{"error CONSTRAINT_FAILED:pat-1 @ Patient.contact[0]"},
		why: "probes-r2/summary-hl7.txt:247,516,772: HL7 gives pat-1 at Patient.contact[0]",
	},
	// Pruebas de control que deben seguir fallando (§17.8, §18.5): sin delta; su expectativa de HL7 está en v10/hl7/.
	"v10/closed-slice-control.json|slice":  {why: "control: closed slicing still fails (HL7 v10/hl7/hl7-<v>-closed-slice-control-slice.json)"},
	"v10/invariant-control.json|invariant": {why: "control: probe-1 still fails (HL7 v10/hl7/hl7-<v>-invariant-control-invariant.json)"},
	"v10/unknown-twins.json|pattern":       {why: "control: the pattern still fails (HL7 v10/hl7/hl7-<v>-unknown-twins-pattern.json)"},
}

func eoCase(e eoEntry) string {
	k := e.corpus + "/" + e.file
	if e.profile != "" {
		k += "|" + e.profile
	}
	return k
}

func TestEle1UnknownOnlyManifest(t *testing.T) {
	hl7 := eoLoadHL7(t)
	base := eoBaseline(t)
	for _, e := range eoEntries(t) {
		t.Run(e.key, func(t *testing.T) {
			h := hl7[e.key]
			b, ok := base[e.key]
			if !ok {
				t.Fatalf("main-baseline.json has no row for %s", e.key)
			}
			got := eoTuples(eoRun(t, e))
			gotEle1, gotRest := eoSplit(got)
			baseEle1, baseRest := eoSplit(b)

			// El estado de HL7 es explícito: una fila vacía marcada como éxito no vale.
			switch {
			case eoHL7Crash[e.corpus+"/"+e.file]:
				if h.Status != "crash" {
					t.Fatalf("%s is declared a HL7 crash but the status is %q", e.key, h.Status)
				}
			case h.Status != "ok" || len(h.Issues) == 0:
				t.Fatalf("%s: HL7 status %q with %d issues is not a measurement", e.key, h.Status, len(h.Issues))
			}

			// Todo ele-1 es de severidad error (HL7: error); fatal o warning fallan.
			for _, tu := range gotEle1 {
				if !strings.HasPrefix(tu, "error ") {
					t.Errorf("ele-1 is not an error: %s", tu)
				}
			}

			// (3) El resto: línea base de main − gone + add.
			d := eoDeltas[eoCase(e)]
			wantRest, missing := eoSubtract(baseRest, d.gone)
			if len(missing) > 0 {
				t.Fatalf("the manifest's gone entries are not in main's baseline for %s: %v", e.key, missing)
			}
			wantRest = append(wantRest, d.add...)
			slices.Sort(wantRest)
			if !slices.Equal(gotRest, wantRest) {
				gone, added := diffMultiset(wantRest, gotRest)
				t.Errorf("the issues other than ele-1 are not main's baseline minus gone plus add (%s):\n  missing: %v\n  unexpected: %v", d.why, gone, added)
			}

			if h.Status == "crash" {
				// Sin salida de HL7: quitar la supresión solo agrega ele-1.
				if _, lost := eoSubtract(gotEle1, baseEle1); len(lost) > 0 {
					t.Errorf("ele-1 of main that disappeared on a HL7 crash row: %v", lost)
				}
				return
			}

			// (1) ele-1 contra HL7.
			surplus, deficit := eoMatch(eoEle1Locs(got), eoHL7Rows(h, eoFamEle1))
			var wantSurplus, wantDeficit []string
			if r, ok := eoIndexResiduals[e.corpus+"/"+e.file]; ok {
				n := 1
				if e.version == "4.3.0" {
					n = 2 // R4B informa ele-1 dos veces (el texto de R4 y el de R5)
				}
				for range n {
					wantSurplus = append(wantSurplus, r.surplus)
					wantDeficit = append(wantDeficit, r.deficit)
				}
			}
			if !slices.Equal(surplus, wantSurplus) || !slices.Equal(deficit, wantDeficit) {
				t.Errorf("ele-1 differs from HL7 7.0.8:\n  gofhir has, HL7 does not: %v (declared residual %v)\n  HL7 has, gofhir does not: %v (declared residual %v)",
					surplus, wantSurplus, deficit, wantDeficit)
			}

			// (2) Primitive_ValueExt: exactamente la lista de residuos.
			wantVE := slices.Clone(eoValueExtResiduals[e.corpus+"/"+e.file])
			slices.Sort(wantVE)
			if gotVE := eoHL7Rows(h, eoFamValueExt); !slices.Equal(gotVE, wantVE) {
				t.Errorf("Primitive_ValueExt rows of HL7 %v are not the declared residuals %v", gotVE, wantVE)
			}
		})
	}
}

// diffMultiset devuelve lo que falta en got respecto de want y lo que sobra.
func diffMultiset(want, got []string) (missing, extra []string) {
	missing, _ = eoSubtract(want, got)
	extra, _ = eoSubtract(got, want)
	return missing, extra
}

// TestEle1UnknownOnlyManifestCoverage: el manifiesto tiene una fila por caso × versión × perfil de cada corpus, y no sobra
// ninguna residuo declarado (un residuo cuya entrada no existe, o que HL7 ya no informa, falla).
func TestEle1UnknownOnlyManifestCoverage(t *testing.T) {
	hl7 := eoLoadHL7(t)
	counts := map[string]int{}
	for _, e := range eoEntries(t) {
		counts[e.corpus]++
	}
	// archivos de entrada × 3 releases (+ las corridas con perfil, que son filas aparte: cuatro de probes-r1 y cinco de v10);
	// probes-codex-r3: obs y params solo en R4; profile (con p-code) en R4, R4B y R5.
	want := map[string]int{
		"probes": 6 * 3, "probes-r1": 36*3 + 4*3, "probes-r1-extra": 2 * 3, "probes-r2": 55 * 3,
		"probes-codex": 6 * 3, "probes-codex-r3": 2 + 3, "primitive-value": 5 * 3, "probes-codex-v7": 2 * 3, "v10": 5 * 3,
	}
	for c, n := range want {
		if counts[c] != n {
			t.Errorf("corpus %s has %d rows, want %d", c, counts[c], n)
		}
	}
	for k := range eoIndexResiduals {
		for _, v := range orderVersions {
			if _, ok := hl7[v+"|"+k]; !ok {
				t.Errorf("residual %s has no HL7 row for %s", k, v)
			}
		}
	}
	for k := range eoValueExtResiduals {
		for _, v := range orderVersions {
			if _, ok := hl7[v+"|"+k]; !ok {
				t.Errorf("residual %s has no HL7 row for %s", k, v)
			}
		}
	}
	// Todos los residuos de ValueExt de HL7 están declarados.
	for _, e := range eoEntries(t) {
		if len(eoHL7Rows(hl7[e.key], eoFamValueExt)) > 0 {
			if _, ok := eoValueExtResiduals[e.corpus+"/"+e.file]; !ok {
				t.Errorf("HL7 reports Primitive_ValueExt in %s and it is not a declared residual", e.key)
			}
		}
	}
}

// TestEle1UnknownOnlyClosingCount: la cuenta del cierre (§19.2), medida. Cuántas filas de ele-1 (entrada × versión × perfil)
// difieren de HL7 en main y en el candidato, con los criterios del manifiesto. Las que quedan en el candidato tienen que ser
// exactamente las de las entradas con residuo de índice declarado; las entradas que hacen caer a HL7 no se comparan.
func TestEle1UnknownOnlyClosingCount(t *testing.T) {
	hl7 := eoLoadHL7(t)
	base := eoBaseline(t)
	mainDiff, candDiff, resolved := 0, 0, 0
	var unexpected []string
	for _, e := range eoEntries(t) {
		h := hl7[e.key]
		if h.Status != "ok" {
			continue
		}
		want := eoHL7Rows(h, eoFamEle1)
		baseEle1, _ := eoSplit(base[e.key])
		s, d := eoMatch(eoEle1Locs(baseEle1), want)
		inMain := len(s)+len(d) > 0
		s, d = eoMatch(eoEle1Locs(eoTuples(eoRun(t, e))), want)
		inCand := len(s)+len(d) > 0
		if inMain {
			mainDiff++
		}
		if inCand {
			candDiff++
			if _, ok := eoIndexResiduals[e.corpus+"/"+e.file]; !ok {
				unexpected = append(unexpected, e.key)
			}
		}
		if inMain && !inCand {
			resolved++
		}
	}
	t.Logf("ele-1 rows (entry × version × profile) that differ from HL7: main %d, candidate %d; resolved %d",
		mainDiff, candDiff, resolved)
	if mainDiff == 0 {
		t.Fatal("main must differ from HL7 in ele-1 somewhere: the baseline is wrong")
	}
	if len(unexpected) > 0 {
		t.Errorf("candidate rows differing from HL7 without a declared residual: %v", unexpected)
	}
}
