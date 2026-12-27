package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/yagihash/rivus/internal/graphcheck"
)

// driftMain is `benchcmp drift`: for every fixture that has a ground truth of the flows it indexes and analyzes the fixture the way the table of the flows
// does (rivusFlags, the rules and the arguments of the language) and counts the violations of the three invariants of internal/graphcheck: the index and
// analyze -db have the same calls, every hop of a path is an edge, and every function the analysis followed at a call is an edge. It never changes the
// other tables. With -baseline the counts may not be above the recorded ones (exit 1).
func driftMain(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("benchcmp drift", flag.ContinueOnError)
	fs.SetOutput(stderr)
	bench := fs.String("bench", os.Getenv("RIVUS_BENCH"), "checkout of rivus-bench (default $RIVUS_BENCH)")
	rivus := fs.String("rivus", "rivus", "the rivus command")
	langs := fs.String("lang", "go,dart", "languages: a comma separated list of "+strings.Join(langNames(), ", "))
	workers := fs.Int("workers", 3, "fixtures analysed at once")
	jsonFile := fs.String("json", "-", "write the counts per language as JSON to this file (- is the standard output)")
	baseline := fs.String("baseline", "", "a JSON file of recorded counts per language: a count above it fails")
	verbose := fs.Bool("v", false, "list the violations in the JSON")
	mdFile := fs.String("md", "", "write the counts per language as a Markdown block for the pull request body to this file (it is printed to the log too)")
	addLangFlags(fs)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	shareCPUs(*workers)
	if *bench == "" {
		fmt.Fprintln(stderr, "usage: benchcmp drift -bench DIR [-rivus CMD] [-lang go,dart] [-json FILE] [-baseline FILE] [-v]")
		return 2
	}
	start := time.Now()
	rep, err := runDrift(*langs, *rivus, *bench, *workers, *verbose)
	if err == nil {
		err = writeTo(*jsonFile, func(w io.Writer) error {
			if *jsonFile == "-" {
				w = stdout
			}
			enc := json.NewEncoder(w)
			enc.SetIndent("", "  ")
			return enc.Encode(rep)
		})
	}
	if err != nil {
		fmt.Fprintln(stderr, "benchcmp drift:", err)
		return 1
	}
	fmt.Fprintf(stderr, "benchcmp drift: %s\n", time.Since(start).Round(time.Second))
	md := driftMarkdown(rep)
	fmt.Fprint(stderr, md)
	if *mdFile != "" {
		if err := os.WriteFile(*mdFile, []byte(md), 0o644); err != nil {
			fmt.Fprintln(stderr, "benchcmp drift:", err)
			return 1
		}
	}
	if *baseline == "" {
		return 0
	}
	b, err := os.ReadFile(*baseline)
	if err != nil {
		fmt.Fprintln(stderr, "benchcmp drift:", err)
		return 1
	}
	var recorded map[string]graphcheck.Counts
	if err := json.Unmarshal(b, &recorded); err != nil {
		fmt.Fprintln(stderr, "benchcmp drift:", *baseline, err)
		return 1
	}
	status := 0
	for _, name := range sortedKeys(rep.Langs) {
		up, down := rep.Langs[name].Counts.Exceeds(recorded[name])
		for _, s := range up {
			fmt.Fprintf(stderr, "FAIL drift %s %s\n", name, s)
			status = 1
		}
		for _, s := range down {
			fmt.Fprintf(stderr, "drift %s %s: fewer than recorded, lower the baseline\n", name, s)
		}
	}
	return status
}

type driftLang struct {
	Fixtures   int                 `json:"fixtures"`
	Counts     graphcheck.Counts   `json:"counts"`
	Hops       graphcheck.HopStats `json:"hops"`
	Violations []driftViolation    `json:"violations,omitempty"`
	// Notes are what graphcheck could not read, per fixture: a count over them is not complete
	Notes []string `json:"notes,omitempty"`
}

type driftViolation struct {
	Fixture string `json:"fixture"`
	graphcheck.Violation
}

type driftReport struct {
	Langs map[string]*driftLang `json:"langs"`
}

func runDrift(list, rivus, bench string, workers int, verbose bool) (*driftReport, error) {
	langs, err := parseLangs(list)
	if err != nil {
		return nil, err
	}
	for _, l := range langs {
		if err := l.Check(bench); err != nil {
			return nil, err
		}
	}
	rep := &driftReport{Langs: map[string]*driftLang{}}
	for _, l := range langs {
		dl, err := runDriftLang(l, rivus, bench, workers, verbose)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", l.Name, err)
		}
		rep.Langs[l.Name] = dl
	}
	return rep, nil
}

