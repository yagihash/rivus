package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
)

// The context of a callee in another module (rivus-bench v0.18.0, combos/<lang>/xmod/): the fixture is two modules with a manifest each, app/ (the driver
// and the rows) and lib/ (the callee that the app calls). A row of the context xmod joins them as the language does (Go: replace, Dart: a path dependency,
// Rust: a workspace); a row of the context xwork (Go only) joins them with a committed go.work, in a directory of its own, <fixture>@xwork. The truth
// names the files below the fixture directory (app/fixture.go, lib/carrier/carrier.go), and what rivus prints is not that: it is relative to the
// directory it was given (-C app) for the module it analyses and absolute for the other one, so XmodSpec turns both into the names of the truth before
// the output is read. Go and Dart analyse from app/ (the lib is read as a module that a replace or a path dependency points to); Rust from the workspace.

//go:embed rules.combo.go.xmod.yaml
var goXmodRules string

//go:embed rules.combo.go.xmod.rules.yaml
var goXmodRuleFile string

// dirXmod is the third direction of the combos: its files are in combos/<lang>/xmod/ (the same layout as combos/<lang>/) and it is counted apart under the
// key "<lang>:xmod", with the contexts xmod, xmod-deep, xmod-method and xwork.
const dirXmod = "xmod"

// xmodCtxs are the contexts of dirXmod; the fixture of xwork is the directory <fixture>@xwork. xmod-deep and xmod-method (rivus-bench v0.51.0, ER-X) are
// rows of the same fixture directory as xmod: the callee passes its argument on to a second function of the lib, or is a method of a type of the lib.
var xmodCtxs = []string{"xmod", "xmod-deep", "xmod-method", "xwork"}

const xmodWorkSuffix = "@xwork"

// xmodUnit is the name of the directory that a context of a fixture is analysed in (every context but xwork shares the directory of the fixture, so
// rivus runs once for them).
func xmodUnit(fixture, ctx string) string {
	if ctx == "xwork" {
		return fixture + xmodWorkSuffix
	}
	return fixture
}

// XmodSpec says where the fixture directory of a unit is and which module rivus is run from (Module: "app" for Go and Dart, "" for the Rust workspace).
type XmodSpec struct {
	Dir    func(bench, unit string) string
	Module string
}

var locRe = regexp.MustCompile(`^(.*):([0-9]+:[0-9]+)$`)

// file turns a path that rivus printed into the name of the truth. A nil spec leaves it as it is.
func (x *XmodSpec) file(bench, unit, p string) string {
	if x == nil || p == "" {
		return p
	}
	if filepath.IsAbs(p) {
		dir := x.Dir(bench, unit)
		for _, d := range []string{dir, evalLinks(dir)} {
			if rel, err := filepath.Rel(d, p); err == nil && rel != "." && !strings.HasPrefix(rel, "..") {
				return filepath.ToSlash(rel)
			}
		}
		return p
	}
	return path.Join(x.Module, filepath.ToSlash(p))
}

func evalLinks(p string) string {
	if q, err := filepath.EvalSymlinks(p); err == nil {
		return q
	}
	return p
}

// loc is file for "<file>:<line>:<column>".
func (x *XmodSpec) loc(bench, unit, s string) string {
	if m := locRe.FindStringSubmatch(s); m != nil {
		return x.file(bench, unit, m[1]) + ":" + m[2]
	}
	return s
}

// normalizeJSON rewrites the "file" of every place of the output of rivus analyze.
func (x *XmodSpec) normalizeJSON(bench, unit string, b []byte) ([]byte, error) {
	if x == nil {
		return b, nil
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, fmt.Errorf("rivus analyze: %w", err)
	}
	var walk func(v any)
	walk = func(v any) {
		switch t := v.(type) {
		case map[string]any:
			for k, e := range t {
				if s, ok := e.(string); ok && k == "file" {
					t[k] = x.file(bench, unit, s)
					continue
				}
				walk(e)
			}
		case []any:
			for _, e := range t {
				walk(e)
			}
		}
	}
	walk(v)
	return json.Marshal(v)
}

