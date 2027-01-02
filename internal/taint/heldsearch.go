package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// heldNode is a place that a write goes through, what is left of the write's access path from there, and how the values
// met from there are asked for their origin: an answer that is kept is one to that question only.
type heldNode struct {
	at    Loc
	path  string
	asked originQuestion
}

// storedUnfollowed says whether a write at path below one of the places at goes through an interface value that this
// function stored there, or in what the place was copied from, and whose objects are not all told. path is the segments of
// an access path, without the leading "/": a "*" is what a value stored in the place refers to.
//
// The answer of a place is what the stores and the locations of the function say, and both are final where a write is
// applied, so a search that met no such value is kept (heldClear): no place is searched twice for the same path, however
// many calls write through it. A search that met one keeps nothing, as it may have left a loop of copies before the end.
func (s *state) storedUnfollowed(at []Loc, path string) bool {
	visited, followed := map[heldNode]bool{}, askedOrigins{}
	found := false
	for _, l := range at {
		if found = s.reachesUnfollowed(l, path, visited, followed); found {
			break
		}
	}
	s.eng.heldPlaces.Add(int64(len(visited)))
	if found {
		return true
	}
	if s.heldClear == nil {
		s.heldClear = map[heldNode]struct{}{}
	}
	for n := range visited {
		s.heldClear[n] = struct{}{}
	}
	return false
}

// reachesUnfollowed is storedUnfollowed for one place. visited ends the walk round a loop.
func (s *state) reachesUnfollowed(l Loc, path string, visited map[heldNode]bool, followed askedOrigins) bool {
	if path == "" {
		return false
	}
	// cut as every access path is, so that `t = t.kids[0]` ends
	l.Path, _ = s.trunc(l.Root, l.Path, s.k())
	n := heldNode{l, path, askedThrough} // valueFollowed asks of what was read out of a value
	if _, clear := s.heldClear[n]; clear || visited[n] {
		return false
	}
	visited[n] = true
	for _, from := range s.copiedFrom(l) {
		if s.reachesUnfollowed(from, path, visited, followed) {
			return true
		}
	}
	seg, rest, _ := strings.Cut(path, "/")
	if seg != "*" {
		return s.reachesUnfollowed(Loc{l.Root, pathJoin(l.Path, seg)}, rest, visited, followed)
	}
	// what a value that was stored in a place that may be this one (pathMatch: "[]", a constant index and a constant key
	// are compatible) refers to
	for _, slot := range s.storedSlotsOf(l.Root) {
		if r, _, _ := pathMatch(l.Path, slot.path); r != relSame {
			continue
		}
		if slot.v.Class == ir.ClassInterface {
			if !s.valueFollowed(slot.v, followed) {
				return true
			}
			continue
		}
		for _, to := range s.locs(slot.v) {
			if s.reachesUnfollowed(to, rest, visited, followed) {
				return true
			}
		}
	}
	// and the place itself, for a reference that is one already
	return s.reachesUnfollowed(l, rest, visited, followed)
}

// copiedFrom are the places that l was copied from in one step: a struct value stored whole, at l or above it
// (`In{In: h}`, `b := a`), has the fields of the value it was loaded out of, and the result of append has the elements of
// its operands.
func (s *state) copiedFrom(l Loc) []Loc {
	var out []Loc
	for _, slot := range s.storedSlotsOf(l.Root) {
		r, off, _ := pathMatch(l.Path, slot.path)
		if r != relSame && r != relAbove || slot.v.Class == ir.ClassInterface || pointerLike(slot.v) {
			continue
		}
		for _, from := range s.loadedFrom(slot.v, map[*sg.Value]bool{}) {
			out = append(out, Loc{from.Root, from.Path + l.Path[off:]})
		}
	}
	if r := l.Root.V; r != nil && r.Kind == sg.KResult && r.Instr != nil && r.Instr.Op == ir.OpCall && builtinName(r.Instr) == "append" {
		for _, a := range r.Instr.Args {
			for _, from := range s.locs(a) {
				out = append(out, Loc{from.Root, from.Path + l.Path})
			}
		}
	}
	return out
}
