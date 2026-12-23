package taint

import (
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
// what is read from a parameter or a package variable, or what a call that is not read hands back.
func (e *Engine) handsOnlyMade(fn *sg.Func, i int) bool {
	k := freshKey{fn, i}
	if r, ok := e.capFresh.Load(k); ok {
		return r.(bool)
	}
	r := !readsOutside(fn, map[*sg.Func]bool{}) && onlyMade(fn, i, map[freshKey]bool{})
	e.capFresh.Store(k, r)
	return r
}

// readsOutside reports whether fn, or a function that it calls statically and that has a body, can get hold of a value that
// is neither made here nor given by an argument: it reads a package variable or a variable it captured, or it makes a call
// that is not read (a getter by a function value or an interface, a function with no body) with a result that may be, or hold,
// a function. A closure that fn makes can capture such a value, so the value of one call may hold the closure of another.
func readsOutside(fn *sg.Func, seen map[*sg.Func]bool) bool {
	if seen[fn] {
		return false
	}
	seen[fn] = true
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
			// a builtin hands back nothing but what its arguments hold
			if in.Op != ir.OpCall || in.Callee != nil && strings.HasPrefix(in.Callee.Symbol, "builtin.") {
				continue
			}
			if in.Static != nil && len(in.Static.Blocks) > 0 {
				if readsOutside(in.Static, seen) {
					return true
				}
				continue
			}
			for _, d := range in.Dsts {
				switch d.Class {
				case ir.ClassBool, ir.ClassString, ir.ClassNumber:
				default:
					return true
				}
			}
		}
	}
	return false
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
