package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderRules(t *testing.T) {
	r, err := goLang().Rules("", "assignstmt--assign")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"symbol: github.com/yagihash/rivus-bench/fixtures/go/assignstmt--assign.source", "symbol: github.com/yagihash/rivus-bench/fixtures/go/assignstmt--assign.sink", "args: [0]",
		"symbol: github.com/yagihash/rivus-bench/fixtures/go/assignstmt--assign.sourceString", "symbol: github.com/yagihash/rivus-bench/fixtures/go/assignstmt--assign.sinkString"} {
		if !strings.Contains(r, want) {
			t.Errorf("rules lack %q:\n%s", want, r)
		}
	}
}

// A fake rivus that prints a canned result: runBench reads the truth, runs it per fixture and classifies.
func TestRunBenchFakeRivus(t *testing.T) {
	bench := t.TempDir()
	for _, d := range []string{filepath.Join("truth", "go"), filepath.Join("fixtures", "go", "b--v")} {
		if err := os.MkdirAll(filepath.Join(bench, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(bench, "truth", "go", "b--v.flow.jsonl"), []byte(truthSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bench, "fixtures", "go", "b--v", "fixture.go"), []byte(fixtureSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	fake := filepath.Join(t.TempDir(), "rivus")
	out := `{"findings":[` + finding(7, 13, 8, 6) + `],"uncertainties":[]}`
	if err := os.WriteFile(fake, []byte("#!/bin/sh\ncat <<'EOF'\n"+out+"\nEOF\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	rows, err := runBench(goLang(), fake, bench, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || rows[0].Class != ImplicitReported || rows[1].Class != FalsePositive || rows[2].Class != Match {
		t.Errorf("rows: %+v", rows)
	}

	failing := filepath.Join(t.TempDir(), "rivus")
	if err := os.WriteFile(failing, []byte("#!/bin/sh\necho incomplete >&2\nexit 4\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := runBench(goLang(), failing, bench, 1); err == nil || !strings.Contains(err.Error(), "incomplete") {
		t.Errorf("an exit of rivus other than 0 must be an error, got %v", err)
	}
}
