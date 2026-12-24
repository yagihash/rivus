package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"
)

// The ladder: one shape, run at sizes given from small to large in one go, up to a limit of the memory or of the time. It is what
// .github/workflows/measure.yml runs (scripts/ci/measure.sh): one job climbs the sizes and stops at the first limit it reaches, and the results
// of the sizes below are kept. Unlike the watch (measureAll), nothing is gated: a limit that is reached is a result, not a failure.
//
//	scalecmp -rivus ./rivus -config scripts/scalecmp/shapes.json -only scc -sizes x1,x2,x4,x8 -timeout 10m -stop-memory 6GiB -json ladder.json
//
// -sizes is a list, small to large: a plain number is the value of the shape's knob (its `param`), `x4` is four times the `base` of the shape.
var ladderFlags = struct {
	sizes, stopMemory, md *string
	timeout               *time.Duration
}{
	sizes:      flag.String("sizes", "", "ladder mode: the sizes to run, small to large, comma separated (a number is the value of the shape's knob, xK is K times its base); needs -only with one shape"),
	stopMemory: flag.String("stop-memory", "", "ladder mode: -stop-memory of rivus for each size (6GiB, 512MiB, ...)"),
	timeout:    flag.Duration("timeout", 0, "ladder mode: -timeout of rivus for each size (0: none)"),
	md:         flag.String("md", "", "ladder mode: write the Markdown to this file, again after every size, in place of the standard output at the end"),
}

// How a size ended. Only StageOK has the full numbers of a run that finished; every other one is a limit that was reached (or a failure),
// and its numbers, when there are any, are what the run had when it stopped.
const (
	StageOK = "ok"
	// StageStoppedMemory: rivus stopped itself at -stop-memory (it wrote what it had, exit 4).
	StageStoppedMemory = "stopped_memory"
	// StageStoppedTimeout: rivus stopped itself at -timeout (exit 4), or the wall-clock guard of the ladder ended it.
	StageStoppedTimeout = "stopped_timeout"
	// StageIncomplete: exit 4 for another reason (the limit of passes, a clock limit of one function).
	StageIncomplete = "incomplete"
	// StageKilled: a signal ended rivus (the out-of-memory killer, the runner), so nothing was written.
	StageKilled = "killed"
	// StageFailed: rivus (or the generator) exited with another code or could not run. The ladder ends with exit code 2.
	StageFailed = "failed"
)

// Stage is one size of the ladder.
type Stage struct {
	N      int    `json:"n"`
	Status string `json:"status"`
	// Reason says in words what ended the stage (empty for ok).
	Reason string `json:"reason,omitempty"`
	// Work: the counts of work (summary_elems, reanalyses, adds_total, adds_max_single_run, ...), the largest summary of one function (summary_max) and the functions that were
	// cut (cut_functions: the work limit, -func-timeout, -timeout). Empty when nothing was written (killed, failed).
	Work            map[string]int64 `json:"work,omitempty"`
	DurationMS      int64            `json:"duration_ms"`
	WallMS          int64            `json:"wall_ms"`
	PeakMemoryBytes int64            `json:"peak_memory_bytes"`
	ExitCode        *int             `json:"exit_code,omitempty"`
	Signal          string           `json:"signal,omitempty"`
}

// Growth is how a count grew over the sizes that finished: the slope of log(count) over log(n), and the name of it.
type Growth struct {
	Metric string  `json:"metric"`
	Slope  float64 `json:"slope"`
	Kind   string  `json:"kind"`
	Sizes  int     `json:"sizes"`
}

