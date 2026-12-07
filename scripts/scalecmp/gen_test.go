package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A shape without gen and lang is a goscalegen shape of Go, as before.
func TestDefaultGeneratorIsGoscalegen(t *testing.T) {
	c, err := loadConfig("shapes.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range c.Shapes {
		if s.Gen != genGoscalegen || s.Lang != "go" {
			t.Errorf("%s: gen=%s lang=%s", s.Name, s.Gen, s.Lang)
		}
		if strings.Join(s.rivusArgs(), " ") != strings.Join(rivusArgs, " ") {
			t.Errorf("%s: rivus args changed", s.Name)
		}
	}
}

func TestBenchShapeArgs(t *testing.T) {
	c, err := loadConfig(writeConfig(t, `{"defaults":{"gen":"rivus-bench","lang":"dart","param":"n","steps":3,"gate":["adds_total"],"max_ratio":2.5,"fixed":{"per-file":100}},
	 "shapes":[{"name":"a","gen_shapes":"chain","base":50}]}`))
	if err != nil {
		t.Fatal(err)
	}
	s := c.Shapes[0]
	if got := strings.Join(s.genArgs("d", 50), " "); got != "gen-scale -lang dart -shape chain -out d -n 50 -per-file 100" {
		t.Errorf("args %q", got)
	}
	if !strings.Contains(strings.Join(s.rivusArgs(), " "), "-lang dart") {
		t.Errorf("rivus args %v", s.rivusArgs())
	}
}

func TestGeneratorConfigErrors(t *testing.T) {
	for name, in := range map[string]string{
		"unknown gen":       `{"shapes":[{"name":"a","gen":"x","gen_shapes":"scc","param":"n","base":10,"steps":2,"gate":["x"],"max_ratio":2}]}`,
		"unknown lang":      `{"shapes":[{"name":"a","gen":"rivus-bench","lang":"cobol","gen_shapes":"scc","param":"n","base":10,"steps":2,"gate":["x"],"max_ratio":2}]}`,
		"goscalegen + dart": `{"shapes":[{"lang":"dart","name":"a","gen_shapes":"scc","param":"ring","base":10,"steps":2,"gate":["x"],"max_ratio":2}]}`,
	} {
		if _, err := loadConfig(writeConfig(t, in)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

// The shipped Dart configuration: the six shapes of rivus-bench, each with a limit of its own for every gated count, and the sizes of 4N that
// converge (the limit of passes of rivus ends a measurement with exit code 4, which is not measured).
func TestShippedDartConfig(t *testing.T) {
	c, err := loadConfig("shapes-dart.json")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"chain": true, "scc": true, "callsites": true, "nest": true, "dispatch": true, "closure": true}
	for _, s := range c.Shapes {
		if s.Gen != genBench || s.Lang != "dart" || s.Param != "n" {
			t.Errorf("%s: gen=%s lang=%s param=%s", s.Name, s.Gen, s.Lang, s.Param)
		}
		delete(want, s.GenShapes)
		if len(s.Gate) == 0 {
			t.Errorf("%s gates nothing", s.Name)
		}
		for _, m := range s.Gate {
			if _, ok := s.Limits[m]; !ok {
				t.Errorf("%s: no limit of its own for %s", s.Name, m)
			}
		}
		if !contains(s.Gate, "summary_elems") || !contains(s.Gate, "summary_steps") {
			t.Errorf("%s does not gate the summary counts", s.Name)
		}
	}
	if len(want) > 0 {
		t.Errorf("shapes missing: %v", want)
	}
}

func TestPrepareDart(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"bench.dart", "u0000.dart", "flow.jsonl"} {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := prepareDart(dir); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"lib/bench.dart", "lib/u0000.dart", "flow.jsonl", "pubspec.yaml", "rules.yaml", ".dart_tool/package_config.json"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Errorf("%s: %v", f, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "bench.dart")); err == nil {
		t.Error("bench.dart was not moved to lib/")
	}
	// nothing generated is an error, not an empty package
	if err := prepareDart(t.TempDir()); err == nil {
		t.Error("no .dart file: no error")
	}
}

func TestLoadShapesSeveralFiles(t *testing.T) {
	a := writeConfig(t, `{"shapes":[{"name":"a","gen_shapes":"scc","param":"ring","base":10,"steps":2,"gate":["x"],"max_ratio":2}]}`)
	b := writeConfig(t, `{"shapes":[{"name":"b","gen_shapes":"scc","param":"ring","base":10,"steps":2,"gate":["x"],"max_ratio":2}]}`)
	all, err := loadShapes(a + "," + b)
	if err != nil || len(all) != 2 || all[0].Name != "a" || all[1].Name != "b" {
		t.Fatalf("shapes %v, err %v", all, err)
	}
	if _, err := loadShapes(a + "," + a); err == nil {
		t.Error("a name in two files: no error")
	}
	if _, err := loadShapes(","); err == nil {
		t.Error("no file: no error")
	}
}
