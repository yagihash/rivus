package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// A macro_rules of another crate of the workspace with no attribute keeps its calls at the line of its own body (in the other crate's file):
// the program does not collapse it, unlike a macro of the same crate that says #[collapse_debuginfo(yes)] (see
// TestGraphCallsOfMacroRulesAreAtTheInvocationWhenTheMacroCollapsesItsDebugInfo). This is how the pinned nightly behaves; the default of
// -Zcollapse-macro-debuginfo can change it, and then this test says so.
func TestGraphCallsOfMacroRulesWithoutAttributeOfAnotherCrateStayAtTheMacroBody(t *testing.T) {
	t.Parallel()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, _ = filepath.Abs(bin)
	dir := t.TempDir()
	write(t, filepath.Join(dir, "Cargo.toml"), "[workspace]\nmembers = [\"lib\", \"app\"]\nresolver = \"2\"\n")
	write(t, filepath.Join(dir, "Cargo.lock"), "version = 4\n\n[[package]]\nname = \"app\"\nversion = \"0.1.0\"\ndependencies = [\n \"lib\",\n]\n\n[[package]]\nname = \"lib\"\nversion = \"0.1.0\"\n")
	write(t, filepath.Join(dir, "lib", "Cargo.toml"), "[package]\nname = \"lib\"\nversion = \"0.1.0\"\nedition = \"2021\"\n")
	write(t, filepath.Join(dir, "lib", "src", "lib.rs"), `pub fn step(n: i32) -> i32 {
    n
}

#[macro_export]
macro_rules! plain {
    ($a:expr) => {
        $crate::step($a)
    };
}
`)
	write(t, filepath.Join(dir, "app", "Cargo.toml"), "[package]\nname = \"app\"\nversion = \"0.1.0\"\nedition = \"2021\"\n\n[dependencies]\nlib = { path = \"../lib\" }\n")
	write(t, filepath.Join(dir, "app", "src", "main.rs"), `fn main() {
    let _ = lib::plain!(1);
    let _ = lib::plain!(2);
}
`)
	stream, err := exec.Command(bin, dir).Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v", err)
	}
	irFile := filepath.Join(dir, "p.jsonl")
	write(t, irFile, string(stream))
	db := filepath.Join(dir, "g.db")
	runIn(t, binary, dir, nil, "index", "-ir", irFile, "-no-project-rules", "-graph", db)
	out := runIn(t, binary, dir, nil, "graph", "calls", "-graph", db)
	got := map[string]bool{}
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		var l struct {
			Site   string `json:"site"`
			Caller string `json:"caller"`
			Callee *struct {
				ID string `json:"id"`
			} `json:"callee"`
		}
		if err := json.Unmarshal(sc.Bytes(), &l); err != nil {
			t.Fatal(err)
		}
		if l.Caller == "app::main" && l.Callee != nil && l.Callee.ID == "lib::step" {
			got[l.Site] = true
		}
	}
	if !got["lib/src/lib.rs:8:9"] {
		t.Errorf("no call of step at the body of the macro (lib/src/lib.rs:8:9); the calls of step in main: %v", got)
	}
	for _, site := range []string{"app/src/main.rs:2:13", "app/src/main.rs:3:13"} {
		if got[site] {
			t.Errorf("a call of step at the invocation %s: the macro of another crate is collapsed now: %v", site, got)
		}
	}
}
