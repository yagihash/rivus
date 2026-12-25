package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"

	"github.com/yagihash/rivus/internal/model"
	"github.com/yagihash/rivus/internal/report"
	"github.com/yagihash/rivus/internal/sites"
	"github.com/yagihash/rivus/internal/taint"
)

// The stages of a run that -stop-memory tells apart (stats.memory_stopped_stage).
const (
	stageExtract = "extract" // the code is read into the IR: the extractors run, their IR is read; Go is loaded and lowered
	stageLoad    = "load"    // the IR is made into the graph: preparation, function values, sites, graph
	stageTaint   = "taint"   // the analysis
	stageWrite   = "write"   // the findings are written into the graph file and the JSON
)

// stopStageEnv names a stage at whose start the limit of -stop-memory counts as reached: a stop at a chosen stage does not
// depend on the memory of the machine (tests; no flag). It does nothing without -stop-memory.
const stopStageEnv = "RIVUS_INTERNAL_STOP_MEMORY_AT"

func newMemoryStop(limit int64) *memoryStop {
	s := &memoryStop{Bytes: limit}
	s.ctx, s.cancel = context.WithCancel(context.Background())
	s.enter(stageExtract)
	return s
}

// enter says that the run is now at stage. nil-safe, as every method here.
func (s *memoryStop) enter(stage string) {
	if s == nil {
		return
	}
	s.stage.Store(stage)
	if os.Getenv(stopStageEnv) == stage {
		s.check(s.Bytes)
	}
}

func (s *memoryStop) fired() bool { return s != nil && s.Flag.Load() }

// context ends when the limit is reached: the programs that the run starts are killed by it.
func (s *memoryStop) context() context.Context {
	if s == nil || s.ctx == nil {
		return context.Background()
	}
	return s.ctx
}

// command is exec.Command for a program that is killed when the limit is reached.
func (s *memoryStop) command(name string, args ...string) *exec.Cmd {
	if s == nil {
		return exec.Command(name, args...)
	}
	cmd := exec.CommandContext(s.context(), name, args...)
	cmd.WaitDelay = time.Second // what the program started may still hold its output open
	return cmd
}

// reader is r that fails once the limit is reached, so that the reading of an IR ends there.
func (s *memoryStop) reader(r io.Reader) io.Reader {
	if s == nil {
		return r
	}
	return &stopReader{r: r, s: s}
}

type stopReader struct {
	r io.Reader
	s *memoryStop
}

func (r *stopReader) Read(p []byte) (int, error) {
	if err := r.s.context().Err(); err != nil {
		return 0, err
	}
	return r.r.Read(p)
}

// stopNow is the panic with which checkpoint ends a run that has not reached the analysis; endStopped recovers it.
type stopNow struct{ s *memoryStop }

// checkpoint ends the run here when the limit has been reached. Before the analysis there is nothing to finish, so the
// steps are not made to return one by one: the panic runs their deferred calls on the way out. Some steps look at
// context() themselves (the programs that are started, the load of Go code, the reading of an IR, the graph); a long step that
// does not is not waited for (aside), except in a batch, where the memory in use can pass the line by what the step takes.
func (s *memoryStop) checkpoint() {
	if s.fired() {
		panic(stopNow{s})
	}
}

// endStopped is the report of the run that checkpoint ended. Another panic goes on (runCommand makes an internal error
// of an ir.ReadError).
func (o *analyzeOpts) endStopped(r any) *report.Report {
	n, ok := r.(stopNow)
	if !ok {
		panic(r)
	}
	stands := len(o.earlier) > 0
	n.s.say(stands)
	// with an analysis before this one, the file has that one's result (reanalyze writes it again)
	if o.graphPath != "" && !stands {
		fmt.Fprintf(os.Stderr, "rivus: %s was not written\n", o.graphPath)
	}
	return o.stoppedReport(n.s)
}

// stoppedReport is the result of a run that -stop-memory stopped before the analysis: no findings, and a note that says so.
func (o *analyzeOpts) stoppedReport(s *memoryStop) *report.Report {
	stage := s.firedStage()
	st := taint.Stats{MemoryStopped: true, MemoryStoppedStage: stage, LoadDependent: true}
	res := &taint.Result{Stats: st, Uncertainties: []*taint.Uncertainty{{
		Kind:   taint.KindDepthLimit,
		Detail: fmt.Sprintf("the memory limit (-stop-memory) was reached at the %s stage, before the analysis: nothing was analysed, and there are no findings", stage),
	}}}
	rep := report.Build(nil, nil, &sites.Result{}, res, &model.Rules{})
	rep.Summary.MemoryLimitBytes = o.memLimit.Bytes
	rep.Summary.MemoryLimitSource = o.memLimit.Source
	rep.Summary.MemoryLimitNote = o.memLimit.Note
	rep.Target = o.target(o.irFile != "")
	return rep
}
