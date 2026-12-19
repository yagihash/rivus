package graphcheck

import (
	"strings"
	"testing"
)

func graph(t *testing.T, lines ...string) *Graph {
	t.Helper()
	g, err := ParseCalls([]byte(strings.Join(lines, "\n")))
	if err != nil {
		t.Fatal(err)
	}
	return g
}

const (
	static = `{"site":"a.go:3:4","caller":"p.A","kind":"static","candidates":1,"callee":{"id":"p.B"}}`
	unres  = `{"site":"a.go:5:6","caller":"p.A","kind":"value","candidates":0,"unresolved":"implicit_callee_unknown"}`
	valued = `{"site":"a.go:5:6","caller":"p.A","kind":"value","candidates":1,"callee":{"id":"p.C"}}`
	ctxed  = `{"site":"a.go:5:6","caller":"p.A","kind":"value","candidates":0,"callee":{"id":"p.C"},"context":true}`
)

func TestSameCalls(t *testing.T) {
	if vs := SameCallsViolations(graph(t, static, unres), graph(t, static, unres)); len(vs) != 0 {
		t.Errorf("equal graphs: %v", vs)
	}
	// the index did not follow the call, and the analysis did: the true answer of a graph without the flow layer
	if vs := SameCallsViolations(graph(t, static, unres), graph(t, static, valued)); len(vs) != 0 {
		t.Errorf("a call that the index says it did not follow: %v", vs)
	}
	// the index names a callee that the analysis does not have
	vs := SameCallsViolations(graph(t, static, valued), graph(t, static, unres))
	if len(vs) != 1 || vs[0].Invariant != SameCalls || vs[0].Shape != "value" {
		t.Errorf("a callee that only the index names: %v", vs)
	}
	// two graphs with the flow layer have no such allowance
	vs = FlowSameCallsViolations(graph(t, static, unres), graph(t, static, valued))
	if len(vs) != 1 || vs[0].Invariant != FlowSameCalls {
		t.Errorf("flow graphs that differ: %v", vs)
	}
}

func TestStructureInFlow(t *testing.T) {
	if vs := StructureInFlowViolations(graph(t, static, unres), graph(t, static, valued)); len(vs) != 0 {
		t.Errorf("the structure layer says less: %v", vs)
	}
	if vs := StructureInFlowViolations(graph(t, static, valued), graph(t, static, valued)); len(vs) != 0 {
		t.Errorf("equal: %v", vs)
	}
	vs := StructureInFlowViolations(graph(t, static, valued), graph(t, static, unres))
	if len(vs) != 1 || vs[0].Invariant != StructureInFlow || vs[0].Shape != "value" {
		t.Errorf("a callee that only the structure layer names: %v", vs)
	}
}

func TestHopViolations(t *testing.T) {
	doc := `{"findings":[{"paths":[{"steps":[
		{"func":"p.A","desc":"source: x"},
		{"func":"p.A","desc":"call p.B"},
		{"func":"p.B","desc":"return"},
		{"func":"p.A","desc":"call p.D"},
		{"func":"p.D","desc":"store"},
		{"func":"p.E","desc":"load"}]}]}]}`
	vs, st, err := HopViolations([]byte(doc), graph(t, static))
	if err != nil {
		t.Fatal(err)
	}
	// A -> B is an edge (call), B -> A is the same edge (return), A -> D is not; D -> E is a store read elsewhere: not a call
	if len(vs) != 1 || !strings.Contains(vs[0].Detail, "p.A -> p.D") {
		t.Errorf("violations %v", vs)
	}
	if st.Hops != 4 || st.Checked != 3 {
		t.Errorf("stats %+v", st)
	}
}

func TestTracedViolations(t *testing.T) {
	traced := []byte("p.A\t5:6\tp.C\n")
	if vs := TracedViolations(traced, graph(t, valued)); len(vs) != 0 {
		t.Errorf("an edge: %v", vs)
	}
	if vs := TracedViolations(traced, graph(t, ctxed)); len(vs) != 0 {
		t.Errorf("a callee that the context gives is an edge: %v", vs)
	}
	if vs := TracedViolations(traced, graph(t, unres)); len(vs) != 1 || vs[0].Shape != "no_edge" {
		t.Errorf("a function that the call does not name: %v", vs)
	}
	if vs := TracedViolations(traced, graph(t, static)); len(vs) != 1 || vs[0].Shape != "no_call" {
		t.Errorf("no call at the place: %v", vs)
	}
}

func TestExceeds(t *testing.T) {
	up, down := Counts{"a": 2, "b": 0, "c": 1}.Exceeds(Counts{"a": 1, "b": 3})
	if len(up) != 2 || len(down) != 1 {
		t.Errorf("up %v down %v", up, down)
	}
}
