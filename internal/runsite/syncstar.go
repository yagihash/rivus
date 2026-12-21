package runsite

import (
	"sort"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// The body of a Dart `sync*` function does not run where the function is called: the call makes an Iterable, and the body
// runs where that Iterable is iterated (a for-in asks it for its iterator, and each moveNext runs the body on). The taint
// analysis keeps the call as it is (what is passed in comes out of the loop: the extractor gives the call the collection
// that the body yields into), and the call graph moves the edge:
//   - a loop over an Iterable (the call of Iterable.iterator that the extractor writes at the expression that is looped over,
//     with no candidate) gets an implicit edge to each sync* function whose Iterable reaches the loop, through copies, φ
//     functions, the parameters of a function (the arguments its callers pass), what a function returns, and what a
//     closure captured, and the fields of objects (syncstar_field.go); and to the sync* functions whose elements those hand on with `yield*` (their bodies run in the same
//     loop). When none is found, the loop keeps its call with no candidate: an uncertainty, as before. When some are found
//     and the Iterable may also come from somewhere that is not followed, the loop says that it may call more
//     (implicit_unknown).
//   - the call of a consumer method of the SDK (consumers: toList, forEach, ...) has the same implicit edges, found from its
//     receiver: it runs the body, as a loop does. An async* function has the same at the `await` of an `await for` and at
//     the `yield*` of another async* generator (the call of Stream.await-for the extractor writes there).
//   - the call of a sync* or async* function has no edge, and no line, when its Iterable or Stream goes only to such loops
//     and consumers (or nowhere: the body never runs). A value that goes anywhere else (another function without a body, a
//     field that is also read anywhere else, a comparison, the `yield*` of a sync* generator that is itself iterated elsewhere) keeps the edge at the call,
//     as before: the body may run in code that is not followed, and no loop of the project has its edge.
//
// The extractor (extractor/dart/lib/lower.dart, forEachLoop) writes the call of Iterable.iterator right before the
// iter.start of the loop, with no value (nil): the Iterable is the argument of that iter.start.

// syncStarMaxDepth bounds how far a value is followed (as sg.ExactClosures does).
const syncStarMaxDepth = 8

// iterableType is the type the Dart extractor gives the result of a call that makes an Iterable.
const iterableType = "dart:core#Iterable"

// streamType is the type the Dart extractor gives the result of a call that makes a Stream (an async* function).
const streamType = "dart:async#Stream"

// iteratorSymbol is the call that the Dart extractor writes where a for-in loops over an Iterable, and awaitForSymbol the one
// where an `await for` loops over a Stream or an async* generator `yield*`s one: the places the body of a generator is run
// from (an async* body runs at the `await`, or at the `yield*` of another async* generator).
const (
	iteratorSymbol = "dart:core#Iterable.iterator"
	awaitForSymbol = "dart:async#Stream.await-for"
)

// The consumers are the methods of the SDK (no body in the project) that run a generator whole: they ask an Iterable for its
// elements, or listen to a Stream until it ends. The edge to the generator is the call of the method (std-callback for a
// sync* one, await-std for an async* one), and the call that made the Iterable or the Stream has none. A method that gives
// a lazy Iterable (map, where) or takes the callback of a subscription (listen) is not one: the body may run elsewhere.
// The models say which methods they are (`runs: receiver`, model.RunsRow); without the models of Dart there are none.

// SyncStar answers, for a program, where the body of a Dart generator runs (see above). The call graph writes the edges from it,
// and the paths of the taint analysis ask HandedOn, which reads the same answers.
type SyncStar struct {
	prog  *sg.Program
	rules *model.Rules

	built   bool
	callers map[*sg.Func][]*sg.Instr  // the calls that may reach a function (its Static, or a candidate)
	makers  map[string][]*sg.Instr    // the make_closure instructions of a function (by its ID)
	users   map[*sg.Value][]*sg.Instr // the instructions (and terminators) that read a value
	gen     map[*sg.Func]bool         // a function is a generator (it allocates what it yields into)
	fields  map[string]*fieldAccesses // the reads and writes of each field name (syncstar_field.go)

	// reached, when set, is told every call of a generator that origins follows (the call, and the generator it reaches).
	reached func(call *sg.Instr, gen *sg.Func)
}

// NewSyncStar reads nothing yet: the program is indexed at the first question.
func NewSyncStar(p *sg.Program, rules *model.Rules) *SyncStar {
	return &SyncStar{prog: p, rules: rules}
}

func (s *SyncStar) build() {
	if s.built {
		return
	}
	s.built = true
	s.callers = map[*sg.Func][]*sg.Instr{}
	s.makers = map[string][]*sg.Instr{}
	s.users = map[*sg.Value][]*sg.Instr{}
	s.gen = map[*sg.Func]bool{}
	s.fields = map[string]*fieldAccesses{}
	if s.prog == nil {
		return
	}
	for _, fn := range s.prog.Funcs {
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				if in.Op == ir.OpAlloc && in.IR != nil && in.IR.Generated {
					s.gen[fn] = true
				}
				if in.Op == ir.OpMakeClosure && in.IR != nil && in.IR.Func != "" {
					s.makers[string(in.IR.Func)] = append(s.makers[string(in.IR.Func)], in)
				}
				for _, a := range in.Args {
					if a != nil {
						s.users[a] = append(s.users[a], in)
					}
				}
				s.indexField(in)
				if in.Op == ir.OpCall && in.Callee != nil {
					for _, f := range calleesOf(in) {
						s.callers[f] = append(s.callers[f], in)
					}
				}
			}
		}
	}
}

