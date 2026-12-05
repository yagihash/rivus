// benchcmp compares the output of `rivus analyze` with the ground truth of the flows of rivus-bench and classifies every row of the ground truth.
//
//	benchcmp -bench <rivus-bench> [-rivus <rivus>]      run rivus on the fixtures of rivus-bench (RIVUS_BENCH is the default of -bench)
//	benchcmp -truth <rivus-bench>/truth/go -results <dir> -bench <rivus-bench>   compare outputs of rivus that were saved
//
// -tsv FILE writes a line per row of the ground truth with its class; -summary FILE (the standard output by default) the Markdown counts per
// language, kind and class. README.md has the classes and how the places are compared.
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
	truthDir := flag.String("truth", "", "directory of the <fixture>.flow.jsonl files (truth/go of rivus-bench)")
	resultsDir := flag.String("results", "", "directory of the <fixture>.json files (the output of rivus analyze, a file per fixture)")
	bench := flag.String("bench", os.Getenv("RIVUS_BENCH"), "checkout of rivus-bench: run rivus on its fixtures (default $RIVUS_BENCH); with -results, where the sources of the fixtures are read (needed)")
	rivus := flag.String("rivus", "rivus", "the rivus command, with -bench")
	workers := flag.Int("workers", 4, "fixtures analysed at once, with -bench")
	tsvFile := flag.String("tsv", "", "write the table of the rows (a line per row of the ground truth) to this file (- is the standard output)")
	summaryFile := flag.String("summary", "-", "write the Markdown summary to this file (- is the standard output, empty is none)")
	flag.Parse()
	var rows []Row
	var err error
	switch {
	case *truthDir != "" && *resultsDir != "":
		rows, err = fromResults(*truthDir, *resultsDir, *bench)
	case *bench != "":
		rows, err = runBench(*rivus, *bench, *workers)
	default:
		fmt.Fprintln(os.Stderr, "usage: benchcmp -bench DIR [-rivus CMD] [-tsv FILE] [-summary FILE] | benchcmp -bench DIR -truth DIR -results DIR")
		os.Exit(2)
	}
	if err == nil {
		err = output(rows, *tsvFile, *summaryFile)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "benchcmp:", err)
		os.Exit(1)
	}
}

// output writes the TSV and the summary to the files that were asked for, and warns of the rows that the two sides read at different columns.
func output(rows []Row, tsvFile, summaryFile string) error {
	if err := writeTo(tsvFile, func(w io.Writer) error { return WriteTSV(w, rows) }); err != nil {
		return err
	}
	if err := writeTo(summaryFile, func(w io.Writer) error { return WriteSummary(w, NewTally(rows)) }); err != nil {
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

// fromResults compares the saved outputs of rivus with the ground truth. bench, when it is not empty, is where the sources of the fixtures are.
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
		src, err := LoadSource(filepath.Join(bench, "fixtures", "go", fixture))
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
