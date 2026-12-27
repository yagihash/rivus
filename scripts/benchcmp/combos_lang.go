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
	"slices"
	"strings"
)

//go:embed rules.combo.go.yaml.tmpl
var goComboRulesTmpl string

//go:embed rules.combo.rust.yaml.tmpl
var rustComboRulesTmpl string

// comboDir is where the combos of a language are in a checkout of rivus-bench (v0.6.0, its DESIGN.md §5b): fixtures/<fixture>/ and truth/<fixture>.{flow,calls}.jsonl.
func comboDir(bench, lang string) string { return filepath.Join(bench, "combos", lang) }

// The two directions of a combo: dirArg is the one of v0.6.0 (the row writes the syntax and passes the result to the sink in the callee's argument), dirRet
// is the return direction of rivus-bench v0.11.0 (the callee runs the syntax and returns the result, the caller passes it to the sink), whose files
// are in combos/<lang>/return/ (the same layout as combos/<lang>/) and whose rows carry "dir":"ret" and the id <lang>-<fixture>@<ctx>:ret.
const (
	dirArg = "arg"
	dirRet = "ret"
)

// comboDirs is every direction of the combos: the one list that the rest of benchcmp (-dir, runCombos, the keys of the ratchet) takes them from. scripts/ci/combo-dirs.sh
// (combo_dirs_all) keeps the same list for the shell scripts of CI; combos_dirs_test.go fails when the two differ.
var comboDirs = []string{dirArg, dirRet, dirXmod, dirAsync, dirDyn, dirNest, dirTry}

// keyedDirs are the directions that a key names ("<lang>:<dir>", see dirKey): every one but dirArg, whose key is the language itself.
func keyedDirs() []string { return comboDirs[1:] }

// comboRoot is comboDir of a direction: combos/<lang> for dirArg, combos/<lang>/return for dirRet, combos/<lang>/xmod for dirXmod (rivus-bench v0.18.0).
func comboRoot(bench, lang, dir string) string {
	if dir == dirAsync {
		return filepath.Join(comboDir(bench, lang), "async")
	}
	if dir == dirDyn {
		return filepath.Join(comboDir(bench, lang), "dyn")
	}
	if dir == dirNest {
		return filepath.Join(comboDir(bench, lang), "nest")
	}
	if dir == dirTry {
		return filepath.Join(comboDir(bench, lang), "try")
	}
	if dir == dirXmod {
		return filepath.Join(comboDir(bench, lang), "xmod")
	}
	if dir == dirRet {
		return filepath.Join(comboDir(bench, lang), "return")
	}
	return comboDir(bench, lang)
}

// comboLang gives the Lang that runs rivus on the combo fixtures of the language l: the same as l but with the fixtures of combos/<lang>/fixtures. ok is
// false for a language whose combos have no ground truth in this checkout (Rust before rivus-bench v0.8.0): it has no combo rows to measure, and that is
// said in the summary; it is not a language that cannot be run. tmp is a directory that the Lang may write into (the Dart workspace).
func comboLang(l Lang, bench, tmp string) (lang Lang, ok bool, err error) {
	return comboLangDir(l, bench, tmp, dirArg)
}

// comboLangDir is comboLang for a direction (dirArg, dirRet). Go (rivus-bench v0.11.0), Dart (v0.12.0) and Rust (v0.13.0) have a return direction.
func comboLangDir(l Lang, bench, tmp, dir string) (lang Lang, ok bool, err error) {
	files, err := filepath.Glob(filepath.Join(comboRoot(bench, l.Name, dir), "truth", "*.flow.jsonl"))
	if err != nil || len(files) == 0 {
		return Lang{}, false, err
	}
	if hasPairedDirs(dir) {
		lang, err = pairedLang(l, bench, tmp, dir)
		return lang, err == nil, err
	}
	if dir == dirXmod {
		lang, err = xmodLang(l, bench, tmp)
		return lang, err == nil, err
	}
	switch l.Name {
	case "go":
		return goComboLang(dir), true, nil
	case "dart":
		ws, err := dartComboWorkspace(bench, tmp, dir)
		if err != nil {
			return Lang{}, false, err
		}
		return dartComboLang(ws), true, nil
	case "rust":
		ws, err := rustComboWorkspace(bench, tmp, dir)
		if err != nil {
			return Lang{}, false, err
		}
		return rustComboLang(ws), true, nil
	}
	return Lang{}, false, fmt.Errorf("combos/%s has a ground truth, and benchcmp does not know how to run its fixtures yet", l.Name)
}

