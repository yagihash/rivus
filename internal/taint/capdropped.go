package taint

import (
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// The captured values that the closures of a Go dependency do not carry (capreturned.go) are said where the project
// gives such a value: a call of a function of a dependency with an argument that holds a value from a source, or from a
// parameter of the caller, at a parameter that reaches what such a closure captured, when the closure is stored,
// returned or passed on (a closure that is only called where it is made is applied there, and loses nothing). The note
// is one for each function of the dependency (engine_collect.go).
//
// Which parameters do is read from the form of the program alone (droppedCaps): a value made from a parameter (the
// result of a call that is given it, a composite value that holds it) counts as the parameter, and so does a parameter
// that is passed on, by a static call, to such a parameter of another function of a dependency. A call through an
// interface or a function value inside a dependency is not followed, and the note is not made for it.

const capDroppedDetail = "capture_unbound: what is passed to this function of a dependency is captured by a closure that the function stores, returns or passes on, and the closure does not carry it: the flows that go through it are not followed"

// droppedNote says capDroppedDetail for the call, when one of the functions it reaches drops a value that it is given.
func (s *state) droppedNote(cc *callCtx, fns []*sg.Func) {
	if s.eng.prog.HasEnv || s.inDep() || ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangGo {
		return
	}
	if k := cc.in.Callee.Kind; k != ir.CalleeStatic && k != ir.CalleeDynamic {
		return // the arguments of a call of a function value are not at the positions of the parameters
	}
	args := cc.argv()
	for _, fn := range fns {
		if !fn.Dep || !isGoDepFunc(fn.ID) || len(args) != len(fn.Params) {
			continue
		}
		mask := s.eng.droppedCaps()[fn.ID]
		for i, a := range args {
			if i < 64 && mask&(1<<i) != 0 && a != nil && s.holdsInput(a) {
				s.newNote(cc.in, KindDepthLimit, capDroppedDetail, s.eng.funcID(fn))
				break
			}
		}
	}
}

// holdsInput reports whether the value holds a value from a source or from a parameter of this function.
func (s *state) holdsInput(v *sg.Value) bool {
	return slices.ContainsFunc(s.flatten(s.locs(v)), func(f found) bool { return !isFuncElem(f.E) })
}

// droppedCaps are, by the ID of each function of the Go dependencies, the parameters (the bit of each, the first 64)
// whose values are captured by a closure that does not carry them.
func (e *Engine) droppedCaps() map[string]uint64 {
	e.droppedOnce.Do(func() {
		carried := e.returnedCaps().makes
		out := map[string]uint64{}
		origins := map[*sg.Func]*paramOrigins{}
		callers := map[string][]*sg.Func{}
		var work []*sg.Func
		for _, f := range e.prog.Funcs {
			if !f.Dep || !isGoDepFunc(f.ID) || len(f.Params) == 0 {
				continue
			}
			work = append(work, f)
			for _, b := range f.Blocks {
				for _, in := range b.Instrs {
					if in.Op == ir.OpCall && in.Callee != nil && in.Callee.Kind == ir.CalleeStatic && isGoDepFunc(string(in.Callee.Func)) {
						callers[string(in.Callee.Func)] = append(callers[string(in.Callee.Func)], f)
					}
				}
			}
		}
		for len(work) > 0 {
			f := work[len(work)-1]
			work = work[:len(work)-1]
			o := origins[f]
			if o == nil {
				o = &paramOrigins{f: f, use: useIndexOf(f), memo: map[*sg.Value]uint64{}}
				origins[f] = o
			}
			mask := out[f.ID]
			for _, b := range f.Blocks {
				for _, in := range b.Instrs {
					switch {
					case in.Op == ir.OpMakeClosure && len(in.Dsts) == 1 && escapes(o.use, in.Dsts[0]):
						c := carried[in]
						for i, a := range in.Args {
							if c == nil || !c[i] {
								mask |= o.of(a)
							}
						}
					case in.Op == ir.OpCall && in.Callee != nil && in.Callee.Kind == ir.CalleeStatic:
						to := out[string(in.Callee.Func)]
						for i, a := range in.Args {
							if i < 64 && to&(1<<i) != 0 {
								mask |= o.of(a)
							}
						}
					}
				}
			}
			if mask != out[f.ID] {
				out[f.ID] = mask
				work = append(work, callers[f.ID]...)
			}
		}
		e.dropped = out
	})
	return e.dropped
}

// escapes reports whether the closure v is used otherwise than by calling it where it is: stored, returned, or passed to
// a call that is not of the standard library (which calls it where it is given: its rows say so).
func escapes(use map[*sg.Value][]*sg.Instr, v *sg.Value) bool {
	seen := map[*sg.Value]bool{}
	work := []*sg.Value{v}
	for len(work) > 0 {
		x := work[len(work)-1]
		work = work[:len(work)-1]
		if seen[x] {
			continue
		}
		seen[x] = true
		for _, u := range use[x] {
			switch u.Op {
			case sg.OpPhi, ir.OpCopy, ir.OpConvert:
				work = append(work, u.Dsts...)
			case sg.OpReturn, ir.OpStore, ir.OpFieldStore, ir.OpIndexStore, ir.OpGlobalStore, ir.OpMakeClosure, ir.OpUnsupported:
				return true
			case ir.OpCall:
				c := u.Callee
				if c == nil || c.Kind == ir.CalleeStatic && isGoStdFunc(string(c.Func)) {
					continue
				}
				if c.Kind != ir.CalleeValue || slices.Index(u.Args[1:], x) >= 0 {
					return true
				}
			}
		}
	}
	return false
}

// paramOrigins says which parameters of f each value of f is made from.
type paramOrigins struct {
	f    *sg.Func
	use  map[*sg.Value][]*sg.Instr
	memo map[*sg.Value]uint64
}

// of is the parameters that v is, or is made from: the operands of the instruction that made it, and for a variable,
// what is stored in it or in a part of it. Only the answer for the value asked about is kept: the answer for a value
// on a cycle (a φ of a loop) is not whole until the walk ends.
func (o *paramOrigins) of(v *sg.Value) uint64 {
	seen := map[*sg.Value]bool{}
	var walk func(*sg.Value) uint64
	walk = func(v *sg.Value) uint64 {
		if v == nil || seen[v] {
			return 0
		}
		seen[v] = true
		if v.Kind == sg.KParam {
			if v.Func == o.f && v.Param < 64 {
				return 1 << v.Param
			}
			return 0
		}
		var m uint64
		if in := v.Instr; in != nil {
			for _, a := range in.Args {
				m |= walk(a)
			}
			if in.Op == ir.OpAlloc {
				for _, u := range o.use[v] {
					switch {
					case (u.Op == ir.OpStore || u.Op == ir.OpFieldStore || u.Op == ir.OpIndexStore) && u.Args[0] == v:
						m |= walk(u.Args[len(u.Args)-1])
					case u.Op == ir.OpAddrOf && len(u.Dsts) == 1:
						for _, w := range o.use[u.Dsts[0]] {
							if w.Op == ir.OpStore && w.Args[0] == u.Dsts[0] {
								m |= walk(w.Args[len(w.Args)-1])
							}
						}
					}
				}
			}
		}
		return m
	}
	if m, ok := o.memo[v]; ok {
		return m
	}
	m := walk(v)
	o.memo[v] = m
	return m
}
