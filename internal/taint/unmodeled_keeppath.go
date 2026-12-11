package taint

import "github.com/yagihash/rivus/internal/ir"

// unmodeledKeepPath is unmodeled for a call of a function value whose cell gave candidates (applyFuncCells): the summaries of the
// candidates are applied already, and what the call does for a value that is not among them is that what goes in comes out at
// the same path. The whole of the arguments is not taken to the result (that is what unmodeled does), because a function value
// that a field holds, called on the result of the call before, would take `name` to `tag` of the record. A function that is not
// in the cell and moves a field to another is not followed (the call keeps its unresolved_callee note).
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
