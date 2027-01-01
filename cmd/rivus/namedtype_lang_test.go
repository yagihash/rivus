package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The programs of several languages are merged into one: what the Go code says of its named types has to stay with it.
func TestNamedPointerKeyWriteWithSecondLanguage(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "go.mod"), "module example.com/mix\n\ngo 1.27\n")
	write(t, filepath.Join(dir, "main.go"), `package main

import (
	"net/http"
	"os/exec"
)

type item struct {
	k int
	v string
}

type itemPtr *item

type hold struct{ p itemPtr }

func handle(w http.ResponseWriter, r *http.Request) {
	var a item
	a.k = 1
	a.v = r.FormValue("v")
	var es []item
	es = append(es, a)
	for i := range es {
		h := hold{itemPtr(&es[i])}
		h.p.k = 2
	}
	for _, e := range es {
		if e.k == 2 {
			_ = exec.Command(e.v).Run()
		}
	}
}

func main() { http.HandleFunc("/", handle) }
`)
	write(t, filepath.Join(dir, "Cargo.toml"), "[package]\nname = \"web\"\nversion = \"0.1.0\"\n")
	// the second language: an extractor that gives no code
	stream := filepath.Join(t.TempDir(), "empty.jsonl")
	write(t, stream, emptyIR(t))
	script := filepath.Join(t.TempDir(), "extractor.sh")
	write(t, script, "#!/bin/sh\ncat "+stream+"\n")
	if err := os.Chmod(script, 0o755); err != nil {
		t.Fatal(err)
	}
	out := runIn(t, binary, dir, []string{"RIVUS_UNSAFE_HOST_EXEC=1" /* a script of the test, not a project that is read */},
		"analyze", "-lang", "go,rust", "-rust-extractor", script, "-no-project-rules", "./...")
	if !strings.Contains(string(out), "command_injection") {
		t.Errorf("no finding:\n%s", out)
	}
}
