// benchcmp compares the output of `rivus analyze` with the ground truth of the flows of rivus-bench and prints, per kind of syntax, how many rows agree.
//
//	benchcmp -bench <rivus-bench> [-rivus <rivus>]      run rivus on the fixtures of rivus-bench (RIVUS_BENCH is the default of -bench)
//	benchcmp -truth <rivus-bench>/truth/go -results <dir>   compare outputs of rivus that were saved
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
	bench := flag.String("bench", os.Getenv("RIVUS_BENCH"), "checkout of rivus-bench: run rivus on its fixtures (default $RIVUS_BENCH)")
	rivus := flag.String("rivus", "rivus", "the rivus command, with -bench")
	workers := flag.Int("workers", 4, "fixtures analysed at once, with -bench")
	flag.Parse()
	var err error
	switch {
	case *truthDir != "" && *resultsDir != "":
		err = run(os.Stdout, *truthDir, *resultsDir)
	case *bench != "":
		var tally Tally
		if tally, err = runBench(*rivus, *bench, *workers); err == nil {
			err = WriteTable(os.Stdout, tally)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: benchcmp -bench DIR [-rivus CMD] | benchcmp -truth DIR -results DIR")
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "benchcmp:", err)
		os.Exit(1)
	}
}

func run(w io.Writer, truthDir, resultsDir string) error {
	files, err := filepath.Glob(filepath.Join(truthDir, "*.flow.jsonl"))
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("no *.flow.jsonl in %s", truthDir)
	}
	sort.Strings(files)
	tally := Tally{}
	for _, f := range files {
		fixture := strings.TrimSuffix(filepath.Base(f), ".flow.jsonl")
		if err := addFixture(tally, f, filepath.Join(resultsDir, fixture+".json")); err != nil {
			return fmt.Errorf("%s: %w", fixture, err)
		}
	}
	return WriteTable(w, tally)
}

func addFixture(tally Tally, truthFile, resultFile string) error {
	tf, err := os.Open(truthFile)
	if err != nil {
		return err
	}
	defer tf.Close()
	rows, err := ParseTruth(tf)
	if err != nil {
		return err
	}
	rf, err := os.Open(resultFile)
	if err != nil {
		return err
	}
	defer rf.Close()
	res, err := ParseResult(rf)
	if err != nil {
		return fmt.Errorf("%s: %w", filepath.Base(resultFile), err)
	}
	for _, t := range rows {
		tally.Add(t, res)
	}
	return nil
}
