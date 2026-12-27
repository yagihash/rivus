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

// A StreamController that an object keeps in a field and listens to (testdata/dart/cases/fieldlisten): what is added to it reaches
// the callback of listen, whether the callback is a method or a lambda, whether it is set in the constructor (the object that
// the constructor makes is filled in later by its caller) or in a method, and whether the add is in the same method or in
// another. A function whose name ends in F has a flow; one that ends in C has none.
func TestDartFieldControllerReachesItsListener(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "cases", "fieldlisten"))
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
	irFile := filepath.Join(t.TempDir(), "fieldlisten.jsonl")
	if err := os.WriteFile(irFile, stream, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, flags := range [][]string{nil, {"-numeric-taint"}} {
		args := append([]string{"analyze", "-ir", irFile, "-rules", filepath.Join(dir, "rules.yaml"), "-rules", filepath.Join(dir, "rules.rules.yaml")}, flags...)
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
		for _, n := range []string{"ctorMethodRefF", "ctorLamF", "lambdaF", "methRefF", "sameMethodF", "addFirstF", "twoF", "localF", "copiedF", "vVCopyF", "vVLinesF", "vVSubF", "vVInterpF", "completerF", "completerSplitF", "sinkAddF"} {
			if !seen[n] {
				t.Errorf("%v: %s: no finding: the case has a flow", flags, n)
			}
		}
		for _, n := range []string{"ctorMethodRefC", "ctorLamC", "methRefC", "completerC", "completerSplitC", "futureFirstKnownMissC"} {
			if seen[n] {
				t.Errorf("%v: %s: a finding where nothing flows", flags, n)
			}
		}
	}
}
