package taint

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yagihash/rivus/internal/model"
)

// A function that writes its parameter to many fields of its result has a summary with an element for each of them, made
// after the analysis of the function: a limit that passes there stops the summary too. The work limit cuts the analysis
// first, as it does with the functions whose summaries take longest.
const manyFields = 300

func manyElemsDir(t *testing.T) string {
	t.Helper()
	var b strings.Builder
	b.WriteString("package zz\n\ntype T struct {\n")
	for i := range manyFields {
		fmt.Fprintf(&b, "\tF%d string\n", i)
	}
	b.WriteString("}\n\nfunc fill(s string) T {\n\tvar t T\n")
	for i := range manyFields {
		fmt.Fprintf(&b, "\tt.F%d = s\n", i)
	}
	b.WriteString("\treturn t\n}\n")
	dir := t.TempDir()
	for name, body := range map[string]string{"go.mod": "module zz\n\ngo 1.27\n", "zz.go": b.String()} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestALimitStopsTheSummaryOfAFunctionToo(t *testing.T) {
	l := loadIR(t, manyElemsDir(t), "./...")
	rules := &model.Rules{Sinks: map[string][]model.Sink{}}
	run := func(set func(*Options), during func(*Options)) (*Result, int) {
		o := DefaultOptions()
		o.Workers = 1
		o.TimeUp, o.MemoryStop = &atomic.Bool{}, &atomic.Bool{}
		set(&o)
		hook := func(fn string) {
			if strings.HasSuffix(fn, "fill") {
				during(&o)
			}
		}
		atSummary.Store(&hook)
		e := l.engine(l.sites(rules), rules, o)
		res := e.Run()
		elems := 0
		for _, fn := range e.prog.Funcs {
			if sum := e.summaries[fn]; sum != nil && strings.HasSuffix(e.funcID(fn), "fill") {
				for _, out := range sum.Outputs {
					elems += len(out.Elems)
				}
			}
		}
		return res, elems
	}
	t.Cleanup(func() { atSummary.Store(nil); testClock.Store(nil) })

	_, whole := run(func(*Options) {}, func(*Options) {})
	if whole < manyFields {
		t.Fatalf("the whole summary has %d elements, want at least %d", whole, manyFields)
	}
	// the clock jumps past the limit of one function when the summary stage begins
	var jumped atomic.Bool
	clock := func() time.Time {
		if jumped.Load() {
			return time.Now().Add(time.Hour)
		}
		return time.Now()
	}
	testClock.Store(&clock)

	cases := []struct {
		name, note string
		budget     int
		during     func(*Options)
		memory     bool
	}{
		{name: "time of the run", note: "run_timeout", during: func(o *Options) { o.TimeUp.Store(true) }},
		{name: "memory of the run", note: "memory_stop", during: func(o *Options) { o.MemoryStop.Store(true) }, memory: true},
		{name: "time of one function", note: "func_timeout", during: func(*Options) { jumped.Store(true) }},
		{name: "after the work limit", note: "func_timeout", budget: manyFields / 2, during: func(*Options) { jumped.Store(true) }},
	}
	for _, c := range cases {
		jumped.Store(false)
		res, elems := run(func(o *Options) {
			if c.budget != 0 {
				o.Budget = c.budget
			}
		}, c.during)
		// the limits are looked at once in clockEvery units of work
		if elems > clockEvery {
			t.Errorf("%s: the stopped summary has %d elements of %d", c.name, elems, whole)
		}
		said := false
		for _, u := range res.Uncertainties {
			if strings.HasSuffix(u.Func, "fill") && strings.HasPrefix(u.Detail, c.note+":") {
				said = true
			}
		}
		if !said {
			t.Errorf("%s: no note %q for fill: %+v", c.name, c.note, res.Uncertainties)
		}
		if res.Stats.MemoryStopped != c.memory {
			t.Errorf("%s: memory stopped %v", c.name, res.Stats.MemoryStopped)
		}
	}
}