// LadderReport is the result of a ladder.
type LadderReport struct {
	Schema      string  `json:"schema"`
	Time        string  `json:"time"`
	Shape       string  `json:"shape"`
	Lang        string  `json:"lang"`
	Param       string  `json:"param"`
	Sizes       []int   `json:"sizes"`
	StopMemory  string  `json:"stop_memory,omitempty"`
	TimeoutSecs int64   `json:"timeout_seconds,omitempty"`
	Stages      []Stage `json:"stages"`
	// StoppedAt is the size at which the ladder stopped before its last one (0: every size was run to its end).
	StoppedAt int      `json:"stopped_at,omitempty"`
	StopKind  string   `json:"stop_kind,omitempty"`
	Growth    []Growth `json:"growth"`
	// Done is false while the ladder is running (the file is written after every size) and true when it ended.
	Done bool `json:"done"`
	// Failed is true when a size failed (not a limit): the ladder ends with exit code 2.
	Failed bool `json:"failed"`
}

// ladderCounts are the counts of work a ladder writes down.
var ladderCounts = []string{"functions", "passes", "reanalyses", "summary_elems", "summary_steps", "adds_total", "adds_max_single_run", "budget_exhausted", "func_timeouts", "run_timeouts"}

var sizeToken = regexp.MustCompile(`^(x?)([0-9]+)$`)

// parseSizes turns -sizes into the values of the knob of the shape, small to large. A value of 0 or a list that does not grow is an error: a
// ladder that does not climb is a mistake of the one who started it.
func parseSizes(spec string, base int) ([]int, error) {
	var out []int
	for _, tok := range strings.Split(spec, ",") {
		tok = strings.TrimSpace(tok)
		m := sizeToken.FindStringSubmatch(tok)
		if m == nil {
			return nil, fmt.Errorf("-sizes: %q is not a number or xK", tok)
		}
		v, err := strconv.Atoi(m[2])
		if err != nil || v <= 0 || v > 1<<24 {
			return nil, fmt.Errorf("-sizes: %q is not a positive number below 2^24", tok)
		}
		if m[1] == "x" {
			v *= base
		}
		if len(out) > 0 && v <= out[len(out)-1] {
			return nil, fmt.Errorf("-sizes: %q is not larger than the one before it (%d): the sizes go from small to large", tok, out[len(out)-1])
		}
		out = append(out, v)
	}
	if len(out) == 0 {
		return nil, errors.New("-sizes: no size")
	}
	return out, nil
}

// withLimits puts -timeout and -stop-memory after the command name of args (a limit that is "" or 0 is left out).
func withLimits(args []string, timeout time.Duration, stopMemory string) []string {
	if len(args) == 0 {
		return args
	}
	out := []string{args[0]}
	if timeout > 0 {
		out = append(out, "-timeout", timeout.String())
	}
	if stopMemory != "" {
		out = append(out, "-stop-memory", stopMemory)
	}
	return append(out, args[1:]...)
}

// wallGuard is how long past -timeout a size may take before the ladder ends it itself: the time of the generator and of the extractor is not in
// -timeout, and a rivus that does not stop is not a result to wait for.
const wallGuard = 5 * time.Minute

// ladderDoc is the part of the output of rivus that a stage reads.
type ladderDoc struct {
	Stats struct {
		DurationMS      int64 `json:"duration_ms"`
		TimedOut        bool  `json:"timed_out"`
		MemoryStopped   bool  `json:"memory_stopped"`
		FuncTimeouts    int64 `json:"func_timeouts"`
		RunTimeouts     int64 `json:"run_timeouts"`
		BudgetExhausted int64 `json:"budget_exhausted"`
		LargestElems    int64 `json:"largest_summary_elems"`
		SummarySizes    *struct {
			Max int64 `json:"max"`
		} `json:"summary_sizes"`
	}
	Summary rivusSummary
}

