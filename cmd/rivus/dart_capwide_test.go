package main

import (
	"regexp"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/taint"
)

// The closures given to one wrapper fill a cell of its parameter past the limit, and the merge into the whole parameter
// does not carry what they captured. A flow that is not found for that must come with a note that says flows can be
// lost: a note that only says there are more flows would call the result complete.
func TestDartLostCapturedValuesAreSaid(t *testing.T) {
	fx := dartFixture(t, "capwide")
	cases := regexp.MustCompile(`(?m)^void (m\w+)\(`).FindAllStringSubmatch(fx.read(t, "lib.dart"), -1)
	if len(cases) != 32 {
		t.Fatalf("%d cases in the fixture, want 32", len(cases))
	}
	res := fx.analyze(t, nil)
	said := false
	for _, u := range res.Uncertainties {
		if u.Kind == taint.KindDepthLimit && len(u.Candidates) > 0 && strings.Contains(u.Detail, "flows of captured values can be lost") {
			said = true
			// a function of a dependency cuts its paths at another depth
			if !strings.Contains(u.Detail, "in the functions of the dependencies: ") {
				t.Errorf("the note gives one depth only: %s", u.Detail)
			}
		}
	}
	seen := sinkFuncs(res)
	for _, m := range cases {
		switch found, real := seen[m[1]], strings.HasSuffix(m[1], "F"); {
		case found && !real:
			t.Errorf("%s: a finding where no value of the source is captured", m[1])
		case !found && real && !said:
			t.Errorf("%s: the flow is not found, and no note says that flows of captured values can be lost", m[1])
		}
	}
}
