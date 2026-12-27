package main

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// testdata/go-std-args: what the model of a standard-library function carries is the arguments that go into its result, not every argument:
// a format of %T only prints the type (no flow), and the separator of strings.Join is in the result only with two elements or more (a flow
// that says it is a guess), while the elements are sure.
func TestStdArgsCarryOnlyWhatGoesIntoTheResult(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(testutil.Testdata(), "..", "go-std-args")
	out := runIn(t, binary, dir, nil, "analyze", "-no-builtin-sources-sinks", "-no-project-rules", "-rules", "rules.yaml", "-rules", "rules.rules.yaml", "-detail", "summary", ".")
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
	if err := json.Unmarshal(out, &res); err != nil {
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
	if _, ok := got[17]; ok {
		t.Errorf("Sprintf(%%T, s): a finding at line 17, want none (the type is all that is printed): %v", got)
	}
	for _, line := range []int{24, 31, 38, 49} {
		if ks, ok := got[line]; !ok || len(ks) != 0 {
			t.Errorf("line %d: want a finding with no uncertainty, got %v (%v)", line, ok, ks)
		}
	}
	ks, ok := got[44]
	if !ok {
		t.Fatalf("strings.Join separator: no finding at line 44: %v", got)
	}
	approx := false
	for _, k := range ks {
		approx = approx || k == "model_approximation"
	}
	if !approx {
		t.Errorf("strings.Join separator: no model_approximation: %v", ks)
	}
}