// calleesOf are the functions with a body that a call reaches: the one of a static call, or of a closure made right there,
// and the candidates (allKnown says whether that is every function it may reach).
func calleesOf(in *sg.Instr) []*sg.Func {
	var out []*sg.Func
	if in.Static != nil {
		out = append(out, in.Static)
	}
	for _, f := range in.CandidateFns {
		if f != in.Static {
			out = append(out, f)
		}
	}
	return out
}

// allKnown says whether every function that the call may reach has a body (calleesOf is all of them).
func allKnown(in *sg.Instr) bool {
	if in.StaticID != "" && in.Static == nil {
		return false
	}
	n := 0
	for _, id := range in.Candidates {
		if id != in.StaticID {
			n++
		}
	}
	m := 0
	for _, f := range in.CandidateFns {
		if f != in.Static {
			m++
		}
	}
	return n == m && (in.Static != nil || len(in.CandidateFns) > 0)
}

// argsOf are the arguments of a call in the order of the parameters of the function it reaches: the receiver first, as
// sg.Func.Params has it; a call of a function value does not pass the value it calls.
func argsOf(in *sg.Instr) []*sg.Value {
	if in.Callee != nil && in.Callee.Kind == ir.CalleeValue {
		return in.CallArgs()
	}
	return in.Args
}

// syncStarCall says whether the instruction is a call of a sync* function: it makes an Iterable, and every function it may
// reach is a Dart generator with a body.
func (s *SyncStar) syncStarCall(in *sg.Instr) bool {
	if in.Op != ir.OpCall || in.Callee == nil || len(in.Dsts) != 1 || in.Dsts[0] == nil || (in.Dsts[0].Type != iterableType && in.Dsts[0].Type != streamType) || !allKnown(in) {
		return false
	}
	s.build()
	for _, f := range calleesOf(in) {
		if !s.gen[f] || ir.LangOf(ir.FuncID(f.ID)) != ir.LangDart {
			return false
		}
	}
	return true
}

// loopIterable gives, for the call of Iterable.iterator that the Dart extractor writes at a for-in, the Iterable that the
// loop goes over: the argument of the iter.start that follows it.
func loopIterable(in *sg.Instr) *sg.Value {
	c := in.Callee
	if in.Op != ir.OpCall || c == nil || c.Kind != ir.CalleeDynamic || (c.Symbol != iteratorSymbol && c.Symbol != awaitForSymbol) || len(in.Candidates) > 0 || in.Block == nil {
		return nil
	}
	for _, next := range in.Block.Instrs[in.Index+1:] {
		if next.Op != ir.OpCall {
			continue
		}
		if next.Callee != nil && next.Callee.Kind == ir.CalleeStatic && next.Callee.Symbol == "iter.start" && len(next.Args) > 0 {
			return next.Args[0]
		}
		return nil
	}
	return nil
}

