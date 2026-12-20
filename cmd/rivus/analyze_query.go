package main

import (
	"flag"
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/report"
)

// queryCmd is "rivus query".
type queryCmd struct {
	o                                     analyzeOpts
	sink, source, site, index, db, detail *string
	stale                                 *bool
}

func queryFlags(fs *flag.FlagSet) *queryCmd {
	c := &queryCmd{}
	c.o.register(fs)
	c.sink = fs.String("sink", "", "which sources can reach this sink symbol")
	c.source = fs.String("source", "", "which sinks can be reached from this source symbol")
	c.site = fs.String("site", "", "ID of a site (see \"rivus sites\")")
	c.index = fs.String("index", "", "answer from a saved index instead of analysing the source")
	c.db = fs.String("db", "", "answer from a graph file with the flow layer (written by `index -flow` or `analyze -db`) instead of analysing the source")
	c.detail = fs.String("detail", report.DetailSnippet, "level of detail: "+orList(report.DetailLevels, false))
	c.stale = registerStale(fs)
	usual(fs, "sink", "source", "site", "index", "db", "detail")
	kind(fs, "file", "index", "db")
	kind(fs, "enum:detail", "detail")
	return c
}

func runQuery(args []string) error {
	fs := flag.NewFlagSet("query", flag.ExitOnError)
	c := queryFlags(fs)
	prepareFlags(fs, args)
	fs.Parse(args)
	pats := c.o.takeArgs(fs, args)
	o, sink, source, site, index, db, detail := &c.o, c.sink, c.source, c.site, c.index, c.db, c.detail

	q := report.Query{Sink: *sink, Source: *source, Site: *site}
	if err := q.Validate(); err != nil {
		return err
	}
	if err := report.ValidDetail(*detail); err != nil {
		return err
	}
	var rep *report.Report
	var err error
	var queryNotes, staleReasons []string
	saved, via := *index != "" || *db != "", "-index"
	if *db != "" {
		via = "-db"
	}
	if *index != "" && *db != "" {
		return fmt.Errorf("query answers from one saved result: -index and -db cannot be combined")
	}
	if saved {
		// The saved result is the answer's source: nothing is analysed, so the flags
		// that steer an analysis, and the packages, have no effect. They are
		// refused rather than ignored.
		own := map[string]bool{"sink": true, "source": true, "site": true, "index": true, "db": true, "detail": true, "stale": true}
		if *db != "" {
			own["C"] = true // where the source is, to hold the file against
		}
		var ignored []string
		fs.Visit(func(f *flag.Flag) {
			if !own[f.Name] {
				ignored = append(ignored, "-"+f.Name)
			}
		})
		if len(ignored) > 0 || fs.NArg() > 0 {
			return fmt.Errorf("query %s answers from the saved %s and analyses nothing: %s cannot be combined with it", via, strings.TrimPrefix(via, "-"), strings.Join(append(ignored, fs.Args()...), " "))
		}
		if *db != "" {
			rep, err = reportFromDB(*db)
			if err == nil {
				staleReasons, err = checkDBFresh(fs, o, *db, *c.stale)
			}
		} else {
			if *c.stale {
				return fmt.Errorf("query -stale is for -db: an index (-index) is not held against the source")
			}
			rep, err = report.Load(*index)
		}
	} else {
		if *c.stale {
			return fmt.Errorf("query -stale is for -db")
		}
		var reused []string
		if q.Sink != "" {
			o.onRules = func(r *model.Rules) { reused = mergeSorted(reused, dropShadowedQuerySink(r)) }
		}
		rep, err = o.analyze(pats, adHocRules(q)...)
		if err == nil && len(reused) > 0 {
			queryNotes = append(queryNotes, "the symbol already has a sink rule ("+strings.Join(reused, ", ")+"): the query used that rule's sites, "+
				"arguments and labels instead of adding a site of its own, so a source whose label the rule does not accept is not in the answer")
		}
	}
	if err != nil {
		return err
	}
	res, err := rep.Run(q)
	if err != nil {
		return err
	}
	res.Notes = append(res.Notes, queryNotes...)
	if len(staleReasons) > 0 {
		res.Stale, res.StaleReasons = true, staleReasons
	}
	if saved && len(res.Matched) == 0 && (q.Sink != "" || q.Source != "") {
		what, answers, again := "index", "an index answers", "index again"
		if via == "-db" {
			what, answers, again = "db", "a db answers", "write the db again (rivus index -flow -db)"
		}
		res.Notes = append(res.Notes, "the "+what+" holds no site of this symbol: "+answers+" only for the symbols that its rules name, "+
			"so this is not \"nothing reaches it\". Query the source (without "+via+"), or "+again+" with a rule for the symbol")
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
	if saved {
		return nil // a saved result was not analysed now
	}
	return incomplete(rep)
}

// queryCategory is the category of the sink that a sink query adds.
const queryCategory = "query"

// adHocRules lets a one-sided query name a symbol that no rule mentions: a
// sink query makes the symbol a sink for any label, a source query makes
// its result a source.
func adHocRules(q report.Query) []*model.RuleSet {
	rs := &model.RuleSet{Name: "query", Origin: "query"}
	if q.Sink != "" {
		rs.Sinks = append(rs.Sinks, model.Sink{Symbol: q.Sink, Category: queryCategory})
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
	o                    analyzeOpts
	bookmarks, index, db *string
	stale                *bool
}

func resolveFlags(fs *flag.FlagSet) *resolveCmd {
	c := &resolveCmd{}
	c.o.register(fs)
	c.bookmarks = fs.String("bookmarks", "", "file with the bookmarks: sites or findings as rivus printed them (- for stdin)")
	c.index = fs.String("index", "", "resolve against a saved index of the current code instead of analysing the source")
	c.db = fs.String("db", "", "resolve against a graph file with the flow layer (written by `index -flow` or `analyze -db`) of the current code instead of analysing the source")
	c.stale = registerStale(fs)
	usual(fs, "bookmarks", "index", "db")
	kind(fs, "file", "bookmarks", "index", "db")
	return c
}

func runResolve(args []string) error {
	fs := flag.NewFlagSet("resolve", flag.ExitOnError)
	c := resolveFlags(fs)
	prepareFlags(fs, args)
	fs.Parse(args)
	pats := c.o.takeArgs(fs, args)
	o, bookmarks, index, db := &c.o, c.bookmarks, c.index, c.db
	if *index != "" && *db != "" {
		return fmt.Errorf("resolve answers from one saved result: -index and -db cannot be combined")
	}
	if *bookmarks == "" {
		return fmt.Errorf("resolve needs -bookmarks")
	}
	bms, err := report.ReadBookmarks(*bookmarks)
	if err != nil {
		return err
	}
	var rep *report.Report
	saved := *index != "" || *db != ""
	var staleReasons []string
	if *c.stale && *db == "" {
		return fmt.Errorf("resolve -stale is for -db")
	}
	if *db != "" {
		rep, err = reportFromDB(*db)
		if err == nil {
			staleReasons, err = checkDBFresh(fs, o, *db, *c.stale)
		}
	} else if *index != "" {
		rep, err = report.Load(*index)
	} else {
		rep, err = o.analyze(pats)
	}
	if err != nil {
		return err
	}
	res := rep.Resolve(bms)
	if len(staleReasons) > 0 {
		res.Stale, res.StaleReasons = true, staleReasons
	}
	if err := writeJSON(os.Stdout, res); err != nil {
		return err
	}
	if saved {
		return nil
	}
	return incomplete(rep)
}

// dropShadowedQuerySink removes the sink that "query -sink" added for a symbol that a rule already makes a sink: the
// call has the site of that rule, and a second one would make a second site and a second finding for the one call. It
// returns the categories of the rules that are used instead.
func dropShadowedQuerySink(rules *model.Rules) []string {
	var used []string
	for sym, sinks := range rules.Sinks {
		var keep []model.Sink
		var cats []string
		for _, s := range sinks {
			if s.Category == queryCategory {
				continue
			}
			keep = append(keep, s)
			if !slices.Contains(cats, s.Category) {
				cats = append(cats, s.Category)
			}
		}
		if len(keep) == 0 || len(keep) == len(sinks) {
			continue
		}
		rules.Sinks[sym] = keep
		for _, c := range cats {
			if !slices.Contains(used, c) {
				used = append(used, c)
			}
		}
	}
	sort.Strings(used)
	return used
}

// mergeSorted is the sorted union of two lists of names (the query's sink is dropped from the rules once before the packs are
// added and once after: the categories of both are told).
func mergeSorted(a, b []string) []string {
	for _, s := range b {
		if !slices.Contains(a, s) {
			a = append(a, s)
		}
	}
	sort.Strings(a)
	return a
}
