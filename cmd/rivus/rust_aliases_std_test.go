package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// `aliases.rs` leaves the items of the standard library without an alias (they keep the name rustc prints), and `proc_macro` and `test`
// count as std there. A crate that re-exports an item of each says an alias for its own item only: the output is the same as if those
// two were not std crates, because they hold no public item that a path could rename.
func TestRustAliasesLeaveProcMacroAndTestAsStd(t *testing.T) {
	t.Parallel()
	bin := rustBinary(t)
	dir := t.TempDir()
	write(t, filepath.Join(dir, "Cargo.toml"), "[workspace]\nmembers = [\"lib1\"]\nresolver = \"2\"\n")
	write(t, filepath.Join(dir, "lib1", "Cargo.toml"), "[package]\nname = \"lib1\"\nversion = \"0.1.0\"\nedition = \"2021\"\n")
	write(t, filepath.Join(dir, "lib1", "src", "lib.rs"), `#![feature(test)]
extern crate proc_macro;
extern crate test;

pub mod inner {
    pub struct Own;
}

pub use inner::Own;
pub use proc_macro::TokenStream;
pub use test::Bencher;
`)
	stream, err := exec.Command(bin, dir).Output()
	if err != nil {
		t.Fatalf("the extractor failed: %v", err)
	}
	var aliases []string
	for _, l := range strings.Split(string(stream), "\n") {
		if strings.Contains(l, `"type_alias"`) {
			aliases = append(aliases, l)
		}
	}
	if len(aliases) != 1 || !strings.Contains(aliases[0], `"name":"lib1::Own","target":"lib1::inner::Own"`) {
		t.Errorf("aliases = %v, want only lib1::Own", aliases)
	}
}
