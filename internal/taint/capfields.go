package taint

import (
	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// Outside Go, a captured value keeps its shape in the summary of the function that hands the closure on (flatCauseOf) only
// when the closure does nothing with it but read its fields: with `() => r.data`, what another field of r holds is not in the
// result. Every other use (the receiver or an argument of a call, returned or stored whole, written into, captured again)
// puts everything the value holds in one place: keeping the shape there makes the paths of nested closures deeper, the
// depth limit cuts them, and a call of a function value gets more callees.

// capturesOnlyFields reports whether every closure value that in makes only reads fields of the i-th value it captured.
// The answer is kept: it is asked at every visit of the instruction.
func (s *state) capturesOnlyFields(in *sg.Instr, fn *sg.Func, i int) bool {
	k := capturedArg{in, i}
	r, ok := s.fieldsOnly[k]
	if !ok {
		r = onlyFieldsRead(fn, fn.FreeVars[i])
		if s.fieldsOnly == nil {
			s.fieldsOnly = map[capturedArg]bool{}
		}
		s.fieldsOnly[k] = r
	}
	return r
}

// capturedArg is the i-th operand of a make_closure instruction.
type capturedArg struct {
	in *sg.Instr
	i  int
}

// onlyFieldsRead reports whether every use, in fn, of the free variable fv is a read of a field of it. A variable captured by
// reference is loaded first, and what is loaded is held to the same. What a field read gave may be used in any way but being
// written into. When in doubt, it is not: a member read of a dynamic value, or a field_load with an operator ("open": the
// field is abstract, say; "erased": it is of a type parameter), may be a getter that is not followed, which reads another
// field than the one it names, so a closure that meets such a read does not only read fields.
func onlyFieldsRead(fn *sg.Func, fv *sg.Value) bool {
	use := usesIn(fn)
	type held struct {
		v    *sg.Value
		part bool // read from a field of the captured value, not the value itself
	}
	seen := map[held]bool{}
	work := []held{{v: fv}}
	for len(work) > 0 {
		x := work[len(work)-1]
		work = work[:len(work)-1]
		if seen[x] {
			continue
		}
		seen[x] = true
		if x.v.Type == "dynamic" {
			return false
		}
		for _, u := range use[x.v] {
			written := (u.Op == ir.OpStore || u.Op == ir.OpFieldStore || u.Op == ir.OpIndexStore) && u.Args[0] == x.v
			switch {
			case x.part && written:
				return false
			case x.part && u.Op != ir.OpFieldLoad:
			case u.Op == ir.OpFieldLoad && u.Args[0] == x.v && u.IR.Operator == "":
				for _, d := range u.Dsts {
					work = append(work, held{d, true})
				}
			case u.Op == ir.OpLoad && u.Args[0] == x.v:
				for _, d := range u.Dsts {
					work = append(work, held{v: d})
				}
			default:
				return false
			}
		}
	}
	return true
}
