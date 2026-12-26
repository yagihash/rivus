package packs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func replacementPack(dependencies, record, replaced string) fstest.MapFS {
	return fstest.MapFS{"p.yaml": {Data: []byte(`ruleset: rivus/go/x-replace@1
pack:
  name: x-replace
  lang: go
  dependencies: [` + dependencies + `]
body_replaced_packages:
  - package: ` + replaced + `
    reason: "the rows stand for x"
verified_versions:
  - package: ` + record + `
    versions: ">=1.0.0 <2.0.0"
    checked_with: v1.2.0
    checked: 2026-01-01
`)}}
}

// withType adds a declaration of a type to the pack of replacementPack.
func withType(fs fstest.MapFS, typ string) fstest.MapFS {
	fs["p.yaml"].Data = append(fs["p.yaml"].Data, "body_replaced_types:\n  - type: "+typ+"\n    reason: \"the rows stand for it\"\n"...)
	return fs
}

func TestReplacementPackIsRefusedAtLoad(t *testing.T) {
	for name, c := range map[string]struct {
		fs   fstest.MapFS
		want string
	}{
		"no record":                {replacementPack("example.com/x, example.com/y", "example.com/x", "example.com/x"), "no record in verified_versions"},
		"not of a dependency":      {replacementPack("example.com/x", "example.com/x", "example.com/z/..."), "not of a library"},
		"type not of a dependency": {withType(replacementPack("example.com/x", "example.com/x", "example.com/x"), "example.com/z.Options"), "body_replaced_types: example.com/z.Options is not of a library"},
		"type of a dependency":     {withType(replacementPack("example.com/x", "example.com/x", "example.com/x"), "example.com/x/sub.Options"), ""},
		"fine":                     {replacementPack("example.com/x", "example.com/x", "example.com/x/sub/..."), ""},
	} {
		_, err := LoadFS(c.fs)
		if (err == nil) != (c.want == "") || (err != nil && !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
	}
}

// Every version of every library that the pack would leave out must be a checked one.
func TestReplacementPackAppliesOnlyAtCheckedVersions(t *testing.T) {
	all, err := LoadFS(replacementPack("example.com/x", "example.com/x", "example.com/x/..."))
	if err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		modules map[string]string
		found   bool
		apply   bool
	}{
		"not used":                {modules: map[string]string{"example.com/other": "v1.0.0"}},
		"checked":                 {modules: map[string]string{"example.com/x": "v1.5.0"}, found: true, apply: true},
		"outside":                 {modules: map[string]string{"example.com/x": "v2.0.0"}, found: true},
		"unknown":                 {modules: map[string]string{"example.com/x": ""}, found: true},
		"a module under the tree": {modules: map[string]string{"example.com/x": "v1.5.0", "example.com/x/sub": "v1.5.0"}, found: true},
		"only one under the tree": {modules: map[string]string{"example.com/x/sub": "v1.5.0"}, found: true},
	} {
		b := &GoBuild{PackageModules: map[string]string{}, ModuleVersions: c.modules}
		for m := range c.modules {
			b.PackageModules[m] = m
		}
		got, err := Decide(all, "go", PresentGo(b), Request{Auto: true})
		if err != nil {
			t.Fatal(err)
		}
		d, found := got["go/x-replace"]
		if found != c.found || d.Apply != c.apply {
			t.Errorf("%s: found %v apply %v, want %v %v", name, found, d.Apply, c.found, c.apply)
		}
	}
}

// A module of its own that has a declared type or package is one of the libraries whose version is checked.
func TestReplacementPackChecksTheModuleOfADeclaration(t *testing.T) {
	for name, fs := range map[string]fstest.MapFS{
		"type":    withType(replacementPack("example.com/x", "example.com/x", "example.com/x"), "example.com/x/sub.Options"),
		"package": replacementPack("example.com/x", "example.com/x", "example.com/x/sub/inner"),
	} {
		all, err := LoadFS(fs)
		if err != nil {
			t.Fatal(err)
		}
		b := &GoBuild{
			PackageModules: map[string]string{"example.com/x": "example.com/x", "example.com/x/sub": "example.com/x/sub"},
			ModuleVersions: map[string]string{"example.com/x": "v1.5.0", "example.com/x/sub": "v0.0.1"},
		}
		got, err := Decide(all, "go", PresentGo(b), Request{Auto: true})
		if err != nil {
			t.Fatal(err)
		}
		if d := got["go/x-replace"]; d.Apply || len(d.Libraries) != 2 {
			t.Errorf("%s: %+v, want the module under the dependency to refuse the pack", name, d)
		}
	}
}

// A package of a lock file that does not come from a registry has no version.
func TestLockedVersions(t *testing.T) {
	dir := t.TempDir()
	lock := "packages:\n  a:\n    source: hosted\n    version: \"1.2.3\"\n  b:\n    source: path\n    version: \"1.0.0\"\n"
	if err := os.WriteFile(filepath.Join(dir, "pubspec.lock"), []byte(lock), 0o644); err != nil {
		t.Fatal(err)
	}
	got := Locked(dir, "dart").ByLang["dart"]
	if len(got["a"]) != 1 || got["a"][0] != "1.2.3" || len(got["b"]) != 1 || got["b"][0] != "" {
		t.Errorf("Locked = %v", got)
	}
}

// A pack that replaces bodies and has a source or a sink of its own is no replacement pack: it is chosen as every pack is, so a
// version that is not checked does not refuse it.
func TestPackWithSourcesOrSinksIsNoReplacementPack(t *testing.T) {
	for name, c := range map[string]struct {
		rows     string
		replaces bool
	}{
		"nothing of its own": {"", true},
		"a source":           {"sources:\n  - kind: param_type\n    type: \"*example.com/x.Context\"\n    labels: [user_input]\n", false},
		"a sink":             {"sinks:\n  - symbol: example.com/x.Run\n    category: command\n    args: [0]\n", false},
	} {
		fs := replacementPack("example.com/x", "example.com/x", "example.com/x")
		fs["p.yaml"].Data = append(fs["p.yaml"].Data, c.rows...)
		all, err := LoadFS(fs)
		if err != nil {
			t.Fatal(err)
		}
		deps := &Deps{}
		deps.add("go", "example.com/x", "v9.0.0")
		sel, err := Select(all, Request{Auto: true, Libraries: deps})
		if err != nil {
			t.Fatal(err)
		}
		if got := all[0].Replaces(); got != c.replaces || (len(sel.Sets) == 0) != c.replaces {
			t.Errorf("%s: replaces %v, loaded %d sets, want replaces %v", name, got, len(sel.Sets), c.replaces)
		}
	}
}
