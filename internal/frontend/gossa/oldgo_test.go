package gossa

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/yagihash/rivus/internal/goenv"
)

func TestRequiredGo(t *testing.T) {
	root := t.TempDir()
	write := func(name, body string) {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.work", "go 1.26\n\ntoolchain go1.28.1\n\nuse ./a\n")
	write("a/go.mod", "module a\n\ngo 1.22\n\ntoolchain go1.27.0\n")
	write("a/sub/x.go", "package sub\n")
	write("b/go.mod", "module b\n\ngo 1.27.2\n\ntoolchain default\n")
	write("c/go.mod", "module c\n\ngo 1.25\n\nnotyetknown x\n")
	for _, c := range []struct{ gowork, dir, need, file string }{
		{"", "a/sub", "go1.28.1", "go.work"},
		{"off", "a/sub", "go1.27.0", "go.mod"},
		{filepath.Join(root, "go.work"), "b", "go1.28.1", "go.work"},
		{"off", "b", "go1.27.2", "go.mod"},
		{"off", "c", "go1.25", "go.mod"},
		{"off", ".", "", ""},
	} {
		t.Setenv("GOWORK", c.gowork)
		if need, file := requiredGo(filepath.Join(root, c.dir), goenv.Env{}); need != c.need || file != c.file {
			t.Errorf("GOWORK=%q, %s: %q %q, want %q %q", c.gowork, c.dir, need, file, c.need, c.file)
		}
	}
	// an untrusted read follows no go.work, so none rules its build
	t.Setenv("GOWORK", filepath.Join(root, "go.work"))
	env, err := goenv.Untrusted(context.Background(), filepath.Join(root, "b"))
	if err != nil {
		t.Fatal(err)
	}
	if need, file := requiredGo(filepath.Join(root, "a/sub"), env); need != "go1.27.0" || file != "go.mod" {
		t.Errorf("untrusted: %q %q, want go1.27.0 go.mod", need, file)
	}
}
