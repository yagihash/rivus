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
	found  = `{"site":"a.go:5:6","caller":"p.A","kind":"value","candidates":0,"unresolved":"implicit_callee_unknown","found":[{"id":"p.C"}]}`
)

func TestSameCalls(t *testing.T) {
	if vs := SameCallsViolations(graph(t, static, unres), graph(t, static, unres)); len(vs) != 0 {
		t.Errorf("equal graphs: %v", vs)
	}
	vs := SameCallsViolations(graph(t, static, unres), graph(t, static, valued))
	if len(vs) != 1 || vs[0].Invariant != SameCalls || vs[0].Shape != "value" {
		t.Errorf("a call that the analysis resolves and the index does not: %v", vs)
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
	if vs := TracedViolations(traced, graph(t, found)); len(vs) != 1 || vs[0].Shape != "found_only" {
		t.Errorf("a function that the call only lists as found: %v", vs)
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
