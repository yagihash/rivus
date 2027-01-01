package taint

import (
	"fmt"
	"testing"
	"time"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A write at the end of a loop that goes down a map of any is found, and the analysis of the function comes to an end
// (testdata/go/cases/descendstore).
func TestWriteAtTheEndOfADescent(t *testing.T) {
	checkCase(t, "descendstore")
}

// Stores of a struct into n of its own fields (`v.f0 = v`, `v.f1 = v`) copy the slots of the struct into themselves.
// A copied slot is cut one step below the depth limit k, so the slots are the ways of up to k fields that end at the slot
// that was there (g), and the ways of k+1 fields that a longer one is cut to: n^0 + ... + n^(k+1). They grow with k and n,
// not with the turns of the copy.
func TestSelfCopiesComeToAnEnd(t *testing.T) {
	for _, tc := range []struct{ k, n, want int }{
		{1, 1, 3},
		{3, 1, 5},
		{6, 1, 8},
		{3, 2, 31},
		{3, 4, 341},
	} {
		opts := DefaultOptions()
		opts.K = tc.k
		s := &state{eng: &Engine{opts: opts}, isGo: true}
		v := &sg.Value{Kind: sg.KParam, Name: "v"}
		target := &sg.Value{Kind: sg.KParam, Name: "target"}
		s.addAlias(Loc{own(v), "/g"}, Loc{own(target), ""})
		for i := range tc.n {
			field := fmt.Sprintf("f%d", i)
			s.valStores = append(s.valStores, &sg.Instr{Op: sg.Op(ir.OpFieldStore), Args: []*sg.Value{v, v}, IR: &sg.InstrInfo{Field: field}})
		}
		if _, inTime := s.buildPtrAlias(time.Now().Add(10 * time.Second)); !inTime {
			t.Errorf("k=%d n=%d: did not come to an end (%d slots)", tc.k, tc.n, len(s.ptrAlias))
			continue
		}
		if len(s.ptrAlias) != tc.want {
			t.Errorf("k=%d n=%d: %d slots, want %d", tc.k, tc.n, len(s.ptrAlias), tc.want)
		}
	}
}
