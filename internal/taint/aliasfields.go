package taint

import (
	"cmp"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// sameHeld is a cell of a result, by its path, that holds what the cell held.Path of the object held.Root holds (that path ends
// with "/*").
type sameHeld struct {
	path string
	held Loc
}

// keepToldSame records in toldSame that a callee said that cell holds what the cell held does.
func (s *state) keepToldSame(cell, held Loc) {
	if s.toldSame == nil {
		s.toldSame = map[Loc]map[Loc]struct{}{}
	}
	if s.toldSame[cell] == nil {
		s.toldSame[cell] = map[Loc]struct{}{}
	}
	s.toldSame[cell][held] = struct{}{}
}

// sharedFieldAliases are the aliasResult entries for an object that the function made and that two cells of one result hold, by
// their own fields or by the fields of objects that the result holds (`&W{a: t, b: t}`; `w.users = New(w.tx)`): each further
// cell holds a pointer to what the first one does, so what is written through one is read through the others. One entry for each
// further cell, not one for each pair. It reads ptrAlias, so it also sees what a called function stored, and toldSame, so a
// function that returns what another made hands the relation on (`return pair()`). A field that the function itself copies into
// another is not one of them. In Go an element of a list or a map is one of the cells too: which element it is is not told,
// so what is written through another element is read through the field as well. The stores are not ordered (the
// pointer_alias note says so). Unlike resultObjectAliases, which relates two results.
func (s *state) sharedFieldAliases(g *heldGraph) []AliasOut {
	made := map[Root][]int{} // the results that each object is
	var objects []Root
	s.resultLocs(func(i int, r *sg.Value, l Loc) {
		// (a record of Dart is a struct value; its cells hold the pointers as those of an object do)
		if (!pointerLike(r) && r.Class != ir.ClassStruct) || l.Path != "" || !s.madeInside(l.Root) || slices.Contains(made[l.Root], i) {
			return
		}
		if made[l.Root] == nil {
			objects = append(objects, l.Root)
		}
		made[l.Root] = append(made[l.Root], i)
	})
	if len(objects) == 0 {
		return nil
	}
	s.readHeld(g)
	var out []AliasOut
	for _, o := range objects {
		if len(g.cells[o]) == 0 {
			continue
		}
		var shared []AliasOut
		var same []sameHeld // the cells that hold what another cell holds
		// Nearest first, into each object once: the path to it is the shortest, and the walk is linear in the cells.
		first := map[Root]string{o: ""}
		work := []Root{o}
		for i := 0; i < len(work); i++ {
			r := work[i]
			for _, c := range g.cells[r] {
				if c.Path == "" || !s.isGo && strings.Contains(c.Path, "[") {
					continue
				}
				path := first[r] + c.Path
				for held := range s.toldSame[c] {
					same = append(same, sameHeld{path, held})
				}
				var targets []Root
				for t := range s.ptrAlias[c] {
					if t.Path == "" && t.Root != o && s.madeInside(t.Root) && t.Root.V.Kind != sg.KFunc {
						targets = append(targets, t.Root)
					}
				}
				slices.SortFunc(targets, func(a, b Root) int { return cmpLoc(Loc{a, ""}, Loc{b, ""}) })
				for _, t := range targets {
					at, ok := first[t]
					switch {
					case !ok:
						first[t] = path + "/*"
						work = append(work, t)
					case !strings.HasPrefix(path+"/", at):
						// (a cell below the object that it points to is a circle, not a second way)
						shared = append(shared, AliasOut{Path: path, TPath: at})
					}
				}
			}
		}
		// after the walk: the object whose cell it is may be reached later than the cell that holds the same
		slices.SortFunc(same, func(a, b sameHeld) int { return cmp.Or(cmp.Compare(a.path, b.path), cmpLoc(a.held, b.held)) })
		for _, h := range same {
			at, ok := first[h.held.Root]
			if !ok {
				continue
			}
			at += h.held.Path
			// (a cell and what is below it are a circle, not a second way)
			if cell := strings.TrimSuffix(at, "*"); !strings.HasPrefix(h.path+"/", cell) && !strings.HasPrefix(cell, h.path+"/") {
				shared = append(shared, AliasOut{Path: h.path, TPath: at})
			}
		}
		for _, a := range shared {
			for _, result := range made[o] {
				// spareShared: these must not push any other alias of the function out of its summary, the spare ones included
				out = append(out, AliasOut{Kind: aliasResult, Index: result, Path: a.Path, Result: result, TPath: a.TPath, Spare: spareShared})
			}
		}
	}
	return out
}
