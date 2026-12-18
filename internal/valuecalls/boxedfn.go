package valuecalls

import (
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/irssa"
)

// A function that a struct holds (`f: Box<dyn FnMut(i64)>`, called `(self.f)(x)`) is called through the impl of the box,
// which the extractor of Rust names and nobody has written: the call is a static one to a function with no body, and
// the analysis can only say that the library call is not modelled. What flows to the receiver is what the narrowing of
// Fn::call follows (narrow.go: the fields of the structs of the program, `Box::new` and the parameters whose callers are
// all known), so the call is given those closures as its candidates, as a call through a type parameter has. When the walk
// cannot follow the value (an address that is given away, a list, a store that is not a function) the call is left as it
// was: the unmodelled call, with its uncertainty, which is never quieter than a resolved one.

// resolveBoxedCalls makes the calls that the walk has followed into calls of the closures that it found.
func (n *narrower) resolveBoxedCalls(sites []*callSite) {
	type resolved struct {
		site callSite
		nr   boxedNarrowing
	}
	var done []resolved
	for _, c := range sites {
		in := &n.r.fn(c.ref).Blocks[c.b].Instrs[c.i]
		if f, _ := ir.Get(n.r.src, in.Callee.Func); f != nil {
			continue // an impl that is written in the program is read, not guessed
		}
		if nr := n.decideBoxed(c, in); nr != nil {
			done = append(done, resolved{*c, *nr})
		} else if ps := n.boxedUnresolved(c); ps != nil {
			// the box is what a parameter holds (through its fields), or a global variable holds, and the walk found no function: a
			// caller that passes something there, or calls this function when it is the global, is told (taint, UnresolvedParams), as
			// for a call of a function value that no function reaches
			in.Callee.ValueUnresolvedParams = ps
			ir.Update(n.r.src, c.ref, n.r.fn(c.ref), c.b, c.i)
		}
	}
	for _, d := range done {
		fn := n.r.fn(d.site.ref)
		c := fn.Blocks[d.site.b].Instrs[d.site.i].Callee
		c.Kind = ir.CalleeDynamic
		c.Func = ""
		c.Candidates = d.nr.keep
		c.NarrowedFrom = d.nr.from
		c.NarrowBasis = d.nr.basis
		c.NarrowFrom = d.nr.fromText
		c.CandParam = d.nr.param
		c.RecvBox = true
		ir.Update(n.r.src, d.site.ref, fn, d.site.b, d.site.i)
	}
}

// boxedUnresolved says where the box that the call at c calls comes from, when the walk found no function: the parameters whose fields
// hold it, and (as -1, ir.UnresolvedGlobal) a global variable (`G.lock().unwrap().as_ref().unwrap()`), where no caller passes it. The
// box is followed through the address of a field, an Option, a lock and a guard that holds it; a value that is anything else is not
// told (nil).
func (n *narrower) boxedUnresolved(c *callSite) []int {
	cfn := n.r.fn(c.ref)
	form := n.r.form(cfn)
	if form == nil {
		return nil
	}
	w := &boxWalk{cfn: cfn, form: form, param: -1, ok: true, seen: map[irssa.Ref]bool{}}
	w.walk(form.Operand(c.b, c.i, 0))
	if !w.ok {
		return nil
	}
	var out []int
	if w.param >= 0 {
		out = append(out, w.param)
	}
	if w.global {
		out = append(out, ir.UnresolvedGlobal)
	}
	return out
}

// boxWalk is the walk of boxedUnresolved.
type boxWalk struct {
	cfn    *ir.Func
	form   *irssa.Form
	param  int
	global bool
	ok     bool
	seen   map[irssa.Ref]bool
}

func (w *boxWalk) walk(ref irssa.Ref) {
	if w.seen[ref] || !w.ok {
		return
	}
	w.seen[ref] = true
	if ref.Kind != irssa.RefInstr {
		w.ok = false
		return
	}
	in := &w.cfn.Blocks[ref.Block].Instrs[ref.Index]
	switch {
	case in.Op == ir.OpParam && in.Index < declared(w.cfn):
		if w.param >= 0 && w.param != in.Index {
			w.ok = false
		}
		w.param = in.Index
	case in.Op == ir.OpAddrOf && in.Global != "":
		w.global = true
	case in.Op == ir.OpAlloc:
		// a guard or a cell that the function fills: what is stored to it
		w.stored(in)
	case in.Op == ir.OpCopy && !in.View, in.Op == ir.OpConvert, in.Op == ir.OpLoad, in.Op == ir.OpFieldLoad, isBoxHolderCall(in),
		in.Op == ir.OpAddrOf && len(in.Path) > 0:
		if len(in.Args) == 0 {
			w.ok = false
			return
		}
		w.walk(w.form.Operand(ref.Block, ref.Index, 0))
	default:
		w.ok = false
	}
}

