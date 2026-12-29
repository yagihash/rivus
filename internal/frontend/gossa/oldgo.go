package gossa

import (
	"context"
	"go/version"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"golang.org/x/mod/modfile"

	"github.com/yagihash/rivus/internal/goenv"
)

// The type check of go/packages takes the language of the packages that no go.mod speaks for (the standard library) from
// the `go` on PATH, which it asks with GO111MODULE=off: the toolchain that go.mod asks for is not switched to. A `go` that
// is older than the module's therefore leaves packages unread although `go build` passes: rivus puts the toolchain that
// the go command switches to first on its PATH (goenv.Env.UseToolchainOf), and names the Go that is too old where it
// cannot (GOTOOLCHAIN=local, -untrusted, a rivus that was built with an older Go).

// needsNewerGo matches what the type checker and the go command say of code that needs a newer Go.
var needsNewerGo = regexp.MustCompile(`requires (?:go(?: >= |)|newer Go version go)(1\.\d+)`)

// OldGo is a Go that is older than what the module of a directory asks for: that of the `go` on PATH, or the one that
// rivus was built with, whose type checker reads the code.
type OldGo struct {
	// Have and Need are versions as "go1.24". Have is the language of the `go` on PATH, or that of rivus (Built).
	Have, Need string
	// Built says that rivus is what is too old, not the `go` on PATH.
	Built bool
	// File is what asks for Need: go.mod or go.work.
	File string
}

// OldGoFor says whether the failures of a load of dir, told by messages, come from a Go that is older than the go.work (or
// go.mod) of dir asks for: the `go` on PATH, else the one that built rivus. env is the environment of that load. It runs
// `go` only when a message speaks of a newer Go.
func OldGoFor(dir string, env goenv.Env, messages []string) (OldGo, bool) {
	return oldGo(dir, env, messages, runtime.Version())
}

// oldGo is OldGoFor for a rivus that was built with the Go of the version built.
func oldGo(dir string, env goenv.Env, messages []string, built string) (OldGo, bool) {
	newest := ""
	for _, m := range messages {
		for _, s := range needsNewerGo.FindAllStringSubmatch(m, -1) {
			if v := "go" + s[1]; version.Compare(v, newest) > 0 {
				newest = v
			}
		}
	}
	if newest == "" {
		return OldGo{}, false
	}
	have := pathGoLanguage(dir, env)
	need, file := requiredGo(dir, env)
	older := func(than string) bool {
		return than != "" && version.Compare(newest, than) > 0 && version.Compare(version.Lang(need), than) > 0
	}
	if older(have) {
		return OldGo{Have: have, Need: need, File: file}, true
	}
	// "" for a Go that is not a release
	if built = version.Lang(built); older(built) {
		return OldGo{Have: built, Need: need, File: file, Built: true}, true
	}
	return OldGo{}, false
}

// pathGoLanguage asks the `go` on PATH for its newest release tag, with the question that go/packages asks it
// (golang.org/x/tools/internal/gocommand.GoVersion), so that the answer is the one the type check used. "" when it cannot
// tell.
func pathGoLanguage(dir string, env goenv.Env) string {
	cmd := env.Command(context.Background(), dir, "list", "-e", "-f", "{{context.ReleaseTags}}", "--", "unsafe")
	cmd.Env = append(cmd.Environ(), "GO111MODULE=off")
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	tags := strings.Fields(strings.Trim(strings.TrimSpace(string(out)), "[]"))
	if len(tags) == 0 || !version.IsValid(tags[len(tags)-1]) {
		return ""
	}
	return tags[len(tags)-1]
}

// requiredGo is the newest of the go and toolchain lines of the file that rules the build of dir, and the name of that file:
// the go.work (GOWORK, or the nearest one upwards; none for an untrusted read), else the nearest go.mod. ("", "") when
// there is none that says.
func requiredGo(dir string, env goenv.Env) (string, string) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", ""
	}
	work := os.Getenv("GOWORK")
	if env.Untrusted() {
		work = "off"
	}
	switch work {
	case "off":
		work = ""
	case "", "auto":
		work = nearest(dir, "go.work")
	}
	if work != "" {
		b, err := os.ReadFile(work)
		if err != nil {
			return "", ""
		}
		f, err := modfile.ParseWork(work, b, nil)
		if err != nil {
			return "", ""
		}
		return newestLine(f.Go, f.Toolchain), "go.work"
	}
	mod := nearest(dir, "go.mod")
	if mod == "" {
		return "", ""
	}
	b, err := os.ReadFile(mod)
	if err != nil {
		return "", ""
	}
	f, err := modfile.Parse(mod, b, nil)
	if err != nil {
		// a directive that this x/mod does not know: the lax parse still reads the go line
		if f, err = modfile.ParseLax(mod, b, nil); err != nil {
			return "", ""
		}
	}
	return newestLine(f.Go, f.Toolchain), "go.mod"
}

func newestLine(g *modfile.Go, t *modfile.Toolchain) string {
	out := ""
	if g != nil && version.IsValid("go"+g.Version) {
		out = "go" + g.Version
	}
	if t != nil && version.IsValid(t.Name) && version.Compare(t.Name, out) > 0 {
		out = t.Name
	}
	return out
}

// nearest is the file of that name in dir or the closest directory above it ("" when there is none).
func nearest(dir, name string) string {
	for {
		p := filepath.Join(dir, name)
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			return p
		}
		up := filepath.Dir(dir)
		if up == dir {
			return ""
		}
		dir = up
	}
}
