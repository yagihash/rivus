package taint

import (
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yagihash/rivus/internal/testutil"
)

// A limit that was already reached when the building of the findings starts still leaves them the grace; the flows left out
// past it are counted and noted.
func TestFindingsOfAStoppedRunAreBuiltForAGraceOnly(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/inter/...")
	rules := testutil.Rules(t)
	st := prog.sites(rules)
	// run stops at the end of the analysis of the stopAt-th function and returns how many functions were analysed.
	run := func(stopAt int, grace time.Duration) (*Result, int) {
		n := 0
		o := DefaultOptions()
		o.Workers = 1
		o.TimeUp = &atomic.Bool{}
		o.AfterFunc = func() {
			if n++; n == stopAt {
				o.TimeUp.Store(true)
			}
		}
		e := prog.engine(st, rules, o)
		e.lateGrace = grace
		return e.Run(), n
	}
	full, last := run(0, 0)
	if len(full.Findings) == 0 || full.FindingsNotBuilt != 0 {
		t.Fatalf("the whole run: %d findings, %d not built", len(full.Findings), full.FindingsNotBuilt)
	}

	res, _ := run(last, time.Hour)
	if len(res.Findings) != len(full.Findings) || res.FindingsNotBuilt != 0 {
		t.Errorf("within the grace: %d findings (%d not built), want %d", len(res.Findings), res.FindingsNotBuilt, len(full.Findings))
	}

	res, _ = run(last, 0)
	if len(res.Findings) != 0 || res.FindingsNotBuilt < len(full.Findings) || !res.Stats.TimedOut {
		t.Errorf("past the grace: %d findings, %d not built, timed out %v", len(res.Findings), res.FindingsNotBuilt, res.Stats.TimedOut)
	}
	noted := false
	for _, u := range res.Uncertainties {
		noted = noted || u.Kind == KindDepthLimit && strings.Contains(u.Detail, "were not made into findings")
	}
	if !noted {
		t.Error("no note says that flows were not made into findings")
	}
}
