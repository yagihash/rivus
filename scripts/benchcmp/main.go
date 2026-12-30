package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "ratchet" {
		os.Exit(ratchetMain(os.Args[2:], os.Stdout, os.Stderr))
	}
	if len(os.Args) > 1 && os.Args[1] == "drift" {
		os.Exit(driftMain(os.Args[2:], os.Stdout, os.Stderr))
	}
	if len(os.Args) > 1 && os.Args[1] == "calls-ratchet" {
		os.Exit(callsRatchetMain(os.Args[2:], os.Stdout, os.Stderr))
	}
	if len(os.Args) > 1 && os.Args[1] == "calls" {
		os.Exit(callsMain(os.Args[2:], os.Stdout, os.Stderr))
	}
	if len(os.Args) > 1 && os.Args[1] == "combos-ratchet" {
		os.Exit(combosRatchetMain(os.Args[2:], os.Stdout, os.Stderr))
	}
	if len(os.Args) > 1 && os.Args[1] == "programs-ratchet" {
		os.Exit(programsRatchetMain(os.Args[2:], os.Stdout, os.Stderr))
	}
	if len(os.Args) > 1 && os.Args[1] == "axes-ratchet" {
		os.Exit(axesRatchetMain(os.Args[2:], os.Stdout, os.Stderr))
	}
	if len(os.Args) > 1 && os.Args[1] == "axes" {
		os.Exit(axesMain(os.Args[2:], os.Stdout, os.Stderr))
	}
	if len(os.Args) > 1 && os.Args[1] == "codegen-ratchet" {
		os.Exit(codegenRatchetMain(os.Args[2:], os.Stdout, os.Stderr))
	}
	if len(os.Args) > 1 && os.Args[1] == "codegen" {
		os.Exit(codegenMain(os.Args[2:], os.Stdout, os.Stderr))
	}
	if len(os.Args) > 1 && os.Args[1] == "loosen-check" {
		os.Exit(loosenCheckMain(os.Args[2:], os.Stdout, os.Stderr))
	}
	if len(os.Args) > 1 && os.Args[1] == "std-ratchet" {
		os.Exit(stdRatchetMain(os.Args[2:], os.Stdout, os.Stderr))
	}
	if len(os.Args) > 1 && os.Args[1] == "std" {
		os.Exit(stdMain(os.Args[2:], os.Stdout, os.Stderr))
	}
	if len(os.Args) > 1 && os.Args[1] == "programs" {
		os.Exit(programsMain(os.Args[2:], os.Stdout, os.Stderr))
	}
	if len(os.Args) > 1 && os.Args[1] == "combos" {
		os.Exit(combosMain(os.Args[2:], os.Stdout, os.Stderr))
	}
	truthDir := flag.String("truth", "", "directory of the <fixture>.flow.jsonl files (truth/go of rivus-bench)")
	resultsDir := flag.String("results", "", "directory of the <fixture>.json files (the output of rivus analyze, a file per fixture)")
	bench := flag.String("bench", os.Getenv("RIVUS_BENCH"), "checkout of rivus-bench: run rivus on its fixtures (default $RIVUS_BENCH); with -results, where the sources of the fixtures are read (needed)")
	rivus := flag.String("rivus", "rivus", "the rivus command, with -bench")
	langs := flag.String("lang", "go", "languages of the rows, with -bench: a comma separated list of "+strings.Join(langNames(), ", "))
	workers := flag.Int("workers", 4, "fixtures analysed at once, with -bench")
	tsvFile := flag.String("tsv", "", "write the table of the rows (a line per row of the ground truth) to this file (- is the standard output)")
	summaryFile := flag.String("summary", "-", "write the Markdown summary to this file (- is the standard output, empty is none)")
	flag.StringVar(&analysisDir, "analysis-dir", "", "keep the output of rivus analyze of every fixture in this directory (benchcmp calls -analysis-dir reads it)")
	flag.BoolVar(&defaultFlags, "default-flags", false, "measure without -numeric-taint (the flags of a default run) and only the rows of type string; the int rows are left out and counted in the summary")
	flag.BoolVar(&useBatch, "batch", true, "analyse the fixtures of a language that can be batched (Go) with rivus analyze -batch: the load of the packages is shared by the fixtures of a bundle. The rows are the same; -batch=false runs rivus on each fixture")
	addLangFlags(flag.CommandLine)
	flag.Parse()
	shareCPUs(*workers)
	var rows []Row
	var err error
	switch {
	case *truthDir != "" && *resultsDir != "":
		rows, err = fromResults(*truthDir, *resultsDir, *bench)
	case *bench != "":
		rows, err = runLangs(*langs, *rivus, *bench, *workers)
	default:
		fmt.Fprintln(os.Stderr, "usage: benchcmp -bench DIR [-rivus CMD] [-lang go,dart] [-tsv FILE] [-summary FILE] | benchcmp -bench DIR -truth DIR -results DIR")
		os.Exit(2)
	}
	if err == nil && defaultFlags {
		rows, err = stringRowsOnly(rows)
	}
	if err == nil {
		err = output(rows, *tsvFile, *summaryFile)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "benchcmp:", err)
		os.Exit(1)
	}
}

