package taint

import "github.com/yagihash/rivus/internal/sg"

// expanded is an element of the callee translated into the caller.
type expanded struct {
	E    Elem
	From *found // where the actual taint was found in the caller; nil if it originated in the callee
	// Enclosing: it was found in a cell that holds the place that was read whole (a cell above it), and
	// Rel is otherwise the path of the cell below the place that was read: what a sink that reads a field
	// matches (fieldsink.go).
	Enclosing bool
	Rel       string
	// Unguarded: the same element was found in another cell too, and the guards of the two chains differ: the guards of
	// the chain of From do not describe it (the element is there under either condition).
	Unguarded bool
	// mark is that of what was found in the caller (flowmark.go), of all the cells the element was found in; the
	// mark of the callee's element comes after it.
	mark flowMark
	// IfPanics: every cell the element was found in holds it only for a deferred call that a panic leaves to read it
	// (found.IfPanics): the hop that takes it says possible_panic.
	IfPanics bool
	// CutRead: it was found only by a read whose path was cut at the depth limit (cutReads): the hop that takes it says
	// access_path_truncated.
	CutRead bool
}

// alsoFound is for the same element found once more, with the mark and the IfPanics of that find, where one entry stands
// for all of them: the mark is what holds for every find, and one find that needs no panic is enough for the element to need
// none.
func (x *expanded) alsoFound(mark flowMark, ifPanics bool) {
	x.mark = x.mark.meet(mark)
	x.IfPanics = x.IfPanics && ifPanics
}

// expandElem translates an element of a callee summary using the actual
// arguments of the call.
func (s *state) expandElem(e Elem, argv []*sg.Value) []expanded {
	if e.Kind == Real {
		return []expanded{{E: e}}
	}
	if s.expandMemo != nil {
		if r, ok := s.expandMemo[e]; ok {
			return r
		}
	}
	r := s.expandParam(e, argv, false)
	if s.expandMemo != nil {
		s.expandMemo[e] = r
	}
	return r
}

// expandBuf is room for n expanded elements that live until the end of the application of the summary (the memo holds
// them): cut from one block that is used again for the next call, instead of made for each element.
func (s *state) expandBuf(n int) []expanded {
	if s.expandMemo == nil {
		return make([]expanded, 0, n)
	}
	used := len(s.expBuf)
	if cap(s.expBuf)-used < n {
		// the old block stays with what holds it; the next one is larger
		s.expBuf = make([]expanded, 0, max(n, 2*cap(s.expBuf), 256))
		used = 0
	}
	s.expBuf = s.expBuf[:used+n]
	return s.expBuf[used : used : used+n]
}

// elemSeen is a set of elements, each with the place of what was made of it in the list of the expansion: a list when
// it is small (most are), a map when it is not.
type elemSeen struct {
	list []Elem
	pos  []int
	m    map[Elem]int
}

const elemSeenList = 16

// elemSeenKeep is the largest map that is kept for the next expansion: clearing a map costs what it grew to, so one that
// a large expansion made is let go.
const elemSeenKeep = 4096

// newElemSeen makes the set for total elements. The map of a large one is the state's own, emptied here and used again by
// the next expansion (release gives it back); an expansion does not start another before it is done.
func (s *state) newElemSeen(total int) *elemSeen {
	if total <= elemSeenList {
		return &elemSeen{}
	}
	if s.seenMap == nil {
		s.seenMap = make(map[Elem]int, total)
	} else {
		clear(s.seenMap)
	}
	return &elemSeen{m: s.seenMap}
}

// release lets go of the map that newElemSeen lent when it grew too large to keep.
func (s *state) releaseElemSeen(q *elemSeen) {
	if len(q.m) > elemSeenKeep {
		s.seenMap = nil
	}
}

// at is the place of the element in the expansion, or -1.
func (q *elemSeen) at(e Elem) int {
	if q.m != nil {
		if i, ok := q.m[e]; ok {
			return i
		}
		return -1
	}
	for k, x := range q.list {
		if x == e {
			return q.pos[k]
		}
	}
	return -1
}

func (q *elemSeen) add(e Elem, at int) {
	if q.m != nil {
		q.m[e] = at
	} else if q.at(e) < 0 {
		q.list = append(q.list, e)
		q.pos = append(q.pos, at)
	}
}

// markedBy is what was found for the element e of a callee's summary, with the marks that e carries to whoever reads it in the
// caller: the character, the bare, and the whole. A source that a whole element finds forgets its type. A parameter's element
// keeps the whole mark for the caller's caller only when a field is said to be no source (Engine.fieldSaidNone): without
// such a row the mark does not decide whether the read of a field finds the source, and elements that are told apart by it
// only make the summaries larger and can lose the shape of what they hold. The sanitizer operations are not marks: they apply
// differently to a label and to a parameter.
func (s *state) markedBy(x, e Elem) Elem {
	x = x.WithChar(x.char || e.char)
	if e.whole && (x.Kind == Real || s.eng.fieldSaidNone) {
		x = x.WithWhole()
	}
	if e.bare {
		x = x.WithBare()
	}
	return x
}

