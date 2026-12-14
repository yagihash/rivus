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

// A macro_rules of the project that says #[collapse_debuginfo(yes)] makes its calls at the place it is invoked: the program says so (the debug
// information of the compiler), and the call graph draws the edge there, not at the line of the macro's body. A macro without the attribute keeps
// its calls at the lines of its own body.
func TestGraphCallsOfMacroRulesAreAtTheInvocationWhenTheMacroCollapsesItsDebugInfo(t *testing.T) {
	t.Parallel()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, _ = filepath.Abs(bin)
	dir := t.TempDir()
	write(t, filepath.Join(dir, "Cargo.toml"), "[package]\nname = \"mc\"\nversion = \"0.1.0\"\nedition = \"2021\"\n")
	write(t, filepath.Join(dir, "Cargo.lock"), "version = 4\n\n[[package]]\nname = \"mc\"\nversion = \"0.1.0\"\n")
	write(t, filepath.Join(dir, "src", "main.rs"), `fn step(n: i32) -> i32 {
    n
}

#[collapse_debuginfo(yes)]
macro_rules! collapsed {
    ($a:expr) => {
        step($a)
    };
}

macro_rules! plain {
    ($a:expr) => {
        step($a)
    };
}

fn main() {
    let _ = collapsed!(1);
    let _ = collapsed!(2);
    let _ = plain!(3);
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
		if l.Caller == "mc::main" && l.Callee != nil && l.Callee.ID == "mc::step" {
			got[l.Site] = true
		}
	}
	for _, want := range []string{"src/main.rs:19:13", "src/main.rs:20:13", "src/main.rs:14:9"} {
		if !got[want] {
			t.Errorf("no call of step at %s; the calls of step in main: %v", want, got)
		}
	}
	if got["src/main.rs:8:9"] {
		t.Errorf("a call of step at the body of the macro that collapses (line 8): %v", got)
	}
}
