package sites

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
)

// The condition unless_header_set (model.HeaderSetCond) is read from one function, before the analysis of the flow of
// data: a call of Set with a constant key and a constant value, made on the header map of a response object, that
// runs on every path before the call of the sink on that object. It is a fact about the order of the calls in the
// function, and it is read only when nothing else can change what it says:
//
//   - the object and its header map are only passed to calls (never stored in a field, captured by a closure,
//     returned, converted to a type of another kind), so every use of them is seen;
//   - the Set dominates the sink: it is on every path from the entry to the call;
//   - no other call that is given the object or the header map can run between the Set and the sink, or before the
//     Set (a call may write the headers out, or set the header again); the calls of the sinks that carry this same
//     condition are only writes and may run after the Set.
//
// A writer that is received as another type than the one of the sink's when_arg_type is followed back to the responses
// it can be (headerorigin.go).
//
// A sink that is not so read stays a sink.

// headerFn is what is known of one function for the condition: where its instructions are, and what uses each local.
type headerFn struct {
	fn    *ir.Func
	idx   map[ir.BlockID]int
	def   map[ir.LocalID]instrLoc // the one instruction that writes a local
	multi map[ir.LocalID]bool     // a local that more than one instruction writes
	uses  map[ir.LocalID][]instrLoc
	reach map[int][]bool // blocks reachable by one step or more, by block index (read on first use)
	keys  map[ir.LocalID]keyAt
}

type instrLoc struct{ b, i int }

type keyAt struct {
	key ir.LocalID
	ok  bool
}

func newHeaderFn(fn *ir.Func) *headerFn {
	h := &headerFn{fn: fn, idx: map[ir.BlockID]int{}, def: map[ir.LocalID]instrLoc{}, multi: map[ir.LocalID]bool{},
		uses: map[ir.LocalID][]instrLoc{}, reach: map[int][]bool{}, keys: map[ir.LocalID]keyAt{}}
	for bi, b := range fn.Blocks {
		h.idx[b.ID] = bi
		for ii, in := range b.Instrs {
			for _, d := range in.Dsts {
				if _, dup := h.def[d]; dup {
					h.multi[d] = true
				}
				h.def[d] = instrLoc{bi, ii}
			}
			for _, a := range in.Args {
				h.uses[a] = append(h.uses[a], instrLoc{bi, ii})
			}
		}
	}
	return h
}

func (h *headerFn) instr(l instrLoc) ir.Instr { return h.fn.Blocks[l.b].Instrs[l.i] }

// identityConvert: a conversion that keeps the value (the same object seen as another interface).
func identityConvert(in ir.Instr) bool {
	return in.Op == ir.OpCopy || (in.Op == ir.OpConvert && (in.Operator == "make_interface" || in.Operator == "change_interface"))
}

// stableCell: a local variable that is written once and otherwise only read: its value is the stored one.
func (h *headerFn) stableCell(c ir.LocalID) (ir.LocalID, bool) {
	dl, ok := h.def[c]
	if !ok || h.multi[c] || h.instr(dl).Op != ir.OpAlloc {
		return 0, false
	}
	var stored ir.LocalID
	stores := 0
	for _, u := range h.uses[c] {
		in := h.instr(u)
		switch {
		case in.Op == ir.OpLoad && len(in.Args) == 1:
		case in.Op == ir.OpStore && len(in.Args) == 2 && in.Args[0] == c && in.Args[1] != c:
			stores++
			stored = in.Args[1]
		default:
			return 0, false
		}
	}
	return stored, stores == 1
}

// key names the object that the local is: a local that holds a value that was written once, seen through the loads
// of a variable that is written once and through the conversions that keep the value.
func (h *headerFn) key(l ir.LocalID) (ir.LocalID, bool) {
	return h.keyDepth(l, 0)
}

func (h *headerFn) keyDepth(l ir.LocalID, depth int) (ir.LocalID, bool) {
	if k, seen := h.keys[l]; seen {
		return k.key, k.ok
	}
	key, ok := ir.LocalID(0), false
	if dl, has := h.def[l]; has && !h.multi[l] && depth < 8 {
		in := h.instr(dl)
		switch {
		case in.Op == ir.OpLoad && len(in.Args) == 1:
			if v, stable := h.stableCell(in.Args[0]); stable {
				key, ok = h.keyDepth(v, depth+1)
			}
		case identityConvert(in) && len(in.Args) == 1:
			key, ok = h.keyDepth(in.Args[0], depth+1)
		default:
			key, ok = l, true
		}
	}
	h.keys[l] = keyAt{key, ok}
	return key, ok
}