// consumedIterable gives, for the call of a consumer method (a model of runs: receiver) on an Iterable or a Stream, the
// value that it runs.
func (s *SyncStar) consumedIterable(in *sg.Instr) *sg.Value {
	c := in.Callee
	if in.Op != ir.OpCall || c == nil || c.Kind != ir.CalleeDynamic || len(in.Candidates) > 0 {
		return nil
	}
	if s.rules.RunsReceiver(c.Symbol) {
		return in.Recv()
	}
	return nil
}

// loopStart says whether the iter.start is the one of a for-in that loopIterable reads (the call before it is the call of
// Iterable.iterator).
func loopStart(st *sg.Instr) bool {
	if st.Block == nil {
		return false
	}
	for i := st.Index - 1; i >= 0; i-- {
		prev := st.Block.Instrs[i]
		if prev.Op != ir.OpCall {
			continue
		}
		return loopIterable(prev) != nil
	}
	return false
}

// yieldStar says whether the iter.start is the one of a `yield* xs;` of a generator: the extractor reads the first element
// in the same block (a for-in reads it in the head of the loop, a block of its own).
func yieldStar(st *sg.Instr) bool {
	if st.Block == nil || len(st.Dsts) != 1 {
		return false
	}
	for _, next := range st.Block.Instrs[st.Index+1:] {
		if next.Op == ir.OpCall && next.Callee != nil && next.Callee.Symbol == "iter.next" && len(next.Args) > 0 && next.Args[0] == st.Dsts[0] {
			return true
		}
	}
	return false
}

func isIterStart(in *sg.Instr) bool {
	return in.Op == ir.OpCall && in.Callee != nil && in.Callee.Kind == ir.CalleeStatic && in.Callee.Symbol == "iter.start"
}

