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

// An object that a loop adds to a list or to a StreamController keeps its fields when another function reads it from there: the
// path of the field below the element has to be the same in the summary of the function that fills the container and in the one that
// walks it (testdata/dart/cases/objstream: a function whose name ends in F has a flow, one that ends in C has none). The field that
// the sink reads (topic, other) is the one that the source was put in, or the other one.
func TestDartObjectsThroughAContainerKeepTheirFields(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	dir, err := filepath.Abs(filepath.Join("..", "..", "testdata", "dart", "cases", "objstream"))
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
	irFile := filepath.Join(t.TempDir(), "objstream.jsonl")
	if err := os.WriteFile(irFile, stream, 0o644); err != nil {
		t.Fatal(err)
	}
	// a deeper limit keeps the joined path of the stream's element whole, where the default cuts it: the read finds the element's
	// fields at either
	for _, flags := range [][]string{nil, {"-numeric-taint"}, {"-k", "4"}, {"-k", "5"}, {"-k", "6", "-numeric-taint"}, {"-k", "8"}} {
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
		for _, n := range []string{"listStreamTopicF", "listStreamOtherF", "listListTopicF", "localStreamTopicF", "nestedListTopicF", "nestedStreamTopicF", "constantKeyTopicF"} {
			if !seen[n] {
				t.Errorf("%v: %s: no finding: the case has a flow", flags, n)
			}
		}
		// the elements are containers (a list of lists): from depth 5 the read's path is not cut, so the held path of elemHeld
		// adds no path that the other field matches. Below it the limit itself joins the two fields: for a list that holds even
		// without elemHeld; for a stream it shows up together with the F case, which another path makes visible
		controls := []string{"listStreamTopicC", "listStreamOtherC", "listListTopicC", "constantKeyTopicC"}
		if len(flags) >= 2 && flags[0] == "-k" {
			if k, err := strconv.Atoi(flags[1]); err != nil {
				t.Fatalf("%v: the depth is not a number: %v", flags, err)
			} else if k >= 5 {
				controls = append(controls, "nestedListTopicC", "nestedStreamTopicC")
			}
		}
		for _, n := range controls {
			if seen[n] {
				t.Errorf("%v: %s: a finding where nothing flows", flags, n)
			}
		}
	}
}
