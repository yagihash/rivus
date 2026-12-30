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

// AxisRow is a flow row of the axes of rivus-bench (axes/<lang>/truth/<axis>--<variant>.flow.jsonl), classified as the rows of truth/<lang> are. A fixture has
// a pair of a flow and its control for each type of its axis (int and string; the writer axis has string only), and some variants have a second control; a control differs from the flow in one thing, the
// axis, so a tool that does not model the axis reports the control too. Pair is "<axis>--<variant>--<type>"; the rows of one pair are the ids "<type>--flow", "<type>--ctrl" and "<type>--ctrl2".
type AxisRow struct {
	Row
	Axis, Variant, Pair string
}

// axesResult is what the measurement of the axes gives for one language.
type axesResult struct {
	Lang string
	Rows []AxisRow
	// NoTruth: the checkout has no axes of the language.
	NoTruth bool
}

// axisTag is what a row of the axes has besides the fields of a row of truth/<lang>.
type axisTag struct {
	Axis    string `json:"axis"`
	Variant string `json:"variant"`
	Pair    string `json:"pair"`
}

func readAxisTags(b []byte) ([]axisTag, error) {
	var out []axisTag
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var t axisTag
		if err := json.Unmarshal([]byte(line), &t); err != nil {
			return nil, fmt.Errorf("line %d: %w", n, err)
		}
		if t.Axis == "" || t.Variant == "" || t.Pair == "" {
			return nil, fmt.Errorf("line %d: no axis, variant or pair: is this a row of axes/ (rivus-bench v0.36.0 or newer)?", n)
		}
		out = append(out, t)
	}
	return out, sc.Err()
}

// runAxes measures the axes of every language of the list. Every language is checked first, and a language that cannot be analysed here stops the run.
func runAxes(list, rivus, bench string, workers int) ([]axesResult, error) {
	langs, err := parseLangs(list)
	if err != nil {
		return nil, err
	}
	tmp, err := os.MkdirTemp("", "benchcmp-axes")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	var out []axesResult
	for _, l := range langs {
		al, ok, err := axesLang(l, bench, tmp)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", l.Name, err)
		}
		if !ok {
			out = append(out, axesResult{Lang: l.Name, NoTruth: true})
			continue
		}
		if err := al.Check(bench); err != nil {
			return nil, err
		}
		names, _ := axesNames(bench, l.Name)
		if err := prefetchLang(l, batchAxes, rivus, bench, tmp, workers, func() {
			for _, n := range names {
				_, _ = axesFixture(al, rivus, bench, n, tmp)
			}
		}); err != nil {
			return nil, fmt.Errorf("%s: axes: %w", l.Name, err)
		}
		rows, err := runAxesLang(al, rivus, bench, tmp, workers)
		logUnusedPrefetch(l.Name + " axes")
		if err != nil {
			return nil, fmt.Errorf("%s: axes: %w", l.Name, err)
		}
		out = append(out, axesResult{Lang: l.Name, Rows: rows})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Lang < out[j].Lang })
	return out, nil
}

func runAxesLang(l Lang, rivus, bench, tmp string, workers int) ([]AxisRow, error) {
	names, err := axesNames(bench, l.Name)
	if err != nil {
		return nil, err
	}
	outs := make([][]AxisRow, len(names))
	errs := make([]error, len(names))
	var wg sync.WaitGroup
	sem := make(chan struct{}, max(workers, 1))
	for i, n := range names {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			outs[i], errs[i] = axesFixture(l, rivus, bench, n, tmp)
			if errs[i] != nil {
				errs[i] = fmt.Errorf("%s: %w", n, errs[i])
			}
		}()
	}
	wg.Wait()
	var rows []AxisRow
	for i := range names {
		if errs[i] != nil {
			return nil, errs[i]
		}
		rows = append(rows, outs[i]...)
	}
	return rows, nil
}

// axesFixture classifies the flow rows of one fixture of the axes.
func axesFixture(l Lang, rivus, bench, name, tmp string) ([]AxisRow, error) {
	fb, err := os.ReadFile(filepath.Join(axesRoot(bench, l.Name), "truth", name+".flow.jsonl"))
	if err != nil {
		return nil, err
	}
	truths, err := ParseTruth(bytes.NewReader(fb))
	if err != nil {
		return nil, err
	}
	tags, err := readAxisTags(fb)
	if err != nil {
		return nil, err
	}
	if len(truths) == 0 {
		return nil, fmt.Errorf("no flow row")
	}
	for _, t := range truths {
		if t.Fixture != name {
			return nil, fmt.Errorf("a flow row of fixture %q", t.Fixture)
		}
	}
	var src *Source
	if l.Source != nil {
		if src, err = l.Source(bench, name); err != nil {
			return nil, err
		}
	}
	res, err := analyze(l, rivus, bench, name, tmp, src)
	if errors.Is(err, errPlanned) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if l.NeedsDeps != nil && l.NeedsDeps(name) {
		if err := depsRead(res); err != nil {
			return nil, err
		}
	}
	var rows []AxisRow
	for i, r := range ClassifyAll(l.Name, truths, res) {
		t := tags[i]
		rows = append(rows, AxisRow{Row: r, Axis: t.Axis, Variant: t.Variant, Pair: t.Pair})
	}
	return rows, nil
}
