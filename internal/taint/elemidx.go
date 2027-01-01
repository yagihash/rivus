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
//   - A "[k]" and the cell of a key that a search finds (keyindex.go) may be the same element: nothing says which key the element
//     at an index has, so a write of one is seen by a read of the other.
//   - A slice that does not start at the first element of its array (t := s[1:]) shares the cells of s, but its element k is the element
//     k+low of s. Its locations carry the segment viewSeg after the path of s, and the segment never reaches a cell (normPath
//     takes it out). When the low bound is a constant (ir.Instr.Index of the copy is low+1) the segment is "[~low]" and the "[j]"
//     after it is the cell "[low+j]" ("[]" when that is beyond the bound); a low bound that is not a constant is "[~]": what is
//     read or written below it is "any element" (the "[j]" after it is "[]"). A copy of what is read below a segment that has no
//     "[j]" after it has no "[k]" either (collapseIdx): the places of the elements are not kept.
//
// Only a read of a "[k]", or a function that has a "[k]" cell, uses this relation (state.anyIdx): the others are read as before.
const viewSeg = "[~]"

// maxViewOffset is the low bound from which the offset of a view is any (a view of a view adds the offsets: the sum is kept below
// it, so that a slice that is cut again round a loop reaches "[~]" and the paths stop growing). It is the bound of the elements that
// have a cell of their own (goir.maxFixedElem).
const maxViewOffset = 8

// viewOffset is the offset of a view segment: -1 for "[~]" (any), the number for "[~k]", and false for another segment.
func viewOffset(seg string) (int, bool) {
	if seg == viewSeg {
		return -1, true
	}
	if len(seg) > 3 && seg[0] == '[' && seg[1] == '~' && seg[len(seg)-1] == ']' {
		k, err := strconv.Atoi(seg[2 : len(seg)-1])
		return k, err == nil && k > 0
	}
	return 0, false
}

