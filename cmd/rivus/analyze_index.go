package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/yagihash/rivus/internal/graphdb"
)

// indexCmd is "rivus index".
type indexCmd struct {
	o          analyzeOpts
	out, graph *string
	db         *string
	taintFlag  *bool
	flow       *bool
}

func indexFlags(fs *flag.FlagSet) *indexCmd {
	c := &indexCmd{}
	c.o.register(fs)
	c.out = fs.String("o", "", "with -taint: the JSON index to write (default: index.json beside the default graph file, in the user's cache by the absolute path of -C; never in the analysed directory)")
	c.graph = fs.String("graph", "", "the graph file to write (default: in the user's cache, by the absolute path of -C)")
	c.taintFlag = fs.Bool("taint", false, "also run the taint analysis (slow) and write its result as the JSON index that query -index and resolve -index read (-o implies it)")
	describe(fs, "taint", flagInfo{Not: "what to write: also the result of the taint analysis"})
	c.db = fs.String("db", "", "the same as -graph: the database file to write")
	c.flow = fs.Bool("flow", false, "also run the taint analysis (slow) and write its findings and uncertainties into the database file (the JSON index is written only with -taint or -o)")
	describe(fs, "flow", flagInfo{Not: "what to write: also the findings of the taint analysis"})
	usual(fs, "o", "graph", "taint", "db", "flow")
	kind(fs, "file", "o", "graph", "db")
	return c
}

func runIndex(args []string) error {
	fs := flag.NewFlagSet("index", flag.ExitOnError)
	c := indexFlags(fs)
	prepareFlags(fs, args)
	fs.Parse(args)
	pats := c.o.takeArgs(fs, args)
	o, out, graph, taintFlag := &c.o, c.out, c.graph, c.taintFlag
	// -o has always meant the JSON index: it is not left out silently
	taint := taintFlag
	if *out != "" {
		t := true
		taint = &t
	}
	gp, err := dbAlias(*graph, *c.db)
	if err != nil {
		return err
	}
	path, err := graphFile(gp, o)
	if err != nil {
		return err
	}
	started := time.Now()
	var counts *graphdb.Counts
	o.afterRead = o.graphIndexer(path, pats, started, func(c *graphdb.Counts) { counts = c })
	o.structureOnly = !*taint && !*c.flow

	rep, err := o.analyze(pats)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "rivus: wrote %s (%d functions, %d call sites, %d edges, %d sites, %d files read, %d ms)\n",
		path, counts.Funcs, counts.CallSites, counts.Edges, counts.Sites, counts.Files, time.Since(started).Milliseconds())
	if m := o.extractMetrics; m.irBytes > 0 {
		// the stream of the extractor and what each side cost (the extractor's time and the core's; they overlap when the IR goes to disk)
		fmt.Fprintf(os.Stderr, "rivus: extractor: %s, rivus total %d ms\n", m.summary(), time.Since(started).Milliseconds())
	}
	if !*taint && *c.flow {
		fmt.Fprintf(os.Stderr, "rivus: wrote %d findings and %d uncertainties into %s\n", len(rep.Findings), len(rep.Uncertainties), path)
		return incomplete(rep)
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
	return incomplete(rep)
}

// dbAlias is the graph file that -graph and its alias -db name: both may be given when they are the same.
func dbAlias(graph, db string) (string, error) {
	if graph != "" && db != "" && !samePath(graph, db) {
		return "", fmt.Errorf("-graph and -db are the same flag and name different files (%s, %s)", graph, db)
	}
	if db != "" {
		return db, nil
	}
	return graph, nil
}

// samePath says that two spellings name the same file (x.db and ./x.db), by their absolute, cleaned paths.
func samePath(a, b string) bool {
	if pa, err := filepath.Abs(a); err == nil {
		a = pa
	}
	if pb, err := filepath.Abs(b); err == nil {
		b = pb
	}
	return filepath.Clean(a) == filepath.Clean(b)
}
