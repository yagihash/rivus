package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// programsMain is `benchcmp programs`: it runs rivus on the programs of rivus-bench (programs/<lang>/<name>: layers stacked, several sources and sinks in
// one program, v0.14.0) and classifies their flow rows (prog-flow) and calls rows (prog-calls) with the classes of the table of the flows and of the calls,
// per program. It never changes the table of truth/<lang> or its ratchet: the programs have a ratchet of their own (programs-ratchet).
//
// How a row is matched. rivus analyses the whole program, and a finding names a source and a sink by their places; a row is (scenario, source id, sink id) and
// is matched with the finding of the places of its source and sink (the marks of program.json: source_id and sink_id of a row have their places in its
// source and sink), as every other row is. A row that flows is match, match_caveat, silent_miss or uncertain_miss (implicit flows have their two classes);
// a row that does not flow (a control) is false_positive, uncertain_false_positive or control_ok, counted per reason. A control whose source and sink
// places are those of a row that flows in another scenario (other-request: a value that one request makes and another does not read) cannot be told
// from that row by places, so it is control_shared and is in none of the three.
// A calls row is counted once per distinct (site, callee), whatever the scenarios that make the call; the classes and the extra edges are those of
// `benchcmp calls`. For a row that flows and was not detected, `cut` of the TSV is the first layer (hop) whose call has no edge.
func programsMain(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("benchcmp programs", flag.ContinueOnError)
	fs.SetOutput(stderr)
	bench := fs.String("bench", os.Getenv("RIVUS_BENCH"), "checkout of rivus-bench (default $RIVUS_BENCH)")
	rivus := fs.String("rivus", "rivus", "the rivus command")
	langs := fs.String("lang", "go,dart", "languages: a comma separated list of "+strings.Join(langNames(), ", "))
	workers := fs.Int("workers", 4, "programs analysed at once")
	calls := fs.Bool("calls", true, "measure the calls rows too (rivus graph calls on the graph of the same analysis)")
	tsvFile := fs.String("tsv", "", "write the flow rows to this file (- is the standard output)")
	callsTSV := fs.String("calls-tsv", "", "write the calls rows to this file (- is the standard output)")
	jsonFile := fs.String("json", "", "write the counts per language and program as JSON to this file (- is the standard output)")
	summaryFile := fs.String("summary", "-", "write the Markdown section to this file (- is the standard output, empty is none)")
	fs.BoolVar(&defaultFlags, "default-flags", false, "measure without -numeric-taint and only the flow rows of type string, no calls (as benchcmp -default-flags)")
	addLangFlags(fs)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	shareCPUs(*workers)
	if *bench == "" {
		fmt.Fprintln(stderr, "usage: benchcmp programs -bench DIR [-rivus CMD] [-lang go,dart] [-calls=false] [-default-flags] [-tsv FILE] [-calls-tsv FILE] [-json FILE] [-summary FILE]")
		return 2
	}
	if defaultFlags {
		*calls = false // the calls are measured with rivusFlags, as for the combos
	}
	start := time.Now()
	results, err := runPrograms(*langs, *rivus, *bench, *workers, *calls)
	if err == nil {
		err = outputPrograms(stdout, results, *calls, *tsvFile, *callsTSV, *jsonFile, *summaryFile)
	}
	if err != nil {
		fmt.Fprintln(stderr, "benchcmp programs:", err)
		return 1
	}
	n, c := 0, 0
	for _, r := range results {
		n += len(r.Rows)
		c += len(r.Calls)
	}
	fmt.Fprintf(stderr, "benchcmp programs: %d flow rows, %d calls rows in %s\n", n, c, time.Since(start).Round(time.Second))
	return 0
}

func outputPrograms(stdout io.Writer, results []progResult, calls bool, tsvFile, callsTSV, jsonFile, summaryFile string) error {
	j := countPrograms(results, calls)
	to := func(name string, f func(io.Writer) error) error {
		if name == "-" {
			return f(stdout)
		}
		return writeTo(name, f)
	}
	if err := to(tsvFile, func(w io.Writer) error { return WriteProgTSV(w, results) }); err != nil {
		return err
	}
	if calls {
		if err := to(callsTSV, func(w io.Writer) error { return WriteProgCallsTSV(w, results) }); err != nil {
			return err
		}
	}
	if err := to(jsonFile, func(w io.Writer) error { return WriteProgJSON(w, j) }); err != nil {
		return err
	}
	return to(summaryFile, func(w io.Writer) error { return WriteProgSummary(w, j) })
}
