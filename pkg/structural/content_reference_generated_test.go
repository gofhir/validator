package structural

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/gofhir/validator/v2/pkg/loader"
	"github.com/gofhir/validator/v2/pkg/registry"
	"github.com/gofhir/validator/v2/pkg/specs"
)

// Plan docs/plans/2026-12-10-ele1-unknown-only.md §23.12–§23.14: la fase estructural decide los hijos de una contentReference como
// registry.ChildrenOf, por nodo y no por ruta. Este test genera muchos destinos (con tipo o BackboneElement; sin slicing, slice,
// reslice, slice sin hijos, slices hermanos que difieren), cadenas de 1 a 3 saltos, en la misma definición y hacia otra
// (url#id), y compara con ChildrenOf: (a) los nombres de los hijos que la fase juzga son los de ChildrenOf; (b) una instancia con
// un valor válido por hijo de ChildrenOf y una clave `zz` no pierde ninguno de ellos, y solo informa `zz`.

const (
	genURL   = "http://example.org/fhir/StructureDefinition/cref-gen"
	genURL2  = "http://example.org/fhir/StructureDefinition/cref-gen2"
	genRoot  = "CrefGen"
	genRoot2 = "CrefGen2"
)

var (
	genOnce sync.Once
	genReg  *registry.Registry
	errGen  error
)

func genRegistry(t *testing.T) *registry.Registry {
	t.Helper()
	genOnce.Do(func() { genReg, errGen = newGenRegistry() })
	if errGen != nil {
		t.Fatal(errGen)
	}
	return genReg
}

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

func newGenRegistry() (*registry.Registry, error) {
	l := loader.NewLoader(crefDir)
	var pkgs []*loader.Package
	for _, data := range specs.GetPackages("4.0.1") {
		p, err := l.LoadFromTgzData(data)
		if err != nil {
			return nil, err
		}
		pkgs = append(pkgs, p)
	}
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
	p, err := l.LoadFromResources(defs)
	if err != nil {
		return nil, err
	}
	reg := registry.New()
	reg.SetFHIRVersion("4.0.1")
	if err := reg.LoadFromPackages(append(pkgs, p)); err != nil {
		return nil, err
	}
	return reg, nil
}

// genValue es un valor válido para un hijo, por el tipo de su definición.
func genValue(t *testing.T, n *registry.ElementNode) any {
	t.Helper()
	if n.Name() == "id" {
		return "x"
	}
	if len(n.Def.Type) == 0 {
		t.Fatalf("child %s has no type", n.Def.ID)
	}
	switch code := n.Def.Type[0].Code; code {
	case "boolean":
		return true
	case "string", "code", "decimal", "http://hl7.org/fhirpath/System.String":
		if code == "decimal" {
			return 1
		}
		return "x"
	case "uri":
		return "http://x"
	case "Quantity":
		return map[string]any{"value": 1}
	case "HumanName":
		return map[string]any{"given": []any{"Ada"}}
	case "Extension":
		return []any{map[string]any{"url": "http://x"}}
	default:
		t.Fatalf("no sample value for type %q of %s", code, n.Def.ID)
		return nil
	}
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

// Lo que ChildrenOf da a una instancia del salto, con una instancia que lleva un valor válido por hijo y una clave desconocida: solo
// esa se quita y se informa; ningún hijo de ChildrenOf se pierde.
func TestNormalizeContentReferenceGeneratedTargets(t *testing.T) {
	reg := genRegistry(t)
	v := New(reg)
	sd := reg.GetByURL(genURL)
	if sd == nil || sd.Snapshot == nil {
		t.Fatal("cref-gen is not loaded with a snapshot")
	}
	combos := 0
	run := func(hop string, judged bool) {
		node := sd.Tree().ByID(genRoot + "." + hop)
		if node == nil {
			t.Fatalf("no element %s", hop)
		}
		obj := map[string]any{}
		var want []string
		if judged {
			ch := reg.ChildrenOf(context.Background(), sd, node, "", registry.Instance{})
			if ch.NumLayers() != 1 {
				t.Fatalf("%s: %d layers", hop, ch.NumLayers())
			}
			for _, c := range ch.Nodes {
				name := c.Name()
				obj[name] = genValue(t, c)
				want = append(want, name)
			}
			slices.Sort(want)
		}
		wantKeys := slices.Clone(want)
		obj["zz"] = 1
		src, err := json.Marshal(map[string]any{hop: obj})
		if err != nil {
			t.Fatal(err)
		}
		var data map[string]any
		if err := json.Unmarshal(src, &data); err != nil {
			t.Fatal(err)
		}
		n := v.Normalize(data, src, sd)
		got := csKeys(csObject(data, hop))
		wantUnknown := []string{genRoot + "." + hop + ".zz|zz"}
		if judged {
			if !slices.Equal(got, wantKeys) {
				t.Errorf("%s: keys %q, want %q", hop, got, wantKeys)
			}
			if gotU := ukIssues(n); !slices.Equal(gotU, wantUnknown) {
				t.Errorf("%s: unknown-element issues %q, want %q", hop, gotU, wantUnknown)
			}
		} else {
			if want := []string{"zz"}; !slices.Equal(got, want) {
				t.Errorf("%s: not judged, keys %q, want %q", hop, got, want)
			}
			if gotU := ukIssues(n); len(gotU) != 0 {
				t.Errorf("%s: not judged, unknown-element issues %q", hop, gotU)
			}
		}
		combos++
	}
	for _, c := range genCases() {
		t.Run(c.hop, func(*testing.T) { run(c.hop, true) })
	}
	for _, hop := range []string{"gone1", "gone2", "loopA", "loopB"} {
		t.Run(hop, func(*testing.T) { run(hop, false) })
	}
	t.Logf("generated combinations: %d", combos)
}

// (a) Los nombres de los hijos con que la fase estructural juzga el destino son los de ChildrenOf para el mismo nodo.
func TestContentChildrenAgreeWithChildrenOf(t *testing.T) {
	reg := genRegistry(t)
	v := New(reg)
	sd := reg.GetByURL(genURL)
	if sd == nil || sd.Snapshot == nil {
		t.Fatal("cref-gen is not loaded with a snapshot")
	}
	check := func(name string) {
		id := genRoot + "." + name
		node := sd.Tree().ByID(id)
		if node == nil {
			t.Fatalf("no element %s", id)
		}
		ch := reg.ChildrenOf(context.Background(), sd, node, "", registry.Instance{})
		var want []string
		if ch.NumLayers() > 0 {
			for _, c := range ch.Nodes {
				want = append(want, c.Name())
			}
		}
		slices.Sort(want)
		got, judged := ContentChildNamesForTest(v, sd, id)
		if !judged {
			t.Errorf("%s: not judged", name)
			return
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: the structural phase judges with %q, ChildrenOf gives %q", name, got, want)
		}
	}
	n := 0
	for _, c := range genCases() {
		check(c.hop)
		n++
	}
	for _, hop := range []string{"gone1", "gone2", "loopA", "loopB"} {
		if _, judged := ContentChildNamesForTest(v, sd, genRoot+"."+hop); judged {
			t.Errorf("%s: judged, want not judged", hop)
		}
	}
	t.Logf("compared combinations: %d", n)
}
