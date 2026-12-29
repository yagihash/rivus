package taint

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/testutil"
)

// jitterRun analyses the program with the order of the workers shaken by seed (a random wait before each unit of
// work: the components of a level, the functions of a round of a large component) and returns what must not depend on
// it: the summaries (one line for each function, with the digest), the findings and the stats without the clocks.
func jitterRun(t *testing.T, dir, pattern string, workers int, seed int64) string {
	t.Helper()
	rules := testutil.Rules(t)
	l := loadIR(t, dir, pattern)
	o := DefaultOptions()
	o.Workers = workers
	e := l.engine(l.sites(rules), rules, o)
	if seed != 0 {
		var mu sync.Mutex
		rng := rand.New(rand.NewSource(seed))
		hook := func(int) {
			mu.Lock()
			d := time.Duration(rng.Intn(400)) * time.Microsecond
			mu.Unlock()
			time.Sleep(d)
		}
		dispatchJitter.Store(&hook)
		defer dispatchJitter.Store(nil)
	}
	r := e.Run()
	var dump bytes.Buffer
	if err := e.WriteSummaryDump(&dump); err != nil {
		t.Fatal(err)
	}
	st := r.Stats
	st.DurationMilli, st.DepSpentMilli, st.OwnSpentMilli = 0, 0, 0
	st.SlowestFuncs, st.PackagesTop = nil, nil
	st.FuncTimeoutOvershootMilli, st.TimeoutOvershootMilli = 0, 0
	if st.LoadDependent {
		t.Fatalf("a clock limit was reached: %+v", st)
	}
	b, err := json.Marshal(struct {
		F []*Finding
		U []*Uncertainty
		S Stats
	}{r.Findings, r.Uncertainties, st})
	if err != nil {
		t.Fatal(err)
	}
	return dump.String() + "\n" + string(b)
}

// The order in which the workers start and finish does not reach the summaries, the findings or the counters of the work
// (adds, reanalyses, summary_elems, ...), for any number of workers and any shaking of the order.
func TestWorkerOrderDoesNotReachTheResult(t *testing.T) {
	// The hook of jitterRun is of the whole package, so it shakes the engines of the other parallel tests too, whose results
	// must not depend on the order either. No other parallel test may set it.
	t.Parallel()
	seeds := 6
	if testing.Short() {
		seeds = 2
	}
	for _, c := range []struct{ name, dir, pattern string }{
		{"inter", testutil.Testdata(), "./cases/inter/..."},
		{"gwriters", testutil.Testdata(), "./cases/paramshare/gwriters"},
		{"scc", filepath.Join(testutil.Testdata(), "..", "scc"), "./..."},
		{"go-curated", filepath.Join(testutil.Testdata(), "..", "go-curated"), "./..."},
	} {
		if c.name == "go-curated" && testing.Short() {
			continue // the larger input: -short (a pull request) skips it; a push to main runs it
		}
		t.Run(c.name, func(t *testing.T) {
			want := jitterRun(t, c.dir, c.pattern, 1, 0)
			for _, w := range []int{2, 4, 16} {
				for seed := int64(1); seed <= int64(seeds); seed++ {
					if got := jitterRun(t, c.dir, c.pattern, w, seed); got != want {
						t.Fatalf("workers=%d seed=%d differs from workers=1:\n%s", w, seed, firstLineDiff(want, got))
					}
				}
			}
		})
	}
}

func firstLineDiff(a, b string) string {
	la, lb := bytes.Split([]byte(a), []byte("\n")), bytes.Split([]byte(b), []byte("\n"))
	for i := 0; i < len(la) && i < len(lb); i++ {
		if !bytes.Equal(la[i], lb[i]) {
			return fmt.Sprintf("line %d:\n- %.600s\n+ %.600s", i, la[i], lb[i])
		}
	}
	return fmt.Sprintf("%d lines against %d", len(la), len(lb))
}

// A second analysis of a function (funcspec, resultseed) that a clock stopped leaves out its result for the first one's: the
// stats say it (func_timeouts, load_dependent), as they do for the first analysis. The work limit is not a clock and is not said.
func TestClockStopOfASecondAnalysisIsCounted(t *testing.T) {
	rules := testutil.Rules(t)
	l := loadIR(t, testutil.Testdata(), "./cases/inter/...")
	e := l.engine(l.sites(rules), rules, DefaultOptions())
	var fns []*sg.Func
	for _, f := range l.sg.Funcs {
		if len(f.Blocks) > 0 {
			fns = append(fns, f)
		}
	}
	if len(fns) < 3 {
		t.Fatal("too few functions")
	}
	e.noteClockSkip(fns[0], degBudget)
	e.noteClockSkip(fns[1], degFuncTimeout)
	e.noteClockSkip(fns[2], degRunTimeout)
	res := e.Run()
	st := res.Stats
	nDeg := 0
	for _, u := range res.Uncertainties {
		if u.Kind == KindDepthLimit && (strings.HasPrefix(u.Detail, "func_timeout:") || strings.HasPrefix(u.Detail, "run_timeout:")) {
			nDeg++
		}
	}
	if nDeg < st.FuncTimeouts+st.RunTimeouts {
		t.Errorf("%d clock-stop uncertainties, stats count %d", nDeg, st.FuncTimeouts+st.RunTimeouts)
	}
	if st.FuncTimeouts != 1 || st.RunTimeouts != 1 || !st.LoadDependent {
		t.Errorf("func_timeouts=%d run_timeouts=%d load_dependent=%v, want 1, 1, true", st.FuncTimeouts, st.RunTimeouts, st.LoadDependent)
	}
}
