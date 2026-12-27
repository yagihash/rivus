package taint

import (
	"math/bits"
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
// (capCellsOn). Whether a parameter is called somewhere in the dependencies is one decision (droppedCaps): the function
// calls it itself, passes it on to one that does, captures it in a closure that does (go, defer, a closure called where
// it is made), or stores it in a field or a variable of a package that a function of a dependency calls (an option). A
// function of the project is asked only the second and third: its own calls are followed. It is said where the closure
// that is passed captured a value from a source or from a parameter of the caller, under the same detail: a closure that a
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

// paramLoss are the parameters of one function, the bit of each, the first 64. The captured values of a Go closure come
// after its parameters.
type paramLoss struct {
	// captured: the value is captured by a closure that does not carry it.
	captured uint64
	// called: the value is called, and what it captured is not read there.
	called uint64
	// via is, for a function of the project, the function of a dependency that each parameter of called is given to (the
	// first in the order of the IDs, when there are more): the note is about that one.
	via map[int]string
}

// call marks the parameters of mask as called, through the function of a dependency via ("" in a dependency).
func (l *paramLoss) call(mask uint64, via string) (changed bool) {
	changed = mask&^l.called != 0
	l.called |= mask
	for m := mask; via != "" && m != 0; m &= m - 1 {
		i := bits.TrailingZeros64(m)
		if old, ok := l.via[i]; !ok || via < old {
			if l.via == nil {
				l.via = map[int]string{}
			}
			l.via[i] = via
			changed = true
		}
	}
	return changed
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
		if fn.Dep && !dropsCaps(fn.ID) || len(args) != len(fn.Params) {
			continue
		}
		drops := s.eng.droppedCaps()
		loss := drops.params[fn.ID]
		for i, a := range args {
			if i >= 64 || a == nil || !s.loses(a, loss, i, drops.read) {
				continue
			}
			if fn.Dep {
				s.newNote(cc.in, KindDepthLimit, detail, s.eng.funcID(fn))
				break
			}
			// a function of the project loses it in the function of a dependency that it gives it to
			if to := s.eng.prog.ByID[loss.via[i]]; to != nil {
				s.newNote(cc.in, KindDepthLimit, detail, s.eng.funcID(to))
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

// droppedCaps says which parameters of the functions lose what they are given: in the Go and Dart dependencies, and, for
// what is called, in the Go functions of the project that give it to one.
func (e *Engine) droppedCaps() *depDrops {
	e.droppedOnce.Do(func() {
		w := &dropWalk{
			eng: e, carried: e.returnedCaps().makes, out: map[string]paramLoss{}, origins: map[*sg.Func]*paramOrigins{},
			callers: map[string][]*sg.Func{}, users: map[fieldKey][]*sg.Func{}, called: map[fieldKey]bool{},
			dart: map[*sg.Func]*state{}, keeps: map[*sg.Func]uint64{},
		}
		read := map[string]bool{}
		for id := range e.returnedCaps().closures {
			read[capBase(closureName(e.root.Relative(id)))] = true
		}
		for _, f := range e.prog.Funcs {
			// a function of the project is never one of the standard library, whatever its module is called
			isGo := ir.LangOf(ir.FuncID(f.ID)) == ir.LangGo
			if (f.Dep || !isGo) && !dropsCaps(f.ID) || !isGo && (!f.Dep || len(f.Params) == 0) {
				continue
			}
			w.work = append(w.work, f)
			for _, b := range f.Blocks {
				for _, in := range b.Instrs {
					to, _ := callTargets(in)
					if in.Op == ir.OpMakeClosure && in.IR != nil {
						to = append(to, string(in.IR.Func))
					}
					for _, id := range to {
						w.callers[id] = append(w.callers[id], f)
					}
					if key, ok := placeOf(in); ok && isGo && f.Dep {
						w.users[key] = append(w.users[key], f)
					}
				}
			}
		}
		for len(w.work) > 0 {
			f := w.work[len(w.work)-1]
			w.work = w.work[:len(w.work)-1]
			w.visit(f)
		}
		e.dropped = &depDrops{params: w.out, read: read}
	})
	return e.dropped
}

// dropWalk is the state of droppedCaps: the functions are visited again until nothing that they ask about changes.
type dropWalk struct {
	eng     *Engine
	carried map[*sg.Instr][]bool
	out     map[string]paramLoss
	origins map[*sg.Func]*paramOrigins
	// callers are the functions that call a function or make a closure of it; users are the functions of the Go
	// dependencies that read or write a field or a variable of a package.
	callers map[string][]*sg.Func
	users   map[fieldKey][]*sg.Func
	// called are the fields and variables that a function of a Go dependency calls a value from.
	called map[fieldKey]bool
	work   []*sg.Func
	dart   map[*sg.Func]*state
	keeps  map[*sg.Func]uint64
}

// visit works out what f loses of its parameters, from what is known of the others.
func (w *dropWalk) visit(f *sg.Func) {
	o := w.origins[f]
	if o == nil {
		o = &paramOrigins{f: f, use: useIndexOf(f), memo: map[*sg.Value]origin{}}
		w.origins[f] = o
	}
	loss := w.out[f.ID]
	changed := false
	capture := func(mask uint64) {
		changed = changed || mask&^loss.captured != 0
		loss.captured |= mask
	}
	// call says that the value from is called, through the function of a dependency via ("" in a dependency): the
	// parameters that it is made from, and the places that it is read from.
	call := func(v *sg.Value, via string) {
		from := o.from(v)
		if f.Dep {
			via = ""
			for _, key := range from.places {
				if !w.called[key] {
					w.called[key] = true
					w.work = append(w.work, w.users[key]...)
				}
			}
		}
		changed = loss.call(from.params, via) || changed
	}
	isGo := ir.LangOf(ir.FuncID(f.ID)) == ir.LangGo
	for _, b := range f.Blocks {
		for _, in := range b.Instrs {
			switch {
			case in.Op == ir.OpMakeClosure && len(in.Dsts) == 1 && !isGo:
				st := w.dart[f]
				if st == nil {
					st = &state{eng: w.eng, fn: f}
					w.dart[f] = st
				}
				capture(st.dartDropped(o, in, w.keeps))
			case in.Op == ir.OpMakeClosure && len(in.Dsts) == 1:
				if f.Dep && escapes(o.use, in.Dsts[0]) {
					c := w.carried[in]
					for i, a := range in.Args {
						if c == nil || !c[i] {
							capture(o.of(a))
						}
					}
				}
				if in.IR == nil {
					continue
				}
				if g := w.eng.prog.ByID[string(in.IR.Func)]; g != nil {
					to := w.out[g.ID]
					for i, a := range in.Args {
						if p := len(g.Params) + i; p < 64 && to.called&(1<<p) != 0 {
							call(a, to.via[p])
						}
					}
				}
			case in.Op == ir.OpCall:
				if isGo && f.Dep && carriesOut(o.use, in) {
					call(in.Args[0], "")
				}
				callees, args := callTargets(in)
				for _, id := range callees {
					to := w.out[id]
					g := w.eng.prog.ByID[id]
					for i, a := range args {
						if i >= 64 {
							break
						}
						if f.Dep && to.captured&(1<<i) != 0 {
							capture(o.of(a))
						}
						if to.called&(1<<i) != 0 {
							via := to.via[i]
							if g != nil && g.Dep {
								via = id
							}
							call(a, via)
						}
					}
				}
			case isGo && f.Dep:
				// a value stored where a function of a dependency calls from is called
				key, ok := placeOf(in)
				switch {
				case ok && (in.Op == ir.OpFieldStore || in.Op == ir.OpGlobalStore):
					if w.called[key] {
						call(in.Args[len(in.Args)-1], "")
					}
				case in.Op == ir.OpIndexStore:
					if slices.ContainsFunc(o.from(in.Args[0]).places, func(k fieldKey) bool { return w.called[k] }) {
						call(in.Args[len(in.Args)-1], "")
					}
				}
			}
		}
	}
	if changed {
		w.out[f.ID] = loss
		w.work = append(w.work, w.callers[f.ID]...)
	}
}

// placeOf is the field (of its type, or of a pointer to it) or the variable of a package (no type) that in reads or
// writes.
func placeOf(in *sg.Instr) (fieldKey, bool) {
	if in.IR == nil {
		return fieldKey{}, false
	}
	switch {
	case (in.Op == ir.OpFieldLoad || in.Op == ir.OpFieldStore) && len(in.Args) > 0:
		return fieldKey{strings.TrimPrefix(string(in.Args[0].Type), "*"), in.IR.Field}, true
	case in.Op == ir.OpGlobalLoad || in.Op == ir.OpGlobalStore:
		return fieldKey{field: in.IR.Global}, true
	}
	return fieldKey{}, false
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
	ids, args := callTargets(in)
	return slices.DeleteFunc(ids, func(id string) bool { return !dropsCaps(id) }), args
}

// callTargets are the functions that the call in may reach (with few candidates: maxDepCandidates), and the arguments of
// the call at the positions of their parameters.
func callTargets(in *sg.Instr) ([]string, []*sg.Value) {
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
		out = append(out, string(id))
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

// paramOrigins says which parameters of f each value of f is made from, and which places it is read from.
type paramOrigins struct {
	f    *sg.Func
	use  map[*sg.Value][]*sg.Instr
	memo map[*sg.Value]origin
}

// origin is what a value is made from: parameters, and the fields and variables of packages that it is read from. A
// value read from an object that is read from a place counts for both, as a value made from a parameter counts as it.
type origin struct {
	params uint64
	places []fieldKey
}

// of is the parameters that v is, or is made from (from).
func (o *paramOrigins) of(v *sg.Value) uint64 { return o.from(v).params }

// from is what v is made from: the operands of the instruction that made it, and for a variable, what is stored in it or
// in a part of it. A captured value of a Go closure is a parameter after the declared ones. Only the answer for the value
// asked about is kept: the answer for a value on a cycle (a φ of a loop) is not whole until the walk ends.
func (o *paramOrigins) from(v *sg.Value) origin {
	if r, ok := o.memo[v]; ok {
		return r
	}
	var out origin
	seen := map[*sg.Value]bool{}
	var walk func(*sg.Value)
	walk = func(v *sg.Value) {
		if v == nil || seen[v] {
			return
		}
		seen[v] = true
		if v.Kind == sg.KParam || v.Kind == sg.KFreeVar && ir.LangOf(ir.FuncID(o.f.ID)) == ir.LangGo {
			if v.Func == o.f && v.Param < 64 {
				out.params |= 1 << v.Param
			}
			return
		}
		in := v.Instr
		if in == nil {
			return
		}
		if key, ok := placeOf(in); ok && !slices.Contains(out.places, key) {
			out.places = append(out.places, key)
		}
		for _, a := range in.Args {
			walk(a)
		}
		if in.Op != ir.OpAlloc {
			return
		}
		for _, u := range o.use[v] {
			switch {
			case (u.Op == ir.OpStore || u.Op == ir.OpFieldStore || u.Op == ir.OpIndexStore) && u.Args[0] == v:
				walk(u.Args[len(u.Args)-1])
			case u.Op == ir.OpAddrOf && len(u.Dsts) == 1:
				for _, w := range o.use[u.Dsts[0]] {
					if w.Op == ir.OpStore && w.Args[0] == u.Dsts[0] {
						walk(w.Args[len(w.Args)-1])
					}
				}
			}
		}
	}
	walk(v)
	o.memo[v] = out
	return out
}
