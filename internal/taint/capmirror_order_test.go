package taint

import (
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/sg"
)

// capMirror hands the cells to add in the order of cmpLoc, so that a caller that stops early (mirror at 64 cells) stops at the
// same cell in every run, whatever order the map of aliases iterates in.
func TestCapMirrorVisitsInCellOrder(t *testing.T) {
	var targets []Loc
	for i := 0; i < 200; i++ {
		targets = append(targets, Loc{Root: own(&sg.Value{Kind: sg.KParam, Param: i}), Path: "/x"})
	}
	var want []Loc
	for run := 0; run < 20; run++ {
		s := &state{}
		for _, l := range targets {
			s.addCapAlias("cap:v", l)
		}
		var got []Loc
		s.capMirror(Loc{Path: "/cap:v/f"}, func(l Loc) { got = append(got, Loc{l.Root, l.Path}) })
		if len(got) != len(targets) {
			t.Fatalf("got %d cells, want %d", len(got), len(targets))
		}
		for _, l := range got {
			if l.Path != "/x/f" {
				t.Fatalf("path %q, want /x/f", l.Path)
			}
		}
		if !slices.IsSortedFunc(got, cmpLoc) {
			t.Fatalf("run %d: cells not in cmpLoc order", run)
		}
		if want != nil && !slices.Equal(got, want) {
			t.Fatalf("run %d: order differs from the first run", run)
		}
		want = got
	}
}
