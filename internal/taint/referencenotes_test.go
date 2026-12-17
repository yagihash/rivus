package taint

import "testing"

func TestSplitNotes(t *testing.T) {
	one := &Uncertainty{Kind: KindDynamicDispatch, Candidates: []string{"a"}}
	narrowed := &Uncertainty{Kind: KindDynamicDispatch, Candidates: []string{"a"}, NarrowedFrom: 3}
	many := &Uncertainty{Kind: KindDynamicDispatch, Candidates: []string{"a", "b"}}
	none := &Uncertainty{Kind: KindDynamicDispatch}
	conc := &Uncertainty{Kind: KindConcurrency}
	cw := &Uncertainty{Kind: KindClosedWorldAssumed}
	keep, ref := splitNotes([]*Uncertainty{one, narrowed, many, none, conc, cw})
	want := []*Uncertainty{narrowed, many, none, cw}
	if len(keep) != len(want) {
		t.Fatalf("keep = %v, want %v", keep, want)
	}
	for i := range want {
		if keep[i] != want[i] {
			t.Errorf("keep[%d] = %v, want %v", i, keep[i], want[i])
		}
	}
	if len(ref) != 1 || ref[0] != conc {
		t.Errorf("ref = %v, want only the concurrency note", ref)
	}
	if k, r := splitNotes([]*Uncertainty{many}); len(k) != 1 || r != nil {
		t.Errorf("nothing to move: keep=%v ref=%v", k, r)
	}
}
