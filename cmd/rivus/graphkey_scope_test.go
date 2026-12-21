package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/yagihash/rivus/internal/graphdb"
)

func TestPatternDir(t *testing.T) {
	for p, want := range map[string]string{"./...": ".", "...": ".", ".": ".", "./a/b/...": "a/b", "./a": "a"} {
		if d, ok := patternDir(p); !ok || d != want {
			t.Errorf("%q: %q %v, want %q", p, d, ok, want)
		}
	}
	for _, p := range []string{"std", "example.com/x/...", "../x/...", "./a/.../b", "/abs/...", "-tags=x", "./../x"} {
		if d, ok := patternDir(p); ok {
			t.Errorf("%q is not a path under the directory, got %q", p, d)
		}
	}
}

func keyFor(t *testing.T, dir string, lang string, patterns ...string) *keyResult {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	o := &analyzeOpts{dir: dir, lang: lang, rustExtractor: exe}
	r, err := (&keyCtx{o: o, dir: dir, patterns: patterns}).compute()
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func put(t *testing.T, dir, name string) {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(name), 0o644); err != nil {
		t.Fatal(err)
	}
}

// A Go key looks at the trees its patterns name: a file that is new in a tree of another language is not a change, one
// that is new in a package is, and the files that go into the key (the hashed ones) are the same in both.
func TestGoKeyListsOnlyWhatTheLoadCanRead(t *testing.T) {
	dir := t.TempDir()
	if resolved, err := filepath.EvalSymlinks(dir); err == nil {
		dir = resolved
	}
	for _, f := range []string{"go.mod", "go.sum", "pkg/a.go", "dart/lib/m.dart", "other/b.go"} {
		put(t, dir, f)
	}
	base := keyFor(t, dir, langGo, "./pkg/...")
	put(t, dir, "dart/lib/new.dart")
	put(t, dir, "other/new.go")
	if again := keyFor(t, dir, langGo, "./pkg/..."); again.Hash != base.Hash {
		t.Error("a new file outside the trees the load reads changed the key")
	}
	put(t, dir, "pkg/new.go")
	after := keyFor(t, dir, langGo, "./pkg/...")
	if after.Manifest == base.Manifest || after.Hash == base.Hash {
		t.Error("a new file in a package the load reads did not change the key")
	}
	if !reflect.DeepEqual(after.Files, base.Files) {
		t.Errorf("the hashed files changed: %v and %v", base.Files, after.Files)
	}
	// with a pattern that is not a path (an import path), the tree is listed whole
	if keyFor(t, dir, langGo, "std").Manifest == keyFor(t, dir, langGo, "./pkg/...").Manifest {
		t.Error("an import path as pattern lists the whole tree")
	}
}

func TestTreeScopeFollowsTheFilesTheLoadRead(t *testing.T) {
	k := &keyCtx{dir: "/p", patterns: []string{"./a/..."}}
	got := k.treeScope([]string{langGo}, []graphdb.Entry{{Abs: "/p/lib/x.go"}, {Abs: "/p/lib/y.go"}})
	want := []graphdb.Scope{{Dir: "/p/a", Deep: true}, {Dir: "/p/lib"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%v", got)
	}
	if k.treeScope([]string{langGo, langDart}, nil) != nil {
		t.Error("with another language the tree is listed whole")
	}
}

// The hash of a tree that is begun before the analysis gives the key that the hash made at the end gives, and a file written after the
// run began is an error.
func TestPreHashGivesTheSameKey(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if resolved, err := filepath.EvalSymlinks(dir); err == nil {
		dir = resolved
	}
	put(t, dir, "Cargo.toml")
	put(t, dir, "src/lib.rs")
	o := &analyzeOpts{dir: dir, lang: langRust, rustExtractor: exe}
	plain, err := (&keyCtx{o: o, dir: dir}).compute()
	if err != nil {
		t.Fatal(err)
	}
	pre := o.startPreHash(dir, "")
	if pre == nil {
		t.Fatal("a Rust project has its tree hashed beforehand")
	}
	early, err := (&keyCtx{o: o, dir: dir, pre: pre}).compute()
	if err != nil {
		t.Fatal(err)
	}
	if early.Hash != plain.Hash || !reflect.DeepEqual(early.Files, plain.Files) {
		t.Errorf("the key differs:\n%v\n%v", early.Files, plain.Files)
	}
	// the run began before the files were written: they changed while it ran
	_, err = (&keyCtx{o: o, dir: dir, pre: pre, since: time.Now().Add(-time.Hour)}).compute()
	if err == nil {
		t.Error("a file written after the run began is an error")
	}
	if (&analyzeOpts{dir: dir, lang: langGo}).startPreHash(dir, "") != nil {
		t.Error("Go has the files it read, and is not hashed beforehand")
	}
}
