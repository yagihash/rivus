package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// The walks to the owner of a view have no limit of length, so they must end by themselves when the copies go round.
func TestViewWalksEndOnACycle(t *testing.T) {
	t.Parallel()
	for _, n := range []int{1, 2, 3, 7, 33} {
		for _, tail := range []int{0, 1, 5} {
			vals := make([]*sg.Value, tail+n)
			for i := range vals {
				vals[i] = &sg.Value{}
			}
			for i, v := range vals {
				next := tail
				if i+1 < len(vals) {
					next = i + 1
				}
				v.Instr = &sg.Instr{Op: ir.OpCopy, Args: []*sg.Value{vals[next]}, Dsts: []*sg.Value{v}}
			}
			if _, ok := elemViewOwner(vals[0]); ok {
				t.Errorf("tail %d, cycle %d: elemViewOwner gave an owner", tail, n)
			}
			if mapViewOwner(vals[0], symDartMapValues) != nil || (&state{}).mapEntryOwner(vals[0]) != nil {
				t.Errorf("tail %d, cycle %d: an owner of a map was given", tail, n)
			}
		}
	}
}
