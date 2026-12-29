package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/report"
)

func untrustedTree(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	writeTree(t, dir, files)
	return dir
}

// fakeGo puts a "go" first in PATH that writes its arguments and its environment to a file of logDir, one for each run,
// and then runs the real one.
func fakeGo(t *testing.T) (logDir string) {
	t.Helper()
	real, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	bin, logDir := t.TempDir(), t.TempDir()
	script := "#!/bin/sh\nf=$(mktemp '" + logDir + "/run.XXXXXX')\n{ echo \"$*\"; env; } > \"$f\"\nexec '" + real + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return logDir
}

func TestUntrustedGivesEveryGoCommandTheSameEnvironment(t *testing.T) {
	dir := untrustedTree(t, map[string]string{
		"go.mod":     "module example.com/u\n\ngo 1.24\n",
		"main.go":    "package main\n\nimport \"example.com/u/lib\"\n\nfunc main() { lib.F() }\n",
		"lib/lib.go": "package lib\n\nfunc F() {}\n",
	})
	logDir := fakeGo(t)
	// what the person has set does not reach the go commands
	for name, v := range map[string]string{
		"GOFLAGS": "-tags=mine -mod=mod", "CGO_ENABLED": "1", "GOTOOLCHAIN": "auto", "GOWORK": filepath.Join(dir, "go.work"),
		"GOPROXY": "https://proxy.example.invalid,direct", "GOVCS": "*:all", "GOPACKAGESDRIVER": "/nonexistent",
	} {
		t.Setenv(name, v)
	}
	db := filepath.Join(t.TempDir(), "g.db")
	var out bytes.Buffer
	// -dep-depth and -own-packages-only each run go commands of their own; -db makes the key of the database
	for _, args := range [][]string{
		{"-untrusted", "-C", dir, "-dep-depth", "1", "-db", db},
		{"-untrusted", "-C", dir, "-own-packages-only"},
	} {
		if err := analyzeArgs(args, &out, flag.ContinueOnError, nil); err != nil {
			t.Fatal(err)
		}
	}
	// a load that fails for a newer Go asks the go on PATH which one it is
	newer := untrustedTree(t, map[string]string{"go.mod": "module example.com/n\n\ngo 1.99\n", "main.go": "package main\n\nfunc main() {}\n"})
	if err := analyzeArgs([]string{"-untrusted", "-C", newer}, &out, flag.ContinueOnError, nil); err == nil {
		t.Fatal("a module that asks for go 1.99 was read")
	}
	// a question about the database takes -untrusted from it
	if err := runGraphInfo([]string{"-db", db, "-C", dir}); err != nil {
		t.Fatal(err)
	}

	logs, err := filepath.Glob(filepath.Join(logDir, "run.*"))
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	releaseTags := false
	for _, f := range logs {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(string(b), "\n")
		argv, env := lines[0], lines[1:]
		kind := strings.Join(strings.Fields(argv)[:2], " ")
		seen[kind] = true
		releaseTags = releaseTags || strings.HasPrefix(argv, "list -e -f {{context.ReleaseTags}} ")
		want := []string{"CGO_ENABLED=0", "GOTOOLCHAIN=local", "GOFLAGS=-mod=readonly", "GOWORK=off", "GOVCS=*:off", "GOPACKAGESDRIVER=off"}
		// the one command that asks what GOPROXY is sees the person's
		if argv != "env -json GOPROXY GOOS GOARCH GOMOD" {
			want = append(want, "GOPROXY=https://proxy.example.invalid")
		}
		// the one command with cgo on, to see the directories that cgo off drops: it compiles nothing
		if strings.HasPrefix(argv, "list -e -find ") {
			want[0] = "CGO_ENABLED=1"
			want = append(want, "CC=false", "CXX=false")
		}
		for _, w := range want {
			if !slices.Contains(env, w) {
				name, _, _ := strings.Cut(w, "=")
				i := slices.IndexFunc(env, func(kv string) bool { return strings.HasPrefix(kv, name+"=") })
				got := "(unset)"
				if i >= 0 {
					got = env[i]
				}
				t.Errorf("go %s: %s, want %s", argv, got, w)
			}
		}
	}
	if !releaseTags {
		t.Error("the go on PATH was not asked for its release tags")
	}
	// go list of the load and of -dep-depth, go env of GOROOT and of the key
	for _, k := range []string{"list -e", "env GOROOT", "env -json"} {
		if !seen[k] {
			t.Errorf("no go %s was run; ran %v", k, seen)
		}
	}
}

