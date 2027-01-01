package taint

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A place that was worked out before its cell had anything answers as targetOf does once the cell has filled: the cell
// is looked up again, and its count of symbolic elements is the one that grows.
func TestAPlaceSeesWhatItsCellGetsLater(t *testing.T) {
	str := &sg.Value{Class: ir.ClassString}
	s := &state{eng: &Engine{opts: DefaultOptions()}, cells: map[Root]map[string]Set{}}
	l := Loc{Root{str, -1}, strings.Repeat("/f", DefaultOptions().K)}
	places := s.placeAll([]Loc{l})
	e := ParamElem(1, "/a")
	if s.addsNothing(places, e, ref{}, false, true, 0) {
		t.Fatal("there is no cell yet, and addsNothing says the element is there")
	}
	s.add(l, e, &why{})
	if !s.addsNothing(places, e, ref{}, false, true, 0) {
		t.Error("the element was added, and the place does not see it")
	}
	for i := 0; i <= maxCellElems; i++ {
		s.add(l, ParamElem(i+2, "/p"), &why{})
	}
	if got := s.targetAt(&places[0], e, false); !got.widened {
		t.Error("the cell passed maxCellElems, and the place does not widen")
	}
}