// blockReach: the blocks that can be reached from block b by one edge or more.
func (h *headerFn) blockReach(b int) []bool {
	if r, ok := h.reach[b]; ok {
		return r
	}
	seen := make([]bool, len(h.fn.Blocks))
	var stack []int
	push := func(from int) {
		for _, e := range h.fn.Blocks[from].Succs {
			if t, ok := h.idx[e.To]; ok && !seen[t] {
				seen[t] = true
				stack = append(stack, t)
			}
		}
	}
	push(b)
	for len(stack) > 0 {
		x := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		push(x)
	}
	h.reach[b] = seen
	return seen
}

// reaches: the instruction b can run after the instruction a has run.
func (h *headerFn) reaches(a, b instrLoc) bool {
	if a.b == b.b && a.i < b.i {
		return true
	}
	return h.blockReach(a.b)[b.b]
}

// dominates: the instruction a is run on every path to the instruction b.
func (h *headerFn) dominates(a, b instrLoc) bool {
	if a.b == b.b {
		return a.i < b.i
	}
	seen := make([]bool, len(h.fn.Blocks))
	var stack []int
	visit := func(x int) {
		if x != a.b && !seen[x] {
			seen[x] = true
			stack = append(stack, x)
		}
	}
	roots := h.fn.Roots
	if len(roots) == 0 {
		visit(0)
	}
	for _, r := range roots {
		if x, ok := h.idx[r]; ok {
			visit(x)
		}
	}
	for len(stack) > 0 {
		x := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, e := range h.fn.Blocks[x].Succs {
			if t, ok := h.idx[e.To]; ok {
				visit(t)
			}
		}
	}
	return !seen[b.b]
}

// locate finds the call that the sink instruction is: the same call, with the same operands.
func (h *headerFn) locate(in ir.Instr) (instrLoc, bool) {
	var at instrLoc
	n := 0
	for bi, b := range h.fn.Blocks {
		for ii, c := range b.Instrs {
			if c.Op == ir.OpCall && c.Pos == in.Pos && len(c.Args) == len(in.Args) && sameLocals(c.Args, in.Args) && sameLocals(c.Dsts, in.Dsts) {
				at = instrLoc{bi, ii}
				n++
			}
		}
	}
	return at, n == 1
}

func sameLocals(a, b []ir.LocalID) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// headerRead is what the condition says of a call.
type headerRead int

const (
	headerNotSet headerRead = iota // the sink stays
	headerSet                      // the condition holds: no sink
	headerUnread                   // every response that is seen has the Set, but the writer may be another: the sink stays with a note
)

// headerSetHolds reports whether the condition holds at the call. typ is the sink's when_arg_type, or nil.
func (e *entryEnv) headerSetHolds(fn *ir.Func, in ir.Instr, hasRecv bool, c *model.HeaderSetCond, typ *model.ArgTypeCond, canon ir.TypeCanon) headerRead {
	if e == nil || in.Op != ir.OpCall {
		return headerNotSet
	}
	off := 0
	if hasRecv {
		off = 1
	}
	obj := -1
	if c.Recv {
		if hasRecv {
			obj = 0
		}
	} else if c.Arg != nil {
		obj = *c.Arg + off
	}
	if obj < 0 || obj >= len(in.Args) {
		return headerNotSet
	}
	h := e.headerFor(fn)
	z, ok := h.locate(in)
	if !ok {
		return headerNotSet
	}
	if typ != nil && !typ.HoldsWith(string(fn.Locals[in.Args[obj]].Type), canon) && (typ.Recv && obj == 0 || !typ.Recv && obj == typ.Arg+off) {
		return e.tracedHeaderSet(h, z, in.Args[obj], c, typ, canon)
	}
	objKey, ok := h.key(in.Args[obj])
	if !ok || !h.setDominates(z, objKey, c, e.writers) {
		return headerNotSet
	}
	return headerSet
}

// headerFor is the reading of the function, kept for the next sink of the same function.
func (e *entryEnv) headerFor(fn *ir.Func) *headerFn {
	if e.lastHeader == nil || e.lastHeader.fn != fn {
		e.lastHeader = newHeaderFn(fn)
	}
	return e.lastHeader
}

type touchKind int

const (
	touchAccessor touchKind = iota // Via on the object: gives the header map, changes nothing
	touchGoodSet                   // Set of the key to a value of the list
	touchSet                       // another Set on the header map (it may change the key)
	touchWriter                    // a call of a sink that carries this condition
	touchSeal                      // the call that sends the headers (Seal): harmless after the Set, it voids a Set that comes after it
	touchOther                     // a call that is given the object or the header map, and may do anything to them
)

type touch struct {
	at   instrLoc
	kind touchKind
}

