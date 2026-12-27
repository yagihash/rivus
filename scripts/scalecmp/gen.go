package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// tools are the generators, built once per run: goscalegen of this checkout, and the harness of rivus-bench (run in the checkout of
// rivus-bench, which reads its own truth/ directory) when a shape uses it.
type tools struct {
	goscalegen string
	harness    string
	benchDir   string
}

// dartRivusArgs: the Dart input of gen-scale is made a package by prepareDart (lib/, pubspec.yaml, .dart_tool/package_config.json, rules.yaml and rules.rules.yaml).
// No -numeric-taint: the work of the lane of strings is what is counted (the int lane runs with it and drops to a number in the sources; see doc.go).
var dartRivusArgs = []string{"analyze", "-workers", "1", "-no-deps", "-lang", "dart", "-detail", "summary", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./..."}

// rustRivusArgs: the Rust input of gen-scale is a crate (Cargo.toml, main.rs), made ready by prepareRust. Like Dart, no -numeric-taint. The Rust extractor
// needs its own environment (a pinned nightly on PATH, RIVUS_UNSAFE_HOST_EXEC=1 for this trusted input, and so on; see doc.go), which scalecmp passes on as it is.
var rustRivusArgs = []string{"analyze", "-workers", "1", "-no-deps", "-lang", "rust", "-detail", "summary", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./..."}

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
	switch s.Lang {
	case "go":
		return prepareGo(dir)
	case "dart":
		if s.dependency() == depPubCache {
			return prepareDartPubCache(ctx, s, dir)
		}
		return prepareDart(dir)
	case "rust":
		return prepareRust(ctx, dir)
	}
	return nil
}

// benchRules is the rule file of the model files below: the values of their sources must not reach their sinks.
const benchRules = `rules:
  - rule: bench
    pairs:
      - pair: input
        value_from:
          - {label: '*'}
        used_as:
          - {label: migrated/sink.bench}
`

// writeRules writes the model file of a generated input (rules.yaml) and the rule file that goes with it (rules.rules.yaml)
// into dir.
func writeRules(dir, model string) error {
	if err := os.WriteFile(filepath.Join(dir, "rules.yaml"), []byte(model), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "rules.rules.yaml"), []byte(benchRules), 0o644)
}

// goRules: the source and the sink of the harness of rivus-bench (bench.go), as in dartRules.
const goRules = `model: bench/scalecmp-go
language: go
entries:
  - function: scalebench.source
    value_from:
      - {at: result, label: migrated/source.bench}
  - function: scalebench.sourceString
    value_from:
      - {at: result, label: migrated/source.bench}
  - function: scalebench.sink
    used_as:
      - {at: arg1, label: migrated/sink.bench}
  - function: scalebench.sinkString
    used_as:
      - {at: arg1, label: migrated/sink.bench}
labels:
  value_from:
    - means: a value of bench
      name: migrated/source.bench
  used_as:
    - means: a sink of bench
      name: migrated/sink.bench
`

// prepareGo adds the rules to the directory of gen-scale, which is a module as it is.
func prepareGo(dir string) error {
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); err != nil {
		return fmt.Errorf("gen-scale made no go.mod: %w", err)
	}
	return writeRules(dir, goRules)
}

// dartRules: the source and the sink of the harness of rivus-bench (bench.dart): source(k) and sourceString(k), sink(j, v) and sinkString(j, v)
// (the value is the argument 1).
const dartRules = `model: bench/scalecmp-dart
language: dart
entries:
  - function: "package:scalegen/bench.dart#source"
    value_from:
      - {at: result, label: migrated/source.bench}
  - function: "package:scalegen/bench.dart#sourceString"
    value_from:
      - {at: result, label: migrated/source.bench}
  - function: "package:scalegen/bench.dart#sink"
    used_as:
      - {at: arg1, label: migrated/sink.bench}
  - function: "package:scalegen/bench.dart#sinkString"
    used_as:
      - {at: arg1, label: migrated/sink.bench}
labels:
  value_from:
    - means: a value of bench
      name: migrated/source.bench
  used_as:
    - means: a sink of bench
      name: migrated/sink.bench
`

