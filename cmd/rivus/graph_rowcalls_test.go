package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// A library function whose model has a row of `calls` runs the function it is given: the graph has an implicit edge from the
// call of the library function (std::thread::spawn) to the closure, and the call does not say that it may run more. Before the
// edge, the call of the library function was where the graph stopped, and the closure had no caller.
func TestGraphEdgeFromTheLibraryCallToTheClosureOfItsRow(t *testing.T) {
	t.Parallel()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, _ = filepath.Abs(bin)
	dir := t.TempDir()
	write(t, filepath.Join(dir, "Cargo.toml"), "[package]\nname = \"rc\"\nversion = \"0.1.0\"\nedition = \"2021\"\n")
	write(t, filepath.Join(dir, "Cargo.lock"), "version = 4\n\n[[package]]\nname = \"rc\"\nversion = \"0.1.0\"\n")
	write(t, filepath.Join(dir, "src", "main.rs"), "fn work() {}\n\nfn main() {\n    let h = std::thread::spawn(|| {\n        work();\n    });\n    let _ = h.join();\n}\n")
	stream, err := exec.Command(bin, dir).Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v", err)
	}
	irFile := filepath.Join(dir, "p.jsonl")
	write(t, irFile, string(stream))
	db := filepath.Join(dir, "g.db")
	runIn(t, binary, dir, nil, "index", "-ir", irFile, "-no-project-rules", "-graph", db)
	q := graphQuery(t, dir, "callees", "-graph", db, "rc::main")
	found := false
	for _, e := range q.Edges {
		if e.Kind == "implicit" && e.From == "rc::main" && e.To == "rc::main::{closure#0}" {
			found = true
		}
	}
	if !found {
		t.Errorf("no implicit edge from the call of thread::spawn to its closure: %+v", q.Edges)
	}
	if len(q.Frontier) != 0 {
		t.Errorf("the call of thread::spawn names its closure, so it has no frontier: %+v", q.Frontier)
	}
}
