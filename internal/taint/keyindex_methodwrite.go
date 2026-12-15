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
			if calleesMayWrite(in, typ, out.fields[typ]) {
				return typ, true
			}
		}
	}
	return "", false
}

func calleesMayWrite(in *sg.Instr, typ ir.TypeID, fields []string) bool {
	seen := map[*sg.Func]bool{}
	return callMayWrite(in, typ, fields, seen)
}

func callMayWrite(in *sg.Instr, typ ir.TypeID, fields []string, seen map[*sg.Func]bool) bool {
	switch {
	case in.Callee.Kind == ir.CalleeStatic && (strings.HasPrefix(in.Callee.Symbol, "builtin.") || strings.HasPrefix(in.Callee.Symbol, "rt.")):
		return false // the builtins and the runtime (len, append, the defer stack) do not write a field of an element
	case in.Static != nil:
		return mayWriteKey(in.Static, typ, fields, seen)
	case in.StaticID != "":
		return true // a static callee without a body
	case len(in.Candidates) == 0 || len(in.CandidateFns) != len(in.Candidates) || in.Callee.ImplicitUnknown:
		return true
	}
	for _, f := range in.CandidateFns {
		if mayWriteKey(f, typ, fields, seen) {
			return true
		}
	}
	return false
}

// mayWriteKey is true when fn, or a function it calls, stores one of the fields (of any value: the address is not followed
// through the callee) or overwrites a whole value of the element type.
func mayWriteKey(fn *sg.Func, typ ir.TypeID, fields []string, seen map[*sg.Func]bool) bool {
	if seen[fn] {
		return false
	}
	seen[fn] = true
	if len(fn.Blocks) == 0 {
		return true
	}
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			switch in.Op {
			case ir.OpFieldStore:
				if in.IR != nil {
					for _, f := range fields {
						if f == in.IR.Field {
							return true
						}
					}
				}
			case ir.OpStore:
				if len(in.Args) == 2 && in.Args[1] != nil && elemType(in.Args[1].Type) == typ {
					return true
				}
			case ir.OpCall:
				if in.Callee != nil && callMayWrite(in, typ, fields, seen) {
					return true
				}
			}
		}
	}
	return false
}
