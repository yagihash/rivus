package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// callsOf runs rivus on a fixture and reads what it says of its calls: the edges of the call graph (rivus analyze -db, then rivus graph calls) and the
// uncertainties of the analysis (rivus analyze), with the flags of the table of the flows (rivusFlags). An analysis that is incomplete or that a
// limit of the clock cut is an error, as for the flows: a table over it would count the edges it lost as misses.
func callsOf(lang Lang, rivus, bench, fixture, tmp string, src *Source) (*CallResult, error) {
	rules, err := lang.Rules(bench, fixture)
	if err != nil {
		return nil, err
	}
	rulesFile := filepath.Join(tmp, fixture+".rules.yaml")
	if err := os.WriteFile(rulesFile, []byte(rules), 0o600); err != nil {
		return nil, err
	}
	common := append(append([]string{}, rivusFlags...), "-rules", rulesFile)
	common = append(common, lang.Args(bench, fixture)...)
	// One extraction gives both: rivus analyze writes the analysis (the uncertainties) and the call graph (-graph). When the table of the flows kept
	// them (-analysis-dir: it ran the same analysis with -graph) they are read, and rivus is not run.
	var analysis []byte
	graph := filepath.Join(tmp, fixture+".graph.db")
	if analysisDir != "" {
		b, aerr := os.ReadFile(analysisFile(lang, fixture))
		if _, gerr := os.Stat(graphFile(lang, fixture)); aerr == nil && gerr == nil {
			analysis, graph = b, graphFile(lang, fixture)
		}
	}
	var err2 error
	if analysis == nil {
		if analysis, err2 = runRivus(rivus, append([]string{"analyze", "-detail", "summary", "-db", graph}, common...)...); err2 != nil {
			return nil, fmt.Errorf("rivus analyze: %w", err2)
		}
	}
	edges, err := runRivus(rivus, "graph", "calls", "-db", graph)
	if err != nil {
		return nil, fmt.Errorf("rivus graph calls: %w", err)
	}
	return callResult(lang, bench, fixture, analysis, edges, src)
}

// callResult reads what rivus said of the calls of a fixture: analysis is the output of rivus analyze, edges the one of rivus graph calls.
func callResult(lang Lang, bench, fixture string, analysis, edges []byte, src *Source) (*CallResult, error) {
	var err error
	if _, err := ParseResult(bytes.NewReader(analysis), src); err != nil { // the checks of the table of the flows
		return nil, err
	}
	res := &CallResult{src: src}
	if res.Edges, err = ParseCallEdges(bytes.NewReader(edges), src); err != nil {
		return nil, fmt.Errorf("rivus graph calls: %w", err)
	}
	if lang.Bodiless != nil {
		if res.bodiless, err = lang.Bodiless(bench, fixture); err != nil {
			return nil, err
		}
	}
	if lang.Decl != nil {
		decl, err := lang.Decl(bench, fixture)
		if err != nil {
			return nil, err
		}
		for i := range res.Edges {
			res.Edges[i].Callee = decl(res.Edges[i].Callee)
		}
	}
	if res.Uncertainties, err = ParseCallUncertainties(bytes.NewReader(analysis), src); err != nil {
		return nil, fmt.Errorf("rivus analyze: %w", err)
	}
	unresolved, err := ParseCallUnresolved(bytes.NewReader(edges), src)
	if err != nil {
		return nil, fmt.Errorf("rivus graph calls: %w", err)
	}
	res.Uncertainties = append(res.Uncertainties, unresolved...)
	return res, nil
}

// runRivus runs rivus and gives what it printed. An exit other than 0 is an error with what it said.
func runRivus(rivus string, args ...string) ([]byte, error) {
	return runRivusEnv(rivus, nil, args...)
}

// runRivusEnv is runRivus with env added to the environment of rivus.
func runRivusEnv(rivus string, env []string, args ...string) ([]byte, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(rivus, args...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	cmd.Env = rivusEnv()
	if len(env) > 0 {
		if cmd.Env == nil {
			cmd.Env = os.Environ()
		}
		cmd.Env = append(cmd.Env, env...)
	}
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return stdout.Bytes(), nil
}

// runCallsBench classifies every line of every truth/<lang>/*.calls.jsonl, and gives the rows of the lines and of the extra edges, not sorted (runCalls sorts all of them once). A fixture is
// analysed by one of a few workers; the rows do not depend on the order. Every line gets a class (it cannot be left out): the count of the rows of the
// lines is checked against the count of the lines.
func runCallsBench(lang Lang, rivus, bench string, workers int) ([]CallRow, error) {
	files, err := filepath.Glob(filepath.Join(bench, "truth", lang.Name, "*.calls.jsonl"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	if len(files) == 0 {
		return nil, fmt.Errorf("no truth/%s/*.calls.jsonl in %s", lang.Name, bench)
	}
	tmp, err := os.MkdirTemp("", "benchcmp-calls")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)

	type out struct {
		truths []CallTruth
		rows   []CallRow
		err    error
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
			fixture := strings.TrimSuffix(filepath.Base(f), ".calls.jsonl")
			rows, truths, err := classifyCallsFixture(lang, rivus, bench, fixture, f, tmp)
			if err != nil {
				err = fmt.Errorf("%s: %w", fixture, err)
			}
			outs[i] = out{truths, rows, err}
		}()
	}
	wg.Wait()
	var rows []CallRow
	lines := 0
	for _, o := range outs {
		if o.err != nil {
			return nil, o.err
		}
		lines += len(o.truths)
		rows = append(rows, o.rows...)
	}
	n := 0
	for _, r := range rows {
		if !r.Class.isExtra() {
			n++
		}
	}
	if n != lines {
		return nil, fmt.Errorf("%d lines of the ground truth, %d of them classified", lines, n)
	}
	return rows, nil
}

func classifyCallsFixture(lang Lang, rivus, bench, fixture, truthFile, tmp string) ([]CallRow, []CallTruth, error) {
	tf, err := os.Open(truthFile)
	if err != nil {
		return nil, nil, err
	}
	defer tf.Close()
	truths, err := ParseCallTruth(tf)
	if err != nil {
		return nil, nil, err
	}
	for _, t := range truths {
		if t.Fixture != fixture {
			return nil, nil, fmt.Errorf("a line of fixture %q", t.Fixture)
		}
	}
	var src *Source
	if lang.Source != nil {
		if src, err = lang.Source(bench, fixture); err != nil {
			return nil, nil, err
		}
	}
	res, err := callsOf(lang, rivus, bench, fixture, tmp, src)
	if err != nil {
		return nil, nil, err
	}
	return ClassifyCalls(lang.Name, fixture, truths, res), truths, nil
}
