package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// copyCase puts a fixture of testdata into dir.
func copyCase(t *testing.T, dir, lang, name string) {
	t.Helper()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("..", "..", "testdata", lang, "cases", name))); err != nil {
		t.Fatal(err)
	}
}

// The files of a Dart project outside lib/ name their functions by URI, which holds the directory of the project: the
// same project in two places has no difference.
func TestDartDiffDoesNotDependOnTheDirectoryOfTheProject(t *testing.T) {
	t.Parallel()
	dart := os.Getenv("RIVUS_DART")
	if dart == "" {
		skipOrFail(t, "RIVUS_DART")
	}
	extractor, err := filepath.Abs(filepath.Join("..", "..", "extractor", "dart"))
	if err != nil {
		t.Fatal(err)
	}
	words := strings.Fields(dart)
	w := newWorkspace(t)
	result := func(name, dir string) string {
		t.Helper()
		copyCase(t, dir, "dart", "projectroot")
		get := exec.Command(words[0], append(slices.Clone(words[1:]), "pub", "get", "--offline")...)
		get.Dir = dir
		if out, err := get.CombinedOutput(); err != nil {
			t.Fatalf("pub get: %v\n%s", err, out)
		}
		cmd := exec.Command(binary, "analyze", "-lang", "dart", "-C", dir, "-no-builtin-rules", "-rules", filepath.Join(dir, "rules.yaml"), "-rules", filepath.Join(dir, "rules.rules.yaml"))
		cmd.Env = append(os.Environ(), "RIVUS_DART_EXTRACTOR="+dart+" run "+filepath.Join(extractor, "bin", "rivus_dart.dart"))
		out, err := cmd.Output()
		if err = notFailedIf(err, false); err != nil {
			t.Fatalf("analyze: %v", err)
		}
		path := w.out(name)
		if err := os.WriteFile(path, out, 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	d := w.diff(result("one.json", filepath.Join(t.TempDir(), "app")), result("two.json", filepath.Join(t.TempDir(), "another", "place", "app")))
	if d.Summary.Unchanged != 4 || len(d.Sinks) != 0 {
		t.Errorf("%+v %+v", d.Summary, d.Sinks)
	}
}

// Taking a check out of a Rust function is said as guarded_by, not as a change of the models.
func TestRustDiffNamesTheCheckThatIsGone(t *testing.T) {
	t.Parallel()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, err := filepath.Abs(bin)
	if err != nil {
		t.Fatal(err)
	}
	w := newWorkspace(t)
	result := func(name string, edit func(string) string) string {
		t.Helper()
		dir := t.TempDir()
		copyCase(t, dir, "rust", "guardedby")
		main := filepath.Join(dir, "src", "main.rs")
		src, err := os.ReadFile(main)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(main, []byte(edit(string(src))), 0o644); err != nil {
			t.Fatal(err)
		}
		args := []string{"analyze", "-lang", "rust", "-C", dir, "-no-builtin-rules", "-rules", filepath.Join(dir, "rules.yaml"), "-rules", filepath.Join(dir, "rules.rules.yaml"), "-no-project-rules", "-yes", "-rust-extractor", bin}
		if runtime.GOOS != "darwin" {
			args = append(args, "-unsafe-host-exec")
		}
		cmd := exec.Command(binary, args...)
		cmd.Env = append(os.Environ(), "RIVUS_RUST_EXTRACTOR="+bin)
		out, err := cmd.Output()
		if err = notFailedIf(err, false); err != nil {
			t.Fatalf("analyze: %v", err)
		}
		path := w.out(name)
		if err := os.WriteFile(path, out, 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	before := result("before.json", func(s string) string { return s })
	// the first check is the one of helper_g; the lines stay where they are
	after := result("after.json", func(s string) string {
		return strings.Replace(s, "if invalid(&t) {\n        return;\n    }", "if invalid(&t) {\n        ();\n    }", 1)
	})
	d := w.diff(before, after)
	var got [][]string
	for _, s := range d.Sinks {
		for _, c := range s.Changed {
			got = append(got, c.Differs)
		}
	}
	if d.Summary.Added+d.Summary.Removed != 0 || len(got) != 1 || !slices.Contains(got[0], "guarded_by") || slices.Contains(got[0], "models") {
		t.Errorf("%+v %v", d.Summary, got)
	}
}