func analyzeReport(t *testing.T, args ...string) (*report.Report, string, error) {
	t.Helper()
	var out bytes.Buffer
	err := analyzeArgs(args, &out, flag.ContinueOnError, nil)
	if out.Len() == 0 {
		return nil, "", err
	}
	rep := &report.Report{}
	if jerr := json.Unmarshal(out.Bytes(), rep); jerr != nil {
		t.Fatal(jerr)
	}
	return rep, out.String(), err
}

func TestUntrustedDoesNotReadTheProjectRules(t *testing.T) {
	dir := untrustedTree(t, map[string]string{
		"go.mod":                "module example.com/u\n\ngo 1.24\n",
		"main.go":               "package main\n\nfunc main() {}\n",
		".rivus/rules/bad.yaml": "not: [a rule file\n",
	})
	if _, _, err := analyzeReport(t, "-C", dir); err == nil {
		t.Fatal("without -untrusted the project's rule file is read, and it is not valid")
	}
	rep, _, err := analyzeReport(t, "-C", dir, "-untrusted")
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Summary.Untrusted {
		t.Error("summary.untrusted is not set")
	}
}

func TestSummaryUntrustedIsAbsentWithoutTheFlag(t *testing.T) {
	dir := untrustedTree(t, map[string]string{"go.mod": "module example.com/u\n\ngo 1.24\n", "main.go": "package main\n\nfunc main() {}\n"})
	_, out, err := analyzeReport(t, "-C", dir)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, `"untrusted"`) {
		t.Error("the output of a run without -untrusted names it")
	}
}

func TestUntrustedTellsTheCgoFilesAsUnread(t *testing.T) {
	dir := untrustedTree(t, map[string]string{
		"go.mod":  "module example.com/u\n\ngo 1.24\n",
		"main.go": "package main\n\nfunc main() {}\n",
		// a package with a file of Go alone beside the one that uses cgo, and one with cgo alone
		"mixed/a.go":      "package mixed\n\nfunc A() {}\n",
		"mixed/c.go":      "package mixed\n\nimport \"C\"\n\nfunc C1() {}\n\nfunc C2() {}\n",
		"mixed/tag.go":    "//go:build cgo\n\npackage mixed\n\nfunc Tagged() {}\n",
		"mixed/plain.go":  "//go:build !cgo\n\npackage mixed\n\nfunc Plain() {}\n",
		"mixed/other.go":  "//go:build ignore\n\npackage mixed\n\nimport \"C\"\n",
		"only/only.go":    "package only\n\nimport \"C\"\n\nfunc O() {}\n",
		"mixed/x_test.go": "//go:build cgo\n\npackage mixed\n",
	})
	rep, _, err := analyzeReport(t, "-C", dir, "-untrusted")
	if exitCode(err) != 4 {
		t.Fatalf("exit %d (%v), want 4: the result lacks code of the project", exitCode(err), err)
	}
	for _, want := range []string{"unread_package:example.com/u/mixed:cgo", "unread_package:example.com/u/only:cgo"} {
		if !slices.Contains(rep.Summary.IncompleteReasons, want) {
			t.Errorf("incomplete_reasons %v lacks %s", rep.Summary.IncompleteReasons, want)
		}
	}
	got := map[string]int{}
	for _, e := range rep.LoadErrors {
		if e.Unread && strings.Contains(e.Message, "cgo is off") {
			got[e.Package] = e.Functions
			if strings.Contains(e.Message, "other.go") || strings.Contains(e.Message, "_test.go") || strings.Contains(e.Message, "plain.go") {
				t.Errorf("a file that is not left out for cgo is told: %s", e.Message)
			}
		}
	}
	if got["example.com/u/mixed"] != 3 || got["example.com/u/only"] != 1 {
		t.Errorf("unread functions %v, want mixed 3 (c.go 2, tag.go 1) and only 1", got)
	}
}