// prepareDart makes the directory of gen-scale a Dart package named scalegen: the files go to lib/, so that their functions are
// package:scalegen/<file>#<name> (a file outside lib/ is named by its absolute path, which no rule can name). package_config.json is written
// here, not by `dart pub get`, and the Dart SDK is not run for it: the only dependency there can be is the path package biglib/ (bigdep).
func prepareDart(dir string) error {
	if err := moveToLib(dir); err != nil {
		return err
	}
	pubspec := "name: scalegen\nenvironment:\n  sdk: ^3.0.0\n"
	packages := `{"name": "scalegen", "rootUri": "../", "packageUri": "lib/", "languageVersion": "3.0"}`
	if _, err := os.Stat(filepath.Join(dir, "biglib")); err == nil {
		pubspec += "dependencies:\n  biglib:\n    path: biglib\n"
		packages += `, {"name": "biglib", "rootUri": "../biglib", "packageUri": "lib/", "languageVersion": "3.0"}`
	}
	write := map[string]string{
		"pubspec.yaml": pubspec,
		filepath.Join(".dart_tool", "package_config.json"): `{"configVersion": 2, "packages": [` + packages + `]}` + "\n",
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
	return writeRules(dir, dartRules)
}

// prepareDartPubCache makes ready the input whose library is a hosted package (wrapdep and -place dep): the program is app/, and the pub cache
// that holds the package is pub-cache/ beside it, named by PUB_CACHE. The files of app/ go to lib/ (as in prepareDart), rules.yaml names them in the package of gen-scale
// (scalebench), and `dart pub get` resolves the dependency from the cache that gen-scale wrote, without the network.
func prepareDartPubCache(ctx context.Context, s *Shape, dir string) error {
	app, env := s.place(dir)
	if err := moveToLib(app); err != nil {
		return err
	}
	rules := strings.ReplaceAll(dartRules, "package:scalegen/", "package:scalebench/")
	if err := writeRules(app, rules); err != nil {
		return err
	}
	// --suppress-analytics: the tool otherwise writes its configuration into the home directory.
	if err := commandTo(ctx, io.Discard, app, env, "dart", "--suppress-analytics", "pub", "get", "--offline", "--enforce-lockfile"); err != nil {
		return fmt.Errorf("dart pub get: %w", err)
	}
	return nil
}

// moveToLib puts the .dart files of dir into lib/.
func moveToLib(dir string) error {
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

// rustRulesTmpl: the source and the sink of the harness of rivus-bench (bench.rs): source(k) and source_string(k), sink(j, v) and sink_string(j, v)
// (the value is the argument 1). %s is the name of the crate.
const rustRulesTmpl = `model: bench/scalecmp-rust
language: rust
entries:
  - function: %[1]s::bench::source
    value_from:
      - {at: result, label: migrated/source.bench}
  - function: %[1]s::bench::source_string
    value_from:
      - {at: result, label: migrated/source.bench}
  - function: %[1]s::bench::sink
    used_as:
      - {at: arg1, label: migrated/sink.bench}
  - function: %[1]s::bench::sink_string
    used_as:
      - {at: arg1, label: migrated/sink.bench}
labels:
  value_from:
    - means: a value of bench
      name: migrated/source.bench
  used_as:
    - means: a sink of bench
      name: migrated/sink.bench
`

var cargoPackageName = regexp.MustCompile(`(?m)^name\s*=\s*"([^"]+)"`)

// rustCrateName reads the name of the package of the Cargo.toml that gen-scale wrote (the crate is that name with "-" written "_").
func rustCrateName(dir string) (string, error) {
	b, err := os.ReadFile(filepath.Join(dir, "Cargo.toml"))
	if err != nil {
		return "", fmt.Errorf("gen-scale made no Cargo.toml: %w", err)
	}
	m := cargoPackageName.FindSubmatch(b)
	if m == nil {
		return "", fmt.Errorf("no package name in %s/Cargo.toml", dir)
	}
	return strings.ReplaceAll(string(m[1]), "-", "_"), nil
}

// prepareRust makes the directory of gen-scale ready for rivus: rules.yaml and rules.rules.yaml (the crate is named by its Cargo.toml), and Cargo.lock, which gen-scale does not
// write and which the first cargo makes (made while rivus read the crate, it fails the run: see scripts/bench/rust-lockfiles.sh). `cargo generate-lockfile
// --offline`: the crate has no dependency, so nothing is downloaded.
func prepareRust(ctx context.Context, dir string) error {
	crate, err := rustCrateName(dir)
	if err != nil {
		return err
	}
	if err := writeRules(dir, fmt.Sprintf(rustRulesTmpl, crate)); err != nil {
		return err
	}
	if _, err := command(ctx, dir, "cargo", "generate-lockfile", "--offline"); err != nil {
		return fmt.Errorf("cargo: %w", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "Cargo.lock")); err != nil {
		return fmt.Errorf("no Cargo.lock after cargo generate-lockfile: %w", err)
	}
	return nil
}
