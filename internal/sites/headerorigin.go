package sites

import (
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
)

// The writer of a sink that carries a header condition can be a response received as another type (when_arg_type: an
// http.ResponseWriter written to as an io.Writer). The condition then follows the writer back to the responses it can
// be, through conversions, variables, merges and closures that only write to it, and needs a good Set on every one of
// them. A value that may be a response made elsewhere (a parameter, a field, a result) cannot be followed: the
// condition does not hold, and a sink of `not_when` says so when every response that is seen has its Set.

// writerTrace follows the values of one function, for one condition on the type of the writer.
type writerTrace struct {
	e     *entryEnv
	h     *headerFn
	typ   *model.ArgTypeCond
	canon ir.TypeCanon
	defs  map[ir.LocalID][]instrLoc // every instruction that writes a local
}

func newWriterTrace(e *entryEnv, h *headerFn, typ *model.ArgTypeCond, canon ir.TypeCanon) *writerTrace {
	t := &writerTrace{e: e, h: h, typ: typ, canon: canon, defs: map[ir.LocalID][]instrLoc{}}
	for bi, b := range h.fn.Blocks {
		for ii, in := range b.Instrs {
			for _, d := range in.Dsts {
				t.defs[d] = append(t.defs[d], instrLoc{bi, ii})
			}
		}
	}
	return t
}

// origin is what a local can be: the responses (the locals where they are first seen), and whether it may also be one
// that cannot be followed.
type origin struct {
	roots    []ir.LocalID
	untraced bool
}

func (t *writerTrace) holds(l ir.LocalID) bool {
	return t.typ.HoldsWith(string(t.h.fn.Locals[l].Type), t.canon)
}

func (t *writerTrace) mayBeResponse(l ir.LocalID) bool {
	return t.holds(l) || t.e.mayCarry(t.typ, string(t.h.fn.Locals[l].Type), t.canon)
}

// origin follows the local back.
func (t *writerTrace) origin(l ir.LocalID) origin {
	return t.originFrom(l, map[ir.LocalID]*origin{})
}

// originFrom is origin; asserted holds what each type assertion was followed to, nil while it is being followed (a loop
// comes back to it). Each is followed once: following it again at every use grows exponentially with the assertions.
func (t *writerTrace) originFrom(l ir.LocalID, asserted map[ir.LocalID]*origin) origin {
	var o origin
	seen := map[ir.LocalID]bool{}
	work := []ir.LocalID{l}
	// end: a value that is made by something that is not followed
	end := func(l ir.LocalID) {
		switch {
		case t.holds(l):
			if !slices.Contains(o.roots, l) {
				o.roots = append(o.roots, l)
			}
		case t.mayBeResponse(l):
			o.untraced = true
		}
	}
	for len(work) > 0 {
		l := work[len(work)-1]
		work = work[:len(work)-1]
		if seen[l] {
			continue
		}
		seen[l] = true
		if len(t.defs[l]) == 0 {
			end(l)
		}
		for _, at := range t.defs[l] {
			in := t.h.instr(at)
			switch {
			case in.Op == ir.OpConst:
			case in.Op == ir.OpConvert && in.Operator == "make_interface" && len(in.Args) == 1:
				if t.holds(in.Args[0]) {
					work = append(work, in.Args[0])
				}
			case in.Op == ir.OpTypeAssert && len(in.Args) == 1 && t.holds(l):
				from, ok := asserted[l]
				if !ok {
					asserted[l] = nil
					got := t.originFrom(in.Args[0], asserted)
					// with no response behind it, the asserted value is where the response is first seen
					if len(got.roots) == 0 {
						got = origin{roots: []ir.LocalID{l}}
					}
					from = &got
					asserted[l] = from
				}
				if from == nil {
					continue
				}
				for _, r := range from.roots {
					if !slices.Contains(o.roots, r) {
						o.roots = append(o.roots, r)
					}
				}
				o.untraced = o.untraced || from.untraced
			case (in.Op == ir.OpConvert || in.Op == ir.OpCopy || in.Op == ir.OpTypeAssert) && len(in.Args) == 1:
				work = append(work, in.Args[0])
			case in.Op == ir.OpLoad && len(in.Args) == 1 && t.localCell(in.Args[0]):
				stored, escapes := t.cell(in.Args[0])
				work = append(work, stored...)
				if escapes && t.mayBeResponse(l) {
					o.untraced = true
				}
			case in.Op == ir.OpGlobalLoad && !t.e.assignedAtRunTime(in.Global):
				// a variable of the package that the program never assigns (io.Discard) holds no response of a request
			default:
				end(l)
			}
		}
	}
	return o
}

