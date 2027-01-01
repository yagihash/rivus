package probe

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/taint"
)

// In a child, cutEnv names a function: the comparison that reads the bodies is stopped where its batch holds it, as a
// limit of memory stops it. dieEnv ends the process of that comparison instead.
// failEnv ends the process of the comparison trusting rows with an error.
const (
	cutEnv  = "PROBE_TEST_CUT"
	dieEnv  = "PROBE_TEST_DIE"
	failEnv = "PROBE_TEST_FAIL"
)

func testChild(ctx context.Context, arg string) error {
	var j job
	if err := json.Unmarshal([]byte(arg), &j); err != nil {
		return err
	}
	if !j.TrustRows && os.Getenv(dieEnv) == j.Config.Unrowed {
		os.Exit(memoryExit)
	}
	if j.TrustRows && os.Getenv(failEnv) != "" {
		return errors.New("the second comparison broke")
	}
	if cut := os.Getenv(cutEnv); cut != "" && !j.TrustRows {
		j.Config.tune = func(o *taint.Options, part *sg.Program) {
			if part.ByID[cut] != nil {
				over := &atomic.Bool{}
				over.Store(true)
				o.MemoryStop = over
			}
		}
	}
	return j.run(ctx)
}

const trustPkg = "example.com/trust"

func probeTrust(t *testing.T) (map[string]FuncReport, PackageReport) {
	t.Helper()
	reports := probeEach(t, Config{
		Dir:       "testdata/trust",
		RuleFiles: []string{"testdata/trust.rows.yaml"},
		shipped:   []string{"testdata/trust.shipped.yaml"},
	}, Limits{})
	if len(reports) != 1 || reports[0].Outcome != Done {
		t.Fatalf("%+v", reports)
	}
	got := map[string]FuncReport{}
	for _, f := range reports[0].Report.Funcs {
		got[f.Symbol] = f
	}
	return got, reports[0]
}

func TestAFunctionThatIsNotCutReadsTheBodiesOfItsCallees(t *testing.T) {
	got, _ := probeTrust(t)
	f := got[trustPkg+".Set"]
	want := []string{"arg0>: match", "arg1>arg0: not in the row", "arg1>result0: not in the row", "arg2>arg0: match"}
	if have := lines(f); !slices.Equal(have, want) || f.Trusted != nil {
		t.Errorf("got %q %+v, want %q", have, f.Trusted, want)
	}
}

// The same function, cut: the flow that the row of its callee leaves out is not seen, and the comparison says which
// row it trusted and what that row leaves out.
func TestACutFunctionIsComparedTrustingTheRowsOfItsCallees(t *testing.T) {
	for _, env := range []string{cutEnv, dieEnv} {
		t.Run(env, func(t *testing.T) {
			if env == cutEnv {
				t.Setenv(env, trustPkg+".Set")
			} else {
				t.Setenv(env, trustPkg)
			}
			got, r := probeTrust(t)
			if died := r.CutFirst == OutOfMemory; died != (env == dieEnv) {
				t.Errorf("cut first: %q", r.CutFirst)
			}
			f := got[trustPkg+".Set"]
			want := []string{"arg0>: match", "arg1>result0: not in the row", "arg2>arg0: match"}
			if have := lines(f); !slices.Equal(have, want) || f.Trusted == nil {
				t.Fatalf("got %q %+v, want %q", have, f, want)
			}
			wantRows := []TrustedRow{{Symbol: "(example.com/trust/keys.Header).Set", Result: NotInRow, Flows: []string{"arg0 -> recv"}}}
			if !equalRows(f.Trusted.Rows, wantRows) {
				t.Errorf("trusted %+v, want %+v", f.Trusted.Rows, wantRows)
			}
			tally := TallyOf([]PackageReport{r})
			if tally.Trusted == 0 || tally.TrustedFlows[Match] == 0 || tally.TrustedFlows[NotInRow] != 0 || tally.Flows[NotInRow] == 0 {
				t.Errorf("%+v", tally)
			}
			if tally.Cut[OutOfMemory] != 0 {
				t.Errorf("compared functions are counted as cut: %+v", tally.Cut)
			}
		})
	}
}

