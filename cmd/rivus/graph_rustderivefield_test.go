package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"path/filepath"
	"testing"
)

// `#[derive(Debug)]` calls the `fmt` of each field from the derived `fmt`: the call is at the derive (where the project writes the impl),
// not at the field, so that a program that ran the call finds the edge at the place it saw.
func TestGraphCallsOfDerivedDebugToFieldFmtAreAtTheDerive(t *testing.T) {
	t.Parallel()
	bin := rustBinary(t)
	dir := t.TempDir()
	write(t, filepath.Join(dir, "Cargo.toml"), "[package]\nname = \"dd\"\nversion = \"0.1.0\"\nedition = \"2021\"\n")
	write(t, filepath.Join(dir, "Cargo.lock"), "version = 4\n\n[[package]]\nname = \"dd\"\nversion = \"0.1.0\"\n")
	write(t, filepath.Join(dir, "src", "main.rs"), `struct Id(i32);
impl std::fmt::Debug for Id {
    fn fmt(&self, f: &mut std::fmt::Formatter) -> std::fmt::Result {
        f.write_str("Id")
    }
}

#[derive(Debug)]
struct Pair {
    a: Id,
    id: Id,
}

fn main() {
    let _ = format!("{:?}", Pair { a: Id(1), id: Id(2) });
}
`)
	out := rustGraphCalls(t, bin, dir)
	var sites []string
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		var l struct {
			Site   string `json:"site"`
			Caller string `json:"caller"`
			Callee *struct {
				Symbol string `json:"symbol"`
			} `json:"callee"`
		}
		if err := json.Unmarshal(sc.Bytes(), &l); err != nil {
			t.Fatal(err)
		}
		if l.Caller == "<dd::Pair as std::fmt::Debug>::fmt" && l.Callee != nil && l.Callee.Symbol == "<dd::Id as std::fmt::Debug>::fmt" {
			sites = append(sites, l.Site)
		}
	}
	if len(sites) == 0 {
		t.Fatal("no call from the derived fmt to the fmt of the field")
	}
	for _, s := range sites {
		if s != "src/main.rs:8:10" {
			t.Errorf("the call is at %s, not at the derive (src/main.rs:8:10)", s)
		}
	}
}