func TestUntrustedIsRefusedInABatch(t *testing.T) {
	file := filepath.Join(t.TempDir(), "b.json")
	// a small module: what is loaded if the batch is not refused
	dir := untrustedTree(t, map[string]string{"go.mod": "module example.com/u\n\ngo 1.24\n", "main.go": "package main\n\nfunc main() {}\n"})
	body, err := json.Marshal(batchFile{Root: dir, Patterns: []string{"./..."}, Jobs: []batchJob{{Args: []string{"--untrusted", "-C", dir}, Output: filepath.Join(dir, "o.json")}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, body, 0o644); err != nil {
		t.Fatal(err)
	}
	logDir := fakeGo(t)
	err = analyzeArgs([]string{"-batch", file}, &bytes.Buffer{}, flag.ContinueOnError, nil)
	if err == nil || !strings.Contains(err.Error(), "-untrusted") {
		t.Fatalf("err = %v", err)
	}
	if ran, _ := os.ReadDir(logDir); len(ran) != 0 {
		t.Errorf("%d go commands ran before the batch was refused", len(ran))
	}
}

// vendored is a module whose dependency is in vendor/ alone: it is in no module cache, and no proxy has it.
func vendored(t *testing.T, pass string) string {
	t.Helper()
	return untrustedTree(t, map[string]string{
		"go.mod":                            "module example.com/v\n\ngo 1.24\n\nrequire example.invalid/dep v1.0.0\n",
		"main.go":                           "package main\n\nimport (\n\t\"net/http\"\n\t\"os/exec\"\n\n\t\"example.invalid/dep\"\n)\n\nfunc h(w http.ResponseWriter, r *http.Request) { exec.Command(dep.Pass(r.FormValue(\"x\"))).Run() }\n\nfunc main() { http.HandleFunc(\"/\", h) }\n",
		"vendor/modules.txt":                "# example.invalid/dep v1.0.0\n## explicit; go 1.24\nexample.invalid/dep\n",
		"vendor/example.invalid/dep/dep.go": "package dep\n\n" + pass + "\n",
	})
}

func TestUntrustedReadsVendorAsTheBuildDoes(t *testing.T) {
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOFLAGS", "")
	findings := func(dir string, args ...string) []string {
		rep, _, err := analyzeReport(t, append([]string{"-C", dir}, args...)...)
		if err != nil {
			t.Fatal(err)
		}
		if len(rep.LoadErrors) != 0 {
			t.Fatalf("load errors: %v", rep.LoadErrors)
		}
		var ids []string
		for _, f := range rep.Findings {
			ids = append(ids, f.ID)
		}
		return ids
	}
	// only what is in vendor/ differs
	passes := vendored(t, "func Pass(s string) string { return s }")
	drops := vendored(t, `func Pass(s string) string { return "ls" }`)
	for _, c := range []struct {
		dir  string
		want int
	}{{passes, 1}, {drops, 0}} {
		plain, untrusted := findings(c.dir), findings(c.dir, "-untrusted")
		if len(plain) != c.want || !slices.Equal(plain, untrusted) {
			t.Errorf("findings %v without the flag, %v with it, want %d", plain, untrusted, c.want)
		}
	}
}

func TestUntrustedTellsAVendorThatDoesNotFitGoMod(t *testing.T) {
	t.Setenv("GOPROXY", "off")
	dir := vendored(t, "func Pass(s string) string { return s }")
	writeTree(t, dir, map[string]string{"vendor/modules.txt": ""})
	_, _, err := analyzeReport(t, "-C", dir, "-untrusted")
	if err == nil || !strings.Contains(err.Error(), "inconsistent vendoring") {
		t.Errorf("err = %v, want the go command's inconsistent vendoring", err)
	}
}
