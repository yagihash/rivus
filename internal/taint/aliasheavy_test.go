package taint

import (
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yagihash/rivus/internal/model"
)

const aliasHeavyModel = `model: example/fz
language: go
entries:
- function: zz.src
  value_from: [{label: http.request, at: result}]
- function: zz.sink
  used_as: [{label: sql.statement, at: arg1}]
`

// testdata/aliasheavy.go is a small program whose main has so many aliases that its analysis does not end in any time that a
// test can take: the walks of the aliases are most of it. A limit that passes while they run stops them, the function is said
// to be cut, and what the other functions have is given. The limit passes at a count of the walk's work, not at a time.
func TestWalksOfTheAliasesStopAtALimit(t *testing.T) {
	src, err := os.ReadFile("testdata/aliasheavy.go")
	if err != nil {
		t.Fatal(err)
	}
	// a function of its own, whose flow is found whatever main comes to
	l := loadModule(t, string(src)+"\nfunc apart() { sink(9, src(\"apart\")) }\n")
	rules := model.Merge(layeredSets(t, map[string]string{"m.yaml": aliasHeavyModel, "rules.yaml": outSinkRules})...)
	if err := rules.Validate(); err != nil {
		t.Fatal(err)
	}
	const passAt = 150_000 // steps of the walk of the copies, far into main

	t.Cleanup(func() { testClock.Store(nil) })
	for _, c := range []struct{ name, note string }{
		{"time of one function", "func_timeout"},
		{"memory of the run", "memory_stop"},
	} {
		o := DefaultOptions()
		o.FuncTimeout = 10 * time.Minute // not reached by a slow machine
		o.MemoryStop = &atomic.Bool{}
		e := l.engine(l.sites(rules), rules, o)
		clock := func() time.Time {
			if e.heldSteps.Load() < passAt {
				return time.Now()
			}
			if c.note == "memory_stop" {
				o.MemoryStop.Store(true)
				return time.Now()
			}
			return time.Now().Add(time.Hour)
		}
		testClock.Store(&clock)
		res := e.Run()

		if steps := e.heldSteps.Load(); steps < passAt || steps > passAt*3/2 {
			t.Errorf("%s: the walk did %d steps, the limit passed at %d", c.name, steps, passAt)
		}
		said := false
		for _, u := range res.Uncertainties {
			said = said || u.Func == "zz.main" && strings.HasPrefix(u.Detail, c.note+":")
		}
		if !said {
			t.Errorf("%s: no note %q for main: %+v", c.name, c.note, res.Uncertainties)
		}
		// a memory stop ends the whole run: which functions were done by then is not said here
		if c.note == "func_timeout" && len(res.Findings) == 0 {
			t.Errorf("%s: no finding of apart", c.name)
		}
	}
}
