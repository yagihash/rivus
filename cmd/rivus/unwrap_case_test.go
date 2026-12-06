package main

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// testdata/go-unwrap: a tainted error goes through errors.Unwrap, and what u.Error() returns goes to a sink (unwrap.go:18). The library body is not
// read, so the call u.Error() has no callee: the call graph says so at its place ("unresolved": "no_candidates", checked in
// TestGraphCallsInterfaceValueFromLibrary and here), and the flow is reported by the default rule for a call without a model.
//
// This test RECORDS what the analysis does today: it puts NO uncertainty at the place of u.Error() (the unmodeled_library_call ones are for
// errors.Unwrap, 17:20, and the sink's own call). A call with no callee should have one; that is for the analysis (G10), and when it does,
// this test is to say that it does (the check on uncertaintyAtCall below turns).
func TestUnwrapCaseRecordsWhatTheAnalysisSaysOfACallWithNoCallee(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(testutil.Testdata(), "..", "go-unwrap")
	args := []string{"-no-builtin-sources-sinks", "-no-project-rules", "-numeric-taint", "-rules", "rules.yaml"}
	var res struct {
		Findings      []json.RawMessage `json:"findings"`
		Uncertainties []struct {
			Kind     string `json:"kind"`
			Position struct {
				Line, Column int
			} `json:"position"`
		} `json:"uncertainties"`
	}
	db := filepath.Join(t.TempDir(), "g.db")
	out := runIn(t, binary, dir, nil, append([]string{"analyze", "-graph", db}, append(args, ".")...)...)
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 1 {
		t.Errorf("%d findings, want 1 (the flow through errors.Unwrap and Error())", len(res.Findings))
	}
	const uncertaintyAtCall = false // what the analysis does today; true when it puts one at 18:13
	got := false
	for _, u := range res.Uncertainties {
		if u.Position.Line == 18 && u.Position.Column == 13 {
			got = true
		}
	}
	if got != uncertaintyAtCall {
		t.Errorf("an uncertainty at unwrap.go:18:13 is %v, recorded %v (if the analysis now says it, set uncertaintyAtCall to true and say it in the PR)", got, uncertaintyAtCall)
	}
	unresolved := false
	for _, l := range parseCalls(t, runIn(t, binary, dir, nil, "graph", "calls", "-graph", db)) {
		if l.Site == "unwrap.go:18:13" && l.Callee == nil && l.Unresolved == "no_candidates" {
			unresolved = true
		}
	}
	if !unresolved {
		t.Error("the call graph does not say that u.Error() (unwrap.go:18:13) has no callee")
	}
}
