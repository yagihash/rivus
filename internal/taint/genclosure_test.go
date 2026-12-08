package taint

import (
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/testutil"
)

// A function literal in a generic function is one candidate of a call of the value, not two (the body of the generic function
// and its instance: internal/valuecalls/generic.go), so the flow has no dynamic_dispatch uncertainty
// (testdata/go/cases/genclosure: N has none, U has it as the literal is made at two places).
func TestGenericFunctionLiteralIsOneCandidate(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/genclosure/...")
	rules := testutil.Rules(t)
	rules.Expand(prog.gossa, 0)
	st := prog.sites(rules)
	got := map[string]bool{}
	for _, f := range prog.engine(st, rules, DefaultOptions()).Run().Findings {
		name := f.Source.Func[strings.LastIndex(f.Source.Func, ".")+1:]
		got[name] = got[name] || kindsOf(f.Uncertainties)[KindDynamicDispatch]
	}
	for _, n := range []string{"UseGenericN", "PlainN"} {
		if d, ok := got[n]; !ok || d {
			t.Errorf("%s: want a finding with no dynamic_dispatch (found: %v)", n, got)
		}
	}
	if !got["ChooseU"] {
		t.Errorf("ChooseU: want a finding with dynamic_dispatch (found: %v)", got)
	}
}
