package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/report"
)

// queryCmd is "rivus query".
type queryCmd struct {
	o                                 analyzeOpts
	sink, source, site, index, detail *string
}

func queryFlags(fs *flag.FlagSet) *queryCmd {
	c := &queryCmd{}
	c.o.register(fs)
	c.sink = fs.String("sink", "", "which sources can reach this sink symbol")
	c.source = fs.String("source", "", "which sinks can be reached from this source symbol")
	c.site = fs.String("site", "", "ID of a site (see \"rivus sites\")")
	c.index = fs.String("index", "", "answer from a saved index instead of analysing the source")
	c.detail = fs.String("detail", report.DetailSnippet, "level of detail: "+orList(report.DetailLevels, false))
	usual(fs, "sink", "source", "site", "index", "detail")
	kind(fs, "file", "index")
	kind(fs, "enum:detail", "detail")
	return c
}

func runQuery(args []string) error {
	fs := flag.NewFlagSet("query", flag.ExitOnError)
	c := queryFlags(fs)
	prepareFlags(fs, args)
	fs.Parse(args)
	o, sink, source, site, index, detail := &c.o, c.sink, c.source, c.site, c.index, c.detail

	q := report.Query{Sink: *sink, Source: *source, Site: *site}
	if err := q.Validate(); err != nil {
		return err
	}
	if err := report.ValidDetail(*detail); err != nil {
		return err
	}
	var rep *report.Report
	var err error
	if *index != "" {
		// The index is the answer's source: nothing is analysed, so the flags
		// that steer an analysis, and the packages, have no effect. They are
		// refused rather than ignored.
		own := map[string]bool{"sink": true, "source": true, "site": true, "index": true, "detail": true}
		var ignored []string
		fs.Visit(func(f *flag.Flag) {
			if !own[f.Name] {
				ignored = append(ignored, "-"+f.Name)
			}
		})
		if len(ignored) > 0 || fs.NArg() > 0 {
			return fmt.Errorf("query -index answers from the saved index and analyses nothing: %s cannot be combined with it", strings.Join(append(ignored, fs.Args()...), " "))
		}
		rep, err = report.Load(*index)
	} else {
		rep, err = o.analyze(fs.Args(), adHocRules(q)...)
	}
	if err != nil {
		return err
	}
	res, err := rep.Run(q)
	if err != nil {
		return err
	}
	if *index != "" && len(res.Matched) == 0 && (q.Sink != "" || q.Source != "") {
		res.Notes = append(res.Notes, "the index holds no site of this symbol: an index answers only for the symbols that its rules name, "+
			"so this is not \"nothing reaches it\". Query the source (without -index), or index again with a rule for the symbol")
	}
	if *detail != "" && *detail != report.DetailSnippet {
		d, err := (&report.Report{SchemaVersion: report.SchemaVersion, Findings: res.Findings}).WithDetail(*detail)
		if err != nil {
			return err
		}
		res.Findings = d.Findings
	}
	if err := writeJSON(os.Stdout, res); err != nil {
		return err
	}
	if *index != "" {
		return nil // a saved index was not analysed now
	}
	return incomplete(rep)
}

// adHocRules lets a one-sided query name a symbol that no rule mentions: a
// sink query makes the symbol a sink for any label, a source query makes
// its result a source.
func adHocRules(q report.Query) []*model.RuleSet {
	rs := &model.RuleSet{Name: "query", Origin: "query"}
	if q.Sink != "" {
		rs.Sinks = append(rs.Sinks, model.Sink{Symbol: q.Sink, Category: "query"})
	}
	if q.Source != "" {
		rs.Sources = append(rs.Sources, model.Source{Kind: model.KindCallResult, Symbol: q.Source, Labels: []string{"queried"}})
	}
	if len(rs.Sinks) == 0 && len(rs.Sources) == 0 {
		return nil
	}
	return []*model.RuleSet{rs}
}

// resolveCmd is "rivus resolve".
type resolveCmd struct {
	o                analyzeOpts
	bookmarks, index *string
}

func resolveFlags(fs *flag.FlagSet) *resolveCmd {
	c := &resolveCmd{}
	c.o.register(fs)
	c.bookmarks = fs.String("bookmarks", "", "file with the bookmarks: sites or findings as rivus printed them (- for stdin)")
	c.index = fs.String("index", "", "resolve against a saved index of the current code instead of analysing the source")
	usual(fs, "bookmarks", "index")
	kind(fs, "file", "bookmarks", "index")
	return c
}

func runResolve(args []string) error {
	fs := flag.NewFlagSet("resolve", flag.ExitOnError)
	c := resolveFlags(fs)
	prepareFlags(fs, args)
	fs.Parse(args)
	o, bookmarks, index := &c.o, c.bookmarks, c.index
	if *bookmarks == "" {
		return fmt.Errorf("resolve needs -bookmarks")
	}
	bms, err := report.ReadBookmarks(*bookmarks)
	if err != nil {
		return err
	}
	var rep *report.Report
	if *index != "" {
		rep, err = report.Load(*index)
	} else {
		rep, err = o.analyze(fs.Args())
	}
	if err != nil {
		return err
	}
	if err := writeJSON(os.Stdout, rep.Resolve(bms)); err != nil {
		return err
	}
	if *index != "" {
		return nil
	}
	return incomplete(rep)
}
