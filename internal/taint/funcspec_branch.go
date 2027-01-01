package taint

import (
	"go/constant"
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A function that branches on a parameter, analysed with the constant a caller gives it.
//
// `fn get(c: Cell, name: &str) -> i64 { match name { "alpha" => c.alpha, "beta" => c.beta, _ => 0 } }` has one summary, and the
// summary of its body reads c.alpha and c.beta both: `get(c, "beta")` reaches c.alpha through the arm of "alpha". A setter that
// picks the field it writes by a name in a `switch` writes every field the same way. The function says which parameters decide a
// branch (sg.Func.BranchParams: the condition has nothing but constants and those parameters in it, ir.ParamBranches; in Go and
// Dart only a comparison of a parameter with a string), and a caller whose argument at one is a constant has the callee analysed
// again with it: the arms that the constants rule out are not analysed (sg.Func.LiveBlocks), nor does a join read what comes
// from them (deadOperand), and the summary of that analysis is applied at the call in place of the general one, as for a
// function value (funcspec.go). The guards of a flow (guards.go) do not do this: they are on what is returned, joined and given
// to a sink, not on what an arm writes. A parameter that a callee only passes on to another function that branches on it is not
// followed, and neither is an argument that is not a literal in the caller (a constant in a variable that is written once is:
// its copies are looked through).

// ruledOut says whether the constants that the analysis was given leave the block out (liveArms).
func (s *state) ruledOut(b *sg.Block) bool {
	return s.spec != nil && s.spec.live != nil && !s.spec.live[b.Index]
}

// deadOperand says whether the i-th operand of a φ comes from a block that is ruled out: the join does not take it, nor what
// it stands for. Only the block is looked at: an edge that the constants rule out from a block that runs is kept.
func (s *state) deadOperand(phi *sg.Instr, i int) bool {
	preds := phi.Block.Preds
	return i < len(preds) && s.ruledOut(preds[i])
}

// liveArms is which blocks of fn can run with the constants that the arguments at the parameters of fn that decide a branch
// are, or nil when every block can (the condition is of another kind, or the side that does not run holds no block of its own):
// the analysis with them would be the general one again, so no spec is made for them. The blocks, and not the constants, are what
// the analysis is given and kept by (specKeys): the names that rule out the same arms share one.
func (s *state) liveArms(fn *sg.Func, argv []*sg.Value) []bool {
	if len(fn.ParamBranches) == 0 {
		return nil
	}
	consts := map[int]constant.Value{}
	for _, i := range fn.BranchParams() {
		if i >= len(argv) || argv[i] == nil {
			continue
		}
		v := throughCopies(argv[i])
		if v.Kind != sg.KConst || v.Const == nil {
			continue
		}
		if c, ok := ir.ConstValue(v.Const); ok {
			consts[i] = c
		}
	}
	if len(consts) == 0 {
		return nil
	}
	live := fn.LiveBlocks(consts)
	if !slices.Contains(live, false) {
		return nil
	}
	return live
}
