package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/yagihash/rivus/internal/graphdb"
)

// indexCmd is "rivus index".
type indexCmd struct {
	o          analyzeOpts
	out, graph *string
	taintFlag  *bool
}

func indexFlags(fs *flag.FlagSet) *indexCmd {
	c := &indexCmd{}
	c.o.register(fs)
	c.out = fs.String("o", "", "with -taint: the JSON index to write (default: index.json beside the default graph file, in the user's cache by the absolute path of -C; never in the analysed directory)")
	c.graph = fs.String("graph", "", "the graph file to write (default: in the user's cache, by the absolute path of -C)")
	c.taintFlag = fs.Bool("taint", false, "also run the taint analysis (slow) and write its result as the JSON index that query -index and resolve -index read (-o implies it)")
	describe(fs, "taint", flagInfo{Not: "what to write: also the result of the taint analysis"})
	usual(fs, "o", "graph", "taint")
	kind(fs, "file", "o", "graph")
	return c
}

func runIndex(args []string) error {
	fs := flag.NewFlagSet("index", flag.ExitOnError)
	c := indexFlags(fs)
	prepareFlags(fs, args)
	fs.Parse(args)
	o, out, graph, taintFlag := &c.o, c.out, c.graph, c.taintFlag
	// -o has always meant the JSON index: it is not left out silently
	taint := taintFlag
	if *out != "" {
		t := true
		taint = &t
	}
	path, err := graphFile(*graph, o)
	if err != nil {
		return err
	}
	started := time.Now()
	var counts *graphdb.Counts
	o.afterRead = o.graphIndexer(path, fs.Args(), started, func(c *graphdb.Counts) { counts = c })
	o.structureOnly = !*taint

	rep, err := o.analyze(fs.Args())
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "rivus: wrote %s (%d functions, %d call sites, %d edges, %d sites, %d files read, %d ms)\n",
		path, counts.Funcs, counts.CallSites, counts.Edges, counts.Sites, counts.Files, time.Since(started).Milliseconds())
	if m := o.extractMetrics; m.irBytes > 0 {
		// the stream of the extractor and what each side cost (the extractor's time and the core's; they overlap when the IR goes to disk)
		fmt.Fprintf(os.Stderr, "rivus: extractor: %d bytes of IR, extractor %d ms, rivus read %d ms, rivus total %d ms\n",
			m.irBytes, m.extractor.Milliseconds(), m.read.Milliseconds(), time.Since(started).Milliseconds())
	}
	if !*taint {
		fmt.Fprintln(os.Stderr, "rivus: the file has the structure layer only (functions, call sites, edges, sites): there is no taint layer, so it holds no findings and says nothing of whether the code has any. -taint runs the analysis and writes the JSON index")
		return nil
	}
	jpath := *out
	if jpath == "" {
		jpath, err = indexCachePath(o.dir)
		if err != nil {
			return err
		}
	}
	if err := rep.Save(jpath); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "rivus: wrote %s (%d sites, %d findings, %d uncertainties, %d ms)\n",
		jpath, len(rep.Sites), len(rep.Findings), len(rep.Uncertainties), rep.Stats.DurationMilli)
	fmt.Fprintln(os.Stderr, "rivus: the taint layer is in the JSON index, not in the graph file (it will move there)")
	return incomplete(rep)
}
