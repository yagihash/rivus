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

// The fixed case ctxscc (testdata/scale-heavy/*/ctxscc) is ctxscc/n12-k2 of the perf/ of rivus-bench: twelve functions in one ring,
// each also calling and called by a hub, share one context object and copy its set fields into each other. Unlike the other heavy
// shapes, rivus misses true flows here and reports many that are not, so what is fixed is the count of each, with and without
// -numeric-taint: a change of one of them is a change of what rivus finds. flow.jsonl names every true flow (34 of each lane).

// ctxsccCounts are pairs of lines of a source and a sink, except findings: the true flows found in each lane, and the pairs that
// are no true flow.
type ctxsccCounts struct {
	findings, pairs, foundString, foundInt, extra int
}

var ctxsccWant = map[string]map[string]ctxsccCounts{
	"go": {
		"default":        {findings: 9, pairs: 9, foundString: 8, foundInt: 0, extra: 1},
		"-numeric-taint": {findings: 18, pairs: 18, foundString: 8, foundInt: 8, extra: 2},
	},
	"dart": {
		"default":        {findings: 90, pairs: 90, foundString: 34, foundInt: 0, extra: 56},
		"-numeric-taint": {findings: 180, pairs: 180, foundString: 34, foundInt: 34, extra: 112},
	},
}

func countCtxscc(t *testing.T, dir string, out []byte) ctxsccCounts {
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
	got := ctxsccCounts{findings: len(rep.Findings), pairs: len(found), extra: len(found)}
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
	if flows["string"] != 34 || flows["int"] != 34 {
		t.Fatalf("true flows of flow.jsonl: %v, want 34 of each lane", flows)
	}
	return got
}

// checkCtxscc runs rivus in dir with each set of flags of the language and compares the counts.
func checkCtxscc(t *testing.T, lang, dir string, env []string) {
	t.Helper()
	for name, want := range ctxsccWant[lang] {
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
			if got := countCtxscc(t, dir, out); got != want {
				t.Errorf("counts %+v, want %+v", got, want)
			}
		})
	}
}

func TestScaleHeavyCtxsccGo(t *testing.T) {
	t.Parallel()
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "scale-heavy", "go", "ctxscc"))
	if err != nil {
		t.Fatal(err)
	}
	checkCtxscc(t, "go", dir, nil)
}

func TestScaleHeavyCtxsccDart(t *testing.T) {
	extractor := scaleHeavyDartExtractor(t)
	t.Parallel()
	var env []string
	if extractor != "" {
		env = append(os.Environ(), "RIVUS_DART_EXTRACTOR="+extractor)
	}
	checkCtxscc(t, "dart", scaleHeavyDartPackage(t, "ctxscc"), env)
}
