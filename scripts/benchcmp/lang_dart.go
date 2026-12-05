package main

import (
	_ "embed"
	"flag"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

//go:embed rules.dart.yaml.tmpl
var dartRulesTmpl string

// dartExtractor is the -dart-extractor of rivus (empty: what rivus finds by itself).
var dartExtractor string

func init() { RegisterLang(dartLang()) }

func dartLang() Lang {
	return Lang{
		Name:  "dart",
		Title: "Dart",
		Flags: func(fs *flag.FlagSet) {
			fs.StringVar(&dartExtractor, "dart-extractor", "", "the -dart-extractor of rivus, with -bench (default: what rivus finds: $RIVUS_DART_EXTRACTOR, then rivus-dart)")
		},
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
			if dartExtractor != "" {
				args = append(args, "-dart-extractor", dartExtractor)
			}
			return args
		},
		Check: func(bench string) error { return checkDart(bench, dartExtractor) },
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
