package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// CodegenRow is a flow row of the codegen set of rivus-bench (codegen/<lang>/truth/<shape>--<mechanism>.flow.jsonl), classified as the rows of truth/<lang>
// are. A fixture has pairs of a flow and its control (Pair; encode and decode have a pair for each key too, Key). Gen is the place of the generated code that
// the value goes through, as the ground truth gives it (a file:line:col of fixture_gen.go or fixture.g.dart, the call `name!(` of a macro_rules, the name of a
// derive); it is kept for people and is not compared (see doc.go).
type CodegenRow struct {
	Row
	Shape, Mechanism, Pair, Key, Gen string
}

// CodegenCallRow is a calls row of a codegen fixture.
type CodegenCallRow struct {
	CallRow
	Fixture string
}

type codegenResult struct {
	Lang  string
	Rows  []CodegenRow
	Calls []CodegenCallRow
	// NoTruth: the checkout has no codegen set of the language.
	NoTruth bool
}

// codegenTag is what a row of the codegen set has besides the fields of a row of truth/<lang>.
type codegenTag struct {
	Shape     string `json:"shape"`
	Mechanism string `json:"mechanism"`
	Pair      string `json:"pair"`
	Key       string `json:"key"`
	Gen       string `json:"gen"`
}

func readCodegenTags(b []byte) ([]codegenTag, error) {
	var out []codegenTag
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var t codegenTag
		if err := json.Unmarshal([]byte(line), &t); err != nil {
			return nil, fmt.Errorf("line %d: %w", n, err)
		}
		if t.Shape == "" || t.Mechanism == "" || t.Pair == "" {
			return nil, fmt.Errorf("line %d: no shape, mechanism or pair: is this a row of codegen/ (rivus-bench v0.44.0 or newer)?", n)
		}
		out = append(out, t)
	}
	return out, sc.Err()
}

// runCodegen measures the codegen set of every language of the list: the flow rows and the calls rows. Every language is checked first.
func runCodegen(list, rivus, bench string, workers int) ([]codegenResult, error) {
	langs, err := parseLangs(list)
	if err != nil {
		return nil, err
	}
	tmp, err := os.MkdirTemp("", "benchcmp-codegen")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	var out []codegenResult
	for _, l := range langs {
		cl, ok, err := codegenLang(l, bench, tmp)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", l.Name, err)
		}
		if !ok {
			out = append(out, codegenResult{Lang: l.Name, NoTruth: true})
			continue
		}
		if err := cl.Check(bench); err != nil {
			return nil, err
		}
		names, _ := codegenNames(bench, l.Name)
		if err := prefetchLang(l, batchCodegen, rivus, bench, tmp, workers, func() {
			for _, n := range names {
				_, _, _, _ = codegenFixture(cl, rivus, bench, n, tmp)
			}
		}); err != nil {
			return nil, fmt.Errorf("%s: codegen: %w", l.Name, err)
		}
		r, err := runCodegenLang(cl, rivus, bench, tmp, workers)
		logUnusedPrefetch(l.Name + " codegen")
		if err != nil {
			return nil, fmt.Errorf("%s: codegen: %w", l.Name, err)
		}
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Lang < out[j].Lang })
	return out, nil
}

func runCodegenLang(l Lang, rivus, bench, tmp string, workers int) (codegenResult, error) {
	res := codegenResult{Lang: l.Name}
	names, err := codegenNames(bench, l.Name)
	if err != nil {
		return res, err
	}
	type out struct {
		rows  []CodegenRow
		calls []CodegenCallRow
		err   error
	}
	outs := make([]out, len(names))
	var wg sync.WaitGroup
	sem := make(chan struct{}, max(workers, 1))
	for i, n := range names {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			o := &outs[i]
			o.rows, o.calls, _, o.err = codegenFixture(l, rivus, bench, n, tmp)
			if o.err != nil {
				o.err = fmt.Errorf("%s: %w", n, o.err)
			}
		}()
	}
	wg.Wait()
	for _, o := range outs {
		if o.err != nil {
			return res, o.err
		}
		res.Rows = append(res.Rows, o.rows...)
		res.Calls = append(res.Calls, o.calls...)
	}
	return res, nil
}

