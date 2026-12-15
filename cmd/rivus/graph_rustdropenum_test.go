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

// The drop glue looks into a tuple, an `Option` and an enum of the crate too, but draws the edge of the drop only to the variants the value may
// hold where it is dropped: a value that was made as `None`, or moved out, has no payload to drop, and the drop that stands before an assignment
// over a `None` (and in a cleanup block) draws no edge.
func TestGraphCallsOfDropGlueOfEnumAndTuple(t *testing.T) {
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

enum E {
    One(D),
    Two(D, D),
}

fn tuple() {
    let _t = (D(1), D(2));
}

fn some() {
    let _o = Some(D(1));
}

fn none() {
    let _o: Option<D> = None;
}

fn variant() {
    let _e = E::Two(D(1), D(2));
    let _f = E::One(D(3));
}

fn replaced(c: bool) {
    let mut o = None;
    if c {
        o = Some(D(1));
    }
    let _ = &o;
}

fn moved() {
    let o = Some(D(1));
    let _p = o;
}

fn main() {
    tuple();
    some();
    none();
    variant();
    replaced(true);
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
	got := map[string]int{} // the function that holds the call -> its calls of the drop of D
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
	for fn, n := range map[string]int{"dg::tuple": 2, "dg::some": 1, "dg::none": 0, "dg::variant": 3, "dg::replaced": 1, "dg::moved": 1} {
		if got[fn] != n {
			t.Errorf("%s calls the drop of D %d times, want %d; the calls: %v", fn, got[fn], n, got)
		}
	}
}
