package main

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/testutil"
)

// A function that its own time limit stopped is named in the note on the standard error and in summary.functions_cut, with
// its package; a function of the project gets no -body-replaced advice.
func TestFunctionsCutIsToldInTheNoteAndTheSummary(t *testing.T) {
	t.Parallel()
	cmd := exec.Command(binary, "analyze", "-rules", "rules.yaml", "-detail", "summary", "-func-timeout", "1ns", "./...")
	cmd.Stdin = noInput()
	cmd.Dir = filepath.Join(testutil.Testdata(), "..", "scc")
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	_ = cmd.Run() // exit code 4: the run is incomplete
	var r struct {
		Summary report.Summary `json:"summary"`
	}
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatalf("%v\n%s", err, errb.String())
	}
	fc := r.Summary.FunctionsCut
	if fc == nil || fc.Functions == 0 || fc.Project == 0 || len(fc.Top) == 0 {
		t.Fatalf("summary.functions_cut = %+v", fc)
	}
	c := fc.Top[0]
	if c.Func == "" || c.Package == "" || c.Limit != "func_timeout" || c.AvoidWith != "" {
		t.Errorf("first cut function: %+v", c)
	}
	if !strings.Contains(errb.String(), "summary.functions_cut") || !strings.Contains(errb.String(), c.Func) || strings.Contains(errb.String(), "-body-replaced") {
		t.Errorf("the note names the function and gives no advice for the project's code:\n%s", errb.String())
	}
}

func TestFunctionsCutNoteGivesBodyReplacedForADependencyOnce(t *testing.T) {
	note := functionsCutNote(&report.FunctionsCut{Functions: 2, Dependencies: 2, Top: []report.CutFunction{
		{Func: "d/v.(*V).a", Package: "d/v", Dependency: true, Limit: "budget", AvoidWith: "-body-replaced d/v"},
		{Func: "d/v.(*V).b", Package: "d/v", Dependency: true, Limit: "budget", AvoidWith: "-body-replaced d/v"},
	}})
	if strings.Count(note, "-body-replaced d/v") != 1 || !strings.Contains(note, "d/v.(*V).a (package d/v, budget)") {
		t.Errorf("note:\n%s", note)
	}
}
