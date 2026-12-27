package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// A function that copies every field of its argument to the same field of its result has a summary that may be folded
// into one output (testdata/dart/cases/summaryfold, the real Dart extractor); one that copies some of the fields or moves
// one is not. A value in one field reaches that field of the result and no other, folded or not.
func TestDartSummaryFold(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "cases", "summaryfold"))
	if err != nil {
		t.Fatal(err)
	}
	extractor, err := filepath.Abs(filepath.Join("..", "..", "extractor", "dart"))
	if err != nil {
		t.Fatal(err)
	}
	words := strings.Fields(dart)
	if _, err := os.Stat(filepath.Join(dir, ".dart_tool", "package_config.json")); err != nil {
		get := exec.Command(words[0], append(append([]string{}, words[1:]...), "pub", "get", "--offline")...)
		get.Dir = dir
		if out, err := get.CombinedOutput(); err != nil {
			t.Fatalf("pub get: %v\n%s", err, out)
		}
	}
	rules := modelAndRules(t, `model: test/dart_summary_fold
language: dart
labels:
  used_as: [{name: test/sink.cmd, means: a sink of cmd}]
entries:
- function: package:summaryfold/main.dart#source
  value_from: [{at: result, label: http.request}]
- function: package:summaryfold/main.dart#whole
  value_from: [{at: result, label: http.request}]
- function: package:summaryfold/main.dart#sink
  used_as: [{at: arg0, label: test/sink.cmd}]
`, `rules:
- rule: cmd
  pairs: [{pair: input, value_from: [{label: '*'}], used_as: [{label: test/sink.cmd}]}]
`)
	cmd := exec.Command(binary, append(append([]string{"analyze"}, rules...), "./...")...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "RIVUS_DART_EXTRACTOR="+dart+" run "+filepath.Join(extractor, "bin", "rivus_dart.dart"))
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	var r struct {
		Findings []struct {
			Sink struct{ Func string } `json:"sink"`
		} `json:"findings"`
		Stats struct {
			SummaryElems int `json:"summary_elems"`
		} `json:"stats"`
	}
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range r.Findings {
		if i := strings.LastIndex(f.Sink.Func, "#"); i >= 0 {
			got = append(got, f.Sink.Func[i+1:])
		}
	}
	sort.Strings(got)
	want := []string{"assignedAFound", "chainAFound", "copyAFound", "movedBFound", "partialAFound", "wideAFound"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("findings from %v, want %v", got, want)
	}
	// The findings are the same with and without folding. The extractor writes the types of a function's results, and
	// without them no summary of the case is folded and it holds more elements than this.
	if n := r.Stats.SummaryElems; n == 0 || n > foldedSummaryElems {
		t.Errorf("summary_elems = %d, want 1..%d", n, foldedSummaryElems)
	}
}

// foldedSummaryElems is the summary_elems of testdata/dart/cases/summaryfold with every copying function folded.
const foldedSummaryElems = 19