// expandParam translates a symbolic element. keepAll: the same element found in several cells is not made
// one (the cells are told apart by the field that a sink reads: the same element may be in the field in
// one and beside it in another).
func (s *state) expandParam(e Elem, argv []*sg.Value, keepAll bool) []expanded {
	if e.Param == panicParam {
		return s.expandPanic(e) // what recover() returned (recover.go)
	}
	var locs []Loc
	if i, ok := resultIndex(e.Param); ok {
		// what the caller puts in the object the call returned (resultseed.go)
		if i >= len(s.resBind) {
			return nil
		}
		locs = []Loc{{s.resBind[i], ""}}
	} else {
		if e.Param < 0 || int(e.Param) >= len(argv) {
			return nil
		}
		locs = s.locs(argv[e.Param])
	}
	ep := e.Path()
	if s.isBoxed(int(e.Param)) {
		// both places: the interface holds the pointer's target below "/*" in Go; a language that
		// does not do so keeps it where the callee says
		boxed := make([]Loc, len(locs))
		for i, l := range locs {
			boxed[i] = Loc{l.Root, l.Path + "/*"}
		}
		locs = append(append([]Loc(nil), locs...), boxed...)
	}
	// the cells that are read: the parameter's own, and the storage that a cell below it shares with a variable of the caller (the clone
	// of an `Rc` that a struct holds in a field: what the caller wrote through the original is read through the field)
	reads := make([]Loc, 0, len(locs))
	for _, l := range locs {
		reads = append(reads, Loc{l.Root, l.Path + ep})
	}
	for _, l := range locs {
		reads = append(reads, s.aliasHeld(Loc{l.Root, l.Path + ep})...)
	}
	founds := make([][]found, len(reads), len(reads)+1)
	read := make([]int, len(reads), len(reads)+1) // the depth of the path that was read
	total := 0
	for i, l := range reads {
		founds[i] = s.collect(l)
		rp, _ := normPath(l.Path)
		read[i] = pathDepth(rp)
	}
	// what only a cut read finds comes last: where the same element is found by a whole path too, that one stays
	if cut := s.cutReads(reads, founds); len(cut) > 0 {
		founds = append(founds, cut)
		read = append(read, 0) // none of them holds the place that is read
	}
	for i := range founds {
		if e.bare {
			founds[i] = bareFounds(founds[i])
		}
		if s.order != nil && s.order.callAt != nil {
			founds[i] = s.unseenAtCall(founds[i], s.order.callAt) // a cell the closure captured (cellclosure.go)
		}
		total += len(founds[i])
	}
	if total == 0 {
		s.notePayloadEmpty(e, ep, locs)
		return nil
	}
	// What is made lives for the length of one call of a summary: it is made at
	// its size, not grown.
	out := s.expandBuf(total)
	// The same element found in several cells is one element: the first
	// reason stays (a cell keeps the first reason an element got into it).
	seen := s.newElemSeen(total)
	for fi, found := range founds {
		for i := range found {
			f := &found[i]
			enclosing := pathDepth(f.Cell.Path) < read[fi]
			if f.E.Kind == Real {
				for _, x := range applyCheck(e.checks(), f.E, s.eng.rules) {
					x = s.markedBy(x, e)
					if k := seen.at(x); k < 0 || keepAll {
						seen.add(x, len(out))
						out = append(out, expanded{E: x, From: f, Enclosing: enclosing, Rel: f.Rel, mark: s.markOf(*f), IfPanics: f.IfPanics, CutRead: fi >= len(reads)})
					} else {
						out[k].alsoFound(s.markOf(*f), f.IfPanics)
						s.dropOtherGuards(&out[k], f)
					}
				}
				continue
			}
			x := s.markedBy(f.E.withChecks(thenCheck(f.E.checks(), e.checks(), s.eng.rules)), e)
			if k := seen.at(x); k < 0 || keepAll {
				seen.add(x, len(out))
				out = append(out, expanded{E: x, From: f, Enclosing: enclosing, Rel: f.Rel, mark: s.markOf(*f), IfPanics: f.IfPanics, CutRead: fi >= len(reads)})
			} else {
				out[k].alsoFound(s.markOf(*f), f.IfPanics)
				s.dropOtherGuards(&out[k], f)
			}
		}
	}
	s.releaseElemSeen(seen)
	if s.eng.opts.PassStats {
		s.eng.expansions.Add(1)
		s.eng.mappedElems.Add(int64(len(out)))
	}
	return out
}

// dropOtherGuards is for an element that was found in a second cell (the first is kept, with its reason): when the chain
// of that cell has other guards, the guards of the chain that is kept do not describe the element. The same is done
// where an element comes to a cell with other guards (add).
func (s *state) dropOtherGuards(kept *expanded, f *found) {
	k := kept.From
	if kept.Unguarded || k == nil || (k.Cell == f.Cell && k.Orig == f.Orig) {
		return
	}
	og, oo := s.guardsOfChain(k.Cell, k.Orig)
	ng, no := s.guardsOfChain(f.Cell, f.Orig)
	if oo || no || !sameGuards(og, ng) {
		kept.Unguarded = true
	}
}
