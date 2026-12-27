package main

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// testdata/go-unwrap: a tainted error goes through errors.Unwrap, and what u.Error() returns goes to a sink (unwrap.go:18). The library body is not
// read, so the call u.Error() has no callee: the call graph says so at its place ("unresolved": "no_candidates", checked in
// TestGraphCallsInterfaceValueFromLibrary and here), the flow is reported by the model of (error).Error, and the analysis says
// at the place (18:13) that no implementation is known: a dynamic_dispatch of the rivus' (internal/taint/calls.go).
func TestUnwrapCasePutsAnUncertaintyAtACallWithNoCallee(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(testutil.Testdata(), "..", "go-unwrap")
	args := []string{"-no-builtin-sources-sinks", "-no-project-rules", "-numeric-taint", "-rules", "rules.yaml", "-rules", "rules.rules.yaml"}
	var res struct {
		Findings      []json.RawMessage `json:"findings"`
		Uncertainties []struct {
			Kind           string `json:"kind"`
			AttributableTo string `json:"attributable_to"`
			Position       struct {
				Line, Column int
			} `json:"position"`
		} `json:"uncertainties"`
	}
	db := filepath.Join(t.TempDir(), "g.db")
	out := runIn(t, binary, dir, nil, append([]string{"analyze", "-db", db}, append(args, ".")...)...)
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatal(err)
	}
	if len(res.Findings) != 1 {
		t.Errorf("%d findings, want 1 (the flow through errors.Unwrap and Error())", len(res.Findings))
	}
	got := false
	for _, u := range res.Uncertainties {
		if u.Position.Line == 18 && u.Position.Column == 13 && u.Kind == "dynamic_dispatch" && u.AttributableTo == "rivus" {
			got = true
		}
	}
	if !got {
		t.Error("no dynamic_dispatch (attributable_to rivus) at unwrap.go:18:13, the call that has no callee")
	}
	unresolved := false
	for _, l := range parseCalls(t, runIn(t, binary, dir, nil, "graph", "calls", "-db", db)) {
		if l.Site == "unwrap.go:18:13" && l.Callee == nil && l.Unresolved == "no_candidates" {
			unresolved = true
		}
	}
	if !unresolved {
		t.Error("the call graph does not say that u.Error() (unwrap.go:18:13) has no callee")
	}
}
