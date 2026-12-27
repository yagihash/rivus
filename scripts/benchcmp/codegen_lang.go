package main

import (
	"fmt"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// codegenRoot is where the codegen set of a language is in a checkout of rivus-bench (v0.44.0): fixtures/<shape>--<mechanism>/ and
// truth/<shape>--<mechanism>.{flow,calls}.jsonl.
func codegenRoot(bench, lang string) string { return filepath.Join(bench, "codegen", lang) }

// codegenNames gives the fixtures of a language that have a ground truth of their flows, sorted.
func codegenNames(bench, lang string) ([]string, error) {
	files, err := filepath.Glob(filepath.Join(codegenRoot(bench, lang), "truth", "*.flow.jsonl"))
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

// codegenLang gives the Lang that runs rivus on the codegen fixtures of the language l. A fixture is laid out as a fixture of the axes is (a package, a
// crate or a Dart package with its driver beside it, and the generated file in the same directory), and its source and sink are the ones of the base fixtures, so
// the rules are the ones of the axes; the calls rows need what the combos have (the places of declarations, the constructors without a body), so the Lang is
// the one of the combos with the fixtures of codegen/ in its place. ok is false for a language that has no codegen set in this checkout. tmp is a directory
// that the Lang may write into (the Dart and Rust workspaces).
func codegenLang(l Lang, bench, tmp string) (lang Lang, ok bool, err error) {
	names, err := codegenNames(bench, l.Name)
	if err != nil || len(names) == 0 {
		return Lang{}, false, err
	}
	switch l.Name {
	case "go":
		dir := func(bench, fixture string) string {
			return filepath.Join(codegenRoot(bench, "go"), "fixtures", fixture)
		}
		return Lang{
			Name:     "go",
			Title:    "Go",
			RuleFile: benchRuleFile,
			Rules: func(_, fixture string) (string, error) {
				return render("rules", goRulesTmpl, struct{ Package string }{path.Join(modulePath, "codegen/go/fixtures", fixture)})
			},
			Args:   func(bench, fixture string) []string { return []string{"-C", dir(bench, fixture)} },
			Source: func(bench, fixture string) (*Source, error) { return LoadSourceTree(dir(bench, fixture)) },
			Decl: func(bench, fixture string) (func(Pos) Pos, error) {
				src, err := LoadSourceTree(dir(bench, fixture))
				if err != nil {
					return nil, err
				}
				return src.normalizeDecl, nil
			},
			Bodiless: func(bench, fixture string) (func(Pos, string) bool, error) {
				return probedPlaces(dir(bench, fixture), true)
			},
			Check: func(string) error { return nil },
		}, true, nil
	case "dart":
		ws, err := dartWorkspace(bench, filepath.Join(tmp, "dart-codegen"), filepath.Join(codegenRoot(bench, "dart"), "fixtures"))
		if err != nil {
			return Lang{}, false, err
		}
		return dartComboLang(ws), true, nil
	case "rust":
		ws, err := rustWorkspace(bench, filepath.Join(tmp, "rust-codegen"), filepath.Join(codegenRoot(bench, "rust"), "fixtures"))
		if err != nil {
			return Lang{}, false, err
		}
		dir := func(fixture string) string { return filepath.Join(ws, "fixtures", "rust", fixture) }
		return Lang{
			Name:     "rust",
			Title:    "Rust",
			RuleFile: benchRuleFile,
			Rules: func(_, fixture string) (string, error) {
				return render("rules", rustRulesTmpl, struct{ Crate string }{rustCrate(fixture)})
			},
			Args: func(_, fixture string) []string {
				args := []string{"-lang", "rust", "-C", dir(fixture)}
				if rustExtractor != "" {
					args = append(args, "-rust-extractor", rustExtractor)
				}
				return args
			},
			Bodiless: func(_, fixture string) (func(Pos, string) bool, error) { return probedPlaces(dir(fixture), false) },
			Check:    func(bench string) error { return checkRust(bench, rustExtractor) },
		}, true, nil
	}
	return Lang{}, false, fmt.Errorf("codegen/%s has a ground truth, and benchcmp does not know how to run it yet", l.Name)
}
