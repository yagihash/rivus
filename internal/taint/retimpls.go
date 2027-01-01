package taint

import (
	"slices"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// maxReturnImpls is how many implementations of a method of a Go or Dart interface (or class) are asked what they return:
// each use of the result reads the summary of every one of them, and an interface such as Go's error or io.Reader may have
// any number. A call with more is followed for the result of none, and says so (noteReturnImpls).
const maxReturnImpls = 8

// followsReturn says whether what the summaries of the call's callees say about what it returns is read: a call of one
// function, and in Go and Dart a call through an interface that has up to maxReturnImpls implementations.
func (s *state) followsReturn(in *sg.Instr) bool {
	switch {
	case in.Callee == nil:
		return false
	case in.StaticID != "" || len(in.Candidates) == 1:
		return true
	}
	return s.asksImpls() && in.Callee.Kind == ir.CalleeDynamic && len(in.Candidates) > 1 && len(in.Candidates) <= maxReturnImpls
}

// asksImpls says whether the function is of a language where what several implementations return is followed.
func (s *state) asksImpls() bool {
	return s.isGo || ir.LangOf(ir.FuncID(s.fn.ID)) == ir.LangDart
}

// returnCallees are the callees of followsReturn that have a body and a summary, with the values bound to a closure. What
// the result is may be what any one of them says.
func (s *state) returnCallees(in *sg.Instr) (fns []returnCallee, bindings []*sg.Value) {
	if !s.followsReturn(in) {
		return nil, nil
	}
	cs, bindings := s.callees(in)
	for _, c := range cs {
		if c.fn == nil {
			continue
		}
		if sum := s.sumOf(c.fn); sum != nil {
			fns = append(fns, returnCallee{c.fn, sum})
		}
	}
	return fns, bindings
}

type returnCallee struct {
	fn  *sg.Func
	sum *Summary
}

// distinctLocs drops the repeats of ls, in the order that they are in.
func distinctLocs(ls []Loc) []Loc {
	// A plain loop, not slices.DeleteFunc with a closure: pointees is called from much of the analysis, and rivus' analysis
	// of itself carried what the closure does into the summaries of all its callers.
	seen := map[Loc]bool{}
	var out []Loc
	for _, l := range ls {
		if !seen[l] {
			seen[l] = true
			out = append(out, l)
		}
	}
	return out
}

const returnImplsDetail = "alias_impls: the method has more implementations than are asked what they return, and one of them returns a reference into what it was passed or to a package variable: a write made through the result is not followed there (rivus' limit, not the code's)"

// noteReturnImpls says returnImplsDetail at a call through an interface that has too many implementations for followsReturn,
// when one of them says that a result is a reference into an operand or to a package variable: the kinds that retAliasLocs
// (aliasRet, aliasRetGlobal) and returnedSlots (aliasIfaceElem) read.
func (s *state) noteReturnImpls(in *sg.Instr, fns []*sg.Func) {
	if !s.asksImpls() || s.inDep() || in.Callee.Kind != ir.CalleeDynamic || len(in.Candidates) <= maxReturnImpls {
		return
	}
	if slices.ContainsFunc(fns, func(fn *sg.Func) bool {
		sum := s.sumOf(fn)
		return sum != nil && slices.ContainsFunc(sum.Aliases, func(a AliasOut) bool {
			return (a.Kind == aliasRet || a.Kind == aliasRetGlobal || a.Kind == aliasIfaceElem) && a.Index < len(in.Dsts) && in.Dsts[a.Index] != nil
		})
	}) {
		s.newNote(in, KindDepthLimit, returnImplsDetail, s.callOf(in).sym)
	}
}
