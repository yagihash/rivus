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

// Only a derive of std moves the call of the field's `fmt` to the derive (a proc-macro derive's code is the macro author's, and the extractor
// leaves it where it is; a proc-macro cannot be built in this test, so the std side is what is fixed here): the derive is `Debug` in a list.
func TestGraphCallsOfStdDeriveAmongOthersAreAtTheDerive(t *testing.T) {
	t.Parallel()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, _ = filepath.Abs(bin)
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
	stream, err := exec.Command(bin, dir).Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v", err)
	}
	irFile := filepath.Join(dir, "p.jsonl")
	write(t, irFile, string(stream))
	db := filepath.Join(dir, "g.db")
	runIn(t, binary, dir, nil, "index", "-ir", irFile, "-no-project-rules", "-graph", db)
	out := runIn(t, binary, dir, nil, "graph", "calls", "-graph", db)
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
