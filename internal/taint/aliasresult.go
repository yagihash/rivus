package taint

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// aliasResult is the Kind of an AliasOut that says that two results of a function are ways to one object that is not a
// parameter's: the cell Path of the result Index holds a pointer to the object of the result Result, or to what its field holds
// (TPath, "" or "/field/*"). With an empty Path the result Index is itself the object of the result Result (`return o, o`).
// Param is not used.
const aliasResult = "tworesults"

// resultObjectAliases are the aliasResult entries of a Go function: an object that it hands back twice, hands back and puts into
// a field of another result, or puts into fields of two results (a result of an interface type has the fields of what its pointers
// point to). As sharedFieldAliases does within one result, it reads ptrAlias, so it also sees what a called function stored, and
// toldSame, so a function that hands on what another made hands the relation on (`return both()`). Not the elements of a list or
// a map, and the stores are not ordered (the pointer_alias note says so). The same object handed back twice is told only where one
// return hands back the one value twice, or two results of one call that the callee said are one object.
func (s *state) resultObjectAliases() []AliasOut {
	if !s.handsBackTwo() {
		return nil
	}
	type holder struct {
		result int
		path   string
	}
	type cell struct {
		at Loc
		holder
	}
	cells := map[Root][]cell{} // the cells that are a result, or a part of one, and those that were copied into them
	addCell := func(i int, at Loc, path string) { cells[at.Root] = append(cells[at.Root], cell{at, holder{i, path}}) }
	// the results that each object is. Unlike madeResults, not the objects in an interface: the interface value that the
	// caller gets is not the object, and an alias to it would be of the wrong place. The cells of such an object are cells of
	// that result all the same (the caller's interface value is read as the pointer in it).
	itself := map[Root][]int{}
	walked := map[Root][]int{}
	walk := s.copyWalk()
	s.eachMadeResult(func(i int, r *sg.Value, o Root) {
		if pointerLike(r) && !slices.Contains(itself[o], i) {
			itself[o] = append(itself[o], i)
		}
		if !slices.Contains(walked[o], i) {
			walked[o] = append(walked[o], i)
			// a struct that the object holds by value is a copy where a literal wrote it (`&S{Base{o}}`)
			walk([]Loc{{o, ""}}, func(at Loc, path string) { addCell(i, at, path) })
		}
	})
	s.resultParts(addCell)
	// holders are the places in results that the cell at is
	holders := func(at Loc) []holder {
		var out []holder
		for _, c := range cells[at.Root] {
			if !pathHasPrefix(at.Path, c.at.Path) {
				continue
			}
			h := holder{c.result, c.path + at.Path[len(c.at.Path):]}
			if h.path != "" && !strings.Contains(h.path, "[") && !slices.Contains(out, h) {
				out = append(out, h)
			}
		}
		return out
	}
	var slots []Loc // the cells of ptrAlias that are in a result
	for slot := range s.ptrAlias {
		if len(cells[slot.Root]) > 0 {
			slots = append(slots, slot)
		}
	}
	slices.SortFunc(slots, cmpLoc)
	// Spare: these must not push the other aliases of the function out of its summary (boundAliases)
	var out []AliasOut
	add := func(index int, path string, result int, tpath string) {
		a := AliasOut{Kind: aliasResult, Index: index, Path: path, Result: result, TPath: tpath, Spare: spareSome}
		if !slices.Contains(out, a) {
			out = append(out, a)
		}
	}
	fields := map[Root][]holder{} // the fields of results that hold each object
	var objects []Root            // (in the order of the cells)
	for _, slot := range slots {
		in := holders(slot)
		if len(in) == 0 {
			continue
		}
		for _, t := range sortedLocs(s.ptrAlias[slot]) {
			if t.Path != "" || !s.madeInside(t.Root) || t.Root.V.Kind == sg.KFunc {
				continue
			}
			for _, h := range in {
				if slices.Contains(fields[t.Root], h) {
					continue
				}
				if fields[t.Root] == nil {
					objects = append(objects, t.Root)
				}
				fields[t.Root] = append(fields[t.Root], h)
			}
		}
		// what a callee said holds what another cell holds (its path ends with "/*")
		for _, held := range sortedLocs(s.toldSame[slot]) {
			for _, b := range holders(Loc{held.Root, strings.TrimSuffix(held.Path, "/*")}) {
				for _, a := range in {
					if a.result != b.result {
						add(a.result, a.path, b.result, b.path+"/*")
					}
				}
			}
		}
	}
	for _, o := range objects {
		for i, a := range fields[o] {
			for _, result := range itself[o] {
				if a.result != result {
					add(a.result, a.path, result, "")
				}
			}
			for _, b := range fields[o][i+1:] {
				if a.result != b.result {
					add(a.result, a.path, b.result, b.path+"/*")
				}
			}
		}
	}
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op != sg.OpReturn {
				continue
			}
			for j, r := range in.Args {
				if !pointerLike(r) {
					continue
				}
				for i, first := range in.Args[:j] {
					if first == r && slices.ContainsFunc(s.locs(r), func(l Loc) bool { return l.Path == "" && s.madeInside(l.Root) }) ||
						s.toldOne(first, r) {
						add(j, "", i, "")
						break
					}
				}
			}
		}
	}
	return out
}

// toldOne says whether a and b are results of one call that are one object by what the callee said: one of them is the other's,
// or both are the object of a third result.
func (s *state) toldOne(a, b *sg.Value) bool {
	if a.Instr == nil || a.Instr != b.Instr {
		return false
	}
	objects := func(v *sg.Value) []Loc { return append(s.sameResultLocs(v.Instr, v), Loc{own(v), ""}) }
	of := objects(a)
	return slices.ContainsFunc(objects(b), func(l Loc) bool { return slices.Contains(of, l) })
}

// handsBackTwo says whether a return of the function hands back two values that are, or may hold, a pointer.
func (s *state) handsBackTwo() bool {
	for _, b := range s.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op != sg.OpReturn || len(in.Args) < 2 {
				continue
			}
			n := 0
			for _, r := range in.Args {
				if len(s.handedObjects(r)) > 0 || len(s.ifaceBoxes(r)) > 0 || r.Class == ir.ClassStruct && s.mayHoldPointer(r) {
					n++
				}
			}
			if n >= 2 {
				return true
			}
		}
	}
	return false
}

// sameResultLocs are the places that a later result of a call points to beside its own: the object of an earlier result, where
// the summary says that the two are one (aliasResult with an empty Path).
func (s *state) sameResultLocs(in *sg.Instr, v *sg.Value) []Loc {
	if len(in.Dsts) < 2 || in.Dsts[0] == v || !pointerLike(v) || !(in.StaticID != "" || len(in.Candidates) == 1) {
		return nil
	}
	fns, _ := s.callees(in)
	if len(fns) != 1 || fns[0].fn == nil {
		return nil
	}
	sum := s.sumOf(fns[0].fn)
	if sum == nil {
		return nil
	}
	var out []Loc
	for _, a := range sum.Aliases {
		if a.Kind == aliasResult && a.Path == "" && a.Index < len(in.Dsts) && in.Dsts[a.Index] == v && a.Result < len(in.Dsts) {
			out = append(out, Loc{own(in.Dsts[a.Result]), ""})
		}
	}
	return out
}
