package taint

import (
	"strconv"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// Keeping the unfilled reads of a function must cost in proportion to their number: one function can have tens of thousands
// of them, and a duplicate search over the list, which no work counter of the stats shows, costs the square of it. The cost is
// counted as the entries of the list that are read (unfilledList.looked), so that the load of the machine does not move it.
func TestKeepingUnfilledReadsGrowsInProportion(t *testing.T) {
	// read keeps n reads of a cell of one made object, each of them twice, then reads the list once, as unfilledReads does
	read := func(n int) (looked int) {
		obj := &sg.Value{Kind: sg.KResult, Instr: &sg.Instr{Op: ir.OpAlloc}}
		s := &state{locSet: map[*sg.Value]map[Loc]bool{obj: {Loc{own(obj), ""}: true}}}
		for range 2 {
			for i := range n {
				s.pendUnfilled(&SinkReach{Elem: ParamElem(0, ".f"), Site: strconv.Itoa(i)}, []*sg.Value{obj})
			}
		}
		kept := 0
		for range s.unfilled.all() {
			kept++
		}
		if kept != n {
			t.Fatalf("%d reads kept, want each of the %d once", kept, n)
		}
		return s.unfilled.looked
	}
	const n = 1000
	once, twice := read(n), read(2*n)
	if twice > 2*once {
		t.Errorf("entries of the list read: %d for %d reads, %d for %d: more than in proportion", once, n, twice, 2*n)
	}
}
