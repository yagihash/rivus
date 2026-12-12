package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// The notes of the order of a Dart function (seqmark.go has the marks: a write into a collection, a `yield`, the return of what a
// generator yielded, and the read of a `for` / `await for`) are kept or dropped by the shape of the function, as in seqdrop.go.
// Dart has exception edges, so the shapes of Go that need the loops of the function to be plain (a range over an array that is
// a value) are not used here. The one shape that is decided is a collection that has exactly one element, whatever the
// function does around it: the elements are not told apart, but there is only one of them, so there is no order for them to
// be in. The collection is
//
//   - a list or a set that the function makes (an alloc), written to by one index_store that is not in a loop, and used by
//     nothing but copies of it, reads of it and the start of a loop over it (no call, no closure, no return, no phi: nothing
//     that could write one more element, or give the collection to another function that could); or
//   - a stream that `Stream.fromIterable` makes of such a list, when the stream is used by nothing but copies of it and the start
//     of an `await for` in the same function (streamReadHere): the stream gives the list's elements, so it has as many. The
//     list is an alloc as above, or the result of a generator that has one `yield` (the case below); a stream that is also
//     given to another function is not read only here, and its note stays; or
//   - the result of a call of a generator (`sync*`, `async*`) that has one `yield` that is not in a loop and not a `yield*`
//     (genYields), used the same way, and not written to here.
//
// The read of a `for` / `await for` over a φ of such lists (`c ? [a] : <String>[]`) is dropped too when each list the φ may be has at
// most one element (fewElements): whichever it is, there is no order.
//
// The note of the `yield` and of the return of the generator is dropped when it has one `yield`, with the same limits. What
// cannot be said from the shape (two writes, a write in a loop, a `yield*`, a map, a collection that is passed on, a call
// that is not known) is kept. The answer comes from the shape alone, as for Go.

// keepDart reports whether the note of the mark of a Dart function stays.
func (k *seqKeeper) keepDart(m *seqMark) bool {
	in := m.in
	switch {
	case in.Op == ir.OpIndexStore:
		if in.IR != nil && in.IR.Keyed || len(in.Args) < 3 {
			return true
		}
		if isGeneratedResult(in.Args[0]) {
			return k.genYields(in.Block.Func) != 1
		}
		return !k.singleElement(in.Args[0])
	case in.Op == sg.OpReturn:
		return len(in.Args) != 1 || !isGeneratedResult(in.Args[0]) || k.genYields(in.Block.Func) != 1
	case in.Op == ir.OpCall && in.Callee != nil && in.Callee.Symbol == symRangeNext && len(in.Args) == 1:
		start := in.Args[0].Instr
		if in.Args[0].Kind != sg.KResult || start == nil || start.Op != ir.OpCall || start.Callee == nil ||
			start.Callee.Symbol != symRangeStart || len(start.Args) != 1 {
			return true
		}
		return !k.singleElement(start.Args[0]) && !k.fewElements(start.Args[0])
	}
	return true
}

// maxDartWalk bounds the values and the uses that singleElement looks at: more than this, and the note stays.
const maxDartWalk = 64

// singleElement reports whether the collection (the value c, in its function) has one element for sure (see above).
func (k *seqKeeper) singleElement(c *sg.Value) bool {
	root := c
	for i := 0; root.Kind == sg.KResult && root.Instr != nil && root.Instr.Op == ir.OpCopy && len(root.Instr.Args) == 1; i++ {
		if i == 8 {
			return false
		}
		root = root.Instr.Args[0]
	}
	def := root.Instr
	if root.Kind != sg.KResult || def == nil || def.Block == nil || def.Block.Func == nil {
		return false
	}
	fn := def.Block.Func
	want := 1 // the writes that the function makes into the collection
	if def.Op == ir.OpCall && isStreamFromIterable(def) {
		// a stream made from a list that the function makes: the elements are the list's, and the stream is read only here
		if !k.streamReadHere(def, fn) {
			return false
		}
		root = def.Args[0]
		for i := 0; root.Kind == sg.KResult && root.Instr != nil && root.Instr.Op == ir.OpCopy && len(root.Instr.Args) == 1; i++ {
			if i == 8 {
				return false
			}
			root = root.Instr.Args[0]
		}
		def = root.Instr
		if root.Kind != sg.KResult || def == nil || def.Block == nil || def.Block.Func != fn {
			return false
		}
	}
	switch {
	case def.Op == ir.OpAlloc && root.Class == ir.ClassContainer && !isGeneratedResult(root):
	case def.Op == ir.OpCall && delegate(def) != nil && k.genYields(delegate(def)) == 1:
		want = 0
	default:
		return false
	}
	writes, ok := k.allocWrites(root, fn, false)
	return ok && writes == want
}

