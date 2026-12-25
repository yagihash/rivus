package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A closure of a Go dependency that is stored, returned or passed on writes through a value that it captured (an option
// that fills a pointer, a setter of an object), and the write is not followed to what the function that made the closure
// was given: the maker's summary has no step that stands for that object. It is said where the project gives such a
// value, one note for each function of the dependency (engine_collect.go).
//
// Which parameters are written through is read from the form of the program alone (writtenCaps): a store in the closure
// through a captured reference, of a value that comes from the closure's own parameters or from another captured value
// (a count of the object's own, `s.n++`, is not one). A parameter passed on to such a parameter of another function of
// a dependency counts too (depCallees). A write that the closure makes by a call is not looked at.

const capWrittenDetail = "capture_unbound: a closure that this function of a dependency stores, returns or passes on writes through what it captured, and the write is not followed to what was passed to the function: a later read of it (of what a pointer, a map or a slice passed here holds) may not have what the closure wrote (to say that what is read there is safe, check what the closure writes)"

// writtenNote says capWrittenDetail for the call, when one of the functions it reaches makes a closure that writes through
// a parameter.
func (s *state) writtenNote(cc *callCtx, fns []*sg.Func) {
	if s.eng.prog.HasEnv || s.inDep() || ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangGo {
		return
	}
	if k := cc.in.Callee.Kind; k != ir.CalleeStatic && k != ir.CalleeDynamic {
		return
	}
	args := cc.argv()
	for _, fn := range fns {
		if !fn.Dep || !isGoDepFunc(fn.ID) || len(args) != len(fn.Params) {
			continue
		}
		mask := s.eng.writtenCaps()[fn.ID]
		for i, a := range args {
			if i < 64 && mask&(1<<i) != 0 && a != nil && a.Kind != sg.KConst {
				s.newNote(cc.in, KindDepthLimit, capWrittenDetail, s.eng.funcID(fn))
				break
			}
		}
	}
}

// writtenCaps are, by the ID of each function of the Go dependencies, the parameters (the bit of each, the first 64)
// through which a closure that it makes and lets escape writes.
func (e *Engine) writtenCaps() map[string]uint64 {
	e.writtenOnce.Do(func() {
		out := map[string]uint64{}
		callers := map[string][]*sg.Func{}
		var work []*sg.Func
		for _, f := range e.prog.Funcs {
			if !f.Dep || !isGoDepFunc(f.ID) {
				continue
			}
			work = append(work, f)
			for _, b := range f.Blocks {
				for _, in := range b.Instrs {
					to, _ := depCallees(in)
					for _, id := range to {
						callers[id] = append(callers[id], f)
					}
				}
			}
		}
		writes := map[*sg.Func]uint64{}
		uses := map[*sg.Func]map[*sg.Value][]*sg.Instr{}
		use := func(f *sg.Func) map[*sg.Value][]*sg.Instr {
			u := uses[f]
			if u == nil {
				u = useIndexOf(f)
				uses[f] = u
			}
			return u
		}
		for len(work) > 0 {
			f := work[len(work)-1]
			work = work[:len(work)-1]
			mask := out[f.ID]
			for _, b := range f.Blocks {
				for _, in := range b.Instrs {
					switch {
					case in.Op == ir.OpMakeClosure && len(in.Dsts) == 1 && in.IR != nil && len(in.Args) > 0:
						fn := e.prog.ByID[string(in.IR.Func)]
						if fn == nil {
							continue
						}
						w, ok := writes[fn]
						if !ok {
							w = capturesWritten(fn, use(fn))
							writes[fn] = w
						}
						if w == 0 || !escapes(use(f), in.Dsts[0]) {
							continue
						}
						for i, a := range in.Args {
							if i < 64 && w&(1<<i) != 0 {
								p, _ := refOrigins(use(f), f, a)
								mask |= p
							}
						}
					case in.Op == ir.OpCall:
						callees, args := depCallees(in)
						for _, id := range callees {
							for i, a := range args {
								if i < 64 && out[id]&(1<<i) != 0 {
									p, _ := refOrigins(use(f), f, a)
									mask |= p
								}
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
		e.written = out
	})
	return e.written
}

// capturesWritten are the captured values (the bit of each, the first 64) through which the closure fn writes a value
// that it is given or that another captured value holds.
func capturesWritten(fn *sg.Func, use map[*sg.Value][]*sg.Instr) uint64 {
	var out uint64
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op != ir.OpStore && in.Op != ir.OpFieldStore && in.Op != ir.OpIndexStore || len(in.Args) < 2 {
				continue
			}
			to := in.Args[0]
			if to == nil || to.Kind == sg.KFreeVar {
				continue // the captured variable itself, which the maker does not see
			}
			_, dst := refOrigins(use, fn, to)
			if dst == 0 {
				continue
			}
			params, free := refOrigins(use, fn, in.Args[len(in.Args)-1])
			if params != 0 || free&^dst != 0 {
				out |= dst
			}
		}
	}
	return out
}

// refOrigins are the parameters and the captured values of f that v is, or is read out of. A value that only holds one
// (a composite literal) is not one of them, but what is computed from one is.
func refOrigins(use map[*sg.Value][]*sg.Instr, f *sg.Func, v *sg.Value) (params, free uint64) {
	seen := map[*sg.Value]bool{}
	work := []*sg.Value{v}
	for len(work) > 0 {
		x := work[len(work)-1]
		work = work[:len(work)-1]
		if x == nil || seen[x] {
			continue
		}
		seen[x] = true
		switch x.Kind {
		case sg.KParam:
			if x.Func == f && x.Param < 64 {
				params |= 1 << x.Param
			}
			continue
		case sg.KFreeVar:
			if i := x.Param - len(f.Params); x.Func == f && i >= 0 && i < 64 {
				free |= 1 << i
			}
			continue
		}
		in := x.Instr
		if in == nil {
			continue
		}
		work = append(work, in.Args...)
		if in.Op == ir.OpAlloc {
			for _, u := range use[x] {
				if u.Op == ir.OpStore && len(u.Args) == 2 && u.Args[0] == x {
					work = append(work, u.Args[1])
				}
			}
		}
	}
	return params, free
}