// readStage fills the numbers of a stage from the JSON that rivus wrote (also when it stopped itself: the result is whole up to there).
func readStage(st *Stage, out io.Reader) (*ladderDoc, error) {
	stats, summary, err := readOutput(out)
	if err != nil {
		return nil, fmt.Errorf("the output of rivus is not JSON: %w", err)
	}
	var raw map[string]json.RawMessage
	if stats == nil || json.Unmarshal(stats, &raw) != nil || raw == nil {
		return nil, errors.New("the output of rivus has no stats")
	}
	doc := ladderDoc{Summary: summary}
	if err := json.Unmarshal(stats, &doc.Stats); err != nil {
		return nil, fmt.Errorf("the output of rivus is not JSON: %w", err)
	}
	st.Work = map[string]int64{}
	for _, m := range ladderCounts {
		if v, ok := raw[m]; ok {
			var n int64
			if json.Unmarshal(v, &n) == nil {
				st.Work[m] = n
			}
		}
	}
	max := doc.Stats.LargestElems
	if doc.Stats.SummarySizes != nil && doc.Stats.SummarySizes.Max > max {
		max = doc.Stats.SummarySizes.Max
	}
	st.Work["summary_max"] = max
	st.Work["cut_functions"] = doc.Stats.BudgetExhausted + doc.Stats.FuncTimeouts + doc.Stats.RunTimeouts
	st.DurationMS, st.PeakMemoryBytes = doc.Stats.DurationMS, doc.Summary.Peak
	return &doc, nil
}

// classify says how a run ended from its exit status. guarded is whether the ladder's wall-clock guard (timeout + wallGuard) ended the run. The text of rivus (stderr, the incomplete reasons) is cleaned of control characters before it goes into a reason.
func classify(st *Stage, runErr error, out io.Reader, stderr string, guarded bool) error {
	exit := func(c int) { st.ExitCode = &c }
	if runErr == nil {
		exit(0)
		if _, err := readStage(st, out); err != nil {
			st.Status, st.Reason = StageFailed, err.Error()
			return err
		}
		st.Status = StageOK
		return nil
	}
	var ee *exec.ExitError
	if !errors.As(runErr, &ee) {
		st.Status, st.Reason = StageFailed, "rivus failed to run: "+runErr.Error()
		return runErr
	}
	if ws, ok := ee.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
		st.Signal = ws.Signal().String()
		if guarded {
			st.Status = StageStoppedTimeout
			st.Reason = fmt.Sprintf("the ladder's wall-clock guard ended rivus (%s past -timeout): rivus did not stop itself, so nothing was written", wallGuard)
			return nil
		}
		st.Status = StageKilled
		st.Reason = fmt.Sprintf("KILLED by signal %d (%s), not stopped by a flag: rivus did not get to stop itself, so nothing was written; on a runner this is usually the out-of-memory killer", int(ws.Signal()), ws.Signal())
		return nil
	}
	exit(ee.ExitCode())
	if ee.ExitCode() != 4 {
		st.Status = StageFailed
		st.Reason = fmt.Sprintf("rivus exited with code %d: %s", ee.ExitCode(), strings.TrimSpace(clean(tail(stderr, 1000))))
		return errors.New(st.Reason)
	}
	doc, err := readStage(st, out)
	if err != nil {
		st.Status, st.Reason = StageFailed, "rivus exited with code 4 and "+err.Error()
		return err
	}
	switch {
	case doc.Stats.MemoryStopped || strings.Contains(stderr, "stopped by -stop-memory"):
		st.Status = StageStoppedMemory
		st.Reason = "STOPPED by -stop-memory: rivus stopped itself near the memory limit and wrote what it had"
	case doc.Stats.TimedOut || doc.Stats.RunTimeouts > 0:
		st.Status = StageStoppedTimeout
		st.Reason = "STOPPED by -timeout: rivus stopped itself at the time limit and wrote what it had"
	default:
		st.Status = StageIncomplete
		st.Reason = "rivus ended incomplete (exit code 4): " + clean(strings.Join(doc.Summary.IncompleteReasons, ", "))
	}
	return nil
}

// clean removes the control characters (other than newline and tab) of text that comes from a child process: a reason goes to the job summary and the log.
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if r != '\n' && r != '\t' && unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
}

