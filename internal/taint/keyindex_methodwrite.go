package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A key field can also be written by a callee that is given the address of an element: a method with a pointer receiver
// (`d.ts[i].retag(to)` with `t.tag = to` in it) or a function with a pointer parameter. The write is not in the caller, so
// dropKeyWrites looks at the call: when an argument is a pointer to an element of a type with cells of keys and the callee (or
// what it calls, by static calls and the candidates of dynamic ones) may write the key field of that type, the cells are given
// up as for a store `X[i].k = ..`. A callee that cannot be seen (no body, a function value that is not known) may write it. A
// value receiver gets a copy and cannot write, so it is not looked at.
//
// A method value or a closure bound to an element (`f := d.ts[i].retag; f(to)`) and a callee that keeps the address are not seen
// here: the address is held (keyindex_heldaddr.go). The form that is not seen (pinned as a miss in testdata/go/cases/keyindexmiss)
// is the address of the key field itself (`set(&d.ts[i].tag, to)`, whose argument is not an element).

// callWritesKey says that the call hands out the address of an element of a type that has cells of keys, and the callee may
// write the key field of it. It gives that type.
func callWritesKey(out *keyIndexes, in *sg.Instr, uses map[*sg.Value][]*sg.Instr) (elemName, bool) {
	if in.Op != ir.OpCall || in.Callee == nil {
		return "", false
	}
	for _, a := range in.Args {
		if a == nil || !strings.HasPrefix(string(a.Type), "*") {
			continue
		}
		_, _, at, ok := elemAt(a, uses)
		if typ := out.elem(at); ok && len(out.fields[typ]) > 0 {
			if out.calleesMayWrite(in, typ, out.fields[typ]) {
				return typ, true
			}
		}
	}
	return "", false
}

// The memo (keyIndexes.mayWrite) keeps what mayWriteKey found for a function and an element type, for one analysis (it lives in keyIndexes). The key
// fields of a type do not change while the type has cells (a type that loses them is not asked about again), so the pair is
// enough. A true is kept for every function whose walk found a write (it is true wherever the walk began). A false is kept only
// when the whole walk of a question ended false: then every function it met is false, even one that was met again while it was
// still being walked (a cycle, taken as false inside the walk). When the walk ends true, the functions it met without a write of
// their own are not kept, because a cycle may have made their false depend on where the walk began.
type mayWriteKeyOf struct {
	fn  *sg.Func
	typ elemName
}

type mayWriteWalk struct {
	canon ir.TypeCanon
	memo  map[mayWriteKeyOf]bool
	seen  map[*sg.Func]bool // functions met in this walk (being walked or walked to a false so far)
	walks int               // how many functions were walked (not found in the memo)
}

func (k *keyIndexes) calleesMayWrite(in *sg.Instr, typ elemName, fields []string) bool {
	if k.mayWrite == nil {
		k.mayWrite = map[mayWriteKeyOf]bool{}
	}
	w := &mayWriteWalk{canon: k.canon, memo: k.mayWrite, seen: map[*sg.Func]bool{}}
	res := w.callMayWrite(in, typ, fields)
	if !res {
		for fn := range w.seen {
			w.memo[mayWriteKeyOf{fn, typ}] = false
		}
	}
	k.mayWriteWalks += w.walks
	return res
}

func (w *mayWriteWalk) callMayWrite(in *sg.Instr, typ elemName, fields []string) bool {
	switch {
	case in.Callee.Kind == ir.CalleeStatic && (strings.HasPrefix(in.Callee.Symbol, "builtin.") || strings.HasPrefix(in.Callee.Symbol, "rt.")):
		return false // the builtins and the runtime (len, append, the defer stack) do not write a field of an element
	case in.Static != nil:
		return w.mayWriteKey(in.Static, typ, fields)
	case in.StaticID != "":
		return true // a static callee without a body
	case len(in.Candidates) == 0 || len(in.CandidateFns) != len(in.Candidates) || in.Callee.ImplicitUnknown:
		return true
	}
	for _, f := range in.CandidateFns {
		if w.mayWriteKey(f, typ, fields) {
			return true
		}
	}
	return false
}

// mayWriteKey is true when fn, or a function it calls, stores one of the fields (of any value: the address is not followed
// through the callee) or overwrites a whole value of the element type. A function met again in the walk is false: if a write
// lay below it, the walk that met it first reports it.
func (w *mayWriteWalk) mayWriteKey(fn *sg.Func, typ elemName, fields []string) bool {
	key := mayWriteKeyOf{fn, typ}
	if r, ok := w.memo[key]; ok {
		return r
	}
	if w.seen[fn] {
		return false
	}
	w.seen[fn] = true
	w.walks++
	if len(fn.Blocks) == 0 {
		w.memo[key] = true
		return true
	}
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			found := false
			switch in.Op {
			case ir.OpFieldStore:
				if in.IR != nil {
					for _, f := range fields {
						if f == in.IR.Field {
							found = true
						}
					}
				}
			case ir.OpStore:
				found = len(in.Args) == 2 && in.Args[1] != nil && elemNameOf(w.canon, in.Args[1].Type) == typ
			case ir.OpCall:
				if in.Callee != nil {
					found = w.callMayWrite(in, typ, fields)
				}
			}
			if found {
				w.memo[key] = true
				return true
			}
		}
	}
	return false
}
