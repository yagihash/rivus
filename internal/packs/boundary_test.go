package packs

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func hasUnread(m *Manifest, lang, file string) bool {
	for _, u := range m.Unread {
		if u.Lang == lang && u.File == file && u.Reason == reasonOutside {
			return true
		}
	}
	return false
}

// A manifest that is a symlink out of the directory, or a member that leaves it, is noted and its content is not read.
func TestManifestBoundary(t *testing.T) {
	outside := t.TempDir()
	write(t, outside, "go.mod", "module x\n\nrequire example.com/outside v1\n")
	write(t, outside, "Cargo.toml", "[dependencies]\noutside_crate = \"1\"\n")
	write(t, outside, "pubspec.yaml", "dependencies:\n  outside_pkg: ^1\n")

	link := func(t *testing.T, dir, name, target string) {
		t.Helper()
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, p); err != nil {
			t.Fatal(err)
		}
	}
	cases := []struct {
		name  string
		setup func(t *testing.T, dir string)
		lang  string
		file  string
		lib   string
	}{
		{"go.mod symlink", func(t *testing.T, d string) { link(t, d, "go.mod", filepath.Join(outside, "go.mod")) }, "go", "go.mod", "example.com/outside"},
		{"Cargo.toml symlink", func(t *testing.T, d string) { link(t, d, "Cargo.toml", filepath.Join(outside, "Cargo.toml")) }, "rust", "Cargo.toml", "outside_crate"},
		{"pubspec.yaml symlink", func(t *testing.T, d string) { link(t, d, "pubspec.yaml", filepath.Join(outside, "pubspec.yaml")) }, "dart", "pubspec.yaml", "outside_pkg"},
		{"member Cargo.toml symlink", func(t *testing.T, d string) {
			write(t, d, "Cargo.toml", "[workspace]\nmembers = [\"a\"]\n")
			link(t, d, "a/Cargo.toml", filepath.Join(outside, "Cargo.toml"))
		}, "rust", filepath.Join("a", "Cargo.toml"), "outside_crate"},
		{"member with ..", func(t *testing.T, d string) {
			sub := filepath.Join(d, "ws")
			write(t, sub, "Cargo.toml", "[workspace]\nmembers = [\"../escape\"]\n")
			write(t, d, "escape/Cargo.toml", "[dependencies]\nescaped = \"1\"\n")
		}, "rust", "../escape", "escaped"},
		{"absolute member", func(t *testing.T, d string) {
			write(t, d, "Cargo.toml", "[workspace]\nmembers = [\""+outside+"\"]\n")
		}, "rust", outside, "outside_crate"},
		{"member glob symlink out", func(t *testing.T, d string) {
			write(t, d, "Cargo.toml", "[workspace]\nmembers = [\"crates/*\"]\n")
			link(t, d, "crates/evil", outside)
		}, "rust", filepath.Join("crates", "evil"), "outside_crate"},
		{"go.work use ..", func(t *testing.T, d string) {
			write(t, d, "go.work", "go 1.21\n\nuse ../elsewhere\n")
		}, "go", "../elsewhere", ""},
		{"go.work absolute use outside", func(t *testing.T, d string) {
			write(t, d, "go.work", "go 1.21\n\nuse "+outside+"\n")
		}, "go", outside, "example.com/outside"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			c.setup(t, dir)
			root := dir
			if c.name == "member with .." {
				root = filepath.Join(dir, "ws")
			}
			m := ReadManifest(root, nil)
			if !hasUnread(m, c.lang, c.file) {
				t.Fatalf("not noted: %+v", m.Unread)
			}
			if c.lib != "" && (m.Direct[c.lang][c.lib] || m.Wide[c.lang][c.lib]) {
				t.Fatalf("read a file outside: %v", m.Direct)
			}
		})
	}
}

// Select puts the notes of the manifest into deps_unread, once.
func TestSelectReportsManifestUnread(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "Cargo.toml", "[workspace]\nmembers = [\"../x\"]\n")
	sel, err := Select(testPacks(t), Request{Auto: true, Manifest: ReadManifest(dir, nil)})
	if err != nil {
		t.Fatal(err)
	}
	if sel.Summary == nil || len(sel.Summary.DepsUnread) != 1 || sel.Summary.DepsUnread[0].File != "../x" {
		t.Fatalf("%+v", sel.Summary)
	}
}

