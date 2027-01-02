package taint

import (
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A method value (`x.out.Put` handed on) is a wrapper that calls the method on the value it bound. The guard of that
// call speaks of the bound value (dispatchSpec.captured). Where the wrapper is called through a parameter, the guard is
// stated on that parameter (dispatchSpec.boundBy), and a caller that makes the method value there reads the type from
// what it binds: a parameter or a field of one, which its own caller decides, or a field of an object it made, which
// objectWalk reads (fieldvalues.go).

// bindsReceiver says whether recv is the value that the method value fn binds. No other captured value is taken: a
// closure may hold a variable that is written after it is made.
func bindsReceiver(fn *sg.Func, recv *sg.Value) bool {
	return recv.Kind == sg.KFreeVar && ir.IsMethodWrapper(ir.FuncID(fn.ID))
}

// boundByCalled says whether v, an argument of the method value fn at this call, is what the value that is called bound:
// the call is of the make_closure itself, or of a copy of it. A value that only may be it (two tear-offs merged, one kept from an earlier
// call) is called with the binding of one of them (CandidateBindings), and another one runs with another receiver.
func (ci *callInfo) boundByCalled(fn *sg.Func, v *sg.Value) bool {
	if ci.instr.Callee == nil || ci.instr.Callee.Kind != ir.CalleeValue || len(ci.instr.Args) == 0 {
		return false
	}
	called := throughCopies(ci.instr.Args[0])
	return called.Kind == sg.KResult && called.Instr != nil && called.Instr.Op == ir.OpMakeClosure &&
		string(called.Instr.IR.Func) == fn.ID && slices.Contains(called.Instr.Args, v)
}

// boundValue is the value that v binds, when v is the method value of the guard's wrapper, made where the walk sees it.
func (d *dispatchSpec) boundValue(v *sg.Value) (*sg.Value, bool) {
	if v.Kind != sg.KResult || v.Instr == nil || v.Instr.Op != ir.OpMakeClosure || string(v.Instr.IR.Func) != d.boundBy ||
		d.bound >= len(v.Instr.Args) {
		return nil, false
	}
	return v.Instr.Args[d.bound], true
}

// liftedSpec is the parameter of the caller of ci that the guard g of its callee speaks of, and what it says about it.
func (ci *callInfo) liftedSpec(g Guard) (*sg.Value, *dispatchSpec, bool) {
	p := g.Params[0]
	d := *g.disp
	// The wrapper is called through a parameter: the values it bound are not at hand here, the parameter holds them.
	if d.captured && ci.instr.Callee != nil && ci.instr.Callee.Kind == ir.CalleeValue && len(ci.instr.Args) > 0 {
		if called := ci.instr.Args[0]; called.Kind == sg.KParam {
			d.captured, d.boundBy, d.bound = false, g.fn.ID, p-len(g.fn.Params)
			return called, &d, true
		}
	}
	if p >= len(ci.argv) {
		return nil, nil, false
	}
	arg := ci.argv[p]
	if d.boundBy != "" {
		if v, ok := d.boundValue(arg); ok {
			d.boundBy, d.bound = "", 0
			param, field, ok := receiverParam(ci.fn, v)
			d.field = field
			return param, &d, ok
		}
	}
	if d.captured {
		if !ci.boundByCalled(g.fn, arg) {
			return nil, nil, false
		}
		d.captured = false
		param, field, ok := receiverParam(ci.fn, arg)
		d.field = field
		return param, &d, ok
	}
	return arg, &d, arg.Kind == sg.KParam
}

// boundExcludes says whether the value v, which a method value binds, cannot take the way of d: its type is told, or it
// is read from a field of an object whose stores are all seen.
func (ci *callInfo) boundExcludes(d *dispatchSpec, v *sg.Value) bool {
	if d.excludes(ci.built.of(v)) {
		return true
	}
	if v.Kind != sg.KResult || v.Instr == nil || v.Instr.Op != ir.OpFieldLoad || !decidesByFields(ci.fn) {
		return false
	}
	held := *d
	held.field = v.Instr.IR.Field
	return ci.heldExcludes(&held, v.Instr.Args[0])
}

// cond is the condition of a lifted guard on the parameter name.
func (d *dispatchSpec) cond(name string) string {
	switch {
	case d.boundBy != "":
		return "the value bound by the method value given as " + name + " has the type " + d.recv
	case d.fnID != "":
		return "the function held as " + heldName(name, d.field) + " is " + d.fnID
	}
	return "the value of " + heldName(name, d.field) + " has the type " + d.recv
}

// spare says whether the guard only narrows the candidates of a call: it takes the room that the other guards leave
// (capGuards).
func (d *dispatchSpec) spare() bool { return d.field != "" || d.captured || d.boundBy != "" }
