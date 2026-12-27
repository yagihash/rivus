package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/testutil"
)

// TestClosureWriteToField: what a closure writes to a field of an object is found when the closure is passed to the
// function that calls it (testdata/go/cases/closurewrite).
func TestClosureWriteToField(t *testing.T) {
	t.Parallel()
	src, err := os.ReadFile(filepath.Join(testutil.Testdata(), "cases/closurewrite/closurewrite.go"))
	if err != nil {
		t.Fatal(err)
	}
	sinkLine := map[string]int{}
	re := regexp.MustCompile(`@sink\(([a-z-]+)\)`)
	for i, l := range strings.Split(string(src), "\n") {
		if m := re.FindStringSubmatch(l); m != nil {
			sinkLine[m[1]] = i + 1
		}
	}
	var rep report.Report
	if err := json.Unmarshal(rivus(t, "analyze", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./cases/closurewrite"), &rep); err != nil {
		t.Fatal(err)
	}
	got := map[int]bool{}
	for _, f := range rep.Findings {
		got[f.Sink.Position.Line] = true
	}
	for name, want := range map[string]bool{
		"param":        true,
		"other-object": false, "other-field": false, "not-called": false,
	} {
		line, ok := sinkLine[name]
		if !ok {
			t.Fatalf("no @sink(%s) in the case", name)
		}
		if got[line] != want {
			t.Errorf("%s: finding at line %d = %v, want %v", name, line, got[line], want)
		}
	}
}
