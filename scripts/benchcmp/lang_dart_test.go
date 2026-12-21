package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

func TestDartRules(t *testing.T) {
	r, err := dartLang().Rules(t.TempDir(), "ifstatement--if")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Sources []struct{ Symbol string } `yaml:"sources"`
		Sinks   []struct{ Symbol string } `yaml:"sinks"`
	}
	if err := yaml.Unmarshal([]byte(r), &v); err != nil {
		t.Fatalf("not YAML: %v\n%s", err, r)
	}
	// the int source and sink, and the string ones of the rows of type string (rivus-bench v0.3.0)
	if len(v.Sources) != 2 || v.Sources[0].Symbol != "package:rivus_bench_rt/rt.dart#source" || v.Sources[1].Symbol != "package:rivus_bench_rt/rt.dart#sourceString" ||
		len(v.Sinks) != 2 || v.Sinks[0].Symbol != "package:rivus_bench_rt/rt.dart#sink" || v.Sinks[1].Symbol != "package:rivus_bench_rt/rt.dart#sinkString" {
		t.Errorf("sources = %+v, sinks = %+v", v.Sources, v.Sinks)
	}
	for _, want := range []string{`"package:rivus_bench_rt/rt.dart#t"`, "pure: true"} {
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
	if err == nil || !strings.Contains(err.Error(), "was not run") || rows != nil {
		t.Errorf("got %v, rows %v", err, rows)
	}
}

// The extractor is looked for in the order of rivus: the compiled one of `rivus setup dart` counts when nothing is named.
func TestCheckDartExtractor(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfg)
	t.Setenv("HOME", cfg)
	t.Setenv("PATH", t.TempDir())
	if err := checkDartExtractor("", ""); err == nil || !strings.Contains(err.Error(), "was not run") {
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
