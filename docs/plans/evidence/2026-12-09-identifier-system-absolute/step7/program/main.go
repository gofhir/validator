// Step 7 program (identifier-system-absolute): issue dump per file and a timing run.
// Usage: prog dump <r4|r4b|r5> <list>   |   prog perf <list-r4>
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/gofhir/validator/v2/pkg/logger"
	"github.com/gofhir/validator/v2/pkg/validator"
)

var versions = map[string]string{"r4": "4.0.1", "r4b": "4.3.0", "r5": "5.0.0"}

func main() {
	logger.Disable()
	switch os.Args[1] {
	case "perf":
		perf(os.Args[2])
		return
	case "meta":
		meta(os.Args[2], os.Args[3])
		return
	case "metaver":
		metaver(os.Args[2])
		return
	}
	v, err := validator.New(validator.WithVersion(versions[os.Args[2]]))
	if err != nil {
		panic(err)
	}
	raw, _ := os.ReadFile(os.Args[3])
	w := &strings.Builder{}
	for _, f := range strings.Fields(string(raw)) {
		data, _ := os.ReadFile(f)
		fmt.Fprintf(w, "## %s\n", filepath.Base(f))
		res, err := v.Validate(context.Background(), data)
		if err != nil {
			fmt.Fprintf(w, "ERR|%v\n", err)
			continue
		}
		var out []string
		for _, i := range res.Issues {
			out = append(out, fmt.Sprintf("%s|%s|%s|%s|%s", i.Severity, i.Code, i.MessageID, strings.Join(i.Expression, ","), i.Diagnostics))
		}
		sort.Strings(out)
		for _, l := range out {
			fmt.Fprintln(w, l)
		}
		if w.Len() > 1<<20 {
			os.Stdout.WriteString(w.String())
			w.Reset()
		}
	}
	os.Stdout.WriteString(w.String())
}

func perf(list string) {
	raw, _ := os.ReadFile(list)
	var data [][]byte
	for _, f := range strings.Fields(string(raw)) {
		d, _ := os.ReadFile(f)
		data = append(data, d)
	}
	v, err := validator.New(validator.WithVersion("4.0.1"))
	if err != nil {
		panic(err)
	}
	for i := 0; i < len(data) && i < 50; i++ { // warm-up: lazy definitions
		v.Validate(context.Background(), data[i])
	}
	t0 := time.Now()
	n := 0
	for _, d := range data {
		r, _ := v.Validate(context.Background(), d)
		n += len(r.Issues)
	}
	dt := time.Since(t0)
	fmt.Printf("r4 files=%d issues=%d ns=%d\n", len(data), n, dt.Nanoseconds())
	fmt.Printf("total ns=%d\n", dt.Nanoseconds())
}

const ruleID = "TYPE_IDENTIFIER_SYSTEM_NOT_ABSOLUTE"

func ruleOf(v *validator.Validator, data []byte) []string {
	res, err := v.Validate(context.Background(), data)
	if err != nil {
		return []string{"ERR|" + err.Error()}
	}
	var out []string
	for _, i := range res.Issues {
		if i.MessageID == ruleID {
			out = append(out, strings.Join(i.Expression, ",")+"|"+string(i.Severity))
		}
	}
	sort.Strings(out)
	return out
}

// shuffled writes the JSON of x with the keys of every object in a random order (arrays keep theirs).
func shuffled(x any, rng *rand.Rand, w *strings.Builder) {
	switch t := x.(type) {
	case map[string]any:
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		rng.Shuffle(len(keys), func(i, j int) { keys[i], keys[j] = keys[j], keys[i] })
		w.WriteByte('{')
		for i, k := range keys {
			if i > 0 {
				w.WriteByte(',')
			}
			kb, _ := json.Marshal(k)
			w.Write(kb)
			w.WriteByte(':')
			shuffled(t[k], rng, w)
		}
		w.WriteByte('}')
	case []any:
		w.WriteByte('[')
		for i, e := range t {
			if i > 0 {
				w.WriteByte(',')
			}
			shuffled(e, rng, w)
		}
		w.WriteByte(']')
	default:
		b, _ := json.Marshal(t)
		w.Write(b)
	}
}

var unknownExt = map[string]any{"url": "http://example.org/StructureDefinition/unknown-ext-for-metamorphic", "valueString": "x"}

// addExt appends an unknown extension to the resource root and to every Identifier-like object (one holding "system").
func addExt(x any, root bool) {
	switch t := x.(type) {
	case map[string]any:
		_, hasSys := t["system"].(string)
		if root || hasSys {
			if arr, ok := t["extension"].([]any); ok {
				t["extension"] = append(arr, unknownExt)
			} else if _, has := t["extension"]; !has {
				t["extension"] = []any{unknownExt}
			}
		}
		for k, e := range t {
			if k != "extension" && k != "modifierExtension" {
				addExt(e, false)
			}
		}
	case []any:
		for _, e := range t {
			addExt(e, false)
		}
	}
}

// meta: key order and an unknown extension must not change the rule's issues (id, path, severity), over the list.
func meta(ver, list string) {
	v, err := validator.New(validator.WithVersion(versions[ver]))
	if err != nil {
		panic(err)
	}
	raw, _ := os.ReadFile(list)
	var n, okOrder, okExt, withRule int
	for _, f := range strings.Fields(string(raw)) {
		data, _ := os.ReadFile(f)
		var doc any
		if json.Unmarshal(data, &doc) != nil {
			continue
		}
		base := ruleOf(v, data)
		n++
		if len(base) > 0 {
			withRule++
		}
		h := fnv.New64a()
		h.Write([]byte(f))
		w := &strings.Builder{}
		shuffled(doc, rand.New(rand.NewSource(int64(h.Sum64()>>1))), w)
		if got := ruleOf(v, []byte(w.String())); strings.Join(got, ";") == strings.Join(base, ";") {
			okOrder++
		} else {
			fmt.Printf("VIOL order %s base=%v got=%v\n", f, base, got)
		}
		var doc2 any
		json.Unmarshal(data, &doc2)
		addExt(doc2, true)
		b2, _ := json.Marshal(doc2)
		if got := ruleOf(v, b2); strings.Join(got, ";") == strings.Join(base, ";") {
			okExt++
		} else {
			fmt.Printf("VIOL ext %s base=%v got=%v\n", f, base, got)
		}
	}
	fmt.Printf("SUMMARY %s files=%d with_rule=%d key_order_same=%d unknown_extension_same=%d\n", ver, n, withRule, okOrder, okExt)
}

// metaver: the same input in R4, R4B and R5 gives the same rule issues (id, path, severity) wherever the three
// versions define the resource; Coverage (R5 has subscriberId and class.value as Identifiers) is reported apart.
func metaver(dir string) {
	vs := map[string]*validator.Validator{}
	for k, ver := range versions {
		v, err := validator.New(validator.WithVersion(ver))
		if err != nil {
			panic(err)
		}
		vs[k] = v
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	sort.Strings(files)
	var n, same int
	for _, f := range files {
		data, _ := os.ReadFile(f)
		a, b, c := ruleOf(vs["r4"], data), ruleOf(vs["r4b"], data), ruleOf(vs["r5"], data)
		n++
		if strings.Join(a, ";") == strings.Join(b, ";") && strings.Join(b, ";") == strings.Join(c, ";") {
			same++
		} else {
			fmt.Printf("DIFF %s r4=%v r4b=%v r5=%v\n", filepath.Base(f), a, b, c)
		}
	}
	fmt.Printf("SUMMARY files=%d same_in_r4_r4b_r5=%d\n", n, same)
}
