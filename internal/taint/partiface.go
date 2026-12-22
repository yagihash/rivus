package taint

import (
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/sg"
)

// interfacePointees are the places below `*` of the results of the call that are interfaces, among the roots given. A type
// assertion of an interface to a slice or a pointer reads what the interface refers to there (locs.go), not at the root: a
// named part that a model writes into an interface result (the values in the error of validator) is written to both, so that
// `err.(T)` finds it.
func interfacePointees(in *sg.Instr, dsts []Loc) []Loc {
	var out []Loc
	for _, d := range dsts {
		for _, v := range in.Dsts {
			if v.Class == ir.ClassInterface && own(v) == d.Root {
				out = append(out, Loc{d.Root, pathJoin(d.Path, "*")})
			}
		}
	}
	return out
}

// writesNamedParts reports whether a flow of the rules writes a named part. When none does, no part exists to be left out, and
// a bare flow is applied as any other: the bare copy of the element of a parameter is an element of its own in a summary, so
// (error).Error, which is bare, would otherwise grow the summaries of every program that reads the text of an error.
func writesNamedParts(rules *model.Rules) bool {
	writes := func(flows []model.Flow) bool {
		return slices.ContainsFunc(flows, func(fl model.Flow) bool {
			// a flow that only carries the parts of an error operand on makes none
			to, err := model.ParseDest(fl.To)
			return err == nil && to.Part != "" && fl.ErrorOperands != model.ErrorOperandsParts
		})
	}
	for _, ps := range rules.Propagators {
		for _, p := range ps {
			if writes(p.Flows) || writes(p.NumericFlows) {
				return true
			}
		}
	}
	for _, ss := range rules.Sanitizers {
		for _, s := range ss {
			if writes(s.Flows) {
				return true
			}
		}
	}
	return false
}
