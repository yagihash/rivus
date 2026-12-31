package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// noteUncalled says, where a member of a dynamic value is read or written, that the getters (setters) of its name are more
// than rivus calls (ir.Instr.Uncalled): the field of the name is followed, and what they do is not.
func (s *state) noteUncalled(in *sg.Instr) {
	if in.IR == nil || in.IR.Uncalled == 0 {
		return
	}
	kind, limit := "getter", limitGetters
	if in.Op == ir.OpFieldStore {
		kind, limit = "setter", limitSetters
	}
	n := s.newNote(in, KindDepthLimit, "candidate_limit: the member "+in.IR.Field+" of this dynamic value may be any of "+itoa(in.IR.Uncalled)+
		" "+kind+"s, more than the "+itoa(ir.ValueEnumerateMost)+" that rivus keeps; none of them is called, and only the field of that name is followed (rivus' limit, not the code's)", "")
	s.keepDepLimit(n, limit, in.IR.Uncalled)
}
