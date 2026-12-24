package structural

// ESTE ARCHIVO NO COMPILA hasta el paso 6 del plan: usa la variable de paquete encodeTwin, que el paso 6 agrega.
// Se supone la firma `var encodeTwin = func(root map[string]any) ([]byte, error)`, la codificación del gemelo exacto
// que hoy hace edits.apply (normalize.go, enc.Encode(root)); si el paso 6 le da otra, se ajusta la línea de inyección
// (csFailTwin) y nada más.

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/issue"
)

// Plan docs/plans/2026-12-20-choice-variant-selection.md (v4), §4, §9.2 y §10.3: si las ediciones no se aplican (la codificación del
// gemelo exacto falla), Normalize deja la entrada intacta y la salida es la de main:
//   - el mapa y los bytes son los de la entrada (la edición del gemelo va primero y la del modelo después; nada se publica a
//     medias);
//   - los diagnósticos y los metadatos son los del recorrido de hoy sobre los datos como se escribieron, perdedoras incluidas,
//     sin ningún descarte por clave (el diagnóstico agregado sale después, de ValidateData).
//
// Los esperados de «main» están medidos ahí con la edición sin poder confirmarse (la misma fuente con un JSON del gemelo que no
// decodifica: edits.apply no puede emparejar los objetos y deja todo como se escribió), el 20-12-2026.

// csFailTwin hace que la codificación del gemelo falle mientras dura el test.
func csFailTwin(t *testing.T) {
	t.Helper()
	old := encodeTwin
	encodeTwin = func(map[string]any) ([]byte, error) { return nil, errors.New("injected twin encoder failure") }
	t.Cleanup(func() { encodeTwin = old })
}

func TestNormalizeRollsBackWhenTheTwinCannotBeEncoded(t *testing.T) {
	const obs = `{"resourceType":"Observation","status":"final","code":{"text":"x"},`
	for _, tt := range []struct {
		name, src string
		// owner es el objeto, desde la raíz, cuyos metadatos se miden
		owner []any
		// legacy son los issues de Normalize en main, «ID expresión»
		legacy []string
		// judged y had son ContentJudged y HadContent del dueño en main
		judged, had bool
	}{
		// perdedora bien formada: main no informa nada
		{"well-formed loser", obs + `"valueString":"a","valuePeriod":{"start":"2020"}}`, nil, nil, false, false},
		// perdedora vacía (competing-choices [2]): main informa el objeto vacío y marca al dueño
		{"empty loser", obs + `"valueString":"a","valuePeriod":{}}`, nil, []string{"STRUCTURE_EMPTY_OBJECT Observation.valuePeriod"}, true, true},
		// ganadora mal formada (obs [4]): sin ediciones que se apliquen, la forma la informa después la fase estructural
		{"malformed winner and a loser", obs + `"valueQuantity":[],"valueString":"a"}`, nil, nil, false, false},
		// perdedora vacía en un ítem de arreglo
		{"empty loser in an array item", obs + `"component":[{"code":{"text":"a"},"valueString":"a","valuePeriod":{}}]}`, []any{"component", 0},
			[]string{"STRUCTURE_EMPTY_OBJECT Observation.component[0].valuePeriod"}, true, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			reg := setupTestRegistry(t)
			sd := reg.GetByType("Observation")
			raw := []byte(tt.src)
			var data, input map[string]any
			if err := json.Unmarshal(raw, &data); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(raw, &input); err != nil {
				t.Fatal(err)
			}
			csFailTwin(t)
			n := New(reg).Normalize(data, raw, sd)

			if !reflect.DeepEqual(data, input) {
				got, _ := json.Marshal(data)
				want, _ := json.Marshal(input)
				t.Errorf("the map changed\n got: %s\nwant: %s", got, want)
			}
			if !bytes.Equal(n.Raw, raw) {
				t.Errorf("Raw changed\n got: %s\nwant: %s", n.Raw, raw)
			}
			var got []string
			for _, is := range n.Issues.Issues {
				if is.MessageID == string(issue.DiagStructureChoiceMutualExclusion) {
					t.Errorf("a discard was reported but no edit was applied: %s", is.Diagnostics)
				}
				got = append(got, is.MessageID+" "+strings.Join(is.Expression, ","))
			}
			if !slices.Equal(got, tt.legacy) {
				t.Errorf("issues %q, want main's %q", got, tt.legacy)
			}
			owner := csObject(data, tt.owner...)
			if g := n.ContentJudged(owner); g != tt.judged {
				t.Errorf("ContentJudged(owner) = %v, want main's %v", g, tt.judged)
			}
			if g := n.HadContent(owner); g != tt.had {
				t.Errorf("HadContent(owner) = %v, want main's %v", g, tt.had)
			}
			if n.Written("Observation.component[0]") != "Observation.component[0]" {
				t.Errorf("Written renumbers a path though nothing was edited")
			}
		})
	}
}

// Con la codificación en orden, la misma entrada sí se edita y se publica todo junto: la contraprueba de la vuelta atrás (sin ella,
// un encodeTwin que siempre fallara también pasaría el test de arriba).
func TestNormalizeAppliesTheDiscardWhenTheTwinIsEncoded(t *testing.T) {
	data, n := normalize(t, `{"resourceType":"Observation","status":"final","code":{"text":"x"},"valueString":"a","valuePeriod":{"start":"2020"}}`)
	if _, ok := data["valuePeriod"]; ok {
		t.Error("the loser is still in the map")
	}
	if bytes.Contains(n.Raw, []byte("valuePeriod")) {
		t.Errorf("the loser is still in the twin: %s", n.Raw)
	}
}
