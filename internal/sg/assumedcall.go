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
