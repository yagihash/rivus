package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/yagihash/rivus/internal/graphdb"
	"github.com/yagihash/rivus/internal/model"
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
	o := withRun(analyzeOpts{dir: dir, lang: lang, rustExtractor: exe})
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
	o := withRun(analyzeOpts{dir: dir, lang: langRust, rustExtractor: exe})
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
	if withRun(analyzeOpts{dir: dir, lang: langGo}).startPreHash(dir, "") != nil {
		t.Error("Go has the files it read, and is not hashed beforehand")
	}
}

// A directory that //go:embed names is embedded whole: a file that is new in a subdirectory that did not exist is a change of
// the key, and the check of the file made from the stored roots lists the same tree.
func TestGoKeyListsEmbeddedTreeDeep(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if resolved, err := filepath.EvalSymlinks(dir); err == nil {
		dir = resolved
	}
	for _, f := range []string{"go.mod", "pkg/a.go", "pkg/static/a.txt", "other/b.txt"} {
		put(t, dir, f)
	}
	if err := os.WriteFile(filepath.Join(dir, "pkg/a.go"), []byte("package pkg\n\nimport \"embed\"\n\n//go:embed static\nvar FS embed.FS\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/m\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	keyOf := func() *keyResult {
		o := withRun(analyzeOpts{dir: dir, lang: langGo})
		l, err := o.load([]string{"./pkg/..."}, true, &model.Rules{})
		if err != nil {
			t.Fatal(err)
		}
		r, err := (&keyCtx{o: o, dir: dir, patterns: []string{"./pkg/..."}, l: l}).compute()
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	base := keyOf()
	put(t, dir, "other/new.txt")
	if keyOf().Manifest != base.Manifest {
		t.Error("a new file outside the embedded tree changed the key")
	}
	put(t, dir, "pkg/static/deep/new.txt")
	if keyOf().Manifest == base.Manifest {
		t.Error("a new file in a new subdirectory of an embedded directory did not change the key")
	}
}

// The hash that was begun is given only to a file under the root it was begun for: an entry of the same name in another root is
// hashed again.
func TestPreHashTakesOnlyFilesUnderItsRoot(t *testing.T) {
	root, other := t.TempDir(), t.TempDir()
	if r, err := filepath.EvalSymlinks(root); err == nil {
		root = r
	}
	if r, err := filepath.EvalSymlinks(other); err == nil {
		other = r
	}
	put(t, root, "src/lib.rs")
	put(t, other, "src/lib.rs")
	p := &preHash{done: make(chan struct{}), root: root, recs: map[string]graphdb.FileRec{"src/lib.rs": {Path: "src/lib.rs", SHA256: "x"}}}
	close(p.done)
	have, rest, err := p.take([]graphdb.Entry{
		{Path: "src/lib.rs", Abs: filepath.Join(root, "src/lib.rs"), Kind: "tree"},
		{Path: "src/lib.rs", Abs: filepath.Join(other, "src/lib.rs"), Kind: "tree"},
	}, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if len(have) != 1 || len(rest) != 1 || rest[0].Abs != filepath.Join(other, "src/lib.rs") {
		t.Errorf("have %v, rest %v", have, rest)
	}
}

// What "//go:embed dir" does not embed (a name that begins with "." or "_") is not listed, so that it does not change the key; an
// all: pattern embeds it, in a subdirectory too.
func TestGoKeyEmbeddedHiddenFiles(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		pattern string
		changes bool
	}{{"static", false}, {"all:static", true}, {"all:static/sub", true}, {"static/sub", false}} {
		t.Run(tc.pattern, func(t *testing.T) {
			dir := t.TempDir()
			if resolved, err := filepath.EvalSymlinks(dir); err == nil {
				dir = resolved
			}
			for _, f := range []string{"go.mod", "cmd/main.go", "pkg/a.go", "pkg/static/sub/a.txt"} {
				put(t, dir, f)
			}
			src := "package pkg\n\nimport \"embed\"\n\n//go:embed " + tc.pattern + "\nvar FS embed.FS\n"
			if err := os.WriteFile(filepath.Join(dir, "pkg/a.go"), []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/m\n\ngo 1.22\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			// the package that embeds is a dependency: the tree of a package the patterns name is listed whole
			main := "package main\n\nimport _ \"example.com/m/pkg\"\n\nfunc main() {}\n"
			if err := os.WriteFile(filepath.Join(dir, "cmd/main.go"), []byte(main), 0o644); err != nil {
				t.Fatal(err)
			}
			manifest := func() string {
				o := withRun(analyzeOpts{dir: dir, lang: langGo})
				l, err := o.load([]string{"./cmd"}, true, &model.Rules{})
				if err != nil {
					t.Fatal(err)
				}
				r, err := (&keyCtx{o: o, dir: dir, patterns: []string{"./cmd"}, l: l}).compute()
				if err != nil {
					t.Fatal(err)
				}
				return r.Manifest
			}
			base := manifest()
			put(t, dir, "pkg/static/sub/new/.hidden")
			put(t, dir, "pkg/static/sub/new/_hidden")
			if got := manifest() != base; got != tc.changes {
				t.Errorf("new hidden files changed the key: %v, want %v", got, tc.changes)
			}
			put(t, dir, "pkg/static/sub/new/seen")
			if manifest() == base {
				t.Error("a new embedded file did not change the key")
			}
		})
	}
}
