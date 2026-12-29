// Package goenv is the environment of the go commands that rivus runs to read Go code. Every one of them (go list through
// go/packages, go env, go list of -dep-depth) takes its environment from an Env, so that what -untrusted sets cannot be
// missing from one of them.
package goenv

import (
	"context"
	"encoding/json"
	"fmt"
	"go/version"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"golang.org/x/mod/modfile"
)

// Env is what a go command is run with. The zero value is the environment of rivus.
type Env struct {
	vars         []string // nil: inherit
	goos, goarch string
}

// fixed are the variables of an untrusted read, whatever the person has set (in the environment or with "go env -w"):
// no C compiler or pkg-config runs, no other toolchain is downloaded or run, go.mod is not rewritten and the person's
// GOFLAGS do not apply, no go.work is followed, no version control program is run to fetch a module (also one that
// GONOPROXY or GOPRIVATE would fetch without the proxy), and no go/packages driver program is run.
var fixed = []string{
	"CGO_ENABLED=0",
	"GOTOOLCHAIN=local",
	// replaced by the -mod of the module once it is known (modFlag)
	"GOFLAGS=-mod=readonly",
	"GOWORK=off",
	"GOVCS=*:off",
	"GOPACKAGESDRIVER=off",
}

// Untrusted is the environment to read the code of dir, which is not trusted, with. GOPROXY is the person's without
// "direct", and -mod depends on the module of dir, so both are asked from the go command once.
func Untrusted(ctx context.Context, dir string) (Env, error) {
	e := Env{vars: with(os.Environ(), fixed...)}
	out, err := e.Command(ctx, dir, "env", "-json", "GOPROXY", "GOOS", "GOARCH", "GOMOD").Output()
	if err != nil {
		return Env{}, fmt.Errorf("go env: %w", err)
	}
	var v struct{ GOPROXY, GOOS, GOARCH, GOMOD string }
	if err := json.Unmarshal(out, &v); err != nil {
		return Env{}, fmt.Errorf("go env: %w", err)
	}
	e.vars = with(e.vars, "GOPROXY="+proxiesOnly(v.GOPROXY), "GOFLAGS="+modFlag(v.GOMOD))
	e.goos, e.goarch = v.GOOS, v.GOARCH
	return e, nil
}

// modFlag is the -mod that the go command chooses by itself for the module of the go.mod file gomod (it has to be
// given, or the GOFLAGS of "go env -w" would apply): vendor/ is read, as the build compiles it, when go.mod says go 1.14
// or later and vendor/modules.txt is there, unless "go work vendor" made it, which is only for the workspace (that an
// untrusted read does not follow). Neither value rewrites go.mod; vendor fetches nothing. gomod is "" or os.DevNull when
// there is no module.
func modFlag(gomod string) string {
	const readonly = "-mod=readonly"
	if gomod == "" || gomod == os.DevNull {
		return readonly
	}
	list, err := os.ReadFile(filepath.Join(filepath.Dir(gomod), "vendor", "modules.txt"))
	if err != nil || ofWorkspace(list) {
		return readonly
	}
	// a go.mod that cannot be read or parsed is for the load to tell
	data, err := os.ReadFile(gomod)
	if err != nil {
		return readonly
	}
	f, err := modfile.ParseLax(gomod, data, nil)
	if err != nil || f.Go == nil || version.Compare("go"+f.Go.Version, "go1.14") < 0 {
		return readonly
	}
	return "-mod=vendor"
}

// ofWorkspace says whether the vendor/modules.txt list is of a workspace, as the go command reads its first line.
func ofWorkspace(list []byte) bool {
	line, _, _ := strings.Cut(string(list), "\n")
	annotations, ok := strings.CutPrefix(line, "## ")
	if !ok {
		return false
	}
	for _, a := range strings.Split(annotations, ";") {
		if strings.TrimSpace(a) == "workspace" {
			return true
		}
	}
	return false
}

// with is env with the variables of set in place of the ones of the same name.
func with(env []string, set ...string) []string {
	names := map[string]bool{}
	for _, kv := range set {
		n, _, _ := strings.Cut(kv, "=")
		names[n] = true
	}
	out := make([]string, 0, len(env)+len(set))
	for _, kv := range env {
		if n, _, _ := strings.Cut(kv, "="); !names[n] {
			out = append(out, kv)
		}
	}
	return append(out, set...)
}

// proxiesOnly is a GOPROXY list without "direct"; "off" when nothing else is left. Each entry that stays keeps the
// separator that followed it ("," or "|", which say when the next one is tried).
func proxiesOnly(list string) string {
	var out, sep string
	for list != "" {
		entry, next, rest := list, "", ""
		if i := strings.IndexAny(list, ",|"); i >= 0 {
			entry, next, rest = list[:i], list[i:i+1], list[i+1:]
		}
		list = rest
		if entry = strings.TrimSpace(entry); entry == "" || entry == "direct" {
			continue
		}
		out += sep + entry
		sep = next
	}
	if out == "" {
		return "off"
	}
	return out
}

// Untrusted says whether e is the environment of an untrusted read.
func (e Env) Untrusted() bool { return e.vars != nil }

// Platform is the GOOS and GOARCH of an untrusted read.
func (e Env) Platform() (goos, goarch string) { return e.goos, e.goarch }

// Environ is the Env field of a child process (nil: that of rivus).
func (e Env) Environ() []string { return e.vars }

// ListWithCgo is "go list -e -find args" with cgo on, the one command of an untrusted read that has it: with cgo off a
// pattern such as ./... does not match a directory whose files all use cgo. -find compiles nothing, and the C compilers
// are set to a program that does nothing all the same.
func (e Env) ListWithCgo(ctx context.Context, dir string, args ...string) *exec.Cmd {
	e.vars = with(e.vars, "CGO_ENABLED=1", "CC=false", "CXX=false")
	return e.Command(ctx, dir, append([]string{"list", "-e", "-find"}, args...)...)
}

// Command is "go args" run in dir.
func (e Env) Command(ctx context.Context, dir string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = dir
	if e.vars != nil {
		cmd.Env = append([]string(nil), e.vars...)
		// exec adds PWD by itself only when Env is nil
		if dir != "" {
			cmd.Env = with(cmd.Env, "PWD="+dir)
		}
	}
	return cmd
}
