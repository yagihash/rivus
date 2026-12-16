package valuecalls

import (
	"sort"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/irssa"
)

// A function value that a function of the program returns (a middleware `fn count(next: Handler) -> Handler { Box::new(move
// |ev, s| ..) }`) is made of what it returns. The value of a call is followed to the values that the callee returns, so
// that a function that is passed through such a call (`count(guard(500, Box::new(click)))`) reaches the closure that
// captured it. Anything the walk cannot follow in the callee stops it, as everywhere else in the walk.

// bodyOf is the function of the program that a static call calls, nil for a call of anything else (a library function that
// nobody has written, a call through a value or a trait).
func (n *narrower) bodyOf(in *ir.Instr) *ir.Func {
	if in.Callee == nil || in.Callee.Kind != ir.CalleeStatic || in.Callee.Func == "" || isBoxedFnCall(in.Callee) {
		return nil
	}
	f, _ := ir.Get(n.r.src, in.Callee.Func)
	if f == nil || len(f.Blocks) == 0 {
		return nil
	}
	return f
}

// returned follows every value that the function returns.
func (t *trace) returned(f *ir.Func, depth int) {
	if depth > maxDepth {
		t.stop(notLimit)
		return
	}
	form := t.n.r.form(f)
	if form == nil {
		t.stop(notUnknown)
		return
	}
	any := false
	for bi := range f.Blocks {
		b := &f.Blocks[bi]
		if b.Term.Kind != ir.TermReturn {
			continue
		}
		for k := range b.Term.Values {
			any = true
			t.origins(f, form.Operand(bi, len(b.Instrs), k), depth)
			if t.fail != "" {
				return
			}
		}
	}
	if !any {
		t.stop(notUnknown)
	}
}

// boxedResult follows the value of a call of a function that a box holds (`m(h)`, `m: Box<dyn Fn(Handler) -> Handler>`): the
// receiver is followed to the functions it may be, as decideBoxed does for the call itself, and the value is what each of them
// returns. The receiver must be followed to the end and every function it may be must take what the call passes; else the
// walk stops, as it does at a call it cannot read.
func (t *trace) boxedResult(f *ir.Func, form *irssa.Form, ref irssa.Ref, in *ir.Instr, depth int) {
	if depth+1 > maxDepth || len(in.Args) == 0 {
		t.stop(notLimit)
		return
	}
	sub := &trace{n: t.n, found: map[ir.FuncID]bool{}, seen: map[narrowSeen]bool{}, home: f, cur: -1, via: map[ir.FuncID]int{}, lenient: t.lenient}
	sub.origins(f, form.Operand(ref.Block, ref.Index, 0), depth+1)
	if sub.fail != "" {
		t.stop(sub.fail)
		return
	}
	if len(sub.found) == 0 || len(sub.found) > ir.NarrowOriginMost {
		t.stop(notUnknown)
		return
	}
	ids := make([]ir.FuncID, 0, len(sub.found))
	for id := range sub.found {
		g, _ := ir.Get(t.n.r.src, id)
		if g == nil || declared(g) != len(in.Args)-boxedRecvOf(id) {
			t.stop(notUnknown)
			return
		}
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		g, _ := ir.Get(t.n.r.src, id)
		t.returned(g, depth+1)
		if t.fail != "" {
			return
		}
	}
}
