package main

import (
	"encoding/json"
	"sort"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

// TestGoRecordPathThroughCall: a struct that goes through a function that returns its parameter keeps the flow of the
// field that holds the source (a function ending in F), and has none for another field (C): testdata/go/cases/recpath.
// The application of a summary puts what it found below the part of the argument that it read at the same part of the
// result (summary_apply.go), so a read of another field of the result gets nothing.
func TestGoRecordPathThroughCall(t *testing.T) {
	t.Parallel()
	var rep report.Report
	if err := json.Unmarshal(rivus(t, "analyze", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "./cases/recpath"), &rep); err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, f := range rep.Findings {
		got[f.Sink.Func[strings.LastIndex(f.Sink.Func, ".")+1:]] = true
	}
	want := []string{"IdNameF", "IdPtrNameF"}
	for _, n := range want {
		if !got[n] {
			t.Errorf("%s: no finding: the case has a flow", n)
		}
	}
	var extra []string
	for n := range got {
		if !strings.HasSuffix(n, "F") {
			extra = append(extra, n)
		}
	}
	sort.Strings(extra)
	if len(extra) > 0 {
		t.Errorf("findings on flows that are not there: %v", extra)
	}
}
