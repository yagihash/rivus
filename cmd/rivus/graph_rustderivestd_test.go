package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"path/filepath"
	"testing"
)

// Only a derive of std moves the call of the field's `fmt` to the derive (a proc-macro derive's code is the macro author's, and the extractor
// leaves it where it is, which graph_rustderiveproc_test.go fixes; the std side is what is fixed here): the derive is `Debug` in a list.
func TestGraphCallsOfStdDeriveAmongOthersAreAtTheDerive(t *testing.T) {
	t.Parallel()
	bin := rustBinary(t)
	dir := t.TempDir()
	write(t, filepath.Join(dir, "Cargo.toml"), "[package]\nname = \"dd\"\nversion = \"0.1.0\"\nedition = \"2021\"\n")
	write(t, filepath.Join(dir, "Cargo.lock"), "version = 4\n\n[[package]]\nname = \"dd\"\nversion = \"0.1.0\"\n")
	write(t, filepath.Join(dir, "src", "main.rs"), `#[derive(Clone)]
struct Id(i32);
impl std::fmt::Debug for Id {
    fn fmt(&self, f: &mut std::fmt::Formatter) -> std::fmt::Result {
        f.write_str("Id")
    }
}

#[derive(Clone, Debug)]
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
		if s != "src/main.rs:9:17" {
			t.Errorf("the call is at %s, not at the derive (src/main.rs:9:17)", s)
		}
	}
}