func runDriftLang(lang Lang, rivus, bench string, workers int, verbose bool) (*driftLang, error) {
	files, err := filepath.Glob(filepath.Join(bench, "truth", lang.Name, "*.flow.jsonl"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	if len(files) == 0 {
		return nil, fmt.Errorf("no truth/%s/*.flow.jsonl in %s", lang.Name, bench)
	}
	tmp, err := os.MkdirTemp("", "benchcmp-drift")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	fixtures := make([]string, len(files))
	for i, f := range files {
		fixtures[i] = strings.TrimSuffix(filepath.Base(f), ".flow.jsonl")
	}
	run, err := driftRunner(lang, rivus, bench, tmp, fixtures, workers)
	if err != nil {
		return nil, err
	}
	type out struct {
		res *graphcheck.Result
		err error
	}
	outs := make([]out, len(files))
	var wg sync.WaitGroup
	sem := make(chan struct{}, max(workers, 1))
	for i, f := range files {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			fixture := strings.TrimSuffix(filepath.Base(f), ".flow.jsonl")
			rules, err := lang.Rules(bench, fixture)
			if err == nil {
				rulesFile := filepath.Join(tmp, fixture+".rules.yaml")
				var ruleFlags []string
				if ruleFlags, err = writeRules(lang, rulesFile, rules); err == nil {
					args := append(append([]string{}, rivusFlags...), ruleFlags...)
					var res *graphcheck.Result
					if res, err = run(fixture, append(args, lang.Args(bench, fixture)...)); err == nil {
						outs[i] = out{res: res}
						return
					}
				}
			}
			outs[i] = out{err: fmt.Errorf("%s: %w", fixture, err)}
		}()
	}
	wg.Wait()
	dl := &driftLang{Fixtures: len(files), Counts: graphcheck.Counts{}}
	for i, o := range outs {
		if o.err != nil {
			return nil, o.err
		}
		dl.Counts.Add(graphcheck.Count(o.res.Violations))
		dl.Hops.Findings += o.res.Hops.Findings
		dl.Hops.Paths += o.res.Hops.Paths
		dl.Hops.Hops += o.res.Hops.Hops
		dl.Hops.Checked += o.res.Hops.Checked
		dl.Hops.Unmodeled += o.res.Hops.Unmodeled
		fixture := strings.TrimSuffix(filepath.Base(files[i]), ".flow.jsonl")
		for _, n := range o.res.Notes {
			dl.Notes = append(dl.Notes, fixture+": "+n)
		}
		if verbose {
			for _, v := range o.res.Violations {
				dl.Violations = append(dl.Violations, driftViolation{fixture, v})
			}
		}
	}
	return dl, nil
}

// driftCheck checks one fixture: args are the flags, rules and arguments that both `index` and `analyze` take.
type driftCheck func(fixture string, args []string) (*graphcheck.Result, error)

// driftRunner is the one place that decides how the drift check runs rivus for the fixtures of lang: with an extractor of its own, a fixture is extracted
// once; a language that can be batched has its analyze runs done here, ahead, by batches (unless -batch=false); else every run is a run of rivus. A
// language is never both of the first two (RegisterLang).
func driftRunner(lang Lang, rivus, bench, tmp string, fixtures []string, workers int) (driftCheck, error) {
	switch {
	case lang.Extractor:
		return func(_ string, args []string) (*graphcheck.Result, error) {
			return graphcheck.RunExtractOnce(rivus, "", args, nil)
		}, nil
	case useBatch && lang.Batch != nil:
		pre, err := driftAnalyses(lang, rivus, bench, tmp, fixtures, workers)
		if err != nil {
			return nil, err
		}
		return func(fixture string, args []string) (*graphcheck.Result, error) {
			return graphcheck.RunAnalyzed(rivus, "", args, nil, pre[fixture])
		}, nil
	}
	return func(_ string, args []string) (*graphcheck.Result, error) {
		return graphcheck.Run(rivus, "", args, nil)
	}, nil
}

// driftMarkdown is the block of the drift for the `## CI measurements` of a pull request: the three counts and the hops per language, and what graphcheck
// could not read. A report without a language says so, so that a run that measured nothing is not read as a clean one.
func driftMarkdown(rep *driftReport) string {
	var b strings.Builder
	b.WriteString("\n### drift (index and analyze -graph)\n\n")
	if len(rep.Langs) == 0 {
		b.WriteString("drift: not measured (no language)\n")
		return b.String()
	}
	b.WriteString("| language | fixtures | hop_is_edge | same_calls | traced_in_calls | hops | checked | unmodeled |\n| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |\n")
	for _, name := range sortedKeys(rep.Langs) {
		l := rep.Langs[name]
		fmt.Fprintf(&b, "| %s | %d | %d | %d | %d | %d | %d | %d |\n", name, l.Fixtures,
			l.Counts[graphcheck.HopIsEdge], l.Counts[graphcheck.SameCalls], l.Counts[graphcheck.TracedInCalls], l.Hops.Hops, l.Hops.Checked, l.Hops.Unmodeled)
	}
	for _, name := range sortedKeys(rep.Langs) {
		for _, n := range rep.Langs[name].Notes {
			fmt.Fprintf(&b, "\n- %s note: %s", name, n)
		}
	}
	if strings.Contains(b.String(), " note: ") {
		b.WriteString("\n")
	}
	return b.String()
}
