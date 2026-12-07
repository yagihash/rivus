package main

import (
	"reflect"
	"testing"
)

// Two subclasses of one parent, and an edge of one of them only (at 1:1): one line is static_edge and the other static_silent_miss.
func TestClassifyCallsStaticSuperCtorOneEdge(t *testing.T) {
	res := &CallResult{Edges: []CallEdge{
		{Site: p("fixture.dart", 1, 1), Callee: p("fixture.dart", 1, 1), Caller: "u#Sub1.new", CalleeID: "u#Box.new", Symbol: "u#Box.new", Kind: "static"},
	}}
	rows := ClassifyCalls("dart", "fx", []CallTruth{
		staticTruth(p("fixture.dart", 20, 7), p("fixture.dart", 3, 7), "Box", true, "super-ctor"),
		staticTruth(p("fixture.dart", 24, 7), p("fixture.dart", 3, 7), "Box", true, "super-ctor"),
	}, res)
	want := []string{"static_edge", "static_silent_miss"}
	if got := classes(rows); !reflect.DeepEqual(got, want) {
		t.Fatalf("classes = %v, want %v", got, want)
	}
}

// With an edge for each subclass, both lines are static_edge.
func TestClassifyCallsStaticSuperCtorTwoEdges(t *testing.T) {
	res := &CallResult{Edges: []CallEdge{
		{Site: p("fixture.dart", 1, 1), Callee: p("fixture.dart", 1, 1), Caller: "u#Sub1.new", CalleeID: "u#Box.new", Symbol: "u#Box.new", Kind: "static"},
		{Site: p("fixture.dart", 1, 1), Callee: p("fixture.dart", 1, 1), Caller: "u#Sub2.new", CalleeID: "u#Box.new", Symbol: "u#Box.new", Kind: "static"},
	}}
	rows := ClassifyCalls("dart", "fx", []CallTruth{
		staticTruth(p("fixture.dart", 20, 7), p("fixture.dart", 3, 7), "Box", true, "super-ctor"),
		staticTruth(p("fixture.dart", 24, 7), p("fixture.dart", 3, 7), "Box", true, "super-ctor"),
	}, res)
	want := []string{"static_edge", "static_edge"}
	if got := classes(rows); !reflect.DeepEqual(got, want) {
		t.Fatalf("classes = %v, want %v", got, want)
	}
}

// The caller of an edge that a static line matched is not a function that ran: another edge of it is extra, and is not the loss of a call that ran.
func TestClassifyCallsStaticEdgeIsNotRan(t *testing.T) {
	res := &CallResult{Edges: []CallEdge{
		{Site: p("fixture.dart", 10, 9), Callee: p("fixture.dart", 4, 3), Caller: "u#fixture", CalleeID: "u#Box.named", Symbol: "u#Box.named", Kind: "static"},
		{Site: p("fixture.dart", 11, 9), Callee: p("fixture.dart", 6, 3), Caller: "u#fixture", CalleeID: "u#Box.other", Symbol: "u#Box.other", Kind: "static"},
	}}
	rows := ClassifyCalls("dart", "fx", []CallTruth{staticTruth(p("fixture.dart", 10, 9), p("fixture.dart", 4, 3), "Box.named", false, "")}, res)
	if got := classes(rows); !reflect.DeepEqual(got, []string{"static_edge"}) {
		t.Fatalf("classes = %v", got)
	}
}
