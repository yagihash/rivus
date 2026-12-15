package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"testing"
)

// A call that a proc-macro derive wrote keeps the place its tokens have (the field's), and a call of a std derive is at the derive.
// testdata/rust-derive-proc is a workspace of a proc-macro crate (`#[derive(Describe)]`, whose calls carry the spans of the fields) and the crate that uses
// it next to `#[derive(Debug)]` of std. The proc-macro crate is built by the extractor's own cargo, with no dependency to fetch.
func TestGraphCallsOfProcMacroDeriveStayAndStdDeriveMoveToTheDerive(t *testing.T) {
	t.Parallel()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, err := filepath.Abs(bin)
	if err != nil {
		t.Fatal(err)
	}
	src, err := filepath.Abs(filepath.Join("..", "..", "testdata", "rust-derive-proc"))
	if err != nil {
		t.Fatal(err)
	}
	// a copy, so that the build leaves nothing in testdata
	dir := t.TempDir()
	for _, f := range []string{"Cargo.toml", "Cargo.lock", "derive/Cargo.toml", "derive/src/lib.rs", "app/Cargo.toml", "app/src/main.rs"} {
		b, err := os.ReadFile(filepath.Join(src, f))
		if err != nil {
			t.Fatal(err)
		}
		write(t, filepath.Join(dir, f), string(b))
	}
	stream, err := exec.Command(bin, dir).Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v", err)
	}
	irFile := filepath.Join(dir, "p.jsonl")
	write(t, irFile, string(stream))
	db := filepath.Join(dir, "g.db")
	runIn(t, binary, dir, nil, "index", "-ir", irFile, "-no-project-rules", "-graph", db)
	out := runIn(t, binary, dir, nil, "graph", "calls", "-graph", db)
	sites := map[string][]string{} // the symbol of the callee -> the sites of the calls from `describe` / the derived `fmt`
	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(nil, 64<<20)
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
		if l.Callee == nil {
			continue
		}
		switch {
		case l.Caller == "app::Pair::describe" && l.Callee.Symbol == "app::Id::name":
			sites["proc"] = append(sites["proc"], l.Site)
		case l.Caller == "<app::Wrap as std::fmt::Debug>::fmt" && l.Callee.Symbol == "<app::Id as std::fmt::Debug>::fmt":
			sites["std"] = append(sites["std"], l.Site)
		}
	}
	sort.Strings(sites["proc"])
	t.Logf("sites: %v", sites)
	// the fields are on lines 19 and 20 (`first: Id,` and `second: Id,`) and the derive of std is on line 23, column 10
	if got := sites["proc"]; len(got) != 2 || got[0] != "app/src/main.rs:19:5" || got[1] != "app/src/main.rs:20:5" {
		t.Errorf("the calls that the proc-macro derive wrote are at %v, want the two fields (app/src/main.rs:19:5, app/src/main.rs:20:5)", got)
	}
	if got := sites["std"]; len(got) == 0 {
		t.Error("no call from the derived Debug::fmt to the fmt of the field")
	} else {
		for _, s := range got {
			if s != "app/src/main.rs:23:10" {
				t.Errorf("the call of the std derive is at %s, not at the derive (app/src/main.rs:23:10)", s)
			}
		}
	}
}
