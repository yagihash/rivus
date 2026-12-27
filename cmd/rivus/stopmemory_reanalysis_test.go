package main

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yagihash/rivus/internal/graphdb"
	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/sg"
	"github.com/yagihash/rivus/internal/sites"
)

// A later analysis that is stopped before it analyses leaves the result of the one before: stderr says so, and the report
// and the database file both say that the run was stopped by memory, and at which stage.
func TestStopMemoryBeforeALaterAnalysis(t *testing.T) {
	app := reanalysisProject(t)
	t.Setenv("RIVUS_INTERNAL_BUDGET", "50")
	for _, stage := range []string{stageExtract, stageLoad} {
		t.Setenv(stopStageEnv, "")
		db := filepath.Join(t.TempDir(), "g.db")
		fs := flag.NewFlagSet("reanalysis", flag.ContinueOnError)
		o := withRun(analyzeOpts{})
		o.register(fs)
		if err := fs.Parse([]string{"-C", app, "-dep-dir", filepath.Join(app, "..", "third"), "-stop-memory", "64GiB"}); err != nil {
			t.Fatal(err)
		}
		index := o.graphIndexer(db, []string{"./..."}, time.Now(), func(*graphdb.Counts) {})
		o.afterRead = func(l *loaded, rules *model.Rules, st *sites.Result, g *sg.Program, bodies map[string]string) error {
			// the first analysis is past the stage: the next one is stopped at it
			os.Setenv(stopStageEnv, stage)
			return index(l, rules, st, g, bodies)
		}
		log, err := os.Create(filepath.Join(t.TempDir(), "stderr"))
		if err != nil {
			t.Fatal(err)
		}
		old := os.Stderr
		os.Stderr = log
		rep, err := o.analyze([]string{"./..."})
		os.Stderr = old
		log.Close()
		if err != nil {
			t.Fatal(err)
		}
		// the writings after this end at their times counted from the line of the analysis that was stopped
		if !o.memStop.fired() || o.memStop.reachedAt().IsZero() {
			t.Errorf("%s: the run does not keep when -stop-memory stopped it", stage)
		}
		said, err := os.ReadFile(log.Name())
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(said), "at the "+stage+" stage; this analysis did not run, and the result of the one before it stands") ||
			strings.Contains(string(said), "no findings") || strings.Contains(string(said), "was not written") {
			t.Errorf("%s: stderr:\n%s", stage, said)
		}
		d, err := graphdb.Open(db)
		if err != nil {
			t.Fatal(err)
		}
		got, err := d.ReadFindings()
		d.Close()
		if err != nil {
			t.Fatal(err)
		}
		if len(rep.Findings) == 0 || len(got.Findings) != len(rep.Findings) {
			t.Errorf("%s: %d findings in the report, %d in the file", stage, len(rep.Findings), len(got.Findings))
		}
		for name, run := range map[string]struct {
			reasons []string
			stopped bool
			stage   string
		}{
			"report":   {rep.Summary.IncompleteReasons, rep.Stats.MemoryStopped, rep.Stats.MemoryStoppedStage},
			"database": {got.Run.IncompleteReasons, got.Run.Stats.MemoryStopped, got.Run.Stats.MemoryStoppedStage},
		} {
			if len(run.reasons) == 0 || run.reasons[0] != report.ReasonMemory || !run.stopped || run.stage != stage {
				t.Errorf("%s: %s: reasons %v, stopped %v at %q", stage, name, run.reasons, run.stopped, run.stage)
			}
		}
	}
}
