package main

import (
	"context"
	"fmt"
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
)

// stopStageEnv names a stage at whose start the limit of -stop-memory counts as reached: a stop at a chosen stage does not
// depend on the memory of the machine (tests; no flag). It does nothing without -stop-memory.
const stopStageEnv = "RIVUS_INTERNAL_STOP_MEMORY_AT"

// stopWait is how long a stopped run waits for the programs it started to end and their work files to be removed.
const stopWait = 5 * time.Second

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

// child counts a program that the run started, until the returned function is called.
func (s *memoryStop) child() (done func()) {
	if s == nil {
		return func() {}
	}
	s.children.Add(1)
	return func() { s.children.Add(-1) }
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

// beforeAnalysis runs f, a part of the run before the analysis. Loading Go code, say, cannot be interrupted, so with
// -stop-memory f runs on a goroutine of its own that is given up when the limit is reached (stopped is true): the caller
// must not read what f writes, and the run is about to end. Without -stop-memory it is a plain call.
func beforeAnalysis[T any](s *memoryStop, f func() (T, error)) (v T, stopped bool, err error) {
	if s == nil {
		v, err = f()
		return v, false, err
	}
	type result struct {
		v     T
		err   error
		panic any
	}
	done := make(chan result, 1)
	go func() {
		var r result
		defer func() {
			r.panic = recover()
			done <- r
		}()
		r.v, r.err = f()
	}()
	var zero T
	select {
	case r := <-done:
		if r.panic != nil {
			panic(r.panic) // runCommand makes an internal error of an ir.ReadError
		}
		if !s.fired() {
			return r.v, false, r.err
		}
	case <-s.context().Done():
	}
	for end := time.Now().Add(stopWait); s.children.Load() > 0 && time.Now().Before(end); {
		time.Sleep(10 * time.Millisecond)
	}
	return zero, true, nil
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
