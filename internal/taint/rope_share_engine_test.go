package taint

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// The summaries of a run, also those of the analyses with function values given, hold one node for each equal rope and
// one column for each equal content, and are the same for any number of workers, as are the findings.
func TestSummariesAreSharedForAnyWorkers(t *testing.T) {
	t.Parallel()
	rules := testutil.Rules(t)
	var first string
	for _, w := range []int{1, 2, 16} {
		l := loadIR(t, testutil.Testdata(), "./cases/...")
		opts := DefaultOptions()
		opts.Workers = w
		e := l.engine(l.sites(rules), rules, opts)
		res := e.Run()

		var sums []*Summary
		for _, s := range e.summaries {
			sums = append(sums, s)
		}
		for _, s := range e.specs {
			sums = append(sums, s.sum)
		}
		checkRopesShared(t, w, sums)
		checkColumnsShared(t, w, sums)

		var b bytes.Buffer
		if err := e.WriteSummaryDump(&b); err != nil {
			t.Fatal(err)
		}
		for _, f := range res.Findings {
			fmt.Fprintf(&b, "%s %d\n", f.ID, f.PathSteps)
			for _, st := range f.Paths[0].StepList() {
				fmt.Fprintf(&b, "  %s|%s|%v|", st.Func, st.Desc, st.pos)
				if st.Model != nil {
					fmt.Fprint(&b, *st.Model)
				}
				for _, n := range st.Notes {
					fmt.Fprintf(&b, "|%s %s %s", n.Kind, n.Symbol, n.Detail)
				}
				b.WriteByte('\n')
			}
		}
		if first == "" {
			first = b.String()
		} else if b.String() != first {
			t.Errorf("workers %d gives other summaries or findings than workers 1", w)
		}
	}
}

// checkRopesShared checks that the summaries of a run hold one node for each equal rope.
func checkRopesShared(t *testing.T, w int, sums []*Summary) {
	t.Helper()
	// the number of a node by its content: of a leaf by its record, of a join by the numbers of its parts
	type node struct {
		rec  string
		l, r int
	}
	ids, seen, uses := map[node]int{}, map[*rope]int{}, 0
	var walk func(r *rope) int
	walk = func(r *rope) int {
		if r == nil {
			return 0
		}
		uses++
		if id, ok := seen[r]; ok {
			return id
		}
		k := node{}
		if r.s != nil {
			st := r.s.step()
			k.rec = fmt.Sprintf("%s|%s|%v|%d|%v|%s", st.Func, st.Desc, r.s.pos, r.s.kind, st.Model, st.Flat)
			for _, n := range st.Notes {
				cp := *n
				cp.StopsFlow, cp.CoarsenedSCC = false, nil
				k.rec += fmt.Sprintf("|%+v%p", cp, n.CoarsenedSCC)
			}
		} else {
			k.l, k.r = walk(r.l), walk(r.r)
		}
		if _, ok := ids[k]; ok {
			t.Errorf("workers %d: two nodes for one rope %+v", w, k)
		}
		ids[k] = len(ids) + 1
		seen[r] = ids[k]
		return ids[k]
	}
	for _, s := range sums {
		for _, o := range s.Outputs {
			for _, oe := range o.Elems {
				walk(oe.Steps)
				walk(oe.Lead)
			}
		}
		for _, sr := range s.Sinks {
			walk(sr.Steps)
		}
		if t.Failed() {
			t.FailNow()
		}
	}
	if len(seen) == 0 || uses <= len(seen) {
		t.Fatalf("workers %d: %d nodes used %d times: nothing is shared", w, len(seen), uses)
	}
}
