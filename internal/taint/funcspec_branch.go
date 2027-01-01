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
// to a sink, not on what an arm writes.
//
// A Go or Dart function that only passes a parameter on to such a function (`func Suggest(f string) { x.Terms(f) }`, to any
// number of calls, maxSpecDepth of which are analysed) says so (Summary.BranchParams, as Summary.KeyParams for the key of a
// map), and a caller with a string constant there has it analysed again with the constant, which its calls then give on. The
// argument passed on is the parameter itself or a copy of it: one that is changed on the way is a value of the run. An argument
// that is not a literal or such a parameter in the caller is not followed (a constant in a variable that is written once is:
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
		if c, ok := s.branchConst(argv[i]); ok {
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

// branchConst is the constant that the argument is: a literal, or the parameter of this function that the analysis was given a
// constant for (specCtx.passed).
func (s *state) branchConst(arg *sg.Value) (constant.Value, bool) {
	v := throughCopies(arg)
	if v.Kind == sg.KConst && v.Const != nil {
		return ir.ConstValue(v.Const)
	}
	if v.Kind == sg.KParam && v.Func == s.fn && s.spec != nil {
		c, ok := s.spec.passed[v.Param]
		return c, ok
	}
	return nil, false
}

// noteBranchParams records the parameters of this function that the call of fn gives to a parameter that decides a branch of fn,
// or that fn passes on to one (Summary.BranchParams). Only Go and Dart: their branches on a parameter compare it with a string.
func (s *state) noteBranchParams(fn *sg.Func, sum *Summary, argv []*sg.Value) {
	if lang := ir.LangOf(ir.FuncID(s.fn.ID)); lang != ir.LangGo && lang != ir.LangDart {
		return
	}
	note := func(params []int) {
		for _, i := range params {
			if i >= len(argv) || argv[i] == nil {
				continue
			}
			if v := throughCopies(argv[i]); v.Kind == sg.KParam && v.Func == s.fn {
				if s.branchParams == nil {
					s.branchParams = map[int]bool{}
				}
				s.branchParams[v.Param] = true
			}
		}
	}
	note(fn.BranchParams())
	note(sum.BranchParams)
}

// branchSeed is a string constant that a call gives to a parameter the callee passes on to a branch (Summary.BranchParams).
type branchSeed struct {
	param int
	val   constant.Value
}

// branchSeedsOf are the string constants that the arguments at the parameters that the callee passes on are, sorted by
// parameter. Each constant has an analysis of its own, also when two of them take the same arms further down: which arms they
// take there is not known here.
func (s *state) branchSeedsOf(sum *Summary, argv []*sg.Value) []branchSeed {
	var out []branchSeed
	for _, i := range sum.BranchParams { // sorted
		if i >= len(argv) || argv[i] == nil {
			continue
		}
		if c, ok := s.branchConst(argv[i]); ok && c.Kind() == constant.String {
			out = append(out, branchSeed{i, c})
		}
	}
	return out
}
