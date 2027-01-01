package taint

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// targets leaves out only what add treats as a destination before it: addsNothing has the same answer and leaves the
// same marks for it as for the whole list. Each scene has one destination that a coarser key would leave out.
func TestTargetsKeepEveryDistinctDestination(t *testing.T) {
	str := &sg.Value{Class: ir.ClassString}
	other := &sg.Value{Class: ir.ClassString}
	k := DefaultOptions().K
	atK := strings.Repeat("/f", k)
	below1, below2 := atK+"/g", atK+"/h"
	e := RealElem("user_input", "site-1")
	at := func(v *sg.Value, p string) Loc { return Loc{Root{v, -1}, p} }
	from := ref{at(str, "/src"), e}
	guardedFrom := ref{at(str, "/guarded"), e}
	scenes := []struct {
		name     string
		dsts     []Loc
		targets  int
		cells    []Loc // hold the element with a plain hop from from
		guarded  []Loc // hold it with a plain hop from a guarded chain
		cutToo   bool
		nothing  bool
		truncate bool
	}{
		{name: "paths cut to one cell", dsts: []Loc{at(str, below1), at(str, below2), at(str, below1)}, targets: 1, cells: []Loc{at(str, atK)}, cutToo: true, nothing: true, truncate: true},
		{name: "a cut path after the cell itself", dsts: []Loc{at(str, atK), at(str, below1)}, targets: 2, cells: []Loc{at(str, atK)}, truncate: false},
		{name: "another root", dsts: []Loc{at(str, "/x"), at(other, "/x")}, targets: 2, cells: []Loc{at(str, "/x")}},
		{name: "another cell", dsts: []Loc{at(str, "/x"), at(str, "/y")}, targets: 2, cells: []Loc{at(str, "/x")}},
		{name: "another chain", dsts: []Loc{at(str, "/x"), at(str, "/y")}, targets: 2, cells: []Loc{at(str, "/x")}, guarded: []Loc{at(str, "/y")}},
		{name: "the same cell twice", dsts: []Loc{at(str, "/x"), at(str, "/x")}, targets: 1, cells: []Loc{at(str, "/x")}, nothing: true},
	}
	for _, sc := range scenes {
		t.Run(sc.name, func(t *testing.T) {
			build := func() *state {
				s := &state{eng: &Engine{opts: DefaultOptions()}, cells: map[Root]map[string]Set{}, guarded: true}
				s.cellsOf(from.Loc.Root)[from.Loc.Path] = Set{e: &why{}}
				g := &why{}
				g.mk().guards = []Guard{{}}
				s.cellsOf(guardedFrom.Loc.Root)[guardedFrom.Loc.Path] = Set{e: g}
				for _, l := range sc.cells {
					s.cellsOf(l.Root)[l.Path] = Set{e: &why{from: &from}}
				}
				for _, l := range sc.guarded {
					s.cellsOf(l.Root)[l.Path] = Set{e: &why{from: &guardedFrom}}
				}
				return s
			}
			some, all := build(), build()
			targets := (&dstList{locs: sc.dsts}).targets(some)
			if len(targets) != sc.targets {
				t.Errorf("targets = %d places, want %d", len(targets), sc.targets)
			}
			got := some.addsNothing(targets, e, from, true, sc.cutToo, 0)
			want := all.addsNothing(all.placeAll(sc.dsts), e, from, true, sc.cutToo, 0)
			if got != sc.nothing || want != sc.nothing {
				t.Errorf("addsNothing of the targets = %v, of all = %v, want %v", got, want, sc.nothing)
			}
			if some.truncated != sc.truncate || all.truncated != sc.truncate {
				t.Errorf("truncated after the targets = %v, after all = %v, want %v", some.truncated, all.truncated, sc.truncate)
			}
		})
	}
}

// Two paths that are cut to one cell that widens stay one destination, and the widening is still marked.
func TestTargetsOfAWidenedCell(t *testing.T) {
	str := &sg.Value{Class: ir.ClassString}
	s := &state{eng: &Engine{opts: DefaultOptions()}, cells: map[Root]map[string]Set{}}
	atK := strings.Repeat("/f", DefaultOptions().K)
	l := Loc{Root{str, -1}, atK}
	for i := 0; i <= maxCellElems; i++ {
		s.add(l, ParamElem(i+2, "/p"), &why{})
	}
	e := ParamElem(1, "/a")
	dsts := []Loc{{l.Root, atK + "/g"}, {l.Root, atK + "/h"}}
	s.add(dsts[0], e, &why{})
	s.widened, s.truncated = false, false
	targets := (&dstList{locs: dsts}).targets(s)
	if len(targets) != 1 || !s.addsNothing(targets, e, ref{}, false, true, 0) || !s.widened || !s.truncated {
		t.Errorf("targets = %v, widened = %v, truncated = %v", targets, s.widened, s.truncated)
	}
}

