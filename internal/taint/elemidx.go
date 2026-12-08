package taint

import (
	"sort"
	"strconv"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// Elements of an array, a slice or a list that an index names by a constant (Go and Dart: ir.Instr.Index of an index_load and an
// index_store) have a cell of their own, "[k]"; any other element is "[]". The two stand in this relation:
//
//   - "[]" is any element, so it is each "[k]": a write to "[]" is seen by a read of "[k]", and a read of "[]" sees every "[k]"
//     (segCompat). Nothing a write put in an element is lost by reading it another way.
//   - A slice that does not start at the first element of its array (t := s[1:]) shares the cells of s, but its element k is the element
//     k+low of s. Its locations carry the segment viewSeg after the path of s, and what is read or written below
//     it is "any element": the segment never reaches a cell (normPath takes it out and makes the "[k]" after it "[]"). A
//     copy of what is read below it has no "[k]" either (collapseIdx): the places of the elements are not kept.
//
// Only a read of a "[k]", or a function that has a "[k]" cell, uses this relation (state.anyIdx): the others are read as before.
const viewSeg = "[~]"

// isIdxSeg reports whether the segment is "[k]": a constant index.
func isIdxSeg(seg string) bool {
	if len(seg) < 3 || seg[0] != '[' || seg[len(seg)-1] != ']' {
		return false
	}
	for i := 1; i < len(seg)-1; i++ {
		if seg[i] < '0' || seg[i] > '9' {
			return false
		}
	}
	return true
}

// hasIdxSeg reports whether the path has a "[k]" segment.
func hasIdxSeg(p string) bool {
	for i := 0; i < len(p); {
		seg, end := segAt(p, i)
		if isIdxSeg(seg) {
			return true
		}
		i = end
	}
	return false
}

// segAt is the segment that starts at the "/" at i, and where it ends (at the next "/", or the end of the path).
func segAt(p string, i int) (seg string, end int) {
	if j := strings.IndexByte(p[i+1:], '/'); j >= 0 {
		return p[i+1 : i+1+j], i + 1 + j
	}
	return p[i+1:], len(p)
}

// idxSeg is the segment of the element k.
func idxSeg(k int) string { return "[" + strconv.Itoa(k) + "]" }

// segCompat reports whether two segments may be the same place: the same, or "[]" and a "[k]".
func segCompat(a, b string) bool {
	return a == b || (a == "[]" && isIdxSeg(b)) || (b == "[]" && isIdxSeg(a))
}

// normPath takes viewSeg out of a path, and makes "[]" of each "[k]" after it. wild says there was one: what is read
// there is any element of what is below the path that is left.
func normPath(p string) (string, bool) {
	if !strings.Contains(p, "/"+viewSeg) {
		return p, false
	}
	var b strings.Builder
	wild := false
	for i := 0; i < len(p); {
		seg, end := segAt(p, i)
		i = end
		switch {
		case seg == viewSeg:
			wild = true
		case wild && isIdxSeg(seg):
			b.WriteString("/[]")
		default:
			b.WriteByte('/')
			b.WriteString(seg)
		}
	}
	return b.String(), wild
}

// collapseIdx makes "[]" of each "[k]" of a path.
func collapseIdx(p string) string {
	if !hasIdxSeg(p) {
		return p
	}
	var b strings.Builder
	for i := 0; i < len(p); {
		seg, end := segAt(p, i)
		i = end
		if isIdxSeg(seg) {
			seg = "[]"
		}
		b.WriteByte('/')
		b.WriteString(seg)
	}
	return b.String()
}

// pathRel says how the path of a cell stands to the path that is read.
type pathRel uint8

const (
	relNone  pathRel = iota
	relAbove         // the cell holds the place that is read whole
	relSame          // the same place (or the same but for "[]" and "[k]")
	relBelow         // the cell is a part of the place that is read
)

// pathMatch says how the cell p stands to the path l (both without viewSeg). For relAbove, l[lOff:] is the part of l
// that is below the cell; for relBelow, p[pOff:] is the part of the cell that is below l.
func pathMatch(l, p string) (r pathRel, lOff, pOff int) {
	if (l != "" && l[0] != '/') || (p != "" && p[0] != '/') {
		if l == p {
			return relSame, len(l), len(p)
		}
		return relNone, 0, 0
	}
	i, j := 0, 0
	for i < len(l) && j < len(p) {
		ls, le := segAt(l, i)
		ps, pe := segAt(p, j)
		if !segCompat(ls, ps) {
			return relNone, 0, 0
		}
		i, j = le, pe
	}
	switch {
	case i == len(l) && j == len(p):
		return relSame, i, j
	case j == len(p):
		return relAbove, i, j
	}
	return relBelow, i, j
}

// touchesPath is touches for a state that has "[k]" cells: whether adding an element at the path p changes what
// collect says of l.
func (s *state) touchesPath(l, p string) bool {
	if !s.anyIdx && !hasIdxSeg(l) {
		return touches(l, p)
	}
	r, _, _ := pathMatch(l, p)
	return r != relNone
}

// collectIdx is collectUncached for a root that has "[k]" cells: every cell of the root is asked how it stands to l.
func (s *state) collectIdx(l Loc, wild bool, paths []string, cm map[string]Set) []found {
	var above []string
	var rests []string
	var out []found
	type at struct {
		p   string
		rel string
	}
	var here []at
	for _, p := range paths {
		switch r, lo, po := pathMatch(l.Path, p); r {
		case relAbove:
			above = append(above, p)
			rests = append(rests, l.Path[lo:])
		case relSame:
			here = append(here, at{p, ""})
		case relBelow:
			rel := p[po:]
			if wild {
				rel = collapseIdx(rel)
			}
			here = append(here, at{p, rel})
		}
	}
	// the enclosing objects, outermost first
	idx := make([]int, len(above))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool {
		da, db := pathDepth(above[idx[a]]), pathDepth(above[idx[b]])
		return da < db || (da == db && above[idx[a]] < above[idx[b]])
	})
	for _, i := range idx {
		p, rest := above[i], rests[i]
		capBelow := hasCapSeg(rest) // as collectUncached: the whole of a value that holds a closure is not what it captured
		for _, e := range s.elemsOf(l.Root, p, cm[p]) {
			if capBelow && e.Kind != Param {
				continue
			}
			ext := e
			isCut := false
			if e.Kind == Param {
				tp, cut := pathTrunc(e.Path()+rest, s.k())
				ext = ext.WithPath(tp)
				isCut = cut
			}
			out = append(out, found{E: ext, Cell: Loc{l.Root, p}, Orig: e, Cut: isCut})
		}
	}
	for _, h := range here {
		for _, e := range s.elemsOf(l.Root, h.p, cm[h.p]) {
			out = append(out, found{E: e, Cell: Loc{l.Root, h.p}, Orig: e, Rel: h.rel})
		}
	}
	return out
}

