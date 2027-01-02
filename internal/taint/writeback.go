package taint

import (
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

// A copy of what a parameter points to that is written back (`b := *a; b.A = "k"; *a = b`) holds the caller's content, and a set of
// elements does not say which of its parts were written on the way. This walk says it from the instructions, for the part that is
// read: backward from the load of the copy, in its block, to what gave that part its value.

// backFate says what the value written back holds at the part that is read.
type backFate int

const (
	backCopy    backFate = iota // what was there may be in it, and nothing is seen to have written the part
	backOver                    // the part was written with another value on every way to the write back
	backUnknown                 // something that is not followed may or may not have written the part
)

// writtenDepth is how many calls and joins of branches deep the walk goes (`*a = a.with()`, a variable set on two ways).
const writtenDepth = 3

// writtenBack says what v holds at rel (a path of fields below v, "" for all of it). other says it for a value that the walk does not
// look into.
func (s *state) writtenBack(fn *sg.Func, v *sg.Value, rel string, depth int, other func(*sg.Value) backFate) backFate {
	if v.Kind == sg.KConst {
		return backOver
	}
	in := v.Instr
	if (v.Kind != sg.KResult && v.Kind != sg.KPhi) || in == nil {
		return other(v)
	}
	if in.Op == sg.OpPhi {
		if depth >= writtenDepth {
			return backUnknown
		}
		return sameFate(len(in.Args), func(i int) backFate { return s.writtenBack(fn, in.Args[i], rel, depth+1, other) })
	}
	if in.Op == ir.OpCall {
		return s.writtenByCallee(fn, v, rel, depth, other)
	}
	if in.Op != ir.OpLoad || !isAlloc(in.Args[0]) {
		return other(v)
	}
	local := in.Args[0]
	for i := in.Index - 1; i >= 0; i-- {
		x := in.Block.Instrs[i]
		switch {
		case (x.Op == ir.OpStore || x.Op == ir.OpFieldStore || x.Op == ir.OpIndexStore) && isAlloc(x.Args[0]):
			if x.Args[0] != local {
				continue // another variable
			}
			if x.Op == ir.OpIndexStore {
				return backUnknown
			}
			part := ""
			if x.Op == ir.OpFieldStore {
				part = "/" + x.IR.Field
			}
			switch {
			case pathHasPrefix(rel, part):
				if pointerLike(x.Args[1]) {
					return backUnknown // what was pointed to is still there
				}
				return s.writtenBack(fn, x.Args[1], rel[len(part):], depth, other)
			case !pathHasPrefix(part, rel) && isFieldPath(rel):
				continue // another field
			}
			return backUnknown // a part of what is read
		case x.Op == ir.OpCall && (x.Callee.Symbol == symRunDefers || x.Callee.Symbol == "builtin.ssa:deferstack"):
		case x.Op == ir.OpCall || mayWrite(x.Op):
			return backUnknown
		}
	}
	return backUnknown // written in another block, on a way that is not followed
}

// writtenByCallee is writtenBack of v, a result of a call: what every return of the function gives. Inside the callee only a constant is
// known to be another value than what was given to it.
func (s *state) writtenByCallee(fn *sg.Func, v *sg.Value, rel string, depth int, other func(*sg.Value) backFate) backFate {
	call := v.Instr
	f := s.bodyOnlyCallee(fn, call)
	if f == nil || len(call.Dsts) != 1 || depth >= writtenDepth {
		// A field of the result of a call that is not looked into may have been written there.
		if out := other(v); out != backCopy || rel == "" {
			return out
		}
		return backUnknown
	}
	inside := func(v *sg.Value) backFate {
		if v.Kind == sg.KParam {
			return backCopy
		}
		return backUnknown
	}
	var returned []*sg.Value
	for _, b := range f.Blocks {
		if t := b.Terminator(); t != nil && t.Op == sg.OpReturn && len(t.Args) == 1 {
			returned = append(returned, t.Args[0])
		}
	}
	return sameFate(len(returned), func(i int) backFate { return s.writtenBack(f, returned[i], rel, depth+1, inside) })
}

// sameFate is what all of the n ways that a value may be have in common: backUnknown where two differ, and where there is none.
func sameFate(n int, of func(i int) backFate) backFate {
	if n == 0 {
		return backUnknown
	}
	out := of(0)
	for i := 1; i < n && out != backUnknown; i++ {
		if of(i) != out {
			return backUnknown
		}
	}
	return out
}

// bodyOnlyCallee is the function that the call at u of fn reaches when what the call does is the body of that function and nothing
// else: no model and no rule says anything of it. Nil otherwise.
func (s *state) bodyOnlyCallee(fn *sg.Func, u *sg.Instr) *sg.Func {
	f := s.strongCallee(u)
	if f == nil || s.eng.rules.HasModel(s.callOf(u).sym) ||
		len(s.eng.sites.ByIRInstr[sites.IRInstr{Func: fn.IR.ID, Block: u.IRBlock, Instr: u.IRIndex}]) > 0 {
		return nil
	}
	return f
}

// isFieldPath reports whether the path starts with the name of a field: two of them that differ are two places.
func isFieldPath(p string) bool {
	return len(p) > 1 && p[0] == '/' && !strings.HasPrefix(p, "/*") && !strings.HasPrefix(p, "/[")
}
