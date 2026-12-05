package taint

import (
	"sort"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// The length of a text or a slice made of the input is the input's, as a number: len and cap carry it with -numeric-taint (fmt-string,
// fmt-gostring, fmt-format and fmt-error of rivus-bench measure a text that fmt made from a value, and its length). Without the flag a number
// is not followed, and nothing changes.
func TestLenAndCapCarryWithNumericTaint(t *testing.T) {
	run := func(numeric bool) []string {
		prog := loadIR(t, testutil.Testdata(), "./cases/fmtlen/...")
		rules := testutil.Rules(t)
		rules.Expand(prog.gossa, 0)
		st := prog.sites(rules)
		opts := DefaultOptions()
		opts.NumericTaint = numeric
		var got []string
		for _, f := range prog.engine(st, rules, opts).Run().Findings {
			got = append(got, f.Source.Func)
		}
		sort.Strings(got)
		return got
	}
	want := []string{"example.com/cases/cases/fmtlen.ViaCap", "example.com/cases/cases/fmtlen.ViaSprint"}
	got := run(true)
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("-numeric-taint: findings from %v, want %v (and none from Control)", got, want)
	}
	if got := run(false); len(got) != 0 {
		t.Errorf("without -numeric-taint: findings from %v, want none", got)
	}
}