// runStage generates the input of the shape at size n and runs rivus on it with the limits.
func runStage(ctx context.Context, t *tools, rivus, work string, s *Shape, n int, timeout time.Duration, stopMemory string) (Stage, error) {
	st := Stage{N: n}
	dir, err := os.MkdirTemp(work, fmt.Sprintf("%s-%d-", s.Name, n))
	if err != nil {
		st.Status, st.Reason = StageFailed, err.Error()
		return st, err
	}
	defer os.RemoveAll(dir)
	if err := t.generate(ctx, s, dir, n); err != nil {
		st.Status, st.Reason = StageFailed, "the generator failed: "+err.Error()
		return st, err
	}
	runCtx := ctx
	if timeout > 0 {
		var cancel context.CancelFunc
		runCtx, cancel = context.WithTimeout(ctx, timeout+wallGuard)
		defer cancel()
	}
	cmd := exec.CommandContext(runCtx, rivus, withLimits(s.rivusArgs(), timeout, stopMemory)...)
	runDir, env := s.place(dir)
	cmd.Dir = runDir
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	outf, err := os.CreateTemp(work, "out-*.json")
	if err != nil {
		st.Status, st.Reason = StageFailed, err.Error()
		return st, err
	}
	defer os.Remove(outf.Name())
	defer outf.Close()
	var errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = outf, &errb
	t0 := time.Now()
	runErr := cmd.Run()
	st.WallMS = time.Since(t0).Milliseconds()
	if ctx.Err() != nil { // the whole ladder was cancelled: no result for this size
		st.Status, st.Reason = StageFailed, "cancelled"
		return st, ctx.Err()
	}
	guarded := runCtx.Err() != nil
	if _, err := outf.Seek(0, io.SeekStart); err != nil {
		st.Status, st.Reason = StageFailed, err.Error()
		return st, err
	}
	if err := classify(&st, runErr, outf, errb.String(), guarded); err != nil {
		return st, err
	}
	// The number of findings is not asked of a ladder: its sizes go past the ones the shape says it for.
	if s.wrapdep() && st.ExitCode != nil && st.Status != StageFailed {
		if _, err := outf.Seek(0, io.SeekStart); err != nil {
			st.Status, st.Reason = StageFailed, err.Error()
			return st, err
		}
		if err := checkDepRead(outf); err != nil {
			st.Status, st.Reason = StageFailed, err.Error()
			return st, err
		}
	}
	return st, nil
}

// growthOf fits log(count) = a + slope * log(n) over the stages that finished (ok) and have the count above 0: the slope is 1 for work that grows with the
// size, 2 for the square, 3 for the cube. Fewer than two such sizes give no row.
func growthOf(stages []Stage) []Growth {
	var out []Growth
	for _, m := range []string{"summary_elems", "summary_steps", "reanalyses", "summary_max", "adds_total", "adds_max_single_run"} {
		var xs, ys []float64
		for _, st := range stages {
			if st.Status == StageOK && st.Work[m] > 0 {
				xs, ys = append(xs, math.Log(float64(st.N))), append(ys, math.Log(float64(st.Work[m])))
			}
		}
		if len(xs) < 2 {
			continue
		}
		slope := fitSlope(xs, ys)
		out = append(out, Growth{Metric: m, Slope: math.Round(slope*100) / 100, Kind: growthKind(slope), Sizes: len(xs)})
	}
	return out
}

func fitSlope(xs, ys []float64) float64 {
	var mx, my float64
	for i := range xs {
		mx, my = mx+xs[i], my+ys[i]
	}
	mx, my = mx/float64(len(xs)), my/float64(len(xs))
	var num, den float64
	for i := range xs {
		num += (xs[i] - mx) * (ys[i] - my)
		den += (xs[i] - mx) * (xs[i] - mx)
	}
	if den == 0 {
		return 0
	}
	return num / den
}

// growthKind names a slope: under 0.5 the count does not follow the size at all, near 1 it is in proportion, near 2 a square, near 3 a cube.
func growthKind(slope float64) string {
	switch {
	case slope < 0.5:
		return "flat"
	case slope < 1.4:
		return "linear"
	case slope < 2.4:
		return "quadratic"
	case slope < 3.4:
		return "cubic"
	}
	return "worse than cubic"
}

