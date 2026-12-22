package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/taint"
)

// A project whose handler sends the request's value through example.com/third/heavy.Heavy (a function of a dependency that does enough
// work to pass a small work limit) into a command, and through example.com/third.Light into another.
func reanalysisProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	app, third := filepath.Join(root, "app"), filepath.Join(root, "third")
	write(t, filepath.Join(third, "go.mod"), "module example.com/third\n\ngo 1.21\n")
	var b strings.Builder
	b.WriteString("package heavy\n\nfunc Heavy(s string) string {\n\ta0 := s\n")
	for i := 1; i < 40; i++ {
		fmt.Fprintf(&b, "\ta%d := a%d + a%d + s\n", i, i-1, max(i-2, 0))
	}
	b.WriteString("\treturn a39\n}\n")
	write(t, filepath.Join(third, "third.go"), "package third\n\nfunc Light(s string) string { return s }\n")
	write(t, filepath.Join(third, "heavy", "heavy.go"), b.String())
	write(t, filepath.Join(app, "go.mod"), "module example.com/app\n\ngo 1.21\n\nrequire example.com/third v0.0.0\n\nreplace example.com/third => ../third\n")
	write(t, filepath.Join(app, "main.go"), `package main

import (
	"net/http"
	"os/exec"

	"example.com/third"
	"example.com/third/heavy"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		exec.Command(heavy.Heavy(q)).Run()
		exec.Command(third.Light(q)).Run()
	})
}
`)
	return app
}

type reanalysisRun struct {
	code   int
	stderr string
	rep    struct {
		Findings []json.RawMessage `json:"findings"`
		Summary  report.Summary    `json:"summary"`
		Stats    taint.Stats       `json:"stats"`
	}
	findings string
}

func runReanalysis(t *testing.T, dir string, env []string, args ...string) *reanalysisRun {
	t.Helper()
	cmd := exec.Command(binary, append([]string{"analyze", "-dep-dir", "../third"}, append(args, "./...")...)...)
	cmd.Stdin = noInput()
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	r := &reanalysisRun{stderr: errb.String()}
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			t.Fatal(err)
		}
		r.code = ee.ExitCode()
	}
	r.stderr = errb.String()
	if err := json.Unmarshal(out.Bytes(), &r.rep); err != nil {
		t.Fatalf("exit %d: %v\n%s", r.code, err, errb.String())
	}
	// what the text of a note says of why the body is not read is the way the function was left out (a package that a rule file
	// declares, or one function that a limit stopped); the rest of the finding is what is compared
	var fs []map[string]any
	for _, f := range r.rep.Findings {
		var m map[string]any
		if err := json.Unmarshal(f, &m); err != nil {
			t.Fatal(err)
		}
		fs = append(fs, m)
	}
	enc, _ := json.Marshal(dropDetails(fs))
	r.findings = string(enc)
	return r
}

// A function of a dependency that the work limit stopped is left out and everything is analysed again: the run is complete (exit
// 0), the function is in summary.functions_cut as an unread dependency, the rounds are in summary.reanalysis, and the result is
// the one of leaving the function out from the start (-body-replaced of its package).
func TestReanalysisAfterADependencyFunctionIsStoppedByTheWorkLimit(t *testing.T) {
	t.Parallel()
	app := reanalysisProject(t)
	budget := []string{"RIVUS_INTERNAL_BUDGET=50"}
	got := runReanalysis(t, app, budget, "-detail", "snippet")
	if got.code != 0 || got.rep.Summary.Incomplete || len(got.rep.Summary.IncompleteReasons) != 0 {
		t.Fatalf("exit %d, incomplete=%v %v\n%s", got.code, got.rep.Summary.Incomplete, got.rep.Summary.IncompleteReasons, got.stderr)
	}
	ra := got.rep.Summary.Reanalysis
	if ra == nil || ra.Rounds != 2 || len(ra.Removed) != 1 || ra.Removed[0].Functions != 1 || !reflect.DeepEqual(ra.BodyReplaced, []string{"example.com/third/heavy"}) {
		t.Fatalf("summary.reanalysis = %+v", ra)
	}
	fc := got.rep.Summary.FunctionsCut
	if fc == nil || fc.Dependencies != 1 || fc.Project != 0 || len(fc.Top) != 1 {
		t.Fatalf("summary.functions_cut = %+v", fc)
	}
	c := fc.Top[0]
	if c.Func != "example.com/third/heavy.Heavy" || c.Limit != "budget" || c.TreatedAs != report.TreatedUnreadDependency || c.HasModel == nil || *c.HasModel || c.AvoidWith != "-body-replaced example.com/third/heavy" {
		t.Errorf("cut function: %+v", c)
	}
	if !strings.Contains(got.stderr, "analysing again") || !strings.Contains(got.stderr, "analysed 2 times") {
		t.Errorf("the standard error does not say the code was analysed again:\n%s", got.stderr)
	}
	if len(got.rep.Findings) == 0 {
		t.Fatalf("no finding at all:\n%s", got.stderr)
	}

	// the same as leaving the function out from the start (its package alone: the function is the only one of its package that matters)
	want := runReanalysis(t, app, nil, "-detail", "snippet", "-body-replaced", "example.com/third/heavy")
	if want.code != 0 || want.rep.Summary.Reanalysis != nil {
		t.Fatalf("single pass: exit %d, reanalysis %+v", want.code, want.rep.Summary.Reanalysis)
	}
	if got.findings != want.findings {
		t.Errorf("the findings differ:\nre-run: %s\nsingle: %s", got.findings, want.findings)
	}
	if got.rep.Stats.SummaryElems != want.rep.Stats.SummaryElems {
		t.Errorf("summary_elems: re-run %d, single pass %d", got.rep.Stats.SummaryElems, want.rep.Stats.SummaryElems)
	}
}

