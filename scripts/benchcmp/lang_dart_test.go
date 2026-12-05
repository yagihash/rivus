package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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
	for _, want := range []string{"symbol: file://" + real + "#source", "symbol: file://" + real + "#sink", "symbol: file://" + real + "#t", "pure: true"} {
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
