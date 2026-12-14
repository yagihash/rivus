package taint

// The summary of a function, made for the constants that one call gives it.
//
// A function that picks what it does by a parameter (`switch tag { case "count": sink(n) ... }`, `if kind == 1 { ... }`)
// has one summary, and what it says holds for every value of the parameter: the flows of every branch, each with the
// guard of its condition (guards.go). A call that gives a constant is told the guards, but a flow that went through
// another function on its way, or met more guards than maxGuards, is told them no more, and the flow of the branch that
// the call does not run comes back. So a call that gives a constant to a parameter that a condition of the function reads
// has the function analysed again with the branches that the constant decides cut: the side that does not run has no
// flow, as `if false {}` has none (ir/constbranch.go does it for the constants of the function itself).
//
// The condition is evaluated as the guards of a call are (evalCond: one evaluation of the constants for the language), over
// the parameters that the call gives a constant. The analysis is kept like those of function values (funcspec.go): its key is
// the set of the cut branches, not the constants, so that calls with different constants that cut the same branches share
// one analysis. It is made only when a branch is cut. What it gives is the summary of the function with those branches
// not run; a call that gives no constant, or a constant that no condition reads, gets the general summary, as before.
// A function does not specialise itself (a recursion), and a call made inside such an analysis is specialised the same
// way, as deep as maxSpecDepth.

import (
	"go/constant"
	"sort"
	"strconv"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// constSpecLangs are the languages whose calls give the constants (a language is added after its fixtures are checked).
var constSpecLangs = map[string]bool{"go": true}

// constCut is the branches that the constants of one call decide.
type constCut struct {
	key  string
	live []bool          // the blocks that run
	edge map[[2]int]bool // the edges (block, successor) of a decided branch that do not run
}

// cutEdge says whether the control flow edge from pred to b is not taken (the branch at its end is decided the other
// way, or pred does not run).
func (s *state) cutEdge(pred, b *sg.Block) bool {
	if s.spec == nil || s.spec.cut == nil {
		return false
	}
	c := s.spec.cut
	return !c.live[pred.Index] || c.edge[[2]int{pred.Index, b.Index}]
}

// blockRuns says whether the analysis of a function with some branches cut goes through the block.
func (s *state) blockRuns(b *sg.Block) bool {
	return s.spec == nil || s.spec.cut == nil || s.spec.cut.live[b.Index]
}

// constCutOf finds the branches of fn that the constants among the arguments decide, or nil when there are none.
func constCutOf(fn *sg.Func, argv []*sg.Value) *constCut {
	env := map[int]constant.Value{}
	for i, a := range argv {
		if i >= len(fn.Params) {
			break
		}
		if a == nil || a.Kind != sg.KConst || a.Const == nil || a.Const.Truncated {
			continue
		}
		if cv := constValue(a.Const); cv != nil {
			env[i] = cv
		}
	}
	if len(env) == 0 || len(fn.Blocks) == 0 {
		return nil
	}
	live := make([]bool, len(fn.Blocks))
	edge := map[[2]int]bool{}
	var work []*sg.Block
	for i, b := range fn.Blocks {
		if i == 0 || len(b.Preds) == 0 {
			live[i] = true
			work = append(work, b)
		}
	}
	for len(work) > 0 {
		b := work[len(work)-1]
		work = work[:len(work)-1]
		succs := b.Succs
		if n := len(b.Instrs); n > 0 && len(succs) == 2 && succs[0] != succs[1] && b.Instrs[n-1].Op == sg.OpBranch && len(b.Instrs[n-1].Args) > 0 {
			if v, ok := evalCond(b.Instrs[n-1].Args[0], env); ok {
				run := 1 // Succs[0] is the true side
				if v {
					run = 0
				}
				edge[[2]int{b.Index, succs[1-run].Index}] = true
				succs = succs[run : run+1]
			}
		}
		for _, t := range succs {
			if !live[t.Index] {
				live[t.Index] = true
				work = append(work, t)
			}
		}
	}
	if len(edge) == 0 {
		return nil
	}
	keys := make([]string, 0, len(edge))
	for e := range edge {
		keys = append(keys, strconv.Itoa(e[0])+">"+strconv.Itoa(e[1]))
	}
	sort.Strings(keys)
	return &constCut{key: strings.Join(keys, ","), live: live, edge: edge}
}

// constSummary is the summary to apply for a call of fn that gives constants: the one that the analysis of fn with the
// branches that they decide cut has, or sum itself when they decide none or a limit is met.
func (s *state) constSummary(fn *sg.Func, sum *Summary, argv []*sg.Value) *Summary {
	if !constSpecLangs[ir.LangOf(ir.FuncID(fn.ID))] || fn.Dep || sum.Coarse != nil || len(fn.FreeVars) != 0 || (s.spec != nil && s.fn == fn) {
		return sum
	}
	depth := 0
	if s.spec != nil {
		depth = s.spec.depth
	}
	if depth >= maxSpecDepth {
		return sum
	}
	cut := constCutOf(fn, argv)
	if cut == nil {
		return sum
	}
	got := s.eng.specOf(s.fn, fn, nil, depth, cut)
	if got == nil {
		return sum
	}
	if s.spec != nil {
		for d, sig := range got.deps {
			s.spec.deps[d] = sig
		}
	}
	return got.sum
}
