package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// The fixed cases of the heavy shapes (testdata/scale-heavy) are small inputs of `harness gen-scale` of rivus-bench, made ready for
// rivus as scripts/scalecmp makes them: wide (wide/n12-rk), wrap (wrap/n12), wrapwide (wrap/n12-wide), bigdep (bigdep/n12),
// recvswap (recvswap/n12), twice (twice/n12) and recclosure (n 3, fields 2) of its perf/ (ctxscc, treewalk and hooks are in scale_heavy_counted_test.go).
// flow.jsonl names the flows that are true. Each flow of the lane of strings (the one that needs no -numeric-taint) must be found,
// so that a number measured on the same shape at a bigger size is a number of a shape that is analysed right. The number of findings
// is fixed too: rivus can report more than the true flows, and a change of that number is a change of what rivus finds. In recvswap
// most findings are not true flows: a write through the rebound receiver is not a strong update there, and the children of a node are
// not told apart. In recclosure half of the findings are the controls, each with a pointer_alias uncertainty.
var scaleHeavyFindings = map[string]map[string]int{
	"go":   {"wide": 18, "wrap": 4, "wrapwide": 5, "bigdep": 4, "recvswap": 266, "twice": 1, "recclosure": 6},
	"dart": {"wide": 12, "wrap": 4, "wrapwide": 4, "bigdep": 4, "recvswap": 246, "twice": 1, "recclosure": 6},
}

// scaleHeavyDartOthers are the findings of the Dart cases that are not true flows of flow.jsonl ("source sink", by line): bigdep's
// stores the value in another element of a list than the one that is read.
var scaleHeavyDartOthers = map[string][]string{"bigdep": {"u0000.dart:43 u0000.dart:43"}}

// checkScaleHeavy checks the report of a fixed case. With eachFinding, every finding is also one of the true flows or of others, and
// no two are of the same lines: with the number, this fixes where each finding is.
func checkScaleHeavy(t *testing.T, dir string, out []byte, want int, eachFinding bool, others []string) {
	t.Helper()
	var rep report.Report
	if err := json.Unmarshal(out, &rep); err != nil {
		t.Fatal(err)
	}
	if len(rep.LoadErrors) != 0 {
		t.Fatalf("load errors: %v", rep.LoadErrors)
	}
	if len(rep.Findings) != want {
		t.Errorf("%d findings, want %d", len(rep.Findings), want)
	}
	// "u0000.go:4" of a position; flow.jsonl has "u0000.go:4:7"
	at := func(file string, line int) string { return filepath.Base(file) + ":" + strconv.Itoa(line) }
	found := map[[2]string]bool{}
	for _, f := range rep.Findings {
		found[[2]string{at(f.Source.Position.File, f.Source.Position.Line), at(f.Sink.Position.File, f.Sink.Position.Line)}] = true
	}
	b, err := os.ReadFile(filepath.Join(dir, "flow.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	flows := 0
	expected := map[[2]string]bool{}
	for _, o := range others {
		src, sink, _ := strings.Cut(o, " ")
		expected[[2]string{src, sink}] = true
	}
	for line := range strings.Lines(string(b)) {
		var row struct {
			Flow               bool
			Type, Source, Sink string
		}
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			t.Fatal(err)
		}
		if !row.Flow || row.Type != "string" {
			continue
		}
		flows++
		src, sink := strings.Split(row.Source, ":"), strings.Split(row.Sink, ":")
		pair := [2]string{src[0] + ":" + src[1], sink[0] + ":" + sink[1]}
		expected[pair] = true
		if !found[pair] {
			t.Errorf("the flow %s -> %s is not found", row.Source, row.Sink)
		}
	}
	if flows == 0 {
		t.Error("flow.jsonl names no flow")
	}
	if !eachFinding {
		return
	}
	for pair := range found {
		if !expected[pair] {
			t.Errorf("a finding %s -> %s that no flow of the case expects", pair[0], pair[1])
		}
	}
	if len(found) != len(rep.Findings) {
		t.Errorf("%d findings are at %d pairs of lines", len(rep.Findings), len(found))
	}
}

func TestScaleHeavyGo(t *testing.T) {
	for shape, want := range scaleHeavyFindings["go"] {
		t.Run(shape, func(t *testing.T) {
			t.Parallel()
			dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "scale-heavy", "go", shape))
			if err != nil {
				t.Fatal(err)
			}
			deps := []string{"-no-deps"}
			if shape == "bigdep" { // the library of the shape is a second module
				deps = []string{"-dep-dir", "biglib"}
			}
			args := append(append([]string{"analyze", "-workers", "1", "-lang", "go", "-rules", "rules.yaml"}, deps...), "./...")
			cmd := exec.Command(binary, args...)
			cmd.Dir = dir
			out, err := cmd.Output()
			if err != nil {
				t.Fatalf("analyze: %v", err)
			}
			checkScaleHeavy(t, dir, out, want, shape == "twice", nil)
		})
	}
}

