package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"text/template"
)

//go:embed rules.go.yaml.tmpl
var goRulesTmpl string

//go:embed rules.dart.yaml.tmpl
var dartRulesTmpl string

// modulePath is the module of rivus-bench (its go.mod is at the root of the checkout).
const modulePath = "github.com/yagihash/rivus-bench"

// Lang is what differs between the languages of rivus-bench: where the fixtures and the ground truth are, the rules, how rivus is run on a fixture.
type Lang struct {
	Name  string // the directory of fixtures/ and truth/: "go", "dart"
	Title string // the heading of the table
	// Rules gives the rule file for the fixture of the checkout at bench.
	Rules func(bench, fixture string) (string, error)
	// Args are the arguments of `rivus analyze` that are specific to the language, for the fixture.
	Args func(bench, fixture string) []string
	// Source reads the source of a fixture (call sites and callees: see Source). Nil for a language without it: only the lines are compared there.
	Source func(bench, fixture string) (*Source, error)
	// Check says whether this machine can analyse the language at all. An error is a language that was NOT run, not an empty table.
	Check func(bench string) error
}

// Langs gives the languages benchcmp knows. dartExtractor is the -dart-extractor of rivus (empty: what rivus finds by itself).
func Langs(dartExtractor string) []Lang {
	return []Lang{goLang(), dartLang(dartExtractor)}
}

// parseLangs reads a comma separated list of languages; the order of the list is the order of the tables.
func parseLangs(list, dartExtractor string) ([]Lang, error) {
	var out []Lang
	for _, name := range strings.Split(list, ",") {
		name = strings.TrimSpace(name)
		found := false
		for _, l := range Langs(dartExtractor) {
			if l.Name == name {
				for _, o := range out {
					if o.Name == name {
						return nil, fmt.Errorf("language %q is listed twice", name)
					}
				}
				out, found = append(out, l), true
			}
		}
		if !found {
			return nil, fmt.Errorf("unknown language %q (go, dart)", name)
		}
	}
	return out, nil
}

func render(name, tmpl string, data any) (string, error) {
	t, err := template.New(name).Parse(tmpl)
	if err != nil {
		return "", err
	}
	var b bytes.Buffer
	if err := t.Execute(&b, data); err != nil {
		return "", err
	}
	return b.String(), nil
}

func goLang() Lang {
	return Lang{
		Name:  "go",
		Title: "Go",
		Rules: func(_, fixture string) (string, error) {
			return render("rules", goRulesTmpl, struct{ Package string }{path.Join(modulePath, "fixtures/go", fixture)})
		},
		Args: func(bench, fixture string) []string {
			return []string{"-C", filepath.Join(bench, "fixtures", "go", fixture)}
		},
		Source: func(bench, fixture string) (*Source, error) {
			return LoadSource(filepath.Join(bench, "fixtures", "go", fixture))
		},
		Check: func(string) error { return nil },
	}
}

func dartLang(extractor string) Lang {
	return Lang{
		Name:  "dart",
		Title: "Dart",
		Rules: func(bench, _ string) (string, error) {
			rt, err := dartRT(bench)
			if err != nil {
				return "", err
			}
			return render("rules", dartRulesTmpl, struct{ RT string }{rt})
		},
		Args: func(bench, fixture string) []string {
			// the harness is a dependency of the fixture by a relative import, outside the places that rivus trusts without being told
			args := []string{"-lang", "dart", "-allow-deps-under", filepath.Join(bench, "harness"), "-C", filepath.Join(bench, "fixtures", "dart", fixture)}
			if extractor != "" {
				args = append(args, "-dart-extractor", extractor)
			}
			return args
		},
		Check: func(bench string) error { return checkDart(bench, extractor) },
	}
}

// dartRT gives the URL of rt.dart of the checkout, the name that rivus gives to its functions (the path with the links resolved).
func dartRT(bench string) (string, error) {
	p, err := filepath.Abs(filepath.Join(bench, "harness", "rt", "dart", "rt.dart"))
	if err != nil {
		return "", err
	}
	if p, err = filepath.EvalSymlinks(p); err != nil {
		return "", err
	}
	return (&url.URL{Scheme: "file", Path: p}).String(), nil
}

// dartCommand is the `dart` of this machine (RIVUS_DART as in the Makefile, else the one that PATH finds).
func dartCommand() []string {
	if f := strings.Fields(os.Getenv("RIVUS_DART")); len(f) > 0 {
		return f
	}
	return []string{"dart"}
}

const dartNotRun = "Dart の解析は実行していません (Dart: NOT RUN)"

// checkDart makes sure that the fixtures can be analysed: the Dart SDK, the extractor of rivus, and the packages of fixtures/dart (`dart pub get`,
// offline: the fixtures use the SDK only). Anything missing is an error that says Dart was not run; the table is never printed empty.
func checkDart(bench, extractor string) error {
	dir := filepath.Join(bench, "fixtures", "dart")
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		return fmt.Errorf("%s: no fixtures/dart in %s", dartNotRun, bench)
	}
	dart := dartCommand()
	if _, err := exec.LookPath(dart[0]); err != nil {
		return fmt.Errorf("%s: no Dart SDK (%s is not found; RIVUS_DART=<dart command>)", dartNotRun, dart[0])
	}
	if extractor == "" {
		extractor = os.Getenv("RIVUS_DART_EXTRACTOR")
	}
	if extractor == "" {
		extractor = "rivus-dart"
	}
	if f := strings.Fields(extractor); len(f) > 0 {
		if _, err := exec.LookPath(f[0]); err != nil {
			return fmt.Errorf("%s: no Dart extractor (%s is not found; -dart-extractor or RIVUS_DART_EXTRACTOR)", dartNotRun, f[0])
		}
	}
	if _, err := os.Stat(filepath.Join(dir, ".dart_tool", "package_config.json")); err != nil {
		args := append(append([]string{}, dart[1:]...), "pub", "get", "--offline")
		cmd := exec.Command(dart[0], args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("%s: `dart pub get --offline` in %s failed: %w: %s", dartNotRun, dir, err, strings.TrimSpace(string(out)))
		}
	}
	return nil
}