// Without a limit that stops anything, nothing is analysed again.
func TestNoReanalysisWhenNothingIsStopped(t *testing.T) {
	t.Parallel()
	got := runReanalysis(t, reanalysisProject(t), nil, "-detail", "summary")
	if got.code != 0 || got.rep.Summary.Reanalysis != nil || got.rep.Summary.FunctionsCut != nil {
		t.Errorf("exit %d, reanalysis %+v, functions_cut %+v", got.code, got.rep.Summary.Reanalysis, got.rep.Summary.FunctionsCut)
	}
}

// A function of the project that a limit stopped is no reason to analyse again: the run is incomplete (exit 4) as it was.
func TestNoReanalysisWhenAProjectFunctionIsStopped(t *testing.T) {
	t.Parallel()
	code, s := analyzeExit(t, "-func-timeout", "1ns")
	if code != 4 || s.Reanalysis != nil {
		t.Errorf("exit %d, reanalysis %+v", code, s.Reanalysis)
	}
}

// A function that the clock stopped is left out too, but the result is incomplete (func_timeout): which functions the clock stops
// depends on the machine.
func TestAddReanalysisReasonsKeepsTheFunctionTimeout(t *testing.T) {
	var r report.Report
	r.AddReanalysisReasons([][]report.CutFunction{{{Func: "d.f", Dependency: true, Limit: "budget"}}})
	if r.Summary.Incomplete || len(r.Summary.IncompleteReasons) != 0 {
		t.Errorf("a function stopped by the work limit: %+v", r.Summary)
	}
	r.AddReanalysisReasons([][]report.CutFunction{{{Func: "d.f", Dependency: true, Limit: "func_timeout"}}})
	r.AddReanalysisReasons([][]report.CutFunction{{{Func: "d.g", Dependency: true, Limit: "func_timeout"}}})
	if !r.Summary.Incomplete || !reflect.DeepEqual(r.Summary.IncompleteReasons, []string{report.ReasonFuncTimeout}) {
		t.Errorf("a function stopped by the clock: %+v", r.Summary)
	}
}

func TestReanalysisCutsOnlyForDependencies(t *testing.T) {
	dep := report.CutFunction{Func: "d.f", Dependency: true, Limit: "budget"}
	proj := report.CutFunction{Func: "p.f", Limit: "budget"}
	rep := &report.Report{}
	rep.Summary.IncompleteReasons = []string{report.ReasonBudget}
	if got := reanalysisCuts(rep, []report.CutFunction{dep}, map[string]bool{}); len(got) != 1 {
		t.Errorf("a dependency's function: %v", got)
	}
	if got := reanalysisCuts(rep, []report.CutFunction{dep, proj}, map[string]bool{}); got != nil {
		t.Errorf("a project function among them: %v", got)
	}
	if got := reanalysisCuts(rep, []report.CutFunction{dep}, map[string]bool{"d.f": true}); got != nil {
		t.Errorf("nothing new: %v", got)
	}
	for _, other := range []string{report.ReasonTimeout, "unread_package:example.com/x:type_error", "not_converged"} {
		rep.Summary.IncompleteReasons = []string{report.ReasonBudget, other}
		if got := reanalysisCuts(rep, []report.CutFunction{dep}, map[string]bool{}); got != nil {
			t.Errorf("incomplete for %s too: %v", other, got)
		}
	}
}

// dropDetails removes the "detail" of every note, at any depth.
func dropDetails(v any) any {
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			if k == "detail" {
				delete(x, k)
				continue
			}
			x[k] = dropDetails(e)
		}
	case []map[string]any:
		for i := range x {
			dropDetails(x[i])
		}
	case []any:
		for i := range x {
			x[i] = dropDetails(x[i])
		}
	}
	return v
}
