package taint

import (
	"sort"
	"strings"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A closure that captured a pointer (Go: a method value `x.M` captures x, a closure captures the variables it names) and is
// handed back by a function: the caller does not see the make_closure, so it does not know which variable the step of the
// captured pointer stands for (capAlias), and what the closure writes through it is not written to the variable.
//
// The summary of the function that makes the closure says it: the step of the closure value (capSeg) stands for the object of a
// parameter (aliasCap). A caller that calls the function adds the step to its capAlias, for the object of the argument, as it does
// for a closure that it makes itself, so the write that a call of the value makes is written to the argument as well.
//
// The step names the closure and the place of the captured value, not the call: two calls of the function with different
// arguments share it, as the turns of a loop that make a closure do (capcells.go).

// aliasCap is the Kind of an AliasOut that says that the step Path (a capSeg) of the closure values of the function stands for the
// object of the parameter Param, below TPath.
const aliasCap = "cap"

// aliasCapCell is the Kind of an AliasOut that says that the step Path of the closure values stands for a variable (a cell) that
// holds a pointer to the object of the parameter Param, below TPath: a parameter that a closure names is captured by reference, as a
// variable that holds it. The caller has no such variable, so it makes one up (capCell).
const aliasCapCell = "capcell"

// capSummaryAliases are the steps of the closure values of this function that stand for the object of a parameter (Go).
//
// The count has no bound here, but summaryAliases cuts the list to maxAliasOuts (boundAliases), as for every language: a step
// names a place where a closure is made in this function, and an entry is made for each place the step's closure values may
// stand for (a target of capAlias[step], with its path below the parameter: aliasCap; and for each place that a pointer there
// may point to, ptrAlias: aliasCapCell), so the count follows the size of the function and the pointers it holds, and grows
// with the paths that a pointer can reach. The cut drops the entries at the end of the sort order, and the closure values of
// those steps lose their writes in the callers: a missed flow, not an extra one.
func (s *state) capSummaryAliases(sum *Summary) []AliasOut {
	if len(s.capAlias) == 0 || ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangDart || s.eng.prog.HasEnv {
		return nil
	}
	var out []AliasOut
	escaped := capsInSummary(sum)
	for seg, ts := range s.capAlias {
		if !escaped[capBaseOfSeg(seg)] {
			continue
		}
		for t := range ts {
			if p, ok := s.paramRoot[t.Root]; ok {
				out = append(out, AliasOut{Kind: aliasCap, Path: seg, Param: p, TPath: t.Path})
				continue
			}
			for u := range s.ptrAlias[t] {
				if p, ok := s.paramRoot[u.Root]; ok {
					out = append(out, AliasOut{Kind: aliasCapCell, Path: seg, Param: p, TPath: u.Path})
				}
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return lessAliasOut(out[i], out[j]) })
	return out
}

// capCell is the variable that the step seg stands for when the summary of a callee says aliasCapCell: a value of its own for each step, made
// once, so that what is written below it (capMirror) is written to what it holds a pointer to (ptrAlias).
func (s *state) capCell(seg string) Loc {
	v := s.capCells[seg]
	if v == nil {
		v = &sg.Value{Kind: sg.KResult, Func: s.fn, Name: "capcell"}
		if s.capCells == nil {
			s.capCells = map[string]*sg.Value{}
		}
		s.capCells[seg] = v
	}
	return Loc{own(v), ""}
}

// capBaseOfSeg is the closure part ("cap:<hash>") of a step of a captured value ("cap:<hash>:<i>").
func capBaseOfSeg(seg string) string {
	if j := strings.LastIndex(seg, ":"); j > len("cap:") {
		return seg[:j]
	}
	return seg
}

// capsInSummary are the closures (capBase) that the summary says anything about: one of them is in the path of an output or of
// an element, or of a sink. A caller reads the alias of a step of a closure (capMirror) only below that step in a cell of
// its own, and the cells of a caller hold a closure value that this function made only by what this summary says of it
// (the result, a parameter, a package variable: each an output). So the alias of a closure that the summary does not
// mention is read by no caller, and it is not said: it would only make the callers be analysed again for nothing, as the
// closures of a ring of functions that hand each other closures reach one more function in each round.
func capsInSummary(sum *Summary) map[string]bool {
	seen := map[string]bool{}
	note := func(p string) {
		for i := 0; i+5 <= len(p); i++ {
			if p[i] != '/' || p[i+1:i+5] != "cap:" {
				continue
			}
			j := i + 1
			for j < len(p) && p[j] != '/' {
				j++
			}
			seen[capBaseOfSeg(p[i+1:j])] = true
		}
	}
	for _, o := range sum.Outputs {
		note(o.Path)
		for _, oe := range o.Elems {
			note(oe.E.Path())
		}
	}
	for _, k := range sum.Sinks {
		note(k.Elem.Path())
	}
	return seen
}