// allocWrites walks the uses of the collection root (in fn), as singleElement says, and counts the writes into it. phis lets a φ
// that takes it be used as a copy of it (a write through the φ is counted for each collection the φ may be).
func (k *seqKeeper) allocWrites(root *sg.Value, fn *sg.Func, phis bool) (int, bool) {
	uses := k.useMap(fn)
	set := map[*sg.Value]bool{root: true}
	queue := []*sg.Value{root}
	writes := 0
	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]
		for _, u := range uses[v] {
			if len(set) > maxDartWalk || len(uses[v]) > maxDartWalk {
				return 0, false
			}
			switch {
			case (u.Op == ir.OpCopy && len(u.Args) == 1 || phis && u.Op == sg.OpPhi) && len(u.Dsts) == 1:
				if !set[u.Dsts[0]] {
					set[u.Dsts[0]] = true
					queue = append(queue, u.Dsts[0])
				}
			case u.Op == ir.OpIndexStore && len(u.Args) == 3 && u.Args[0] == v && !(u.IR != nil && u.IR.Keyed):
				if set[u.Args[1]] || set[u.Args[2]] || inLoop(u.Block) {
					return 0, false
				}
				writes++
			case u.Op == ir.OpIndexLoad && len(u.Args) >= 1 && u.Args[0] == v && !hasSet(u.Args[1:], set):
			case u.Op == ir.OpCall && u.Callee != nil && u.Callee.Symbol == symRangeStart && len(u.Args) == 1:
			case isStreamFromIterable(u) && u.Args[0] == v && k.streamReadHere(u, fn):
			default:
				return 0, false
			}
		}
	}
	return writes, true
}

// symStreamFromIterable is the stream that gives the elements of a list, in order, one by one.
const symStreamFromIterable = "dart:async#Stream.fromIterable"

// isStreamFromIterable reports whether the instruction is `Stream.fromIterable(list)` with the list as its one argument.
func isStreamFromIterable(in *sg.Instr) bool {
	return in.Op == ir.OpCall && in.Callee != nil && in.Callee.Symbol == symStreamFromIterable && len(in.Args) == 1 && len(in.Dsts) == 1
}

// streamReadHere reports whether the stream that the call gives (in fn) is used by nothing but copies of it and the start of
// a loop over it: it is not given to another function, a closure or a return, so nothing else can read it or add to it.
func (k *seqKeeper) streamReadHere(call *sg.Instr, fn *sg.Func) bool {
	w, ok := k.allocWrites(call.Dsts[0], fn, false)
	return ok && w == 0
}

// fewElements reports whether the collection c (through copies) is a φ of lists or sets that its function makes, each written
// to by at most one index_store that is not in a loop and used as singleElement says (a φ of them as a copy): whichever of them
// c is, it has no two elements to be in an order.
func (k *seqKeeper) fewElements(c *sg.Value) bool {
	for i := 0; c.Kind == sg.KResult && c.Instr != nil && c.Instr.Op == ir.OpCopy && len(c.Instr.Args) == 1; i++ {
		if i == 8 {
			return false
		}
		c = c.Instr.Args[0]
	}
	if c.Kind != sg.KPhi || c.Func == nil {
		return false
	}
	fn := c.Func
	var roots []*sg.Value
	seen := map[*sg.Value]bool{}
	var walk func(v *sg.Value) bool
	walk = func(v *sg.Value) bool {
		if seen[v] {
			return true
		}
		seen[v] = true
		in := v.Instr
		switch {
		case len(seen) > maxDartWalk || in == nil:
			return false
		case v.Kind == sg.KPhi:
			for _, a := range in.Args {
				if !walk(a) {
					return false
				}
			}
			return true
		case v.Kind == sg.KResult && in.Op == ir.OpCopy && len(in.Args) == 1:
			return walk(in.Args[0])
		case v.Kind == sg.KResult && in.Op == ir.OpAlloc && v.Class == ir.ClassContainer && !isGeneratedResult(v) && v.Func == fn:
			roots = append(roots, v)
			return true
		}
		return false
	}
	if !walk(c) || len(roots) == 0 {
		return false
	}
	for _, r := range roots {
		if w, ok := k.allocWrites(r, fn, true); !ok || w > 1 {
			return false
		}
	}
	return true
}

func hasSet(vs []*sg.Value, set map[*sg.Value]bool) bool {
	for _, v := range vs {
		if set[v] {
			return true
		}
	}
	return false
}

// useMap is, for each value of the function, the instructions that take it as an argument (kept for the finding).
func (k *seqKeeper) useMap(fn *sg.Func) map[*sg.Value][]*sg.Instr {
	if u, ok := k.uses[fn]; ok {
		return u
	}
	if k.uses == nil {
		k.uses = map[*sg.Func]map[*sg.Value][]*sg.Instr{}
	}
	u := map[*sg.Value][]*sg.Instr{}
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			for _, a := range in.Args {
				if a.Kind == sg.KResult || a.Kind == sg.KPhi {
					u[a] = append(u[a], in)
				}
			}
		}
	}
	k.uses[fn] = u
	return u
}

