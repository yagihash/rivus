package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// The value of a Go panic, to the recover() that receives it.
//
// panic(v) is a throw (and so is what a model says a function panics with, thrownDests): v goes to the slot of what the function throws (excRoot), and what a call throws goes to the
// caller's slot (OutThrow), as for an exception. A Go program has no handler that reads the slot (no exception_value):
// recover() does, and only in a function that a defer statement calls (the Go spec: recover returns nil when it is not
// called directly by a deferred function). So recover() gives a symbolic element of its own, panicParam, as a parameter
// gives its own: "the panic of the frame that defers this function". Where the summary of the function is applied:
//   - at a deferred call (ir.Instr.Defer), the element is what the caller throws: its slot, which holds its own panics and
//     those that its calls let up (the closure deferred in a function that panics, or calls a function that does);
//   - in a wrapper that go/ssa makes ($bound, $thunk: the runtime lets recover through them), the element is passed on as
//     the wrapper's own;
//   - anywhere else (a plain call, a go statement, a closure applied where it is made), the element is nothing: there
//     recover() returns nil (the indirect recover).
//
// A panic of another goroutine is not the caller's: what a go statement's call throws does not go to the slot.

// panicParam is the index of the symbolic element that recover() gives (a parameter has 0, 1, ...; expandParam
// translates no other negative index).
const panicParam = -3

// panicBind says what the element of panicParam is at the call whose summary is applied.
type panicBind uint8

const (
	panicNil   panicBind = iota // recover() returns nil there
	panicFrame                  // a deferred call: what the caller throws
	panicPass                   // the caller is a wrapper: its own panicParam
)

// recoverIndex is what the program says of recover() (made once).
type recoverIndex struct {
	// follow: a function of the code being analysed calls recover(): the values that Go panics throw are followed. In a
	// program that has no recover() no one reads them (a Go panic has no handler but recover).
	follow bool
	// unseen are the functions that call recover() and can be called where the analysis does not see whether it is a
	// deferred call or not: an exported function, a function or a closure that is given away as a value. A deferred call of
	// them that is not read gets the value of a panic that is not followed.
	unseen map[*sg.Func]bool
}

func (e *Engine) recoverIdx() *recoverIndex {
	e.recoverOnce.Do(func() {
		ix := &recoverIndex{unseen: map[*sg.Func]bool{}}
		recovers := map[*sg.Func]bool{}
		given := map[*sg.Func]bool{}
		for _, fn := range e.prog.Funcs {
			for _, b := range fn.Blocks {
				for _, in := range b.Instrs {
					if in.Op == ir.OpCall && in.Callee != nil && builtinName(in) == "recover" {
						recovers[fn] = true
						ix.follow = ix.follow || !fn.Dep
					}
					if in.Op == ir.OpMakeClosure && in.Escapes && in.IR != nil {
						if c := e.prog.ByID[string(in.IR.Func)]; c != nil {
							given[c] = true
						}
					}
					for i, a := range in.Args {
						if in.Op == ir.OpCall && i == 0 && in.Callee != nil && in.Callee.Kind == ir.CalleeValue {
							continue // the called value
						}
						if in.Op == ir.OpMakeClosure {
							continue // a captured value: the closure is what is given (Escapes)
						}
						if r := a.FuncRef(); r != nil && r.Fn != nil {
							given[r.Fn] = true
						}
					}
				}
			}
		}
		// A method value or a method expression given away is its wrapper ($bound, $thunk) that carries the mark: the
		// method that the wrapper calls is given with it.
		for again := true; again; {
			again = false
			for fn := range given {
				if !isGoWrapper(fn) {
					continue
				}
				for _, b := range fn.Blocks {
					for _, in := range b.Instrs {
						if in.Op != ir.OpCall || in.Static == nil || in.Static.Dep || given[in.Static] {
							continue
						}
						given[in.Static] = true
						again = true
					}
				}
			}
		}
		for fn := range recovers {
			if fn.Exported || given[fn] {
				ix.unseen[fn] = true
			}
		}
		e.recoverIx = ix
	})
	return e.recoverIx
}

// followsPanics says whether the values of the throws are followed: in a language with exceptions (Dart), and in a Go
// program that recovers.
func (s *state) followsPanics() bool {
	return s.eng.prog.HasExceptions || s.eng.recoverIdx().follow
}

// thrownDests are the places of what the call throws that a model writes (`to: throw`, `to: throw.name`): the slot that a
// throw of the function itself writes, below "/*" as for a thrown object, which a handler and recover() read with and
// without the box. None where the throws are not followed, or where the call's do not leave it.
func (s *state) thrownDests(cc *callCtx, to model.Selector) []Loc {
	if !s.followsPanics() || !cc.throwsHere() {
		return nil
	}
	return suffixField([]Loc{{excRoot(), "/*"}}, to.Field)
}

// recoverCall is the builtin recover(): its result is the element of panicParam, made a value where the summary is
// applied (above).
func (s *state) recoverCall(cc *callCtx) {
	if s.eng.recoverIdx().unseen[s.fn] {
		// a deferred call of this function that is not read: what it recovers there is not followed (said where it is
		// read, as before the model)
		s.newNote(cc.in, KindUnsupported, "recover(): "+s.eng.funcID(s.fn)+" can be deferred where the analysis does not see it (it is exported, or given as a value): the value of a panic it recovers there is not traced", "")
	}
	if len(cc.roots) == 0 {
		return
	}
	s.add(Loc{cc.roots[0], ""}, ParamElem(panicParam, ""), s.origin(cc.in.Pos, "recover()"))
}

// panicBindOf is what the element of panicParam is at the call.
func (s *state) panicBindOf(cc *callCtx) panicBind {
	switch {
	case cc.made || cc.rd != nil || cc.in == nil || (cc.in.IR != nil && cc.in.IR.Go):
		return panicNil
	case cc.in.IR != nil && cc.in.IR.Defer:
		return panicFrame
	case isGoWrapper(s.fn):
		return panicPass
	}
	return panicNil
}

// isGoWrapper says whether the function is a wrapper that go/ssa makes around a method (a method value, a method
// expression): it only calls the method.
func isGoWrapper(fn *sg.Func) bool {
	return fn != nil && (strings.HasSuffix(fn.ID, "$bound") || strings.HasSuffix(fn.ID, "$thunk"))
}

// expandPanic translates the element of panicParam of a callee (expandParam).
func (s *state) expandPanic(e Elem) []expanded {
	switch s.panicBind {
	case panicPass:
		x := s.markedBy(ParamElem(panicParam, e.Path()).withChecks(e.checks()), e)
		return []expanded{{E: x}}
	case panicFrame:
		// what the caller throws: both shapes, as the value a handler receives (exception_value)
		var out []expanded
		seen := map[Elem]int{} // the place in out
		add := func(x Elem, f found) {
			m := s.markOf(f)
			if at, ok := seen[x]; ok {
				out[at].mark = out[at].mark.meet(m)
				return
			}
			seen[x] = len(out)
			out = append(out, expanded{E: x, From: &f, Rel: f.Rel, mark: m})
		}
		for _, l := range []Loc{{excRoot(), ""}, {excRoot(), "/*"}} {
			for _, f := range s.collect(Loc{l.Root, l.Path + e.Path()}) {
				if f.E.Kind == Real {
					for _, x := range applyCheck(e.checks(), f.E, s.eng.rules) {
						add(s.markedBy(x, e), f)
					}
					continue
				}
				add(s.markedBy(f.E.withChecks(thenCheck(f.E.checks(), e.checks(), s.eng.rules)), e), f)
			}
		}
		return out
	}
	return nil
}
