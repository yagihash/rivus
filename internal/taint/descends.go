package taint

import (
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A call cycle keeps the repeated parts of its outputs only when it is seen to make none: every call inside it is given no
// part of a parameter (passesPart), and returns its result as it is (usesResult). Any other form counts as going down
// (Summary.Descends), so a form that nobody thought of drops them.

// usingResults are the functions of a call cycle that do something with the result of a call of their cycle other than
// returning it: taking a field of it, giving it to a call, storing it.
func usingResults(cycles map[*sg.Func]int, callees func(*sg.Instr) []*sg.Func) map[*sg.Func]bool {
	out := map[*sg.Func]bool{}
	for fn, c := range cycles {
		if usesResult(fn, func(in *sg.Instr) bool {
			return slices.ContainsFunc(callees(in), func(to *sg.Func) bool { return cycles[to] == c })
		}) {
			out[fn] = true
		}
	}
	return out
}

// usesResult reports whether a result of a call of fn that inCycle picks goes anywhere but to a return, through
// assignments, conversions and phis.
func usesResult(fn *sg.Func, inCycle func(*sg.Instr) bool) bool {
	uses := map[*sg.Value][]*sg.Instr{}
	var work []*sg.Value
	for _, b := range fn.Blocks {
		for _, in := range b.Instrs {
			for _, a := range in.Args {
				uses[a] = append(uses[a], in)
			}
			for _, a := range in.Bindings {
				uses[a] = append(uses[a], in)
			}
			if in.Op == ir.OpCall && inCycle(in) {
				work = append(work, in.Dsts...)
			}
		}
	}
	seen := map[*sg.Value]bool{}
	for len(work) > 0 {
		v := work[len(work)-1]
		work = work[:len(work)-1]
		if seen[v] {
			continue
		}
		seen[v] = true
		for _, in := range uses[v] {
			switch {
			case in.Op == sg.OpReturn:
			case in.Op == sg.OpPhi, in.Op == ir.OpConvert, in.Op == ir.OpTypeAssert,
				in.Op == ir.OpCopy && (in.IR == nil || !in.IR.View && len(in.IR.Path) == 0):
				work = append(work, in.Dsts...)
			default:
				return true
			}
		}
	}
	return false
}
