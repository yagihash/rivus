package taint

import (
	"testing"
	"time"

	"github.com/yagihash/rivus/internal/testutil"
)

// The clock is looked at inside the work of one instruction, so a call that applies a very large summary stops near the limit
// (a state with no limit never stops, and one past its limit stops within clockEvery looks).
func TestOutOfTime(t *testing.T) {
	none := &state{}
	for i := 0; i < 4*clockEvery; i++ {
		if none.outOfTime() {
			t.Fatal("a state with no limit stopped")
		}
	}
	future := &state{limit: time.Now().Add(time.Hour)}
	for i := 0; i < 4*clockEvery; i++ {
		if future.outOfTime() {
			t.Fatal("a state before its limit stopped")
		}
	}
	past := &state{limit: time.Now().Add(-time.Second)}
	looks := 0
	for !past.outOfTime() {
		if looks++; looks > clockEvery {
			t.Fatalf("a state past its limit did not stop within %d looks", clockEvery)
		}
	}
	if !past.outOfTime() {
		t.Error("a stopped state started again")
	}
}

// What the run went past its limit by is in the stats: the whole run's -timeout is the duration minus the limit.
func TestTimeoutOvershootIsSaid(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/inter/...")
	rules := testutil.Rules(t)
	st := prog.sites(rules)
	o := DefaultOptions()
	o.Timeout = time.Nanosecond
	stats := prog.engine(st, rules, o).Run().Stats
	if !stats.TimedOut {
		t.Fatal("the run did not time out")
	}
	if stats.TimeoutOvershootMilli != stats.DurationMilli {
		t.Errorf("timeout_overshoot_ms = %d, want duration_ms %d (the limit was under 1 ms)", stats.TimeoutOvershootMilli, stats.DurationMilli)
	}
	o = DefaultOptions()
	if s := prog.engine(st, rules, o).Run().Stats; s.TimeoutOvershootMilli != 0 || s.FuncTimeoutOvershootMilli != 0 {
		t.Errorf("a run with no limit reached says an overshoot: %+v", s)
	}
}
