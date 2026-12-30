package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"

	"github.com/yagihash/rivus/internal/frontend/gossa"
)

// A batch is many `rivus analyze` runs of directories that are in one Go module, in one process: `go list` and the type
// check of the standard library, which are most of the time of one run on a small package, are done once for all of them
// (gossa.Session). Each run is the run it would be alone: its own flags, rules, analysis and report; what the directories
// share is the loaded packages, and nothing the analysis makes (a flow cannot pass from one directory to another). The
// report of each is the one that its own run prints, byte for byte but for the times and the memory.
//
// rivus analyze -batch FILE, FILE being
//
//	{"root": "/path/of/the/module", "patterns": ["./fixtures/go/..."],
//	 "jobs": [{"args": ["-rules", "r.yaml", "-C", "fixtures/go/a"], "output": "a.json"}, ...]}
//
// root and patterns are what is loaded once. args are the arguments of one `rivus analyze` and output is the file that its
// standard output is written to (replaced in one step, so that a run again leaves the same file). A job shares the load when
// every one of patterns is DIRECTORY/..., its own patterns are . or ./... (or none), and its directory has packages in the
// load, which reached them by the same path (not through another symbolic link). A job that cannot (also -tests, -no-deps,
// -own-packages-only, rules that leave out the body of a dependency, and for . a package with load errors) is loaded by
// itself: slower, the same answer. Standard error then says how many did so for each reason, and the first of them
// (analyze_batch_unshared.go).
// What is printed is a JSON list, one entry per job, in order: {"output", "exit", "error"}; exit is the exit code that the
// run would have had (0 or 4, an analysis that did not finish: its report is written all the same), and error says why a job
// that has no report (exit 1) failed. A failed job does not stop the others. The exit of the batch is 0 when the list was made.
//
// The process is one, so the summary values that are of the process (memory_peak_bytes and the like) are those of the process during the job, including
// what earlier jobs left in memory, not of the job alone. The memory limit is set again for each job.
type batchFile struct {
	Root     string     `json:"root"`
	Patterns []string   `json:"patterns"`
	Jobs     []batchJob `json:"jobs"`
}

type batchJob struct {
	Args   []string `json:"args"`
	Output string   `json:"output"`
	// TracedCalls (optional) is the file that the job writes what the analysis followed at the calls of function values to, as RIVUS_INTERNAL_TRACED_CALLS
	// does for a run alone (the environment is the process's, so one job cannot have its own through it).
	TracedCalls string `json:"traced_calls,omitempty"`
}

type batchResult struct {
	Output string `json:"output"`
	Exit   int    `json:"exit"`
	Error  string `json:"error,omitempty"`
}

func runBatch(path string, out io.Writer) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var b batchFile
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&b); err != nil {
		return fmt.Errorf("-batch %s: %w", path, err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return fmt.Errorf("-batch %s: data after the JSON value", path)
	}
	if b.Root == "" || len(b.Patterns) == 0 {
		return fmt.Errorf("-batch %s: root and patterns are needed", path)
	}
	for i, j := range b.Jobs {
		if j.Output == "" {
			return fmt.Errorf("-batch %s: job %d has no output", path, i)
		}
	}
	// the shared load is made with the environment of this process, before any job: it is not one for untrusted code
	for i, j := range b.Jobs {
		if slices.ContainsFunc(j.Args, func(a string) bool {
			name, _, _ := strings.Cut(strings.TrimLeft(a, "-"), "=")
			return strings.HasPrefix(a, "-") && name == "untrusted"
		}) {
			return fmt.Errorf("-batch %s: job %d: -untrusted cannot be used in a batch", path, i)
		}
	}
	// the options of the load that every job asks for by default (analyze reads Go with its dependencies, not the tests)
	session, err := gossa.NewSession(b.Root, b.Patterns, gossa.Options{Deps: true})
	if err != nil {
		return fmt.Errorf("-batch %s: load packages: %w", path, err)
	}
	results := make([]batchResult, 0, len(b.Jobs))
	var unshared unsharedJobs
	for i, j := range b.Jobs {
		results = append(results, runBatchJob(j, session))
		unshared.add(session.TakeUnshared(), i, j.Output)
	}
	unshared.say(len(b.Jobs))
	return writeJSON(out, results)
}

// tracedCallsOverride is the traced-calls file of the batch job that runs now (jobs go one after the other); empty: the environment decides.
var tracedCallsOverride string

func runBatchJob(j batchJob, session *gossa.Session) batchResult {
	r := batchResult{Output: j.Output}
	// a report of an earlier run is not what a failed one leaves behind
	if err := os.Remove(j.Output); err != nil && !errors.Is(err, os.ErrNotExist) {
		r.Exit, r.Error = 1, err.Error()
		return r
	}
	// the memory limit and the GC percent that one job sets (-max-memory) are not the next job's: each run decides its
	// own from the process as it started
	limit := debug.SetMemoryLimit(-1)
	gc := gcSave()
	defer func() {
		debug.SetMemoryLimit(limit)
		gcRestore(gc)
	}()
	tracedCallsOverride = j.TracedCalls
	defer func() { tracedCallsOverride = "" }()
	var buf bytes.Buffer
	err := analyzeArgs(j.Args, &buf, flag.ContinueOnError, session)
	if err != nil {
		r.Exit = exitCode(err)
		var inc *incompleteError
		if !errors.As(err, &inc) {
			r.Error = err.Error()
			return r
		}
	}
	if werr := writeFileAtomic(j.Output, buf.Bytes()); werr != nil {
		r.Exit, r.Error = 1, werr.Error()
	}
	return r
}

// writeFileAtomic writes the file in one step: the old one or the new one is there, never half of one.
func writeFileAtomic(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp*")
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(f.Name(), path)
	}
	if err != nil {
		os.Remove(f.Name())
	}
	return err
}
