package taint

import (
	"fmt"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A copy looks up the place of a destination once for the elements of one cell. The cells that it makes and fills on the
// way are seen by the elements after them: a destination that holds too many parts of a parameter widens.
func TestCopyWidensTheCellThatItFills(t *testing.T) {
	str := &sg.Value{Class: ir.ClassString}
	src := Loc{Root: Root{str, -1}}
	dst := Loc{Root: Root{str, 0}}
	s := &state{eng: &Engine{opts: DefaultOptions()}, fn: &sg.Func{ID: "p.f"}, cells: map[Root]map[string]Set{}}
	// two cells below the source, and below the destination cells that the copy fills past the limit
	const room, more = 5, 20
	for _, cell := range []string{"/a", "/b"} {
		for i := range more {
			s.add(Loc{src.Root, cell}, ParamElem(1, fmt.Sprintf("/from%d", i)), &why{})
		}
		for i := range maxCellElems - room {
			s.add(Loc{dst.Root, cell}, ParamElem(1, fmt.Sprintf("/had%d", i)), &why{})
		}
	}
	if s.widened {
		t.Fatal("a cell widened before the copy")
	}

	s.copyLoc(src, dst, func(f found) *why { return &why{from: &ref{f.Cell, f.Orig}} })

	for _, cell := range []string{"/a", "/b"} {
		got := s.cells[dst.Root][cell]
		// the parts up to one past the limit, and the whole that stands for the others
		if want := maxCellElems + 2; len(got) != want {
			t.Errorf("%s holds %d elements, want %d", cell, len(got), want)
		}
		if _, ok := got[ParamElem(1, "")]; !ok {
			t.Errorf("%s does not hold the whole of the parameter", cell)
		}
	}
	if !s.widened {
		t.Error("the copy did not say that it widened a cell")
	}
	adds := s.adds
	s.copyLoc(src, dst, func(f found) *why { return &why{from: &ref{f.Cell, f.Orig}} })
	if s.adds != adds {
		t.Errorf("the same copy again added %d elements", s.adds-adds)
	}
}
