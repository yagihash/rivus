package main

import (
	"fmt"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// axesRoot is where the axes of a language are in a checkout of rivus-bench (v0.36.0): fixtures/<axis>--<variant>/ and truth/<axis>--<variant>.{flow,calls}.jsonl.
func axesRoot(bench, lang string) string { return filepath.Join(bench, "axes", lang) }

// axesNames gives the fixtures (<axis>--<variant>) of a language that have a ground truth of their flows, sorted.
func axesNames(bench, lang string) ([]string, error) {
	files, err := filepath.Glob(filepath.Join(axesRoot(bench, lang), "truth", "*.flow.jsonl"))
	if err != nil {
		return nil, err
	}
	var out []string
	for _, f := range files {
		out = append(out, strings.TrimSuffix(filepath.Base(f), ".flow.jsonl"))
	}
	sort.Strings(out)
	return out, nil
}

// axesLang gives the Lang that runs rivus on the axes fixtures of the language l. An axes fixture is laid out as a base fixture of fixtures/<lang> is (one
// package, crate or Dart package, with the driver beside it) and uses the same source and sink (source/sink, sourceString/sinkString), so the rules are those of
// the base fixtures; only where the fixtures are differs. ok is false for a language that has no axes in this checkout. tmp is a directory that the Lang may
// write into (the Dart and Rust workspaces). Only the flow rows are measured, so the Lang has no Decl or Bodiless (they are for the calls).
func axesLang(l Lang, bench, tmp string) (lang Lang, ok bool, err error) {
	names, err := axesNames(bench, l.Name)
	if err != nil || len(names) == 0 {
		return Lang{}, false, err
	}
	switch l.Name {
	case "go":
		dir := func(bench, fixture string) string { return filepath.Join(axesRoot(bench, "go"), "fixtures", fixture) }
		cache, err := readModCache(bench)
		if err != nil {
			return Lang{}, false, err
		}
		return Lang{
			Name:     "go",
			Title:    "Go",
			RuleFile: benchRuleFile,
			Rules: func(bench, fixture string) (string, error) {
				pkg := path.Join(modulePath, "axes/go/fixtures", fixture)
				if cache.needs(fixture) {
					var err error
					if pkg, err = goModulePath(dir(bench, fixture)); err != nil {
						return "", err
					}
				}
				return render("rules", goRulesTmpl, struct{ Package string }{pkg})
			},
			Args:      func(bench, fixture string) []string { return []string{"-C", dir(bench, fixture)} },
			Source:    func(bench, fixture string) (*Source, error) { return LoadSource(dir(bench, fixture)) },
			Check:     func(string) error { return nil },
			Env:       cache.env,
			NeedsDeps: cache.needs,
		}, true, nil
	case "dart":
		cache, err := readPubCache(bench)
		if err != nil {
			return Lang{}, false, err
		}
		ws, err := dartWorkspaceOf(bench, filepath.Join(tmp, "dart-axes"), filepath.Join(axesRoot(bench, "dart"), "fixtures"), dartAxesPubspec(bench), cache.env())
		if err != nil {
			return Lang{}, false, err
		}
		return Lang{
			Name:     "dart",
			Title:    "Dart",
			Rules:    func(_, _ string) (string, error) { return dartRules, nil },
			RuleFile: dartRuleFile,
			Args: func(bench, fixture string) []string {
				args := []string{"-lang", "dart", "-allow-deps-under", filepath.Join(bench, "harness"), "-C", filepath.Join(ws, fixture)}
				if dartExtractor != "" {
					args = append(args, "-dart-extractor", dartExtractor)
				}
				return args
			},
			Check:     func(bench string) error { return checkDart(bench, dartExtractor) },
			Env:       func(string) []string { return cache.env() },
			NeedsDeps: cache.needs,
		}, true, nil
	case "rust":
		ws, err := rustWorkspace(bench, filepath.Join(tmp, "rust-axes"), filepath.Join(axesRoot(bench, "rust"), "fixtures"))
		if err != nil {
			return Lang{}, false, err
		}
		return Lang{
			Name:     "rust",
			Title:    "Rust",
			RuleFile: benchRuleFile,
			Rules: func(_, fixture string) (string, error) {
				return render("rules", rustRulesTmpl, struct{ Crate string }{rustCrate(fixture)})
			},
			Args: func(_, fixture string) []string {
				args := []string{"-lang", "rust", "-C", filepath.Join(ws, "fixtures", "rust", fixture)}
				if rustExtractor != "" {
					args = append(args, "-rust-extractor", rustExtractor)
				}
				return args
			},
			Check: func(bench string) error { return checkRust(bench, rustExtractor) },
		}, true, nil
	}
	return Lang{}, false, fmt.Errorf("axes/%s has a ground truth, and benchcmp does not know how to run it yet", l.Name)
}
