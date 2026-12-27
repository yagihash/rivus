package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// Callers at different depths give the same function value to one function that calls it (testdata/dart/cases/specdepth). The
// analysis of that function is made for each depth, and the findings of each caller do not depend on which caller made it
// first, on how often the analysis is run, or on the number of workers: a function whose name ends in F has a flow, one that
// ends in C has none.
func TestDartFunctionValueCalledAtDifferentDepths(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "cases", "specdepth"))
	if err != nil {
		t.Fatal(err)
	}
	extractor, err := filepath.Abs(filepath.Join("..", "..", "extractor", "dart"))
	if err != nil {
		t.Fatal(err)
	}
	words := strings.Fields(dart)
	// the package has no dependency: pub resolves it without the network
	if _, err := os.Stat(filepath.Join(dir, ".dart_tool", "package_config.json")); err != nil {
		get := exec.Command(words[0], append(append([]string{}, words[1:]...), "pub", "get", "--offline")...)
		get.Dir = dir
		if out, err := get.CombinedOutput(); err != nil {
			t.Fatalf("pub get: %v\n%s", err, out)
		}
	}
	cmd := exec.Command(words[0], append(append([]string{}, words[1:]...), "run", "bin/rivus_dart.dart", dir)...)
	cmd.Dir = extractor
	var stderr strings.Builder
	cmd.Stderr = &stderr
	stream, err := cmd.Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v\n%s", err, stderr.String())
	}
	irFile := filepath.Join(t.TempDir(), "specdepth.jsonl")
	if err := os.WriteFile(irFile, stream, 0o644); err != nil {
		t.Fatal(err)
	}
	var first string
	for _, workers := range []string{"1", "4", "1", "4"} {
		args := []string{"analyze", "-ir", irFile, "-rules", filepath.Join(dir, "rules.yaml"), "-rules", filepath.Join(dir, "rules.rules.yaml"), "-workers", workers}
		c := exec.Command(binary, args...)
		c.Dir = dir
		out, err := c.Output()
		if err = notFailedIf(err, false); err != nil {
			t.Fatalf("analyze -workers %s: %v", workers, err)
		}
		var rep report.Report
		if err := json.Unmarshal(out, &rep); err != nil {
			t.Fatal(err)
		}
		seen := map[string]bool{}
		for _, f := range rep.Findings {
			name := f.Sink.Func[strings.LastIndex(f.Sink.Func, "#")+1:]
			seen[name] = true
			if strings.HasSuffix(name, "C") {
				t.Errorf("-workers %s: %s: a finding where nothing flows", workers, name)
			}
		}
		for _, n := range []string{"depth0F", "depth1F", "depth2F"} {
			if !seen[n] {
				t.Errorf("-workers %s: %s: no finding: the case has a flow", workers, n)
			}
		}
		// the findings are the same each time (the rest of the report has the run's own numbers)
		fj, err := json.Marshal(rep.Findings)
		if err != nil {
			t.Fatal(err)
		}
		if first == "" {
			first = string(fj)
		} else if string(fj) != first {
			t.Errorf("-workers %s: the findings differ from the first run", workers)
		}
	}
}
