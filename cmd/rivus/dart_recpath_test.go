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

// A record or an object that goes through a function that returns its parameter keeps the field that holds the source: a function
// that ends in N has the finding, one that ends in C has none (testdata/dart/cases/recpath). The C functions in knownFalse have a
// finding today (a false positive: the path of the field is lost where the summary of the function is applied); when that is fixed
// the case fails, and the entry is to be removed.
func TestDartRecordPathThroughCall(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	knownFalse := map[string]bool{"recOtherC": true, "mutOtherC": true}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "cases", "recpath"))
	if err != nil {
		t.Fatal(err)
	}
	extractor, err := filepath.Abs(filepath.Join("..", "..", "extractor", "dart"))
	if err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(filepath.Join(dir, "lib", "recpath.dart"))
	if err != nil {
		t.Fatal(err)
	}
	words := strings.Fields(dart)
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
	irFile := filepath.Join(t.TempDir(), "recpath.jsonl")
	if err := os.WriteFile(irFile, stream, 0o644); err != nil {
		t.Fatal(err)
	}
	cases := regexp.MustCompile(`(?m)^void (\w+[NC])\(`).FindAllStringSubmatch(string(src), -1)
	if len(cases) < 6 {
		t.Fatalf("only %d cases read from the fixture", len(cases))
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		c := exec.Command(binary, append([]string{"analyze", "-ir", irFile, "-rules", filepath.Join(dir, "rules.yaml")}, flags...)...)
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
		for _, m := range cases {
			name := m[1]
			switch {
			case name[len(name)-1] == 'N' && !seen[name]:
				t.Errorf("%v: %s: no finding: the case has a flow", flags, name)
			case name[len(name)-1] == 'C' && knownFalse[name] && !seen[name]:
				t.Errorf("%v: %s: fixed: remove it from knownFalse", flags, name)
			case name[len(name)-1] == 'C' && !knownFalse[name] && seen[name]:
				t.Errorf("%v: %s: a finding on a flow that is not there", flags, name)
			}
		}
	}
}
