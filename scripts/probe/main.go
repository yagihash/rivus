// Command probe analyses chosen functions of a library, with what they call, and says where their bodies and the rows of
// a model agree (internal/probe). It is a tool for whoever writes rows and no part of rivus.
//
// With -bundled (or -rows with -rules) it compares every function that those rows name, package by package, each in a
// process of its own with a limit of time and memory, and counts what it found:
//
//	go run ./scripts/probe -dir ../project -bundled std
//
// The functions that a limit cut are then compared in a second process, with limits of its own, trusting the rows of
// what they call (probe.Trust); what that finds is printed and counted apart.
//
// -json keeps one line for each package as it ends, and -resume takes up a run that was stopped: the packages that the
// file has are not probed again (but those that failed or could not be loaded). The file holds what one build of probe found with
// one set of flags; after a change of either, write a new one.
//
// The packages of -pkg have to be among what -load reaches, in the module of -dir: run it in a project that imports the
// library. A package that -load itself names is analysed as the project's own code, which follows calls deeper than in a
// dependency.
//
//	go run ./scripts/probe -dir ../project -pkg example.com/lib -rules rows.yaml
package main

import (
	"cmp"
	"context"
	"encoding/json"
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
	"unicode"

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

// childFlag is the first argument of the process of one package (probe.Each); the job follows it.
const childFlag = "-child"

func run(ctx context.Context, args []string, out io.Writer) error {
	if len(args) == 2 && args[0] == childFlag {
		return probe.Child(ctx, args[1])
	}
	var cfg probe.Config
	var lim probe.Limits
	fs := flag.NewFlagSet("probe", flag.ContinueOnError)
	fs.StringVar(&cfg.Dir, "dir", ".", "the directory of the module to load in")
	fs.Var((*list)(&cfg.Load), "load", "a pattern of the packages to load (repeatable; default ./...)")
	fs.Var((*list)(&cfg.Packages), "pkg", "an import path whose exported functions and methods are probed (repeatable)")
	fs.Var((*list)(&cfg.Funcs), "func", "the symbol of one function to probe (repeatable)")
	fs.Var((*list)(&cfg.RuleFiles), "rules", "a rule file whose rows are compared, beside the built-in ones (repeatable)")
	fs.BoolVar(&cfg.Whole, "whole", false, "analyse what the loaded packages reach too, not only what the probed functions reach")
	fs.BoolVar(&cfg.Numeric, "numeric", false, "analyse as rivus analyze -numeric-taint does and compare the numeric_flows of the rows too")
	fs.Var((*list)(&cfg.Bundled), "bundled", `compare the rows of a shipped model file, or of "std" or "packs" (repeatable; package by package)`)
	rows := fs.Bool("rows", false, "compare the functions that the rows of -rules name, package by package")
	fs.DurationVar(&cfg.FuncTimeout, "func-timeout", time.Minute, "the time for one function")
	fs.DurationVar(&lim.Package, "package-timeout", 2*time.Minute, "with -bundled or -rows, the time for one process of a package")
	memory := fs.Uint64("max-memory", 4096, "with -bundled or -rows, the memory of the process of one package in MiB (0: no limit)")
	matches := fs.Bool("matches", false, "print the flows that agree too")
	jsonFile := fs.String("json", "", "with -bundled or -rows, write the report of each package to this file as one JSON line")
	summaries := fs.String("summaries", "", "write one line for the summary of each analysed function to this file")
	resume := fs.Bool("resume", false, "keep what the -json file has and probe the other packages")
	stopAfter := fs.Duration("stop-after", 0, "begin no further package after this time (0: no limit)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *resume && *jsonFile == "" {
		return fmt.Errorf("-resume keeps what the file of -json has: give -json")
	}
	// a flag that does nothing is refused: what it asks for would be lost without a word
	if *rows && len(cfg.RuleFiles) == 0 {
		return fmt.Errorf("-rows compares the rows of -rules: give -rules")
	}
	if len(cfg.Bundled) == 0 && !*rows {
		var idle []string
		fs.Visit(func(f *flag.Flag) {
			switch f.Name {
			case "json", "package-timeout", "max-memory", "stop-after":
				idle = append(idle, "-"+f.Name)
			}
		})
		if len(idle) > 0 {
			return fmt.Errorf("%s go with -bundled or -rows only", strings.Join(idle, ", "))
		}
	}
	if len(cfg.Bundled) > 0 || *rows {
		// a package is loaded with what it imports, and its rows say the targets
		if len(cfg.Load) > 0 || len(cfg.Funcs) > 0 || cfg.Whole || *summaries != "" {
			return fmt.Errorf("-load, -func, -whole and -summaries do not go with -bundled or -rows")
		}
		lim.Memory = *memory << 20
		self, err := os.Executable()
		if err != nil {
			return err
		}
		var lines *json.Encoder
		if *jsonFile != "" {
			f, have, err := results(*jsonFile, *resume)
			if err != nil {
				return err
			}
			defer f.Close()
			lines = json.NewEncoder(f)
			if lim.Have = have; len(have) > 0 {
				fmt.Fprintf(os.Stderr, "%d packages taken from %s\n", len(have), *jsonFile)
			}
		}
		if *stopAfter > 0 {
			lim.Until = time.Now().Add(*stopAfter)
		}
		var writeErr error
		last := time.Now()
		reports, err := probe.Each(ctx, cfg, lim, []string{self, childFlag}, func(r probe.PackageReport) {
			fmt.Fprintf(os.Stderr, "%s: %s (%d functions, %s)\n", r.Package, r.Outcome, len(r.Symbols), time.Since(last).Round(time.Second))
			last = time.Now()
			// written as each package ends, so that a run that is stopped keeps what it found
			printPackage(out, r, *matches)
			if lines != nil && writeErr == nil {
				writeErr = lines.Encode(r)
			}
		})
		if err = cmp.Or(err, writeErr); err != nil {
			return err
		}
		return printTally(out, reports)
	}
	if len(cfg.Packages)+len(cfg.Funcs) == 0 {
		return fmt.Errorf("nothing to probe: give -pkg, -func, -bundled or -rows")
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

func printFuncs(out io.Writer, funcs []probe.FuncReport, matches bool, counts map[probe.Verdict]int) {
	for _, f := range funcs {
		why := ""
		if f.Why != "" {
			why = " (" + f.Why + ")"
		}
		if f.Trusted != nil {
			fmt.Fprintf(out, "%s: compared trusting the rows of callees: %s\n", f.Symbol, trustedRows(f.Trusted.Rows))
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
				if f.Trusted != nil {
					mark += " (trusting callee rows)"
				}
				if f.NoRow {
					mark += " (no row)"
				}
				if e.Reason != "" {
					mark += " (" + e.Reason + ")"
				}
				if len(e.Notes) > 0 {
					mark += " [" + strings.Join(e.Notes, ",") + "]"
				}
				fmt.Fprintf(out, "%s: %s -> %s: %s%s%s\n", f.Symbol, e.From, orNothing(e.To), e.Verdict, mark, why)
			}
		}
	}
}

// printable is the text of a process with no control character but newline and tab, as it goes to a terminal.
func printable(s string) string {
	return strings.Map(func(c rune) rune {
		if c != '\n' && c != '\t' && unicode.IsControl(c) {
			return -1
		}
		return c
	}, s)
}

// trustedRows lists the rows that were trusted, each with what its own comparison found.
func trustedRows(rows []probe.TrustedRow) string {
	var out []string
	for _, r := range rows {
		s := string(r.Result)
		if len(r.Flows) > 0 {
			s += ": " + strings.Join(r.Flows, ", ")
		}
		if r.Trusting {
			s += "; itself trusting callee rows"
		}
		out = append(out, r.Symbol+" ("+s+")")
	}
	return orNothing(strings.Join(out, "; "))
}

func printPackage(out io.Writer, r probe.PackageReport, matches bool) {
	switch r.Outcome {
	case probe.Done:
		if r.CutFirst != "" {
			fmt.Fprintf(out, "%s: cut by the %s reading the bodies, compared trusting the rows of callees\n", r.Package, r.CutFirst)
		}
		printFuncs(out, r.Report.Funcs, matches, map[probe.Verdict]int{})
		for _, s := range r.Report.NoBody {
			fmt.Fprintf(out, "%s: no body (any built-in row of it stays in the analysis)\n", s)
		}
	case probe.Failed:
		fmt.Fprintf(out, "%s: failed, %d functions: %s\n", r.Package, len(r.Symbols), printable(r.Err))
	case probe.NotLoaded:
		fmt.Fprintf(out, "%s: not loaded, %d functions: %s\n", r.Package, len(r.Symbols), printable(r.Err))
	default:
		fmt.Fprintf(out, "%s: cut by the %s, %d functions\n", r.Package, r.Outcome, len(r.Symbols))
	}
	switch f := r.TrustFailed; {
	case f == nil:
	case f.Outcome == probe.Failed:
		fmt.Fprintf(out, "%s: the comparison trusting rows failed: %s\n", r.Package, printable(f.Err))
	default:
		fmt.Fprintf(out, "%s: the comparison trusting rows was cut by the %s\n", r.Package, f.Outcome)
	}
}

func printTally(out io.Writer, reports []probe.PackageReport) error {
	t := probe.TallyOf(reports)
	fmt.Fprintln(out, "flows:")
	for _, v := range []probe.Verdict{probe.Match, probe.NotInRow, probe.NotInBody, probe.CannotConfirm, probe.NumberArg} {
		fmt.Fprintf(out, "  %s: %d\n", v, t.Flows[v])
	}
	fmt.Fprintf(out, "compared trusting the rows of callees: %d functions (their \"not in the row\" is counted above)\n", t.Trusted)
	for _, v := range []probe.Verdict{probe.Match, probe.NotInBody, probe.CannotConfirm, probe.NumberArg} {
		fmt.Fprintf(out, "  %s: %d\n", v, t.TrustedFlows[v])
	}
	_, err := fmt.Fprintf(out, "functions: cut in a package: %d by time, %d by memory; cut in the analysis: %d; "+
		"no body: %d; failed: %d; not loaded: %d; not started: %d; exported with no row: %d\npackages: %d\n",
		t.Cut[probe.OutOfTime], t.Cut[probe.OutOfMemory], t.Cut[probe.Done], t.NoBody, t.Failed, t.NotLoaded, t.NotStarted,
		t.NoRow, len(reports))
	return err
}

func print(out io.Writer, r *probe.Report, matches bool) error {
	counts := map[probe.Verdict]int{}
	printFuncs(out, r.Funcs, matches, counts)
	for _, s := range r.Missing {
		fmt.Fprintf(out, "%s: no row\n", s)
	}
	for _, v := range []probe.Verdict{probe.Match, probe.NotInRow, probe.NotInBody, probe.CannotConfirm, probe.NumberArg} {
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
