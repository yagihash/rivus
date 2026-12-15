package valuecalls

import (
	"sort"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/irssa"
)

// A function that returns a closure (`fn wrap_fn(f: F) -> impl Fn(String) -> String { move |s| f(s) }`) makes one function for all its
// calls: the call `f(s)` in it is the same call for every closure that was given to `wrap_fn`, and what it calls is what the
// environment holds, which the call that made the environment gave (`g = wrap_fn(quiet)`, `g2 = wrap_fn(loud)`: the same
// `closure#0`, two environments). The extractor and the walk of origins tell values, not environments.
//
// The candidates of such a call are told apart by the caller instead: the call inside the closure says, for each candidate, the
// field of the environment that it came through (ir.Callee.CandEnv); the call of the closure (`g(a)`) says, for each of those
// fields, which functions the call that made the environment gave (ir.Callee.EnvGiven); and the analysis leaves out the flows
// through a candidate that the caller's environment did not hold (taint, paramGuards). It is a context on the field of the
// environment, and only where the caller's receiver is followed to the calls that made it: a receiver that is not (it escapes, it is
// a parameter, a φ) says nothing, and every candidate stays, as it did before.

// envSource says where the field of the environment of a closure gets its value: the function that makes the environment stores it
// from its parameter param, and no other function stores to the field.
type envSource struct {
	maker ir.FuncID
	param int
}

// receiverEnvField is the field of its own environment (the first parameter of a closure) that the receiver of the call at (b, i)
// of the closure fn is: `(self.f)(x)`, as the address of the field or as its value.
func receiverEnvField(fn *ir.Func, form *irssa.Form, b, i int) (string, bool) {
	ref := form.Operand(b, i, 0)
	for step := 0; step < 8; step++ {
		in := envInstr(fn, ref)
		if in == nil {
			return "", false
		}
		switch in.Op {
		case ir.OpCopy:
			if in.View || len(in.Args) != 1 {
				return "", false
			}
			ref = form.Operand(ref.Block, ref.Index, 0)
		case ir.OpAddrOf:
			if len(in.Path) != 1 || in.Path[0].Kind != ir.StepField || in.Global != "" || len(in.Args) != 1 {
				return "", false
			}
			return in.Path[0].Field, isParamZero(fn, form, form.Operand(ref.Block, ref.Index, 0))
		case ir.OpFieldLoad:
			if len(in.Args) != 1 {
				return "", false
			}
			return in.Field, isParamZero(fn, form, form.Operand(ref.Block, ref.Index, 0))
		default:
			return "", false
		}
	}
	return "", false
}

func envInstr(fn *ir.Func, ref irssa.Ref) *ir.Instr {
	if ref.Kind != irssa.RefInstr || ref.Block < 0 || ref.Block >= len(fn.Blocks) || ref.Index < 0 || ref.Index >= len(fn.Blocks[ref.Block].Instrs) {
		return nil
	}
	return &fn.Blocks[ref.Block].Instrs[ref.Index]
}

// isParamZero: the value is the first parameter of fn (through copies).
func isParamZero(fn *ir.Func, form *irssa.Form, ref irssa.Ref) bool {
	k, ok := directParam(fn, form, ref)
	return ok && k == 0
}

// directParam is the parameter of fn that the value is, through copies and conversions only.
func directParam(fn *ir.Func, form *irssa.Form, ref irssa.Ref) (int, bool) {
	for step := 0; step < 8; step++ {
		in := envInstr(fn, ref)
		if in == nil {
			return 0, false
		}
		switch in.Op {
		case ir.OpParam:
			return in.Index, in.Index < declared(fn)
		case ir.OpCopy, ir.OpConvert:
			if (in.Op == ir.OpCopy && in.View) || len(in.Args) != 1 {
				return 0, false
			}
			ref = form.Operand(ref.Block, ref.Index, 0)
		default:
			return 0, false
		}
	}
	return 0, false
}

// isStaticFnCall: a call of a closure whose function the extractor named (a closure that a generic function returned).
func isStaticFnCall(c *ir.Callee) bool {
	if c == nil || c.Kind != ir.CalleeStatic || !ir.IsClosureID(string(c.Func)) {
		return false
	}
	switch c.Symbol {
	case "std::ops::Fn::call", "std::ops::FnMut::call_mut", "std::ops::FnOnce::call_once":
		return true
	}
	return false
}

