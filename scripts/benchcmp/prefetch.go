package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// The measurements of the combos, the programs, the standard library and the axes analyse each fixture with its own rules and arguments, in code that
// also reads the ground truth and classifies the rows. To run the analyses of a Go language by batches (batch.go) without moving that code, the
// measurement runs in two passes: the first (prefetch) goes through the fixtures with the analysis turned into a note of its arguments (errPlanned: the
// code that asked for it returns what it has, and the rows of the pass are dropped), the notes are run by a few `rivus analyze -batch`, and the second
// pass is the real one: analyzeUnit gives it the output of its arguments from the batches. An analysis that was not planned (or when -batch=false)
// is run by rivus on the fixture, as it always was; one that the batch could not do gives its own error there, when the measurement asks for it.

// errPlanned is what analyzeUnit gives during the first pass: the analysis is noted, not made.
var errPlanned = errors.New("analysis planned")

type unitOut struct {
	out []byte
	err error
}

type unitStore struct {
	mu       sync.Mutex
	planning bool
	planned  []batchJob // args only; Output is made when the batch is written
	seen     map[string]bool
	done     map[string]unitOut
}

var units = &unitStore{done: map[string]unitOut{}}

func analysisKey(args []string) string { return strings.Join(args, "\x00") }

// analyzeUnit runs `rivus analyze args...` and gives what it printed: the output of a batch when the prefetch made it, else a run of rivus. While the
// first pass is on it only notes the arguments and gives errPlanned. env is added to the environment of a run of its own: an analysis with one is not
// noted for a batch, which has one environment for all of its jobs (Lang.Env).
func analyzeUnit(rivus string, args []string, env ...string) ([]byte, error) {
	k := analysisKey(args)
	units.mu.Lock()
	if units.planning {
		if len(env) == 0 && !units.seen[k] {
			units.seen[k] = true
			units.planned = append(units.planned, batchJob{Args: append([]string(nil), args...)})
		}
		units.mu.Unlock()
		return nil, errPlanned
	}
	o, ok := units.done[k]
	delete(units.done, k)
	units.mu.Unlock()
	if ok {
		return o.out, o.err
	}
	return runRivusEnv(rivus, env, append([]string{"analyze"}, args...)...)
}

// prefetchLang is prefetch for the language l and the measurement kind: the one decision of whether l is batched (Lang.Batch) and over what. It does nothing
// for a language that cannot be batched. holding is Lang.Batch's: the directories of the fixtures that plan goes through, when not all of the measurement.
func prefetchLang(l Lang, kind, rivus, bench, tmp string, workers int, plan func(), holding ...string) error {
	if l.Batch == nil {
		return nil
	}
	root, patterns := l.Batch(bench, kind, holding...)
	return prefetch(rivus, root, patterns, tmp, workers, plan)
}

// prefetchLog is where logUnusedPrefetch writes.
var prefetchLog io.Writer = os.Stderr

// logUnusedPrefetch says how many of the analyses that the batches made were not asked for by the measurement as planned (they were run alone, or are not
// used): the answer is the same, only slower, so it is not an error. It forgets them, so that the next measurement starts clean.
func logUnusedPrefetch(what string) {
	w := prefetchLog
	units.mu.Lock()
	n := len(units.done)
	units.done = map[string]unitOut{}
	units.mu.Unlock()
	if n > 0 {
		fmt.Fprintf(w, "benchcmp: %s: %d analyses of the batches were not used as planned (the measurement asked for others, which ran alone)\n", what, n)
	}
}

// prefetch runs the analyses that plan asks for (it is the measurement, run once with the analyses noted) by batches of `rivus analyze -batch` over the
// packages that patterns name in the module at root, one batch for each worker. It does nothing when -batch=false. A job that did not finish is kept as the
// error of its analysis; a batch that could not run at all is an error here.
func prefetch(rivus, root string, patterns []string, tmp string, workers int, plan func()) error {
	if !useBatch {
		return nil
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	units.mu.Lock()
	units.planning, units.planned, units.seen = true, nil, map[string]bool{}
	units.mu.Unlock()
	plan()
	units.mu.Lock()
	units.planning = false
	jobs := units.planned
	units.planned, units.seen = nil, nil
	units.mu.Unlock()
	if len(jobs) == 0 {
		return nil
	}
	n := batchBundles(workers, len(jobs))
	bundles := make([][]int, n)
	for i := range jobs {
		bundles[i%n] = append(bundles[i%n], i)
	}
	errs := make([]error, n)
	var wg sync.WaitGroup
	for bi, bundle := range bundles {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[bi] = prefetchBundle(rivus, root, patterns, tmp, fmt.Sprintf("prefetch%d", bi), jobs, bundle)
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

func prefetchBundle(rivus, root string, patterns []string, tmp, name string, jobs []batchJob, bundle []int) error {
	outDir := filepath.Join(tmp, name)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	spec := batchSpec{Root: root, Patterns: patterns}
	for _, i := range bundle {
		spec.Jobs = append(spec.Jobs, batchJob{Args: jobs[i].Args, Output: filepath.Join(outDir, fmt.Sprintf("%d.json", i))})
	}
	results, err := execBatch(rivus, spec, tmp, name)
	if err != nil {
		return err
	}
	for j, i := range bundle {
		o := unitOut{err: jobError(results[j])}
		if o.err == nil {
			if o.out, o.err = os.ReadFile(results[j].Output); o.err != nil {
				return o.err
			}
		}
		units.mu.Lock()
		units.done[analysisKey(jobs[i].Args)] = o
		units.mu.Unlock()
	}
	return nil
}
