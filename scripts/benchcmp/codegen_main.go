package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// codegenMain is `benchcmp codegen`: it runs rivus on the codegen set of rivus-bench (codegen/<lang>/fixtures/<shape>--<mechanism>: a value that goes through
// code that a tool wrote (go generate, a Dart part file, a Rust macro), v0.44.0) and classifies its flow rows and its calls rows with the classes of the table of
// the flows and of the calls, per shape and per fixture. A fixture has pairs of a flow and its control, so the pairs that rivus tells apart are counted as
// the axes do. It never changes the table of truth/<lang> or its ratchet: the codegen set has a ratchet of its own (codegen-ratchet).
func codegenMain(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("benchcmp codegen", flag.ContinueOnError)
	fs.SetOutput(stderr)
	bench := fs.String("bench", os.Getenv("RIVUS_BENCH"), "checkout of rivus-bench (default $RIVUS_BENCH)")
	rivus := fs.String("rivus", "rivus", "the rivus command")
	langs := fs.String("lang", "go,dart", "languages: a comma separated list of "+strings.Join(langNames(), ", "))
	workers := fs.Int("workers", 4, "fixtures analysed at once")
	tsvFile := fs.String("tsv", "", "write the flow rows to this file (- is the standard output)")
	callsTSV := fs.String("calls-tsv", "", "write the calls rows to this file (- is the standard output)")
	jsonFile := fs.String("json", "", "write the counts per language, shape and fixture as JSON to this file (- is the standard output)")
	summaryFile := fs.String("summary", "-", "write the Markdown section to this file (- is the standard output, empty is none)")
	addLangFlags(fs)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	shareCPUs(*workers)
	if *bench == "" {
		fmt.Fprintln(stderr, "usage: benchcmp codegen -bench DIR [-rivus CMD] [-lang go,dart] [-tsv FILE] [-calls-tsv FILE] [-json FILE] [-summary FILE]")
		return 2
	}
	start := time.Now()
	results, err := runCodegen(*langs, *rivus, *bench, *workers)
	var j codegenJSON
	if err == nil {
		j, err = countCodegen(results)
	}
	to := func(name string, f func(io.Writer) error) error {
		if name == "-" {
			return f(stdout)
		}
		return writeTo(name, f)
	}
	if err == nil {
		err = to(*tsvFile, func(w io.Writer) error { return WriteCodegenTSV(w, results) })
	}
	if err == nil {
		err = to(*callsTSV, func(w io.Writer) error { return WriteCodegenCallsTSV(w, results) })
	}
	if err == nil {
		err = to(*jsonFile, func(w io.Writer) error { return WriteCodegenJSON(w, j) })
	}
	if err == nil {
		err = to(*summaryFile, func(w io.Writer) error { return WriteCodegenSummary(w, j) })
	}
	if err != nil {
		fmt.Fprintln(stderr, "benchcmp codegen:", err)
		return 1
	}
	n, c := 0, 0
	for _, r := range results {
		n += len(r.Rows)
		c += len(r.Calls)
	}
	fmt.Fprintf(stderr, "benchcmp codegen: %d flow rows, %d calls rows in %s\n", n, c, time.Since(start).Round(time.Second))
	return 0
}
