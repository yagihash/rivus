package taint

import "github.com/yagihash/rivus/internal/ir"

// EXPERIMENT (measurement only): like unmodeled, but the arguments (not the called value) reach the result with their paths kept.
func (s *state) unmodeledKeepPath(cc *callCtx, note *Uncertainty) {
	if cc.recv != nil {
		note.Recv = &Operand{Type: cc.recv.Type, Class: cc.recv.Class}
	}
	note.Operands = nil
	for _, a := range cc.args {
		if a == nil {
			note.Operands = append(note.Operands, Operand{})
			continue
		}
		note.Operands = append(note.Operands, Operand{Type: a.Type, Class: a.Class})
	}
	s.noteOpaque(cc)
	var dst []Loc
	for i, r := range cc.roots {
		if i < len(cc.in.Dsts) && cc.in.Dsts[i].Class == ir.ClassBool {
			continue
		}
		dst = append(dst, Loc{r, ""})
	}
	s.copyLocsNoted(valuesLocs(s, cc.argv()), dst, "call "+orUnknown(cc.sym)+" (unmodeled, paths kept)", cc.in, note)
}
