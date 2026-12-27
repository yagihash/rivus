package main

import (
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// The same project in two directories gives the same findings in the same order, with the same ids and fingerprints, though
// its files outside lib/ (testdata/dart/cases/projectroot: functions, a part and closures of bin/) are named by their URIs.
func TestDartFindingsDoNotDependOnTheDirectoryOfTheProject(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	extractor, err := filepath.Abs(filepath.Join("..", "..", "extractor", "dart"))
	if err != nil {
		t.Fatal(err)
	}
	words := strings.Fields(dart)
	findings := func(dir string) string {
		t.Helper()
		if err := os.CopyFS(dir, os.DirFS(filepath.Join("..", "..", "testdata", "dart", "cases", "projectroot"))); err != nil {
			t.Fatal(err)
		}
		get := exec.Command(words[0], append(append([]string{}, words[1:]...), "pub", "get", "--offline")...)
		get.Dir = dir
		if out, err := get.CombinedOutput(); err != nil {
			t.Fatalf("pub get: %v\n%s", err, out)
		}
		cmd := exec.Command(words[0], append(append([]string{}, words[1:]...), "run", "bin/rivus_dart.dart", dir)...)
		cmd.Dir = extractor
		var stderr strings.Builder
		cmd.Stderr = &stderr
		stream, err := cmd.Output()
		if err != nil {
			t.Fatalf("the extractor failed: %v\n%s", err, stderr.String())
		}
		irFile := filepath.Join(t.TempDir(), "projectroot.jsonl")
		if err := os.WriteFile(irFile, stream, fs.FileMode(0o644)); err != nil {
			t.Fatal(err)
		}
		c := exec.Command(binary, "analyze", "-ir", irFile, "-rules", filepath.Join(dir, "rules.yaml"), "-rules", filepath.Join(dir, "rules.rules.yaml"))
		c.Dir = dir
		out, err := c.Output()
		if err = notFailedIf(err, false); err != nil {
			t.Fatalf("analyze: %v", err)
		}
		var rep report.Report
		if err := json.Unmarshal(out, &rep); err != nil {
			t.Fatal(err)
		}
		if len(rep.Findings) != 4 {
			t.Fatalf("%d findings, want 4:\n%s", len(rep.Findings), out)
		}
		text, err := json.Marshal(rep.Findings)
		if err != nil {
			t.Fatal(err)
		}
		// the IDs and symbols that are shown keep their URIs: that is the only difference
		return strings.ReplaceAll(string(text), dir, "ROOT")
	}
	one := findings(filepath.Join(t.TempDir(), "app"))
	two := findings(filepath.Join(t.TempDir(), "another", "place", "app"))
	if one != two {
		t.Errorf("the findings differ with the directory\n%s\n---\n%s", one, two)
	}
}
