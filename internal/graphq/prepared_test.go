package graphq_test

import (
	"fmt"
	"testing"

	"github.com/yagihash/rivus/internal/graphq"
)

// A wide search asks the same few things of every function it visits: each statement is prepared once, so their number does
// not grow with the functions.
func TestWideSearchPreparesAFixedNumberOfStatements(t *testing.T) {
	const most = 40
	for _, width := range []int{10, 500} {
		// S calls M0.., each of which calls its own N; the last N calls Z
		start := fnDef{id: "S"}
		fns := []fnDef{{id: "Z"}}
		for i := range width {
			m, n := fmt.Sprintf("M%d", i), fmt.Sprintf("N%d", i)
			start.calls = append(start.calls, call{"w.go", i + 1, 2, "", m, nil})
			nf := fnDef{id: n}
			if i == width-1 {
				nf.calls = []call{{"z.go", 1, 2, "", "Z", nil}}
			}
			fns = append(fns, fnDef{m, []call{{"m.go", i + 1, 2, "", n, nil}}}, nf)
		}
		e := build(t, append(fns, start))
		ask := func() int {
			r, err := e.Path("S", "Z", graphq.Options{})
			if err != nil {
				t.Fatal(err)
			}
			want := fmt.Sprintf("S>M%d>N%d>Z", width-1, width-1)
			if !r.Reachable || len(r.Paths) != 1 || pathIDs(r.Paths[0]) != want {
				t.Fatalf("width %d: %+v", width, r.Paths)
			}
			return graphq.DBOf(e).Prepared()
		}
		first := ask()
		if first > most {
			t.Errorf("width %d: %d statements were prepared, more than %d", width, first, most)
		}
		if again := ask(); again != first {
			t.Errorf("width %d: the same question prepared %d statements more", width, again-first)
		}
	}
}