// setDominates reads every use of the object and of its header maps, and tells whether a good Set runs before the
// sink z with nothing in the way.
func (h *headerFn) setDominates(z instrLoc, objKey ir.LocalID, c *model.HeaderSetCond, writers map[string]bool) bool {
	cond := c.Entry()
	// the header maps: the results of Via on the object
	hdrKeys := map[ir.LocalID]bool{}
	for _, b := range h.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op != ir.OpCall || in.Callee == nil || in.Callee.Symbol != c.Via || len(in.Args) == 0 || len(in.Dsts) == 0 {
				continue
			}
			if k, ok := h.key(in.Args[0]); ok && k == objKey {
				if hk, ok := h.key(in.Dsts[0]); ok {
					hdrKeys[hk] = true
				}
			}
		}
	}
	if len(hdrKeys) == 0 {
		return false
	}
	exact := func(l ir.LocalID) bool {
		k, ok := h.key(l)
		return ok && k == objKey
	}
	// every use of a local that is the object or a header map
	var touches []touch
	for bi, b := range h.fn.Blocks {
		for _, v := range b.Term.Values {
			if k, ok := h.key(v); ok && (k == objKey || hdrKeys[k]) {
				return false // returned
			}
		}
		for ii, in := range b.Instrs {
			derived := false
			objArg := false
			for _, a := range in.Args {
				k, ok := h.key(a)
				if !ok {
					continue
				}
				if k == objKey {
					derived, objArg = true, true
				} else if hdrKeys[k] {
					derived = true
				}
			}
			if !derived {
				continue
			}
			at := instrLoc{bi, ii}
			switch {
			case in.Op == ir.OpLoad || identityConvert(in):
				// the value seen again: its uses are read through its key
			case in.Op == ir.OpStore && len(in.Args) == 2:
				if _, stable := h.stableCell(in.Args[0]); !stable {
					return false
				}
			case in.Op == ir.OpCall && in.Callee != nil:
				touches = append(touches, touch{at, h.classify(in, objArg, exact, hdrKeys, c, cond, writers)})
			default:
				return false // stored in a field, captured, asserted to another type, ...
			}
		}
	}
	return h.goodSet(z, touches)
}

// goodSet: some good Set runs on every path before the sink z, with nothing in the way.
func (h *headerFn) goodSet(z instrLoc, touches []touch) bool {
	for _, s := range touches {
		if s.kind != touchGoodSet || !h.dominates(s.at, z) {
			continue
		}
		if h.clear(s, z, touches) {
			return true
		}
	}
	return false
}

// classify says what a call does with the object: exact tells a local that is the object and nothing else.
func (h *headerFn) classify(in ir.Instr, objArg bool, exact func(ir.LocalID) bool, hdrKeys map[ir.LocalID]bool, c *model.HeaderSetCond, cond *model.ArgEntryCond, writers map[string]bool) touchKind {
	sym := in.Callee.Symbol
	switch {
	case sym == c.Via && len(in.Args) > 0 && exact(in.Args[0]):
		return touchAccessor
	case sym == c.Set && len(in.Args) == 3:
		if k, ok := h.key(in.Args[0]); !ok || !hdrKeys[k] {
			return touchOther
		}
		key, kok := constStringOf(h, in.Args[1])
		if !kok {
			return touchSet
		}
		if !cond.KeyMatches(key) {
			return touchAccessor // another header: Content-Type is not what it sets
		}
		if val, vok := constStringOf(h, in.Args[2]); vok && cond.ValueMatches(val) {
			return touchGoodSet
		}
		return touchSet
	case writers[sym] && objArg:
		return touchWriter
	case c.Seal != "" && sym == c.Seal && len(in.Args) > 0 && exact(in.Args[0]):
		return touchSeal
	}
	return touchOther
}

// clear: nothing in the way of the Set s to the sink z.
func (h *headerFn) clear(s touch, z instrLoc, touches []touch) bool {
	for _, x := range touches {
		if x.at == s.at || x.at == z {
			continue
		}
		between := h.reaches(s.at, x.at) && h.reaches(x.at, z)
		before := h.reaches(x.at, s.at)
		switch x.kind {
		case touchAccessor, touchGoodSet:
		case touchSet:
			if between {
				return false
			}
		case touchWriter, touchSeal:
			if before {
				return false
			}
		default:
			if between || before {
				return false
			}
		}
	}
	return true
}

// constStringOf is the constant string that a local holds.
func constStringOf(h *headerFn, l ir.LocalID) (string, bool) {
	dl, ok := h.def[l]
	if !ok || h.multi[l] {
		return "", false
	}
	def := h.instr(dl)
	if def.Op != ir.OpConst || def.Const == nil || def.Const.Kind != ir.ConstString || def.Const.Truncated {
		return "", false
	}
	return def.Const.Value, true
}

// argValueHolds reports whether the argument of the call is a constant of the list.
func (e *entryEnv) argValueHolds(fn *ir.Func, in ir.Instr, hasRecv bool, c *model.ArgValueCond) bool {
	if e == nil {
		return false
	}
	off := 0
	if hasRecv {
		off = 1
	}
	at := c.Arg + off
	if at >= len(in.Args) {
		return false
	}
	v, ok := constString(fn, in.Args[at])
	return ok && c.ValueMatches(v)
}
