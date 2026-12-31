package taint

import "github.com/yagihash/rivus/internal/ir"

// applySummary makes the reason of an element before add can tell whether any cell takes it, and most cells have the
// element already: a reason that none keeps gives its memory to the next one. A cell keeps a reason only through
// keepHop, which marks it, so that the memory of a kept one is never used again.
type spareHops struct {
	hop  *whyRef
	rare *whyRare
}

// newHop is newWhyFrom in the memory of the reason that was released last, if any.
func (s *state) newHop(desc string, l Loc, e Elem) *whyRef {
	x := s.spare.hop
	if x == nil {
		x = &whyRef{}
	}
	s.spare.hop = nil
	x.r = ref{l, e}
	x.w = why{fn: s.fn, desc: desc, from: &x.r}
	return x
}

// ownRare gives the hop, which is about to have something that few hops have, its own place for it.
func (s *state) ownRare(w *why) {
	if w.rare == nil && s.spare.rare != nil {
		w.rare, s.spare.rare = s.spare.rare, nil
	}
}

// release takes back the memory of a hop of newHop if no cell kept it, or a copy of it (which points into the same
// memory).
func (s *state) release(x *whyRef) {
	if x.w.kept {
		return
	}
	// a rare that is not shared is of this hop alone: a copy makes its own (copyRare)
	if r := x.w.rare; r != nil && !r.shared {
		*r = whyRare{}
		s.spare.rare = r
	}
	s.spare.hop = x
}

// aliasHop is a hop with a pointer_alias note: the copy is made when a cell first keeps it, and the cells after that
// share it.
type aliasHop struct {
	plain *why
	told  bool // the note only tells the reader (withToldAliasNote)
	pos   ir.Pos
	made  *why
}

func (s *state) makeAlias(a *aliasHop) *why {
	if a.made == nil {
		if a.told {
			a.made = s.withToldAliasNote(a.plain, a.pos)
		} else {
			a.made = s.withAliasNote(a.plain, a.pos)
		}
	}
	return a.made
}

// writeHops are the reasons that the destinations of one write of a callee take: plain, and the copies of it with the
// alias note, for a destination of a mirror (mirrored) and for one that is only told to the reader (told).
type writeHops struct {
	plain          *why
	mirrored, told aliasHop
}

func writeHopsOf(w *why, pos ir.Pos) writeHops {
	return writeHops{plain: w, mirrored: aliasHop{plain: w, pos: pos}, told: aliasHop{plain: w, told: true, pos: pos}}
}

// elemWriteHops are writeHopsOf for the destinations reached through an element that a call returned: a copy of w with the
// note of a container (withContainerNote). w is not changed, and the copy has its own origin: a cell that keeps it does
// not mark w, whose memory release may then give to the next hop.
func (s *state) elemWriteHops(w *why, pos ir.Pos) writeHops {
	c := *w
	c.rare = w.copyRare()
	if w.from != nil {
		from := *w.from
		c.from = &from
	}
	return writeHopsOf(s.withContainerNote(&c, "/[]", "", ""), pos)
}

// keepHop is the reason that a cell which takes w keeps: w, or with a its copy with the note.
func (s *state) keepHop(w *why, a *aliasHop) *why {
	if a == nil {
		w.kept = true
		return w
	}
	a.plain.kept = true
	return s.makeAlias(a)
}