// normalizeEdges rewrites the site and the declaration of the callee of every line of the output of rivus graph calls.
func (x *XmodSpec) normalizeEdges(bench, unit string, b []byte) ([]byte, error) {
	if x == nil {
		return b, nil
	}
	var out bytes.Buffer
	for n, line := range bytes.Split(b, []byte("\n")) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal(line, &m); err != nil {
			return nil, fmt.Errorf("rivus graph calls: line %d: %w", n+1, err)
		}
		if s, ok := m["site"].(string); ok {
			m["site"] = x.loc(bench, unit, s)
		}
		if c, ok := m["callee"].(map[string]any); ok {
			if s, ok := c["decl"].(string); ok {
				c["decl"] = x.loc(bench, unit, s)
			}
		}
		e, err := json.Marshal(m)
		if err != nil {
			return nil, err
		}
		out.Write(e)
		out.WriteByte('\n')
	}
	return out.Bytes(), nil
}

// xmodRoot is combos/<lang>/xmod of a checkout.
func xmodRoot(bench, lang string) string { return comboRoot(bench, lang, dirXmod) }

// xmodLang gives the Lang that runs rivus on the xmod fixtures of the language l (see comboLangDir).
func xmodLang(l Lang, bench, tmp string) (Lang, error) {
	switch l.Name {
	case "go":
		return goXmodLang(), nil
	case "dart":
		ws, err := dartXmodWorkspace(bench, tmp)
		if err != nil {
			return Lang{}, err
		}
		return dartXmodLang(ws), nil
	case "rust":
		ws, err := rustComboWorkspace(bench, tmp, dirXmod)
		if err != nil {
			return Lang{}, err
		}
		return rustXmodLang(ws), nil
	}
	return Lang{}, fmt.Errorf("combos/%s/xmod has a ground truth, and benchcmp does not know how to run its fixtures yet", l.Name)
}

func goXmodLang() Lang {
	dir := func(bench, unit string) string { return filepath.Join(xmodRoot(bench, "go"), "fixtures", unit) }
	return Lang{
		Name:     "go",
		Title:    "Go",
		Rules:    func(_, _ string) (string, error) { return goXmodRules, nil },
		RuleFile: goXmodRuleFile,
		Args:     func(bench, unit string) []string { return []string{"-C", filepath.Join(dir(bench, unit), "app")} },
		Source:   func(bench, unit string) (*Source, error) { return LoadSourceXmod(dir(bench, unit)) },
		Decl: func(bench, unit string) (func(Pos) Pos, error) {
			src, err := LoadSourceXmod(dir(bench, unit))
			if err != nil {
				return nil, err
			}
			return src.normalizeDecl, nil
		},
		Bodiless: func(bench, unit string) (func(Pos, string) bool, error) { return probedPlaces(dir(bench, unit), true) },
		Check:    func(string) error { return nil },
		Xmod:     &XmodSpec{Dir: dir, Module: "app"},
	}
}

// dartXmodLang: the Dart xmod fixtures are run from a copy in the workspace ws (dartXmodWorkspace), from the package app, with the directory of the fixture
// allowed as a place of dependencies (xmod_lib is a sibling package: its path dependency points out of the project).
func dartXmodLang(ws string) Lang {
	dir := func(_, unit string) string { return filepath.Join(ws, unit) }
	return Lang{
		Name:     "dart",
		Title:    "Dart",
		Rules:    func(_, _ string) (string, error) { return dartRules, nil },
		RuleFile: dartRuleFile,
		Args: func(bench, unit string) []string {
			args := []string{"-lang", "dart", "-allow-deps-under", filepath.Join(bench, "harness"), "-allow-deps-under", dir(bench, unit), "-C", filepath.Join(dir(bench, unit), "app")}
			if dartExtractor != "" {
				args = append(args, "-dart-extractor", dartExtractor)
			}
			return args
		},
		Decl: func(bench, unit string) (func(Pos) Pos, error) { return dartDeclPlace(dir(bench, unit)), nil },
		Bodiless: func(bench, unit string) (func(Pos, string) bool, error) {
			return probedPlaces(dir(bench, unit), false)
		},
		Check: func(bench string) error { return checkDart(bench, dartExtractor) },
		Xmod:  &XmodSpec{Dir: dir, Module: "app"},
	}
}

