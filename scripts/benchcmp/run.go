package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"text/template"
)

//go:embed rules.yaml.tmpl
var rulesTmpl string

// modulePath is the module of rivus-bench (its go.mod is at the root of the checkout).
const modulePath = "github.com/yagihash/rivus-bench"

// renderRules gives the rule file for the fixture.
func renderRules(fixture string) (string, error) {
	t, err := template.New("rules").Parse(rulesTmpl)
	if err != nil {
		return "", err
	}
	var b bytes.Buffer
	if err := t.Execute(&b, struct{ Package string }{path.Join(modulePath, "fixtures/go", fixture)}); err != nil {
		return "", err
	}
	return b.String(), nil
}

// analyze runs rivus on fixtures/go/<fixture> of the rivus-bench checkout at bench and reads what it prints. The built-in sources and sinks and
// the rules of the project are left out, so that only the two functions of the fixture are the source and the sink. Numbers are followed, because
// the value of a variant is an int. An exit of rivus other than 0 (the analysis is incomplete, for one) is an error: a table over an incomplete
// analysis would count the lost flows as misses of the syntax.
func analyze(rivus, bench, fixture, tmp string, src *Source) (*Result, error) {
	rules, err := renderRules(fixture)
	if err != nil {
		return nil, err
	}
	rulesFile := filepath.Join(tmp, fixture+".rules.yaml")
	if err := os.WriteFile(rulesFile, []byte(rules), 0o600); err != nil {
		return nil, err
	}
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(rivus, "analyze", "-no-builtin-sources-sinks", "-no-project-rules", "-numeric-taint", "-detail", "summary",
		"-rules", rulesFile, "-C", filepath.Join(bench, "fixtures", "go", fixture))
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("rivus analyze: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return ParseResult(&stdout, src)
}

// runBench analyses every fixture that has a ground truth (truth/go/<fixture>.flow.jsonl) and returns its rows, classified and sorted. The fixtures
// are analysed by a few workers at once; the rows do not depend on the order.
func runBench(rivus, bench string, workers int) ([]Row, error) {
	files, err := filepath.Glob(filepath.Join(bench, "truth", "go", "*.flow.jsonl"))
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no truth/go/*.flow.jsonl in %s", bench)
	}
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
			src, err := LoadSource(filepath.Join(bench, "fixtures", "go", fixture))
			if err == nil {
				outs[i].res, err = analyze(rivus, bench, fixture, tmp, src)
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
		rows = append(rows, ClassifyAll("go", o.rows, o.res)...)
	}
	SortRows(rows)
	return rows, nil
}
