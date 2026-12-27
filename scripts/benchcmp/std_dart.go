package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// dartStdWorkspace copies the Dart std fixtures (stdlib/dart/<kind>/) into tmp/dart-std/<kind>, next to the pubspec.yaml of stdlib/dart with the path of the
// runtime made absolute (`dart pub get --offline` is run there once). No line of a fixture is changed: the ground truth names lines of fixture.dart, and
// the fixture imports the runtime of the harness itself.
func dartStdWorkspace(bench, tmp string) (string, error) {
	ws := filepath.Join(tmp, "dart-std")
	pub, err := os.ReadFile(filepath.Join(stdRoot(bench, "dart"), "pubspec.yaml"))
	if err != nil {
		return "", err
	}
	rt, err := filepath.Abs(filepath.Join(bench, "harness", "rt", "dart"))
	if err != nil {
		return "", err
	}
	const rel = "path: ../../harness/rt/dart"
	if !strings.Contains(string(pub), rel) {
		return "", fmt.Errorf("stdlib/dart/pubspec.yaml has no %q: the workspace of the Dart std fixtures cannot be made", rel)
	}
	pub = []byte(strings.Replace(string(pub), rel, "path: "+rt, 1))
	if err := copyProgram(stdRoot(bench, "dart"), ws, ".dart", ""); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(ws, "pubspec.yaml"), pub, 0o644); err != nil {
		return "", err
	}
	dart := dartCommand()
	cmd := exec.Command(dart[0], append(append([]string{}, dart[1:]...), "pub", "get", "--offline")...)
	cmd.Dir = ws
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("%s: `dart pub get --offline` in %s failed: %w: %s", dartNotRun, ws, err, strings.TrimSpace(string(out)))
	}
	return ws, nil
}

func dartStdLang(ws string) Lang {
	return Lang{
		Name:     "dart",
		Title:    "Dart",
		Rules:    func(_, _ string) (string, error) { return dartRules, nil },
		RuleFile: dartRuleFile,
		Args: func(bench, kind string) []string {
			args := []string{"-lang", "dart", "-allow-deps-under", filepath.Join(bench, "harness"), "-C", filepath.Join(ws, kind)}
			if dartExtractor != "" {
				args = append(args, "-dart-extractor", dartExtractor)
			}
			return args
		},
		Check: func(bench string) error { return checkDart(bench, dartExtractor) },
	}
}
