package taint

import (
	"testing"
	"time"

	"github.com/yagihash/rivus/internal/sg"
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
	future := &state{eng: &Engine{}, limit: time.Now().Add(time.Hour)}
	for i := 0; i < 4*clockEvery; i++ {
		if future.outOfTime() {
			t.Fatal("a state before its limit stopped")
		}
	}
	past := &state{eng: &Engine{}, limit: time.Now().Add(-time.Second)}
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

// A clock that stopped the work inside the last instruction of a pass is a stop, not a function that reached its fixed point: analyze
// says exceeded (func_timeouts, the notes), and funcspec and resultseed do not take the partial result as a whole one.
func TestAnalyzeSaysExceededWhenTheClockStoppedTheLastInstruction(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/inter/...")
	rules := testutil.Rules(t)
	e := prog.engine(prog.sites(rules), rules, DefaultOptions())
	e.Run()
	var fn *sg.Func
	for _, f := range prog.sg.Funcs {
		if len(f.Blocks) > 0 {
			fn = f
			break
		}
	}
	if fn == nil {
		t.Fatal("no function with a body")
	}
	empty := *fn
	empty.Blocks = nil // nothing to transfer: the pass ends at once with the clock already up, as if the last instruction had set it
	s := e.newState(&empty)
	s.timeUp = true
	s.analyze()
	if !s.exceeded || s.exceededBy != degFuncTimeout {
		t.Errorf("exceeded = %v, by %d: a pass that ended on the clock was taken as a finished one", s.exceeded, s.exceededBy)
	}
}

// A state whose clock has passed stops taking cells within clockEvery adds, so a loop that adds a great many ends at once and
// the time past the limit stays small (the stop of one function is not left to the next look between instructions).
func TestAddStopsOnceTheClockIsUp(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/inter/...")
	rules := testutil.Rules(t)
	e := prog.engine(prog.sites(rules), rules, DefaultOptions())
	var fn *sg.Func
	for _, f := range prog.sg.Funcs {
		if len(f.Blocks) > 0 {
			fn = f
			break
		}
	}
	if fn == nil {
		t.Fatal("no function with a body")
	}
	s := e.newState(fn)
	s.limit = time.Now().Add(-time.Second)
	for i := 0; i < 100000; i++ {
		s.add(Loc{Root{}, ""}, ParamElem(i, ""), nil)
	}
	if !s.timeUp {
		t.Fatal("the clock was not seen to be up")
	}
	if s.adds > clockEvery {
		t.Errorf("%d adds were taken after the limit, want at most %d", s.adds, clockEvery)
	}
}

// The second analysis of a function ends by the end of the first one's time, not a whole -func-timeout of its own.
func TestSecondAnalysisEndsByNotAfter(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/inter/...")
	rules := testutil.Rules(t)
	e := prog.engine(prog.sites(rules), rules, DefaultOptions())
	e.Run()
	for _, f := range prog.sg.Funcs {
		if len(f.Blocks) == 0 {
			continue
		}
		s := e.newState(f)
		s.notAfter = time.Now().Add(-time.Second)
		s.analyze()
		if !s.exceeded || s.exceededBy != degFuncTimeout {
			t.Fatalf("exceeded=%v by=%d, want a stop on the clock", s.exceeded, s.exceededBy)
		}
		return
	}
	t.Fatal("no function with a body")
}

// The second analysis that withResultSeeds starts is given what the first one left of its time: when that is used up, it stops
// and the first analysis is kept.
func TestWithResultSeedsSpendsWhatTheFirstAnalysisLeft(t *testing.T) {
	prog := loadIR(t, testutil.Testdata(), "./cases/inter/...")
	rules := testutil.Rules(t)
	e := prog.engine(prog.sites(rules), rules, DefaultOptions())
	e.Run()
	for _, f := range prog.sg.Funcs {
		if len(f.Blocks) == 0 {
			continue
		}
		s := e.newState(f)
		s.analyze()
		if s.inDep() || len(s.returnedMade()) == 0 {
			continue
		}
		s.unfilledLeft = append(s.unfilledLeft[:0:0], unfilledRead{})
		s.limit = time.Time{}
		if e.withResultSeeds(f, s) == s {
			t.Fatal("with time left, the second analysis was not taken")
		}
		s.limit = time.Now().Add(-time.Second)
		if e.withResultSeeds(f, s) != s {
			t.Error("the second analysis was taken although the first left it no time")
		}
		return
	}
	t.Fatal("no function that returns what it made")
}
