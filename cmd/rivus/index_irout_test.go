package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// irOutProject is a Dart directory whose "extractor" is a script that prints a stream of the IR kept in a file (made from a Go module by
// debug extract: the stream is the same form for every language), so that the test needs no Dart SDK.
func irOutProject(t *testing.T) (dir, stub, stream string) {
	t.Helper()
	gomod := t.TempDir()
	write(t, filepath.Join(gomod, "go.mod"), "module example.com/c\n\ngo 1.21\n")
	write(t, filepath.Join(gomod, "main.go"), "package main\n\nfunc a() { b() }\nfunc b() {}\nfunc main() { a() }\n")
	stream = filepath.Join(t.TempDir(), "stream.jsonl")
	if err := os.WriteFile(stream, runIn(t, binary, gomod, nil, "debug", "extract", "./..."), 0o644); err != nil {
		t.Fatal(err)
	}
	dir = t.TempDir()
	write(t, filepath.Join(dir, "pubspec.yaml"), "name: p\nenvironment:\n  sdk: ^3.0.0\n")
	write(t, filepath.Join(dir, "lib", "p.dart"), "void main() {}\n")
	stub = filepath.Join(t.TempDir(), "extractor.sh")
	write(t, stub, "#!/bin/sh\ncat "+stream+"\n")
	if err := os.Chmod(stub, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir, stub, stream
}

// index -ir-out keeps the stream of the extractor as it was written, and a run that reads it with -ir (no extractor) makes the same
// graph: the same call sites and edges.
func TestIndexIROutKeepsTheStream(t *testing.T) {
	t.Parallel()
	dir, stub, stream := irOutProject(t)
	tmp := t.TempDir()
	out := filepath.Join(tmp, "ir.jsonl")
	runIn(t, binary, dir, nil, "index", "-lang", "dart", "-dart-extractor", stub, "-db", filepath.Join(tmp, "a.db"), "-ir-out", out, "./...")
	got, _ := os.ReadFile(out)
	want, _ := os.ReadFile(stream)
	if len(want) == 0 || !bytes.Equal(got, want) {
		t.Fatalf("-ir-out holds %d bytes, the extractor wrote %d (they must be the same bytes)", len(got), len(want))
	}
	// the second run reads the file and has no extractor at all (a command that does not exist)
	runIn(t, binary, dir, nil, "index", "-ir", out, "-db", filepath.Join(tmp, "b.db"), "-lang", "dart", "-dart-extractor", "/nonexistent/extractor", "./...")
	a := runIn(t, binary, dir, nil, "graph", "calls", "-db", filepath.Join(tmp, "a.db"))
	b := runIn(t, binary, dir, nil, "graph", "calls", "-db", filepath.Join(tmp, "b.db"))
	if len(a) == 0 || !bytes.Equal(a, b) {
		t.Errorf("graph calls differ between the run with the extractor and the run from -ir:\n%s\n%s", a, b)
	}
	// again: made new, the same bytes
	runIn(t, binary, dir, nil, "index", "-lang", "dart", "-dart-extractor", stub, "-db", filepath.Join(tmp, "a.db"), "-ir-out", out, "./...")
	if again, _ := os.ReadFile(out); !bytes.Equal(again, want) {
		t.Error("a second run changed the file")
	}
}

// A failing extractor leaves no file, and a Go run (no extractor) is an error rather than a missing file.
func TestIndexIROutFailures(t *testing.T) {
	t.Parallel()
	dir, _, _ := irOutProject(t)
	tmp := t.TempDir()
	out := filepath.Join(tmp, "ir.jsonl")
	bad := filepath.Join(t.TempDir(), "bad.sh")
	write(t, bad, "#!/bin/sh\necho partial\nexit 1\n")
	if err := os.Chmod(bad, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(binary, "index", "-lang", "dart", "-dart-extractor", bad, "-db", filepath.Join(tmp, "a.db"), "-ir-out", out, "./...")
	cmd.Dir = dir
	if err := cmd.Run(); err == nil {
		t.Fatal("a failing extractor was not an error")
	}
	if _, err := os.Stat(out); err == nil {
		t.Error("the file of a failed extraction is left")
	}
	gomod := t.TempDir()
	write(t, filepath.Join(gomod, "go.mod"), "module example.com/c\n\ngo 1.21\n")
	write(t, filepath.Join(gomod, "main.go"), "package main\n\nfunc main() {}\n")
	cmd = exec.Command(binary, "index", "-db", filepath.Join(tmp, "g.db"), "-ir-out", out, "./...")
	cmd.Dir = gomod
	o, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(o), "no extractor ran") {
		t.Errorf("a Go run with -ir-out: err %v, output %s", err, o)
	}
}

// A run that fails before its extractor starts leaves no file of an earlier run; the file that -ir reads is not removed.
func TestIndexIROutRemovesTheFileOfAnEarlierRun(t *testing.T) {
	t.Parallel()
	dir, stub, stream := irOutProject(t)
	tmp := t.TempDir()
	out := filepath.Join(tmp, "ir.jsonl")
	runIn(t, binary, dir, nil, "index", "-lang", "dart", "-dart-extractor", stub, "-db", filepath.Join(tmp, "a.db"), "-ir-out", out, "./...")
	for range 2 {
		cmd := exec.Command(binary, "index", "-lang", "nosuch", "-db", filepath.Join(tmp, "a.db"), "-ir-out", out, "./...")
		cmd.Dir = dir
		if err := cmd.Run(); err == nil {
			t.Fatal("an unknown -lang was not an error")
		}
		if _, err := os.Stat(out); !os.IsNotExist(err) {
			t.Errorf("the file of the earlier run is left (stat: %v)", err)
		}
	}
	cmd := exec.Command(binary, "index", "-ir", stream, "-ir-out", stream, "-db", filepath.Join(tmp, "b.db"), "-lang", "dart", "./...")
	cmd.Dir = dir
	if o, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(o), "no extractor ran") {
		t.Errorf("-ir with -ir-out: err %v, output %s", err, o)
	}
	if _, err := os.Stat(stream); err != nil {
		t.Errorf("the file that -ir reads was removed: %v", err)
	}
}

// A language found by its marker whose extractor is missing is skipped under -lang auto: no stream is kept, so the run is the error of a run
// with no extractor, and the file is not left.
func TestIndexIROutSkippedLanguageKeepsNothing(t *testing.T) {
	t.Parallel()
	gomod := t.TempDir()
	write(t, filepath.Join(gomod, "go.mod"), "module example.com/c\n\ngo 1.21\n")
	write(t, filepath.Join(gomod, "main.go"), "package main\n\nfunc main() {}\n")
	write(t, filepath.Join(gomod, "pubspec.yaml"), "name: p\nenvironment:\n  sdk: ^3.0.0\n")
	write(t, filepath.Join(gomod, "lib", "p.dart"), "void main() {}\n")
	tmp := t.TempDir()
	out := filepath.Join(tmp, "ir.jsonl")
	cmd := exec.Command(binary, "index", "-dart-extractor", "/nonexistent/extractor", "-db", filepath.Join(tmp, "g.db"), "-ir-out", out, "./...")
	cmd.Dir = gomod
	o, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(o), "no extractor ran") {
		t.Errorf("err %v, output %s", err, o)
	}
	if _, err := os.Stat(out); err == nil {
		t.Error("a file is left for a skipped language")
	}
}
