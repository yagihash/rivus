package taint

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// sharedFieldAliases are the aliasResult entries for an object that the function made and that two cells of one result hold, by
// their own fields or by the fields of objects that the result holds (`&W{a: t, b: t}`; `w.users = New(w.tx)`): each further
// cell holds a pointer to what the first one does, so what is written through one is read through the others. One entry for each
// further cell, not one for each pair. It reads ptrAlias, so it also sees what a called function stored. Not the elements of a list
// or a map (which element it is is not told here), and the stores are not ordered (the pointer_alias note says so). Unlike
// resultObjectAliases, which relates two results.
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
		// Nearest first, into each object once: the path to it is the shortest, and the walk is linear in the cells.
		first := map[Root]string{o: ""}
		work := []Root{o}
		for i := 0; i < len(work); i++ {
			r := work[i]
			for _, c := range g.cells[r] {
				if c.Path == "" || strings.Contains(c.Path, "[") {
					continue
				}
				path := first[r] + c.Path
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
		for _, a := range shared {
			for _, result := range made[o] {
				// spareShared: these must not push any other alias of the function out of its summary, the spare ones included
				out = append(out, AliasOut{Kind: aliasResult, Index: result, Path: a.Path, Result: result, TPath: a.TPath, Spare: spareShared})
			}
		}
	}
	return out
}
