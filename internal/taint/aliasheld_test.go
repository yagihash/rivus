package taint

import (
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/sg"
)

// Cells whose roots agree in position, name and index and differ only in kind, parameter or function come out in one order
// whatever order they went in.
func TestCmpLocIsTotalOverRootsThatDifferOnlyInKindParamOrFunc(t *testing.T) {
	fa, fb := &sg.Func{ID: "a"}, &sg.Func{ID: "b"}
	vals := []*sg.Value{
		{Kind: sg.KParam, Param: 1, Func: fa},
		{Kind: sg.KParam, Param: 0, Func: fb},
		{Kind: sg.KParam, Param: 0, Func: fa},
		{Kind: sg.KFreeVar, Param: 0, Func: fa},
	}
	var locs []Loc
	for _, v := range vals {
		locs = append(locs, Loc{Root: own(v), Path: "/x"})
	}
	want := slices.Clone(locs)
	slices.SortFunc(want, cmpLoc)
	for i := 0; i < len(locs); i++ {
		for j := range locs {
			got := slices.Clone(locs)
			got[0], got[j] = got[j], got[0]
			got = append(got[i:], got[:i]...)
			slices.SortFunc(got, cmpLoc)
			if !slices.Equal(got, want) {
				t.Fatalf("order depends on the input order: %v vs %v", got, want)
			}
		}
	}
	for i := 1; i < len(want); i++ {
		if cmpLoc(want[i-1], want[i]) == 0 {
			t.Errorf("distinct values compare equal: %v %v", want[i-1], want[i])
		}
	}
}
