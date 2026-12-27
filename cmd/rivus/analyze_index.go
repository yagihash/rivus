package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/yagihash/rivus/internal/graphdb"
	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/taint"
)

// indexCmd is "rivus index".
type indexCmd struct {
	o     analyzeOpts
	db    *string
	flow  *bool
	irOut *string
}

func indexFlags(fs *flag.FlagSet) *indexCmd {
	c := &indexCmd{o: newAnalyzeOpts()}
	c.o.register(fs)
	c.db = fs.String("db", "", "the database file to write (default: in the user's cache, by the absolute path of -C)")
	c.flow = fs.Bool("flow", false, "also run the taint analysis (slow) and write its findings and uncertainties into the database file")
	c.irOut = fs.String("ir-out", "", "also write the IR that the Dart or Rust extractor made to this file (the form that -ir reads); a Go run has none")
	describe(fs, "ir-out", flagInfo{Not: "what to write: a copy of the extractor's stream; the database file is the same"})
	describe(fs, "flow", flagInfo{Not: "what to write: also the findings of the taint analysis"})
	usual(fs, "db", "flow")
	diagnostic(fs, "ir-out")
	kind(fs, "file", "db", "ir-out")
	return c
}

func runIndex(args []string) error {
	fs := flag.NewFlagSet("index", flag.ExitOnError)
	c := indexFlags(fs)
	prepareFlags(fs, args)
	fs.Parse(args)
	pats := c.o.takeArgs(fs, args)
	o := &c.o
	defer o.guardRun()()
	o.irOut = *c.irOut
	if err := o.removeStaleIROut(); err != nil {
		return err
	}
	path, err := graphFile(*c.db, o)
	if err != nil {
		return err
	}
	started := time.Now()
	var counts *graphdb.Counts
	o.afterRead = o.graphIndexer(path, pats, started, func(c *graphdb.Counts) { counts = c })
	o.structureOnly = !*c.flow

	rep, err := o.analyze(pats)
	if err != nil {
		return err
	}
	if counts == nil && rep != nil {
		return incomplete(rep) // stopped before the file was written (-stop-memory)
	}
	if o.irOut != "" && o.irOutUsed == "" {
		return fmt.Errorf("-ir-out: no extractor ran, so there is no IR to write (only a Dart or Rust run has one)")
	}
	fmt.Fprintf(os.Stderr, "rivus: wrote %s (%d functions, %d call sites, %d edges, %d sites, %d files read, %d ms)\n",
		path, counts.Funcs, counts.CallSites, counts.Edges, counts.Sites, counts.Files, time.Since(started).Milliseconds())
	if m := o.extractMetrics; m.irBytes > 0 {
		// the stream of the extractor and what each side cost (the extractor's time and the core's; they overlap when the IR goes to disk)
		fmt.Fprintf(os.Stderr, "rivus: extractor: %s, rivus total %d ms\n", m.summary(), time.Since(started).Milliseconds())
	}
	for _, l := range o.extractMetrics.langs {
		// the stages and the totals (-verbose names the packages too)
		fmt.Fprintf(os.Stderr, "rivus: extract: %s\n", l.Lines()[0])
	}
	if *c.flow {
		stored := rep.Findings[:len(rep.Findings)-c.o.unstored]
		fmt.Fprintf(os.Stderr, "rivus: wrote %s and %d uncertainties into %s\n", findingsCount(stored), len(rep.Uncertainties), path)
		return incomplete(rep)
	}
	fmt.Fprintln(os.Stderr, "rivus: the file has the structure layer only (functions, call sites, edges, sites): there is no flow layer, so it holds no findings and says nothing of whether the code has any. -flow runs the analysis and writes its result into the file")
	return nil
}

// findingsCount is how many findings there are, with the number of flows when findings share one.
func findingsCount(findings []*taint.Finding) string {
	n, flows := len(findings), report.CountFlows(findings)
	if flows == n {
		return fmt.Sprintf("%d findings", n)
	}
	return fmt.Sprintf("%d findings (%d flows)", n, flows)
}
