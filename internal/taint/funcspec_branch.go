package taint

import (
	"go/constant"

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
// again with it: the arms that the constants rule out are not analysed (sg.Func.LiveBlocks), and the summary of that analysis is
// applied at the call in place of the general one, as for a function value (funcspec.go). The guards of a flow (guards.go) do
// not do this: they are on what is returned, joined and given to a sink, not on what an arm writes. A parameter that a callee
// only passes on to another function that branches on it is not followed, and neither is an argument that is not a literal in the
// caller (a constant in a variable that is written once is: its copies are looked through).

// branchSeed is a constant (a bool, an int or a string literal) given to a parameter that decides a branch of the callee.
type branchSeed struct {
	param int
	kind  ir.ConstKind
	value string
}

func (b branchSeed) constant() (constant.Value, bool) {
	return ir.ConstValue(&ir.Const{Kind: b.kind, Value: b.value})
}

// branchSeedsOf are the constants that the arguments at the parameters of fn that decide a branch are, sorted by parameter.
func (s *state) branchSeedsOf(fn *sg.Func, argv []*sg.Value) []branchSeed {
	if len(fn.ParamBranches) == 0 {
		return nil
	}
	var out []branchSeed
	for _, i := range fn.BranchParams() { // sorted
		if i >= len(argv) || argv[i] == nil {
			continue
		}
		v := throughCopies(argv[i])
		if v.Kind != sg.KConst || v.Const == nil {
			continue
		}
		if _, ok := ir.ConstValue(v.Const); ok {
			out = append(out, branchSeed{i, v.Const.Kind, v.Const.Value})
		}
	}
	if !prunes(fn, out) {
		return nil
	}
	return out
}

// prunes says whether the constants rule out any block of fn. When they do not (the condition is of another kind, or the side that
// does not run holds no block of its own), the analysis with them would be the general one again, so no spec is made for them.
func prunes(fn *sg.Func, seeds []branchSeed) bool {
	if len(seeds) == 0 {
		return false
	}
	consts := make(map[int]constant.Value, len(seeds))
	for _, c := range seeds {
		if v, ok := c.constant(); ok {
			consts[c.param] = v
		}
	}
	for _, live := range fn.LiveBlocks(consts) {
		if !live {
			return true
		}
	}
	return false
}
