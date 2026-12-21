package sg

import "github.com/yagihash/rivus/internal/ir"

// SetAssumedCall says that the taint analysis applied the closure that the make_closure instruction makes where it is made, as if
// it were called there (internal/taint, AssumedCalls). It is for the graph that is written after the analysis; the analysis does not
// read it.
func (p *Program) SetAssumedCall(in *Instr, closure string) {
	if in.Op == ir.OpMakeClosure {
		in.AssumedCallee = ir.FuncID(closure)
	}
}

// SetAppliedBy says that the taint analysis applied the closure that the make_closure instruction makes at these calls (the calls
// of function values that bind what it captured, or that it is passed to): internal/taint, AppliedBy. It is for the graph that is
// written after the analysis; the analysis does not read it.
func (p *Program) SetAppliedBy(mk *Instr, calls []*Instr) {
	if mk.Op == ir.OpMakeClosure {
		mk.AppliedBy = calls
	}
}
