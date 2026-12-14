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
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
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

func TestManifestClosureKey(t *testing.T) {
	root := t.TempDir()
	write := func(rel, body string) {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("rt/Cargo.toml", "[package]\nname = \"rt\"\n")
	// [[bin]] and [lib] paths are source files, not crates: the key exists and does not depend on them
	write("bin/Cargo.toml", "[package]\nname = \"p\"\n[[bin]]\nname = \"p\"\npath = \"driver.rs\"\n[lib]\npath = \"src/x.rs\"\n")
	if manifestClosureKey(filepath.Join(root, "bin")) == "" {
		t.Error("a crate with [[bin]] path has no key")
	}
	// a path dependency is followed: its manifest is part of the key, and a missing one gives ""
	write("dep/Cargo.toml", "[package]\nname = \"d\"\n[dependencies]\nrt = { path = \"../rt\" }\n[[bin]]\npath = \"driver.rs\"\n")
	k1 := manifestClosureKey(filepath.Join(root, "dep"))
	if k1 == "" {
		t.Fatal("a crate with a path dependency has no key")
	}
	write("rt/Cargo.toml", "[package]\nname = \"rt2\"\n")
	if k2 := manifestClosureKey(filepath.Join(root, "dep")); k2 == k1 {
		t.Error("the key did not change with the manifest of the dependency")
	}
	write("sub/Cargo.toml", "[package]\nname = \"s\"\n[dependencies.rt]\npath = \"../gone\"\n")
	if k := manifestClosureKey(filepath.Join(root, "sub")); k != "" {
		t.Error("a missing path dependency should give an empty key")
	}
}

// the lock of a workspace holds its members: two roots that look the same but name different members must not share a key
func TestManifestClosureKeyFollowsWorkspaceMembers(t *testing.T) {
	root := t.TempDir()
	write := func(rel, body string) {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ws := "[workspace]\nmembers = [\n    \"app\",\n    \"lib\",\n]\nresolver = \"2\"\n"
	for _, f := range []string{"f1", "f2"} {
		write(f+"/Cargo.toml", ws)
		write(f+"/lib/Cargo.toml", "[package]\nname = \"lib\"\n")
	}
	write("f1/app/Cargo.toml", "[package]\nname = \"app1\"\n")
	write("f2/app/Cargo.toml", "[package]\nname = \"app2\"\n")
	k1, k2 := manifestClosureKey(filepath.Join(root, "f1")), manifestClosureKey(filepath.Join(root, "f2"))
	if k1 == "" || k2 == "" || k1 == k2 {
		t.Errorf("keys %q and %q: want two different non-empty keys", k1, k2)
	}
	write("g/Cargo.toml", "[workspace]\nmembers = [\"crates/*\"]\n")
	if k := manifestClosureKey(filepath.Join(root, "g")); k != "" {
		t.Error("a glob member should give an empty key")
	}
}
