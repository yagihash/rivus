package taint

import (
	"testing"

	"github.com/yagihash/rivus/internal/ir"
	"github.com/yagihash/rivus/internal/sg"
)

// A hop with a lead (the steps of the writer of a global variable, put before the call) is plain: the look-aheads skip an element
// that is there with such a hop, as add does. The first reason stays and keeps its lead; the lead of the hop that is skipped was
// never kept by add either, so the steps of the path do not change.
func TestPlainHopWithLeadIsSkippedLikeAdd(t *testing.T) {
	str := &sg.Value{Class: ir.ClassString}
	l := Loc{Root{str, -1}, "/x"}
	e := RealElem("user_input", "site-1")
	from := ref{Loc{Root{str, -1}, "/src"}, e}
	lead1 := leaf(newRec("w1", "writer one", cpos{}, nil, nil))
	lead2 := leaf(newRec("w2", "writer two", cpos{}, nil, nil))

	s := &state{eng: &Engine{opts: DefaultOptions()}, cells: map[Root]map[string]Set{}}
	first := newWhyFrom(nil, "call f", from.Loc, from.E)
	first.kind = stepCall
	first.setLead(lead1)
	s.add(l, e, first)

	if !first.plain() {
		t.Fatal("a hop with a lead only is not plain")
	}
	if !s.plainExists(l, e, from, true, 0) || !s.addsNothing(s.placeAll([]Loc{l}), e, from, true, true, 0) {
		t.Error("the look-aheads must skip an element that is there with a plain hop that has a lead")
	}
	second := newWhyFrom(nil, "call f", from.Loc, from.E)
	second.kind = stepCall
	second.setLead(lead2)
	s.add(l, e, second)
	if got := s.whyOf(ref{l, e}); got != first || got.rare.lead != lead1 {
		t.Errorf("add replaced the first reason or its lead")
	}
}

func TestStepKindShowsACall(t *testing.T) {
	f := Step{Func: "a"}
	call := Step{Func: "a", Desc: "call g", kind: stepCall}
	text := Step{Func: "a", Desc: "call g"} // the text alone does not make a call
	next := Step{Func: "b"}
	flat := []Step{call, next}
	if !shownStep(call, flat, 0) {
		t.Error("a call into another function is shown")
	}
	if shownStep(text, []Step{text, next}, 0) {
		t.Error("the description does not decide")
	}
	if shownStep(call, []Step{call, f}, 0) {
		t.Error("a call followed by a step of the same function is not shown")
	}
}