// scaleHeavyPackageConfig is what `dart pub get` writes for the package of a fixed case; .dart_tool/ is not in git.
func scaleHeavyPackageConfig(dir string) string {
	packages := `{"name": "scalegen", "rootUri": "../", "packageUri": "lib/", "languageVersion": "3.0"}`
	if _, err := os.Stat(filepath.Join(dir, "biglib")); err == nil {
		packages += `, {"name": "biglib", "rootUri": "../biglib", "packageUri": "lib/", "languageVersion": "3.0"}`
	}
	return `{"configVersion": 2, "packages": [` + packages + `]}` + "\n"
}

// scaleHeavyDartExtractor is the value of RIVUS_DART_EXTRACTOR for the Dart cases; without any, the test is skipped. An extractor in
// RIVUS_DART_EXTRACTOR is used as it is, RIVUS_DART is the dart command of CI, and rivus-dart of PATH is used only when it is the one of
// this tree (pathDartExtractor). The value names the program: rivus would otherwise prefer the one that `rivus setup dart` installed.
func scaleHeavyDartExtractor(t *testing.T) string {
	t.Helper()
	extractor := os.Getenv("RIVUS_DART_EXTRACTOR")
	if dart := os.Getenv("RIVUS_DART"); extractor == "" && dart != "" {
		dir, err := filepath.Abs("../../extractor/dart")
		if err != nil {
			t.Fatal(err)
		}
		extractor = dart + " run " + filepath.Join(dir, "bin", "rivus_dart.dart")
	}
	if extractor == "" {
		exe, why := pathDartExtractor(t)
		if exe == "" {
			skipOrFail(t, "RIVUS_DART", why)
		}
		extractor = "'" + exe + "'" // (one word of the command, also with a space in the path)
	}
	return extractor
}

// scaleHeavyDartPackage copies a Dart case to a temporary directory and makes it a package.
func scaleHeavyDartPackage(t *testing.T, shape string) string {
	t.Helper()
	src, err := filepath.Abs(filepath.Join("..", "..", "testdata", "scale-heavy", "dart", shape))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(src)); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, ".dart_tool"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".dart_tool", "package_config.json"), []byte(scaleHeavyPackageConfig(dir)), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestScaleHeavyDart(t *testing.T) {
	extractor := scaleHeavyDartExtractor(t)
	for shape, want := range scaleHeavyFindings["dart"] {
		t.Run(shape, func(t *testing.T) {
			t.Parallel()
			dir := scaleHeavyDartPackage(t, shape)
			cmd := exec.Command(binary, "analyze", "-workers", "1", "-no-deps", "-lang", "dart", "-rules", "rules.yaml", "./...")
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "RIVUS_DART_EXTRACTOR="+extractor)
			out, err := cmd.Output()
			if err != nil {
				t.Fatalf("analyze: %v", err)
			}
			// recvswap has too many findings that are not true flows to list each, and recclosure reports its controls
			checkScaleHeavy(t, dir, out, want, shape != "recvswap" && shape != "recclosure", scaleHeavyDartOthers[shape])
		})
	}
}