// goComboLang: a Go combo fixture is a package of the module of rivus-bench with a second package below it (carrier/, the context pkg). Its sink is
// called in both packages, so the rules name the source and the sink of both (rules.combo.go.yaml.tmpl).
func goComboLang(direction string) Lang {
	dir := func(bench, fixture string) string {
		return filepath.Join(comboRoot(bench, "go", direction), "fixtures", fixture)
	}
	return Lang{
		Name:     "go",
		Title:    "Go",
		RuleFile: benchRuleFile,
		Rules: func(_, fixture string) (string, error) {
			root := "combos/go/fixtures"
			switch direction {
			case dirRet:
				root = "combos/go/return/fixtures"
			case dirAsync:
				root = "combos/go/async/fixtures"
			case dirDyn:
				root = "combos/go/dyn/fixtures"
			case dirNest:
				root = "combos/go/nest/fixtures"
			case dirTry:
				root = "combos/go/try/fixtures"
			}
			return render("rules", goComboRulesTmpl, struct{ Package string }{path.Join(modulePath, root, fixture)})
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
		Decl: func(_, fixture string) (func(Pos) Pos, error) { return dartDeclPlace(filepath.Join(ws, fixture)), nil },
		Bodiless: func(_, fixture string) (func(Pos, string) bool, error) {
			return probedPlaces(filepath.Join(ws, fixture), false)
		},
		Check: func(bench string) error { return checkDart(bench, dartExtractor) },
	}
}

// rustComboLang: a Rust combo fixture is a crate of its own (combos/rust/fixtures/<fixture>, rivus-bench v0.8.0) with the crate of the context pkg
// below it (ext/, a path dependency that reaches the runtime through the crate rivus-bench-rt). They are run from a copy in the workspace ws
// (rustComboWorkspace). The rules name the sink of both crates (rules.combo.rust.yaml.tmpl). As for fixtures/rust, only the lines are compared (no
// Source); Bodiless reads the probes (probedPlaces, by lines).
func rustComboLang(ws string) Lang {
	dir := func(fixture string) string { return filepath.Join(ws, "fixtures", "rust", fixture) }
	return Lang{
		Name:     "rust",
		Title:    "Rust",
		RuleFile: benchRuleFile,
		Rules: func(_, fixture string) (string, error) {
			return render("rules", rustComboRulesTmpl, struct{ Crate string }{rustCrate(fixture)})
		},
		Args: func(_, fixture string) []string {
			args := []string{"-lang", "rust", "-C", dir(fixture)}
			if rustExtractor != "" {
				args = append(args, "-rust-extractor", rustExtractor)
			}
			return args
		},
		Bodiless: func(_, fixture string) (func(Pos, string) bool, error) {
			return probedPlaces(dir(fixture), false)
		},
		Check: func(bench string) error { return checkRust(bench, rustExtractor) },
	}
}

// rustComboWorkspace makes the directory that the Rust combo fixtures are analysed in. Their manifests and drivers name the runtime of the harness as
// ../../../harness/rt/rust from the fixture (ext/: ../../../../), the place that rivus-bench builds them in (fixtures/rust/<fixture> of a copy, its
// harness/truth), not combos/rust/fixtures/<fixture> where they are kept. So the fixtures are copied into tmp/rust-combos/fixtures/rust, the runtime
// crate into tmp/rust-combos/harness/rt/rust, and every fixture gets its Cargo.lock there (rustLockfile; it is not in git, and a cargo that makes it
// while rivus reads the crate fails the run, see scripts/bench/rust-lockfiles.sh). The checkout itself is not written.
func rustComboWorkspace(bench, tmp, dir string) (string, error) {
	ws := filepath.Join(tmp, "rust-combos")
	if slices.Contains(keyedDirs(), dir) {
		// the return direction (rivus-bench v0.13.0), the other module (v0.18.0) and the async contexts (v0.21.0) have fixtures of their own, with the same layout and names: a workspace of
		// its own each (one run measures every direction, and the copies must not overwrite each other)
		ws += "-" + dir
	}
	return rustWorkspace(bench, ws, filepath.Join(comboRoot(bench, "rust", dir), "fixtures"))
}

// rustWorkspace copies the crates of src (a directory of <fixture>/Cargo.toml) into ws/fixtures/rust, the runtime of the harness into ws/harness/rt/rust, and
// makes the Cargo.lock of each crate (the sets of rivus-bench that are crates: combos/rust and axes/rust).
func rustWorkspace(bench, ws, src string) (string, error) {
	if err := copyTree(src, filepath.Join(ws, "fixtures", "rust")); err != nil {
		return "", err
	}
	if err := copyTree(filepath.Join(bench, "harness", "rt", "rust"), filepath.Join(ws, "harness", "rt", "rust")); err != nil {
		return "", fmt.Errorf("%s: the runtime crate of the harness: %w", rustNotRun, err)
	}
	manifests, err := filepath.Glob(filepath.Join(ws, "fixtures", "rust", "*", "Cargo.toml"))
	if err != nil {
		return "", err
	}
	if len(manifests) == 0 {
		return "", fmt.Errorf("no Cargo.toml in %s", src)
	}
	for _, m := range manifests {
		if err := rustLockfile(filepath.Dir(m)); err != nil {
			return "", err
		}
	}
	return ws, nil
}

// rustLockfile makes the Cargo.lock of the crate in dir: `cargo generate-lockfile --offline` (the crates of the combos have path dependencies only). A
// variable for the tests.
var rustLockfile = cargoLockfile

func cargoLockfile(dir string) error {
	cmd := exec.Command("cargo", "generate-lockfile", "--offline")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s: `cargo generate-lockfile --offline` in %s failed: %w: %s", rustNotRun, dir, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// dartComboWorkspace (dir: arg, ret, async or dyn; the last three have a workspace of their own) makes the package that the Dart combo fixtures are analysed in. combos/dart/fixtures of rivus-bench has no pubspec.yaml (its
// harness builds each fixture in a package of its own), so the fixtures are copied into tmp/dart-combos, next to a pubspec.yaml that is the one of
// fixtures/dart with the path of the runtime made absolute, and `dart pub get --offline` is run there once. The checkout itself is not written.
func dartComboWorkspace(bench, tmp, dir string) (string, error) {
	ws := filepath.Join(tmp, "dart-combos")
	if dir == dirRet || dir == dirTry || hasPairedDirs(dir) {
		// the return direction (rivus-bench v0.12.0) and the async and dyn combos (v0.19.0, v0.31.0) have fixtures of their own, with the same layout: a workspace of its own
		ws += "-" + dir
	}
	return dartWorkspace(bench, ws, filepath.Join(comboRoot(bench, "dart", dir), "fixtures"))
}

// dartWorkspace copies the packages of src (a directory of <fixture>/*.dart) into ws, next to the pubspec.yaml of fixtures/dart with the path of the
// runtime made absolute, and runs `dart pub get --offline` there (the sets of rivus-bench that are Dart packages: combos/dart and axes/dart).
func dartWorkspace(bench, ws, src string) (string, error) {
	return dartWorkspaceOf(bench, ws, src, dartFixturesPubspec(bench), nil)
}

func dartFixturesPubspec(bench string) string {
	return filepath.Join(bench, "fixtures", "dart", "pubspec.yaml")
}

// dartWorkspaceOf is dartWorkspace with the pubspec.yaml to copy (it names the runtime as fixtures/dart does) and what `dart pub get` gets added to
// its environment.
func dartWorkspaceOf(bench, ws, src, pubspec string, env []string) (string, error) {
	pub, err := os.ReadFile(pubspec)
	if err != nil {
		return "", err
	}
	rt, err := filepath.Abs(filepath.Join(bench, "harness", "rt", "dart"))
	if err != nil {
		return "", err
	}
	const rel = "path: ../../harness/rt/dart"
	if !strings.Contains(string(pub), rel) {
		return "", fmt.Errorf("%s has no %q: the workspace of the Dart fixtures cannot be made", pubspec, rel)
	}
	pub = []byte(strings.Replace(string(pub), rel, "path: "+rt, 1))
	if err := copyTree(src, ws); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(ws, "pubspec.yaml"), pub, 0o644); err != nil {
		return "", err
	}
	dart := dartCommand()
	cmd := exec.Command(dart[0], append(append([]string{}, dart[1:]...), "pub", "get", "--offline")...)
	cmd.Dir = ws
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...) // the last of two values of one name wins
	}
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

