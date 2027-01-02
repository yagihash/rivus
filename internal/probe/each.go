package probe

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime/debug"
	"slices"
	"time"
)

// Limits bound the analysis of one package. Its process is ended at them, and the runs of its batches are stopped
// short of them (job.bounds), so that the targets analysed by then are compared.
type Limits struct {
	// Package is the time for one package: its loading and its analysis. Zero: none.
	Package time.Duration
	// Memory is the memory in bytes that the process of one package may hold. Zero: none.
	Memory uint64
	// Until is the time after which no further package is begun (NotStarted). Zero: none.
	Until time.Time
	// Have are the reports of an earlier run, by package: they are taken as they are and their packages not probed.
	Have map[string]PackageReport
}

// memoryExit is the exit code of a child that reached Limits.Memory.
const memoryExit = 9

// Outcome is how the analysis of a package ended.
type Outcome string

// The outcomes.
const (
	Done        Outcome = "done"
	OutOfTime   Outcome = "time limit"
	OutOfMemory Outcome = "memory limit"
	Failed      Outcome = "failed"
	// NotLoaded is a package that the go command cannot load in the directory: a module that is missing, for one.
	NotLoaded Outcome = "not loaded"
	// NotStarted is a package that was not begun (Limits.Until).
	NotStarted Outcome = "not started"
)

// Unfinished is how a process that did not end with a report ended.
type Unfinished struct {
	Outcome Outcome
	// Err says what went wrong when the outcome is Failed.
	Err string
}

// PackageReport is what was found of the rows of one package. Report is nil unless Outcome is Done.
type PackageReport struct {
	Package string
	// Symbols are the functions that the rows name in it.
	Symbols []string
	Outcome Outcome
	// CutFirst is the limit that stopped the process that read the bodies, when what Report has was compared trusting the
	// rows of callees alone.
	CutFirst Outcome `json:",omitempty"`
	// TrustFailed is set when the comparison trusting rows was tried and did not end: what was cut stays cut.
	TrustFailed *Unfinished `json:",omitempty"`
	// Err says what went wrong when the outcome is Failed.
	Err    string
	Report *Report
}

// Check says what keeps r, read back from where a run wrote it, from being the report of a package that a run ended:
// the outcome has to be one of those, with a Report exactly when it is Done.
func (r PackageReport) Check() error {
	switch r.Outcome {
	case Done, OutOfTime, OutOfMemory, Failed, NotLoaded:
	default:
		return fmt.Errorf("no outcome of a package: %q", r.Outcome)
	}
	if (r.Report != nil) != (r.Outcome == Done) {
		return fmt.Errorf("outcome %q with a report: %t", r.Outcome, r.Report != nil)
	}
	return nil
}

// job is what a child is given.
type job struct {
	Config Config
	Memory uint64
	Time   time.Duration
	// TrustRows compares trusting the rows of the callees (trust.go).
	TrustRows bool
	// Shipped is Config.shipped.
	Shipped []string
}

// bounded is the config of a child that starts at start, with where its analysis stops: short of the limits of its
// process, which end it with nothing of what it found, so that it has room to write the report.
func (j job) bounded(start time.Time) Config {
	c := j.Config
	c.noSummaries = true
	c.trustRows, c.shipped = j.TrustRows, j.Shipped
	c.stopAt.memory = j.Memory / 4 * 3
	if j.Time > 0 {
		c.stopAt.deadline = start.Add(j.Time / 8 * 7)
	}
	return c
}

