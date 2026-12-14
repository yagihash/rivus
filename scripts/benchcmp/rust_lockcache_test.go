package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCachedRustLockfile(t *testing.T) {
	root := t.TempDir()
	write := func(rel, body string) {
		p := filepath.Join(root, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("rt/Cargo.toml", "[package]\nname = \"rt\"\n")
	write("a/Cargo.toml", "[dependencies]\nrt = { path = \"../rt\" }\n")
	write("b/Cargo.toml", "[dependencies]\nrt = { path = \"../rt\" }\n")
	write("c/Cargo.toml", "[package]\nname = \"c\"\n[dependencies]\nrt = { path = \"../rt\" }\n")
	calls := 0
	fake := func(dir string) error {
		calls++
		return os.WriteFile(filepath.Join(dir, "Cargo.lock"), []byte("lock of "+dir[len(root):]+"\n"), 0o644)
	}
	lockCache = map[string][]byte{}
	for _, d := range []string{"a", "b", "c"} {
		if err := cachedRustLockfile(filepath.Join(root, d), fake); err != nil {
			t.Fatal(err)
		}
	}
	// a and b have the same manifests: one cargo; c differs
	if calls != 2 {
		t.Errorf("cargo ran %d times, want 2", calls)
	}
	a, _ := os.ReadFile(filepath.Join(root, "a/Cargo.lock"))
	b, _ := os.ReadFile(filepath.Join(root, "b/Cargo.lock"))
	if string(a) != string(b) {
		t.Errorf("b's lock %q is not a copy of a's %q", b, a)
	}
}
