package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// tools are the generators, built once per run: goscalegen of this checkout, and the harness of rivus-bench (run in the checkout of
// rivus-bench, which reads its own truth/ directory) when a shape uses it.
type tools struct {
	goscalegen string
	harness    string
	benchDir   string
}

// dartRivusArgs: the Dart input of gen-scale is made a package by prepareDart (lib/, pubspec.yaml, .dart_tool/package_config.json, rules.yaml).
// No -numeric-taint: the work of the lane of strings is what is counted (the int lane runs with it and drops to a number in the sources; see README).
var dartRivusArgs = []string{"analyze", "-workers", "1", "-no-deps", "-lang", "dart", "-detail", "summary", "-rules", "rules.yaml", "./..."}

func (s *Shape) rivusArgs() []string {
	if s.Lang == "dart" {
		return dartRivusArgs
	}
	return rivusArgs
}

// needsBench says whether a shape is made by rivus-bench.
func needsBench(shapes []Shape) bool {
	for i := range shapes {
		if shapes[i].Gen == genBench {
			return true
		}
	}
	return false
}

// generate writes the input of the shape at size n into dir, and makes it ready for rivus.
func (t *tools) generate(ctx context.Context, s *Shape, dir string, n int) error {
	if s.Gen != genBench {
		if _, err := command(ctx, "", t.goscalegen, s.genArgs(dir, n)...); err != nil {
			return fmt.Errorf("goscalegen: %w", err)
		}
		return nil
	}
	if _, err := command(ctx, t.benchDir, t.harness, s.genArgs(dir, n)...); err != nil {
		return fmt.Errorf("rivus-bench gen-scale: %w", err)
	}
	if s.Lang == "dart" {
		return prepareDart(dir)
	}
	return nil
}

// dartRules: the source and the sink of the harness of rivus-bench (bench.dart): source(k) and sourceString(k), sink(j, v) and sinkString(j, v)
// (the value is the argument 1).
const dartRules = `ruleset: rivus/scalecmp-dart@1

sources:
  - symbol: "package:scalegen/bench.dart#source"
    labels: [bench]
  - symbol: "package:scalegen/bench.dart#sourceString"
    labels: [bench]

sinks:
  - symbol: "package:scalegen/bench.dart#sink"
    args: [1]
    category: bench
  - symbol: "package:scalegen/bench.dart#sinkString"
    args: [1]
    category: bench
`

// prepareDart makes the directory of gen-scale a Dart package named scalegen: the files go to lib/, so that their functions are
// package:scalegen/<file>#<name> (a file outside lib/ is named by its absolute path, which no rule can name). package_config.json is written
// here, not by `dart pub get`: the package has no dependency, and the Dart SDK is not run for it.
func prepareDart(dir string) error {
	files, err := filepath.Glob(filepath.Join(dir, "*.dart"))
	if err != nil || len(files) == 0 {
		return fmt.Errorf("gen-scale made no .dart file in %s", dir)
	}
	if err := os.MkdirAll(filepath.Join(dir, "lib"), 0o755); err != nil {
		return err
	}
	for _, f := range files {
		if err := os.Rename(f, filepath.Join(dir, "lib", filepath.Base(f))); err != nil {
			return err
		}
	}
	write := map[string]string{
		"pubspec.yaml": "name: scalegen\nenvironment:\n  sdk: ^3.0.0\n",
		"rules.yaml":   dartRules,
		filepath.Join(".dart_tool", "package_config.json"): `{"configVersion": 2, "packages": [{"name": "scalegen", "rootUri": "../", "packageUri": "lib/", "languageVersion": "3.0"}]}` + "\n",
	}
	for name, body := range write {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// buildTools builds what the shapes need. benchDir is the checkout of rivus-bench ("" : scripts/bench/fetch.sh gives it).
func buildTools(ctx context.Context, repo, work, benchDir string, shapes []Shape) (*tools, error) {
	t := &tools{goscalegen: filepath.Join(work, "goscalegen")}
	if _, err := command(ctx, repo, "go", "build", "-o", t.goscalegen, "./internal/testutil/goscalegen"); err != nil {
		return nil, fmt.Errorf("building goscalegen: %w", err)
	}
	if !needsBench(shapes) {
		return t, nil
	}
	if benchDir == "" {
		out, err := command(ctx, repo, "scripts/bench/fetch.sh")
		if err != nil {
			return nil, fmt.Errorf("rivus-bench: %w", err)
		}
		benchDir = strings.TrimSpace(string(out))
	}
	abs, err := filepath.Abs(benchDir)
	if err != nil {
		return nil, err
	}
	t.benchDir, t.harness = abs, filepath.Join(work, "harness")
	if _, err := command(ctx, abs, "go", "build", "-o", t.harness, "./harness/cmd/harness"); err != nil {
		return nil, fmt.Errorf("building the harness of rivus-bench: %w", err)
	}
	return t, nil
}
