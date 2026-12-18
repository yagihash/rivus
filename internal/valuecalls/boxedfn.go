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
		} else if p := n.boxedParam(c); p >= 0 {
			// the box is what a parameter holds (through its fields) and the walk found no function: a caller that passes
			// something there is told (taint, UnresolvedParams), as for a call of a function value that no function reaches
			in.Callee.ValueUnresolvedParams = []int{p}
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

// boxedParam is the parameter whose fields hold the box that the call at c calls, or -1: the box is the address of a field of
// the parameter (`h.a`), possibly taken out of an Option (`as_ref`, `unwrap`). A value that is anything else is not told.
func (n *narrower) boxedParam(c *callSite) int {
	cfn := n.r.fn(c.ref)
	form := n.r.form(cfn)
	if form == nil {
		return -1
	}
	w := &boxWalk{cfn: cfn, form: form, param: -1, ok: true, seen: map[irssa.Ref]bool{}}
	w.walk(form.Operand(c.b, c.i, 0))
	if !w.ok {
		return -1
	}
	return w.param
}

// boxWalk is the walk of boxedParam.
type boxWalk struct {
	cfn   *ir.Func
	form  *irssa.Form
	param int
	ok    bool
	seen  map[irssa.Ref]bool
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
	case in.Op == ir.OpCopy && !in.View, in.Op == ir.OpConvert, in.Op == ir.OpLoad, in.Op == ir.OpFieldLoad, isOptionPeel(in),
		in.Op == ir.OpAddrOf && len(in.Path) > 0 && in.Global == "":
		if len(in.Args) == 0 {
			w.ok = false
			return
		}
		w.walk(w.form.Operand(ref.Block, ref.Index, 0))
	default:
		w.ok = false
	}
}

// isOptionPeel: `x.as_ref()`, `x.as_mut()`, `x.unwrap()` and `x.expect(..)` of an Option give what the Option holds.
func isOptionPeel(in *ir.Instr) bool {
	if in.Op != ir.OpCall || in.Callee == nil || in.Callee.Kind != ir.CalleeStatic {
		return false
	}
	switch in.Callee.Symbol {
	case "std::option::Option::as_ref", "std::option::Option::as_mut", "std::option::Option::unwrap", "std::option::Option::expect":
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
