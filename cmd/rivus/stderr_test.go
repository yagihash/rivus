package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"maps"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// What is written to os.Stderr directly does not go through sanitizeForTerminal, so every use of it is listed here: the writer that
// sanitizes, the standard error of the tools that a setup runs (rustup, cargo install, dart pub get: not of a project that is analysed) and of a
// test child. A flag set writes to os.Stderr unless it is told otherwise, and print, println and the log package do the same: they are listed too.
// Say anything else with sayf or to terminalStderr().
func TestStderrIsWrittenInTheListedPlacesOnly(t *testing.T) {
	want := map[string]int{
		"termsafe.go terminalStderr os.Stderr":   1,
		"termsafe.go newFlagSet flag.NewFlagSet": 1,
		"flagsides.go printSide flag.NewFlagSet": 1, // writes where the flag set of the command writes
		"lastguard.go guardStage os.Stderr":      1,
		"dartexe.go runSetupDart os.Stderr":      2,
		"setup.go runSetupRust os.Stderr":        6,
	}
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	fset := token.NewFileSet()
	parsed := 0
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, 0) // every build tag
		if err != nil {
			t.Fatal(err)
		}
		parsed++
		for _, imp := range f.Imports {
			if p, _ := strconv.Unquote(imp.Path.Value); p == "log" || p == "log/slog" {
				got[name+" imports "+p]++
			}
		}
		for _, d := range f.Decls {
			in := "(package)"
			if fn, ok := d.(*ast.FuncDecl); ok {
				in = fn.Name.Name
			}
			ast.Inspect(d, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.SelectorExpr:
					if x, ok := n.X.(*ast.Ident); ok {
						switch s := x.Name + "." + n.Sel.Name; s {
						case "os.Stderr", "flag.NewFlagSet", "flag.CommandLine":
							got[name+" "+in+" "+s]++
						}
					}
				case *ast.CallExpr:
					if id, ok := n.Fun.(*ast.Ident); ok && (id.Name == "print" || id.Name == "println") {
						got[name+" "+in+" "+id.Name]++
					}
				}
				return true
			})
		}
	}
	if parsed == 0 {
		t.Fatal("no file was read")
	}
	if !maps.Equal(got, want) {
		t.Errorf("the direct ways to the standard error changed; use sayf or terminalStderr()\n got: %v\nwant: %v", fmt.Sprint(got), fmt.Sprint(want))
	}
}

// standardErrorOf runs f and returns what it wrote on os.Stderr.
func standardErrorOf(t *testing.T, f func()) string {
	t.Helper()
	file, err := os.Create(filepath.Join(t.TempDir(), "stderr"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	old := os.Stderr
	os.Stderr = file
	defer func() { os.Stderr = old }()
	f()
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(file)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// The names of the files of a project and of its rule files are said on the standard error; no control character of them gets there.
func TestAnalyzeSaysHostileNamesSafely(t *testing.T) {
	dir := t.TempDir()
	rules := filepath.Join(dir, ".rivus", "rules")
	if err := os.MkdirAll(rules, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		filepath.Join(dir, "go.mod"):              "module example.com/m\n\ngo 1.27\n",
		filepath.Join(dir, "main.go"):             "package main\n\nfunc main() {}\n",
		filepath.Join(rules, "a"+hostile+".yaml"): "model: me/m\nlanguage: go\nentries: []\n",
	} {
		if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var runErr error
	got := standardErrorOf(t, func() {
		runErr = analyzeArgs([]string{"-C", dir, "./..."}, io.Discard, 0, nil)
		if runErr != nil {
			sayf("rivus: %v\n", runErr)
		}
	})
	if !strings.Contains(got, `a\x1b]0;owned\x07\x1b[2J name\u202e.yaml`) {
		t.Fatalf("the name of the rule file is not said (err %v): %q", runErr, got)
	}
	if strings.ContainsAny(got, "\x1b\x07\u202e") {
		t.Errorf("a control character reaches the terminal: %q", got)
	}
}

// A flag set says an unknown flag with the text of it.
func TestFlagSetMessageHasNoControlCharacter(t *testing.T) {
	got := standardErrorOf(t, func() {
		fs := newFlagSet("x", 0)
		_ = fs.Parse([]string{"-" + hostile})
	})
	if !strings.Contains(got, "flag provided but not defined") || strings.ContainsAny(got, "\x1b\x07\u202e") {
		t.Errorf("%q", got)
	}
}
