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
// The C functions in knownFalse have a finding today (a false positive: the application of a summary does not keep the
// path of the field in the result); when that is fixed the row fails, and the entry is to be removed.
func TestGoRecordPathThroughCall(t *testing.T) {
	t.Parallel()
	knownFalse := map[string]bool{"IdOtherC": true, "IdPtrOtherC": true}
	var rep report.Report
	if err := json.Unmarshal(rivus(t, "analyze", "-rules", "rules.yaml", "./cases/recpath"), &rep); err != nil {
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
	for n := range knownFalse {
		if !got[n] {
			t.Errorf("%s: fixed: remove it from knownFalse", n)
		}
	}
	var extra []string
	for n := range got {
		if !knownFalse[n] && !strings.HasSuffix(n, "F") {
			extra = append(extra, n)
		}
	}
	sort.Strings(extra)
	if len(extra) > 0 {
		t.Errorf("findings on flows that are not there: %v", extra)
	}
}