// buildToolsFn is buildTools; a test puts a fake generator in its place.
var buildToolsFn = buildTools

// runLadder climbs the sizes of the one shape. Each size is named on the standard error before it starts and its row of the table follows when it ends,
// and the report is written again to jsonOut and mdPath (without mdPath, the Markdown goes to mdOut at the end): a job that is cancelled keeps the
// files, and a runner that dies keeps only the log. A size that reached a limit (or was killed) ends the climb with exit code 0; a size that failed ends it with 2.
func runLadder(ctx context.Context, repo, rivus, config, only, bench, spec string, timeout time.Duration, stopMemory, jsonOut, mdPath string, mdOut io.Writer) (int, error) {
	all, err := loadShapes(config)
	if err != nil {
		return 2, err
	}
	shapes, err := selectShapes(all, only, config)
	if err != nil {
		return 2, err
	}
	if len(shapes) != 1 {
		return 2, fmt.Errorf("-sizes runs one shape: name it with -only (got %d)", len(shapes))
	}
	s := &shapes[0]
	sizes, err := parseSizes(spec, s.Base)
	if err != nil {
		return 2, err
	}
	if timeout < 0 {
		return 2, errors.New("-timeout must not be negative")
	}
	rivusAbs, err := filepath.Abs(rivus)
	if err != nil {
		return 2, err
	}
	work, err := os.MkdirTemp("", "scalecmp-ladder-")
	if err != nil {
		return 2, err
	}
	defer os.RemoveAll(work)
	tl, err := buildToolsFn(ctx, repo, work, bench, shapes)
	if err != nil {
		return 2, err
	}
	rep := &LadderReport{Schema: "rivus.ladder/1", Time: time.Now().UTC().Format(time.RFC3339), Shape: s.Name, Lang: s.Lang, Param: s.Param,
		Sizes: sizes, StopMemory: stopMemory, TimeoutSecs: int64(timeout / time.Second), Stages: []Stage{}, Growth: []Growth{}}
	save := func() error {
		rep.Growth = growthOf(rep.Stages)
		if jsonOut != "" {
			b, _ := json.MarshalIndent(rep, "", "  ")
			if err := atomicWrite(jsonOut, append(b, '\n')); err != nil {
				return err
			}
		}
		if mdPath != "" {
			var b bytes.Buffer
			writeLadderMarkdown(&b, rep)
			return atomicWrite(mdPath, b.Bytes())
		}
		return nil
	}
	fmt.Fprint(os.Stderr, ladderTableHead)
	for i, n := range sizes {
		fmt.Fprintf(os.Stderr, "scalecmp: ladder %s %s=%d (%d of %d): starting\n", s.Name, s.Param, n, i+1, len(sizes))
		st, runErr := runStage(ctx, tl, rivusAbs, work, s, n, timeout, stopMemory)
		rep.Stages = append(rep.Stages, st)
		fmt.Fprint(os.Stderr, ladderRow(st))
		if st.Reason != "" {
			fmt.Fprintf(os.Stderr, "scalecmp: %s=%d: %s\n", s.Param, st.N, st.Reason)
		}
		if runErr != nil {
			rep.Failed = true
			rep.StoppedAt, rep.StopKind = n, st.Status
			break
		}
		if st.Status != StageOK {
			rep.StoppedAt, rep.StopKind = n, st.Status
			break
		}
		if err := save(); err != nil {
			return 2, err
		}
	}
	rep.Done = true
	if err := save(); err != nil {
		return 2, err
	}
	if mdPath == "" {
		writeLadderMarkdown(mdOut, rep)
	}
	if rep.Failed {
		return 2, nil
	}
	return 0, nil
}