// Iterated gives the sync* functions whose bodies a loop runs (the implicit edges of the call of Iterable.iterator), and
// whether the Iterable may also come from somewhere that was not followed. It gives nothing when no sync* function was
// found, and the value was followed to the end: the call stays one with no candidate.
func (s *SyncStar) Iterated(in *sg.Instr) (ids []ir.FuncID, unknown bool) {
	v := loopIterable(in)
	if v == nil {
		v = s.consumedIterable(in)
	}
	if v == nil {
		return nil, false
	}
	s.build()
	set := map[ir.FuncID]bool{}
	unknown = s.origins(v, 0, map[*sg.Value]bool{}, map[*sg.Func]bool{}, set)
	if len(set) == 0 {
		// no generator was found: a loop whose value could not be followed (a field, a parameter nobody passes) says that it did not
		// follow it, and not that there is none. A consumer keeps saying nothing: most of them run a List.
		return nil, unknown && loopIterable(in) != nil
	}
	for id := range set {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids, unknown
}

// origins adds to out the sync* functions that made the Iterable v, and says whether v may also come from somewhere else.
func (s *SyncStar) origins(v *sg.Value, depth int, seen map[*sg.Value]bool, gens map[*sg.Func]bool, out map[ir.FuncID]bool) (unknown bool) {
	if v == nil || depth > syncStarMaxDepth {
		return true
	}
	if seen[v] {
		return false
	}
	seen[v] = true
	switch v.Kind {
	case sg.KPhi:
		if v.Instr == nil {
			return true
		}
		for _, a := range v.Instr.Args {
			if s.origins(a, depth+1, seen, gens, out) {
				unknown = true
			}
		}
		return unknown
	case sg.KParam:
		f := v.Func
		if f == nil || len(s.callers[f]) == 0 {
			return true
		}
		unknown = f.Entry // code that was not read may call it too
		for _, c := range s.callers[f] {
			args := argsOf(c)
			if v.Param >= len(args) {
				unknown = true
				continue
			}
			if s.origins(args[v.Param], depth+1, seen, gens, out) {
				unknown = true
			}
		}
		return unknown
	case sg.KFreeVar:
		f := v.Func
		if f == nil {
			return true
		}
		idx := v.Param - len(f.Params)
		ms := s.makers[f.ID]
		if idx < 0 || len(ms) == 0 {
			return true
		}
		for _, m := range ms {
			if idx >= len(m.Args) {
				unknown = true
				continue
			}
			if s.origins(m.Args[idx], depth+1, seen, gens, out) {
				unknown = true
			}
		}
		return unknown
	case sg.KResult:
		in := v.Instr
		if in == nil {
			return true
		}
		switch in.Op {
		case ir.OpCopy:
			if in.IR != nil && !in.IR.View && len(in.Args) == 1 {
				return s.origins(in.Args[0], depth+1, seen, gens, out)
			}
		case ir.OpConvert:
			if len(in.Args) == 1 {
				return s.origins(in.Args[0], depth+1, seen, gens, out)
			}
		case ir.OpFieldLoad:
			if fieldKey(in) != "" {
				return s.fieldOrigins(in, depth, seen, gens, out)
			}
		case ir.OpCall:
			if s.syncStarCall(in) {
				for _, f := range calleesOf(in) {
					out[ir.FuncID(f.ID)] = true
					if s.reached != nil {
						s.reached(in, f)
					}
					// an async* generator that `yield*`s another one has the edge to it at its own yield* (a loop of its own)
					if in.Dsts[0].Type == iterableType && s.handedOn(f, depth+1, seen, gens, out) {
						unknown = true
					}
				}
				return unknown
			}
			// what a function returns
			if !allKnown(in) {
				return true
			}
			for _, f := range calleesOf(in) {
				if s.returned(f, v.Index, depth+1, seen, gens, out) {
					unknown = true
				}
			}
			return unknown
		}
	}
	return true
}

// returned follows the values that the function returns at the index.
func (s *SyncStar) returned(f *sg.Func, index, depth int, seen map[*sg.Value]bool, gens map[*sg.Func]bool, out map[ir.FuncID]bool) (unknown bool) {
	found := false
	for _, b := range f.Blocks {
		t := b.Terminator()
		if t == nil || t.Op != sg.OpReturn {
			continue
		}
		if index >= len(t.Args) {
			return true
		}
		found = true
		if s.origins(t.Args[index], depth, seen, gens, out) {
			unknown = true
		}
	}
	return unknown || !found
}

// handedOn adds the sync* functions whose elements the generator f hands on with `yield*`: their bodies run in the loop
// that runs f's.
func (s *SyncStar) handedOn(f *sg.Func, depth int, seen map[*sg.Value]bool, gens map[*sg.Func]bool, out map[ir.FuncID]bool) (unknown bool) {
	if gens[f] {
		return false
	}
	gens[f] = true
	for _, b := range f.Blocks {
		for _, in := range b.Instrs {
			if isIterStart(in) && yieldStar(in) && len(in.Args) > 0 {
				// an Iterable that is not a sync* one is not a body that runs: only what is found is added
				sub := map[ir.FuncID]bool{}
				s.origins(in.Args[0], depth, seen, gens, sub)
				for id := range sub {
					out[id] = true
				}
			}
		}
	}
	return false
}

// Deferred says whether the call of a sync* function has no edge at its place: the Iterable it makes goes only to loops
// over it (directly, or through copies, φ functions, the parameters of functions with a body, what a function returns,
// what a closure captured, and the `yield*` of a generator whose own calls are deferred), whose places have the edge, or
// nowhere (the body never runs).
func (s *SyncStar) Deferred(in *sg.Instr) bool {
	if !s.syncStarCall(in) {
		return false
	}
	return s.onlyIterated(in.Dsts[0], 0, map[*sg.Value]bool{})
}

// handedOnOnlyToLoops says whether the generator that holds the `yield*` of st has its own calls moved to loops: every call of
// it is a sync* call whose Iterable goes only to loops (those loops have the edges of what it hands on, see handedOn). When the
// generator is iterated anywhere else (a function without a body, a field), or by code that was not read, the call of what it
// hands on keeps its edge.
func (s *SyncStar) handedOnOnlyToLoops(st *sg.Instr, depth int, seen map[*sg.Value]bool) bool {
	if st.Block == nil || st.Block.Func == nil {
		return false
	}
	f := st.Block.Func
	if f.Entry || len(s.callers[f]) == 0 {
		return false
	}
	for _, c := range s.callers[f] {
		if !s.syncStarCall(c) || !s.onlyIterated(c.Dsts[0], depth+1, seen) {
			return false
		}
	}
	return true
}

func (s *SyncStar) onlyIterated(v *sg.Value, depth int, seen map[*sg.Value]bool) bool {
	if depth > syncStarMaxDepth {
		return false
	}
	if seen[v] {
		return true
	}
	seen[v] = true
	for _, u := range s.users[v] {
		if !s.usedForIteration(u, v, depth, seen) {
			return false
		}
	}
	return true
}

func (s *SyncStar) usedForIteration(u *sg.Instr, v *sg.Value, depth int, seen map[*sg.Value]bool) bool {
	switch u.Op {
	case sg.OpPhi:
		return len(u.Dsts) == 1 && s.onlyIterated(u.Dsts[0], depth+1, seen)
	case ir.OpCopy:
		return u.IR != nil && !u.IR.View && len(u.Dsts) == 1 && s.onlyIterated(u.Dsts[0], depth+1, seen)
	case ir.OpConvert:
		return len(u.Dsts) == 1 && s.onlyIterated(u.Dsts[0], depth+1, seen)
	case ir.OpMakeClosure:
		// a closure that captured it: what the closure does with it
		if u.IR == nil || s.prog == nil {
			return false
		}
		f := s.prog.ByID[string(u.IR.Func)]
		if f == nil {
			return false
		}
		for i, a := range u.Args {
			if a != v {
				continue
			}
			if i >= len(f.FreeVars) || f.FreeVars[i] == nil || !s.onlyIterated(f.FreeVars[i], depth+1, seen) {
				return false
			}
		}
		return true
	case sg.OpReturn:
		// the callers of the function get it
		f := v.Func
		if f == nil || f.Entry || len(s.callers[f]) == 0 {
			return false
		}
		for i, a := range u.Args {
			if a != v {
				continue
			}
			for _, c := range s.callers[f] {
				if i >= len(c.Dsts) || c.Dsts[i] == nil || !s.onlyIterated(c.Dsts[i], depth+1, seen) {
					return false
				}
			}
		}
		return true
	case ir.OpFieldStore:
		return s.fieldOnlyIterated(u, v, depth, seen)
	case ir.OpCall:
		if isIterStart(u) {
			if len(u.Args) == 0 || u.Args[0] != v {
				return false
			}
			if loopStart(u) {
				return true
			}
			return yieldStar(u) && s.handedOnOnlyToLoops(u, depth, seen)
		}
		if s.consumedIterable(u) == v {
			return true
		}
		// given to a function: what the function does with the parameter
		if u.Callee == nil || !allKnown(u) {
			return false
		}
		args := argsOf(u)
		if u.Callee.Kind == ir.CalleeValue && len(u.Args) > 0 && u.Args[0] == v {
			return false // it is called
		}
		for i, a := range args {
			if a != v {
				continue
			}
			for _, f := range calleesOf(u) {
				if i >= len(f.Params) || f.Params[i] == nil || !s.onlyIterated(f.Params[i], depth+1, seen) {
					return false
				}
			}
		}
		return true
	}
	return false
}

// SyncStarDeferred is the number of calls of the program that the graph has no call site for: the calls of sync* functions
// whose Iterable goes only to loops (see deferred). Every other call of the program is a call site.
func SyncStarDeferred(p *sg.Program, rules *model.Rules) int {
	s := NewSyncStar(p, rules)
	n := 0
	for _, fn := range p.Funcs {
		for _, b := range fn.Blocks {
			for _, in := range b.Instrs {
				if in.Op == ir.OpCall && in.Callee != nil && s.Deferred(in) {
					n++
				}
			}
		}
	}
	return n
}
