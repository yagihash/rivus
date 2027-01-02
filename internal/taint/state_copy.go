package taint

import (
	"github.com/yagihash/rivus/internal/sg"
)

// copyLoc copies the structure below src to dst.
func (s *state) copyLoc(src, dst Loc, w func(f found) *why) {
	s.copyLocParams(src, dst, w, true)
}

// copyLocParams is copyLoc that says whether the symbolic elements of parameters are copied. A flow that keeps the shape of an element
// leaves them out (withParams false): it gives them to the root of the result instead, because the caller's cells below a view of the
// parameter are not known here.
func (s *state) copyLocParams(src, dst Loc, w func(f found) *why, withParams bool) {
	s.copyLocFiltered(src, dst, w, withParams, nil)
}

// copyLocFiltered is copyLocParams that leaves out what skip says of the path of the cell it was found in (nil: nothing).
func (s *state) copyLocFiltered(src, dst Loc, w func(f found) *why, withParams bool, skip func(f found) bool) {
	s.copyLocSkipping(src, dst, w, withParams, skip, skip != nil)
}

// copyLocSkipping is copyLocFiltered that says whether what it copies was read by a key (mapCell: the hop's note says the
// cell is not the union of the elements).
func (s *state) copyLocSkipping(src, dst Loc, w func(f found) *why, withParams bool, skip func(f found) bool, mapCell bool) {
	at := placeBelow{dst: dst}
	read := s.answerOf(src)
	once := s.onceFor(read)
	for i, f := range read.found {
		if skip != nil && skip(f) {
			continue
		}
		if s.order != nil && s.unseenAtRead(f, src.Path) {
			continue
		}
		marked, isMarked := s.seedReadOf(src, f)
		if isMarked && marked.note == nil {
			continue
		}
		if !withParams && f.E.Kind == Param {
			continue
		}
		if s.copyAnyType {
			f.E = f.E.anyType()
		}
		if s.inBox && f.E.Kind == Param && !pathHasPrefix(f.Cell.Path, src.Path) {
			continue // not in the box: what a parameter that was thrown as it is holds is not "/*" of it
		}
		rel := f.Rel
		if s.shifted {
			if s.shiftKey != "" {
				rel = withKeyCell(rel, s.shiftKey)
			} else {
				rel = shiftIdx(rel, s.shiftAt)
			}
		}
		dl, dp := at.place(s, rel)
		again, mark := once.again(i, dp)
		if again {
			continue
		}
		f.E = s.carried(f)
		if s.plainExistsAt(dp, f.E, ref{f.Cell, f.Orig}, true, s.markOf(f)) {
			mark.done()
			continue
		}
		note := s.withContainerNote
		if mapCell {
			note = s.withMapCellNote // a map read by a key (readCell): the cell of that key is not the union of the elements
		}
		hop := w(f)
		if isMarked {
			hop.setNotes(appendNote(hop.notes(), marked.note))
		}
		s.add(dl, f.E, s.markSeq(note(hop, src.Path, f.Cell.Path, dl.Path), src.Root, dl.Root))
		mark.done()
	}
}

// copyLocs copies from every source location to every destination.
func (s *state) copyLocs(src []Loc, dst []Loc, kind string, in *sg.Instr) {
	s.copyLocsNoted(src, dst, kind, in, nil)
}

// copyLocsNoted is copyLocs with an uncertainty attached to the hop.
func (s *state) copyLocsNoted(src []Loc, dst []Loc, kind string, in *sg.Instr, note *Uncertainty) {
	s.copyLocsTold(src, dst, kind, in, note, nil)
}

// copyLocsTold is copyLocsNoted where the hops to the destinations of told have the pointer_alias note that only tells.
func (s *state) copyLocsTold(src []Loc, dst []Loc, kind string, in *sg.Instr, note *Uncertainty, told map[Loc]bool) {
	if len(s.opaque) > 0 {
		s.carryOpaque(src, dst)
	}
	for _, d := range dst {
		for _, sl := range src {
			hop := s.whyNote(in, kind, note)
			if told[d] {
				plain := hop
				hop = func(f found) *why { return s.withToldAliasNote(plain(f), in.Pos) }
			}
			s.copyLoc(sl, d, hop)
		}
	}
}

// copyLocsKeepingShape is copyLocs whose hops are plain copies for flatCauseOf, where their step alone would not be.
func (s *state) copyLocsKeepingShape(src []Loc, dst []Loc, kind string, in *sg.Instr, note *Uncertainty) {
	if len(s.opaque) > 0 {
		s.carryOpaque(src, dst)
	}
	base := s.whyNote(in, kind, note)
	hop := func(f found) *why {
		w := base(f)
		w.mk().keepsShape = true
		return w
	}
	for _, d := range dst {
		for _, sl := range src {
			s.copyLoc(sl, d, hop)
		}
	}
}

// flatten collects everything below the locations, ignoring structure.
func (s *state) flatten(locs []Loc) []found {
	var out []found
	for _, l := range locs {
		out = append(out, dropCaps(s.collect(l))...)
	}
	return out
}

// put adds the found elements to the destination, collapsed.
func (s *state) put(dst Loc, fs []found, w func(f found) *why) {
	for _, f := range fs {
		f.E = s.carried(f).WithWhole()
		if s.plainExists(dst, f.E, ref{f.Cell, f.Orig}, true, s.markOf(f)) {
			continue
		}
		s.add(dst, f.E, s.withContainerNote(w(f), "", f.Cell.Path, dst.Path))
	}
}

// copyLocsGuarded copies like copyLocs and records the guards of the hop.
func (s *state) copyLocsGuarded(src []Loc, dst []Loc, kind string, in *sg.Instr, gs []Guard) {
	if len(gs) == 0 {
		s.copyLocs(src, dst, kind, in)
		return
	}
	for _, d := range dst {
		for _, sl := range src {
			s.copyLoc(sl, d, s.whyGuarded(in, kind, gs))
		}
	}
}