// viewLocs are the locations of a slice that starts at the element low of the slice at base (low 0: it may start anywhere). A view
// of a view adds the offsets.
func viewLocs(base []Loc, low int) []Loc {
	out := make([]Loc, len(base))
	for i, l := range base {
		p := l.Path
		cur, had := 0, false
		if j := strings.LastIndexByte(p, '/'); j >= 0 {
			if k, ok := viewOffset(p[j+1:]); ok {
				p, cur, had = p[:j], k, true
			}
		}
		n := low
		if low <= 0 || (had && cur < 0) {
			n = -1
		} else if had {
			n += cur
		}
		if n >= maxViewOffset {
			n = -1
		}
		seg := viewSeg
		if n > 0 {
			seg = "[~" + strconv.Itoa(n) + "]"
		}
		out[i] = Loc{l.Root, pathJoin(p, seg)}
	}
	return out
}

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
		if isCellSeg(seg) {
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

// segCompat reports whether two segments may be the same place: the same, "[]" and a cell, or a "[k]" and the cell of a key:
// the element that a search finds by a key (keyindex.go) is at an index too, and no index says which key it has.
func segCompat(a, b string) bool {
	return a == b || (a == "[]" && isCellSeg(b)) || (b == "[]" && isCellSeg(a)) || (isIdxSeg(a) && isKeySeg(b)) || (isIdxSeg(b) && isKeySeg(a))
}

// normPath takes viewSeg out of a path, and makes "[]" of each "[k]" after it. wild says there was one: what is read
// there is any element of what is below the path that is left.
func normPath(p string) (string, bool) {
	if !strings.Contains(p, "/[~") {
		return p, false
	}
	var b strings.Builder
	wild := false
	off := 0 // the offset of the view segment just before, 0: none
	for i := 0; i < len(p); {
		seg, end := segAt(p, i)
		i = end
		k, isView := viewOffset(seg)
		switch {
		case isView && k < 0:
			wild, off = true, 0
		case isView:
			if off > 0 { // not met: a view of a view is one segment (viewLocs)
				k += off
			}
			off = k
		case isIdxSeg(seg) && (wild || off > 0):
			j, _ := strconv.Atoi(seg[1 : len(seg)-1])
			if !wild && off > 0 && off+j < maxViewOffset {
				b.WriteString("/[" + strconv.Itoa(off+j) + "]")
			} else {
				b.WriteString("/[]")
			}
			off = 0
		default:
			if off > 0 { // a view that no "[j]" follows: what is below it is read as a whole
				wild, off = true, 0
			}
			b.WriteByte('/')
			b.WriteString(seg)
		}
	}
	if off > 0 {
		wild = true
	}
	return b.String(), wild
}

// collapseIdx makes "[]" of each cell of an element (a "[k]", the cell of a constant key of a map) of a path. The tag of a
// kind (kindtag.go) names no element: it says what the value below it is, so it stays wherever the element goes. This is the
// one place that says which segments become "[]" (movedIdx keeps the cell of an element's fixed key besides).
func collapseIdx(p string) string {
	if !hasIdxSeg(p) {
		return p
	}
	var b strings.Builder
	for i := 0; i < len(p); {
		seg, end := segAt(p, i)
		i = end
		if isCellSeg(seg) && !isKindTag(seg) {
			seg = "[]"
		}
		b.WriteByte('/')
		b.WriteString(seg)
	}
	return b.String()
}

// movedIdx is collapseIdx for the elements that are copied to other places of a slice (append): the cell of the key of an element
// (keyedelem_cell.go) names no place either, so it goes with the element, as a tag of a kind does.
func movedIdx(p string) string {
	if !strings.Contains(p, "/"+elemKeySegPrefix) {
		return collapseIdx(p)
	}
	var b strings.Builder
	for i := 0; i < len(p); {
		seg, end := segAt(p, i)
		i = end
		if !isElemKeySeg(seg) {
			b.WriteString(collapseIdx("/" + seg))
			continue
		}
		b.WriteByte('/')
		b.WriteString(seg)
	}
	return b.String()
}

// shiftIdx is the path rel of the elements of a slice that were put after n-1 others (n is the number of the element that
// the first comes to, 0: it is not known): the first "[j]" of it is "[n-1+j]", where that is below the bound, and otherwise each cell is as
// movedIdx makes it. What is below the element keeps its places (they are the places in the element, not in the slice).
func shiftIdx(rel string, n int) string {
	if n <= 0 || !hasIdxSeg(rel) {
		return movedIdx(rel)
	}
	var b strings.Builder
	done := false
	for i := 0; i < len(rel); {
		seg, end := segAt(rel, i)
		i = end
		if !done && isIdxSeg(seg) {
			done = true
			j, _ := strconv.Atoi(seg[1 : len(seg)-1])
			if n-1+j < maxViewOffset {
				seg = idxSeg(n - 1 + j)
			} else {
				seg = "[]"
			}
		} else if !done && (seg == "[]" || isCellSeg(seg)) {
			// the cell of a key names the element too: an index below it is a place in the element
			done = true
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

// touchesPathIdx is touches for a state that may have "[k]" cells: whether adding an element at the path p changes
// what collect says of l. idx is "s.anyIdx || hasIdxSeg(l)"; the caller works it out once and passes it for every p
// it asks about. When idx is false there is no "[k]" cell to account for and the answer is that of touches.
func touchesPathIdx(idx bool, l, p string) bool {
	if !idx {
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
	n := 0 // the most elements the cells can give (a set's sorted slice has len(set) elements): the capacity of out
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
			n += len(cm[p])
		case relSame:
			here = append(here, at{p, ""})
			n += len(cm[p])
		case relBelow:
			rel := p[po:]
			if wild {
				rel = collapseIdx(rel)
			}
			here = append(here, at{p, rel})
			n += len(cm[p])
		}
	}
	if n > 0 {
		out = make([]found, 0, n)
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
		for _, e := range s.elemsOf(l.Root, p, cm[p]) {
			out = s.appendEnclosing(out, Loc{l.Root, p}, e, rest)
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
	if k == 0 && !pointerElem {
		if cells := s.keyedCellLocs(in, base); cells != nil {
			return cells // the value of a constant key of a map (mapkeycells.go)
		}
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
		if strings.Contains(l.Path, "/[~") {
			// below a view the element is the one that the offset gives, or any element
			p, _ := normPath(pathJoin(l.Path, seg))
			out[i] = Loc{l.Root, p}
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
//
// The mix is kept whole on purpose, also for Dart's `removeAt(k)`: only the elements from k on move, so the elements before k could
// stay in their cells. But then the result of `[a, b].removeAt(1)` also reaches `a` ("then also reaches `a`" here means the whole mix:
// a write through the result is seen by a read of `a`), because the copy to "[]" is seen by every "[k]". Narrowing the mix to the
// elements from k on needs a proof that the ones before k do not move and that no read is missed (silent_miss); until then the
// over-approximation stays.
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
			if s.plainExists(dl, f.E, ref{f.Cell, f.Orig}, true, s.markOf(f)) {
				continue
			}
			s.add(dl, f.E, s.whyFn(in, "elements moved by "+sym)(f))
		}
	}
}
