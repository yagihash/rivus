package valuecalls

import "github.com/yagihash/rivus/internal/ir"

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
