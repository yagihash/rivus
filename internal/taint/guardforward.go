package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// liftDispatch turns the guard of an interface call inside the callee of ci ("the value of parameter i has the type
// T") into a guard on the function that makes the call, when what it passes for parameter i is one of its own
// parameters, unchanged: it is the same value, so its caller decides the type, as it does for a call of the method
// written in this function. A value that may be another one (a φ of a branch, a load, the result of a call) is not a
// parameter in SSA form, and the guard stays on the call. So does it where the arguments are stand-ins for what code that is
// not read hands to a callback (callCtx.written): the callback may get another value than the one named, and lifting the guard
// onto the parameter would leave out flows that happen.
//
// The lifted guard has no position: two calls that pass the parameter on state one condition, which counts once
// against maxGuards.
func (s *state) liftDispatch(ci *callInfo, g Guard) (Guard, bool) {
	if !ci.written || g.Call != nil || g.disp == nil || g.disp.recv == "" || len(g.Params) != 1 || g.Params[0] >= len(ci.argv) {
		return Guard{}, false
	}
	arg := ci.argv[g.Params[0]]
	if arg.Kind != sg.KParam {
		return Guard{}, false
	}
	g.Func = s.eng.funcID(ci.fn)
	g.Params = []int{arg.Param}
	g.Cond = "the value of " + heldName(arg.Name, g.disp.field) + " has the type " + g.disp.recv
	g.fn, g.pos, g.block = ci.fn, ir.Pos{}, -1
	g.k = g.computeKey()
	return g, true
}
