package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// testdata/dart/cases/evlim holds the shape of the eventloop program of rivus-bench in which a limit that is read decides whether a
// handler is called (an implicit flow: the sink gets a count that no source has touched). A function whose name ends in F has the
// flow and rivus reports it, one that ends in C has none, one that ends in MissF has the flow and rivus does not report it (the test
// pins that there is no finding, so that a fix shows as a failure to turn into F). A finding is told by the function of its source
// (the sink is the same function for all of them). The ones that are reported are reported by the cut of an access path (see lib.dart),
// not by a model of the implicit flow. With -numeric-taint only: the value is an int.
func TestDartEvLimTable(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "cases", "evlim"))
	if err != nil {
		t.Fatal(err)
	}
	extractor, err := filepath.Abs(filepath.Join("..", "..", "extractor", "dart"))
	if err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(filepath.Join(dir, "lib", "lib.dart"))
	if err != nil {
		t.Fatal(err)
	}
	names := regexp.MustCompile(`(?m)^void (\w+)\(`).FindAllStringSubmatch(string(src), -1)
	if len(names) < 8 {
		t.Fatalf("the case functions were not found: %d", len(names))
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
	irFile := filepath.Join(t.TempDir(), "evlim.jsonl")
	if err := os.WriteFile(irFile, stream, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, flags := range [][]string{{"-numeric-taint"}} {
		args := append([]string{"analyze", "-ir", irFile, "-rules", filepath.Join(dir, "rules.yaml")}, flags...)
		c := exec.Command(binary, args...)
		c.Dir = dir
		out, err := c.Output()
		if err = notFailedIf(err, false); err != nil {
			t.Fatalf("analyze %v: %v", flags, err)
		}
		var rep report.Report
		if err := json.Unmarshal(out, &rep); err != nil {
			t.Fatal(err)
		}
		seen := map[string]bool{}
		for _, f := range rep.Findings {
			seen[f.Source.Func[strings.LastIndex(f.Source.Func, "#")+1:]] = true
		}
		for _, m := range names {
			n := m[1]
			switch {
			case strings.HasSuffix(n, "MissF"):
				if seen[n] {
					t.Errorf("%v: %s: found now: rename it to ...F", flags, n)
				}
			case strings.HasSuffix(n, "F"):
				if !seen[n] {
					t.Errorf("%v: %s: no finding: the case has a flow", flags, n)
				}
			case strings.HasSuffix(n, "C"):
				if seen[n] {
					t.Errorf("%v: %s: a finding where nothing flows", flags, n)
				}
			}
		}
	}
}