// assignedAtRunTime says whether a function of the project assigns the top-level variable outside its initializer, or
// takes its address, through which it can be assigned.
func (e *entryEnv) assignedAtRunTime(name string) bool {
	pkg := pkgPrefix(name)
	facts, ok := e.byPkg[pkg]
	if !ok {
		facts = e.scan(pkg)
		e.byPkg[pkg] = facts
	}
	g := facts[name]
	return g != nil && (g.addressed || g.stores > 0 && (g.stores != 1 || g.initFn == ""))
}

// localCell says whether the local is the address of a variable that this function makes.
func (t *writerTrace) localCell(c ir.LocalID) bool {
	d := t.defs[c]
	return len(d) == 1 && t.h.instr(d[0]).Op == ir.OpAlloc
}

// cell gives the values that the function stores into the variable, and whether something else may store into it.
func (t *writerTrace) cell(c ir.LocalID) (stored []ir.LocalID, escapes bool) {
	for _, u := range t.h.uses[c] {
		in := t.h.instr(u)
		switch {
		case in.Op == ir.OpLoad:
		case in.Op == ir.OpStore && len(in.Args) == 2 && in.Args[0] == c && in.Args[1] != c:
			stored = append(stored, in.Args[1])
		case in.Op == ir.OpMakeClosure:
			for k, a := range in.Args {
				if a == c {
					if reads, _ := t.closureUse(in, k); !reads {
						escapes = true
					}
				}
			}
		default:
			escapes = true
		}
	}
	return stored, escapes
}

// closureUse reads what the closure does with the k-th variable that it captures: whether it only reads it, and whether
// it only writes to what it reads there with the calls that carry the condition.
func (t *writerTrace) closureUse(mk ir.Instr, k int) (reads, writes bool) {
	ref, ok := t.e.irsrc.Lookup(mk.Func)
	if !ok {
		return false, false
	}
	fn := ir.Must(t.e.irsrc, ref)
	param, n := -1, 0
	for i, p := range fn.Params {
		if !p.Captured {
			continue
		}
		if n == k {
			param = i
			break
		}
		n++
	}
	if param < 0 {
		return false, false
	}
	h := newHeaderFn(fn)
	var cell ir.LocalID
	found := false
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op == ir.OpParam && in.Index == param && len(in.Dsts) == 1 {
				cell, found = in.Dsts[0], true
			}
		}
	}
	if !found {
		return false, false
	}
	var values []ir.LocalID
	for _, u := range h.uses[cell] {
		in := h.instr(u)
		if in.Op != ir.OpLoad || len(in.Dsts) != 1 {
			return false, false
		}
		values = append(values, in.Dsts[0])
	}
	for len(values) > 0 {
		v := values[len(values)-1]
		values = values[:len(values)-1]
		for _, b := range fn.Blocks {
			if slices.Contains(b.Term.Values, v) {
				return true, false
			}
		}
		for _, u := range h.uses[v] {
			in := h.instr(u)
			switch {
			case identityConvert(in) && len(in.Dsts) == 1:
				values = append(values, in.Dsts[0])
			case in.Op == ir.OpCall && in.Callee != nil && t.e.writers[in.Callee.Symbol]:
			default:
				return true, false
			}
		}
	}
	return true, true
}

