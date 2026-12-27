package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The combos of Rust (rivus-bench v0.8.0): a crate per fixture, with the crate of the context pkg (ext/) below it.
var rustComboFiles = map[string]string{
	"fixture.rs":     "use crate::rt::{p, sink};\n\npub fn ctx_call_e(v: i64) {\n    let _a = p(\"fixture.rs:3:8 ctx_call_e\");\n    sink(v);\n}\n\nfn no_probe() {}\n",
	"carrier.rs":     "use crate::rt::{p, sink};\npub fn ctx_file_e(v: i64) {\n    let _a = p(\"carrier.rs:2:8 ctx_file_e\");\n    sink(v);\n}\n",
	"ext/src/lib.rs": "use rivus_bench_rt::rt::{p, sink};\npub fn ctx_pkg_e(v: i64) {\n    let _a = p(\"ext/src/lib.rs:2:8 ctx_pkg_e\");\n    sink(v);\n}\n",
}

func TestComboLangRust(t *testing.T) {
	bench := t.TempDir()
	writeFiles(t, bench, map[string]string{
		"combos/rust/truth/assert-eq.flow.jsonl":        "{}\n",
		"combos/rust/fixtures/assert-eq/Cargo.toml":     "[package]\nname = \"assert-eq\"\n[dependencies]\next = { path = \"ext\" }\nrivus-bench-rt = { path = \"../../../harness/rt/rust\" }\n",
		"combos/rust/fixtures/assert-eq/ext/Cargo.toml": "[dependencies]\nrivus-bench-rt = { path = \"../../../../harness/rt/rust\" }\n",
		"harness/rt/rust/Cargo.toml":                    "[package]\nname = \"rivus-bench-rt\"\n",
		"harness/rt/rust/src/rt.rs":                     "pub fn sink(v: i64) {}\n",
	})
	for rel, b := range rustComboFiles {
		writeFiles(t, bench, map[string]string{filepath.Join("combos/rust/fixtures/assert-eq", rel): b})
	}
	var locked []string
	defer func(f func(string) error) { rustLockfile = f }(rustLockfile)
	rustLockfile = func(dir string) error {
		locked = append(locked, dir)
		return os.WriteFile(filepath.Join(dir, "Cargo.lock"), []byte("lock\n"), 0o644)
	}
	tmp := t.TempDir()
	l, ok, err := comboLang(registry["rust"], bench, tmp)
	if err != nil || !ok {
		t.Fatalf("comboLang(rust): ok %v, err %v", ok, err)
	}
	fx := filepath.Join(tmp, "rust-combos", "fixtures", "rust", "assert-eq")
	args := l.Args(bench, "assert-eq")
	if i := slices.Index(args, "-C"); i < 0 || args[i+1] != fx || !slices.Contains(args, "rust") {
		t.Errorf("args %v", args)
	}
	// the copy is where the paths of the manifests lead: ../../../harness/rt/rust from the fixture, ../../../../ from ext/
	for _, rel := range []string{"../../../harness/rt/rust/src/rt.rs", "ext/../../../../harness/rt/rust/Cargo.toml", "ext/src/lib.rs", "Cargo.lock"} {
		if _, err := os.Stat(filepath.Join(fx, rel)); err != nil {
			t.Errorf("the workspace has no %s: %v", rel, err)
		}
	}
	if len(locked) != 1 || locked[0] != fx {
		t.Errorf("Cargo.lock made in %v", locked)
	}
	if _, err := os.Stat(filepath.Join(bench, "combos/rust/fixtures/assert-eq/Cargo.lock")); err == nil {
		t.Error("the checkout was written")
	}
	rules, err := l.Rules(bench, "assert-eq")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"function: assert_eq::rt::source", "function: assert_eq::rt::sink", "function: rivus_bench_rt::rt::sink", "function: assert_eq::rt::source_string", "function: assert_eq::rt::sink_string", "function: rivus_bench_rt::rt::sink_string"} {
		if !strings.Contains(rules, want) {
			t.Errorf("the rules have no %q:\n%s", want, rules)
		}
	}
	unprobed, err := l.Bodiless(bench, "assert-eq")
	if err != nil {
		t.Fatal(err)
	}
	if p, _ := parseLoc("ext/src/lib.rs:2:8"); unprobed(p, "") {
		t.Error("ctx_pkg_e of ext/ has a probe")
	}
	// a failed cargo is an error that says Rust was not run
	rustLockfile = func(string) error { return errors.New("no cargo") }
	if _, _, err := comboLang(registry["rust"], bench, t.TempDir()); err == nil {
		t.Error("a failed Cargo.lock is not an error")
	}
}

func TestProbedPlacesRust(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, rustComboFiles)
	unprobed, err := probedPlaces(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	for at, want := range map[string]bool{
		"fixture.rs:3:8":     false, // ctx_call_e has a probe
		"fixture.rs:8:4":     true,  // no_probe has none
		"carrier.rs:2:8":     false,
		"ext/src/lib.rs:2:8": false,
		"rt.rs:10:8":         false, // not a file of the fixture (the runtime)
	} {
		p, _ := parseLoc(at)
		if got := unprobed(p, ""); got != want {
			t.Errorf("unprobed(%s) = %v, want %v", at, got, want)
		}
	}
}
