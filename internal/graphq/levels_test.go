package graphq_test

import (
	"fmt"
	"testing"

	"github.com/yagihash/rivus/internal/graphq"
)

// The functions of a level are read together; of two edges of the same rank between two functions the first in the file is still
// the one a path goes through, whatever the order of the rows and of the other functions of the level.
func TestPathTakesTheFirstOfTwoEdgesOfOneRankInALevel(t *testing.T) {
	e := build(t, []fnDef{
		{"S", []call{{"s.go", 1, 2, "", "M1", nil}, {"s.go", 2, 2, "", "M2", nil}}},
		// the call written first is the later one of the file
		{"M1", []call{{"m.go", 9, 2, "", "N", nil}, {"m.go", 3, 2, "", "N", nil}}},
		{"M2", []call{{"a.go", 8, 2, "", "N", nil}, {"a.go", 4, 2, "", "N", nil}}},
		{"N", nil},
	})
	r, err := e.Path("S", "N", graphq.Options{})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, p := range r.Paths {
		got[pathIDs(p)] = p.Steps[1].At
	}
	if want := (map[string]string{"S>M1>N": "m.go:3:2", "S>M2>N": "a.go:4:2"}); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("%v, want %v", got, want)
	}
}

// fan is a start that calls width functions, each of which calls its own leaf and Z; with width over graphdb.ReadAhead their level is
// read in two slices.
func fan(t *testing.T, width int) *graphq.Engine {
	start := fnDef{id: "S"}
	var fns []fnDef
	for i := range width {
		m, n := fmt.Sprintf("M%03d", i), fmt.Sprintf("N%03d", i)
		start.calls = append(start.calls, call{"s.go", i + 1, 2, "", m, nil})
		fns = append(fns, fnDef{m, []call{{"m.go", i + 1, 2, "", n, nil}, {"m.go", i + 1, 8, "", "Z", nil}}}, fnDef{n, nil})
	}
	fns = append(fns, fnDef{id: "Z"})
	return build(t, append(fns, start))
}

// The limit of edges cuts in the middle of a level, at the function it did before the level was read at once: what was read of
// the functions after it is not in the answer.
func TestLimitCutsInTheMiddleOfALevel(t *testing.T) {
	const width = 450
	e := fan(t, width)
	for _, over := range []int{2, 420} {
		r, err := e.Callees("S", graphq.Options{Depth: 2, Limit: width + over})
		if err != nil {
			t.Fatal(err)
		}
		// the width edges of depth 1, then over of depth 2; the next function is cut, and those after it are not expanded
		if len(r.Edges) != width+over || r.Edges[len(r.Edges)-1].From != fmt.Sprintf("M%03d", over/2-1) {
			t.Fatalf("over %d: %d edges, the last %+v", over, len(r.Edges), r.Edges[len(r.Edges)-1])
		}
		// cut at the first edge of M<over/2>: the functions after it, and those reached so far, are not expanded
		if r.Truncated.Count != 2 || r.Truncated.Unexpanded != width-over/2-1+over/2+1 {
			t.Errorf("over %d: %+v", over, r.Truncated)
		}
	}
	// every function of both slices is expanded
	r, err := e.Callees("S", graphq.Options{Depth: 2, Limit: 3 * width})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Edges) != 3*width || r.Truncated.Count != 0 {
		t.Errorf("%d edges, %+v", len(r.Edges), r.Truncated)
	}
	c, err := e.Callers("Z", graphq.Options{Depth: 2, Limit: 3 * width})
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Edges) != 2*width {
		t.Errorf("callers: %d edges", len(c.Edges))
	}
}
