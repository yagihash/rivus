package main

import (
	"strings"
	"testing"
)

func uncertainNow(ufp, um int) progMeasured {
	c := newProgFlowCounts()
	c.Rows = 1
	c.Classes[UncertainFalsePositive.String()] = ufp
	c.Classes[UncertainMiss.String()] = um
	return progMeasured{File: ProgramsRatchetFile{"go": {"p": {Flow: programFlowBaseline(c)}}}, Rows: map[string]int{"go": 1}}
}

// An increase of uncertain_false_positive or uncertain_miss fails, a decrease fails until the baseline is rewritten, and the same passes.
func TestProgramsRatchetUncertain(t *testing.T) {
	base := uncertainNow(3, 2).File
	for _, tc := range []struct {
		name    string
		ufp, um int
		want    string
	}{
		{"same", 3, 2, ""},
		{"ufp up", 4, 2, "uncertain_false_positive 3 -> 4 (worse)"},
		{"miss up", 3, 3, "uncertain_miss 2 -> 3 (worse)"},
		{"ufp down", 2, 2, "uncertain_false_positive 3 -> 2 (better)"},
		{"miss down", 3, 1, "uncertain_miss 2 -> 1 (better)"},
	} {
		bad := strings.Join(CheckProgramsRatchet(base, uncertainNow(tc.ufp, tc.um), []string{"go"}), "\n")
		if tc.want == "" && bad != "" || !strings.Contains(bad, tc.want) {
			t.Errorf("%s: got %q, want %q", tc.name, bad, tc.want)
		}
	}
}

// The combos and the axes do not carry the two counts, so their baselines are not changed by them.
func TestFlowBaselineWithoutUncertain(t *testing.T) {
	c := newProgFlowCounts()
	c.Classes[UncertainMiss.String()] = 5
	if b := flowBaseline(c); b.UncertainMiss != nil || len(b.counts()) != len(ProgFlowBaseline{}.counts()) {
		t.Errorf("flowBaseline guards the uncertain counts: %+v", b)
	}
}
