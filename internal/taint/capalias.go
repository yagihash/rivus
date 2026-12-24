package taint

import (
	"slices"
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
// arguments share it, as the turns of a loop that make a closure do (capcells.go). The closure value that a call hands back is
// told apart by its cell (capOfCall): what is called through that value (or a copy of it: copyOrigin) is written to the arguments of
// that call only. Where the value has moved on (a φ, a list, a field) there is no entry, and it is written to the arguments of
// every call. So is a value that may be the closure of another call (capfresh.go).

// aliasCap is the Kind of an AliasOut that says that the step Path (a capSeg) of the closure values of the function stands for the
// object of the parameter Param, below TPath.
const aliasCap = "cap"

// aliasCapCell is the Kind of an AliasOut that says that the step Path of the closure values stands for a variable (a cell) that
// holds a pointer to the object of the parameter Param, below TPath: a parameter that a closure names is captured by reference, as a
// variable that holds it. The caller has no such variable, so it makes one up (capCell).
const aliasCapCell = "capcell"

// capSummaryAliases are the steps of the closure values of this function that stand for the object of a parameter (Go, Dart).
// In Dart only the closures that a result holds: a closure that is only stored in an object of the caller (init()) would be
// written to every argument that any call of the method gave, as every object is held by pointer.
//
// The count has no bound here, but summaryAliases cuts the list to maxAliasOuts (boundAliases), as for every language: a step
// names a place where a closure is made in this function, and an entry is made for each place the step's closure values may
// stand for (a target of capAlias[step], with its path below the parameter: aliasCap; and for each place that a pointer there
// may point to, ptrAlias: aliasCapCell), so the count follows the size of the function and the pointers it holds, and grows
// with the paths that a pointer can reach. The cut drops the entries at the end of the sort order, and the closure values of
// those steps lose their writes in the callers: a missed flow, not an extra one.
func (s *state) capSummaryAliases(sum *Summary) []AliasOut {
	if len(s.capAlias) == 0 || (s.eng.prog.HasEnv && ir.LangOf(ir.FuncID(s.fn.ID)) != ir.LangDart) {
		return nil
	}
	var out []AliasOut
	escaped := capsInSummary(sum, ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangDart, s.capBaseOfOrigin)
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

// addCalleeCapAlias records what a call of the function says of the step seg: for the whole function (capAlias), and for
// each closure value that the call hands back, when the callee fn makes what it hands back (capOfCall).
func (s *state) addCalleeCapAlias(in *sg.Instr, fn *sg.Func, seg string, t Loc) bool {
	changed := s.addCapAlias(seg, t)
	for i, d := range in.Dsts {
		if d.Class != ir.ClassFunc || !s.eng.handsOnlyMade(fn, i) {
			continue
		}
		k := Loc{own(d), seg}
		if s.capOfCall[k] == nil {
			if s.capOfCall == nil {
				s.capOfCall = map[Loc]map[Loc]struct{}{}
			}
			s.capOfCall[k] = map[Loc]struct{}{}
		}
		if _, ok := s.capOfCall[k][t]; !ok {
			s.capOfCall[k][t] = struct{}{}
			changed = true
		}
	}
	return changed
}

// capCellsOf are the variables that the step seg stands for when the summary of the function that in calls says aliasCapCell: one
// for each closure value that the call hands back, so that the arguments of two calls are not mixed in one variable, and one for
// the step when it hands back none. Each is a value of its own, made once, so that what is written below it (capMirror) is
// written to what it holds a pointer to (ptrAlias).
func (s *state) capCellsOf(in *sg.Instr, seg string) []Loc {
	var out []Loc
	for _, d := range in.Dsts {
		if d.Class == ir.ClassFunc {
			out = append(out, s.capCell(d, seg))
		}
	}
	if len(out) == 0 {
		out = append(out, s.capCell(nil, seg))
	}
	return out
}

func (s *state) capCell(closure *sg.Value, seg string) Loc {
	k := capCellKey{closure, seg}
	v := s.capCells[k]
	if v == nil {
		// named apart from the other cells, so that the order of the roots (cmpRootValue) does not depend on the run
		v = &sg.Value{Kind: sg.KResult, Func: s.fn, Name: "capcell " + seg}
		if closure != nil {
			v.Name, v.Index = v.Name+" "+closure.Name, closure.Index
		}
		if s.capCells == nil {
			s.capCells = map[capCellKey]*sg.Value{}
		}
		s.capCells[k] = v
	}
	return Loc{own(v), ""}
}

type capCellKey struct {
	closure *sg.Value
	seg     string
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
//
// An output whose cell a cut marked (capCutElem) has lost the steps below it: the closures that its function values name
// (baseOf) are said too, or a caller would not follow what they write to what they captured. Not in Dart (resultsOnly), which
// does not follow such a write at any depth.
func capsInSummary(sum *Summary, resultsOnly bool, baseOf func(id string) string) map[string]bool {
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
		if resultsOnly && o.Kind != OutResult {
			continue
		}
		note(o.Path)
		marked := !resultsOnly && slices.ContainsFunc(o.Elems, func(oe OutElem) bool { return oe.E == capCutElem })
		for _, oe := range o.Elems {
			note(oe.E.Path())
			if marked && isFuncElem(oe.E) && oe.E != capCutElem {
				seen[baseOf(strings.TrimPrefix(oe.E.Origin(), funcOrigin))] = true
			}
		}
	}
	for _, k := range sum.Sinks {
		if resultsOnly {
			break
		}
		note(k.Elem.Path())
	}
	return seen
}
