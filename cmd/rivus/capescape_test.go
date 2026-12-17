package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"testing"

	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/testutil"
)

// TestCapturedWriteThroughEscapedClosure: a closure writes a variable it
// captured, and the flow to a sink on that variable stays when the closure
// leaves its function (testdata/go/cases/capescape). The summary keeps only the
// aliases of the closures it touches; a choice that is too narrow would drop
// these flows without a word.
//
// A row with wrong set says what is still wrong; when it is fixed the row
// fails, and the row (and the wrong note) is to be corrected.
func TestCapturedWriteThroughEscapedClosure(t *testing.T) {
	t.Parallel()
	src, err := os.ReadFile(filepath.Join(testutil.Testdata(), "cases/capescape/capescape.go"))
	if err != nil {
		t.Fatal(err)
	}
	// the sink line of each case is the line with its @sink(name) mark
	sinkLine := map[string]int{}
	re := regexp.MustCompile(`@sink\(([a-z-]+)\)`)
	for i, l := range regexp.MustCompile(`\n`).Split(string(src), -1) {
		if m := re.FindStringSubmatch(l); m != nil {
			sinkLine[m[1]] = i + 1
		}
	}
	var rep report.Report
	if err := json.Unmarshal(rivus(t, "analyze", "-rules", "rules.yaml", "./cases/capescape"), &rep); err != nil {
		t.Fatal(err)
	}
	got := map[int]bool{}
	for _, f := range rep.Findings {
		got[f.Sink.Position.Line] = true
	}
	rows := []struct {
		name string
		// reached is whether the flow is reported today
		reached bool
		// wrong says what is wrong today; empty when reached is what is right
		wrong string
	}{
		// the closure is in the field of an argument and another function calls it
		{name: "field", reached: true},
		// the closure is in a package variable and another function calls it. Not
		// reported, before the summary of closures was narrowed too: a miss that
		// was there already, to be fixed in 00827-dynamic-goose
		{name: "global", reached: false, wrong: "flow through a closure in a package variable called by another function is not reported"},
		// the closure is in a package variable and called in the same function
		{name: "global-same", reached: true},
		// control: the closure stays in its function and writes a clean value
		{name: "local", reached: false},
	}
	var lines []int
	for _, r := range rows {
		line, ok := sinkLine[r.name]
		if !ok {
			t.Fatalf("no @sink(%s) in the case", r.name)
		}
		if got[line] != r.reached {
			t.Errorf("%s: finding at line %d = %v, today %v: %s", r.name, line, got[line], r.reached, r.wrong)
		}
		lines = append(lines, line)
	}
	sort.Ints(lines)
	for l := range got {
		if i := sort.SearchInts(lines, l); i == len(lines) || lines[i] != l {
			t.Errorf("finding at line %d, which is no sink of a row", l)
		}
	}
}
