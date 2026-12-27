package taint

import (
	"maps"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// The functions of slices call their function with the elements: a field of an element arrives in that field.
func TestSliceCallbacksGetTheElements(t *testing.T) {
	checkCase(t, "callbackelem")
}

func TestSliceCallbacksGetTheNumberFieldsOfTheElements(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/callbackelemnum/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	exp := readExpectations(t, "cases/callbackelemnum")
	for _, numeric := range []bool{false, true} {
		opts := DefaultOptions()
		opts.NumericTaint = numeric
		res := prog.engine(prog.sites(rules), rules, opts).Run()
		got := map[string]bool{}
		for _, f := range res.Findings {
			got[pairKey(line{f.Source.Position.File, f.Source.Position.Line}, line{f.Sink.Position.File, f.Sink.Position.Line})] = true
		}
		want := map[string]bool{}
		if numeric {
			want = exp.pairs()
		}
		if !maps.Equal(got, want) {
			t.Errorf("numeric=%v: findings %v, want %v", numeric, got, want)
		}
	}
}
