package taint

import (
	"github.com/yagihash/rivus/internal/ir"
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
