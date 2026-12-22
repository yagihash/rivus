package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

// useBatch (-batch=false turns it off) analyses the fixtures of a language that can be batched (Lang.Batch) with a few runs of `rivus analyze -batch`
// instead of one run of rivus for each fixture. The load of the packages (go list, the type check of the standard library) is most of the time of a
// run on a fixture; in a batch it is done once for all the fixtures of a bundle. Each fixture is analysed as it is alone, with the same flags and rules,
// and its output is the one it would have: the rows do not depend on it (the measurement is checked by comparing rows.tsv with and without it).
var useBatch = true

// The measurements that Lang.Batch answers for: the directory of the checkout that holds the fixtures of each.
const (
	batchFixtures = "fixtures"
	batchAxes     = "axes"
	batchCodegen  = "codegen"
	batchCombos   = "combos"
	batchPrograms = "programs"
	batchStdlib   = "stdlib"
)

// batchSpec is what `rivus analyze -batch` reads (cmd/rivus/analyze_batch.go).
type batchSpec struct {
	Root     string     `json:"root"`
	Patterns []string   `json:"patterns"`
	Jobs     []batchJob `json:"jobs"`
}

type batchJob struct {
	Args        []string `json:"args"`
	Output      string   `json:"output"`
	TracedCalls string   `json:"traced_calls,omitempty"`
}

type batchResult struct {
	Output string `json:"output"`
	Exit   int    `json:"exit"`
	Error  string `json:"error"`
}

// batchBundles is the number of runs of rivus that the fixtures are shared between (one for each worker: each run is one process, with the CPUs
// of its share, as the runs of the fixtures one by one are). A bundle holds the packages of all the fixtures in memory at once, which is small
// (the fixtures are a few small files); the analyses in a bundle go one after the other.
func batchBundles(workers, fixtures int) int {
	return max(1, min(workers, fixtures))
}

// batchedOutputs runs the analysis of every fixture of lang by batches and gives the output of each (what `rivus analyze` prints for it), keyed by fixture.
// argsOf gives the arguments of the analysis of a fixture (after "analyze"); a fixture with a failed analysis, or an incomplete one, is an error, as it is
// when rivus is run on it alone.
func batchedOutputs(lang Lang, rivus, bench, tmp string, fixtures []string, workers int, argsOf func(fixture string) ([]string, error)) (map[string][]byte, error) {
	root, patterns, err := batchLoad(lang, bench)
	if err != nil {
		return nil, err
	}
	return inBundles(fixtures, workers, func(i int, bundle []string) (map[string][]byte, error) {
		return runBundle(rivus, root, patterns, tmp, fmt.Sprintf("batch%d", i), bundle, argsOf)
	})
}

// batchLoad is what the runs of a batch of the fixtures of lang load: lang.Batch, with the root made absolute.
func batchLoad(lang Lang, bench string) (root string, patterns []string, err error) {
	root, patterns = lang.Batch(bench, batchFixtures)
	root, err = filepath.Abs(root)
	return root, patterns, err
}

// inBundles shares the fixtures between batchBundles runs of run, at once, and gives what all of them gave, keyed by fixture; a bundle that failed fails
// the whole (the first one in the order of the bundles).
func inBundles[T any](fixtures []string, workers int, run func(i int, bundle []string) (map[string]T, error)) (map[string]T, error) {
	n := batchBundles(workers, len(fixtures))
	bundles := make([][]string, n)
	for i, f := range fixtures {
		bundles[i%n] = append(bundles[i%n], f)
	}
	all := make(map[string]T, len(fixtures))
	var mu sync.Mutex
	var wg sync.WaitGroup
	errs := make([]error, n)
	for bi, bundle := range bundles {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, err := run(bi, bundle)
			mu.Lock()
			defer mu.Unlock()
			errs[bi] = err
			for f, o := range got {
				all[f] = o
			}
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return nil, err
		}
	}
	return all, nil
}

// execBatch is one run of `rivus analyze -batch` for the jobs of spec: it gives the answer of each job, in order (the caller reads the output files).
func execBatch(rivus string, spec batchSpec, tmp, name string) ([]batchResult, error) {
	data, err := json.Marshal(spec)
	if err != nil {
		return nil, err
	}
	specFile := filepath.Join(tmp, name+".json")
	if err := os.WriteFile(specFile, data, 0o600); err != nil {
		return nil, err
	}
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(rivus, "analyze", "-batch", specFile)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	cmd.Env = rivusEnv()
	err = cmd.Run()
	logBatchRSS(name, cmd.ProcessState)
	if err != nil {
		return nil, fmt.Errorf("rivus analyze -batch: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	var results []batchResult
	if err := json.Unmarshal(stdout.Bytes(), &results); err != nil || len(results) != len(spec.Jobs) {
		return nil, fmt.Errorf("rivus analyze -batch: the answer is not one entry for each of the %d jobs: %v", len(spec.Jobs), err)
	}
	for i, r := range results {
		if r.Output != spec.Jobs[i].Output {
			return nil, fmt.Errorf("rivus analyze -batch answered for %q, not %q", r.Output, spec.Jobs[i].Output)
		}
	}
	return results, nil
}

// logBatchRSS writes the largest resident set of a batch run to the standard error (to see how the memory of a batch grows; nothing is judged by it).
func logBatchRSS(name string, ps *os.ProcessState) {
	if kb, ok := maxRSSKB(ps); ok {
		fmt.Fprintf(os.Stderr, "benchcmp: batch %s: max resident set size %d MB\n", name, kb/1024)
	}
}

// jobError is the error of a job that did not finish: the exit code that rivus analyze would have had alone (not 0 is an error, an incomplete analysis too).
func jobError(r batchResult) error {
	if r.Exit == 0 {
		return nil
	}
	msg := r.Error
	if msg == "" {
		msg = "the analysis is incomplete"
	}
	return fmt.Errorf("exit status %d: %s", r.Exit, msg)
}

// runBundle is one run of rivus analyze -batch for the fixtures of a bundle.
func runBundle(rivus, root string, patterns []string, tmp, name string, bundle []string, argsOf func(string) ([]string, error)) (map[string][]byte, error) {
	spec := batchSpec{Root: root, Patterns: patterns}
	outDir := filepath.Join(tmp, name)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}
	for _, f := range bundle {
		args, err := argsOf(f)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		spec.Jobs = append(spec.Jobs, batchJob{Args: args, Output: filepath.Join(outDir, f+".json")})
	}
	results, err := execBatch(rivus, spec, tmp, name)
	if err != nil {
		return nil, err
	}
	out := make(map[string][]byte, len(bundle))
	for i, f := range bundle {
		if err := jobError(results[i]); err != nil {
			return nil, fmt.Errorf("%s: rivus analyze: %w", f, err)
		}
		b, err := os.ReadFile(results[i].Output)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		out[f] = b
	}
	return out, nil
}
