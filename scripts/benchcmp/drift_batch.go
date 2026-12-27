package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/yagihash/rivus/internal/graphcheck"
)

// driftAnalyses runs the `analyze -db` step of the drift check for every fixture of lang with a few runs of `rivus analyze -batch`, so that the packages are
// loaded once for all the fixtures of a bundle and not once for each (the `index` runs cannot be batched and stay one run each). Each job has the flags, rules
// and arguments of the run alone (default detail, -db, and the traced-calls file that the run alone gets from RIVUS_INTERNAL_TRACED_CALLS), and a run that is
// incomplete (exit 4) is read all the same, as it is alone. lang.Batch is not nil (driftRunner decides).
func driftAnalyses(lang Lang, rivus, bench, tmp string, fixtures []string, workers int) (map[string]*graphcheck.Analyzed, error) {
	root, patterns, err := batchLoad(lang, bench)
	if err != nil {
		return nil, err
	}
	return inBundles(fixtures, workers, func(i int, bundle []string) (map[string]*graphcheck.Analyzed, error) {
		return driftBundle(lang, rivus, bench, root, patterns, tmp, fmt.Sprintf("driftbatch%d", i), bundle)
	})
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
		ruleFlags, err := writeRules(lang, rulesFile, rules)
		if err != nil {
			return nil, err
		}
		a := &graphcheck.Analyzed{DB: filepath.Join(dir, f+".db"), Traced: filepath.Join(dir, f+".traced.tsv")}
		pre[f] = a
		args := append(append([]string{}, rivusFlags...), ruleFlags...)
		args = append(args, "-db", a.DB)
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
