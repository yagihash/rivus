package taint

import "github.com/yagihash/rivus/internal/sg"

// Where a row describes a call, which bodies say what the call does besides it is decided here. The join of the bodies
// (callBody, the candidates of a function value) and the skip of the moves of a row that `read_anyway` names
// (applyModel) both ask it: where the two disagreed, a flow was lost from both.

// readsBody says whether the body of fn is read at a call whose rows are those of sym: the project's own, and a
// dependency's where read_anyway keeps the row (every function of the program has a body).
func (s *state) readsBody(sym string, fn *sg.Func) bool {
	return fn != nil && (!fn.Dep || s.eng.rules.KeepsBody(sym))
}

// bodiesRead are the callees whose bodies are read (readsBody), in a list of its own.
func (s *state) bodiesRead(sym string, fns []callee) []callee {
	var out []callee
	for _, c := range fns {
		if s.readsBody(sym, c.fn) {
			out = append(out, c)
		}
	}
	return out
}

// calledFns are the functions that cc is a call of: the one it is seen as a call of (a candidate of a function value, an
// implementation of a method, a function given to a callee), else every callee of the instruction.
func (s *state) calledFns(cc *callCtx) []callee {
	if cc.only != nil {
		return []callee{*cc.only}
	}
	fns, _ := s.callees(cc.in)
	return fns
}
