package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// axesMain is `benchcmp axes`: it runs rivus on the axes of rivus-bench (axes/<lang>/fixtures/<axis>--<variant>: for each of eight axes of the value flow, a few
// variants, and in each, for each type of the axis (int and string; writer has string only), a flow and its control that differs from it in one thing, and in some variants a second control) and classifies the flow rows with the classes
// of the table of the flows, per axis and per variant. A tool that follows the flow but does not model the axis reports the control too, so what is counted is
// how many controls are still reported as nothing (control_ok) and how many pairs the tool tells apart (axisCell). Only the flow rows are measured; the
// calls rows of the axes (axis-calls) are not. It never changes the table of truth/<lang> or its ratchet: the axes have a ratchet of their own (axes-ratchet).
func axesMain(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("benchcmp axes", flag.ContinueOnError)
	fs.SetOutput(stderr)
	bench := fs.String("bench", os.Getenv("RIVUS_BENCH"), "checkout of rivus-bench (default $RIVUS_BENCH)")
	rivus := fs.String("rivus", "rivus", "the rivus command")
	langs := fs.String("lang", "go,dart", "languages: a comma separated list of "+strings.Join(langNames(), ", "))
	workers := fs.Int("workers", 4, "fixtures analysed at once")
	tsvFile := fs.String("tsv", "", "write the flow rows to this file (- is the standard output)")
	jsonFile := fs.String("json", "", "write the counts per language, axis and fixture as JSON to this file (- is the standard output)")
	summaryFile := fs.String("summary", "-", "write the Markdown section to this file (- is the standard output, empty is none)")
	addLangFlags(fs)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	shareCPUs(*workers)
	if *bench == "" {
		fmt.Fprintln(stderr, "usage: benchcmp axes -bench DIR [-rivus CMD] [-lang go,dart] [-tsv FILE] [-json FILE] [-summary FILE]")
		return 2
	}
	start := time.Now()
	results, err := runAxes(*langs, *rivus, *bench, *workers)
	var j axesJSON
	if err == nil {
		j, err = countAxes(results)
	}
	to := func(name string, f func(io.Writer) error) error {
		if name == "-" {
			return f(stdout)
		}
		return writeTo(name, f)
	}
	if err == nil {
		err = to(*tsvFile, func(w io.Writer) error { return WriteAxesTSV(w, results) })
	}
	if err == nil {
		err = to(*jsonFile, func(w io.Writer) error { return WriteAxesJSON(w, j) })
	}
	if err == nil {
		err = to(*summaryFile, func(w io.Writer) error { return WriteAxesSummary(w, j) })
	}
	if err != nil {
		fmt.Fprintln(stderr, "benchcmp axes:", err)
		return 1
	}
	n := 0
	for _, r := range results {
		n += len(r.Rows)
	}
	fmt.Fprintf(stderr, "benchcmp axes: %d flow rows in %s\n", n, time.Since(start).Round(time.Second))
	return 0
}
