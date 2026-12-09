package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sort"
	"strings"

	"github.com/gofhir/validator/v2/pkg/validator"
)

func rss() int {
	out, _ := exec.Command("ps", "-o", "rss=", "-p", fmt.Sprint(os.Getpid())).Output()
	var k int
	fmt.Sscan(strings.TrimSpace(string(out)), &k)
	return k / 1024
}

func snap(label string) {
	runtime.GC()
	debug.FreeOSMemory()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("%s rss=%dMiB heapInuse=%dMiB heapSys=%dMiB heapReleased=%dMiB stackSys=%dMiB sys=%dMiB objs=%d gor=%d\n", label, rss(), m.HeapInuse>>20, m.HeapSys>>20, m.HeapReleased>>20, m.StackSys>>20, m.Sys>>20, m.HeapObjects, runtime.NumGoroutine())
}

func main() {
	dir := flag.String("dir", "", "corpus")
	passes := flag.Int("passes", 3, "")
	every := flag.Int("every", 100, "")
	heap := flag.String("heap", "", "write heap profile after each pass with this prefix")
	keep := flag.Bool("keep", false, "retain issues like the gate harness")
	flag.Parse()
	kept := map[string][]string{}
	defer func() { fmt.Println("kept", len(kept)) }()
	v, err := validator.New(validator.WithVersion("4.0.1"), validator.WithPackage("ihe.iti.mhd", "4.2.5"))
	if err != nil {
		panic(err)
	}
	files, _ := filepath.Glob(filepath.Join(*dir, "*.json"))
	sort.Strings(files)
	snap("loaded")
	ctx := context.Background()
	for p := 1; p <= *passes; p++ {
		for i, f := range files {
			b, _ := os.ReadFile(f)
			r, err := v.Validate(ctx, b)
			if err != nil {
				fmt.Println("err", f, err)
			}
			if *keep && r != nil {
				var list []string
				for _, is := range r.Issues {
					s := string(is.Severity) + string(is.Code) + is.MessageID + is.Diagnostics
					if len(is.Expression) > 0 {
						s += is.Expression[0]
					}
					list = append(list, s)
				}
				kept[f] = list
			}
			if (i+1)%*every == 0 {
				snap(fmt.Sprintf("pass%d n=%d", p, i+1))
			}
		}
		snap(fmt.Sprintf("pass%d end", p))
		if *heap != "" {
			fh, _ := os.Create(fmt.Sprintf("%s-%d.pprof", *heap, p))
			runtime.GC()
			_ = writeHeap(fh)
			fh.Close()
		}
	}
}
