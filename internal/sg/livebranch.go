package sg

import (
	"sort"

	"github.com/yagihash/rivus/internal/ir"
)

// BranchParams are the parameters that decide a branch of the function (ir.ParamBranches), sorted.
func (fn *Func) BranchParams() []int { return fn.paramsOf((*ir.CondExpr).Params) }

// ComparedParams are the BranchParams whose constant decides, sorted.
func (fn *Func) ComparedParams() []int { return fn.paramsOf((*ir.CondExpr).ComparedParams) }

// NilTestedParams are the BranchParams that are compared with nil, sorted.
func (fn *Func) NilTestedParams() []int { return fn.paramsOf((*ir.CondExpr).NilTestedParams) }

func (fn *Func) paramsOf(of func(*ir.CondExpr) []int) []int {
	var out []int
	seen := map[int]bool{}
	for _, pb := range fn.ParamBranches {
		for _, p := range of(pb.Cond) {
			if !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
		}
	}
	sort.Ints(out)
	return out
}

// LiveBlocks says which blocks can run when the parameters are as the facts say: a branch that they decide has only the side
// that runs, and what only the other side reaches is not live. Every other edge (a branch that is not decided, an exception) is kept.
func (fn *Func) LiveBlocks(facts map[int]ir.ArgFact) []bool {
	run := map[int]ir.EdgeKind{}
	for _, pb := range fn.ParamBranches {
		if taken, ok := pb.Cond.Eval(facts); ok {
			if taken {
				run[pb.Block] = ir.EdgeTrue
			} else {
				run[pb.Block] = ir.EdgeFalse
			}
		}
	}
	live := make([]bool, len(fn.Blocks))
	var work []*Block
	for i, b := range fn.Blocks {
		if i == 0 || len(b.Preds) == 0 {
			work = append(work, b)
		}
	}
	for len(work) > 0 {
		b := work[len(work)-1]
		work = work[:len(work)-1]
		if live[b.Index] {
			continue
		}
		live[b.Index] = true
		side, cut := run[b.Index]
		for i, s := range b.Succs {
			if k := b.Edges[i].Kind; cut && (k == ir.EdgeTrue || k == ir.EdgeFalse) && k != side {
				continue
			}
			work = append(work, s)
		}
	}
	return live
}

// LeavesOut says whether an analysis of the blocks of live alone differs from one of all the blocks: a block that is left out
// does something (more than jump), or a live block that it leads to joins values (a φ, which then does not take the one from
// it). The empty side of an `if` with no else is neither.
func (fn *Func) LeavesOut(live []bool) bool {
	for _, b := range fn.Blocks {
		if live[b.Index] {
			continue
		}
		for _, in := range b.Instrs {
			if in.Op != OpJump {
				return true
			}
		}
		for _, s := range b.Succs {
			if live[s.Index] && len(s.Instrs) > 0 && s.Instrs[0].Op == OpPhi {
				return true
			}
		}
	}
	return false
}
