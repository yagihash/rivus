package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The variants an enum may hold at a drop are a set of bits of one word. An enum with more variants than the word has bits, and an enum
// whose discriminants are negative, must still leave the edge of the drop of a payload that the `_` arm reaches: losing it is a silent miss.
func TestGraphCallsOfDropGlueOfWideAndNegativeEnum(t *testing.T) {
	t.Parallel()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, _ = filepath.Abs(bin)
	dir := t.TempDir()
	write(t, filepath.Join(dir, "Cargo.toml"), "[package]\nname = \"dg\"\nversion = \"0.1.0\"\nedition = \"2021\"\n")
	write(t, filepath.Join(dir, "Cargo.lock"), "version = 4\n\n[[package]]\nname = \"dg\"\nversion = \"0.1.0\"\n")
	var wide strings.Builder
	wide.WriteString("enum W {\n    First(D),\n")
	for i := 1; i <= 70; i++ {
		fmt.Fprintf(&wide, "    V%d,\n", i)
	}
	wide.WriteString("}\n")
	write(t, filepath.Join(dir, "src", "main.rs"), `struct D(i32);

impl Drop for D {
    fn drop(&mut self) {}
}

`+wide.String()+`
// the variant at a position past the bits of a word is moved out; the others, `+"`First`"+` with a payload among them, reach the end
fn wide(w: W) {
    match w {
        W::V65 => std::mem::forget(w),
        _ => {}
    }
}

#[repr(i8)]
enum N {
    Neg(D) = -2,
    Zero = 0,
    One = 1,
}

// `+"`Zero`"+` is moved out; `+"`Neg`"+`, whose discriminant is negative, reaches the end
fn neg(n: N) {
    match n {
        N::Zero => std::mem::forget(n),
        _ => {}
    }
}

// `+"`Neg`"+` is named in the arm, so the branch of the `+"`switchInt`"+` holds its negative value and must match the discriminant
fn neg_named(n: N) {
    match n {
        N::Neg(_) => {}
        _ => std::mem::forget(n),
    }
}

fn main() {
    wide(W::First(D(1)));
    neg(N::Neg(D(2)));
    neg_named(N::Neg(D(3)));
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
	got := map[string]int{}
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
	for _, fn := range []string{"dg::wide", "dg::neg", "dg::neg_named"} {
		if got[fn] != 1 {
			t.Errorf("%s calls the drop of D %d times, want 1; the calls: %v", fn, got[fn], got)
		}
	}
}
