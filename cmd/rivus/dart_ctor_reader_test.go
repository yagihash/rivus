package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A callback that a constructor starts over a collection of the object it builds (testdata/dart/cases/ctorreader, the real Dart
// extractor): what it is given is added later, by the caller of the constructor. The summary of the constructor carries the sink
// read of its result, so the caller that adds a source gets the finding (and the sink is not said as unfilled), and a caller that
// adds a constant gets none.
func TestDartCtorReader(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "cases", "ctorreader"))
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
	rules := modelAndRules(t, `model: test/dart_ctor_reader
language: dart
labels:
  used_as: [{name: test/sink.cmd, means: a sink of cmd}]
entries:
- function: package:ctorreader/main.dart#source
  value_from: [{at: result, label: http.request}]
- function: package:ctorreader/main.dart#sink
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
			Source struct{ Func string } `json:"source"`
		} `json:"findings"`
		Uncertainties []struct {
			Kind     string `json:"kind"`
			Func     string `json:"func"`
			Position struct {
				Line int `json:"line"`
			} `json:"position"`
		} `json:"uncertainties"`
	}
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatal(err)
	}
	for _, u := range r.Uncertainties {
		if u.Kind == "concurrency" && strings.HasSuffix(u.Func, "#Bus.read") {
			t.Errorf("the summary of the constructor carries the sink, but it is said as unfilled (main.dart:%d)", u.Position.Line)
		}
	}
	var fed bool
	for _, f := range r.Findings {
		fed = fed || strings.HasSuffix(f.Source.Func, "#fed")
		if strings.HasSuffix(f.Source.Func, "#idle") {
			t.Errorf("a finding from idle, which adds a constant")
		}
	}
	if !fed {
		t.Error("no finding from fed: it adds a source to the stream that the constructor listens to")
	}
}
