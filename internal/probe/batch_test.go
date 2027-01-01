package probe

import (
	"context"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/taint"
)

const heavyPkg = "example.com/heavy"

func probeHeavy(t *testing.T, cfg Config) *Report {
	t.Helper()
	cfg.Dir, cfg.Load, cfg.Packages = "testdata/heavy", []string{"./..."}, []string{heavyPkg}
	cfg.RuleFiles = []string{"testdata/heavy.yaml"}
	r, err := Run(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func funcOf(t *testing.T, r *Report, symbol string) FuncReport {
	t.Helper()
	i := slices.IndexFunc(r.Funcs, func(f FuncReport) bool { return f.Symbol == symbol })
	if i < 0 {
		t.Fatalf("%s is not reported", symbol)
	}
	return r.Funcs[i]
}

// Analysing in batches finds of each function what one run of everything finds.
func TestBatchesAreAsOneRun(t *testing.T) {
	for _, numeric := range []bool{false, true} {
		for _, cfg := range []Config{
			{Dir: "testdata/lib", Packages: []string{"example.com/lib"}},
			{Dir: "testdata/heavy", Packages: []string{heavyPkg}},
		} {
			cfg.Load, cfg.Numeric = []string{"./..."}, numeric
			if cfg.RuleFiles = []string{"testdata/rows.yaml"}; cfg.Dir == "testdata/heavy" {
				cfg.RuleFiles = []string{"testdata/heavy.yaml"}
			}
			run := func(whole bool) (*Report, int) {
				runs := 0
				cfg.Whole = whole
				cfg.tune = func(_ *taint.Options, part *sg.Program) {
					runs++
					// every batch has what its package does when it is loaded
					if cfg.Dir == "testdata/heavy" && part.ByID[heavyPkg+".init"] == nil {
						t.Errorf("run %d is without the initializer of the package", runs)
					}
				}
				r, err := Run(context.Background(), cfg)
				if err != nil {
					t.Fatal(err)
				}
				return r, runs
			}
			one, oneRuns := run(true)
			many, manyRuns := run(false)
			if manyRuns <= oneRuns {
				t.Errorf("%s: %d runs in batches, %d of everything", cfg.Dir, manyRuns, oneRuns)
			}
			if !reflect.DeepEqual(many.Funcs, one.Funcs) {
				t.Errorf("%s numeric=%v: in batches %+v, in one run %+v", cfg.Dir, numeric, many.Funcs, one.Funcs)
			}
			if !slices.Equal(many.Missing, one.Missing) || (cfg.Dir == "testdata/lib") != (len(many.Missing) > 0) {
				t.Errorf("%s: missing %q, in one run %q", cfg.Dir, many.Missing, one.Missing)
			}
			// a function that more than one batch reaches is counted once
			elems := 0
			for id := range maps.Keys(many.Summaries) {
				if many.Summaries[id] != one.Summaries[id] {
					t.Errorf("%s: %s: %q, in one run %q", cfg.Dir, id, many.Summaries[id], one.Summaries[id])
				}
				elems++
			}
			if elems == 0 || many.Stats.SummaryElems != elemsOf(t, many) || many.Stats.SummaryElems > one.Stats.SummaryElems {
				t.Errorf("%s: %d summaries, %d elements, in one run %d", cfg.Dir, elems, many.Stats.SummaryElems, one.Stats.SummaryElems)
			}
		}
	}
}

// A limit that stops the run of the heavy function cuts that function alone.
func TestALimitCutsWhatReachesTheHeavyFunctionOnly(t *testing.T) {
	whole := probeHeavy(t, Config{Whole: true})
	for _, c := range []struct {
		numeric bool
		// onPlain stops the second run of -numeric-taint only, the one without the flag
		onPlain bool
		want    Outcome
	}{
		{want: OutOfMemory},
		{want: OutOfTime},
		{numeric: true, want: OutOfMemory},
		{numeric: true, onPlain: true, want: OutOfMemory},
	} {
		r := probeHeavy(t, Config{Numeric: c.numeric, tune: func(o *taint.Options, part *sg.Program) {
			if part.ByID[heavyPkg+".four"] == nil || c.onPlain && o.NumericTaint {
				return
			}
			over := &atomic.Bool{}
			over.Store(true)
			if c.want == OutOfTime {
				o.Timeout = time.Nanosecond
			} else {
				o.MemoryStop = over
			}
		}})
		heavy := funcOf(t, r, heavyPkg+".Heavy")
		if !heavy.Cut || heavy.CutBy != c.want {
			t.Errorf("%+v: Heavy %+v", c, heavy)
		}
		for _, symbol := range []string{heavyPkg + ".Light", "(*" + heavyPkg + ".Holder).Keep"} {
			if got, want := funcOf(t, r, symbol), funcOf(t, whole, symbol); !c.numeric && !reflect.DeepEqual(got, want) || got.Cut {
				t.Errorf("%+v: %+v, in one run %+v", c, got, want)
			}
		}
		tally := TallyOf([]PackageReport{{Outcome: Done, Report: r}})
		if tally.Cut[c.want] != 1 || tally.Cut[Done] != 0 {
			t.Errorf("%+v: %+v", c, tally.Cut)
		}
	}
}

// The limits that the process of a package is given cut the functions, with the limit named.
func TestRunStopsAtItsBounds(t *testing.T) {
	for want, at := range map[Outcome]bounds{
		OutOfTime:   {deadline: time.Now()},
		OutOfMemory: {memory: 1},
	} {
		r := probeHeavy(t, Config{stopAt: at})
		for _, f := range r.Funcs {
			if !f.Cut || f.CutBy != want {
				t.Errorf("%s: %+v", want, f)
			}
		}
		if len(r.Funcs) != 3 {
			t.Errorf("%s: %d functions", want, len(r.Funcs))
		}
	}
}

// A child stops short of the limits of its process.
func TestAChildStopsShortOfItsLimits(t *testing.T) {
	start := time.Now()
	got := job{Memory: 4 << 30, Time: 2 * time.Minute}.bounded(start).stopAt
	if want := (bounds{deadline: start.Add(105 * time.Second), memory: 3 << 30}); got != want {
		t.Errorf("%+v, want %+v", got, want)
	}
	if c := (job{}).bounded(start); !c.noSummaries {
		t.Error("the process of a package makes the summaries that it does not send")
	}
	if got := (job{}).bounded(start).stopAt; got != (bounds{}) {
		t.Errorf("no limit: %+v", got)
	}
}

// What a run left behind is given back before the memory is looked at: else the run after a stopped one stops as it
// starts.
func TestMemoryStopFreesWhatTheRunBeforeLeft(t *testing.T) {
	var held atomic.Uint64
	s := &memoryStop{limit: 10, held: held.Load, free: func() { held.Store(5) }}
	held.Store(20)
	end := s.watch()
	if s.flag.Load() {
		t.Error("stopped by what was left behind")
	}
	held.Store(20)
	for deadline := time.Now().Add(10 * time.Second); !s.flag.Load() && time.Now().Before(deadline); {
		time.Sleep(10 * time.Millisecond)
	}
	end()
	if !s.flag.Load() {
		t.Error("not stopped over the limit")
	}
	// what cannot be given back stops the next run at once
	s.free = func() {}
	defer s.watch()()
	if !s.flag.Load() {
		t.Error("not stopped while over the limit")
	}
}

// A run that was stopped does not put what it left partial over what another run found of the function.
func TestAPartialSummaryDoesNotReplaceAWholeOne(t *testing.T) {
	r := &Report{Summaries: map[string]string{}}
	partial := func(id string) bool { return id != "done" }
	for _, dump := range []string{"cut\telems=3\nlater\telems=1\ndone\telems=1\n", "cut\telems=1\ndone\telems=2\n"} {
		if err := r.merge(dump, partial); err != nil {
			t.Fatal(err)
		}
	}
	// a partial one fills a gap
	want := map[string]string{"cut": "elems=3", "later": "elems=1", "done": "elems=2"}
	if !maps.Equal(r.Summaries, want) {
		t.Errorf("%v, want %v", r.Summaries, want)
	}
}

// elemsOf adds up the elements that the lines of the summaries say.
func elemsOf(t *testing.T, r *Report) (sum int) {
	t.Helper()
	for id, line := range r.Summaries {
		var n int
		if _, err := fmt.Sscanf(line, "elems=%d", &n); err != nil {
			t.Fatalf("%s: %q: %v", id, line, err)
		}
		sum += n
	}
	return sum
}