// atomicWrite writes the file whole or not at all (a reader of the artifact never sees half of it).
func atomicWrite(path string, b []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// ladderTableHead and ladderRow are the table of the sizes, in the Markdown and in the log.
const ladderTableHead = "| size | status | summary_elems | summary_max (one function) | reanalyses | adds_total | adds_max_single_run | cut functions | duration s | wall s | peak memory MiB |\n" +
	"|--:|---|--:|--:|--:|--:|--:|--:|--:|--:|--:|\n"

func ladderRow(st Stage) string {
	return fmt.Sprintf("| %d | %s | %s | %s | %s | %s | %s | %s | %.1f | %.1f | %.0f |\n", st.N, st.Status,
		countOrDash(st, "summary_elems"), countOrDash(st, "summary_max"), countOrDash(st, "reanalyses"),
		countOrDash(st, "adds_total"), countOrDash(st, "adds_max_single_run"), countOrDash(st, "cut_functions"),
		float64(st.DurationMS)/1000, float64(st.WallMS)/1000, float64(st.PeakMemoryBytes)/(1<<20))
}

func writeLadderMarkdown(w io.Writer, rep *LadderReport) {
	fmt.Fprintf(w, "## ladder: %s (%s)\n\n", rep.Shape, rep.Lang)
	limits := []string{}
	if rep.TimeoutSecs > 0 {
		limits = append(limits, fmt.Sprintf("timeout %ds per size", rep.TimeoutSecs))
	}
	if rep.StopMemory != "" {
		limits = append(limits, "stop-memory "+rep.StopMemory)
	}
	fmt.Fprintf(w, "Sizes (%s): %s. Limits: %s.\n\n", rep.Param, joinInts(rep.Sizes), orNone(strings.Join(limits, ", ")))
	switch {
	case rep.Failed:
		fmt.Fprintf(w, "**FAILED at %s=%d** (%s): this is not a limit that was reached.\n\n", rep.Param, rep.StoppedAt, rep.StopKind)
	case rep.StoppedAt != 0:
		fmt.Fprintf(w, "**Stopped at %s=%d: %s.** The sizes below it are the result.\n\n", rep.Param, rep.StoppedAt, stopWords(rep.StopKind))
	case !rep.Done:
		fmt.Fprintf(w, "**Not finished:** %d of %d sizes ran so far.\n\n", len(rep.Stages), len(rep.Sizes))
	default:
		fmt.Fprintf(w, "Every size ran to its end; no limit was reached.\n\n")
	}
	fmt.Fprint(w, ladderTableHead)
	for _, st := range rep.Stages {
		fmt.Fprint(w, ladderRow(st))
	}
	for _, st := range rep.Stages {
		if st.Reason != "" {
			fmt.Fprintf(w, "\n- %s=%d: %s\n", rep.Param, st.N, st.Reason)
		}
	}
	fmt.Fprintln(w, "\n### Growth (slope of log count over log size, over the sizes that ended ok)")
	fmt.Fprintln(w)
	if len(rep.Growth) == 0 {
		fmt.Fprintln(w, "Fewer than two sizes ended ok: no growth to tell.")
		return
	}
	fmt.Fprintln(w, "| count | slope | grows as | sizes |")
	fmt.Fprintln(w, "|---|--:|---|--:|")
	for _, g := range rep.Growth {
		fmt.Fprintf(w, "| %s | %.2f | %s | %d |\n", g.Metric, g.Slope, g.Kind, g.Sizes)
	}
}

func stopWords(kind string) string {
	switch kind {
	case StageStoppedMemory:
		return "rivus stopped itself at the memory limit (-stop-memory)"
	case StageStoppedTimeout:
		return "the time limit was reached"
	case StageKilled:
		return "rivus was KILLED by a signal (most likely the out-of-memory killer), it did not stop itself"
	}
	return "rivus ended incomplete"
}

func countOrDash(st Stage, m string) string {
	if v, ok := st.Work[m]; ok {
		return strconv.FormatInt(v, 10)
	}
	return "-"
}

func joinInts(v []int) string {
	s := make([]string, len(v))
	for i, n := range v {
		s[i] = strconv.Itoa(n)
	}
	return strings.Join(s, ", ")
}

func orNone(s string) string {
	if s == "" {
		return "none"
	}
	return s
}
