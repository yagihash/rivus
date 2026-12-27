package main

import (
	_ "embed"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

//go:embed rules.rust.yaml.tmpl
var rustRulesTmpl string

// rustExtractor is the -rust-extractor of rivus (empty: what rivus finds by itself: $RIVUS_RUST_EXTRACTOR, then rivus-rust).
var rustExtractor string

func init() { RegisterLang(rustLang()) }

func rustLang() Lang {
	return Lang{
		Name:      "rust",
		Extractor: true,
		Title:     "Rust",
		Flags: func(fs *flag.FlagSet) {
			fs.StringVar(&rustExtractor, "rust-extractor", "", "the -rust-extractor of rivus, with -bench (default: what rivus finds: $RIVUS_RUST_EXTRACTOR, then rivus-rust)")
		},
		RuleFile: benchRuleFile,
		Rules: func(_, fixture string) (string, error) {
			return render("rules", rustRulesTmpl, struct{ Crate string }{rustCrate(fixture)})
		},
		Args: func(bench, fixture string) []string {
			args := []string{"-lang", "rust", "-C", filepath.Join(bench, "fixtures", "rust", fixture)}
			if rustExtractor != "" {
				args = append(args, "-rust-extractor", rustExtractor)
			}
			return args
		},
		Check: func(bench string) error { return checkRust(bench, rustExtractor) },
	}
}

// rustCrate is the name of the crate of a fixture: the name of its package (Cargo.toml: the name of the directory) with "-" written "_".
func rustCrate(fixture string) string { return strings.ReplaceAll(fixture, "-", "_") }

const rustNotRun = "The Rust analysis was not run (Rust: NOT RUN)"

// checkRust makes sure that the fixtures can be analysed: the fixtures, and the extractor of rivus. The extractor needs the toolchain it is pinned to and a
// way to run the build of the fixture (the sandbox of the system, or RIVUS_UNSAFE_HOST_EXEC=1 for the fixtures of rivus-bench, which are trusted code);
// what is missing there is said by rivus on the first fixture. Anything missing here is an error that says Rust was not run.
func checkRust(bench, extractor string) error {
	dir := filepath.Join(bench, "fixtures", "rust")
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		return fmt.Errorf("%s: no fixtures/rust in %s", rustNotRun, bench)
	}
	cmd := extractor
	if cmd == "" {
		cmd = os.Getenv("RIVUS_RUST_EXTRACTOR")
	}
	if cmd == "" {
		cmd = "rivus-rust"
	}
	if f := strings.Fields(cmd); len(f) > 0 {
		if _, err := exec.LookPath(f[0]); err != nil {
			return fmt.Errorf("%s: no Rust extractor (%s is not found; -rust-extractor or RIVUS_RUST_EXTRACTOR)", rustNotRun, f[0])
		}
	}
	return nil
}
