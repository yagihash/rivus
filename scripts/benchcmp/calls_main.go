package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// callsMain is `benchcmp calls`: it classifies every line of the ground truth of the calls (truth/<lang>/*.calls.jsonl) against the call graph of rivus.
// It never changes the table of the flows.
func callsMain(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("benchcmp calls", flag.ContinueOnError)
	fs.SetOutput(stderr)
	bench := fs.String("bench", os.Getenv("RIVUS_BENCH"), "checkout of rivus-bench (default $RIVUS_BENCH)")
	rivus := fs.String("rivus", "rivus", "the rivus command")
	langs := fs.String("lang", "go,dart", "languages: a comma separated list of "+strings.Join(langNames(), ", "))
	workers := fs.Int("workers", 4, "fixtures analysed at once")
	tsvFile := fs.String("tsv", "", "write the table of the rows to this file (- is the standard output)")
	summaryFile := fs.String("summary", "-", "write the Markdown summary to this file (- is the standard output, empty is none)")
	jsonFile := fs.String("json", "", "write the counts per language as JSON to this file (- is the standard output)")
	fs.StringVar(&analysisDir, "analysis-dir", "", "read the output of rivus analyze that the table of the flows kept here (benchcmp -analysis-dir) instead of running it again")
	addLangFlags(fs)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	shareCPUs(*workers)
	if *bench == "" {
		fmt.Fprintln(stderr, "usage: benchcmp calls -bench DIR [-rivus CMD] [-lang go,dart] [-tsv FILE] [-summary FILE] [-json FILE]")
		return 2
	}
	start := time.Now()
	rows, err := runCalls(*langs, *rivus, *bench, *workers)
	if err == nil {
		err = outputCalls(stdout, rows, *tsvFile, *summaryFile, *jsonFile)
	}
	if err != nil {
		fmt.Fprintln(stderr, "benchcmp calls:", err)
		return 1
	}
	fmt.Fprintf(stderr, "benchcmp calls: %d rows in %s\n", len(rows), time.Since(start).Round(time.Second))
	return 0
}

// runCalls classifies the lines of every language. As for the flows, a language that cannot be analysed here stops the run before anything is written.
func runCalls(list, rivus, bench string, workers int) ([]CallRow, error) {
	langs, err := parseLangs(list)
	if err != nil {
		return nil, err
	}
	for _, l := range langs {
		if err := l.Check(bench); err != nil {
			return nil, err
		}
	}
	var all []CallRow
	for _, l := range langs {
		rows, err := runCallsBench(l, rivus, bench, workers)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", l.Name, err)
		}
		all = append(all, rows...)
	}
	SortCallRows(all)
	return all, nil
}

func outputCalls(stdout io.Writer, rows []CallRow, tsvFile, summaryFile, jsonFile string) error {
	counts := CountCalls(rows)
	to := func(name string, f func(io.Writer) error) error {
		if name == "-" {
			return f(stdout)
		}
		return writeTo(name, f)
	}
	if err := to(tsvFile, func(w io.Writer) error { return WriteCallsTSV(w, rows) }); err != nil {
		return err
	}
	if err := to(jsonFile, func(w io.Writer) error { return WriteCallsJSON(w, counts) }); err != nil {
		return err
	}
	return to(summaryFile, func(w io.Writer) error { return WriteCallsSummary(w, counts) })
}
