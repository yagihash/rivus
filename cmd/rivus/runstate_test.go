package main

import (
	"flag"
	"path/filepath"
	"reflect"
	"testing"
)

// reanalysisOptions are the options of a run over reanalysisProject, which also uses gin (so that a pack comes in from what
// is read), with a memory limit that is not reached.
func reanalysisOptions(t *testing.T) *analyzeOpts {
	t.Helper()
	app := reanalysisProject(t)
	gin := filepath.Join(app, "..", "gin")
	write(t, filepath.Join(gin, "go.mod"), "module github.com/gin-gonic/gin\n\ngo 1.21\n")
	write(t, filepath.Join(gin, "gin.go"), "package gin\n\ntype Context struct{}\n\nfunc (c *Context) Query(key string) string { return \"\" }\n\nfunc (c *Context) File(path string) {}\n")
	write(t, filepath.Join(app, "go.mod"), "module example.com/app\n\ngo 1.21\n\nrequire (\n\texample.com/third v0.0.0\n\tgithub.com/gin-gonic/gin v1.12.0\n)\n\nreplace (\n\texample.com/third => ../third\n\tgithub.com/gin-gonic/gin => ../gin\n)\n")
	write(t, filepath.Join(app, "web.go"), "package main\n\nimport \"github.com/gin-gonic/gin\"\n\nfunc File(c *gin.Context) { c.File(c.Query(\"f\")) }\n")
	fs := flag.NewFlagSet("reanalysis", flag.ContinueOnError)
	o := withRun(analyzeOpts{})
	o.register(fs)
	if err := fs.Parse([]string{"-C", app, "-dep-dir", filepath.Join(app, "..", "third"), "-stop-memory", "64GiB"}); err != nil {
		t.Fatal(err)
	}
	return o
}

// An analysis writes to the run state only. A setting that it wrote would be lost when the analysis is run again, since a
// later analysis starts from the settings as they were and only the run state is handed back.
func TestAnalysisLeavesTheSettings(t *testing.T) {
	o := reanalysisOptions(t)
	before := *o // shares the run state, so that only the settings can differ
	if _, err := o.analyzeOnce([]string{"./..."}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, *o) {
		t.Errorf("the analysis changed a setting:\nbefore %+v\nafter  %+v", before, *o)
	}
	if len(o.memPhases) == 0 || o.packSummary == nil {
		t.Errorf("the analysis wrote no run state: phases %v, packs %v", o.memPhases, o.packSummary)
	}
}

// After an analysis that was run again, the options hold what the last one wrote and the limits it ran under, and the
// settings are as before.
func TestReanalysisHandsBackTheRunState(t *testing.T) {
	o := reanalysisOptions(t)
	t.Setenv("RIVUS_INTERNAL_BUDGET", "50")
	before := *o
	run, read := *o.runState, *o.commonRun
	rep, err := o.analyze([]string{"./..."})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Summary.Reanalysis == nil {
		t.Fatal("the analysis was not run again")
	}
	if !reflect.DeepEqual(run, *before.runState) || !reflect.DeepEqual(read, *before.commonRun) {
		t.Error("an analysis wrote to the run state that the next one starts from")
	}
	// runState: the phases of the last analysis; commonRun: what it decided about the packs and its -stop-memory
	if len(o.memPhases) == 0 || !reflect.DeepEqual(o.memPhases, rep.Summary.MemoryPhases) {
		t.Errorf("the run state of the last analysis is not there: phases %v, report %v", o.memPhases, rep.Summary.MemoryPhases)
	}
	if o.packSummary == nil || o.packSummary != rep.Summary.Packs || o.memStop == nil {
		t.Errorf("the reading's state of the last analysis is not there: packs %v, report %v, memory stop %v", o.packSummary, rep.Summary.Packs, o.memStop)
	}
	if o.limits.budget != 50 {
		t.Errorf("limits %+v", o.limits)
	}
	after := *o
	after.runState, after.commonRun, after.limits = before.runState, before.commonRun, before.limits
	if !reflect.DeepEqual(before, after) {
		t.Error("the settings are not as they were")
	}
}
