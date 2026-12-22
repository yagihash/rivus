package taint

import (
	"runtime"
	"slices"
	"strconv"
	"testing"

	"github.com/yagihash/rivus/internal/sg"
)

// mirrorFixture has n seeds, each a pointer cell that was stored from one variable, so that mirror adds one
// destination for each.
func mirrorFixture(n int) (*state, []Loc) {
	s := &state{fn: &sg.Func{ID: "pkg.F"}, eng: &Engine{prog: &sg.Program{}}, ptrAlias: map[Loc]map[Loc]struct{}{}}
	seeds := make([]Loc, n)
	for i := range seeds {
		cell := Loc{Path: "/c" + strconv.Itoa(i)}
		s.ptrAlias[cell] = map[Loc]struct{}{{Path: "/v" + strconv.Itoa(i)}: {}}
		seeds[i] = Loc{Path: cell.Path + "/*"}
	}
	return s, seeds
}

// The memory to make the destinations grows with their number, not with its square.
func TestMirroredDstsAllocation(t *testing.T) {
	allocated := func(n int) uint64 {
		s, seeds := mirrorFixture(n)
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		ds := s.mirroredDsts(nil, seeds, nil)
		runtime.ReadMemStats(&after)
		if len(ds.dsts) != n {
			t.Fatalf("%d seeds gave %d destinations", n, len(ds.dsts))
		}
		return after.TotalAlloc - before.TotalAlloc
	}
	small, large := allocated(1000), allocated(4000)
	// four times as many destinations: about 4 times the bytes when linear, about 16 times when quadratic
	if large > 8*small {
		t.Errorf("1000 destinations allocate %d bytes, 4000 allocate %d bytes", small, large)
	}
}

// The destinations before the mirrored ones are the caller's: two sets made from one slice, even one with room
// to grow, do not write into it or into each other.
func TestMirroredDstsKeepsBase(t *testing.T) {
	s, seeds := mirrorFixture(2)
	base := make([]Loc, 1, 8)
	base[0] = Loc{Path: "/base"}
	first := s.mirroredDsts(base, seeds[:1], nil)
	second := s.mirroredDsts(base, seeds[1:], nil)
	if got, want := first.dsts, []Loc{base[0], {Path: "/v0"}}; !slices.Equal(got, want) {
		t.Errorf("first: %v, want %v", got, want)
	}
	if got, want := second.dsts, []Loc{base[0], {Path: "/v1"}}; !slices.Equal(got, want) {
		t.Errorf("second: %v, want %v", got, want)
	}
	if rest := base[1:cap(base)]; !slices.Equal(rest, make([]Loc, len(rest))) {
		t.Errorf("the room of base was written to: %v", rest)
	}
}