// runLangs classifies the rows of every language. Every language is checked first, and a language that cannot be analysed here stops the run
// before anything is written: the rows of the others must not look like the whole answer.
func runLangs(list, rivus, bench string, workers int) ([]Row, error) {
	langs, err := parseLangs(list)
	if err != nil {
		return nil, err
	}
	for _, l := range langs {
		if err := l.Check(bench); err != nil {
			return nil, err
		}
	}
	var all []Row
	for _, l := range langs {
		rows, err := runBench(l, rivus, bench, workers)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", l.Name, err)
		}
		all = append(all, rows...)
	}
	SortRows(all)
	return all, nil
}

// output writes the TSV and the summary to the files that were asked for, and warns of the rows that the two sides read at different columns.
func output(rows []Row, tsvFile, summaryFile string) error {
	if err := writeTo(tsvFile, func(w io.Writer) error { return WriteTSV(w, rows) }); err != nil {
		return err
	}
	if err := writeTo(summaryFile, func(w io.Writer) error {
		return writeByType(w, rows)
	}); err != nil {
		return err
	}
	n := 0
	for _, r := range rows {
		if r.LineOnly {
			n++
		}
	}
	if n > 0 {
		fmt.Fprintf(os.Stderr, "benchcmp: %d rows are reported on their lines but not at their columns (see `go doc ./scripts/benchcmp`, Places): check the places\n", n)
	}
	return nil
}

// writeTo calls f with the file name ("-" is the standard output, "" is nothing).
func writeTo(name string, f func(io.Writer) error) error {
	switch name {
	case "":
		return nil
	case "-":
		return f(os.Stdout)
	}
	out, err := os.Create(name)
	if err != nil {
		return err
	}
	if err := f(out); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// fromResults compares the saved outputs of rivus with the ground truth. It is for Go only (the Go source of the fixtures and the "go" of the rows):
// the outputs of Dart are compared by running it (-bench -lang dart). bench is where the sources of the fixtures are (required).
func fromResults(truthDir, resultsDir, bench string) ([]Row, error) {
	if bench == "" {
		return nil, fmt.Errorf("-results needs -bench (or $RIVUS_BENCH): the sources of the fixtures turn the places of rivus into the ones of the ground truth")
	}
	files, err := filepath.Glob(filepath.Join(truthDir, "*.flow.jsonl"))
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no *.flow.jsonl in %s", truthDir)
	}
	sort.Strings(files)
	var all []Row
	for _, f := range files {
		fixture := strings.TrimSuffix(filepath.Base(f), ".flow.jsonl")
		src, err := registry["go"].Source(bench, fixture)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", fixture, err)
		}
		rows, err := classifyFile(f, filepath.Join(resultsDir, fixture+".json"), src)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", fixture, err)
		}
		all = append(all, rows...)
	}
	SortRows(all)
	return all, nil
}

func classifyFile(truthFile, resultFile string, src *Source) ([]Row, error) {
	tf, err := os.Open(truthFile)
	if err != nil {
		return nil, err
	}
	defer tf.Close()
	rows, err := ParseTruth(tf)
	if err != nil {
		return nil, err
	}
	rf, err := os.Open(resultFile)
	if err != nil {
		return nil, err
	}
	defer rf.Close()
	res, err := ParseResult(rf, src)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(resultFile), err)
	}
	return ClassifyAll("go", rows, res), nil
}
