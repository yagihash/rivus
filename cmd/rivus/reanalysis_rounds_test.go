package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/report"
)

// heavyBody is the statements of a function that does enough work on in to pass a small work limit; its result is h39.
func heavyBody(in string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "\th0 := %s\n", in)
	for i := 1; i < 40; i++ {
		fmt.Fprintf(&b, "\th%d := h%d + h%d + h0\n", i, i-1, max(i-2, 0))
	}
	b.WriteString("\treturn h39\n")
	return b.String()
}

// A chain of dependency functions, each heavy only on what the one it calls returns. While the inner one is stopped, its partial
// summary returns nothing and the outer one is cheap; once the inner one is left out, the call of it carries the argument on and
// the outer one passes the limit. So each analysis stops one more, and the third still stops a new one: the result is incomplete.
func TestReanalysisStopsAtTheLastRound(t *testing.T) {
	t.Parallel()
	app := reanalysisProject(t)
	chain := "package heavy\n\nfunc Heavy(s string) string {\n\tx := Middle(s)\n" + heavyBody("x") + "}\n\n" +
		"func Middle(s string) string {\n\tx := Inner(s)\n" + heavyBody("x") + "}\n\n" +
		"func Inner(s string) string {\n" + heavyBody("s") + "}\n"
	write(t, filepath.Join(app, "..", "third", "heavy", "heavy.go"), chain)
	got := runReanalysis(t, app, []string{"RIVUS_INTERNAL_BUDGET=50"}, "-detail", "summary")
	if got.code != 4 || !got.rep.Summary.Incomplete || !reflect.DeepEqual(got.rep.Summary.IncompleteReasons, []string{report.ReasonBudget}) {
		t.Fatalf("exit %d, incomplete=%v %v\n%s", got.code, got.rep.Summary.Incomplete, got.rep.Summary.IncompleteReasons, got.stderr)
	}
	ra := got.rep.Summary.Reanalysis
	if ra == nil || ra.Rounds != report.MaxReanalysisRounds || len(ra.Removed) != 2 {
		t.Fatalf("summary.reanalysis = %+v\n%s", ra, got.stderr)
	}
	for i, want := range []string{"example.com/third/heavy.Inner", "example.com/third/heavy.Middle"} {
		if r := ra.Removed[i]; r.Functions != 1 || r.Top[0].Func != want {
			t.Errorf("round %d left out %+v, want %s", i+1, r.Top, want)
		}
	}
	fc := got.rep.Summary.FunctionsCut
	if fc == nil || fc.Dependencies != 3 {
		t.Fatalf("summary.functions_cut = %+v", fc)
	}
	for _, c := range fc.Top {
		// the one that the last analysis stopped was not left out
		if last := c.Func == "example.com/third/heavy.Heavy"; last != (c.TreatedAs == "") {
			t.Errorf("treated_as of %s: %q", c.Func, c.TreatedAs)
		}
	}
}

// What the analysis that writes the graph file left out on the clock stays said in the file: a query of it is incomplete
// (func_timeout) although the last analysis stopped nothing. A query of a saved file ends with 0: nothing was analysed.
func TestQueryDBSaysAFunctionWasLeftOutOnTheClock(t *testing.T) {
	t.Parallel()
	app := reanalysisProject(t)
	db := filepath.Join(t.TempDir(), "g.db")
	env := []string{"RIVUS_INTERNAL_DEP_FUNC_TIMEOUT=1ns"}
	index := runExit(t, app, env, "index", "-flow", "-db", db, "-dep-dir", "../third", "./...")
	if index.code != 4 || !strings.Contains(index.stderr, "analysing again") {
		t.Fatalf("index: exit %d\n%s", index.code, index.stderr)
	}
	// -stale: a file written with -dep-dir is held to be out of date by "query -db", which does not take the flag
	query := runExit(t, app, nil, "query", "-db", db, "-stale", "-sink", "os/exec.Command")
	if query.code != 0 {
		t.Fatalf("query: exit %d\n%s\n%s", query.code, query.stdout, query.stderr)
	}
	v := (&workspace{t: t}).top([]byte(query.stdout))
	wantState(t, v, true, []string{report.ReasonFuncTimeout})
}

// -timeout is of the whole run: when the first analysis has used it up, no other one is made.
func TestNoReanalysisWhenTheRunsTimeIsUsedUp(t *testing.T) {
	app := reanalysisProject(t)
	t.Setenv("RIVUS_INTERNAL_BUDGET", "50")
	const timeout = 10 * time.Second
	fs := flag.NewFlagSet("reanalysis", flag.ContinueOnError)
	o := withRun(analyzeOpts{})
	o.register(fs)
	if err := fs.Parse([]string{"-C", app, "-dep-dir", filepath.Join(app, "..", "third"), "-timeout", timeout.String()}); err != nil {
		t.Fatal(err)
	}
	analyses := 0
	o.onRules = func(*model.Rules) {
		analyses++
		time.Sleep(timeout)
	}
	rep, err := o.analyze([]string{"./..."})
	if err != nil {
		t.Fatal(err)
	}
	if analyses != 1 || rep.Summary.Reanalysis != nil || !slices.Contains(rep.Summary.IncompleteReasons, report.ReasonBudget) {
		t.Errorf("%d analyses, reanalysis %+v, %v", analyses, rep.Summary.Reanalysis, rep.Summary.IncompleteReasons)
	}
}

// Another analysis gets what the earlier ones left of -timeout.
func TestTimeLeft(t *testing.T) {
	for _, c := range []struct {
		timeout, used, left time.Duration
		more                bool
	}{
		{0, time.Hour, 0, true},
		{10 * time.Second, 4 * time.Second, 6 * time.Second, true},
		{10 * time.Second, 10 * time.Second, 0, false},
		{10 * time.Second, 11 * time.Second, -time.Second, false},
	} {
		if left, more := timeLeft(c.timeout, c.used); left != c.left || more != c.more {
			t.Errorf("timeLeft(%v, %v) = %v, %v; want %v, %v", c.timeout, c.used, left, more, c.left, c.more)
		}
	}
}

func TestInternalLimitsSayAValueThatCannotBeRead(t *testing.T) {
	env := map[string]string{"RIVUS_INTERNAL_BUDGET": "many"}
	var w bytes.Buffer
	if l := readInternalLimits(func(k string) string { return env[k] }, &w); l.budget != 0 || strings.Count(w.String(), "\n") != 1 || !strings.Contains(w.String(), `RIVUS_INTERNAL_BUDGET: "many"`) {
		t.Errorf("%+v, %q", l, w.String())
	}
	w.Reset()
	env["RIVUS_INTERNAL_BUDGET"] = "50"
	if l := readInternalLimits(func(k string) string { return env[k] }, &w); l.budget != 50 || w.Len() != 0 {
		t.Errorf("%+v, %q", l, w.String())
	}
}

// runExit runs rivus and returns its exit code and what it wrote, whatever the code.
func runExit(t *testing.T, dir string, env []string, args ...string) (r struct {
	code           int
	stdout, stderr string
}) {
	t.Helper()
	cmd := exec.Command(binary, args...)
	cmd.Stdin = noInput()
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			t.Fatal(err)
		}
		r.code = ee.ExitCode()
	}
	r.stdout, r.stderr = out.String(), errb.String()
	return r
}
