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
// point to). As for sharedObjectAliases, only pointer stores of the function
// itself count, not elements of a list or a map, and the stores are not ordered (the pointer_alias note says so). The same
// object handed back twice is told only where one return hands back the one value twice.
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
	var cells []cell // the cells that are a result, or a part of one, and those that were copied into them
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
			walk([]Loc{{o, ""}}, func(at Loc, path string) { cells = append(cells, cell{at, holder{i, path}}) })
		}
	})
	s.resultParts(func(i int, at Loc, path string) { cells = append(cells, cell{at, holder{i, path}}) })
	fields := map[Root][]holder{} // the fields of results that hold each object
	var objects []Root            // (in the order of the stores)
	s.objectStores(func(o Root, slot Loc) {
		if !s.madeInside(o) {
			return
		}
		for _, c := range cells {
			if c.at.Root != slot.Root || !pathHasPrefix(slot.Path, c.at.Path) {
				continue
			}
			h := holder{c.result, c.path + slot.Path[len(c.at.Path):]}
			if h.path == "" || strings.Contains(h.path, "[") || slices.Contains(fields[o], h) {
				continue
			}
			if fields[o] == nil {
				objects = append(objects, o)
			}
			fields[o] = append(fields[o], h)
		}
	})
	// Spare: these must not push the other aliases of the function out of its summary (boundAliases)
	var out []AliasOut
	add := func(index int, path string, result int, tpath string) {
		out = append(out, AliasOut{Kind: aliasResult, Index: index, Path: path, Result: result, TPath: tpath, Spare: spareSome})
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
				i := slices.Index(in.Args, r)
				if i < j && pointerLike(r) && slices.ContainsFunc(s.locs(r), func(l Loc) bool { return l.Path == "" && s.madeInside(l.Root) }) {
					add(j, "", i, "")
				}
			}
		}
	}
	return out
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
