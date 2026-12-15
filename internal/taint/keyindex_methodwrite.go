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
// Forms that are not seen (pinned as misses in testdata/go/cases/keyindexmiss): the address of the key field itself
// (`set(&d.ts[i].tag, to)`, whose argument is not an element), a method value or a closure bound to an element (`f := d.ts[i].retag; f(to)`,
// whose call has no element among its arguments), and a callee that keeps the address in a global that another function writes through.

// callWritesKey says that the call hands out the address of an element of a type that has cells of keys, and the callee may
// write the key field of it. It gives that type.
func callWritesKey(out *keyIndexes, in *sg.Instr, uses map[*sg.Value][]*sg.Instr) (ir.TypeID, bool) {
	if in.Op != ir.OpCall || in.Callee == nil {
		return "", false
	}
	for _, a := range in.Args {
		if a == nil || !strings.HasPrefix(string(a.Type), "*") {
			continue
		}
		if _, _, typ, ok := elemAt(a, uses); ok && len(out.fields[typ]) > 0 {
			if out.calleesMayWrite(in, typ, out.fields[typ]) {
				return typ, true
			}
		}
	}
	return "", false
}

// The memo (keyIndexes.mayWrite) keeps what mayWriteKey found for a function and an element type, for one analysis (it lives in keyIndexes). The key
// fields of a type do not change while the type has cells (a type that loses them is not asked about again), so the pair is
// enough. Only an exact answer is kept: a true is exact, and a false is exact when the walk below the function met no function
// that was still being walked (a cycle), whose answer it would have waited for; with the others the answer depends on where the
// walk began, and the order of the program must not decide it.
type mayWriteKeyOf struct {
	fn  *sg.Func
	typ ir.TypeID
}

type mayWriteWalk struct {
	memo  map[mayWriteKeyOf]bool
	stack map[*sg.Func]int // functions being walked, with their depth
	done  map[*sg.Func]int // functions that were walked to a false that waits for a function of the stack: that function's depth
	walks int              // how many functions were walked (not found in the memo)
}

const exactDepth = int(^uint(0) >> 1)

func (k *keyIndexes) calleesMayWrite(in *sg.Instr, typ ir.TypeID, fields []string) bool {
	if k.mayWrite == nil {
		k.mayWrite = map[mayWriteKeyOf]bool{}
	}
	w := &mayWriteWalk{memo: k.mayWrite, stack: map[*sg.Func]int{}, done: map[*sg.Func]int{}}
	res, _ := w.callMayWrite(in, typ, fields, 0)
	k.mayWriteWalks += w.walks
	return res
}

// callMayWrite gives whether the callee may write, and the least depth of the stack that the answer waits for (exactDepth when
// it waits for none).
func (w *mayWriteWalk) callMayWrite(in *sg.Instr, typ ir.TypeID, fields []string, depth int) (bool, int) {
	switch {
	case in.Callee.Kind == ir.CalleeStatic && (strings.HasPrefix(in.Callee.Symbol, "builtin.") || strings.HasPrefix(in.Callee.Symbol, "rt.")):
		return false, exactDepth // the builtins and the runtime (len, append, the defer stack) do not write a field of an element
	case in.Static != nil:
		return w.mayWriteKey(in.Static, typ, fields, depth)
	case in.StaticID != "":
		return true, exactDepth // a static callee without a body
	case len(in.Candidates) == 0 || len(in.CandidateFns) != len(in.Candidates) || in.Callee.ImplicitUnknown:
		return true, exactDepth
	}
	low := exactDepth
	for _, f := range in.CandidateFns {
		r, l := w.mayWriteKey(f, typ, fields, depth)
		if r {
			return true, exactDepth
		}
		low = min(low, l)
	}
	return false, low
}

// mayWriteKey is true when fn, or a function it calls, stores one of the fields (of any value: the address is not followed
// through the callee) or overwrites a whole value of the element type.
func (w *mayWriteWalk) mayWriteKey(fn *sg.Func, typ ir.TypeID, fields []string, depth int) (bool, int) {
	key := mayWriteKeyOf{fn, typ}
	if r, ok := w.memo[key]; ok {
		return r, exactDepth
	}
	if d, ok := w.stack[fn]; ok {
		return false, d // a cycle: what is below it is told by the function that began it
	}
	if low, ok := w.done[fn]; ok {
		return false, low
	}
	w.walks++
	if len(fn.Blocks) == 0 {
		w.memo[key] = true
		return true, exactDepth
	}
	w.stack[fn] = depth
	defer delete(w.stack, fn)
	low := exactDepth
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
				found = len(in.Args) == 2 && in.Args[1] != nil && elemType(in.Args[1].Type) == typ
			case ir.OpCall:
				if in.Callee != nil {
					r, l := w.callMayWrite(in, typ, fields, depth+1)
					found = r
					low = min(low, l)
				}
			}
			if found {
				w.memo[key] = true
				return true, exactDepth
			}
		}
	}
	if low >= depth {
		w.memo[key] = false
		return false, exactDepth
	}
	w.done[fn] = low
	return false, low
}
