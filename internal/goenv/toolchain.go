package goenv

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
)

// asked holds the directories that UseToolchainOf has asked about.
var asked struct {
	sync.Mutex
	dirs map[string]bool
}

// UseToolchainOf makes the toolchain that the go command switches to for the module of dir the "go" of rivus: its bin
// directory goes first on the PATH of rivus itself, not only on that of a child, because the go command of go/packages is
// looked up on the PATH of rivus. go/packages asks the go command for its release tags with GO111MODULE=off, with which
// the go command never switches, so a `go` on PATH that is older than the module's would answer for itself although it
// hands everything else to the newer one. This downloads nothing that the load would not: it asks in module mode, as the
// load does.
//
// It does nothing for an untrusted read, which keeps to the go command on PATH (GOTOOLCHAIN=local), and nothing when the
// go command cannot tell (the load then fails or reads by itself). One go command is run for each directory.
func (e Env) UseToolchainOf(ctx context.Context, dir string) {
	if e.Untrusted() {
		return
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return
	}
	asked.Lock()
	defer asked.Unlock()
	if asked.dirs[abs] {
		return
	}
	have, err := exec.LookPath("go")
	if err != nil {
		return
	}
	// -json: an empty GOROOT and a failure are told apart from a path
	cmd := e.Command(ctx, abs, "env", "-json", "GOROOT")
	// a GOROOT of the person's would be the answer, not the root of the go command that runs
	cmd.Env = with(cmd.Environ(), "GOROOT=")
	out, err := cmd.Output()
	if err != nil {
		return
	}
	var v struct{ GOROOT string }
	if json.Unmarshal(out, &v) != nil || !filepath.IsAbs(v.GOROOT) {
		return
	}
	if asked.dirs == nil {
		asked.dirs = map[string]bool{}
	}
	asked.dirs[abs] = true
	bin := filepath.Join(v.GOROOT, "bin")
	want, err := exec.LookPath(filepath.Join(bin, "go"))
	if err != nil || sameFile(have, want) {
		return
	}
	// a GOROOT of the person's is that of the `go` they put on PATH: the other one finds its own
	if os.Unsetenv("GOROOT") != nil {
		return
	}
	_ = os.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func sameFile(a, b string) bool {
	x, err := os.Stat(a)
	if err != nil {
		return false
	}
	y, err := os.Stat(b)
	return err == nil && os.SameFile(x, y)
}