// genYields is the number of values a call of the generator gives: the stores into what it gives back. It is -1 when the
// function is not a generator, or when that cannot be said from its shape: a `yield` in a loop, a `yield*` of a generator that is not decided
// (a call that is not known, a recursion, a count of -1), a use of the collection that is not a `yield` or the return, or more than a
// few instructions to look at.
func (k *seqKeeper) genYields(fn *sg.Func) int {
	if n, ok := k.gens[fn]; ok {
		return n
	}
	if k.gens == nil {
		k.gens = map[*sg.Func]int{}
	}
	k.gens[fn] = -1 // while it is counted: a generator that gives back to itself (through others) is not decided
	n := k.countYields(fn)
	k.gens[fn] = n
	return n
}

// countYields counts the `yield`s of fn, and a `yield*` (not in a loop) as the number the generator it delegates to gives.
func (k *seqKeeper) countYields(fn *sg.Func) int {
	n := 0
	seen := false
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			for i, a := range in.Args {
				if !isGeneratedResult(a) {
					continue
				}
				seen = true
				switch {
				case in.Op == sg.OpReturn:
				case in.Op == ir.OpIndexStore && len(in.Args) == 3 && i == 0 && !isGeneratedResult(in.Args[1]) && !isGeneratedResult(in.Args[2]):
					if inLoop(in.Block) {
						return -1
					}
					if fromIterNext(in.Args[2]) {
						inner := starGenerator(in.Args[2])
						if inner == nil {
							return -1
						}
						m := k.genYields(inner)
						if m < 0 {
							return -1
						}
						n += m
						continue
					}
					n++
				default:
					return -1
				}
			}
		}
	}
	if !seen {
		return -1
	}
	return n
}

// fromIterNext reports whether the value is what the loop over a collection reads (through copies): the `yield*`.
func fromIterNext(v *sg.Value) bool {
	for i := 0; i < 8; i++ {
		in := v.Instr
		if v.Kind != sg.KResult || in == nil {
			return false
		}
		switch {
		case in.Op == ir.OpCopy && len(in.Args) == 1:
			v = in.Args[0]
		case in.Op == ir.OpCall && in.Callee != nil && (in.Callee.Symbol == symRangeNext || in.Callee.Symbol == symRangeNextS):
			return true
		default:
			return false
		}
	}
	return true // not followed to the end: it may be
}

// starGenerator is the function the `yield*` that stored v delegates to: the loop over the result of a static call. It is nil
// when that is not so (a call that is not known, a collection that is not a call's result).
func starGenerator(v *sg.Value) *sg.Func {
	for i := 0; i < 8; i++ {
		in := v.Instr
		if v.Kind != sg.KResult || in == nil {
			return nil
		}
		switch {
		case in.Op == ir.OpCopy && len(in.Args) == 1:
			v = in.Args[0]
			continue
		case in.Op == ir.OpCall && in.Callee != nil && (in.Callee.Symbol == symRangeNext || in.Callee.Symbol == symRangeNextS) && len(in.Args) == 1:
		default:
			return nil
		}
		it := in.Args[0]
		if it.Kind != sg.KResult || it.Instr == nil || it.Instr.Op != ir.OpCall || it.Instr.Callee == nil ||
			it.Instr.Callee.Symbol != symRangeStart || len(it.Instr.Args) != 1 {
			return nil
		}
		c := it.Instr.Args[0]
		for j := 0; j < 8 && c.Kind == sg.KResult && c.Instr != nil && c.Instr.Op == ir.OpCopy && len(c.Instr.Args) == 1; j++ {
			c = c.Instr.Args[0]
		}
		if c.Kind != sg.KResult || c.Instr == nil || c.Instr.Op != ir.OpCall {
			return nil
		}
		return delegate(c.Instr)
	}
	return nil
}

// delegate is the function a call reaches when that is one function: a static call, or a call of a function value (a local
// function that another captured) that one function flows to. It is nil otherwise, and nil also when the call is a function value
// that has a ValueLimit of any kind (ValuePartial, candidate_limit, ...): its candidates are then not the whole, and a limit that
// is added later is safe too.
func delegate(call *sg.Instr) *sg.Func {
	if call.Static != nil {
		return call.Static
	}
	if call.Callee != nil && call.Callee.Kind == ir.CalleeValue && call.Callee.ValueLimit == "" && len(call.CandidateFns) == 1 && len(call.Candidates) == 1 {
		return call.CandidateFns[0]
	}
	return nil
}
