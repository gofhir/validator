package structural

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/registry"
)

// Plan docs/plans/2026-12-10-ele1-unknown-only.md, opción B (§23.12–§23.17): bajo una contentReference no se quita nada, sea cual sea el
// destino. Este test genera muchos destinos (con tipo o BackboneElement; sin slicing, slice, reslice, slice sin hijos, slices
// hermanos que difieren), cadenas de 1 a 3 saltos, en la misma definición y hacia otra (url#id), y comprueba que Normalize deja el
// mapa y el gemelo como están escritos y no informa ninguna desconocida. Lo que la fase estructural informa en cada caso es lo que
// informa main: pkg/validator/content_reference_main_test.go lo compara con el golden de main 130aabf6.

const (
	genURL   = "http://example.org/fhir/StructureDefinition/cref-gen"
	genURL2  = "http://example.org/fhir/StructureDefinition/cref-gen2"
	genRoot  = "CrefGen"
	genRoot2 = "CrefGen2"
)

// genRegistry es el registro de las pruebas de contentReference: cref-gen y cref-gen2 están en el mismo que cref-chain (ver
// newCrefRegistry).
func genRegistry(t *testing.T) *registry.Registry { return crefRegistry(t) }

// genTargets son los destinos de cada definición, por id (sin la raíz): kind dice qué son.
var genTargets = func() []string {
	out := make([]string, 0, 16)
	for _, base := range []string{"typed", "bb"} {
		out = append(out, base+"U", base+"S",
			base+"S:own", base+"S:bare", base+"S:own/r", base+"S:own/rb", base+"S:bare/rb", base+"S:sib")
	}
	return out
}()

// genElements arma el snapshot de un modelo lógico con los destinos y sus saltos. La raíz de la otra definición (a donde
// van los saltos cruzados) es other, y su url otherURL.
func genElements(root, other, otherURL string) []any {
	var els []any
	add := func(id, path, maxCard string, extra map[string]any) {
		e := map[string]any{"id": id, "path": path, "min": 0, "max": maxCard}
		for k, v := range extra {
			e[k] = v
		}
		els = append(els, e)
	}
	typ := func(code string) map[string]any { return map[string]any{"type": []any{map[string]any{"code": code}}} }
	typed := func(extra map[string]any) map[string]any {
		extra["type"] = []any{map[string]any{"code": "Quantity"}}
		return extra
	}
	bb := func(extra map[string]any) map[string]any {
		extra["type"] = []any{map[string]any{"code": "BackboneElement"}}
		return extra
	}
	slicing := map[string]any{"rules": "open"}
	add(root, root, "*", nil)
	for _, base := range []string{"typed", "bb"} {
		mk := bb
		if base == "typed" {
			mk = typed
		}
		id := func(s string) string { return root + "." + base + s }
		path := func(s string) string { return root + "." + base + "S" + s }
		// sin slicing: el de Backbone tiene hijos propios; el tipado no (los del tipo)
		add(id("U"), path("")[:len(root)+1+len(base)]+"U", "1", mk(map[string]any{}))
		if base == "bb" {
			add(id("U.c1"), root+".bbU.c1", "1", typ("string"))
			add(id("U.c2"), root+".bbU.c2", "1", typ("Quantity"))
		}
		// sliced: un Backbone declara b1; el tipado no declara hijos
		add(id("S"), path(""), "*", mk(map[string]any{"slicing": slicing}))
		if base == "bb" {
			add(id("S.b1"), path(".b1"), "1", typ("boolean"))
		}
		// own y bare tienen reslices, así que declaran slicing; own tiene hijo propio, bare no
		add(id("S:own"), path(""), "1", mk(map[string]any{"sliceName": "own", "slicing": slicing}))
		add(id("S:own.o1"), path(".o1"), "1", typ("HumanName"))
		add(id("S:own/r"), path(""), "1", mk(map[string]any{"sliceName": "own/r"}))
		add(id("S:own/r.r1"), path(".r1"), "1", typ("string"))
		add(id("S:own/rb"), path(""), "1", mk(map[string]any{"sliceName": "own/rb"}))
		add(id("S:bare"), path(""), "1", mk(map[string]any{"sliceName": "bare", "slicing": slicing}))
		add(id("S:bare/rb"), path(""), "1", mk(map[string]any{"sliceName": "bare/rb"}))
		// el hermano usa la ruta de o1 con otro tipo
		add(id("S:sib"), path(""), "1", mk(map[string]any{"sliceName": "sib"}))
		add(id("S:sib.o1"), path(".o1"), "1", typ("Quantity"))
		add(id("S:sib.z1"), path(".z1"), "1", typ("boolean"))
	}
	for _, t := range genTargets {
		n := strings.NewReplacer(":", "_", "/", "_").Replace(t)
		ref := "#" + root + "." + t
		add(root+".hop1_"+n, root+".hop1_"+n, "1", map[string]any{"contentReference": ref})
		add(root+".hop2_"+n, root+".hop2_"+n, "1", map[string]any{"contentReference": "#" + root + ".hop1_" + n})
		add(root+".hop3_"+n, root+".hop3_"+n, "1", map[string]any{"contentReference": "#" + root + ".hop2_" + n})
		add(root+".xhop1_"+n, root+".xhop1_"+n, "1", map[string]any{"contentReference": otherURL + "#" + other + "." + t})
		add(root+".xhop2_"+n, root+".xhop2_"+n, "1", map[string]any{"contentReference": "#" + root + ".xhop1_" + n})
		add(root+".xhop3_"+n, root+".xhop3_"+n, "1", map[string]any{"contentReference": "#" + root + ".xhop2_" + n})
	}
	// lo que no resuelve o no termina no se juzga: un destino no cargado (dos saltos) y un ciclo
	add(root+".gone1", root+".gone1", "1", map[string]any{"contentReference": "http://example.org/missing#X.y"})
	add(root+".gone2", root+".gone2", "1", map[string]any{"contentReference": "#" + root + ".gone1"})
	add(root+".loopA", root+".loopA", "1", map[string]any{"contentReference": "#" + root + ".loopB"})
	add(root+".loopB", root+".loopB", "1", map[string]any{"contentReference": "#" + root + ".loopA"})
	return els
}