// derived are the locals that may hold the response root, and the variables that it may be stored in.
func (t *writerTrace) derived(root ir.LocalID) (values, cells map[ir.LocalID]bool) {
	values, cells = map[ir.LocalID]bool{root: true}, map[ir.LocalID]bool{}
	work := []ir.LocalID{root}
	add := func(l ir.LocalID) {
		if !values[l] {
			values[l] = true
			work = append(work, l)
		}
	}
	for len(work) > 0 {
		v := work[len(work)-1]
		work = work[:len(work)-1]
		for _, u := range t.h.uses[v] {
			in := t.h.instr(u)
			switch {
			case (in.Op == ir.OpConvert || in.Op == ir.OpCopy || in.Op == ir.OpTypeAssert) && len(in.Args) == 1 && len(in.Dsts) > 0:
				add(in.Dsts[0])
			case in.Op == ir.OpStore && len(in.Args) == 2 && in.Args[1] == v && t.localCell(in.Args[0]):
				c := in.Args[0]
				if cells[c] {
					continue
				}
				cells[c] = true
				for _, cu := range t.h.uses[c] {
					if l := t.h.instr(cu); l.Op == ir.OpLoad && len(l.Dsts) == 1 {
						add(l.Dsts[0])
					}
				}
			}
		}
	}
	return values, cells
}

// setDominates is headerFn.setDominates for the response root, which may be held by several locals and variables: the
// header map is taken only from a local that is the response and nothing else.
func (t *writerTrace) setDominates(z instrLoc, root ir.LocalID, c *model.HeaderSetCond) bool {
	h, writers, cond := t.h, t.e.writers, c.Entry()
	exact := func(l ir.LocalID) bool {
		o := t.origin(l)
		return !o.untraced && len(o.roots) == 1 && o.roots[0] == root
	}
	values, cells := t.derived(root)
	hdrKeys := map[ir.LocalID]bool{}
	for _, b := range h.fn.Blocks {
		for _, in := range b.Instrs {
			if in.Op != ir.OpCall || in.Callee == nil || in.Callee.Symbol != c.Via || len(in.Args) == 0 || len(in.Dsts) == 0 {
				continue
			}
			if values[in.Args[0]] && exact(in.Args[0]) {
				if hk, ok := h.key(in.Dsts[0]); ok {
					hdrKeys[hk] = true
				}
			}
		}
	}
	if len(hdrKeys) == 0 {
		return false
	}
	isHeader := func(l ir.LocalID) bool {
		k, ok := h.key(l)
		return ok && hdrKeys[k]
	}
	var touches []touch
	for bi, b := range h.fn.Blocks {
		for _, v := range b.Term.Values {
			if values[v] || cells[v] || isHeader(v) {
				return false // returned
			}
		}
		for ii, in := range b.Instrs {
			at := instrLoc{bi, ii}
			derived, objArg := false, false
			for k, a := range in.Args {
				switch {
				case cells[a]:
					switch {
					case in.Op == ir.OpLoad, in.Op == ir.OpStore && k == 0:
					case in.Op == ir.OpMakeClosure:
						kind := touchOther
						if _, writes := t.closureUse(in, k); writes {
							kind = touchWriter
						}
						touches = append(touches, touch{at, kind})
					default:
						return false // the address of the variable goes elsewhere
					}
				case values[a]:
					derived, objArg = true, true
				case isHeader(a):
					derived = true
				}
			}
			if !derived {
				continue
			}
			switch {
			case in.Op == ir.OpLoad || in.Op == ir.OpTypeAssert || in.Op == ir.OpConvert || in.Op == ir.OpCopy:
				// the value seen again: it is in values
			case in.Op == ir.OpStore && len(in.Args) == 2:
				if _, stable := h.stableCell(in.Args[0]); !stable && !cells[in.Args[0]] {
					return false
				}
			case in.Op == ir.OpCall && in.Callee != nil:
				touches = append(touches, touch{at, h.classify(in, objArg, exact, hdrKeys, c, cond, writers)})
			default:
				return false
			}
		}
	}
	return h.goodSet(z, touches)
}

// tracedHeaderSet reads the condition on the responses that the writer l can be.
func (e *entryEnv) tracedHeaderSet(h *headerFn, z instrLoc, l ir.LocalID, c *model.HeaderSetCond, typ *model.ArgTypeCond, canon ir.TypeCanon) headerRead {
	t := newWriterTrace(e, h, typ, canon)
	o := t.origin(l)
	if len(o.roots) == 0 {
		return headerNotSet
	}
	for _, root := range o.roots {
		if !t.setDominates(z, root, c) {
			return headerNotSet
		}
	}
	if o.untraced {
		return headerUnread
	}
	return headerSet
}