// codegenFixture classifies the flow rows and the calls rows of one fixture with one analysis (rivus analyze -db, then rivus graph calls on its graph), as
// a program of programs/ is. lines is the number of the lines of its calls truth.
func codegenFixture(l Lang, rivus, bench, name, tmp string) (rows []CodegenRow, crows []CodegenCallRow, lines int, err error) {
	truthDir := filepath.Join(codegenRoot(bench, l.Name), "truth")
	fb, err := os.ReadFile(filepath.Join(truthDir, name+".flow.jsonl"))
	if err != nil {
		return nil, nil, 0, err
	}
	truths, err := ParseTruth(bytes.NewReader(fb))
	if err != nil {
		return nil, nil, 0, err
	}
	tags, err := readCodegenTags(fb)
	if err != nil {
		return nil, nil, 0, err
	}
	if len(truths) == 0 {
		return nil, nil, 0, fmt.Errorf("no flow row")
	}
	for _, t := range truths {
		if t.Fixture != name {
			return nil, nil, 0, fmt.Errorf("a flow row of fixture %q", t.Fixture)
		}
	}
	cb, err := os.ReadFile(filepath.Join(truthDir, name+".calls.jsonl"))
	if err != nil {
		return nil, nil, 0, err
	}
	ctruths, err := ParseCallTruth(bytes.NewReader(cb))
	if err != nil {
		return nil, nil, 0, fmt.Errorf("calls: %w", err)
	}
	for _, t := range ctruths {
		if t.Fixture != name {
			return nil, nil, 0, fmt.Errorf("a calls row of fixture %q", t.Fixture)
		}
	}
	var src *Source
	if l.Source != nil {
		if src, err = l.Source(bench, name); err != nil {
			return nil, nil, 0, err
		}
	}
	rules, err := l.Rules(bench, name)
	if err != nil {
		return nil, nil, 0, err
	}
	rulesFile := filepath.Join(tmp, l.Name+"-codegen-"+name+".rules.yaml")
	ruleFlags, err := writeRules(l, rulesFile, rules)
	if err != nil {
		return nil, nil, 0, err
	}
	graph := filepath.Join(tmp, l.Name+"-codegen-"+name+".graph.db")
	args := append(append([]string{}, flowFlags()...), "-detail", "summary", "-db", graph)
	args = append(args, ruleFlags...)
	analysis, err := analyzeUnit(rivus, append(args, l.Args(bench, name)...))
	if errors.Is(err, errPlanned) {
		return nil, nil, 0, nil
	}
	if err != nil {
		return nil, nil, 0, fmt.Errorf("rivus analyze: %w", err)
	}
	res, err := ParseResult(bytes.NewReader(analysis), src)
	if err != nil {
		return nil, nil, 0, fmt.Errorf("%w%s", err, summaryOf(analysis))
	}
	for i, r := range ClassifyAll(l.Name, truths, res) {
		t := tags[i]
		rows = append(rows, CodegenRow{Row: r, Shape: t.Shape, Mechanism: t.Mechanism, Pair: t.Pair, Key: t.Key, Gen: t.Gen})
	}
	edges, err := runRivus(rivus, "graph", "calls", "-db", graph)
	if err != nil {
		return nil, nil, 0, fmt.Errorf("rivus graph calls: %w", err)
	}
	cres, err := callResult(l, bench, name, analysis, edges, src)
	if err != nil {
		return nil, nil, 0, err
	}
	for _, r := range ClassifyCalls(l.Name, name, ctruths, cres) {
		crows = append(crows, CodegenCallRow{CallRow: r, Fixture: name})
	}
	_ = os.Remove(graph)
	return rows, crows, len(ctruths), nil
}
