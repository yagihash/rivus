package taint

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// The candidates of the calls of function values in testdata/go/cases/calleeloop are the functions that its @calls(...)
// comment lists, and no other: a function read from a slice, or received from a channel, that the function makes and keeps
// to itself has the functions put in it there (not every function put in a slice or sent on a channel of that type), and
// the forms that cannot be narrowed keep the candidates of the call graph.
func TestCandidatesOfLocalSlicesAndChannels(t *testing.T) {
	checkValueCandidates(t, "calleeloop")
}

// A flow through such a call (testdata/go/cases/calleeloop/flows.go) has no dynamic_dispatch note once the candidate is
// the one function put in it; it has a container_element_imprecision note when the slice holds more than one value (the
// closures of a loop), which is what tells that LoopCtrl, which is reported, may have no flow. A channel that one function
// is sent on has neither, and the function that is not sent on it is not called (ChanCtrl).
func TestNotesOfLocalSlicesAndChannels(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/calleeloop/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	st := prog.sites(rules)
	got := map[string]map[string]bool{}
	for _, f := range prog.engine(st, rules, DefaultOptions()).Run().Findings {
		name := f.Source.Func[strings.LastIndex(f.Source.Func, ".")+1:]
		got[name] = kindsOf(f.Uncertainties)
	}
	for name, want := range map[string]bool{"LoopFlow": true, "LoopCtrl": true, "ChanFlow": false} {
		ks, ok := got[name]
		switch {
		case !ok:
			t.Errorf("%s: no finding (found: %v)", name, got)
		case ks[KindDynamicDispatch]:
			t.Errorf("%s: a dynamic_dispatch note, the call has one candidate: %v", name, ks)
		case ks[KindContainerImprecision] != want:
			t.Errorf("%s: container_element_imprecision is %v, want %v: %v", name, ks[KindContainerImprecision], want, ks)
		}
	}
	if _, ok := got["ChanCtrl"]; ok {
		t.Errorf("ChanCtrl: a flow through a function that is not sent on the channel is reported")
	}
}
