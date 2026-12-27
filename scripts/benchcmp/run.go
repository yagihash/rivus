package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// rivusFlags are the flags of rivus analyze that the measurement depends on. scripts/ci/pages-build.sh reads this line (it must stay one line, as it is) for
// rivus_flags of coverage.json and for the notes of the page.
var rivusFlags = []string{"-no-builtin-sources-sinks", "-no-project-rules", "-numeric-taint"}

// defaultFlags (-default-flags) measures with the flags a user gives by default: without -numeric-taint, and only the rows of type "string" (see
// doc.go, "Default flags"). The int rows are not measured then: the value of an int row is followed only with -numeric-taint.
var defaultFlags bool

// flowFlags are the flags of rivus analyze of this measurement: rivusFlags, less -numeric-taint with -default-flags.
func flowFlags() []string {
	var out []string
	for _, f := range rivusFlags {
		if defaultFlags && f == "-numeric-taint" {
			continue
		}
		out = append(out, f)
	}
	return out
}

// analyze runs rivus on fixtures/<lang>/<fixture> of the rivus-bench checkout at bench and reads what it prints. The built-in sources and sinks and
// the rules of the project are left out, so that only the source and the sink of the fixture are the source and the sink. Numbers are followed,
// because the value of a variant is an int. An exit of rivus other than 0 (the analysis is incomplete, for one) is an error: a table over an incomplete
// analysis would count the lost flows as misses of the syntax.
func analyze(lang Lang, rivus, bench, fixture, tmp string, src *Source) (*Result, error) {
	return analyzeWith(lang, rivus, bench, fixture, tmp, src, nil)
}

// analysisArgs writes the rules of the fixture and gives the arguments of rivus analyze for it (the ones after "analyze").
func analysisArgs(lang Lang, bench, fixture, tmp string) ([]string, error) {
	rules, err := lang.Rules(bench, fixture)
	if err != nil {
		return nil, err
	}
	rulesFile := filepath.Join(tmp, fixture+".rules.yaml")
	ruleFlags, err := writeRules(lang, rulesFile, rules)
	if err != nil {
		return nil, err
	}
	args := append(append([]string{}, flowFlags()...), "-detail", "summary")
	args = append(args, ruleFlags...)
	if analysisDir != "" {
		// the same extraction writes the call graph, which the measurement of the calls reads (it does not extract the fixture again)
		args = append(args, "-db", graphFile(lang, fixture))
		if err := os.MkdirAll(filepath.Dir(graphFile(lang, fixture)), 0o755); err != nil {
			return nil, err
		}
	}
	return append(args, lang.Args(bench, fixture)...), nil
}

// analyzeWith is analyze with the output of rivus when a batch has run it already (pre; nil: rivus is run on the fixture now).
func analyzeWith(lang Lang, rivus, bench, fixture, tmp string, src *Source, pre []byte) (*Result, error) {
	out := pre
	if out == nil {
		args, err := analysisArgs(lang, bench, fixture, tmp)
		if err != nil {
			return nil, err
		}
		var env []string
		if lang.Env != nil {
			env = lang.Env(fixture)
		}
		if out, err = analyzeUnit(rivus, args, env...); err != nil {
			return nil, fmt.Errorf("rivus analyze: %w", err)
		}
	}
	if err := saveAnalysis(lang, fixture, out); err != nil {
		return nil, err
	}
	return ParseResult(bytes.NewReader(out), src)
}

// analysisDir (-analysis-dir) is a directory where the flow measurement keeps what rivus analyze printed, for the measurement of the calls to read
// instead of running the same analysis again (the same flags, rules and detail). Empty: nothing is kept or read, each measurement runs rivus alone.
var analysisDir string

func analysisFile(lang Lang, fixture string) string {
	return filepath.Join(analysisDir, lang.Name, fixture+".analysis.json")
}

// graphFile is the graph file that rivus analyze wrote beside the analysis (-graph), for the calls.
func graphFile(lang Lang, fixture string) string {
	return filepath.Join(analysisDir, lang.Name, fixture+".graph.db")
}

// saveAnalysis keeps the output of rivus analyze of a fixture in analysisDir (no-op when it is not set).
func saveAnalysis(lang Lang, fixture string, out []byte) error {
	if analysisDir == "" {
		return nil
	}
	f := analysisFile(lang, fixture)
	if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
		return err
	}
	return os.WriteFile(f, out, 0o600)
}

// runBench analyses every fixture that has a ground truth (truth/<lang>/<fixture>.flow.jsonl) and returns its rows, classified and sorted. The fixtures
// are analysed by a few workers at once; the rows do not depend on the order.
func runBench(lang Lang, rivus, bench string, workers int) ([]Row, error) {
	files, err := filepath.Glob(filepath.Join(bench, "truth", lang.Name, "*.flow.jsonl"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	if len(files) == 0 {
		return nil, fmt.Errorf("no truth/%s/*.flow.jsonl in %s", lang.Name, bench)
	}
	tmp, err := os.MkdirTemp("", "benchcmp")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)

	// the analyses that a batch of rivus makes in one process (nil: each fixture has its own run of rivus)
	var batched map[string][]byte
	if useBatch && lang.Batch != nil {
		fixtures := make([]string, len(files))
		for i, f := range files {
			fixtures[i] = strings.TrimSuffix(filepath.Base(f), ".flow.jsonl")
		}
		if batched, err = batchedOutputs(lang, rivus, bench, tmp, fixtures, workers, func(fixture string) ([]string, error) {
			return analysisArgs(lang, bench, fixture, tmp)
		}); err != nil {
			return nil, err
		}
	}

	type out struct {
		rows []Truth
		res  *Result
		err  error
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
			tf, err := os.Open(f)
			if err != nil {
				outs[i].err = err
				return
			}
			defer tf.Close()
			if outs[i].rows, outs[i].err = ParseTruth(tf); outs[i].err != nil {
				outs[i].err = fmt.Errorf("%s: %w", fixture, outs[i].err)
				return
			}
			var src *Source
			if lang.Source != nil {
				src, err = lang.Source(bench, fixture)
			}
			if err == nil {
				outs[i].res, err = analyzeWith(lang, rivus, bench, fixture, tmp, src, batched[fixture])
			}
			if err != nil {
				outs[i].err = fmt.Errorf("%s: %w", fixture, err)
			}
		}()
	}
	wg.Wait()
	var rows []Row
	for _, o := range outs {
		if o.err != nil {
			return nil, o.err
		}
		rows = append(rows, ClassifyAll(lang.Name, o.rows, o.res)...)
	}
	return rows, nil
}
