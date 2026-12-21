package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus/internal/ir"
)

// Items that rustc prints by one path (the functions of the second and later `const _` of a module, the second static of one
// name in a function) are different items: the extractor keeps the disambiguator of each in its name, so that the bodies are all
// in the program and nothing is said of two versions of a crate.
func TestRustAnonConstItemsKeepTheirOwnBodies(t *testing.T) {
	t.Parallel()
	bin := os.Getenv("RIVUS_RUST")
	if bin == "" {
		skipOrFail(t, "RIVUS_RUST")
	}
	bin, _ = filepath.Abs(bin)
	root, _ := filepath.Abs("../../extractor/rust/test/anon_const")
	stream, err := exec.Command(bin, "--no-deps", root).Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v", err)
	}
	prog, err := ir.Read(bytes.NewReader(stream))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range prog.LoadErrors {
		if strings.Contains(e.Message, "two crates have a function of this name") {
			t.Errorf("a false clash of names: %+v", e)
		}
	}
	var checks, metas []string
	for _, f := range prog.Funcs {
		id := string(f.ID)
		if strings.Contains(id, "::_") && strings.HasSuffix(id, "::check") {
			checks = append(checks, id)
		}
		if strings.Contains(id, "::blocks::META") {
			metas = append(metas, id)
		}
	}
	if len(checks) != 2 || checks[0] == checks[1] {
		t.Errorf("the two functions of the two `const _` are %v, want two names", checks)
	}
	if len(metas) != 2 || metas[0] == metas[1] {
		t.Errorf("the two statics of a function are %v, want two names", metas)
	}
	// the first of a name keeps the name it had
	have := map[string]bool{}
	for _, f := range prog.Funcs {
		have[string(f.ID)] = true
	}
	if !have["anon_const::_::check"] || !have["anon_const::_#1::check"] {
		t.Errorf("want anon_const::_::check and anon_const::_#1::check among the functions, got %v", checks)
	}
	if !have["anon_const::blocks::META"] || !have["anon_const::blocks::META#1"] {
		t.Errorf("want anon_const::blocks::META and anon_const::blocks::META#1 among the functions, got %v", metas)
	}
}
