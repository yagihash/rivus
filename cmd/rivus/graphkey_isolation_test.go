package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The settings of the isolation (-isolation-env, -isolation-read) change what the extraction reads (a cfg that RUSTFLAGS sets, a file that a build
// script reads), so an index made with other settings is not this one: they are in the key. The values of the variables can be secret (a token that a
// build script needs), and the key is written into the graph file: the name is kept, the value is its hash.
func TestIsolationSettingsAreInTheKey(t *testing.T) {
	plain := map[string]string{}
	isolationConfig(plain, nil, nil)
	if len(plain) != 0 {
		t.Errorf("an index made without them has the key that it had: %v", plain)
	}
	a, b, c := map[string]string{}, map[string]string{}, map[string]string{}
	isolationConfig(a, []string{"RUSTFLAGS=--cfg x"}, nil)
	isolationConfig(b, []string{"RUSTFLAGS=--cfg y"}, nil)
	isolationConfig(c, nil, []string{"/opt/data"})
	if len(a) == 0 || a["flags.isolation-env"] == b["flags.isolation-env"] {
		t.Errorf("another value is another key: %v %v", a, b)
	}
	if c["flags.isolation-read"] != "/opt/data" {
		t.Errorf("the path that may be read: %v", c)
	}
	if !strings.HasPrefix(a["flags.isolation-env"], "RUSTFLAGS=") {
		t.Errorf("the name is kept: %q", a["flags.isolation-env"])
	}
	if strings.Contains(a["flags.isolation-env"], "cfg x") {
		t.Errorf("the value is written into the key: %q", a["flags.isolation-env"])
	}
}

// The order and the repeats do not matter.
func TestIsolationSettingsOrderDoesNotMatter(t *testing.T) {
	a, b := map[string]string{}, map[string]string{}
	isolationConfig(a, []string{"A=1", "B=2", "A=1"}, []string{"/y", "/x"})
	isolationConfig(b, []string{"B=2", "A=1"}, []string{"/x", "/y", "/x"})
	for _, k := range []string{"flags.isolation-env", "flags.isolation-read"} {
		if a[k] != b[k] {
			t.Errorf("%s: %q and %q", k, a[k], b[k])
		}
	}
}

// Run on this machine, the extractor reads RIVUS_RUST_TARGET from the environment of rivus: another target is another key, the same target is the
// same key. Under the sandbox the environment is not passed, so the variable of the host is not in the key.
func TestRustTargetOfTheHostIsInTheKey(t *testing.T) {
	key := func(hostExec bool, v string) map[string]string {
		cfg := map[string]string{}
		rustTargetConfig(cfg, hostExec, v)
		return cfg
	}
	a, a2, b := key(true, "aarch64-apple-darwin"), key(true, "aarch64-apple-darwin"), key(true, "x86_64-pc-windows-msvc")
	if len(a) == 0 || a["env.rust-target"] != a2["env.rust-target"] || a["env.rust-target"] == b["env.rust-target"] {
		t.Errorf("target changes the key, same target does not: %v %v %v", a, a2, b)
	}
	if len(key(true, "")) != 0 || len(key(false, "aarch64-apple-darwin")) != 0 {
		t.Errorf("the default target, or the sandbox, leaves the key as it was")
	}
}

// Through keyCtx.compute: the target of the host (RIVUS_RUST_TARGET) is in the key of a Rust project run on this machine, and is not under the sandbox.
func TestRustTargetChangesTheComputedKey(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "Cargo.toml"), []byte("[package]\nname = \"x\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	hash := func(hostExec bool, target string) string {
		t.Setenv("RIVUS_RUST_TARGET", target)
		t.Setenv("RIVUS_UNSAFE_HOST_EXEC", "")
		o := withRun(analyzeOpts{dir: dir, lang: langRust, rustExtractor: exe, unsafeHostExec: hostExec})
		r, err := (&keyCtx{o: o, dir: dir}).compute()
		if err != nil {
			t.Fatal(err)
		}
		return r.Hash
	}
	a, a2, b, def := hash(true, "aarch64-apple-darwin"), hash(true, "aarch64-apple-darwin"), hash(true, "x86_64-pc-windows-msvc"), hash(true, "")
	if a != a2 || a == b || a == def {
		t.Errorf("another target is another key, the same target the same key: %s %s %s %s", a, a2, b, def)
	}
	if hash(false, "aarch64-apple-darwin") != hash(false, "") {
		t.Errorf("under the sandbox the variable of the host is not in the key")
	}
}
