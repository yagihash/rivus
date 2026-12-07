package main

import (
	"reflect"
	"testing"
)

// TestClassifyCallsConventionCalleeRan checks that the callee of an edge that a line takes by its convention (lazy-init, std-callback) ran: an edge in
// it that matches no line is extra, as it is in the callee of a line that matches by its place.
func TestClassifyCallsConventionCalleeRan(t *testing.T) {
	callee, other := p("fixture.dart", 3, 5), p("fixture.dart", 9, 5)
	lazy := CallTruth{Fixture: "fx", Site: p("fixture.dart", 22, 17), Callee: callee, Name: "init", Implicit: true, Kind: "lazy-init", Stmt: p("fixture.dart", 14, 3)}
	main := p("fixture.dart", 50, 3)
	truths := []CallTruth{lazy, {Fixture: "fx", Site: main, Callee: other, Name: "g"}}
	res := &CallResult{Edges: []CallEdge{
		edge(main, other, "p.main", "p.g", "static"),
		edge(p("fixture.dart", 14, 20), callee, "p.main", "p.init", "static"), // taken by the lazy-init line
		edge(p("fixture.dart", 4, 3), other, "p.init", "p.g", "static"),       // in init: no line has it
	}}
	got := classes(ClassifyCalls("dart", "fx", truths, res))
	if want := []string{"implicit_edge", "edge", "extra"}; !reflect.DeepEqual(got, want) {
		t.Errorf("classes = %v, want %v", got, want)
	}
}
