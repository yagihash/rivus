package taint

import (
	"slices"
	"testing"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// A write to a package variable does not copy what others wrote to it, and a read after it sees all of it.
func TestGlobalCellIsCopiedOnRead(t *testing.T) {
	g := &sg.Value{Name: "g", Kind: sg.KGlobal}
	root := own(g)
	e := New(&sg.Program{}, nil, nil, &model.Rules{}, Options{})
	mine, other, both := RealElem("l", "mine"), RealElem("l", "other"), RealElem("l", "both")
	e.globals.merge(g, "/a", other)
	e.globals.merge(g, "/a", both)
	e.globals.merge(g, "/b", other)
	s := e.newState(&sg.Func{ID: "go:p.f"})

	// twice: the second time changes nothing
	for range 2 {
		for _, el := range []Elem{mine, both} {
			s.add(Loc{root, "/a"}, el, &why{fn: s.fn})
		}
		s.add(Loc{root, "/c"}, mine, &why{fn: s.fn})
	}
	if s.adds != 2 {
		t.Errorf("adds = %d, want 2: what the variable holds already is not added", s.adds)
	}
	if n := len(s.cells[root]["/a"]); n != 1 {
		t.Errorf("the cell holds %d elements at /a before a read, want the one this function added", n)
	}
	if n := s.cellPaths(root, s.cells[root]); n != 3 {
		t.Errorf("cell paths = %d, want 3 (/a, /b, /c)", n)
	}

	var got []string
	for _, f := range s.collect(Loc{Root: root}) {
		got = append(got, f.Cell.Path+" "+f.E.Origin())
	}
	slices.Sort(got)
	want := []string{"/a both", "/a mine", "/a other", "/b other", "/c mine"}
	if !slices.Equal(got, want) {
		t.Errorf("read %v, want %v", got, want)
	}
	if n := s.cellPaths(root, s.cells[root]); n != 3 {
		t.Errorf("cell paths after the read = %d, want 3", n)
	}
}

// What a function writes to a package variable is not in the global state until the level ends, so that an analysis that
// copies the variable late sees what it would have seen at its start.
func TestGlobalStateDoesNotGrowBeforeTheLevelEnds(t *testing.T) {
	g := &sg.Value{Name: "g", Kind: sg.KGlobal}
	e := New(&sg.Program{}, nil, nil, &model.Rules{}, Options{})
	fn := &sg.Func{ID: "go:p.w"}
	el := RealElem("l", "o")
	s := e.newState(fn)
	s.add(Loc{own(g), ""}, el, &why{fn: fn})
	r := &fnResult{s: s, sum: s.summarize(), writes: []globalWrite{{g: g, e: el, fn: "go:p.w"}}}
	e.commit(fn, r, nil)
	if e.globals.has(g, "", el) {
		t.Fatal("the write is in the global state before the level ended")
	}
	e.commitGlobals()
	if !e.globals.has(g, "", el) {
		t.Error("the write is not in the global state after the level")
	}
}
