package taint

import "github.com/yagihash/rivus/internal/sg"

// copyReturn is copyLocsGuarded for the hop of a return: it is made with the kind stepReturn, so that no reader of the
// path has to tell it from the text of its description.
func (s *state) copyReturn(src []Loc, dst []Loc, in *sg.Instr, gs []Guard) {
	if len(s.opaque) > 0 {
		s.carryOpaque(src, dst)
	}
	for _, d := range dst {
		for _, sl := range src {
			base := s.whyNote(in, "return", nil)
			if len(gs) > 0 {
				base = s.whyGuarded(in, "return", gs)
			}
			s.copyLoc(sl, d, func(f found) *why {
				w := base(f)
				w.kind = stepReturn
				return w
			})
		}
	}
}