// rustProbeRe is probeRe of Rust: p("<file>:<line>:<col> <name>") (let _a = p(...), the first statement of a function). It is read in .rs files only.
var rustProbeRe = regexp.MustCompile(`\bp\("([^" ]+:[0-9]+:[0-9]+) `)

// probedPlaces gives the function that says whether a callee of rivus (its declaration place) is a function of the combo fixture in dir that has no
// probe: rivus-bench records a call only to a function with a probe, so the ground truth cannot have a line for it (the sink of the package of the
// context pkg, a constructor without a body, the one that the compiler makes for a class at 1:1). Such an edge is extra_unprobed, as the edges to the
// constructors of truth/dart/_bodiless_ctors.json are for the rows of truth/dart. cols: compare the columns too (Go; Dart compares the lines, as the
// calls of truth/dart are). A callee in a file that is not a file of the fixture is not this function's to say.
func probedPlaces(dir string, cols bool) (func(Pos, string) bool, error) {
	probed := map[Pos]bool{}
	files := map[string]bool{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || (!strings.HasSuffix(p, ".go") && !strings.HasSuffix(p, ".dart") && !strings.HasSuffix(p, ".rs")) {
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
		re := probeRe
		if strings.HasSuffix(p, ".rs") {
			re = rustProbeRe
		}
		for _, m := range re.FindAllSubmatch(b, -1) {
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
