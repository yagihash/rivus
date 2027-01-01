package taint

import (
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// Outside Go, a captured value keeps its shape in the summary of the function that hands the closure on (flatCauseOf) only
// when the closure does nothing with it but read its fields, itself or in the calls it hands it to: with `() => r.data`,
// what another field of r holds is not in the result. Every other use (an operand of a call whose function is not known or
// does more, returned or stored whole, written into, captured again) puts everything the value holds in one place: keeping
// the shape there makes the paths of nested closures deeper, the depth limit cuts them, and a call of a function value
// gets more callees.

// capturesOnlyFields reports whether every closure value that in makes does no more with the i-th value it captured than
// read its fields (onlyFieldsRead).
// The answer is kept: it is asked at every visit of the instruction.
func (s *state) capturesOnlyFields(in *sg.Instr, fn *sg.Func, i int) bool {
	k := capturedArg{in, i}
	r, ok := s.fieldsOnly[k]
	if !ok {
		r = onlyFieldsRead(fn, fn.FreeVars[i], func(u *sg.Instr) bool {
			return !s.eng.rules.HasModel(u.Callee.Symbol) // a model stands for the body: what it moves is not told apart by it
		})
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

// onlyFieldsRead reports whether every use, in fn, of the free variable fv is a read of a field of it, or an operand (the
// receiver or an argument) of a static call whose function does no more with it (follows says which calls are read by the
// body of the function): the summary of the function is applied to the fields it reads, so they are told apart there too.
// A variable captured by reference is loaded first, and what is loaded is held to the same. What a field read or such a
// call gave may be used in any way but being written into. When in doubt, it is not: a member read of a dynamic value, or
// a field_load with an operator ("open": the field is abstract, say; "erased": it is of a type parameter), may be a getter
// that is not followed, which reads another field than the one it names, so a closure that meets such a read does not only
// read fields.
func onlyFieldsRead(fn *sg.Func, fv *sg.Value, follows func(*sg.Instr) bool) bool {
	uses := map[*sg.Func]map[*sg.Value][]*sg.Instr{}
	type held struct {
		in   *sg.Func // the function that v is a value of
		v    *sg.Value
		part bool // read from the captured value, not the value itself
	}
	seen := map[held]bool{}
	work := []held{{in: fn, v: fv}}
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
		use, ok := uses[x.in]
		if !ok {
			use = usesIn(x.in)
			uses[x.in] = use
		}
		for _, u := range use[x.v] {
			written := (u.Op == ir.OpStore || u.Op == ir.OpFieldStore || u.Op == ir.OpIndexStore) && u.Args[0] == x.v
			switch {
			case x.part && written:
				return false
			case x.part && u.Op != ir.OpFieldLoad:
			case u.Op == ir.OpFieldLoad && u.Args[0] == x.v && u.IR.Operator == "":
				for _, d := range u.Dsts {
					work = append(work, held{x.in, d, true})
				}
			case u.Op == ir.OpLoad && u.Args[0] == x.v:
				for _, d := range u.Dsts {
					work = append(work, held{in: x.in, v: d})
				}
			case handedTo(u, x.v) != nil && follows(u):
				work = append(work, held{in: u.Static, v: handedTo(u, x.v)})
				for _, d := range u.Dsts {
					work = append(work, held{x.in, d, true})
				}
			default:
				return false
			}
		}
	}
	return true
}

// handedTo is the parameter that v is given to, when u is a static call of a function with a body and v is one operand of it
// (the receiver or an argument); nil otherwise.
func handedTo(u *sg.Instr, v *sg.Value) *sg.Value {
	fn := u.Static
	if u.Op != ir.OpCall || u.Callee == nil || u.Callee.Kind != ir.CalleeStatic || fn == nil || fn.Dep ||
		len(fn.Blocks) == 0 || len(fn.Params) != len(u.Args) {
		return nil
	}
	i := slices.Index(u.Args, v)
	if i < 0 || slices.Contains(u.Args[i+1:], v) {
		return nil
	}
	return fn.Params[i]
}
