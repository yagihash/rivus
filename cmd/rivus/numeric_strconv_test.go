package main

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// testdata/go-numeric-strconv: a number written as a text and read back (the port of the cfgreader of rivus-bench). strconv.Itoa and Atoi
// say that nothing flows from a number or to one, which is what they do without -numeric-taint (a number carries nothing then);
// with it the digits and the parsed number carry the taint (numeric_flows of the models), and the parse says that it is a guess: a text
// that is not a number gives 0.
func TestNumericTaintFollowsStrconv(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(testutil.Testdata(), "..", "go-numeric-strconv")
	run := func(extra ...string) map[int][]string {
		args := append([]string{"analyze", "-no-builtin-sources-sinks", "-no-project-rules", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-detail", "summary"}, extra...)
		var res struct {
			Findings []struct {
				Sink struct {
					Position struct{ Line int } `json:"position"`
				} `json:"sink"`
				Uncertainties []struct {
					Kind string `json:"kind"`
				} `json:"uncertainties"`
			} `json:"findings"`
		}
		if err := json.Unmarshal(runIn(t, binary, dir, nil, append(args, ".")...), &res); err != nil {
			t.Fatal(err)
		}
		got := map[int][]string{}
		for _, f := range res.Findings {
			ks := []string{}
			for _, u := range f.Uncertainties {
				ks = append(ks, u.Kind)
			}
			got[f.Sink.Position.Line] = ks
		}
		return got
	}
	if got := run(); len(got) != 0 {
		t.Errorf("without -numeric-taint: findings at %v, want none (a number carries no taint)", got)
	}
	got := run("-numeric-taint")
	if ks, ok := got[14]; !ok || len(ks) != 0 {
		t.Errorf("strconv.Itoa of a number from a source: findings %v, want one at line 14 with no uncertainty", got)
	}
	for _, line := range []int{20, 27} {
		ks, ok := got[line]
		if !ok {
			t.Errorf("no finding at line %d: %v", line, got)
			continue
		}
		approx := false
		for _, k := range ks {
			approx = approx || k == "model_approximation"
		}
		if !approx {
			t.Errorf("line %d: no model_approximation (a parse carries the text only when it is a number): %v", line, ks)
		}
	}
}
