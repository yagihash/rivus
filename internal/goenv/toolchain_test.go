package goenv

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// goScript puts a "go" into dir that adds a line to log for each run and then does body.
func goScript(t *testing.T, dir, log, body string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\necho \"$* GOROOT=$GOROOT\" >> '" + log + "'\n" + body + "\n"
	if err := os.WriteFile(filepath.Join(dir, "go"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestUseToolchainOf(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in for go is a shell script")
	}
	root := t.TempDir()
	log := filepath.Join(t.TempDir(), "log")
	goScript(t, filepath.Join(root, "bin"), log, "")
	// an answer to that question only
	answer := func(goroot string) string {
		return `[ "$*" = "env -json GOROOT" ] && echo '{"GOROOT": "` + goroot + `"}'`
	}
	// left over from another install
	stale := t.TempDir()
	goScript(t, filepath.Join(stale, "bin"), log, "")
	for _, c := range []struct {
		name string
		// onPath is what the `go` on PATH does; "" puts the toolchain's own go on PATH
		onPath string
		// goroot is GOROOT in the environment ("": one that the stand-ins do not look at)
		goroot    string
		untrusted bool
		switched  bool
		runs      int
	}{
		{name: "another toolchain", onPath: answer(root), switched: true, runs: 1},
		{name: "its own toolchain", runs: 1},
		{name: "an untrusted read", onPath: answer(root), untrusted: true},
		// a failure is asked again: it is not an answer
		// the go command answers with a GOROOT that is set, not with its own root; its own is what counts
		{name: "a GOROOT of another toolchain", goroot: stale, runs: 1},
		{name: "a go that fails", onPath: answer(root) + "; exit 1", runs: 2},
		{name: "no JSON", onPath: "echo " + root, runs: 2},
		{name: "a relative GOROOT", onPath: answer("x"), runs: 2},
		{name: "a GOROOT without a go", onPath: answer(t.TempDir()), runs: 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			bin := filepath.Join(root, "bin")
			if c.onPath != "" {
				bin = t.TempDir()
				goScript(t, bin, log, c.onPath)
			} else {
				// the same file through a link is the same toolchain
				// as the go command answers: GOROOT when it is set and not empty, else its own root
				goScript(t, bin, log, `[ "$*" = "env -json GOROOT" ] && echo "{\"GOROOT\": \"${GOROOT:-`+root+`}\"}"`)
				link := t.TempDir()
				if err := os.Symlink(filepath.Join(bin, "go"), filepath.Join(link, "go")); err != nil {
					t.Fatal(err)
				}
				bin = link
			}
			path := bin + string(os.PathListSeparator) + "/usr/bin" + string(os.PathListSeparator) + "/bin"
			t.Setenv("PATH", path)
			set := c.goroot
			if set == "" {
				set = "/the/old/one"
			}
			t.Setenv("GOROOT", set)
			if err := os.WriteFile(log, nil, 0o644); err != nil {
				t.Fatal(err)
			}
			e := Env{}
			if c.untrusted {
				e.vars = os.Environ()
			}
			dir := t.TempDir()
			e.UseToolchainOf(context.Background(), dir)
			e.UseToolchainOf(context.Background(), dir)
			want, goroot := path, set
			if c.switched {
				want, goroot = filepath.Join(root, "bin")+string(os.PathListSeparator)+path, ""
			}
			if got := os.Getenv("PATH"); got != want {
				t.Errorf("PATH = %s, want %s", got, want)
			}
			if got := os.Getenv("GOROOT"); got != goroot {
				t.Errorf("GOROOT = %q, want %q", got, goroot)
			}
			b, err := os.ReadFile(log)
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Count(string(b), "\n"); got != c.runs {
				t.Errorf("%d runs of go, want %d:\n%s", got, c.runs, b)
			}
		})
	}
}

func TestUseToolchainOfRunsGoOnceForEachDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in for go is a shell script")
	}
	bin, log := t.TempDir(), filepath.Join(t.TempDir(), "log")
	goScript(t, bin, log, `echo '{"GOROOT": "/nonexistent"}'`)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+"/usr/bin"+string(os.PathListSeparator)+"/bin")
	t.Setenv("GOROOT", "")
	a, b := t.TempDir(), t.TempDir()
	for _, dir := range []string{a, b, a, b} {
		Env{}.UseToolchainOf(context.Background(), dir)
	}
	got, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(got), "\n"); n != 2 {
		t.Errorf("%d runs of go for 2 directories:\n%s", n, got)
	}
}