// stored walks the values that the function stores to the alloc.
func (w *boxWalk) stored(alloc *ir.Instr) {
	if len(alloc.Dsts) != 1 {
		w.ok = false
		return
	}
	found := false
	for bi := range w.cfn.Blocks {
		for ii := range w.cfn.Blocks[bi].Instrs {
			st := &w.cfn.Blocks[bi].Instrs[ii]
			if st.Op == ir.OpStore && len(st.Args) == 2 && st.Args[0] == alloc.Dsts[0] {
				found = true
				w.walk(w.form.Operand(bi, ii, 1))
			}
		}
	}
	if !found {
		w.ok = false
	}
}

// isBoxHolderCall: a call of std that gives back what its receiver holds, whatever else it does: `as_ref`, `as_mut`, `unwrap` and
// `expect` of an Option or a Result, the lock of a Mutex or a RwLock, and the deref of a guard.
func isBoxHolderCall(in *ir.Instr) bool {
	if in.Op != ir.OpCall || in.Callee == nil || in.Callee.Kind != ir.CalleeStatic {
		return false
	}
	switch in.Callee.Symbol {
	case "std::option::Option::as_ref", "std::option::Option::as_mut", "std::option::Option::unwrap", "std::option::Option::expect",
		"std::result::Result::unwrap", "std::result::Result::expect",
		"std::sync::Mutex::lock", "std::sync::RwLock::read", "std::sync::RwLock::write",
		"std::ops::Deref::deref", "std::ops::DerefMut::deref_mut":
		return true
	}
	return false
}

type boxedNarrowing struct {
	keep     []ir.FuncID
	from     int
	basis    string
	fromText string
	param    map[ir.FuncID]int
}

func (n *narrower) decideBoxed(c *callSite, in *ir.Instr) *boxedNarrowing {
	cfn := n.r.fn(c.ref)
	form := n.r.form(cfn)
	if form == nil {
		return nil
	}
	t := &trace{n: n, found: map[ir.FuncID]bool{}, seen: map[narrowSeen]bool{}, home: cfn, cur: -1, via: map[ir.FuncID]int{}}
	t.origins(cfn, form.Operand(c.b, c.i, 0), 0)

	if t.fail != "" || len(t.found) == 0 || len(t.found) > ir.NarrowOriginMost {
		return nil
	}
	var keep []ir.FuncID
	for id := range t.found {
		f, _ := ir.Get(n.r.src, id)
		// a closure takes its environment, then the arguments the call passes after the receiver; a function item takes the
		// arguments only (the analysis leaves the receiver out for it, summary_apply.go); a value of another shape is not
		// called this way
		if f == nil || declared(f) != len(in.Args)-boxedRecvOf(id) {
			return nil
		}
		keep = append(keep, id)
	}
	sort.Slice(keep, func(i, j int) bool { return keep[i] < keep[j] })
	from := "the closure is made in the function"
	if len(t.named) > 0 {
		sort.Strings(t.named)
		from = "the function given as " + strings.Join(dedup(t.named), ", ") + ", from the callers that pass it"
	}
	var param map[ir.FuncID]int
	for _, id := range keep {
		if p, ok := t.via[id]; ok && p >= 0 {
			if param == nil {
				param = map[ir.FuncID]int{}
			}
			param[id] = p
		}
	}
	return &boxedNarrowing{keep: keep, from: n.closuresOfArity(len(in.Args)), basis: t.basis, fromText: from, param: param}
}

// closuresOfArity is how many closures of the program take as many parameters (the environment and the arguments): what a
// call through a box was taken to reach before it was followed.
func (n *narrower) closuresOfArity(arity int) int {
	if n.arity == nil {
		n.arity = map[int]int{}
		ir.Walk(n.r.src, func(_ ir.Ref, f *ir.Func) {
			if ir.IsClosureID(string(f.ID)) {
				n.arity[declared(f)]++
			}
		})
	}
	return n.arity[arity]
}

// boxedRecvOf is the receiver that the callee does not declare: 0 for a closure (it takes the box as its environment), 1 for a
// function item.
func boxedRecvOf(id ir.FuncID) int {
	if ir.IsClosureID(string(id)) {
		return 0
	}
	return 1
}
