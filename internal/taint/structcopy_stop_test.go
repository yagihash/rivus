package taint

import (
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yagihash/rivus/internal/sg"
)

// A limit that passes inside one walk of the copies stops it, whether it is going from cell to cell or putting together what
// the cells say. No list with a part missing is kept, and noteStop says that the function is cut.
func TestHeldReachStopsAtALimit(t *testing.T) {
	const n = 200
	var root Root
	at := func(i int) Loc { return Loc{root, fmt.Sprintf("/c%d", i)} }
	// the first cell is a copy of n cells, each of which holds a pointer of its own
	walk := func(limitPassed func(reads int) bool) (*state, []Loc) {
		s := &state{eng: &Engine{prog: &sg.Program{}, opts: DefaultOptions()}, fn: &sg.Func{}, limit: time.Now().Add(time.Hour)}
		for i := 1; i <= n; i++ {
			s.addCopy(at(0), at(i))
			s.addAlias(at(i), Loc{root, fmt.Sprintf("/t%d", i)})
		}
		reads := 0
		clock := func() time.Time {
			if reads++; limitPassed(reads) {
				return time.Now().Add(2 * time.Hour)
			}
			return time.Now()
		}
		testClock.Store(&clock)
		return s, s.heldReach(at(0))
	}
	t.Cleanup(func() { testClock.Store(nil) })

	s, got := walk(func(int) bool { return false })
	if len(got) != n || s.exceeded {
		t.Fatalf("with no limit passed: %d places, cut %v, want %d and not cut", len(got), s.exceeded, n)
	}
	for _, c := range []struct {
		name   string
		passAt int
		steps  int64 // the most cells and places that the cut walk may have gone through
	}{
		{"from cell to cell", 1, 2},
		// the walk asks twice for each of the n cells and once for the first; after that the lists are put together
		{"putting the lists together", 2*n + 2, 2 * n},
	} {
		s, got := walk(func(reads int) bool { return reads >= c.passAt })
		if _, kept := s.heldReached[at(0)]; kept || got != nil || s.exceeded {
			t.Errorf("%s: %d places, kept %v, cut %v, want none, not kept and the state untouched", c.name, len(got), kept, s.exceeded)
		}
		if s.noteStop(); !s.exceeded {
			t.Errorf("%s: the function is not noted as cut", c.name)
		}
		if steps := s.eng.heldSteps.Load(); steps > c.steps {
			t.Errorf("%s: %d steps, want at most %d", c.name, steps, c.steps)
		}
	}
}

// The walks leave off without a word, so each stage says at its end that a limit passed: analyze before the summary stage
// sets a limit of its own, and the summary stage when the function is done, whether or not a unit of its work asked.
func TestTheEndOfEachStageNotesAPassedLimit(t *testing.T) {
	l := loadModule(t, "package zz\n\nfunc F() {}\n")
	o := DefaultOptions()
	o.MemoryStop = &atomic.Bool{}
	e := l.engine(l.sites(emptyRules()), emptyRules(), o)
	e.Run()
	var fn *sg.Func
	for _, f := range e.prog.Funcs {
		if strings.HasSuffix(e.funcID(f), "F") {
			fn = f
		}
	}
	if fn == nil {
		t.Fatal("no function F")
	}

	s := e.newState(fn)
	s.limit, s.timeLimit = time.Now().Add(-time.Second), degFuncTimeout
	if s.startSummary(); !s.exceeded || s.exceededBy != degFuncTimeout {
		t.Errorf("the limit of analyze had passed: cut %v by %d", s.exceeded, s.exceededBy)
	}

	if r := e.compute(fn); r.s.exceeded {
		t.Fatal("cut with no limit passed")
	}
	stop := func(string) { o.MemoryStop.Store(true) }
	atSummary.Store(&stop)
	t.Cleanup(func() { atSummary.Store(nil) })
	if r := e.compute(fn); !r.s.exceeded || r.s.exceededBy != degMemoryStop {
		t.Errorf("stopped in the summary stage: cut %v by %d", r.s.exceeded, r.s.exceededBy)
	}
}
