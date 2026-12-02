package validator

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
)

// Plan docs/plans/2026-12-02-json-bom.md (v3).
//
// RFC 8259 §8.1: un parser puede ignorar un BOM de UTF-8 (EF BB BF) al inicio del texto. §2: fuera de un string, solo
// son válidos los espacios (tab, LF, CR, espacio) entre tokens, así que un U+FEFF en cualquier otra posición no es
// JSON; dentro de un string es un carácter más. La codificación es UTF-8 (json.html, R4 §2.6.2, R5 §2.1.6.4).
//
// Los esperados salen de HL7 7.0.8 (docs/plans/evidence/2026-12-02-json-bom/tests/hl7-<v>.json, que arma summarize.py
// en testdata/json_bom/expected.json) y de la RFC, nunca de correr gofhir. Las diferencias con HL7 están declaradas
// una por una en bjDeliberate y bjKnown.

const bjDir = "testdata/json_bom"

// Con BOM al inicio: se ignora sin informar nada (plan §1.1), y los errores son los de HL7.
var bjLeading = []string{
	"bom-start", "bom-start-error", "bom-multiline-error", "bom-then-ws", "bom-bundle",
	"bom-invalid-utf8", "bom-duplicate", "bom-shape-array",
}

// bjMetamorphicOnly solo valen por la relación metamórfica contra HL7 (plan §4, ronda 2, hallazgo A).
var bjMetamorphicOnly = []string{"bom-shape"}

// Un U+FEFF fuera de un string y que no es el byte 0 es JSON inválido (RFC 8259 §2). HL7 lo acepta: diferencia
// deliberada (plan §1.2).
var bjOutsideString = []string{"ws-then-bom", "double-bom", "bom-between-tokens", "bom-in-middle-ws", "bom-at-end"}

// Dentro de un string conserva U+FEFF y falla su regla (plan §1.2). HL7 los acepta porque quita todos los U+FEFF.
var bjInString = map[string]irIssue{
	"bom-in-code":     {Kind: "binding", Expression: "Patient.gender"},
	"bom-in-code-end": {Kind: "binding", Expression: "Patient.gender"},
	"bom-in-id":       {Kind: "format", Expression: "Patient.id"},
	"bom-in-name":     {Kind: "unknown", Expression: "Patient"},
}

// bjDeliberate aplica al esperado de HL7 las diferencias deliberadas.
func bjDeliberate(name string, want []irIssue) []irIssue {
	if slices.Contains(bjOutsideString, name) {
		return []irIssue{{Kind: "invalid-json"}}
	}
	if e, ok := bjInString[name]; ok {
		return []irIssue{e}
	}
	return want
}

// bjKnown son divergencias previas con HL7 que no tienen que ver con el BOM, una por entrada.
var bjKnown = map[string][]struct{ item, reason string }{
	"bom-shape":    {{"binding @ Patient.gender", bjShapeReason}},
	"no-bom-shape": {{"binding @ Patient.gender", bjShapeReason}},
}

const bjShapeReason = "HL7 valida además el binding del número 1 como código; gofhir descarta el valor mal formado (previa, igual con y sin BOM)"

// bjErrors son los errores de gofhir que se comparan con HL7: las mismas clases que #221 y #222. El texto de un
// «Invalid JSON» no tiene expresión.
func bjErrors(res *issue.Result) []irIssue {
	out := iuErrors(res)
	for i := range out {
		if out[i].Kind == "invalid-json" {
			out[i].Expression = ""
		}
	}
	return out
}

func bjLoad(t *testing.T) (expected map[string]map[string][]irIssue, files []string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(bjDir, "expected.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &expected); err != nil {
		t.Fatal(err)
	}
	files, err = filepath.Glob(filepath.Join(bjDir, "cases", "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no cases in %s: %v", bjDir, err)
	}
	// Cada caso tiene su esperado, y cada esperado su caso, en R4, R4B y R5: 32 de las sondas.
	if len(files) != 32 || len(expected) != 32 {
		t.Fatalf("%d cases, %d expected entries, want 32 and 32", len(files), len(expected))
	}
	return expected, files
}

var bomBytes = []byte{0xEF, 0xBB, 0xBF}

