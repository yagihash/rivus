package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// testdata/dart/cases/stagelist holds a Pipe that keeps a list of stages (closures) in a field, in the shapes that are followed and
// in the ones that are not yet. A function whose name ends in F has a flow that is found, one that ends in C has none, one that
// ends in MissF has a flow that rivus does not find (a known miss: the test pins that there is no finding, so that a fix shows as
// a failure to turn into F). Without -numeric-taint and with it.
func TestDartStageListPipe(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "cases", "stagelist"))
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
	// A case that does not follow the naming (a name that ends in none of F, C, MissF) is not counted by the switch below, and
	// would pass without being looked at: the number of each kind is pinned, so that it is added here by whoever adds a case.
	kinds := map[string]int{}
	for _, m := range names {
		switch n := m[1]; {
		case strings.HasSuffix(n, "MissF"):
			kinds["MissF"]++
		case strings.HasSuffix(n, "F"):
			kinds["F"]++
		case strings.HasSuffix(n, "C"):
			kinds["C"]++
		default:
			kinds[n]++ // sink, applyAll: the helpers that are not cases
		}
	}
	want := map[string]int{"F": 36, "C": 5, "MissF": 1, "sink": 1, "applyAll": 1}
	if !reflect.DeepEqual(kinds, want) {
		t.Fatalf("the case functions are not as pinned: %v, want %v", kinds, want)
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
	irFile := filepath.Join(t.TempDir(), "stagelist.jsonl")
	if err := os.WriteFile(irFile, stream, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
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
			seen[f.Sink.Func[strings.LastIndex(f.Sink.Func, "#")+1:]] = true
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
