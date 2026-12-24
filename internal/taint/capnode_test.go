package taint

import "testing"

// The flows through closures made in a recursion, or held deep in an object, are found.
func TestCapRecursion(t *testing.T) { checkCase(t, "caprec") }

// With the captured values held in nodes (capnode.go), no flow of caprec is lost. It is not exact: a node is shared by
// every closure value of its closure, so there are findings besides the expected ones.
func TestCapNodeKeepsFlows(t *testing.T) {
	// not parallel: capNodes is read by every analysis of the package
	defer func(old bool) { capNodes = old }(capNodes)
	capNodes = true
	res, _ := runCase(t, "caprec")
	got := map[string]bool{}
	for _, f := range res.Findings {
		got[pairKey(line{f.Source.Position.File, f.Source.Position.Line}, line{f.Sink.Position.File, f.Sink.Position.Line})] = true
	}
	for k := range readExpectations(t, "cases/caprec").pairs() {
		if !got[k] {
			t.Errorf("missing finding: %s", k)
		}
	}
}
