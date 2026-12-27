package taint

import (
	"slices"
	"strings"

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
// that is passed on to such a parameter of another function of a dependency, by a static call, or by a call through an
// interface or a function value with few candidates (depCallees). In a Dart dependency, a closure that carries a value
// drops it too when the call it is given to keeps it, and a closure that is captured by another closure carries nothing
// (dartDropped).
//
// A call in a Go dependency of a value made from a parameter does not read what a closure of the project captured
// (capCellsOn), whether the function calls it itself or passes it on to one that does. It is said where the closure that
// is passed captured a value from a source or from a parameter of the caller, under the same detail: a closure that a
// dependency made and returned to the project is read where it is called (returnedCaps) and is not said. Only a call
// that can take something out counts (carriesOut): the closure is applied where it is made, so what it does by itself is
// followed.

const capDroppedDetail = "capture_unbound: what is passed to this function of a dependency is captured by a closure that does not carry it (one that the function stores, returns or passes on), or is a closure that is called inside a dependency, where what it captured is not read: the flows that go through it are not followed"

// depDrops is what the functions of the dependencies do not follow of what they are given (droppedCaps).
type depDrops struct {
	// params are the parameters of each function that lose something, by its ID.
	params map[string]paramLoss
	// read are the steps (capBase) of the closures that a call in a Go dependency does read (returnedCaps).
	read map[string]bool
}

// paramLoss are the parameters of one function, the bit of each, the first 64.
type paramLoss struct {
	// captured: the value is captured by a closure that does not carry it.
	captured uint64
	// called: the value is called, and what it captured is not read there.
	called uint64
}

// droppedNote says capDroppedDetail for the call, when one of the functions it reaches drops a value that it is given.
func (s *state) droppedNote(cc *callCtx, fns []*sg.Func) {
	detail := capDroppedDetail
	switch ir.LangOf(ir.FuncID(s.fn.ID)) {
	case ir.LangGo:
	case ir.LangDart:
		detail = dartDroppedDetail
	default:
		return
	}
	if s.eng.prog.HasEnv || s.inDep() {
		return
	}
	if k := cc.in.Callee.Kind; k != ir.CalleeStatic && k != ir.CalleeDynamic {
		return // the arguments of a call of a function value are not at the positions of the parameters
	}
	args := cc.argv()
	for _, fn := range fns {
		if !fn.Dep || !dropsCaps(fn.ID) || len(args) != len(fn.Params) {
			continue
		}
		drops := s.eng.droppedCaps()
		loss := drops.params[fn.ID]
		for i, a := range args {
			if i < 64 && a != nil && s.loses(a, loss, i, drops.read) {
				s.newNote(cc.in, KindDepthLimit, detail, s.eng.funcID(fn))
				break
			}
		}
	}
}

// loses reports whether the argument a, at the parameter i, holds a value from a source or from a parameter of this
// function that loss does not follow: any of it where the parameter is captured, what a closure in it captured where the
// parameter is called.
func (s *state) loses(a *sg.Value, loss paramLoss, i int, read map[string]bool) bool {
	captured, called := loss.captured&(1<<i) != 0, loss.called&(1<<i) != 0
	if !captured && !called {
		return false
	}
	for _, l := range s.locs(a) {
		for _, f := range s.collect(l) {
			if isFuncElem(f.E) {
				continue
			}
			if captured {
				return true
			}
			if base, ok := closureStep(f.Rel); ok && !read[base] {
				return true
			}
		}
	}
	return false
}

// closureStep is the step (capBase) of the outermost closure on the path, when the path goes through a captured value.
func closureStep(path string) (string, bool) {
	for seg := range strings.SplitSeq(path, "/") {
		if base, ok := capBaseOfStep(seg); ok {
			return base, true
		}
	}
	return "", false
}

// droppedCaps says which parameters of the functions of the Go and Dart dependencies lose what they are given.
func (e *Engine) droppedCaps() *depDrops {
	e.droppedOnce.Do(func() {
		carried := e.returnedCaps().makes
		read := map[string]bool{}
		for id := range e.returnedCaps().closures {
			read[capBase(closureName(e.root.Relative(id)))] = true
		}
		out := map[string]paramLoss{}
		origins := map[*sg.Func]*paramOrigins{}
		callers := map[string][]*sg.Func{}
		var work []*sg.Func
		for _, f := range e.prog.Funcs {
			if !f.Dep || !dropsCaps(f.ID) || len(f.Params) == 0 {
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
		dart := map[*sg.Func]*state{}
		keeps := map[*sg.Func]uint64{}
		for len(work) > 0 {
			f := work[len(work)-1]
			work = work[:len(work)-1]
			o := origins[f]
			if o == nil {
				o = &paramOrigins{f: f, use: useIndexOf(f), memo: map[*sg.Value]uint64{}}
				origins[f] = o
			}
			loss := out[f.ID]
			isGo := ir.LangOf(ir.FuncID(f.ID)) == ir.LangGo
			for _, b := range f.Blocks {
				for _, in := range b.Instrs {
					switch {
					case in.Op == ir.OpMakeClosure && len(in.Dsts) == 1 && ir.LangOf(ir.FuncID(f.ID)) == ir.LangDart:
						st := dart[f]
						if st == nil {
							st = &state{eng: e, fn: f}
							dart[f] = st
						}
						loss.captured |= st.dartDropped(o, in, keeps)
					case in.Op == ir.OpMakeClosure && len(in.Dsts) == 1 && escapes(o.use, in.Dsts[0]):
						c := carried[in]
						for i, a := range in.Args {
							if c == nil || !c[i] {
								loss.captured |= o.of(a)
							}
						}
					case in.Op == ir.OpCall:
						if isGo && carriesOut(o.use, in) {
							loss.called |= o.of(in.Args[0])
						}
						callees, args := depCallees(in)
						for _, id := range callees {
							to := out[id]
							for i, a := range args {
								if i >= 64 {
									break
								}
								if to.captured&(1<<i) != 0 {
									loss.captured |= o.of(a)
								}
								if to.called&(1<<i) != 0 {
									loss.called |= o.of(a)
								}
							}
						}
					}
				}
			}
			if loss != out[f.ID] {
				out[f.ID] = loss
				work = append(work, callers[f.ID]...)
			}
		}
		e.dropped = &depDrops{params: out, read: read}
	})
	return e.dropped
}

// carriesOut reports whether in is a call of a value that can take something out of what is called: its result is used,
// or it is given something that it can write through.
func carriesOut(use map[*sg.Value][]*sg.Instr, in *sg.Instr) bool {
	if in.Callee == nil || in.Callee.Kind != ir.CalleeValue || len(in.Args) == 0 {
		return false
	}
	return slices.ContainsFunc(in.Dsts, func(d *sg.Value) bool { return len(use[d]) > 0 }) ||
		slices.ContainsFunc(in.Args[1:], pointerLike)
}

// maxDepCandidates is the most functions that a call inside a dependency through an interface or a function value may
// reach for the parameters that one of them drops or writes through to count for the caller: a call with more candidates
// is not looked at, or one method that many types have would mark every function that calls it.
const maxDepCandidates = 4

// depCallees are the functions of the Go and Dart dependencies that the call in may reach, and the arguments of the call at the
// positions of their parameters.
func depCallees(in *sg.Instr) ([]string, []*sg.Value) {
	if in.Op != ir.OpCall || in.Callee == nil {
		return nil, nil
	}
	args := in.Args
	var ids []ir.FuncID
	switch in.Callee.Kind {
	case ir.CalleeStatic:
		ids = []ir.FuncID{in.Callee.Func}
	case ir.CalleeDynamic, ir.CalleeValue:
		if len(in.Candidates) > maxDepCandidates {
			return nil, nil
		}
		ids = in.Candidates
		if in.Callee.Kind == ir.CalleeValue && len(args) > 0 {
			args = args[1:]
		}
	default:
		return nil, nil
	}
	var out []string
	for _, id := range ids {
		if dropsCaps(string(id)) {
			out = append(out, string(id))
		}
	}
	return out, args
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
