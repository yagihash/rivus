package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// The counted cases are the heavy shapes where the true flows do not tell how right the analysis is, so what is fixed is the count of
// the true flows found and of the findings that are none, with and without -numeric-taint: a change of one of them is a change of what
// rivus finds. flow.jsonl names every true flow.
//
// ctxscc is ctxscc/n12-k2 of the perf/ of rivus-bench: twelve functions in one ring, each also calling and called by a hub, share one
// context object and copy its set fields into each other. rivus misses true flows in Go and reports many that are not in Dart.
//
// treewalk is treewalk/n12: twelve types of one interface, each passing its children and its parent to a callback, walked in preorder
// until a part is done. rivus finds every true flow and reports more findings that are not true flows than ones that are.
//
// hooks is hooks/n12: twelve closures in one list of a hub, each writing its argument into a deep field of its own object, called by
// index, after swaps and by a loop over the list. rivus reports nothing: it misses every true flow, in both languages.

// countedCounts are pairs of lines of a source and a sink, except findings: the true flows found in each lane, and the pairs that
// are no true flow.
type countedCounts struct {
	findings, pairs, foundString, foundInt, extra int
}

type countedCase struct {
	flows int // the true flows of each lane in flow.jsonl
	want  map[string]map[string]countedCounts
}

var countedCases = map[string]countedCase{
	"hooks": {flows: 12, want: map[string]map[string]countedCounts{
		"go": {
			"default":        {findings: 0, pairs: 0, foundString: 0, foundInt: 0, extra: 0},
			"-numeric-taint": {findings: 0, pairs: 0, foundString: 0, foundInt: 0, extra: 0},
		},
		"dart": {
			"default":        {findings: 0, pairs: 0, foundString: 0, foundInt: 0, extra: 0},
			"-numeric-taint": {findings: 0, pairs: 0, foundString: 0, foundInt: 0, extra: 0},
		},
	}},
	"ctxscc": {flows: 34, want: map[string]map[string]countedCounts{
		"go": {
			"default":        {findings: 9, pairs: 9, foundString: 8, foundInt: 0, extra: 1},
			"-numeric-taint": {findings: 18, pairs: 18, foundString: 8, foundInt: 8, extra: 2},
		},
		"dart": {
			"default":        {findings: 90, pairs: 90, foundString: 34, foundInt: 0, extra: 56},
			"-numeric-taint": {findings: 180, pairs: 180, foundString: 34, foundInt: 34, extra: 112},
		},
	}},
	"treewalk": {flows: 29, want: map[string]map[string]countedCounts{
		"go": {
			"default":        {findings: 64, pairs: 64, foundString: 29, foundInt: 0, extra: 35},
			"-numeric-taint": {findings: 128, pairs: 128, foundString: 29, foundInt: 29, extra: 70},
		},
		"dart": {
			"default":        {findings: 64, pairs: 64, foundString: 29, foundInt: 0, extra: 35},
			"-numeric-taint": {findings: 128, pairs: 128, foundString: 29, foundInt: 29, extra: 70},
		},
	}},
}

func countFlows(t *testing.T, dir string, out []byte, wantFlows int) countedCounts {
	t.Helper()
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}
	if len(rep.LoadErrors) != 0 {
		t.Fatalf("load errors: %v", rep.LoadErrors)
	}
	at := func(file string, line int) string { return filepath.Base(file) + ":" + strconv.Itoa(line) }
	found := map[[2]string]bool{}
	for _, f := range rep.Findings {
		found[[2]string{at(f.Source.Position.File, f.Source.Position.Line), at(f.Sink.Position.File, f.Sink.Position.Line)}] = true
	}
	b, err := os.ReadFile(filepath.Join(dir, "flow.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	got := countedCounts{findings: len(rep.Findings), pairs: len(found), extra: len(found)}
	flows := map[string]int{}
	for line := range strings.Lines(string(b)) {
		var row struct {
			Flow               bool
			Type, Source, Sink string
		}
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			t.Fatal(err)
		}
		if !row.Flow {
			continue
		}
		flows[row.Type]++
		src, sink := strings.Split(row.Source, ":"), strings.Split(row.Sink, ":")
		if !found[[2]string{src[0] + ":" + src[1], sink[0] + ":" + sink[1]}] {
			continue
		}
		got.extra--
		switch row.Type {
		case "string":
			got.foundString++
		case "int":
			got.foundInt++
		}
	}
	if flows["string"] != wantFlows || flows["int"] != wantFlows {
		t.Fatalf("true flows of flow.jsonl: %v, want %d of each lane", flows, wantFlows)
	}
	return got
}

// checkCounted runs rivus in dir with each set of flags of the language and compares the counts.
func checkCounted(t *testing.T, shape, lang, dir string, env []string) {
	t.Helper()
	c := countedCases[shape]
	for name, want := range c.want[lang] {
		t.Run(name, func(t *testing.T) {
			args := []string{"analyze", "-workers", "1", "-no-deps", "-lang", lang, "-rules", "rules.yaml"}
			if name != "default" {
				args = append(args, name)
			}
			cmd := exec.Command(binary, append(args, "./...")...)
			cmd.Dir = dir
			cmd.Env = env
			out, err := cmd.Output()
			if err != nil {
				t.Fatalf("analyze: %v", err)
			}
			if got := countFlows(t, dir, out, c.flows); got != want {
				t.Errorf("counts %+v, want %+v", got, want)
			}
		})
	}
}

func checkCountedGo(t *testing.T, shape string) {
	t.Helper()
	t.Parallel()
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "scale-heavy", "go", shape))
	if err != nil {
		t.Fatal(err)
	}
	checkCounted(t, shape, "go", dir, nil)
}

func checkCountedDart(t *testing.T, shape string) {
	t.Helper()
	extractor := scaleHeavyDartExtractor(t)
	t.Parallel()
	var env []string
	if extractor != "" {
		env = append(os.Environ(), "RIVUS_DART_EXTRACTOR="+extractor)
	}
	checkCounted(t, shape, "dart", scaleHeavyDartPackage(t, shape), env)
}

func TestScaleHeavyCtxsccGo(t *testing.T) { checkCountedGo(t, "ctxscc") }

func TestScaleHeavyCtxsccDart(t *testing.T) { checkCountedDart(t, "ctxscc") }

func TestScaleHeavyTreewalkGo(t *testing.T) { checkCountedGo(t, "treewalk") }

func TestScaleHeavyTreewalkDart(t *testing.T) { checkCountedDart(t, "treewalk") }

func TestScaleHeavyHooksGo(t *testing.T) { checkCountedGo(t, "hooks") }

func TestScaleHeavyHooksDart(t *testing.T) { checkCountedDart(t, "hooks") }