// envSourceOf says where a field of the environment of a closure gets its value, when every store to it is in one function (that
// makes the closure) and takes the value from the same parameter of it, and nothing writes to the field through its address.
func (n *narrower) envSourceOf(field string) (envSource, bool) {
	fi := n.fieldInfo(field, "")
	if fi.mutated || len(fi.stores) == 0 {
		return envSource{}, false
	}
	var src envSource
	for k, s := range fi.stores {
		sfn := n.r.fn(s.ref)
		form := n.r.form(sfn)
		if form == nil || ir.IsClosureID(string(sfn.ID)) {
			return envSource{}, false
		}
		p, ok := directParam(sfn, form, form.Operand(s.b, s.i, 1))
		if !ok {
			return envSource{}, false
		}
		if k == 0 {
			src = envSource{maker: sfn.ID, param: p}
		} else if src.maker != sfn.ID || src.param != p {
			return envSource{}, false
		}
	}
	return src, true
}

// fillEnvGiven writes, on every call of a closure that has candidates told apart by its environment, the functions that the call
// that made the receiver's environment gave.
func (n *narrower) fillEnvGiven() {
	ids := make([]string, 0, len(n.envs))
	for id := range n.envs {
		ids = append(ids, string(id))
	}
	sort.Strings(ids)
	for _, id := range ids {
		for _, c := range n.r.callersOf(ir.FuncID(id)) {
			fn := n.r.fn(c.ref)
			in := &fn.Blocks[c.b].Instrs[c.i]
			if in.Callee == nil || in.Callee.Kind != ir.CalleeStatic || in.Callee.Func != ir.FuncID(id) || len(in.Args) == 0 {
				continue
			}
			form := n.r.form(fn)
			if form == nil {
				continue
			}
			changed := false
			for field, src := range n.envs[ir.FuncID(id)] {
				given, ok := n.envGiven(fn, form, &c, src)
				if !ok {
					continue
				}
				if in.Callee.EnvGiven == nil {
					in.Callee.EnvGiven = map[string][]ir.FuncID{}
				}
				in.Callee.EnvGiven[field] = given
				changed = true
			}
			if changed {
				ir.Update(n.r.src, c.ref, fn, c.b, c.i)
			}
		}
	}
}

// envGiven are the functions that the calls which made the receiver of the call c gave as the parameter of the maker: the receiver is
// followed (through the cell that holds it) to the results of calls of the maker, and the argument of each is followed to the
// functions it may be. Nothing is told when any part of it cannot be followed to the end.
func (n *narrower) envGiven(fn *ir.Func, form *irssa.Form, c *callSite, src envSource) ([]ir.FuncID, bool) {
	ref := form.Operand(c.b, c.i, 0)
	for step := 0; step < 8; step++ {
		in := envInstr(fn, ref)
		if in == nil {
			return nil, false
		}
		if in.Op == ir.OpCopy && !in.View && len(in.Args) == 1 {
			ref = form.Operand(ref.Block, ref.Index, 0)
			continue
		}
		break
	}
	in := envInstr(fn, ref)
	if in == nil {
		return nil, false
	}
	var makers []irssa.Ref
	switch {
	case in.Op == ir.OpAlloc:
		// the closure that the call returned was stored to the variable that holds it
		n.staticFnCall = true
		vals, _, ok := n.aliasUses(fn, form, ref, true)
		n.staticFnCall = false
		if !ok || len(vals) == 0 {
			return nil, false
		}
		makers = vals
	case in.Op == ir.OpCall:
		makers = []irssa.Ref{ref}
	default:
		return nil, false
	}
	seen := map[ir.FuncID]bool{}
	for _, m := range makers {
		mi := envInstr(fn, m)
		if mi == nil || mi.Op != ir.OpCall || mi.Callee == nil || mi.Callee.Kind != ir.CalleeStatic || mi.Callee.Func != src.maker || src.param >= len(mi.Args) {
			return nil, false
		}
		t := &trace{n: n, found: map[ir.FuncID]bool{}, seen: map[narrowSeen]bool{}, home: fn, cur: -1, via: map[ir.FuncID]int{}}
		t.origins(fn, form.Operand(m.Block, m.Index, src.param), 0)
		if t.fail != "" || len(t.found) > ir.NarrowOriginMost {
			return nil, false
		}
		for id := range t.found {
			seen[id] = true
		}
	}
	out := make([]ir.FuncID, 0, len(seen))
	for id := range seen {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out, len(out) > 0
}
