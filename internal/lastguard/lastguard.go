// Package lastguard ends a run that has a limit (-timeout, -stop-memory) and did not end on its own.
//
// Each stage of a run looks at the limits itself, and reports what it has when one is reached. A stage that does not look
// would never end, so this package watches from timers of its own: the run says at which stage it is (Stage) and how far
// its clock is (Outside, Analyzing), and when the time is up it says the stage on the standard error, kills every process
// that the run started, removes what the run would have left half-made, and ends the process with the code of an
// incomplete analysis. It writes no result: what the stuck stage holds cannot be read safely beside it.
//
// The clocks. -timeout does not count the reading of the code, and not every step after the analysis looks at it (the
// building and the writing of the findings do), so a run is allowed -timeout plus OutsideAllowance in each part outside
// the analysis (the reading of the code before, the report and the files after), and -timeout plus Grace in the
// analysis. -stop-memory allows Grace from the moment its line is reached, wherever the run is. When the end of the run
// itself does not end (a write that nothing reads), the process is ended HardLimit later.
package lastguard

import (
	"fmt"
	"io"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

const (
	// OutsideAllowance is added to -timeout for the parts of a run that -timeout does not count. It is long: a run that
	// reads a large project is not to be ended by it, only one that would not end.
	OutsideAllowance = 10 * time.Minute
	// Grace is what a stage has, once a limit is reached, to stop and write what there is.
	Grace = time.Minute
	// HardLimit is what the guard itself has to say what happened and clean up.
	HardLimit = 10 * time.Second
	// sayWait is how long the clean-up waits for the line that says what happened to be written.
	sayWait = time.Second
)

// Config says what a run is limited by. With no limit (Timeout 0, Memory false) nothing is watched.
type Config struct {
	Timeout time.Duration // -timeout (0: none)
	Memory  bool          // -stop-memory is set
	Code    int           // the exit code of a run that the guard ends
	Stderr  io.Writer
	// Outside and Grace replace the constants of the same names (tests); 0 keeps them
	Outside, Grace time.Duration
}

const (
	running int32 = iota
	firing
	done
)

type guard struct {
	cfg   Config
	stage atomic.Value // string
	state atomic.Int32

	mu            sync.Mutex // the timers
	clock, memory *time.Timer

	out     sync.Mutex // the writes to the output, and the cut of it
	outFile *os.File
	outSize int64
}

var current atomic.Pointer[guard]

// Arm starts the watch of a run and returns the function that ends it, which is to be called when the run is over, its
// output written. It does not return when the guard has begun to end the process. A run within a run that is watched
// already is watched by that one.
func Arm(cfg Config) func() {
	if cfg.Timeout <= 0 && !cfg.Memory {
		return func() {}
	}
	if cfg.Outside <= 0 {
		cfg.Outside = OutsideAllowance
	}
	if cfg.Grace <= 0 {
		cfg.Grace = Grace
	}
	g := &guard{cfg: cfg}
	g.stage.Store("start")
	if !current.CompareAndSwap(nil, g) {
		return func() {}
	}
	Outside()
	return func() {
		if !g.state.CompareAndSwap(running, done) {
			select {} // the guard ends the process
		}
		g.mu.Lock()
		defer g.mu.Unlock()
		stop(g.clock)
		stop(g.memory)
		current.CompareAndSwap(g, nil)
	}
}

func stop(t *time.Timer) {
	if t != nil {
		t.Stop()
	}
}

// Stage says at which stage the run is now, and reports whether the run is watched.
func Stage(name string) (watched bool) {
	g := current.Load()
	if g == nil {
		return false
	}
	g.stage.Store(name)
	return true
}

// Outside says that the run is in a part that -timeout does not count, which starts now.
func Outside() {
	if g := current.Load(); g != nil {
		g.setClock(g.cfg.Timeout + g.cfg.Outside)
	}
}

// Analyzing says that the analysis starts now, with left of -timeout for it.
func Analyzing(left time.Duration) {
	if g := current.Load(); g != nil {
		g.setClock(left + g.cfg.Grace)
	}
}

// setClock sets the time at which the run is ended for -timeout.
func (g *guard) setClock(d time.Duration) {
	if g.cfg.Timeout <= 0 {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	stop(g.clock)
	g.clock = time.AfterFunc(d, func() {
		g.end(fmt.Sprintf("-timeout is %v and the run had not ended %v after this part of it began", g.cfg.Timeout, d))
	})
}

// MemoryLimitReached says that the line of -stop-memory was reached. The first call counts.
func MemoryLimitReached() {
	g := current.Load()
	if g == nil || !g.cfg.Memory {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.memory == nil {
		g.memory = time.AfterFunc(g.cfg.Grace, func() {
			g.end(fmt.Sprintf("the line of -stop-memory was reached and the run had not ended %v later", g.cfg.Grace))
		})
	}
}

// end ends the process for the reason why, unless the run is over.
func (g *guard) end(why string) {
	if !g.state.CompareAndSwap(running, firing) {
		return
	}
	time.AfterFunc(HardLimit, func() { os.Exit(g.cfg.Code) })
	stage, _ := g.stage.Load().(string)
	// the output is cut first (the standard error can be the same file, and the cut would take the line), and the
	// processes are killed: a standard error that nothing reads must not keep them
	g.cutOutput()
	killChildren()
	// the line is said before the clean-up, which can take all of HardLimit; written aside, so that a standard error
	// that nothing reads holds the clean-up back for sayWait only
	said := make(chan struct{})
	go func() {
		defer close(said)
		fmt.Fprintf(g.cfg.Stderr, "rivus: stopped by the last guard: %s; it was at the stage %q, which did not stop at the limit; no result is written (exit code %d)\n", why, stage, g.cfg.Code)
	}()
	select {
	case <-said:
	case <-time.After(sayWait):
	}
	cleanUp()
	<-said // HardLimit ends a write that does not return
	os.Exit(g.cfg.Code)
}

// Output is w for the result of the run. Once the guard has begun to end the process, a write of a file that it returned
// does not return and writes nothing: what the guard does there (killing a process that the run waits for) can wake the
// run up, which would then write a result. A write that was under way already is not stopped. When w is a regular file,
// it is cut back to what it was, so that no part of a JSON document is left in it. (What a pipe was given cannot be taken
// back.)
func Output(w io.Writer) io.Writer {
	g := current.Load()
	f, ok := w.(*os.File)
	if g == nil || !ok {
		return w
	}
	fi, err := f.Stat()
	if err != nil || !fi.Mode().IsRegular() {
		return &output{g: g, f: f}
	}
	g.out.Lock()
	defer g.out.Unlock()
	g.outFile, g.outSize = f, fi.Size()
	return &output{g: g, f: f, cut: true}
}

type output struct {
	g   *guard
	f   *os.File
	cut bool // f is cut back by the guard
}

func (o *output) Write(p []byte) (int, error) {
	// A write that the guard cuts back is not to run beside the cut. Another one can wait for its reader for good, and
	// the guard is not to wait for it.
	if o.cut {
		o.g.out.Lock()
	}
	if o.g.state.Load() == firing {
		if o.cut {
			o.g.out.Unlock() // the cut takes it
		}
		select {} // the guard ends the process
	}
	if o.cut {
		defer o.g.out.Unlock()
	}
	return o.f.Write(p)
}

func (g *guard) cutOutput() {
	// a write to a file does not wait for a reader, so the lock is had soon
	g.out.Lock()
	defer g.out.Unlock()
	if g.outFile != nil {
		_ = g.outFile.Truncate(g.outSize)
		// the position too: a standard error that shares it (> out 2>&1) would write after a hole of NUL bytes
		_, _ = g.outFile.Seek(g.outSize, io.SeekStart)
	}
}
