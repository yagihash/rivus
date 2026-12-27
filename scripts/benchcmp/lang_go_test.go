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
	for _, want := range []string{"function: github.com/yagihash/rivus-bench/fixtures/go/assignstmt--assign.source", "function: github.com/yagihash/rivus-bench/fixtures/go/assignstmt--assign.sink", "at: arg0",
		"function: github.com/yagihash/rivus-bench/fixtures/go/assignstmt--assign.sourceString", "function: github.com/yagihash/rivus-bench/fixtures/go/assignstmt--assign.sinkString"} {
		if !strings.Contains(r, want) {
			t.Errorf("rules lack %q:\n%s", want, r)
		}
	}
}

// A fake rivus that prints a canned result: runBench reads the truth, runs it per fixture and classifies.
func TestRunBenchFakeRivus(t *testing.T) {
	defer func(b bool) { useBatch = b }(useBatch)
	useBatch = false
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

// With -batch the fixtures are analysed by `rivus analyze -batch`: the fake answers the batch with the canned result for each job, and the rows are those of
// the run of a rivus for each fixture. A job that the batch says did not finish is an error, as an exit 4 of a rivus alone is.
func TestRunBenchBatch(t *testing.T) {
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
	out := `{"findings":[` + finding(7, 13, 8, 6) + `],"uncertainties":[]}`
	// the fake reads the file of the batch for the places to write, writes the canned result there, and answers with the exit that it is told
	fake := func(exit string) string {
		path := filepath.Join(t.TempDir(), "rivus")
		script := "#!/bin/sh\n[ \"$1 $2\" = 'analyze -batch' ] || { echo \"not a batch: $*\" >&2; exit 3; }\n" +
			"n=0; printf '[' \n" +
			"for o in $(grep -o '\"output\":\"[^\"]*\"' \"$3\" | sed 's/\"output\":\"//; s/\"$//'); do\n" +
			"  cat > \"$o\" <<'EOF'\n" + out + "\nEOF\n" +
			"  [ $n -gt 0 ] && printf ','; n=$((n+1)); printf '{\"output\":\"%s\",\"exit\":" + exit + "}' \"$o\"\n" +
			"done\nprintf ']'\n"
		if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
		return path
	}
	rows, err := runBench(goLang(), fake("0"), bench, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || rows[0].Class != ImplicitReported || rows[1].Class != FalsePositive || rows[2].Class != Match {
		t.Errorf("rows: %+v", rows)
	}
	if _, err := runBench(goLang(), fake("4"), bench, 1); err == nil || !strings.Contains(err.Error(), "incomplete") {
		t.Errorf("an analysis that did not finish must be an error, got %v", err)
	}
}