// A go.work that `use`s a directory by a different spelling of the same place (a symlinked parent, as /var and /private/var) is read.
func TestGoWorkUseThroughSymlinkedRoot(t *testing.T) {
	real := t.TempDir()
	write(t, real, "app/go.mod", "module example.com/app\n\nrequire github.com/gin-gonic/gin v1.9.1\n")
	alias := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(real, alias); err != nil {
		t.Fatal(err)
	}
	// dir is the alias, the use is written with the real path
	write(t, real, "go.work", "go 1.21\n\nuse "+filepath.Join(real, "app")+"\n")
	m := ReadManifest(alias, nil)
	if !m.Direct["go"]["github.com/gin-gonic/gin"] || len(m.Unread) != 0 {
		t.Fatalf("direct %v unread %+v", m.Direct, m.Unread)
	}
	// and the other way round
	write(t, real, "go.work", "go 1.21\n\nuse "+filepath.Join(alias, "app")+"\n")
	m = ReadManifest(real, nil)
	if !m.Direct["go"]["github.com/gin-gonic/gin"] || len(m.Unread) != 0 {
		t.Fatalf("direct %v unread %+v", m.Direct, m.Unread)
	}
}

// A member directory that a glob yields, with a control character in its name, is noted by readFile without it.
func TestUnreadMemberNameIsPrintable(t *testing.T) {
	d := t.TempDir()
	write(t, d, "Cargo.toml", "[workspace]\nmembers = [\"crates/*\"]\n")
	// Cargo.toml of the member is a directory: not a regular file
	if err := os.MkdirAll(filepath.Join(d, "crates", "ev\x1b[31mil", "Cargo.toml"), 0o755); err != nil {
		t.Fatal(err)
	}
	m := ReadManifest(d, nil)
	want := Unread{Lang: "rust", File: filepath.Join("crates", "ev[31mil", "Cargo.toml"), Reason: reasonNotRegular}
	if len(m.Unread) != 1 || m.Unread[0] != want {
		t.Fatalf("%+v", m.Unread)
	}
}

// unread drops control characters of a name.
func TestUnreadDropsControlCharacters(t *testing.T) {
	d := &Deps{}
	d.unread("go", "a\x1b[2Jb\n", reasonInvalid)
	if got := d.Unread[0].File; got != "a[2Jb" {
		t.Fatalf("%q", got)
	}
}

// go.work replace of a module of a loaded pack is said in deps_unread; one of another module is not.
func TestGoWorkReplaceOfPackModule(t *testing.T) {
	dir := readDirs(t, map[string]string{
		"go.work":    "go 1.21\n\nuse ./app\n\nreplace github.com/gin-gonic/gin => ./gin\n\nreplace (\n\texample.com/other v1.0.0 => ../o\n)\n",
		"app/go.mod": "module example.com/app\n",
	})
	sel, err := Select(testPacks(t), Request{Auto: true, Manifest: ReadManifest(dir, nil),
		Libraries: &Deps{ByLang: map[string]map[string][]string{"go": {"github.com/gin-gonic/gin": {"v1.9.1"}}}}})
	if err != nil {
		t.Fatal(err)
	}
	want := []Unread{{Lang: "go", Module: "github.com/gin-gonic/gin", Reason: reasonReplaced}}
	if !reflect.DeepEqual(sel.Summary.DepsUnread, want) {
		t.Fatalf("%+v", sel.Summary.DepsUnread)
	}
}

// A tab after `replace` (gofmt style for a one-line form) is read like a space, in a block too.
func TestWorkReplacedTabForms(t *testing.T) {
	dir := readDirs(t, map[string]string{
		"go.work": "go 1.21\n\nuse ./app\n\nreplace\texample.com/a => ./a\nreplace\t(\n\texample.com/b v1.0.0 => ../b\n)\nreplace example.com/c v1.2.0 => ./c\n",
	})
	got := ReadManifest(dir, nil).Replaced
	want := []string{"example.com/a", "example.com/b", "example.com/c"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%v", got)
	}
}

// The go command reads a "(" that follows replace, use or require with no space before it; so does the manifest.
func TestGoFilesBlockWithoutSpace(t *testing.T) {
	dir := readDirs(t, map[string]string{
		"go.work":    "go 1.21\n\nuse(\n\t./app\n)\nreplace(\n\texample.com/a => ./a\n)\n",
		"app/go.mod": "module example.com/app\n\nrequire(\n\texample.com/b v1.0.0\n)\n",
	})
	m := ReadManifest(dir, nil)
	if want := []string{"example.com/a"}; !reflect.DeepEqual(m.Replaced, want) {
		t.Errorf("replaced %v, want %v", m.Replaced, want)
	}
	if !m.Direct["go"]["example.com/b"] {
		t.Errorf("direct %v, want example.com/b", m.Direct["go"])
	}
}

// A go.work or go.mod that cannot be parsed is noted, not read as naming nothing.
func TestGoFilesThatCannotBeParsedAreNoted(t *testing.T) {
	dir := readDirs(t, map[string]string{"go.work": "replace (\n", "go.mod": "require (\n"})
	want := []Unread{{Lang: "go", File: "go.mod", Reason: reasonInvalid}, {Lang: "go", File: "go.work", Reason: reasonInvalid}}
	if got := ReadManifest(dir, nil).Unread; !reflect.DeepEqual(got, want) {
		t.Errorf("unread %+v, want %+v", got, want)
	}
}
