package validator

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
)

// Plan docs/plans/2026-12-10-ele1-unknown-only.md (v10), paso 5: pruebas antes del código. El manifiesto de delta está en
// ele1_unknown_only_manifest_test.go; aquí están las demás (extensión, perfiles, coordenadas de la sombra, dom-3, permutación de
// claves y las dos pruebas de la API vieja que cruzan paquetes están en pkg/structural y pkg/constraint).

// Una extensión (o modifierExtension) con solo desconocidas (§16.8): junto a ele-1 se conservan ext-1 y los diagnósticos de url.
// HL7 7.0.8 (probes-r1/summary-hl7.txt, extension-no-url y modifier-no-url, R4, R4B y R5) da la propiedad desconocida, ele-1,
// ext-1, Extension_EXT_Url_NotFound y el mínimo de Extension.url. Los IDs de gofhir son EXTENSION_NO_URL y CARDINALITY_MIN.
func TestUnknownOnlyExtensionKeepsExt1AndUrlDiagnostics(t *testing.T) {
	for _, version := range orderVersions {
		for _, tt := range []struct{ file, owner string }{
			{"probes-r1/extension-no-url.json", "Patient.extension[0]"},
			{"probes-r1/modifier-no-url.json", "Patient.modifierExtension[0]"},
		} {
			t.Run(version+"/"+tt.file, func(t *testing.T) {
				e := eoEntry{key: version + "|" + tt.file, version: version, corpus: "probes-r1", file: strings.TrimPrefix(tt.file, "probes-r1/")}
				got := eoTuples(eoRun(t, e))
				ele1 := 1
				if version == "4.3.0" {
					ele1 = 2 // R4B: los dos textos de la invariante
				}
				want := make([]string, 0, ele1+5)
				for range ele1 {
					want = append(want, "error "+eoEle1+" @ "+tt.owner)
				}
				want = append(want,
					"error CONSTRAINT_FAILED:ext-1 @ "+tt.owner,
					"error EXTENSION_NO_URL @ "+tt.owner,
					"error CARDINALITY_MIN @ "+tt.owner+".url",
					"error STRUCTURE_UNKNOWN_ELEMENT @ "+tt.owner+".x key=x",
					"warning CONSTRAINT_FAILED:dom-6 @ Patient",
				)
				slices.Sort(want)
				if !slices.Equal(got, want) {
					g, w := diffMultiset(want, got)
					t.Errorf("issues differ from HL7 7.0.8\n missing: %q\n unexpected: %q", g, w)
				}
			})
		}
	}
}