// Each probes the functions that the rows of cfg.Bundled and cfg.RuleFiles name, package by package, each in a process
// of its own: command starts the program that calls Child with the argument it is given. A package that does not end
// within the limits is reported as such and the others go on. done, when not nil, is told of each package as it ends.
func Each(ctx context.Context, cfg Config, lim Limits, command []string, done func(PackageReport)) ([]PackageReport, error) {
	sets, err := bundledSets(cfg.Bundled)
	if err != nil {
		return nil, err
	}
	if len(cfg.RuleFiles) > 0 {
		user, err := userSets(cfg.RuleFiles)
		if err != nil {
			return nil, err
		}
		sets = append(sets, user...)
	}
	symbols, err := expandMajors(ctx, cfg.Dir, rowSymbols(sets))
	if err != nil {
		return nil, err
	}
	pkgs := cfg.Packages
	if len(pkgs) == 0 {
		for p := range symbols {
			pkgs = append(pkgs, p)
		}
	}
	// a package that is given twice is probed once, and the slice of the caller is left as it is
	pkgs = slices.Compact(slices.Sorted(slices.Values(pkgs)))
	var out []PackageReport
	rows := &trusted{of: Config{Dir: cfg.Dir, FuncTimeout: cfg.FuncTimeout, Numeric: cfg.Numeric, RuleFiles: cfg.shipped, shipped: cfg.shipped},
		lim: lim, command: command, found: map[string]TrustedRow{}}
	for _, p := range pkgs {
		if len(symbols[p]) == 0 {
			return nil, fmt.Errorf("probe: no row names a function of %q", p)
		}
		if had, ok := lim.Have[p]; ok {
			if !slices.Equal(had.Symbols, symbols[p]) {
				return nil, fmt.Errorf("probe: the earlier report of %q is of other rows: probe it again", p)
			}
			out = append(out, had)
			continue
		}
		if !lim.Until.IsZero() && !time.Now().Before(lim.Until) {
			out = append(out, PackageReport{Package: p, Symbols: symbols[p], Outcome: NotStarted})
			continue
		}
		one := cfg
		one.Packages, one.Unrowed, one.Rows = nil, p, symbols[p]
		r := PackageReport{Package: p, Symbols: symbols[p]}
		if p == "" {
			// a built-in of the language (`(error).Error`) is of no package and has no body
			r.Outcome, r.Report = Done, &Report{NoBody: symbols[p]}
		} else if missing, err := loadable(ctx, cfg.Dir, p); err != nil {
			r.Outcome, r.Err = Failed, err.Error()
		} else if missing != nil {
			r.Outcome, r.Err = NotLoaded, missing.Error()
		} else {
			r = probePackage(ctx, one, lim, command)
			if r.Report != nil && ctx.Err() == nil {
				if err := rows.fill(ctx, r.Report); err != nil {
					return nil, err
				}
			}
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		out = append(out, r)
		if done != nil {
			done(r)
		}
	}
	return out, nil
}

func child(ctx context.Context, j job, command []string) (Outcome, *Report, string) {
	if j.Time > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, j.Time)
		defer cancel()
	}
	arg, err := json.Marshal(j)
	if err != nil {
		return Failed, nil, err.Error()
	}
	cmd := exec.CommandContext(ctx, command[0], append(slices.Clone(command[1:]), string(arg))...)
	// the programs that a killed child ran may hold its pipes
	cmd.WaitDelay = time.Second
	var stderr tail
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	var exit *exec.ExitError
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return OutOfTime, nil, ""
	case errors.As(err, &exit) && exit.ExitCode() == memoryExit:
		return OutOfMemory, nil, ""
	case err != nil:
		return Failed, nil, fmt.Sprintf("%v: %s", err, stderr.buf)
	}
	r := &Report{}
	if err := json.Unmarshal(out, r); err != nil {
		return Failed, nil, "unreadable report of the child: " + err.Error()
	}
	return Done, r, ""
}

// tail keeps the end of what a child writes to its standard error.
type tail struct{ buf []byte }

func (t *tail) Write(p []byte) (int, error) {
	t.buf = append(t.buf, p...)
	if n := len(t.buf) - 2000; n > 0 {
		t.buf = t.buf[n:]
	}
	return len(p), nil
}

// Child is the process of one package of Each: it probes what arg says and writes the report to standard output. It ends
// the process when the memory limit is reached.
func Child(ctx context.Context, arg string) error {
	var j job
	if err := json.Unmarshal([]byte(arg), &j); err != nil {
		return fmt.Errorf("probe: unreadable job: %w", err)
	}
	return j.run(ctx)
}

func (j job) run(ctx context.Context) error {
	start := time.Now()
	if j.Memory > 0 {
		// the collector works harder near the limit instead of letting the garbage of a heap twice the live data reach it
		debug.SetMemoryLimit(int64(j.Memory / 10 * 9))
		go func() {
			for {
				if heldMemory() > j.Memory {
					os.Exit(memoryExit)
				}
				time.Sleep(100 * time.Millisecond)
			}
		}()
	}
	r, err := Run(ctx, j.bounded(start))
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(r)
}
