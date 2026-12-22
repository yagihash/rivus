package taint

import "github.com/yagihash/rivus/internal/sg"

// copyReturn is copyLocsGuarded for the hop of a return: it is made with the kind stepReturn, so that no reader of the
// path has to tell it from the text of its description.
func (s *state) copyReturn(src []Loc, dst []Loc, in *sg.Instr, gs []Guard) {
	if len(s.opaque) > 0 {
		s.carryOpaque(src, dst)
	}
	// The reason is made once for all the pairs: it depends on neither side.
	var base func(f found) *why
	if len(gs) > 0 {
		base = s.whyGuarded(in, "return", gs)
	} else {
		base = s.whyNote(in, "return", nil)
	}
	hop := func(f found) *why {
		w := base(f)
		w.kind = stepReturn
		return w
	}
	for _, d := range dst {
		for _, sl := range src {
			s.copyLoc(sl, d, hop)
		}
	}
}
