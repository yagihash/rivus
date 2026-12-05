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

// analyze runs rivus on fixtures/<lang>/<fixture> of the rivus-bench checkout at bench and reads what it prints. The built-in sources and sinks and
// the rules of the project are left out, so that only the source and the sink of the fixture are the source and the sink. Numbers are followed,
// because the value of a variant is an int. An exit of rivus other than 0 (the analysis is incomplete, for one) is an error: a table over an incomplete
// analysis would count the lost flows as misses of the syntax.
func analyze(lang Lang, rivus, bench, fixture, tmp string) (*Result, error) {
	rules, err := lang.Rules(bench, fixture)
	if err != nil {
		return nil, err
	}
	rulesFile := filepath.Join(tmp, fixture+".rules.yaml")
	if err := os.WriteFile(rulesFile, []byte(rules), 0o600); err != nil {
		return nil, err
	}
	var stdout, stderr bytes.Buffer
	args := []string{"analyze", "-no-builtin-sources-sinks", "-no-project-rules", "-numeric-taint", "-detail", "summary", "-rules", rulesFile}
	cmd := exec.Command(rivus, append(args, lang.Args(bench, fixture)...)...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("rivus analyze: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return ParseResult(&stdout)
}

// runBench analyses every fixture of the language that has a ground truth (truth/<lang>/<fixture>.flow.jsonl) and returns the table's tally. The fixtures are analysed
// by a few workers at once; the tally does not depend on the order.
func runBench(lang Lang, rivus, bench string, workers int) (Tally, error) {
	files, err := filepath.Glob(filepath.Join(bench, "truth", lang.Name, "*.flow.jsonl"))
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no truth/%s/*.flow.jsonl in %s", lang.Name, bench)
	}
	sort.Strings(files)
	tmp, err := os.MkdirTemp("", "benchcmp")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)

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
			if outs[i].res, outs[i].err = analyze(lang, rivus, bench, fixture, tmp); outs[i].err != nil {
				outs[i].err = fmt.Errorf("%s: %w", fixture, outs[i].err)
			}
		}()
	}
	wg.Wait()
	tally := Tally{}
	for _, o := range outs {
		if o.err != nil {
			return nil, o.err
		}
		for _, t := range o.rows {
			tally.Add(t, o.res)
		}
	}
	return tally, nil
}
