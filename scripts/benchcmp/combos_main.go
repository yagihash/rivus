package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"
)

// combosMain is `benchcmp combos`: it classifies the rows of the combos of rivus-bench (combos/<lang>/truth: the syntax of a row written inside a
// context, v0.6.0) with the classes of the flow rows and of the calls, and counts them per context. It never changes the table of truth/<lang> or its
// ratchet: the combos have a ratchet of their own (combos-ratchet, combos_ratchet.go).
func combosMain(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("benchcmp combos", flag.ContinueOnError)
	fs.SetOutput(stderr)
	bench := fs.String("bench", os.Getenv("RIVUS_BENCH"), "checkout of rivus-bench (default $RIVUS_BENCH)")
	rivus := fs.String("rivus", "rivus", "the rivus command")
	langs := fs.String("lang", "go,dart", "languages: a comma separated list of "+strings.Join(langNames(), ", "))
	workers := fs.Int("workers", 4, "fixtures analysed at once")
	dir := fs.String("dir", "both", "directions to measure: arg, ret, xmod, async, dyn, nest, try or both (both is every direction at once, which CI does not do: it measures them in jobs of their own)")
	calls := fs.Bool("calls", true, "measure the calls rows too (rivus graph calls on the graph of the same analysis)")
	tsvFile := fs.String("tsv", "", "write the flow rows to this file (- is the standard output)")
	callsTSV := fs.String("calls-tsv", "", "write the calls rows to this file (- is the standard output)")
	jsonFile := fs.String("json", "", "write the counts per language and context as JSON to this file (- is the standard output)")
	summaryFile := fs.String("summary", "-", "write the Markdown section to this file (- is the standard output, empty is none)")
	fs.BoolVar(&defaultFlags, "default-flags", false, "measure without -numeric-taint and only the flow rows of type string (as benchcmp -default-flags)")
	addLangFlags(fs)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	shareCPUs(*workers)
	if *bench == "" {
		fmt.Fprintln(stderr, "usage: benchcmp combos -bench DIR [-rivus CMD] [-lang go,dart] [-dir arg|ret|xmod|async|dyn|nest|try|both] [-calls=false] [-default-flags] [-tsv FILE] [-calls-tsv FILE] [-json FILE] [-summary FILE]")
		return 2
	}
	dirs, err := parseComboDirs(*dir)
	if err != nil {
		fmt.Fprintln(stderr, "benchcmp combos:", err)
		return 2
	}
	start := time.Now()
	results, err := runCombos(*langs, *rivus, *bench, *workers, *calls, dirs...)
	if err == nil {
		err = outputCombos(stdout, results, *calls, *tsvFile, *callsTSV, *jsonFile, *summaryFile)
	}
	if err != nil {
		fmt.Fprintln(stderr, "benchcmp combos:", err)
		return 1
	}
	n, c := 0, 0
	for _, r := range results {
		n += len(r.Rows)
		c += len(r.Calls)
	}
	fmt.Fprintf(stderr, "benchcmp combos: %d flow rows, %d calls rows in %s\n", n, c, time.Since(start).Round(time.Second))
	return 0
}

func outputCombos(stdout io.Writer, results []comboResult, calls bool, tsvFile, callsTSV, jsonFile, summaryFile string) error {
	j := countCombos(results, calls)
	to := func(name string, f func(io.Writer) error) error {
		if name == "-" {
			return f(stdout)
		}
		return writeTo(name, f)
	}
	if err := to(tsvFile, func(w io.Writer) error { return WriteComboTSV(w, results) }); err != nil {
		return err
	}
	if calls {
		if err := to(callsTSV, func(w io.Writer) error { return WriteComboCallsTSV(w, results) }); err != nil {
			return err
		}
	}
	if err := to(jsonFile, func(w io.Writer) error { return WriteComboJSON(w, j) }); err != nil {
		return err
	}
	return to(summaryFile, func(w io.Writer) error { return WriteComboSummary(w, j) })
}

// parseComboDirs reads -dir: one direction (arg, ret, xmod, async, dyn, nest or try), or both (nil: every direction).
func parseComboDirs(s string) ([]string, error) {
	switch s {
	case "both":
		return nil, nil
	}
	if slices.Contains(comboDirs, s) {
		return []string{s}, nil
	}
	return nil, fmt.Errorf("-dir %q must be %s or both", s, strings.Join(comboDirs, ", "))
}
