package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

func guardBlock(mid ir.Op) (store, read *sg.Instr) {
	b := &sg.Block{}
	store = &sg.Instr{Op: ir.OpFieldStore, Block: b, Index: 0}
	read = &sg.Instr{Op: ir.OpLoad, Block: b, Index: 2}
	b.Instrs = []*sg.Instr{store, {Op: mid, Block: b, Index: 1}, read}
	return store, read
}

// An instruction that rivus does not model may write the place, so it is a write between the store and the read, as it is where a
// dependency is checked (mayWrite).
func TestQuietBetweenCountsUnsupportedAsWrite(t *testing.T) {
	for op, want := range map[ir.Op]bool{ir.OpUnsupported: false, ir.OpCall: false, ir.OpStore: false, ir.OpCopy: true} {
		k, r := guardBlock(op)
		if got := quietBetween(k, r); got != want {
			t.Errorf("op %v between: quietBetween = %v, want %v", op, got, want)
		}
	}
}

// Where the fixed point of the locations was cut (time, maxLocPositions), one location of a value may be one of several: the
// caller's element is not dropped, and no store is a strong write.
func TestStrongUpdateNeedsCompleteLocs(t *testing.T) {
	k, r := guardBlock(ir.OpCopy)
	root := Root{}
	src := []Loc{{root, "/Last"}}
	for _, complete := range []bool{true, false} {
		s := &state{pstrongDone: true, pstrong: []paramStrong{{k, root, "/Last"}}, locsFinal: true, locsComplete: complete}
		undo := s.dropIncoming(r, src, nil)
		if got := len(s.dropSeed) > 0; got != complete {
			t.Errorf("locsComplete=%v: dropped = %v", complete, got)
		}
		undo()
	}
	s := &state{locsFinal: true}
	s.initStrong()
	if s.order != nil {
		t.Error("initStrong must do nothing where the locations are not complete")
	}
}
