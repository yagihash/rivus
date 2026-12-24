package taint

import "testing"

// The alias of a closure's step is said only when the summary says something of that closure.
func TestCapsInSummary(t *testing.T) {
	base := capBase("pkg.f$1")
	other := capBase("pkg.f$2")
	sum := &Summary{Outputs: []Output{
		{Kind: OutParam, Index: 1, Path: "/h/" + capSeg("pkg.f$1", 0) + "/x"},
		{Kind: OutResult, Index: 0, Path: "", Elems: []OutElem{{E: ParamElem(0, "/a/"+capSeg("pkg.f$3", 2))}}},
	}}
	got := capsInSummary(sum, false, nil)
	if !got[base] || !got[capBase("pkg.f$3")] {
		t.Errorf("closures named in a path are missing: %v", got)
	}
	if got[other] {
		t.Errorf("a closure the summary does not name is there: %v", got)
	}
	if capBaseOfSeg(capSeg("pkg.f$1", 7)) != base {
		t.Errorf("capBaseOfSeg: %q", capBaseOfSeg(capSeg("pkg.f$1", 7)))
	}
}
