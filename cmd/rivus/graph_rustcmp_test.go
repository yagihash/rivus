package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The comparison operators and the macros of std that call the derived functions of the project draw the edge to them at the place the
// project writes it: `a != b` and `a > b` call the default `ne` and `gt` of std, whose bodies call the `eq` and `partial_cmp` of the
// impl (an implicit edge); `assert_eq!` and `dbg!` call `eq` and `fmt` from the body of the macro, a file of the toolchain, and the call
// is put at the invocation in the project.
func TestGraphCallsOfDerivedFunctionsThatOperatorsAndMacrosCall(t *testing.T) {
	t.Parallel()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, _ = filepath.Abs(bin)
	dir := t.TempDir()
	write(t, filepath.Join(dir, "Cargo.toml"), "[package]\nname = \"dc\"\nversion = \"0.1.0\"\nedition = \"2021\"\n")
	write(t, filepath.Join(dir, "Cargo.lock"), "version = 4\n\n[[package]]\nname = \"dc\"\nversion = \"0.1.0\"\n")
	write(t, filepath.Join(dir, "src", "main.rs"), `#[derive(Debug, PartialEq, PartialOrd)]
struct W(i32);

fn main() {
    let a = W(1);
    let b = W(2);
    let _ = a != b;
    let _ = a > b;
    assert_eq!(a, W(1));
    let c = dbg!(W(3));
    let _ = c;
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
	type line struct {
		Site   string `json:"site"`
		Caller string `json:"caller"`
		Callee *struct {
			Symbol string `json:"symbol"`
		} `json:"callee"`
		Implicit   bool   `json:"implicit"`
		Unresolved string `json:"unresolved"`
	}
	got := map[string]bool{}
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		var l line
		if err := json.Unmarshal(sc.Bytes(), &l); err != nil {
			t.Fatal(err)
		}
		if l.Caller != "dc::main" || l.Callee == nil {
			continue
		}
		short := l.Callee.Symbol[strings.LastIndex(l.Callee.Symbol, "::")+2:]
		if strings.HasPrefix(l.Callee.Symbol, "<dc::W as") {
			got[l.Site+" "+short+" implicit="+boolText(l.Implicit)] = true
		}
	}
	for _, want := range []string{
		"src/main.rs:7:13 eq implicit=true",          // != calls ne, which calls eq
		"src/main.rs:8:13 partial_cmp implicit=true", // > calls gt, which calls partial_cmp
		"src/main.rs:9:5 eq implicit=false",          // assert_eq! at its invocation
		"src/main.rs:9:5 fmt implicit=false",
		"src/main.rs:10:13 fmt implicit=false", // dbg! at its invocation
	} {
		if !got[want] {
			t.Errorf("no call %q; the calls of the derived functions: %v", want, got)
		}
	}
	for k := range got {
		if strings.HasPrefix(k, "/") {
			t.Errorf("a call at a file outside the project: %s", k)
		}
	}
}

func boolText(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
