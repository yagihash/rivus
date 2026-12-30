package gossa

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestTrimToolText(t *testing.T) {
	top := resolved(t.TempDir())
	dir := filepath.Join(top, "p")
	writeFiles(t, top, map[string]string{"p/main.go": "", "p/sub/a.h": "", "out/s.txt": "", "p/x": "", "p/x:1: error: /y": ""})
	if err := os.Symlink(filepath.Join(top, "out", "s.txt"), filepath.Join(dir, "link.h")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(top, "out"), filepath.Join(dir, "linkdir")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(top, "out", "s.txt"), filepath.Join(dir, "x:1: error: ", "z")); err != nil {
		t.Fatal(err)
	}
	f := projectFiles{roots: []string{dir}, bases: []string{dir}, packages: map[string]bool{"p": true}}
	for _, name := range []string{
		"../out/s.txt",
		filepath.Join(top, "out", "s.txt"),
		"link.h",
		"linkdir/s.txt",
		"linkdir/../out/s.txt",
		"sub/../../out/s.txt",
		"nowhere.h",
		"$WORK/b001/x.c",
		"x:1: error: /z",
	} {
		msg := "# p\nIn file included from ./main.go:3:\n" + name + ":1:1: error: unknown type name 'SECRET'\n    1 | SECRET\n      | ^\n1 error generated.\n"
		got := f.trim(msg)
		want := "# p\nIn file included from ./main.go:3:\n1 error generated.\n[3 line(s) that are not about a file of the project are left out]"
		if got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
	for _, msg := range []string{
		// the project's own errors, as clang and gcc write them
		"# p\n./main.go:4:2: error: use of undeclared identifier 'y'\n    4 | y();\n      | ^\n1 error generated.",
		"# p\nIn file included from sub/a.h:1,\n                 from ./main.go:3:\n" + filepath.Join(dir, "sub", "a.h") + ":2:1: error: expected ';'\n    2 | int\ncompilation terminated.",
		"# p\nmain.go: In function 'f':\nmain.go:4:2: error: 'y' undeclared",
		// not from a tool
		"missing go.sum entry for module; to add it:\n\tgo mod download example.com/m",
		"main.go:3:2: undefined: y",
	} {
		if got := f.trim(msg); got != msg {
			t.Errorf("got %q, want it as it is: %q", got, msg)
		}
	}
	for msg, want := range map[string]string{
		// a package outside the project: its "./main.go" is not the project's
		"# example.com/dep\n./main.go:1:1: SECRET\n":                  "# example.com/dep\n[1 line(s) that are not about a file of the project are left out]",
		"# p\n# SECRET\nSECRET\n":                                     "# p\n# SECRET\n[1 line(s) that are not about a file of the project are left out]",
		"# p\ncc: SECRET\n# SECRET":                                   "# p\n[2 line(s) that are not about a file of the project are left out]",
		"err: exit status 1: stderr: # p\n../out/s.txt:1:1: SECRET\n": "err: exit status 1: stderr: # p\n[1 line(s) that are not about a file of the project are left out]",
		"go list failed to return CompiledGoFiles for \"p\".\n../out/s.txt:1:1: SECRET\nThis may indicate failure to perform cgo processing; try building at the command line.": "go list failed to return CompiledGoFiles for \"p\".\nThis may indicate failure to perform cgo processing; try building at the command line.\n[1 line(s) that are not about a file of the project are left out]",
	} {
		if got := f.trim(msg); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

// The C compiler quotes the lines of the file it cannot compile: the load keeps them for a file of the project only.
func TestLoadTrimsCompilerOutput(t *testing.T) {
	if out, err := exec.Command("go", "env", "CGO_ENABLED").Output(); err != nil || strings.TrimSpace(string(out)) != "1" {
		t.Skip("cgo is not enabled")
	}
	for _, c := range []struct {
		name, include string
		inProject     bool
		// session: the packages come from a load that several loads share
		session bool
	}{
		{"absolute", "OUT/m.txt", false, false},
		{"relative", "../out/m.txt", false, false},
		{"link", "link.h", false, false},
		{"inside", "own.h", true, false},
		{"session outside", "../out/m.txt", false, true},
		{"session inside", "own.h", true, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			top := resolved(t.TempDir())
			dir := filepath.Join(top, "p")
			include := strings.Replace(c.include, "OUT", filepath.Join(top, "out"), 1)
			writeFiles(t, top, map[string]string{
				"out/m.txt": "MARKER_LINE one two\n",
				"p/own.h":   "MARKER_LINE one two\n",
				"p/go.mod":  "module p\n\ngo 1.24\n",
				"p/main.go": "package main\n\n// #include \"" + include + "\"\nimport \"C\"\n\nfunc main() {}\n",
			})
			if err := os.Symlink(filepath.Join(top, "out", "m.txt"), filepath.Join(dir, "link.h")); err != nil {
				t.Fatal(err)
			}
			opts := Options{Deps: true}
			if c.session {
				var err error
				if opts.Session, err = NewSession(dir, []string{"./..."}, opts); err != nil {
					t.Fatal(err)
				}
				if sub, _ := opts.Session.under(dir, []string{"./..."}, opts); sub == nil {
					t.Fatal("the session does not hold the directory")
				}
			}
			p, err := Load(dir, []string{"./..."}, opts)
			if err != nil {
				t.Fatal(err)
			}
			var all strings.Builder
			unread := 0
			for _, e := range p.LoadErrors {
				all.WriteString(e.Message + "\n")
				if e.Unread {
					unread++
				}
			}
			got := all.String()
			if !strings.Contains(got, "main.go:3") && !strings.Contains(got, "own.h:1") {
				t.Fatalf("no place in the project (is there a C compiler?): %s", got)
			}
			if unread == 0 {
				t.Errorf("the package is not counted as unread: %s", got)
			}
			if has := strings.Contains(got, "MARKER_LINE"); has != c.inProject {
				t.Errorf("the line of the file is in the messages: %v, want %v: %s", has, c.inProject, got)
			}
		})
	}
}

// A load of a subdirectory of the module: the files of the module above it are the project's.
func TestLoadTrimKeepsModuleAbove(t *testing.T) {
	if out, err := exec.Command("go", "env", "CGO_ENABLED").Output(); err != nil || strings.TrimSpace(string(out)) != "1" {
		t.Skip("cgo is not enabled")
	}
	top := resolved(t.TempDir())
	writeFiles(t, top, map[string]string{
		"go.mod":      "module p\n\ngo 1.24\n",
		"own.h":       "MARKER_LINE one two\n",
		"sub/main.go": "package main\n\n// #include \"../own.h\"\nimport \"C\"\n\nfunc main() {}\n",
	})
	p, err := Load(filepath.Join(top, "sub"), []string{"./..."}, Options{Deps: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range p.LoadErrors {
		if strings.Contains(e.Message, "MARKER_LINE") {
			return
		}
	}
	t.Errorf("the lines of the module's own file are left out: %v", p.LoadErrors)
}

func TestWithin(t *testing.T) {
	root := filepath.FromSlash("/a/p")
	for path, want := range map[string]bool{"/a/p": true, "/a/p/x": true, "/a/p/..x": true, "/a/px": false, "/a": false, "/a/p/../q": false} {
		if got := Within(root, filepath.FromSlash(path)); got != want {
			t.Errorf("Within(%s, %s) = %v, want %v", root, path, got, want)
		}
	}
}
