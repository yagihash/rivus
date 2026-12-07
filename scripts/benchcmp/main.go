// benchcmp compares the output of `rivus analyze` with the ground truth of the flows of rivus-bench and classifies every row of the ground truth.
//
//	benchcmp -bench <rivus-bench> [-rivus <rivus>] [-lang go,dart]      run rivus on the fixtures of rivus-bench (RIVUS_BENCH is the default of -bench)
//	benchcmp -truth <rivus-bench>/truth/go -results <dir> -bench <rivus-bench>   compare outputs of rivus that were saved
//
// -tsv FILE writes a line per row of the ground truth with its class; -summary FILE (the standard output by default) the Markdown counts per
// language, kind and class. README.md has the classes and how the places are compared.
//
//	benchcmp calls -bench <rivus-bench> [-rivus <rivus>] [-lang go,dart] [-tsv FILE] [-summary FILE] [-json FILE]   the calls (see calls_main.go and README.md)
//	benchcmp combos -bench <rivus-bench> [-rivus <rivus>] [-lang go,dart] [-tsv FILE] [-calls-tsv FILE] [-json FILE] [-summary FILE]   the combos per context (see combos_main.go and README.md)
//	benchcmp ratchet -rows rows.tsv [-baseline scripts/bench/baseline.json] [-update]   the ratchet (see ratchet.go and README.md)
//	benchcmp ratchet -base <baseline.json of the base> [-baseline scripts/bench/baseline.json]   the baseline of a change is not worse than the base's
//	benchcmp calls-ratchet -counts calls.json [-baseline scripts/bench/calls-baseline.json] [-update]   the ratchet of the calls (see calls_ratchet.go)
//	benchcmp calls-ratchet -base <calls-baseline.json of the base> [-baseline scripts/bench/calls-baseline.json] [-warn]   the baseline of the calls of a change is not worse than the base's
//	benchcmp combos-ratchet -counts combos.json [-baseline scripts/bench/combos-baseline.json] [-langs L] [-update]   the ratchet of the combos (see combos_ratchet.go)
//	benchcmp combos-ratchet -base <combos-baseline.json of the base> [-baseline scripts/bench/combos-baseline.json] [-warn]   the baseline of the combos of a change is not worse than the base's
//
// The truth directory holds <fixture>.flow.jsonl; the results directory holds <fixture>.json, the output of `rivus analyze` on that fixture.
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
	if len(os.Args) > 1 && os.Args[1] == "calls-ratchet" {
		os.Exit(callsRatchetMain(os.Args[2:], os.Stdout, os.Stderr))
	}
	if len(os.Args) > 1 && os.Args[1] == "calls" {
		os.Exit(callsMain(os.Args[2:], os.Stdout, os.Stderr))
	}
	if len(os.Args) > 1 && os.Args[1] == "combos-ratchet" {
		os.Exit(combosRatchetMain(os.Args[2:], os.Stdout, os.Stderr))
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
	addLangFlags(flag.CommandLine)
	flag.Parse()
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
		fmt.Fprintf(os.Stderr, "benchcmp: %d rows are reported on their lines but not at their columns (see the README): check the places\n", n)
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