func TestJSONBOMMatchesHL7(t *testing.T) {
	expected, files := bjLoad(t)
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
				w := bjDeliberate(name, slices.Clone(want))
				keys := irKeys(iuComparedOnly(w))
				for _, k := range bjKnown[name] {
					i := slices.Index(keys, k.item)
					if i < 0 {
						t.Fatalf("known divergence %q is not in HL7's output any more: drop it from bjKnown", k.item)
					}
					keys = slices.Delete(keys, i, i+1)
				}
				if g := irKeys(bjErrors(res)); !slices.Equal(g, keys) {
					t.Errorf("errors differ from the expected\n got: %q\nwant: %q", g, keys)
				}
			})
		}
	}
}

// Relación metamórfica (RFC 8259 §8.1): con el BOM inicial, los issues son idénticos (mensaje, severidad, expresión,
// ubicación, ID) a los del mismo texto sin él. HL7 da la misma columna con y sin BOM.
func TestJSONBOMMetamorphic(t *testing.T) {
	names := append(slices.Clone(bjLeading), bjMetamorphicOnly...)
	for _, version := range crVersions {
		v := crValidator(t, version)
		for _, name := range names {
			t.Run(version+"/"+name, func(t *testing.T) {
				body, err := os.ReadFile(filepath.Join(bjDir, "cases", name+".json"))
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.HasPrefix(body, bomBytes) {
					t.Fatalf("%s does not start with a BOM", name)
				}
				with, err := v.Validate(context.Background(), body)
				if err != nil {
					t.Fatal(err)
				}
				without, err := v.Validate(context.Background(), body[len(bomBytes):])
				if err != nil {
					t.Fatal(err)
				}
				if len(without.Issues) == 0 {
					t.Fatalf("the baseline gave no issues at all")
				}
				if !reflect.DeepEqual(with.Issues, without.Issues) {
					t.Errorf("issues differ with and without the BOM\n with: %s\nwithout: %s", bjDump(with), bjDump(without))
				}
			})
		}
	}
}

func bjDump(res *issue.Result) string {
	var b strings.Builder
	for _, is := range res.Issues {
		loc := "-"
		if is.Location != nil {
			loc = strconv.Itoa(is.Location.Line) + ":" + strconv.Itoa(is.Location.Column)
		}
		b.WriteString("\n  " + string(is.Severity) + " " + is.MessageID + " " + strings.Join(is.Expression, ",") + " @" + loc + " " + is.Diagnostics)
	}
	return b.String()
}

// Validate no modifica el arreglo del llamador (plan §2.2): quitar el BOM es un subslice, no una copia ni una
// escritura.
func TestJSONBOMDoesNotModifyTheCallersSlice(t *testing.T) {
	for _, name := range append(slices.Clone(bjLeading), "bom-shape", "ws-then-bom", "double-bom") {
		body, err := os.ReadFile(filepath.Join(bjDir, "cases", name+".json"))
		if err != nil {
			t.Fatal(err)
		}
		orig := bytes.Clone(body)
		for _, version := range crVersions {
			if _, err := crValidator(t, version).Validate(context.Background(), body); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(body, orig) {
				t.Fatalf("%s, %s: Validate modified the caller's slice", name, version)
			}
		}
	}
}

// Stats.ResourceSize es el tamaño de la entrada tal como llegó, BOM incluido (pkg/issue/issue.go: «size of the input
// in bytes»), no el del texto sin él (plan §2.2, ronda 1, hallazgo 4).
func TestJSONBOMResourceSizeCountsTheBOM(t *testing.T) {
	for _, name := range []string{"bom-start", "bom-multiline-error", "bom-bundle"} {
		body, err := os.ReadFile(filepath.Join(bjDir, "cases", name+".json"))
		if err != nil {
			t.Fatal(err)
		}
		for _, version := range crVersions {
			v := crValidator(t, version)
			with, err := v.Validate(context.Background(), body)
			if err != nil {
				t.Fatal(err)
			}
			without, err := v.Validate(context.Background(), body[len(bomBytes):])
			if err != nil {
				t.Fatal(err)
			}
			if with.Stats.ResourceSize != len(body) {
				t.Errorf("%s, %s: ResourceSize %d, want %d (the input with its BOM)", name, version, with.Stats.ResourceSize, len(body))
			}
			if with.Stats.ResourceSize != without.Stats.ResourceSize+len(bomBytes) {
				t.Errorf("%s, %s: ResourceSize %d, want %d more than without the BOM (%d)", name, version, with.Stats.ResourceSize, len(bomBytes), without.Stats.ResourceSize)
			}
		}
	}
}
