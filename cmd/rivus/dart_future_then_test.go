package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Future.then (testdata/dart/cases/futurethen, the real Dart extractor): the result is what the callback returns, so a callback
// that returns a constant stays quiet, and a callback that is not known keeps the finding and says on it that the call was
// assumed (assumed_call), so that it is no silent miss.
func TestDartFutureThen(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "cases", "futurethen"))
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
	rules := modelAndRules(t, `model: test/dart_future_then
language: dart
labels:
  used_as: [{name: test/sink.cmd, means: a sink of cmd}]
entries:
- function: package:futurethen/main.dart#source
  value_from: [{at: result, label: http.request}]
- function: package:futurethen/main.dart#sink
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
			Kind string `json:"kind"`
			Func string `json:"func"`
		} `json:"uncertainties"`
	}
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatal(err)
	}
	short := func(s string) string { return s[strings.LastIndex(s, "#")+1:] }
	found := map[string]bool{}
	for _, f := range r.Findings {
		found[short(f.Source.Func)] = true
	}
	said := map[string]bool{}
	for _, u := range r.Uncertainties {
		if u.Kind == "assumed_call" {
			said[short(u.Func)] = true
		}
	}
	for _, fn := range []string{"t_named", "t_closure", "t_tearoff_future", "t_closure_future"} {
		if !found[fn] {
			t.Errorf("no finding from %s", fn)
		}
	}
	for _, fn := range []string{"q_tearoff_const", "q_closure_const", "q_future_const"} {
		if found[fn] {
			t.Errorf("finding from %s: the callback returns a constant, so the result does not carry the value", fn)
		}
	}
	for _, fn := range []string{"u_param", "u_param_future"} {
		if !found[fn] || !said[fn] {
			t.Errorf("%s: finding %v, assumed_call %v; want both\n%s", fn, found[fn], said[fn], out)
		}
	}
}