func equalRows(a, b []TrustedRow) bool {
	return slices.EqualFunc(a, b, func(x, y TrustedRow) bool {
		return x.Symbol == y.Symbol && x.Result == y.Result && slices.Equal(x.Flows, y.Flows) && x.Trusting == y.Trusting
	})
}

// A second process that does not end leaves what was cut as it was, and the report says why.
func TestAFailureOfTheSecondComparisonIsReported(t *testing.T) {
	t.Setenv(cutEnv, trustPkg+".Set")
	t.Setenv(failEnv, "1")
	got, r := probeTrust(t)
	if f := got[trustPkg+".Set"]; !f.Cut || f.Trusted != nil {
		t.Errorf("Set: %+v", f)
	}
	if f := r.TrustFailed; f == nil || f.Outcome != Failed || !strings.Contains(f.Err, "the second comparison broke") {
		t.Errorf("%+v", f)
	}
}

// A body that a call can reach without its row stays, and a function value that a row stands for is trusted like a
// call by name.
func TestWhichBodiesAreLeftOutWhenTrustingRows(t *testing.T) {
	t.Setenv(dieEnv, trustPkg)
	got, _ := probeTrust(t)
	for name, want := range map[string]struct {
		flow string
		rows []string
	}{
		// an implementation of a method of an interface that no row names
		"Give": {flow: "arg0>result0: not in the row"},
		// an implementation that has no row of its own, of a method that has one
		"Keep": {flow: "arg0>result0: match"},
		// a method that fmt calls on what it is given
		"Show": {flow: "arg0>sink:path_traversal: not in the row"},
		// functions called as a value
		"Pick": {flow: "arg0>: match", rows: []string{"example.com/trust/keys.First", "example.com/trust/keys.Second"}},
		// a method value and a method expression are called through wrappers, which keep the receiver for the row
		"Bound":    {flow: "arg0>result0: match", rows: []string{"(example.com/trust/keys.Box).Get"}},
		"Thunk":    {flow: "arg0>result0: match", rows: []string{"(example.com/trust/keys.Box).Get"}},
		"BoundPut": {flow: "arg1>arg0: match", rows: []string{"(*example.com/trust/keys.Box).Put"}},
	} {
		f := got[trustPkg+"."+name]
		if f.Trusted == nil {
			t.Errorf("%s: not compared trusting rows: %+v", name, f)
			continue
		}
		var rows []string
		for _, r := range f.Trusted.Rows {
			rows = append(rows, r.Symbol)
		}
		if have := lines(f); !slices.Contains(have, want.flow) || !slices.Equal(rows, want.rows) {
			t.Errorf("%s: %q trusting %q, want %q trusting %q", name, have, rows, want.flow, want.rows)
		}
	}
}

func TestResultOfATrustedRow(t *testing.T) {
	of := func(entries ...Entry) *FuncReport { return &FuncReport{Entries: entries} }
	match := Entry{From: "arg0", To: "result0", Verdict: Match}
	more := Entry{From: "arg1", To: "result0", Verdict: NotInBody}
	unsure := Entry{From: "arg2", Verdict: CannotConfirm}
	missing := Entry{From: "arg3", To: "recv", Verdict: NotInRow}
	number := Entry{From: "arg4", Verdict: NumberArg}
	for _, c := range []struct {
		f     *FuncReport
		want  Verdict
		flows []string
	}{
		{of(match, more, unsure, missing), NotInRow, []string{"arg3 -> recv"}},
		{of(match, more, unsure), NotInBody, []string{"arg1 -> result0"}},
		{of(match, unsure), CannotConfirm, nil},
		{of(match, number), Match, nil},
		// nothing of it was compared
		{of(number), CannotConfirm, nil},
		// a function with no flow at all agrees
		{of(), Match, nil},
		{nil, CannotConfirm, nil},
		{&FuncReport{Cut: true, Why: "cut", Entries: []Entry{unsure}}, CannotConfirm, nil},
	} {
		got := resultOf("s", c.f)
		if want := (TrustedRow{Symbol: "s", Result: c.want, Flows: c.flows}); !equalRows([]TrustedRow{got}, []TrustedRow{want}) {
			t.Errorf("%+v: %+v, want %+v", c.f, got, want)
		}
	}
	if got := resultOf("s", &FuncReport{Trusted: &Trust{}}); !got.Trusting {
		t.Errorf("a row that was compared trusting rows: %+v", got)
	}
}
