package taint

import (
	"go/constant"
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A function that branches on a parameter, analysed with what a caller knows of its argument.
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
// A Go or Dart function also branches on `p == nil` (`a ?? this.a`, `if p == nil { p = d.p }`). A caller knows that an argument
// is not nil when it is a literal, an object it makes or a function (argFact), and the arm of nil is then left out. That an
// argument is nil is not used: the other arm reads only the nil.
//
// A Go or Dart function that only passes a parameter on to such a function (`func Suggest(f string) { x.Terms(f) }`, to any
// number of calls, maxSpecDepth of which are analysed) says so (Summary.BranchParams, and Summary.NilParams for the ones passed on to a
// comparison with nil, as Summary.KeyParams for the key of a map), and a caller with a string constant there, or an argument
// that is not nil, has it analysed again with that, which its calls then give on. The
// argument passed on is the parameter itself or a copy of it: one that is changed on the way is a value of the run. An argument
// that argFact knows nothing of in the caller is not followed (a constant in a variable that is written once is known:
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

// liveArms is which blocks of fn can run with what is known of the arguments at the parameters of fn that decide a branch,
// or nil when leaving out the others changes nothing (sg.Func.LeavesOut; the condition is of another kind, or the side that
// does not run does nothing):
// the analysis with them would be the general one again, so no spec is made for them. The blocks, and not the facts, are what
// the analysis is given and kept by (specKeys): the arguments that rule out the same arms share one.
func (s *state) liveArms(fn *sg.Func, argv []*sg.Value) []bool {
	if len(fn.ParamBranches) == 0 {
		return nil
	}
	facts := map[int]ir.ArgFact{}
	for _, i := range fn.BranchParams() {
		if i >= len(argv) || argv[i] == nil {
			continue
		}
		if f, ok := s.argFact(argv[i]); ok {
			facts[i] = f
		}
	}
	if len(facts) == 0 {
		return nil
	}
	live := fn.LiveBlocks(facts)
	if !fn.LeavesOut(live) {
		return nil
	}
	return live
}

// argFact is what is known of the argument: a literal, an object or a function that is made here (none of them is nil), or
// the parameter of this function that the analysis was given a fact for (specCtx.passed).
func (s *state) argFact(arg *sg.Value) (ir.ArgFact, bool) {
	v := throughCopies(arg)
	switch v.Kind {
	case sg.KConst:
		// a KConst with no literal is the zero value of a variable, which may be nil
		if v.Const != nil && v.Const.Kind != ir.ConstNil {
			c, _ := ir.ConstValue(v.Const) // nil for a float or a cut string
			return ir.ArgFact{Const: c}, true
		}
	case sg.KFunc:
		return ir.ArgFact{}, true
	case sg.KResult:
		// a value that a call row stands for (the cell a callback is given) has no instruction. A read of a Dart variable
		// with a constant value says it.
		if in := v.Instr; in != nil && (in.Op == ir.OpGlobalLoad && in.IR != nil && in.IR.NotNil || in.Op == ir.OpAlloc || in.Op == ir.OpMakeClosure || in.Op == ir.OpCall && in.Callee != nil && in.Callee.Makes != "") {
			return ir.ArgFact{}, true
		}
	case sg.KParam:
		if v.Func == s.fn && s.spec != nil {
			f, ok := s.spec.passed[v.Param]
			return f, ok
		}
	}
	return ir.ArgFact{}, false
}

// noteBranchParams records the parameters of this function that the call of fn gives to a parameter that decides a branch of fn,
// or that fn passes on to one (Summary.BranchParams, Summary.NilParams). Only Go and Dart: their branches on a parameter
// compare it with a string or with nil.
func (s *state) noteBranchParams(fn *sg.Func, sum *Summary, argv []*sg.Value) {
	if lang := ir.LangOf(ir.FuncID(s.fn.ID)); lang != ir.LangGo && lang != ir.LangDart {
		return
	}
	note := func(into *map[int]bool, params []int) {
		for _, i := range params {
			if i >= len(argv) || argv[i] == nil {
				continue
			}
			if v := throughCopies(argv[i]); v.Kind == sg.KParam && v.Func == s.fn {
				if *into == nil {
					*into = map[int]bool{}
				}
				(*into)[v.Param] = true
			}
		}
	}
	note(&s.branchParams, fn.ComparedParams())
	note(&s.branchParams, sum.BranchParams)
	note(&s.nilParams, fn.NilTestedParams())
	note(&s.nilParams, sum.NilParams)
}

// branchSeed is what a call knows of an argument at a parameter that the callee passes on to a branch.
type branchSeed struct {
	param int
	fact  ir.ArgFact
}

// text is the constant of the seed as the keys of the analyses write it, empty when only that it is not nil is known.
func (b branchSeed) text() string {
	if b.fact.Const == nil {
		return ""
	}
	return b.fact.Const.ExactString() // a string is quoted, so never empty
}

// branchSeedsOf are the facts of the arguments at the parameters that the callee passes on, sorted by parameter: the string
// constant at one that is compared further down (Summary.BranchParams), and that the argument is not nil at one that is
// compared with nil (Summary.NilParams). Each constant has an analysis of its own, also when two of them take the same arms
// further down: which arms they take there is not known here.
func (s *state) branchSeedsOf(sum *Summary, argv []*sg.Value) []branchSeed {
	var out []branchSeed
	params := slices.Concat(sum.BranchParams, sum.NilParams)
	slices.Sort(params)
	for _, i := range slices.Compact(params) {
		if i >= len(argv) || argv[i] == nil {
			continue
		}
		f, ok := s.argFact(argv[i])
		if !ok {
			continue
		}
		if f.Const != nil && f.Const.Kind() == constant.String && slices.Contains(sum.BranchParams, i) {
			out = append(out, branchSeed{i, f})
		} else if slices.Contains(sum.NilParams, i) {
			out = append(out, branchSeed{i, ir.ArgFact{}})
		}
	}
	return out
}