// Los pruebas de control de perfil (§16.1, §17.8, §18.5): lo que tiene que desaparecer y lo que tiene que seguir fallando con el perfil
// cargado. Los esperados salen de HL7 7.0.8: probes-r1/profiled/hl7-*.json (la desconocida sola, más dom-6) y
// v10/hl7/hl7-*.json (medidos antes de escribir la prueba): el perfil no se aplica a lo que HL7 ignora.
func TestProfileControlsOverUnknownProperties(t *testing.T) {
	type control struct {
		file, profile string
		// gone: errores de main que desaparecen (HL7 no los da). stay: errores que siguen (HL7 los da).
		gone, stay []string
		// hl7: lo que HL7 da y ancla lo que se exige, «texto» que tiene que estar en una fila de HL7 de la entrada
		hl7 []string
	}
	for _, c := range []control{
		// HL7 da solo la desconocida: el valor fijo, el slicing cerrado y probe-1 no cuentan la desconocida
		{"probes-r1/fixed-and-slice.json", "fixed", []string{"FIXED_VALUE_EXTRA"}, nil, []string{"Unrecognized property 'x'"}},
		{"probes-r1/fixed-and-slice.json", "slice", []string{"SLICING_NO_MATCH", "SLICING_CARDINALITY_MIN"}, nil, []string{"Unrecognized property 'x'"}},
		{"probes-r1/invariant-known-unknown.json", "invariant", []string{"CONSTRAINT_FAILED:probe-1"}, nil, []string{"Unrecognized property 'x'"}},
		// el patrón ya coincidía: control negativo, sin cambio
		{"probes-r1/pattern-known-unknown.json", "pattern", nil, nil, []string{"Unrecognized property 'x'"}},
		// pruebas de control que tienen que seguir fallando con el perfil cargado
		{"v10/obj-identifier-unknown.json", "fixed", []string{"FIXED_VALUE_EXTRA"}, []string{"FIXED_VALUE_MISSING @ Patient.identifier[0].system", "FIXED_VALUE_MISSING @ Patient.identifier[0].value"},
			[]string{"Missing element 'system' - required by fixed value", "Missing element 'value' - required by fixed value"}},
		{"v10/fixed-array-control.json", "fixed", []string{"FIXED_VALUE_EXTRA"}, []string{"FIXED_VALUE_MISSING @ Patient.identifier[0].system", "FIXED_VALUE_MISSING @ Patient.identifier[0].value"},
			[]string{"Missing element 'system' - required by fixed value", "Missing element 'value' - required by fixed value"}},
		{"v10/closed-slice-control.json", "slice", nil, []string{"SLICING_NO_MATCH @ Patient.identifier[0]", "SLICING_CARDINALITY_MIN @ Patient.identifier:test"},
			[]string{"does not match any known slice", "a matching slice is required, but not found"}},
		{"v10/invariant-control.json", "invariant", nil, []string{"CONSTRAINT_FAILED:probe-1 @ Patient"}, []string{"Constraint failed: probe-1"}},
		{"v10/unknown-twins.json", "pattern", nil, []string{"FIXED_VALUE_MISMATCH @ Patient.name[0].family"}, []string{"is fixed to 'Smith' in the profile"}},
	} {
		for _, version := range orderVersions {
			t.Run(version+"/"+c.file+"|"+c.profile, func(t *testing.T) {
				corpus, file, _ := strings.Cut(c.file, "/")
				e := eoEntry{key: version + "|" + c.file + "|" + c.profile, version: version, corpus: corpus, file: file, profile: c.profile}
				h, ok := eoLoadHL7(t)[e.key]
				if !ok || h.Status != "ok" {
					t.Fatalf("no HL7 measurement for %s", e.key)
				}
				for _, text := range c.hl7 {
					found := false
					for _, r := range h.Issues {
						found = found || strings.Contains(r[4], text)
					}
					if !found {
						t.Fatalf("HL7 7.0.8 does not report %q in %s: the control is not anchored", text, e.key)
					}
				}
				got := eoTuples(eoRun(t, e))
				has := func(frag string) bool {
					return slices.ContainsFunc(got, func(tu string) bool { return strings.Contains(tu, " "+frag) })
				}
				for _, g := range c.gone {
					if has(g) {
						t.Errorf("%s is still reported: HL7 ignores the unknown property and gives no such error", g)
					}
				}
				for _, s := range c.stay {
					if !has(s) {
						t.Errorf("%s is not reported: the profile still fails without the unknown property (HL7 reports it)", s)
					}
				}
			})
		}
	}
}