// elemLocs are the cells of the element an index_load or an index_store names: the element k when the
// instruction says which (a constant below the bound) and the base is not a slice that may start later than its array,
// and any element otherwise. An element that is a pointer is always any element: what it points to is found by
// "[]/*" (locs.go).
func (s *state) elemLocs(in *sg.Instr, base []Loc, pointerElem bool) []Loc {
	k := 0
	if in.IR != nil {
		k = in.IR.Elem // a map's key that has a cell of its own has it too (goir/mapelem.go)
	}
	if k == 0 || pointerElem {
		return suffix(base, "[]")
	}
	return elemSegLocs(base, k)
}

// elemSegLocs are the cells of the element k-1 below the locations base ("[k-1]"; any element below a slice that may start
// later than its array).
func elemSegLocs(base []Loc, k int) []Loc {
	seg := idxSeg(k - 1)
	out := make([]Loc, len(base))
	for i, l := range base {
		if strings.Contains(l.Path, "/"+viewSeg) {
			out[i] = Loc{l.Root, pathJoin(l.Path, "[]")}
		} else {
			out[i] = Loc{l.Root, pathJoin(l.Path, seg)}
		}
	}
	return out
}

// mixElems says that a call that the model gives no flow (pure), or that it says reorders, may have moved the elements of the
// arrays, the slices and the lists it was given (a sort, a list's insert or removeAt): what a constant index names in them (a
// "[k]") may now be at any index. The taint of each is put to "[]" as well, where a read of any element, and of any "[k]",
// finds it.
func (s *state) mixElems(cc *callCtx) {
	for _, v := range cc.argv() {
		s.mixElemsOf(v, cc.sym, cc.in)
	}
}

// mixElemsOf is mixElems for one value. A value that is a parameter of this function has no "[k]" cell here (they are the
// caller's): it is said in the summary (Summary.ReorderedParams) and the callers do it.
func (s *state) mixElemsOf(v *sg.Value, sym string, in *sg.Instr) {
	if v == nil || !(pointerLike(v) || v.Class == ir.ClassInterface) {
		return
	}
	if v.Kind == sg.KParam && v.Func == s.fn {
		if s.reordered == nil {
			s.reordered = map[int]bool{}
		}
		s.reordered[v.Param] = true
	}
	if !s.anyIdx {
		return
	}
	here := append(append([]Loc(nil), s.locs(v)...), s.pointeeOfInterface(v)...)
	for _, l := range here {
		for _, f := range s.collect(l) {
			if f.Rel == "" || !hasIdxSeg(f.Rel) {
				continue
			}
			dl := Loc{l.Root, l.Path + collapseIdx(f.Rel)}
			f.E = s.carried(f)
			if s.plainExists(dl, f.E, ref{f.Cell, f.Orig}, true) {
				continue
			}
			s.add(dl, f.E, s.whyFn(in, "elements moved by "+sym)(f))
		}
	}
}