// The list below a step is worked out once, and has the step on every destination.
func TestDstListUnder(t *testing.T) {
	str := &sg.Value{Class: ir.ClassString}
	d := &dstList{locs: []Loc{{Root{str, -1}, "/a"}, {Root{str, 0}, ""}}}
	u := d.under("/x")
	if want := []Loc{{Root{str, -1}, "/a/x"}, {Root{str, 0}, "/x"}}; !slices.Equal(u.locs, want) {
		t.Errorf("under = %v, want %v", u.locs, want)
	}
	if d.under("/x") != u || d.under("/y") == u {
		t.Error("each step has one list of its own")
	}
}

// Adding to writes leaves what adding to every destination leaves.
func TestWritesLeaveWhatAllDestinationsLeave(t *testing.T) {
	str := &sg.Value{Class: ir.ClassString}
	num := &sg.Value{Class: ir.ClassNumber}
	atK := strings.Repeat("/f", DefaultOptions().K)
	at := func(v *sg.Value, p string) Loc { return Loc{Root{v, -1}, p} }
	below := []Loc{at(str, atK+"/g"), at(str, atK+"/h"), at(str, atK+"/i")}
	scenes := []struct {
		name   string
		held   int // parts of parameters that the cell at atK holds before
		dsts   []Loc
		ptrCut map[Loc]bool
		writes int
	}{
		{name: "paths cut to one cell", dsts: below, writes: 2},
		{name: "a cell that the first addition fills", held: maxCellElems, dsts: below, writes: 2},
		{name: "another cell", dsts: []Loc{at(str, "/x"), at(str, "/y"), at(str, "/x"), at(str, "/x")}, writes: 3},
		{name: "a place that some elements skip", dsts: below, ptrCut: map[Loc]bool{below[2]: true}, writes: 3},
		{name: "a number counts each time", dsts: []Loc{at(num, ""), at(num, ""), at(num, "")}, writes: 3},
	}
	for _, sc := range scenes {
		t.Run(sc.name, func(t *testing.T) {
			build := func() *state {
				s := &state{eng: &Engine{opts: DefaultOptions()}, cells: map[Root]map[string]Set{}}
				for i := 0; i < sc.held; i++ {
					s.add(at(str, atK), ParamElem(i+2, "/p"), &why{})
				}
				return s
			}
			some, all := build(), build()
			e := ParamElem(1, "/a")
			if sc.dsts[0].Root.V == num {
				e = RealElem("user_input", "site-1")
			}
			writes := (&dstList{locs: sc.dsts, ptrCut: sc.ptrCut}).writes(some)
			if len(writes) != sc.writes {
				t.Errorf("writes = %d places, want %d", len(writes), sc.writes)
			}
			for _, l := range writes {
				some.add(l, e, &why{})
			}
			for _, l := range sc.dsts {
				all.add(l, e, &why{})
			}
			cells := func(s *state) string {
				var out []string
				for r, cm := range s.cells {
					for p, set := range cm {
						for e := range set {
							out = append(out, fmt.Sprint(r, p, e))
						}
					}
				}
				slices.Sort(out)
				return strings.Join(out, "\n")
			}
			if got, want := cells(some), cells(all); got != want {
				t.Errorf("cells after writes:\n%s\nafter all:\n%s", got, want)
			}
			if some.adds != all.adds || some.numericCount != all.numericCount || some.truncated != all.truncated || some.widened != all.widened {
				t.Errorf("after writes: adds %d, numbers %d, truncated %v, widened %v; after all: %d, %d, %v, %v",
					some.adds, some.numericCount, some.truncated, some.widened, all.adds, all.numericCount, all.truncated, all.widened)
			}
		})
	}
}

// In Dart the name that a cut dropped stays on the cell (noteCut), so every destination is written.
func TestWritesKeepEveryDartDestination(t *testing.T) {
	s := &state{eng: &Engine{opts: DefaultOptions()}, fn: &sg.Func{ID: "dart:package:p/p.dart.f"}}
	l := Loc{Root{&sg.Value{Class: ir.ClassString}, -1}, "/x"}
	if got := (&dstList{locs: []Loc{l, l, l}}).writes(s); len(got) != 3 {
		t.Errorf("writes = %v, want the three", got)
	}
}
