package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/yagihash/rivus/internal/graphcheck"
)

// driftAnalyses runs the `analyze -db` step of the drift check for every fixture of lang with a few runs of `rivus analyze -batch`, so that the packages are
// loaded once for all the fixtures of a bundle and not once for each (the `index` runs cannot be batched and stay one run each). Each job has the flags, rules
// and arguments of the run alone (default detail, -db, and the traced-calls file that the run alone gets from RIVUS_INTERNAL_TRACED_CALLS), and a run that is
// incomplete (exit 4) is read all the same, as it is alone. nil when the language cannot be batched or -batch=false: the check then runs rivus on each fixture.
func driftAnalyses(lang Lang, rivus, bench, tmp string, fixtures []string, workers int) (map[string]*graphcheck.Analyzed, error) {
	if !useBatch || lang.Batch == nil {
		return nil, nil
	}
	root, patterns := lang.Batch(bench, batchFixtures)
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	n := batchBundles(workers, len(fixtures))
	bundles := make([][]string, n)
	for i, f := range fixtures {
		bundles[i%n] = append(bundles[i%n], f)
	}
	got := make(map[string]*graphcheck.Analyzed, len(fixtures))
	var mu sync.Mutex
	var wg sync.WaitGroup
	errs := make([]error, n)
	for bi, bundle := range bundles {
		wg.Add(1)
		go func() {
			defer wg.Done()
			part, err := driftBundle(lang, rivus, bench, root, patterns, tmp, fmt.Sprintf("driftbatch%d", bi), bundle)
			mu.Lock()
			defer mu.Unlock()
			errs[bi] = err
			for f, a := range part {
				got[f] = a
			}
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return nil, err
		}
	}
	return got, nil
}

func driftBundle(lang Lang, rivus, bench, root string, patterns []string, tmp, name string, bundle []string) (map[string]*graphcheck.Analyzed, error) {
	spec := batchSpec{Root: root, Patterns: patterns}
	dir := filepath.Join(tmp, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	pre := make(map[string]*graphcheck.Analyzed, len(bundle))
	for _, f := range bundle {
		rules, err := lang.Rules(bench, f)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		rulesFile := filepath.Join(dir, f+".rules.yaml")
		if err := os.WriteFile(rulesFile, []byte(rules), 0o600); err != nil {
			return nil, err
		}
		a := &graphcheck.Analyzed{DB: filepath.Join(dir, f+".db"), Traced: filepath.Join(dir, f+".traced.tsv")}
		pre[f] = a
		args := append(append([]string{}, rivusFlags...), "-rules", rulesFile, "-db", a.DB)
		spec.Jobs = append(spec.Jobs, batchJob{Args: append(args, lang.Args(bench, f)...), Output: filepath.Join(dir, f+".json"), TracedCalls: a.Traced})
	}
	results, err := execBatch(rivus, spec, tmp, name)
	if err != nil {
		return nil, err
	}
	for i, f := range bundle {
		if r := results[i]; r.Exit != 0 && r.Exit != 4 {
			return nil, fmt.Errorf("%s: %w", f, jobError(r))
		}
		if pre[f].Findings, err = os.ReadFile(results[i].Output); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
	}
	return pre, nil
}
