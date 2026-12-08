package valuecalls

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
)

// A function literal in a generic function is one function in the source, but go/ssa has it twice: in the body of the generic
// function (`pkg.F$1`) and in each instance of it (`pkg.F[int]$1`), and both are made where the value flows. They are not two
// functions that the call may choose between: the body is what the instance is made from. Where the candidates hold an
// instance of a function and the function the instance was made from (the same ID without its type arguments, at the same
// place in the source), the body is left out and the instance(s) stay (a call from an instance reaches the literal of that
// instance). Two instances (`F[int]$1`, `F[string]$1`) are kept: they are two functions, as the type arguments are.

// withoutTypeArgs is the ID with each [type arguments] taken out ("pkg.F[int]$1" is "pkg.F$1"), and whether it had any.
func withoutTypeArgs(id string) (string, bool) {
	if !strings.Contains(id, "[") {
		return id, false
	}
	var b strings.Builder
	depth := 0
	for _, c := range id {
		switch {
		case c == '[':
			depth++
		case c == ']' && depth > 0:
			depth--
		case depth == 0:
			b.WriteRune(c)
		}
	}
	return b.String(), true
}

// dropGenericBodies returns the IDs with the bodies of generic functions left out where an instance of the same function (a
// function literal, at the same position) is among them.
func (r *resolver) dropGenericBodies(ids []ir.FuncID) []ir.FuncID {
	if len(ids) < 2 {
		return ids
	}
	in := map[ir.FuncID]bool{}
	for _, id := range ids {
		in[id] = true
	}
	body := map[ir.FuncID]bool{}
	for _, id := range ids {
		plain, had := withoutTypeArgs(string(id))
		if !had || plain == string(id) || !in[ir.FuncID(plain)] || !r.sameLiteral(id, ir.FuncID(plain)) {
			continue
		}
		body[ir.FuncID(plain)] = true
	}
	if len(body) == 0 {
		return ids
	}
	out := make([]ir.FuncID, 0, len(ids)-len(body))
	for _, id := range ids {
		if !body[id] {
			out = append(out, id)
		}
	}
	return out
}

// sameLiteral reports whether the two functions are the same function literal: both anonymous (no declared symbol) and at
// the same place in the same file.
func (r *resolver) sameLiteral(a, b ir.FuncID) bool {
	fa, _ := ir.Get(r.src, a)
	fb, _ := ir.Get(r.src, b)
	if fa == nil || fb == nil || fa.Symbol != "" || fb.Symbol != "" || fa.Pos.IsZero() {
		return false
	}
	return fa.File == fb.File && fa.Pos == fb.Pos
}
