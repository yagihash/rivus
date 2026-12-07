package main

import (
	_ "embed"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

//go:embed rules.combo.go.yaml.tmpl
var goComboRulesTmpl string

// comboDir is where the combos of a language are in a checkout of rivus-bench (v0.6.0, its DESIGN.md §5b): fixtures/<fixture>/ and truth/<fixture>.{flow,calls}.jsonl.
func comboDir(bench, lang string) string { return filepath.Join(bench, "combos", lang) }

// comboLang gives the Lang that runs rivus on the combo fixtures of the language l: the same as l but with the fixtures of combos/<lang>/fixtures. ok is
// false for a language whose combos have no ground truth in this checkout (Rust before rivus-bench v0.8.0): it has no combo rows to measure, and that is
// said in the summary; it is not a language that cannot be run. tmp is a directory that the Lang may write into (the Dart workspace).
func comboLang(l Lang, bench, tmp string) (lang Lang, ok bool, err error) {
	files, err := filepath.Glob(filepath.Join(comboDir(bench, l.Name), "truth", "*.flow.jsonl"))
	if err != nil || len(files) == 0 {
		return Lang{}, false, err
	}
	switch l.Name {
	case "go":
		return goComboLang(), true, nil
	case "dart":
		ws, err := dartComboWorkspace(bench, tmp)
		if err != nil {
			return Lang{}, false, err
		}
		return dartComboLang(ws), true, nil
	}
	return Lang{}, false, fmt.Errorf("combos/%s has a ground truth, and benchcmp does not know how to run its fixtures yet", l.Name)
}

// goComboLang: a Go combo fixture is a package of the module of rivus-bench with a second package below it (carrier/, the context pkg). Its sink is
// called in both packages, so the rules name the source and the sink of both (rules.combo.go.yaml.tmpl).
func goComboLang() Lang {
	dir := func(bench, fixture string) string { return filepath.Join(comboDir(bench, "go"), "fixtures", fixture) }
	return Lang{
		Name:  "go",
		Title: "Go",
		Rules: func(_, fixture string) (string, error) {
			return render("rules", goComboRulesTmpl, struct{ Package string }{path.Join(modulePath, "combos/go/fixtures", fixture)})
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
	}
}

// dartComboLang: the Dart combo fixtures are run from a copy in the workspace ws (dartComboWorkspace). rivus-bench has no list of the constructors
// without a body for the combos (truth/dart/_bodiless_ctors.json is of fixtures/dart); Bodiless reads the probes instead (probedPlaces).
func dartComboLang(ws string) Lang {
	return Lang{
		Name:  "dart",
		Title: "Dart",
		Rules: func(_, _ string) (string, error) { return dartRules, nil },
		Args: func(bench, fixture string) []string {
			args := []string{"-lang", "dart", "-allow-deps-under", filepath.Join(bench, "harness"), "-C", filepath.Join(ws, fixture)}
			if dartExtractor != "" {
				args = append(args, "-dart-extractor", dartExtractor)
			}
			return args
		},
		Decl: func(_, fixture string) (func(Pos) Pos, error) { return dartDeclPlace(filepath.Join(ws, fixture)), nil },
		Bodiless: func(_, fixture string) (func(Pos, string) bool, error) {
			return probedPlaces(filepath.Join(ws, fixture), false)
		},
		Check: func(bench string) error { return checkDart(bench, dartExtractor) },
	}
}

// dartComboWorkspace makes the package that the Dart combo fixtures are analysed in. combos/dart/fixtures of rivus-bench has no pubspec.yaml (its
// harness builds each fixture in a package of its own), so the fixtures are copied into tmp/dart-combos, next to a pubspec.yaml that is the one of
// fixtures/dart with the path of the runtime made absolute, and `dart pub get --offline` is run there once. The checkout itself is not written.
func dartComboWorkspace(bench, tmp string) (string, error) {
	ws := filepath.Join(tmp, "dart-combos")
	pub, err := os.ReadFile(filepath.Join(bench, "fixtures", "dart", "pubspec.yaml"))
	if err != nil {
		return "", err
	}
	rt, err := filepath.Abs(filepath.Join(bench, "harness", "rt", "dart"))
	if err != nil {
		return "", err
	}
	const rel = "path: ../../harness/rt/dart"
	if !strings.Contains(string(pub), rel) {
		return "", fmt.Errorf("fixtures/dart/pubspec.yaml has no %q: the workspace of the Dart combos cannot be made", rel)
	}
	pub = []byte(strings.Replace(string(pub), rel, "path: "+rt, 1))
	src := filepath.Join(comboDir(bench, "dart"), "fixtures")
	if err := copyTree(src, ws); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(ws, "pubspec.yaml"), pub, 0o644); err != nil {
		return "", err
	}
	dart := dartCommand()
	cmd := exec.Command(dart[0], append(append([]string{}, dart[1:]...), "pub", "get", "--offline")...)
	cmd.Dir = ws
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("%s: `dart pub get --offline` in %s failed: %w: %s", dartNotRun, ws, err, strings.TrimSpace(string(out)))
	}
	return ws, nil
}

// copyTree copies the regular files of the directory src into dst (made as needed).
func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		to := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(to, 0o755)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(to, b, 0o644)
	})
}

// probeRe finds the probe of a function of a fixture of rivus-bench: its first statement, rt.P("<file>:<line>:<col> <name>") in Go and
// p('<file>:<line>:<col> <name>') in Dart, which names the place of the function (the place that a callee of the calls truth has).
var probeRe = regexp.MustCompile(`(?:\brt\.P\("|\bp\(')([^"' ]+:[0-9]+:[0-9]+) `)

// probedPlaces gives the function that says whether a callee of rivus (its declaration place) is a function of the combo fixture in dir that has no
// probe: rivus-bench records a call only to a function with a probe, so the ground truth cannot have a line for it (the sink of the package of the
// context pkg, a constructor without a body, the one that the compiler makes for a class at 1:1). Such an edge is extra_unprobed, as the edges to the
// constructors of truth/dart/_bodiless_ctors.json are for the rows of truth/dart. cols: compare the columns too (Go; Dart compares the lines, as the
// calls of truth/dart are). A callee in a file that is not a file of the fixture is not this function's to say.
func probedPlaces(dir string, cols bool) (func(Pos, string) bool, error) {
	probed := map[Pos]bool{}
	files := map[string]bool{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || (!strings.HasSuffix(p, ".go") && !strings.HasSuffix(p, ".dart")) {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		files[fileKey(rel)] = true
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for _, m := range probeRe.FindAllSubmatch(b, -1) {
			at, err := parseLoc(string(m[1]))
			if err != nil {
				return fmt.Errorf("%s: a probe: %w", rel, err)
			}
			if !cols {
				at.Col = 0
			}
			probed[at] = true
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return func(callee Pos, _ string) bool {
		if !cols {
			callee.Col = 0
		}
		return files[callee.File] && !probed[callee]
	}, nil
}
