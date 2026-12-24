package validator

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// Generador de testdata/choice_selection/main-baseline.json (plan docs/plans/2026-12-20-choice-variant-selection.md, v4, §3).
//
// El archivo es una LÍNEA BASE DE REGRESIÓN, NO UN ORÁCULO: congela las tuplas (severidad, ID con la clave de la
// invariante, expresión) de todos los issues, advertencias incluidas y con su multiplicidad, que gofhir en main (d3a6530f, antes de esta pieza) informa para cada sonda y versión, tal como
// los informa, con sus diferencias previas con HL7 incluidas (por ejemplo bdl-15, que HL7 no da, o la falta de RES_ID_Missing).
// Lo que HL7 dice vive en summary-hl7.txt; TestChoiceSelection solo exige que, después de la pieza, el resultado sea la
// línea base menos lo que desaparece más lo que aparece (cada cambio con su línea de summary-hl7.txt), y nada más.
//
// Solo se regenera contra main, sin los cambios de esta pieza en el código de producción:
//
//	CHOICE_BASELINE=write go test ./pkg/validator/ -run TestChoiceSelectionBaseline -count=1
func TestChoiceSelectionBaseline(t *testing.T) {
	if os.Getenv("CHOICE_BASELINE") != "write" {
		t.Skip("generador de la línea base: CHOICE_BASELINE=write")
	}
	out := map[string]map[string][]string{}
	for _, version := range orderVersions {
		v := orderValidator(t, version, csDefs(t, version)...)
		out[version] = map[string][]string{}
		for _, c := range csCases {
			src, err := os.ReadFile(filepath.Join(csDir, c.file+".json"))
			if err != nil {
				t.Fatal(err)
			}
			res, err := v.Validate(context.Background(), src)
			if err != nil {
				t.Fatal(err)
			}
			errs := make([]string, 0, len(res.Issues))
			for _, is := range res.Issues {
				errs = append(errs, csTuple(is))
			}
			slices.Sort(errs)
			out[version][c.file] = errs
		}
	}
	b, err := json.MarshalIndent(out, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csDir, "main-baseline.json"), append(b, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}
