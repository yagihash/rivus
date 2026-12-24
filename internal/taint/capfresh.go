package taint

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// What a call says a closure value stands for (capOfCall) takes the place of what all the calls of the same function say only
// when the value can hold nothing but closures made for that call. Otherwise it may be, or hold, the closure of an earlier call,
// which writes the objects of that call: handsOnlyMade says what the function itself can hand back, and givenClosure what the
// arguments of the call bring.

type freshKey struct {
	fn *sg.Func
	i  int
}

// handsOnlyMade reports whether the i-th result of fn is always a closure that fn makes, or that a function of this kind
// that it calls makes, and whether no closure made on the way can capture one from outside (readsOutside): not a parameter,
// what is read from a parameter or a package variable, or what a call that is not read hands back or fills.
func (e *Engine) handsOnlyMade(fn *sg.Func, i int) bool {
	k := freshKey{fn, i}
	if r, ok := e.capFresh.Load(k); ok {
		return r.(bool)
	}
	r := !e.readsOutside(fn, map[*sg.Func]bool{}) && onlyMade(fn, i, map[freshKey]bool{})
	e.capFresh.Store(k, r)
	return r
}

// readsOutside reports whether fn, or a function that it calls statically and that has a body, can get hold of a value that
// is neither made here nor given by an argument: it reads a package variable or a variable it captured, it makes a call that
// is not read (callOutside: a getter or an option by a function value or an interface, a function with no body), or it makes a
// closure that can be given such a value later (takesIn). A closure that fn makes can capture or be given such a value, so
// the value of one call may hold the closure of another.
func (e *Engine) readsOutside(fn *sg.Func, seen map[*sg.Func]bool) bool {
	if seen[fn] {
		return false
	}
	seen[fn] = true
	used := usedValues(fn)
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op == ir.OpGlobalLoad {
				return true
			}
			for _, a := range in.Args {
				if a != nil && (a.Kind == sg.KGlobal || a.Kind == sg.KFreeVar) {
					return true
				}
			}
			if cl := e.madeClosure(in); cl != nil && e.takesIn(cl, true, map[*sg.Func]bool{}) {
				return true
			}
			follow, unread := callOutside(in, used)
			if unread || follow != nil && e.readsOutside(follow, seen) {
				return true
			}
		}
	}
	return false
}

// takesIn reports whether fn, which is a closure that a maker makes (closure) or a function that such a closure calls
// statically, can put a value from outside where the closures of its maker read it: a closure is given something that is not
// a scalar (the setter handed back beside the closure), or the body stores such a value, or makes a call that is not read.
func (e *Engine) takesIn(fn *sg.Func, closure bool, seen map[*sg.Func]bool) bool {
	if seen[fn] {
		return false
	}
	seen[fn] = true
	if closure && slices.ContainsFunc(fn.Params, mayCarry) {
		return true
	}
	used := usedValues(fn)
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			switch in.Op {
			case ir.OpStore, ir.OpFieldStore, ir.OpIndexStore, ir.OpGlobalStore:
				if len(in.Args) > 0 && mayCarry(in.Args[len(in.Args)-1]) {
					return true
				}
			}
			if cl := e.madeClosure(in); cl != nil && e.takesIn(cl, true, seen) {
				return true
			}
			follow, unread := callOutside(in, used)
			if unread || follow != nil && e.takesIn(follow, false, seen) {
				return true
			}
		}
	}
	return false
}

// madeClosure is the function of the closure that in makes, or nil.
func (e *Engine) madeClosure(in *sg.Instr) *sg.Func {
	if in.Op != ir.OpMakeClosure || in.IR == nil {
		return nil
	}
	return e.prog.ByID[string(in.IR.Func)]
}

// callOutside says what a call can bring into the function that makes it: follow is the static callee whose body says it,
// and unread is true when no body says it. A call that is given nothing but scalars and whose result is a scalar or not used
// (a probe, a log of a string) brings nothing, and nor does a builtin, which hands back only what its arguments hold.
func callOutside(in *sg.Instr, used map[*sg.Value]bool) (follow *sg.Func, unread bool) {
	if in.Op != ir.OpCall || in.Callee != nil && strings.HasPrefix(in.Callee.Symbol, "builtin.") {
		return nil, false
	}
	// a result that nothing reads (the value of a void call) is not looked at
	back := slices.ContainsFunc(in.Dsts, func(d *sg.Value) bool { return used[d] && mayCarry(d) })
	if !back && !slices.ContainsFunc(in.Args, mayCarry) {
		return nil, false
	}
	if in.Static != nil && len(in.Static.Blocks) > 0 {
		return in.Static, false
	}
	return nil, true
}

// usedValues are the values that an instruction of fn reads.
func usedValues(fn *sg.Func) map[*sg.Value]bool {
	used := map[*sg.Value]bool{}
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			for _, a := range in.Args {
				used[a] = true
			}
			for _, a := range in.Bindings {
				used[a] = true
			}
		}
	}
	return used
}

// mayCarry reports whether v may be, or hold, a function (it is not a scalar).
func mayCarry(v *sg.Value) bool {
	if v == nil {
		return false
	}
	switch v.Class {
	case ir.ClassBool, ir.ClassString, ir.ClassNumber:
		return false
	}
	return true
}

// onlyMade is handsOnlyMade without the memo. A result that is asked for again while it is being decided (a recursion) adds
// nothing of its own.
func onlyMade(fn *sg.Func, i int, asked map[freshKey]bool) bool {
	k := freshKey{fn, i}
	if asked[k] {
		return true
	}
	asked[k] = true
	var rets []*sg.Value
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op == sg.OpReturn && i < len(in.Args) {
				rets = append(rets, in.Args[i])
			}
		}
	}
	seen := map[*sg.Value]bool{}
	for len(rets) > 0 {
		v := rets[len(rets)-1]
		rets = rets[:len(rets)-1]
		if v == nil || seen[v] || v.Kind == sg.KConst || v.Kind == sg.KFunc {
			continue
		}
		seen[v] = true
		in := v.Instr
		switch {
		case in == nil:
			return false
		case in.Op == ir.OpMakeClosure:
		case in.Op == sg.OpPhi, in.Op == ir.OpCopy && in.IR != nil && !in.IR.View && len(in.Args) == 1,
			// a closure converted to a named function type is the same closure
			in.Op == ir.OpConvert && len(in.Args) == 1:
			rets = append(rets, in.Args...)
		case in.Op == ir.OpCall && in.Static != nil:
			if !onlyMade(in.Static, v.Index, asked) {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// givenClosure reports whether an argument of the call that wrote the value of r holds a closure of the same maker as the
// step seg: the value that the call hands back may then be, or hold, that one.
func (s *state) givenClosure(r Root, seg string) bool {
	if r.V == nil || r.V.Instr == nil {
		return false
	}
	label := "/" + capBaseOfSeg(seg)
	for _, a := range r.V.Instr.Args {
		if a == nil {
			continue
		}
		for _, l := range s.locs(a) {
			for _, f := range s.collect(l) {
				if strings.Contains(f.Cell.Path, label) {
					return true
				}
			}
		}
	}
	return false
}
