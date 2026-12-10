package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A listener that a constructor starts on a stream of the object it builds (testdata/dart/cases/ctorreader, the real Dart
// extractor): what it is given is added later, by the caller of the constructor, and the summary of the constructor cannot say
// that. The sink of the listener is said (concurrency, at the sink), not left silent; a caller that adds a constant gets no
// finding.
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
	rules := filepath.Join(t.TempDir(), "rules.yaml")
	if err := os.WriteFile(rules, []byte(`ruleset: t/ctorreader@1
sources:
  - symbol: package:ctorreader/main.dart#source
    labels: [user_input]
sinks:
  - symbol: package:ctorreader/main.dart#sink
    args: [0]
    category: cmd
`), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(binary, "analyze", "-rules", rules, "./...")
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
	said := false
	for _, u := range r.Uncertainties {
		if u.Kind == "concurrency" && strings.HasSuffix(u.Func, "#Bus.read") && u.Position.Line == 17 {
			said = true
		}
	}
	if !said {
		t.Error("the sink of the listener that the constructor started is not said (concurrency at main.dart:17)")
	}
	for _, f := range r.Findings {
		if strings.HasSuffix(f.Source.Func, "#idle") {
			t.Errorf("a finding from idle, which adds a constant")
		}
	}
}
