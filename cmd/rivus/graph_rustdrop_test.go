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

// The end of the life of a value runs the `Drop::drop` of the types that it holds: a struct drops its fields, a tuple and an array their
// elements, an enum the fields of its variants, a Box what it points to. The call graph draws the edge from the place where the value goes
// out of scope (the closing brace) to each of them, and from `drop(x)` to the impl of the type of `x`.
func TestGraphCallsOfDropGlueAndMemDrop(t *testing.T) {
	t.Parallel()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, _ = filepath.Abs(bin)
	dir := t.TempDir()
	write(t, filepath.Join(dir, "Cargo.toml"), "[package]\nname = \"dg\"\nversion = \"0.1.0\"\nedition = \"2021\"\n")
	write(t, filepath.Join(dir, "Cargo.lock"), "version = 4\n\n[[package]]\nname = \"dg\"\nversion = \"0.1.0\"\n")
	write(t, filepath.Join(dir, "src", "main.rs"), `struct D(i32);

impl Drop for D {
    fn drop(&mut self) {}
}

struct Pair {
    a: D,
    b: D,
}

fn pair() {
    let _p = Pair { a: D(1), b: D(2) };
}

fn tuple() {
    let _t = (D(1), 2);
}

fn array() {
    let _a = [D(1), D(2)];
}

fn option() {
    let mut s = None;
    if std::env::args().count() > 5 {
        s = Some(D(1));
    }
    let _ = &s;
}

fn boxed() {
    let _b = Box::new(D(1));
}

fn moved() {
    let b = D(1);
    drop(b);
}

fn main() {
    pair();
    tuple();
    array();
    option();
    boxed();
    moved();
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
	got := map[string]int{} // the function that holds the call -> the calls of the drop of D in it
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		var l struct {
			Caller string `json:"caller"`
			Callee *struct {
				ID string `json:"id"`
			} `json:"callee"`
		}
		if err := json.Unmarshal(sc.Bytes(), &l); err != nil {
			t.Fatal(err)
		}
		if l.Callee != nil && l.Callee.ID == "<dg::D as std::ops::Drop>::drop" {
			got[l.Caller]++
		}
	}
	for fn, n := range map[string]int{"dg::pair": 2, "dg::tuple": 1, "dg::array": 1, "dg::option": 1, "dg::boxed": 1, "dg::moved": 1} {
		if got[fn] < n {
			t.Errorf("%s calls the drop of D %d times, want at least %d; the calls: %v", fn, got[fn], n, got)
		}
	}
}
