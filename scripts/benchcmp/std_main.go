package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// stdMain is `benchcmp std`: it runs rivus on the fixtures of the standard library of rivus-bench (stdlib/<lang>/<kind>: one call of one std function and
// nothing else, v0.15.0) and classifies their flow rows with the classes of the table of the flows, per language, kind (strings, format, encoding, errors)
// and carry. It measures whether rivus's model of a std function carries a value as the function does. A row that flows is match, match_caveat, silent_miss
// or uncertain_miss; carry derived (a length, an index: an int that the value decides) is a flow too, and counted by itself so that a miss of it can be read.
// A row of carry none does not flow (a control): false_positive, uncertain_false_positive or control_ok. It never changes the tables of the other
// measurements: it has a ratchet of its own (std-ratchet). The ground truth of the calls is empty for now; a row in it fails the command.
func stdMain(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("benchcmp std", flag.ContinueOnError)
	fs.SetOutput(stderr)
	bench := fs.String("bench", os.Getenv("RIVUS_BENCH"), "checkout of rivus-bench (default $RIVUS_BENCH)")
	rivus := fs.String("rivus", "rivus", "the rivus command")
	langs := fs.String("lang", "go,dart,rust", "languages: a comma separated list of "+strings.Join(langNames(), ", ")+" (one with no stdlib/ in the checkout is not measured)")
	workers := fs.Int("workers", 4, "kinds analysed at once")
	tsvFile := fs.String("tsv", "", "write the flow rows to this file (- is the standard output)")
	jsonFile := fs.String("json", "", "write the counts per language, kind and carry as JSON to this file (- is the standard output)")
	summaryFile := fs.String("summary", "-", "write the Markdown section to this file (- is the standard output, empty is none)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *bench == "" {
		fmt.Fprintln(stderr, "usage: benchcmp std -bench DIR [-rivus CMD] [-lang go] [-tsv FILE] [-json FILE] [-summary FILE]")
		return 2
	}
	start := time.Now()
	results, err := runStd(*langs, *rivus, *bench, *workers)
	if err == nil {
		j := countStd(results)
		to := func(name string, f func(io.Writer) error) error {
			if name == "-" {
				return f(stdout)
			}
			return writeTo(name, f)
		}
		if err = to(*tsvFile, func(w io.Writer) error { return WriteStdTSV(w, results) }); err == nil {
			if err = to(*jsonFile, func(w io.Writer) error { return WriteStdJSON(w, j) }); err == nil {
				err = to(*summaryFile, func(w io.Writer) error { return WriteStdSummary(w, j) })
			}
		}
	}
	if err != nil {
		fmt.Fprintln(stderr, "benchcmp std:", err)
		return 1
	}
	n := 0
	for _, r := range results {
		n += len(r.Rows)
	}
	fmt.Fprintf(stderr, "benchcmp std: %d flow rows in %s\n", n, time.Since(start).Round(time.Second))
	return 0
}