// genDefinitions son las dos definiciones generadas, cref-gen y cref-gen2, que se cargan en el registro de crefRegistry.
func genDefinitions() ([][]byte, error) {
	var defs [][]byte
	for _, d := range []struct{ url, root, other, otherURL string }{
		{genURL, genRoot, genRoot2, genURL2},
		{genURL2, genRoot2, genRoot, genURL},
	} {
		b, err := json.Marshal(map[string]any{
			"resourceType": "StructureDefinition", "id": strings.ToLower(d.root), "url": d.url, "name": d.root, "status": "active",
			"fhirVersion": "4.0.1", "kind": "logical", "abstract": false, "type": d.root,
			"baseDefinition": "http://hl7.org/fhir/StructureDefinition/Element", "derivation": "specialization",
			"snapshot": map[string]any{"element": genElements(d.root, d.other, d.otherURL)},
		})
		if err != nil {
			return nil, err
		}
		defs = append(defs, b)
	}
	return defs, nil
}

type genCase struct {
	hop, target string
	chain       int
	cross       bool
}

func genCases() []genCase {
	var out []genCase
	for _, tg := range genTargets {
		n := strings.NewReplacer(":", "_", "/", "_").Replace(tg)
		for h := 1; h <= 3; h++ {
			out = append(out, genCase{fmt.Sprintf("hop%d_%s", h, n), tg, h, false}, genCase{fmt.Sprintf("xhop%d_%s", h, n), tg, h, true})
		}
	}
	return out
}

// Una instancia de cada salto, con claves de los hijos de todos los destinos y una desconocida: Normalize no quita ninguna ni informa
// ninguna, en el mapa y en el gemelo.
func TestNormalizeContentReferenceGeneratedTargets(t *testing.T) {
	reg := genRegistry(t)
	v := New(reg)
	sd := reg.GetByURL(genURL)
	if sd == nil || sd.Snapshot == nil {
		t.Fatal("cref-gen is not loaded with a snapshot")
	}
	hops := make([]string, 0, 96+4)
	for _, c := range genCases() {
		hops = append(hops, c.hop)
	}
	hops = append(hops, "gone1", "gone2", "loopA", "loopB")
	for _, hop := range hops {
		t.Run(hop, func(t *testing.T) {
			src := `{"` + hop + `":{"id":"x","c1":"x","c2":{"value":1},"b1":true,"o1":{"given":["Ada"]},"r1":"x","z1":true,"zz":1}}`
			var data map[string]any
			if err := json.Unmarshal([]byte(src), &data); err != nil {
				t.Fatal(err)
			}
			n := v.Normalize(data, []byte(src), sd)
			want := []string{"b1", "c1", "c2", "id", "o1", "r1", "z1", "zz"}
			if got := csKeys(csObject(data, hop)); !slices.Equal(got, want) {
				t.Errorf("keys in the parsed map %q, written %q", got, want)
			}
			if got := csKeys(csObject(csTwin(t, n), hop)); !slices.Equal(got, want) {
				t.Errorf("keys in the exact twin %q, written %q", got, want)
			}
			if got := ukIssues(n); len(got) != 0 {
				t.Errorf("Normalize reported %q", got)
			}
		})
	}
	t.Logf("generated hops: %d", len(hops))
}