// pat-name-given (unknown_key_resolver): el objeto solo con una desconocida da ele-1 una vez por texto de la invariante: R4 y R5
// el texto de siempre, R4B los dos (HL7 7.0.8, evidence/2026-12-10-ele1-unknown-only/probes: «'All FHIR elements must have a
// @value or children'» y «… unless an empty Parameters resource»), cada uno una vez.
func TestUnknownKeyResolverEle1Texts(t *testing.T) {
	const plain = "All FHIR elements must have a @value or children"
	const parameters = "All FHIR elements must have a @value or children unless an empty Parameters resource"
	for _, tt := range []struct {
		version string
		texts   []string
	}{
		{"4.0.1", []string{plain}},
		{"4.3.0", []string{parameters, plain}},
		{"5.0.0", []string{plain}},
	} {
		t.Run(tt.version, func(t *testing.T) {
			v := orderValidator(t, tt.version)
			res, err := v.Validate(context.Background(), []byte(`{"resourceType":"Patient","name":[{"name.given":["a"]}]}`))
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, is := range res.Issues {
				if strings.Contains(is.Diagnostics, "Constraint failed: ele-1:") {
					if strings.Join(is.Expression, ",") != "Patient.name[0]" || is.Severity != issue.SeverityError {
						t.Errorf("ele-1 at %v with severity %s", is.Expression, is.Severity)
					}
					got = append(got, strings.TrimSuffix(strings.TrimPrefix(is.Diagnostics, "Constraint failed: ele-1: '"), "' (defined in http://hl7.org/fhir/StructureDefinition/Element)"))
				}
			}
			// Multiconjuntos ordenados: el orden de los textos no se afirma
			slices.Sort(got)
			want := slices.Sorted(slices.Values(tt.texts))
			if !slices.Equal(got, want) {
				t.Errorf("ele-1 texts %q, want %q (each once)", got, want)
			}
		})
	}
}

// La sombra de un primitivo repetido (§17.6, §16.6): tres coordenadas por separado, cada una con su prueba.
//
//  1. La expresión cruda de gofhir lleva el índice del ítem de la sombra, tal como se escribió (Patient.name[0]._given[1].x).
//  2. La ubicación es la de la clave literal en la fuente: línea y columna justo después del cierre de comillas de `"x"`
//     (pkg/location, la convención de gofhir).
//  3. La ubicación con la que se compara con HL7 es la del primitivo, sin el índice del ítem ni el guion bajo
//     (Patient.name[0].given): la fila «Unrecognized property 'x'» de HL7 7.0.8 (probes-r2/summary-hl7.txt).
func TestUnknownShadowCoordinates(t *testing.T) {
	shadow := regexp.MustCompile(`\._(\w+)\[\d+\]\.(\w+)$`)
	for _, tt := range []struct {
		file, expr string
	}{
		// unknown-shadow-aligned: el ítem 0 de _given trae la desconocida
		{"unknown-shadow-aligned", "Patient.name[0]._given[0].x"},
		// unknown-shadow-after-drop: given[0] ({}) se quita y renumera; la expresión sigue en la ruta como se escribió
		{"unknown-shadow-after-drop", "Patient.name[0]._given[1].x"},
	} {
		for _, version := range orderVersions {
			t.Run(version+"/"+tt.file, func(t *testing.T) {
				e := eoEntry{key: version + "|probes-r2/" + tt.file + ".json", version: version, corpus: "probes-r2", file: tt.file + ".json"}
				res := eoRunResult(t, e)
				var found *issue.Issue
				n := 0
				for i, is := range res.Issues {
					if is.MessageID == string(issue.DiagStructureUnknownElement) {
						found = &res.Issues[i]
						n++
					}
				}
				if n != 1 {
					t.Fatalf("%d unknown-element issues, want one", n)
				}
				if got := strings.Join(found.Expression, ","); got != tt.expr {
					t.Errorf("raw expression %q, want %q", got, tt.expr)
				}
				if found.Location == nil {
					t.Fatal("no location")
				}
				at := fmt.Sprintf("%d:%d", found.Location.Line, found.Location.Column)
				if !csKeyBefore(t, eoRead(t, e), at, "x") {
					t.Errorf("location %s is not just after the key \"x\" in the source", at)
				}
				cmp := shadow.ReplaceAllString(tt.expr, ".$1")
				h := eoLoadHL7(t)[e.key]
				found7 := false
				for _, r := range h.Issues {
					found7 = found7 || (r[3] == cmp && r[4] == "Unrecognized property 'x'")
				}
				if !found7 {
					t.Errorf("HL7 7.0.8 has no `Unrecognized property 'x'` at %s: the comparison location is wrong", cmp)
				}
			})
		}
	}
	// unknown-shadow-dropped-array-item: la desconocida está bajo el ítem que se quita (no se alcanza): ni se informa ni se
	// quita; HL7 solo informa el error de forma (probes-r2/summary-hl7.txt)
	for _, version := range orderVersions {
		t.Run(version+"/unknown-shadow-dropped-array-item", func(t *testing.T) {
			e := eoEntry{key: version + "|probes-r2/unknown-shadow-dropped-array-item.json", version: version, corpus: "probes-r2", file: "unknown-shadow-dropped-array-item.json"}
			for _, is := range eoRunResult(t, e).Issues {
				if is.MessageID == string(issue.DiagStructureUnknownElement) {
					t.Errorf("an unknown under a dropped item is reported: %v", is.Expression)
				}
			}
		})
	}
}