// dartXmodWorkspace copies combos/dart/xmod/fixtures into tmp/dart-xmod with the path of the runtime made absolute in the pubspec.yaml of both packages
// (they name it from the place that rivus-bench builds them in), and runs `dart pub get --offline` in every app (a few at a time). The checkout is not written.
func dartXmodWorkspace(bench, tmp string) (string, error) {
	ws := filepath.Join(tmp, "dart-xmod")
	rt, err := filepath.Abs(filepath.Join(bench, "harness", "rt", "dart"))
	if err != nil {
		return "", err
	}
	src := filepath.Join(xmodRoot(bench, "dart"), "fixtures")
	if err := copyTree(src, ws); err != nil {
		return "", err
	}
	const rel = "path: ../../../../../../harness/rt/dart"
	var apps []string
	for _, name := range []string{"app", "lib"} {
		ms, err := filepath.Glob(filepath.Join(ws, "*", name, "pubspec.yaml"))
		if err != nil {
			return "", err
		}
		for _, m := range ms {
			b, err := os.ReadFile(m)
			if err != nil {
				return "", err
			}
			if !strings.Contains(string(b), rel) {
				return "", fmt.Errorf("%s has no %q: the workspace of the Dart xmod fixtures cannot be made", m, rel)
			}
			if err := os.WriteFile(m, []byte(strings.Replace(string(b), rel, "path: "+rt, 1)), 0o644); err != nil {
				return "", err
			}
			if name == "app" {
				apps = append(apps, filepath.Dir(m))
			}
		}
	}
	if len(apps) == 0 {
		return "", fmt.Errorf("no app/pubspec.yaml in %s", src)
	}
	sort.Strings(apps)
	dart := dartCommand()
	errs := make([]error, len(apps))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)
	for i, d := range apps {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			cmd := exec.Command(dart[0], append(append([]string{}, dart[1:]...), "pub", "get", "--offline")...)
			cmd.Dir = d
			if out, err := cmd.CombinedOutput(); err != nil {
				errs[i] = fmt.Errorf("%s: `dart pub get --offline` in %s failed: %w: %s", dartNotRun, d, err, strings.TrimSpace(string(out)))
			}
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return "", err
		}
	}
	return ws, nil
}

// rustXmodLang: a Rust xmod fixture is a workspace of two crates (app, lib) at combos/rust/xmod/fixtures/<fixture>, run from a copy in the workspace ws
// (rustComboWorkspace: the manifest names the runtime from the place that rivus-bench builds the fixture in). rivus is run from the workspace root, and what
// it prints is already named below it. The rules are the ones of the context pkg: the app has the runtime as `mod rt`, and the lib reaches it through the
// crate rivus-bench-rt.
func rustXmodLang(ws string) Lang {
	dir := func(_, unit string) string { return filepath.Join(ws, "fixtures", "rust", unit) }
	l := rustComboLang(ws)
	l.Bodiless = func(bench, unit string) (func(Pos, string) bool, error) { return probedPlaces(dir(bench, unit), false) }
	l.Xmod = &XmodSpec{Dir: dir}
	return l
}

// xmodUnits are the directories of a fixture that a run analyses: the fixture itself, and the one of xwork.
func xmodUnits(fixture string) []string {
	return []string{fixture, fixture + xmodWorkSuffix}
}
