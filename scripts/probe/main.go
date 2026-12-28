// Command probe analyses chosen functions of a library, with what they call, and says where their bodies and the rows of
// a model agree (internal/probe). It is a tool for whoever writes rows and no part of rivus.
//
// The packages of -pkg have to be among what -load reaches, in the module of -dir: run it in a project that imports the
// library. A package that -load itself names is analysed as the project's own code, which follows calls deeper than in a
// dependency.
//
//	go run ./scripts/probe -dir ../project -pkg example.com/lib -rules rows.yaml
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/yagihash/rivus/internal/probe"
)

type list []string

func (l *list) String() string     { return strings.Join(*l, " ") }
func (l *list) Set(v string) error { *l = append(*l, v); return nil }

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:], os.Stdout)
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "probe:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, out io.Writer) error {
	var cfg probe.Config
	fs := flag.NewFlagSet("probe", flag.ContinueOnError)
	fs.StringVar(&cfg.Dir, "dir", ".", "the directory of the module to load in")
	fs.Var((*list)(&cfg.Load), "load", "a pattern of the packages to load (repeatable; default ./...)")
	fs.Var((*list)(&cfg.Packages), "pkg", "an import path whose exported functions and methods are probed (repeatable)")
	fs.Var((*list)(&cfg.Funcs), "func", "the symbol of one function to probe (repeatable)")
	fs.Var((*list)(&cfg.RuleFiles), "rules", "a rule file whose rows are compared, beside the built-in ones (repeatable)")
	fs.BoolVar(&cfg.Whole, "whole", false, "analyse what the loaded packages reach too, not only what the probed functions reach")
	fs.BoolVar(&cfg.Numeric, "numeric", false, "analyse as rivus analyze -numeric-taint does and compare the numeric_flows of the rows too")
	matches := fs.Bool("matches", false, "print the flows that agree too")
	summaries := fs.String("summaries", "", "write one line for the summary of each analysed function to this file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if len(cfg.Packages)+len(cfg.Funcs) == 0 {
		return fmt.Errorf("nothing to probe: give -pkg or -func")
	}
	r, err := probe.Run(ctx, cfg)
	if err != nil {
		return err
	}
	if *summaries != "" {
		var b strings.Builder
		for _, id := range slices.Sorted(maps.Keys(r.Summaries)) {
			fmt.Fprintf(&b, "%s\t%s\n", id, r.Summaries[id])
		}
		if err := os.WriteFile(*summaries, []byte(b.String()), 0o644); err != nil {
			return err
		}
	}
	return print(out, r, *matches)
}

func print(out io.Writer, r *probe.Report, matches bool) error {
	counts := map[probe.Verdict]int{}
	for _, f := range r.Funcs {
		why := ""
		if f.Why != "" {
			why = " (" + f.Why + ")"
		}
		for _, e := range f.Entries {
			counts[e.Verdict]++
			if matches || e.Verdict != probe.Match {
				mark := ""
				if e.Numeric {
					mark = " (numeric flow)"
				}
				if e.FieldsOnly {
					mark += " (the rows say a field only)"
				}
				fmt.Fprintf(out, "%s: %s -> %s: %s%s%s\n", f.Symbol, e.From, orNothing(e.To), e.Verdict, mark, why)
			}
		}
	}
	for _, s := range r.Missing {
		fmt.Fprintf(out, "%s: no row\n", s)
	}
	for _, v := range []probe.Verdict{probe.Match, probe.NotInRow, probe.NotInBody, probe.CannotConfirm} {
		fmt.Fprintf(out, "%s: %d\n", v, counts[v])
	}
	s := r.Stats
	_, err := fmt.Fprintf(out, "targets: %d, without a row: %d\nanalysed functions: %d, summary_elems: %d\nload %s, build %s, analyze %s\n",
		len(r.Funcs), len(r.Missing), s.Functions, s.SummaryElems,
		s.Load.Round(time.Millisecond), s.Build.Round(time.Millisecond), s.Analyze.Round(time.Millisecond))
	return err
}

func orNothing(s string) string {
	if s == "" {
		return "nothing"
	}
	return s
}