// eoRunResult es eoRun con el resultado completo.
func eoRunResult(t *testing.T, e eoEntry) *issue.Result {
	t.Helper()
	res := &issue.Result{Issues: eoRun(t, e)}
	return res
}

// dom-3 (§16.2, §17.2): la desconocida con `reference: "#c"` ya no cuenta como referencia al recurso contenido. HL7 7.0.8
// informa el huérfano en Patient.contained[0] en las dos sondas (v7/probes-codex-v7/out/hl7-*.json); gofhir da un dom-3 en el
// padre, la granularidad de siempre (anterior a este incremento, no se cierra aquí): el manifiesto fija los dos lados.
func TestOrphanContainedAfterTheUnknownIsRemoved(t *testing.T) {
	for _, version := range orderVersions {
		for _, file := range []string{"dom3-deleted.json", "dom3-unknown.json"} {
			t.Run(version+"/"+file, func(t *testing.T) {
				e := eoEntry{key: version + "|probes-codex-v7/" + file, version: version, corpus: "probes-codex-v7", file: file}
				h := eoLoadHL7(t)[e.key]
				orphan := 0
				for _, r := range h.Issues {
					if r[3] == "Patient.contained[0]" && strings.Contains(r[4], "is not referenced to from elsewhere") {
						orphan++
					}
				}
				if orphan != 1 {
					t.Fatalf("HL7 reports %d orphans, want one at Patient.contained[0]", orphan)
				}
				got := eoTuples(eoRun(t, e))
				if n := countOf(got, "error CONSTRAINT_FAILED:dom-3 @ Patient"); n != 1 {
					t.Errorf("dom-3 at Patient %d times, want once: %q", n, got)
				}
			})
		}
	}
}

func countOf(xs []string, x string) int {
	n := 0
	for _, y := range xs {
		if y == x {
			n++
		}
	}
	return n
}

// La permutación de las claves no cambia el multiconjunto de issues (§15.5, variante metamórfica de cada caso): las entradas del
// manifiesto reescritas con las claves de cada objeto en orden alfabético dan las mismas tuplas que como se escribieron. Las
// coordenadas cambian con el archivo; las tuplas, no.
func TestEle1UnknownOnlyPermutedKeysGiveTheSameIssues(t *testing.T) {
	for _, e := range eoEntries(t) {
		if e.profile != "" || e.version != "4.0.1" {
			continue
		}
		t.Run(e.key, func(t *testing.T) {
			src := eoRead(t, e)
			dec := json.NewDecoder(bytes.NewReader(src))
			dec.UseNumber()
			var root any
			if err := dec.Decode(&root); err != nil {
				t.Skip("not a JSON document")
			}
			sorted, err := json.Marshal(root) // los objetos salen con las claves en orden alfabético
			if err != nil {
				t.Fatal(err)
			}
			v := eoValidator(t, e)
			a, err := v.Validate(context.Background(), src)
			if err != nil {
				t.Fatal(err)
			}
			b, err := v.Validate(context.Background(), sorted)
			if err != nil {
				t.Fatal(err)
			}
			if x, y := eoTuples(a.Issues), eoTuples(b.Issues); !slices.Equal(x, y) {
				g, w := diffMultiset(x, y)
				t.Errorf("permuting the keys changes the issues\n only as written: %q\n only permuted: %q", g, w)
			}
		})
	}
}
