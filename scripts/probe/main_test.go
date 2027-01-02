package main

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/probe"
)

func TestRunRefusesFlagsThatDoNothing(t *testing.T) {
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"-func", "a.F", "-json", "x.json"}, "-json go with"},
		{[]string{"-func", "a.F", "-package-timeout", "1m", "-max-memory", "1"}, "-max-memory, -package-timeout go with"},
		{[]string{"-func", "a.F", "-stop-after", "1m"}, "-stop-after go with"},
		{[]string{"-bundled", "std", "-resume"}, "give -json"},
		{[]string{"-rows"}, "give -rules"},
		{[]string{"-rows", "-bundled", "std"}, "give -rules"},
	} {
		if err := run(context.Background(), c.args, io.Discard); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q: %v, want %q", c.args, err, c.want)
		}
	}
}

// A comparison that trusts rows is printed apart: the function says which rows, with what each leaves out.
func TestPrintSaysWhatWasTrusted(t *testing.T) {
	reports := []probe.PackageReport{{Package: "p", Outcome: probe.Done, CutFirst: probe.OutOfMemory, Report: &probe.Report{Funcs: []probe.FuncReport{{
		Symbol: "p.F",
		Trusted: &probe.Trust{Rows: []probe.TrustedRow{
			{Symbol: "q.G", Result: probe.NotInRow, Flows: []string{"arg0 -> recv"}},
			{Symbol: "q.H", Result: probe.Match, Trusting: true},
		}},
		Entries: []probe.Entry{{From: "arg0", To: "result0", Verdict: probe.NotInRow}, {From: "arg1", Verdict: probe.Match}},
	}}}}}
	var b strings.Builder
	printPackage(&b, reports[0], true)
	if err := printTally(&b, reports); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"p: cut by the memory limit reading the bodies, compared trusting the rows of callees\n",
		"p.F: compared trusting the rows of callees: q.G (not in the row: arg0 -> recv); q.H (match; itself trusting callee rows)\n",
		"p.F: arg0 -> result0: not in the row (trusting callee rows)\n",
		"  not in the row: 1\n",
		"compared trusting the rows of callees: 1 functions (their \"not in the row\" is counted above)\n  match: 1\n",
	} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("no %q in:\n%s", want, b.String())
		}
	}
}

// A package that cannot be loaded is printed as that, with what the go command said of it, without its control characters.
func TestPrintSaysWhatCannotBeLoaded(t *testing.T) {
	var b strings.Builder
	printPackage(&b, probe.PackageReport{Package: "p", Symbols: []string{"p.F"}, Outcome: probe.NotLoaded, Err: "no module\x1b[31m"}, false)
	if want := "p: not loaded, 1 functions: no module[31m\n"; b.String() != want {
		t.Errorf("%q, want %q", b.String(), want)
	}
	if err := printTally(&b, []probe.PackageReport{{Outcome: probe.NotLoaded, Symbols: []string{"p.F"}}, {Outcome: probe.NotStarted, Symbols: []string{"q.F", "q.G"}}}); err != nil {
		t.Fatal(err)
	}
	if want := "not loaded: 1; not started: 2;"; !strings.Contains(b.String(), want) {
		t.Errorf("no %q in:\n%s", want, b.String())
	}
}

// A comparison trusting rows that did not end is said, and what a process wrote has no control characters left.
func TestPrintSaysThatTheSecondComparisonDidNotEnd(t *testing.T) {
	for want, f := range map[string]probe.Unfinished{
		"p: the comparison trusting rows failed: boom[31m\n":          {Outcome: probe.Failed, Err: "boom\x1b[31m"},
		"p: the comparison trusting rows was cut by the time limit\n": {Outcome: probe.OutOfTime},
	} {
		var b strings.Builder
		printPackage(&b, probe.PackageReport{Package: "p", Outcome: probe.OutOfMemory, TrustFailed: &f}, false)
		if !strings.Contains(b.String(), want) {
			t.Errorf("no %q in:\n%s", want, b.String())
		}
	}
}
