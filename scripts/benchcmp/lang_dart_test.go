package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

func TestDartRules(t *testing.T) {
	bench := t.TempDir()
	if err := os.MkdirAll(filepath.Join(bench, "harness", "rt", "dart"), 0o755); err != nil {
		t.Fatal(err)
	}
	rt := filepath.Join(bench, "harness", "rt", "dart", "rt.dart")
	if err := os.WriteFile(rt, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	r, err := dartLang().Rules(bench, "ifstatement--if")
	if err != nil {
		t.Fatal(err)
	}
	real, _ := filepath.EvalSymlinks(rt)
	for _, want := range []string{`symbol: "file://` + real + `#source"`, `symbol: "file://` + real + `#sink"`, `symbol: "file://` + real + `#t"`, "pure: true"} {
		if !strings.Contains(r, want) {
			t.Errorf("rules lack %q:\n%s", want, r)
		}
	}
}

// Where there is no Dart, the run stops and says so; nothing is returned.
func TestDartNotRun(t *testing.T) {
	bench := t.TempDir()
	if err := os.MkdirAll(filepath.Join(bench, "fixtures", "dart"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", t.TempDir())
	t.Setenv("RIVUS_DART", "")
	rows, err := runLangs("go,dart", "rivus", bench, 1)
	if err == nil || !strings.Contains(err.Error(), "実行していません") || rows != nil {
		t.Errorf("got %v, rows %v", err, rows)
	}
}

// A checkout whose path holds ": " and " #" still gives rules that are YAML with the symbol as one value.
func TestDartRulesQuoted(t *testing.T) {
	bench := filepath.Join(t.TempDir(), "a: b #c")
	dir := filepath.Join(bench, "harness", "rt", "dart")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "rt.dart"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	r, err := dartLang().Rules(bench, "x")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Sources []struct{ Symbol string } `yaml:"sources"`
	}
	if err := yaml.Unmarshal([]byte(r), &v); err != nil {
		t.Fatalf("not YAML: %v\n%s", err, r)
	}
	if len(v.Sources) != 1 || !strings.HasSuffix(v.Sources[0].Symbol, "#source") || !strings.Contains(v.Sources[0].Symbol, "rt.dart") {
		t.Errorf("sources = %+v", v.Sources)
	}
}

// The extractor is looked for in the order of rivus: the compiled one of `rivus setup dart` counts when nothing is named.
func TestCheckDartExtractor(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfg)
	t.Setenv("HOME", cfg)
	t.Setenv("PATH", t.TempDir())
	if err := checkDartExtractor("", ""); err == nil || !strings.Contains(err.Error(), "実行していません") {
		t.Errorf("nothing installed: %v", err)
	}
	base, _ := os.UserConfigDir()
	exe := filepath.Join(t.TempDir(), "rivus-dart")
	if err := os.WriteFile(exe, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(base, "rivus", "dart"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "rivus", "dart", "installed.json"), []byte(`{"exe":"`+exe+`"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := checkDartExtractor("", ""); err != nil {
		t.Errorf("compiled extractor: %v", err)
	}
	if err := checkDartExtractor("no-such-extractor", ""); err == nil {
		t.Error("a named extractor that is missing must stop the run")
	}
}
