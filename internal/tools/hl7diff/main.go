// Command hl7diff checks plan A's Release A invariant
// (docs/plans/2026-09-27-slice-scoped-element-resolution.md, PR A0).
//
// Per file, gofhir errors are matched one-to-one with equivalent HL7 validator errors. What the
// matching leaves over is unexplained: gofhir errors with no HL7 equivalent (false positives) and
// HL7 errors with no gofhir equivalent (false negatives). A change holds the invariant when it adds
// neither, relative to a baseline release, except where a divergence is declared.
//
//	hl7diff run   -jar validator_cli.jar [-manifest corpus.json] [-baseline ref] [-group a,b] [-heavy] [-identical]
//	hl7diff fetch [-manifest corpus.json] [-heavy]
//	hl7diff diff  -base base.jsonl -head head.jsonl -hl7 hl7.json [-divergences d.json]
//	hl7diff same  -baseline ref [-manifest corpus.json] [-group a,b] [-heavy] [-expect changes.json]
//
// "run" produces the three outputs and checks them: it builds corpusrun from the working tree and
// from a git worktree of the baseline, runs both and the HL7 validator on every group of the
// manifest, and writes report.md. "fetch" installs the manifest's packages, and their dependency
// closure, into the standard FHIR package cache. "diff" checks outputs that already exist. "same"
// checks that a change alters no result: corpusrun built against the baseline and against the working
// tree, run with the same arguments, must write the same lines, compared sorted, and validate every
// file of each group. It does what "run -identical" does without the HL7 validator, so it needs no
// JVM and takes a fraction of the time; it says nothing about HL7, which only "run" compares against.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	ok, err := dispatch(os.Args[1:], os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, "hl7diff:", err)
		os.Exit(2)
	}
	if !ok {
		os.Exit(1)
	}
}

func dispatch(args []string, out io.Writer) (bool, error) {
	if len(args) == 0 {
		return false, errors.New("usage: hl7diff run|fetch|diff|same [flags] (see the package doc)")
	}
	ctx := context.Background()
	switch args[0] {
	case "run":
		return cmdRun(ctx, args[1:], out)
	case "fetch":
		return cmdFetch(ctx, args[1:], out)
	case "diff":
		return cmdDiff(args[1:], out)
	case "same":
		return cmdSame(ctx, args[1:], out)
	default:
		return false, fmt.Errorf("unknown command %q", args[0])
	}
}

func cmdDiff(args []string, out io.Writer) (bool, error) {
	fs := flag.NewFlagSet("diff", flag.ContinueOnError)
	base := fs.String("base", "", "baseline corpusrun .jsonl")
	head := fs.String("head", "", "head corpusrun .jsonl")
	hl7 := fs.String("hl7", "", "validator_cli -output file")
	divs := fs.String("divergences", "", "declared divergences .json")
	version := fs.String("version", defaultRelease, "FHIR version of the runs")
	if err := fs.Parse(args); err != nil {
		return false, err
	}
	if fs.NArg() > 0 {
		return false, fmt.Errorf("unexpected arguments: %s", strings.Join(fs.Args(), " "))
	}
	if *base == "" || *head == "" || *hl7 == "" {
		return false, errors.New("diff needs -base, -head and -hl7")
	}
	rep, err := checkFiles(*base, *head, *hl7, *divs, *version)
	if err != nil {
		return false, err
	}
	if err := writeReport(out, "diff", rep); err != nil {
		return false, err
	}
	return rep.OK(), nil
}

func checkFiles(basePath, headPath, hl7Path, divPath, version string) (Report, error) {
	fam, err := LoadFamilies()
	if err != nil {
		return Report{}, err
	}
	base, err := ReadGo(basePath)
	if err != nil {
		return Report{}, err
	}
	head, err := ReadGo(headPath)
	if err != nil {
		return Report{}, err
	}
	hl7, err := ReadHL7(hl7Path)
	if err != nil {
		return Report{}, err
	}
	divs, err := ReadDivergences(divPath, fam)
	if err != nil {
		return Report{}, err
	}
	// Name cached files as run does, so a divergence means the same in both commands.
	if err := portable(&base, &head, &hl7); err != nil {
		return Report{}, err
	}
	rel, err := fam.ForRelease(version)
	if err != nil {
		return Report{}, err
	}
	return Check(rel, base, head, hl7, divs)
}

// writeReport renders the report in memory and writes it once, so a failed write is reported.
func writeReport(w io.Writer, group string, rep Report) error {
	var b strings.Builder
	status := "PASS"
	if !rep.OK() {
		status = "FAIL"
	}
	fmt.Fprintf(&b, "## %s: %s\n\nfiles: %d, findings: %d, unexplained errors removed: %d, declared divergences: %d\n\n",
		group, status, rep.Files, len(rep.Findings), rep.Improved, rep.Divergences)
	for _, f := range rep.Findings {
		switch {
		case f.Go != nil && f.HL7 != nil:
			fmt.Fprintf(&b, "- %s x%d  %s @ %s [%s]\n      %s\n      an unpaired HL7 error of the same kind remains nearby: %s @ %s: %s\n",
				f.Kind, f.Count, f.File, f.Go.Location(), f.Go.MessageID, f.Go.Diagnostics, f.HL7.Key, f.HL7.Location, f.HL7.Text)
		case f.Go != nil:
			fmt.Fprintf(&b, "- %s x%d  %s @ %s [%s]\n      %s\n", f.Kind, f.Count, f.File, f.Go.Location(), f.Go.MessageID, f.Go.Diagnostics)
		case f.HL7 != nil:
			fmt.Fprintf(&b, "- %s x%d  %s @ %s [%s]\n      %s\n", f.Kind, f.Count, f.File, f.HL7.Location, f.HL7.Key, f.HL7.Text)
		}
	}
	b.WriteString("\n")
	_, err := io.WriteString(w, b.String())
	return err
}
